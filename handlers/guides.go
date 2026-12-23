package handlers

import (
	"fmt"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"

	"go.laravel.com/web"

	"github.com/panniercms/pannier/seo"

	"panniercms.com/site/guides"
	"panniercms.com/site/internal/search"
)

// GuidesData is the data of the list of guides.
type GuidesData struct {
	Layout
}

// Guides lists every guide, in its group.
func Guides(r *web.Request) *web.Response {
	title, err := text(r, "guides")
	if err != nil {
		return web.Fail(err)
	}
	intro, err := text(r, "guides_intro")
	if err != nil {
		return web.Fail(err)
	}
	meta, err := pageMeta(r, seo.Page{Title: title, Description: intro})
	if err != nil {
		return web.Fail(err)
	}
	data := GuidesData{}
	if data.Layout, err = newLayout(r, meta, "guides"); err != nil {
		return web.Fail(err)
	}
	return web.View("guides", data)
}

// GuideData is the data of a guide's page.
type GuideData struct {
	Layout
	Guide *guides.Guide
	// GitHub is the guide's file on GitHub, at the guides' version.
	GitHub string
}

// Guide shows a guide: /guides/forms, /guides/security/passkeys.
func Guide(r *web.Request) *web.Response {
	lib, err := guides.Load()
	if err != nil {
		return web.Fail(err)
	}
	name := strings.TrimSuffix(strings.Trim(r.PathValue("name"), "/"), ".md")
	g := lib.Guide(name)
	if g == nil {
		return NotFound(r)
	}
	if r.PathValue("name") != name {
		// /guides/forms.md, as copied from the repository, is /guides/forms.
		return web.Redirect(g.Path()).WithStatus(http.StatusMovedPermanently)
	}
	guidesTitle, err := text(r, "guides")
	if err != nil {
		return web.Fail(err)
	}
	meta, err := pageMeta(r, seo.Page{Title: g.Doc.Title, Description: describe(g.Doc.Lede)})
	if err != nil {
		return web.Fail(err)
	}
	data := GuideData{Guide: g, GitHub: guides.Repository + "/blob/" + lib.Source.Version + "/" + g.File()}
	if data.Layout, err = newLayout(r, meta, "guides"); err != nil {
		return web.Fail(err)
	}
	root := r.Root()
	data.JSONLD = []any{
		seo.Thing{
			"@type": "TechArticle", "headline": g.Doc.Title, "description": meta.Description,
			"url": meta.Canonical, "inLanguage": "en",
			"isPartOf": seo.Thing{"@type": "WebSite", "@id": root + "/#website"},
			"about":    seo.Thing{"@type": "SoftwareSourceCode", "name": "Pannier", "version": strings.TrimPrefix(lib.Source.Version, "v")},
		},
		seo.BreadcrumbList{Items: []seo.Crumb{
			{Name: guidesTitle, URL: root + "/guides"},
			{Name: g.Group, URL: root + "/guides#" + groupID(g.Group)},
			{Name: g.Doc.Title, URL: meta.Canonical},
		}},
	}
	return web.View("guide", data)
}

// describe shortens a guide's first paragraph to a search description:
// the whole sentences that fit when they say enough, else a cut one.
func describe(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len([]rune(s)) <= 155 {
		return s
	}
	if i := strings.LastIndex(string([]rune(s)[:156]), ". "); i >= 70 {
		return s[:i+1]
	}
	cut := string([]rune(s)[:154])
	if i := strings.LastIndexByte(cut, ' '); i > 0 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " ,.;:(") + "…"
}

// groupID is a group's anchor on the list of guides.
func groupID(title string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == ' ' {
			return r
		}
		return -1
	}, title)), "-"))
}

// SearchData is the data of the search page.
type SearchData struct {
	Layout
	Answer search.Answer
	// Found says how many sections were found, in words.
	Found string
}

// Search searches the guides: /guides/search?q=passkey. It works without
// JavaScript; site.js updates the results as one types.
func Search(r *web.Request) *web.Response {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(q) > 200 {
		q = q[:200]
	}
	title, err := text(r, "search_title")
	if err != nil {
		return web.Fail(err)
	}
	// Results pages are not indexed: they repeat the guides.
	meta, err := pageMeta(r, seo.Page{Title: title, Path: "/guides/search", NoIndex: q != ""})
	if err != nil {
		return web.Fail(err)
	}
	data := SearchData{}
	if data.Layout, err = newLayout(r, meta, "guides"); err != nil {
		return web.Fail(err)
	}
	data.Query = q
	if q != "" {
		data.Answer = data.Library.Index.Search(q, 30)
		data.Found, err = found(r, len(data.Answer.Results), q)
		if err != nil {
			return web.Fail(err)
		}
	}
	return web.View("search", data)
}

func found(r *web.Request, n int, q string) (string, error) {
	switch n {
	case 0:
		return text(r, "found_none", "query", q)
	case 1:
		return text(r, "found_one", "query", q)
	}
	return text(r, "found", "count", n, "query", q)
}

// SearchJSON answers site.js as someone types: the first results, with
// their snippets as HTML.
func SearchJSON(r *web.Request) *web.Response {
	lib, err := guides.Load()
	if err != nil {
		return web.Fail(err)
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(q) > 200 {
		q = q[:200]
	}
	type item struct {
		Guide   string `json:"guide"`
		Section string `json:"section"`
		URL     string `json:"url"`
		Snippet string `json:"snippet"`
	}
	out := struct {
		Query     string `json:"query"`
		Corrected string `json:"corrected,omitempty"`
		Found     string `json:"found"`
		Results   []item `json:"results"`
	}{Query: q, Results: []item{}}
	if q != "" {
		ans := lib.Index.Search(q, 8)
		out.Corrected = ans.Corrected
		for _, res := range ans.Results {
			out.Results = append(out.Results, item{Guide: res.Guide, Section: res.Section, URL: res.URL(), Snippet: res.Snippet})
		}
		if out.Found, err = found(r, len(ans.Results), q); err != nil {
			return web.Fail(err)
		}
	}
	res := web.JSON(out)
	res.Header.Set("Cache-Control", "public, max-age=300")
	SetHeaders(res.Header)
	return res
}

// GuideImage serves a picture of the guides, which never changes under its
// name within a version.
func GuideImage(r *web.Request) *web.Response {
	name := path.Base(r.PathValue("file"))
	data, err := fs.ReadFile(guides.Files, "images/"+name)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	res := web.HTML("")
	res.Body = data
	res.Header.Set("Content-Type", contentType(name))
	res.Header.Set("Cache-Control", "public, max-age=86400")
	SetHeaders(res.Header)
	return conditional(r, res, data)
}

func contentType(name string) string {
	if t := mime.TypeByExtension(path.Ext(name)); t != "" {
		return t
	}
	return http.DetectContentType(nil)
}

// ChangelogData is the data of a release's page.
type ChangelogData struct {
	Layout
	Release *guides.Release
	Latest  bool
}

// Changelog shows the latest release, with the list of every release.
func Changelog(r *web.Request) *web.Response {
	lib, err := guides.Load()
	if err != nil {
		return web.Fail(err)
	}
	return release(r, &lib.Releases[0], true)
}

// Release shows one release: /changelog/0.5.0.
func Release(r *web.Request) *web.Response {
	lib, err := guides.Load()
	if err != nil {
		return web.Fail(err)
	}
	rel := lib.Release(strings.TrimPrefix(r.PathValue("version"), "v"))
	if rel == nil {
		return NotFound(r)
	}
	if rel == &lib.Releases[0] {
		return web.Redirect("/changelog").WithStatus(http.StatusFound)
	}
	return release(r, rel, false)
}

func release(r *web.Request, rel *guides.Release, latest bool) *web.Response {
	title, err := text(r, "changelog")
	if err != nil {
		return web.Fail(err)
	}
	intro, err := text(r, "changelog_intro")
	if err != nil {
		return web.Fail(err)
	}
	p := seo.Page{Title: title, Description: intro}
	if !latest {
		p.Title = fmt.Sprintf("Pannier %s · %s", rel.Version, title)
		p.Description = describe(rel.Doc.Lede)
	}
	meta, err := pageMeta(r, p)
	if err != nil {
		return web.Fail(err)
	}
	data := ChangelogData{Release: rel, Latest: latest}
	if data.Layout, err = newLayout(r, meta, "changelog"); err != nil {
		return web.Fail(err)
	}
	return web.View("changelog", data)
}

// conditional answers a GET with If-None-Match as a 304 when the body is
// unchanged.
func conditional(r *web.Request, res *web.Response, body []byte) *web.Response {
	etag := etagOf(body)
	res.Header.Set("ETag", etag)
	if etagMatches(r.Header.Get("If-None-Match"), etag) {
		res.Status = http.StatusNotModified
		res.Body = nil
	}
	return res
}
