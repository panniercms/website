// Package handlers renders the site's pages. Content (the home page, the
// starters, pages, menus, strings, Site settings) is read through Pannier's
// local API in this process; the guides and the changelog come from the
// guides package, rendered once when the site starts.
package handlers

import (
	"context"
	"errors"
	"html/template"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/web"

	"github.com/panniercms/pannier"
	"github.com/panniercms/pannier/seo"
	"github.com/panniercms/pannier/store"

	"panniercms.com/site/guides"
	"panniercms.com/site/internal/markdown"
)

// Layout is what the layout reads; every page's data embeds it.
type Layout struct {
	// SEO is the page's metadata, which {{seo .SEO}} writes into the head.
	SEO *seo.Meta
	// Settings are Site settings.
	Settings store.Record
	// Library is the guides, for the version and the search box.
	Library *guides.Library
	// Section is the part of the site the page is in ("guides",
	// "starters", "changelog"), which the menu marks.
	Section string
	// Path is the request's path.
	Path string
	// Preview says the page shows working copies.
	Preview bool
	// Query is what the search box holds.
	Query string
	Now   time.Time
	// JSONLD is structured data besides what SEO holds.
	JSONLD []any
}

// newLayout reads what every page shows.
func newLayout(r *web.Request, meta *seo.Meta, section string) (Layout, error) {
	settings, err := pannier.From(r).Site().Single("settings").Get(r)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return Layout{}, err
	}
	lib, err := guides.Load()
	if err != nil {
		return Layout{}, err
	}
	return Layout{SEO: meta, Settings: settings, Library: lib, Section: section, Path: r.URL.Path, Now: date.Now(r)}, nil
}

// pageMeta is the metadata of a page that is not a record.
func pageMeta(r *web.Request, p seo.Page) (*seo.Meta, error) {
	if p.Path == "" {
		p.Path = r.URL.RequestURI()
	}
	return pannier.From(r).Site().SEOPage(r, p)
}

// InSection reports whether a menu entry leads to the section the page is
// in, such as /guides on a guide's page: Pannier's menus mark a link to an
// address current only on that address.
func (l Layout) InSection(url string) bool {
	if url == "" || l.Section == "" {
		return false
	}
	return strings.TrimSuffix(url, "/") == "/"+l.Section
}

// text returns a site string (content/strings.go).
func text(r *web.Request, name string, args ...any) (string, error) {
	return pannier.From(r).Site().StringIn(r, name, pannier.LocaleOf(r), args...)
}

// failed answers a read that failed: the 404 page for a record that does
// not exist or is not published, the error otherwise.
func failed(r *web.Request, err error) *web.Response {
	var invalid *store.InvalidError
	if errors.Is(err, store.ErrNotFound) || errors.As(err, &invalid) {
		return NotFound(r)
	}
	return web.Fail(err)
}

// ViewFuncs are the site's own view functions, beside Laravel Go's and
// Pannier's (seo, jsonld, menu, str, richtext, variant, srcset, editable).
func ViewFuncs(ctx context.Context) template.FuncMap {
	return template.FuncMap{
		// asset is a file of public/ with a version from its content.
		"asset": AssetURL,
		// groupid is a group of guides' anchor on the list of guides.
		"groupid": groupID,
		// summary is the start of a guide's first paragraph, for lists.
		"summary": summary,
		// repository is Pannier's repository on GitHub.
		"repository": func() string { return guides.Repository },
		// snippet is a search result's text, which the index escaped,
		// with the words found in <mark>.
		"snippet": func(s string) template.HTML { return template.HTML(s) }, // #nosec G203 -- escaped by package search
		// odd reports whether a position counts as odd, for alternating
		// sides.
		"odd": func(i int) bool { return i%2 == 1 },
		// lines splits a text written one item per line.
		"lines": lines,
		// inline writes a line in which `backquoted` words are code.
		"inline": inline,
		// codeblock writes code as the site shows it, with a copy button.
		"codeblock": func(code, lang, label string) template.HTML {
			return template.HTML(markdown.CodeFigure(code, lang, label)) // #nosec G203 -- CodeFigure escapes the code
		},
		// copyicon is the copy button's picture.
		"copyicon": func() template.HTML { return template.HTML(markdown.CopyIcon) }, // #nosec G203 -- a constant
		// media reads an expanded media field: its URL, size and alt text.
		"media": mediaOf,
		// records returns the records of an expanded relations field or a
		// group.
		"records": records,
		// local drops the site's own address from a URL, so links stay on
		// the host the visitor is on.
		"local": func(u string) string { return localURL(ctx, u) },
	}
}

// Media is a picture's address, size and alt text.
type Media struct {
	URL, Alt      string
	Width, Height int
	// Card and Content are smaller copies, 720 and 1200 pixels wide, for
	// smaller screens; empty when the picture is no larger.
	Card, Content string
}

// mediaOf reads an expanded media field, or returns nil.
func mediaOf(v any) *Media {
	m, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	u, _ := m["url"].(string)
	if u == "" {
		return nil
	}
	out := &Media{URL: u, Width: number(m["width"]), Height: number(m["height"])}
	out.Alt, _ = m["alt"].(string)
	if vs, ok := m["variants"].(map[string]any); ok {
		if out.Width > 720 {
			out.Card = variantURL(vs["card"])
		}
		if out.Width > 1200 {
			out.Content = variantURL(vs["content"])
		}
	}
	return out
}

// variantURL is a variant's address: a variant is an object with its size,
// or the address alone.
func variantURL(v any) string {
	if m, ok := v.(map[string]any); ok {
		v = m["url"]
	}
	u, _ := v.(string)
	return u
}

func number(v any) int {
	switch x := v.(type) {
	case int:
		return x
	case int64:
		return int(x)
	case float64:
		return int(x)
	case *int64:
		if x != nil {
			return int(*x)
		}
	}
	return 0
}

// records returns the records an expanded relations field or a group
// holds.
func records(v any) []map[string]any {
	switch x := v.(type) {
	case []map[string]any:
		return x
	case []any:
		var out []map[string]any
		for _, item := range x {
			if m, ok := item.(map[string]any); ok {
				out = append(out, m)
			}
		}
		return out
	}
	return nil
}

func lines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

var backquoted = regexp.MustCompile("`([^`]+)`")

// inline escapes s and sets the words in backquotes as code.
func inline(s string) template.HTML {
	esc := template.HTMLEscapeString(s)
	return template.HTML(backquoted.ReplaceAllString(esc, "<code>$1</code>")) // #nosec G203 -- escaped first
}

// localURL drops the site's own address from u.
func localURL(ctx context.Context, u string) string {
	root := strings.TrimSuffix(config.From(ctx).App.URL, "/")
	if root != "" && strings.HasPrefix(u, root+"/") {
		return u[len(root):]
	}
	if root != "" && u == root {
		return "/"
	}
	return u
}

// summary returns the first sentence of a guide's first paragraph, at
// most about 140 characters.
func summary(lede string) string {
	lede = strings.Join(strings.Fields(lede), " ")
	if i := strings.Index(lede, ". "); i > 0 && i < 200 {
		lede = lede[:i+1]
	}
	if len([]rune(lede)) > 160 {
		cut := string([]rune(lede)[:150])
		if i := strings.LastIndexByte(cut, ' '); i > 0 {
			cut = cut[:i]
		}
		return strings.TrimRight(cut, " ,;:(") + "…"
	}
	return lede
}
