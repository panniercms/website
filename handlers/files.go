package handlers

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"regexp"
	"strings"
	"sync"

	"go.laravel.com/config"
	"go.laravel.com/web"

	"github.com/panniercms/pannier"

	"panniercms.com/site/guides"
	"panniercms.com/site/public"
)

var (
	versions sync.Map // file → content hash
	contents sync.Map // file → its bytes as served
)

// cssURL is a file a stylesheet names, such as url('../fonts/x.woff2').
var cssURL = regexp.MustCompile(`url\('\.\./([^')]+)'\)`)

// assetBytes returns a file of public/ as it is served: a stylesheet's
// fonts are named with their versions, as the layout preloads them, so
// the browser fetches each once and keeps it.
func assetBytes(name string) ([]byte, error) {
	if b, ok := contents.Load(name); ok {
		return b.([]byte), nil
	}
	data, err := fs.ReadFile(public.Files, name)
	if err != nil {
		return nil, err
	}
	if path.Ext(name) == ".css" {
		data = cssURL.ReplaceAllFunc(data, func(m []byte) []byte {
			file := string(cssURL.FindSubmatch(m)[1])
			return []byte("url('" + AssetURL(file) + "')")
		})
	}
	contents.Store(name, data)
	return data, nil
}

// version is a file of public/'s content hash, or "".
func version(name string) string {
	if v, ok := versions.Load(name); ok {
		return v.(string)
	}
	data, err := assetBytes(name)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(data)
	v := hex.EncodeToString(sum[:6])
	versions.Store(name, v)
	return v
}

// AssetURL is the address of a file of public/, with its version:
// /assets/css/site.css?v=1a2b3c4d5e6f.
func AssetURL(name string) string {
	name = strings.TrimPrefix(name, "/")
	if v := version(name); v != "" {
		return "/assets/" + name + "?v=" + v
	}
	return "/assets/" + name
}

// Asset serves a file of public/. With its current version in ?v=, the
// browser may keep it for a year: a deployment that changes the file
// changes its address. Without, or with an old version, it must ask
// again.
func Asset(r *web.Request) *web.Response {
	name := path.Clean("/" + r.PathValue("file"))[1:]
	data, err := assetBytes(name)
	if err != nil || name == "" {
		return web.Abort(http.StatusNotFound)
	}
	res := web.HTML("")
	res.Body = data
	res.Header.Set("Content-Type", assetType(name))
	if v := r.URL.Query().Get("v"); v != "" && v == version(name) {
		res.Header.Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		res.Header.Set("Cache-Control", "no-cache")
	}
	if strings.HasSuffix(name, ".woff2") {
		res.Header.Set("Access-Control-Allow-Origin", "*")
	}
	SetHeaders(res.Header)
	return conditional(r, res, data)
}

func assetType(name string) string {
	switch path.Ext(name) {
	case ".css":
		return "text/css; charset=utf-8"
	case ".js":
		return "text/javascript; charset=utf-8"
	case ".woff2":
		return "font/woff2"
	case ".svg":
		return "image/svg+xml"
	case ".txt":
		return "text/plain; charset=utf-8"
	case ".png":
		return "image/png"
	}
	return contentType(name)
}

// Favicon serves the icon to browsers that ask for /favicon.ico.
func Favicon(r *web.Request) *web.Response {
	return web.Redirect(AssetURL("img/icon.svg")).WithStatus(http.StatusMovedPermanently)
}

// TouchIcon serves the icon to phones that ask for /apple-touch-icon.png
// without reading the page's link to it.
func TouchIcon(r *web.Request) *web.Response {
	return web.Redirect(AssetURL("img/apple-touch-icon.png")).WithStatus(http.StatusMovedPermanently)
}

// etagOf is a strong ETag of a body.
func etagOf(body []byte) string {
	sum := sha256.Sum256(body)
	return `"` + hex.EncodeToString(sum[:12]) + `"`
}

// indexed reports whether search engines may index the site: in
// production only, as Pannier decides for its own robots.txt and llms.txt
// (Site.Index is not set).
func indexed(r *web.Request) bool {
	return config.From(r).App.Env == config.Production
}

// routed are the collections Pannier makes sitemap files for
// (content.Pannier's Site.Routes).
var routed = []string{"home", "pages"}

// sitemapStyle makes a sitemap readable to a person who opens it: without a
// stylesheet Safari runs the addresses together, and the site's policy keeps
// Chrome's own out. Search engines pass over it.
func sitemapStyle() string {
	return `<?xml-stylesheet type="text/css" href="` + AssetURL("css/sitemap.css") + `"?>` + "\n"
}

// SitemapIndex replaces Pannier's /sitemap.xml with an index that also
// lists the site's own pages (/sitemap-site.xml): the guides, the
// changelog and the starters, which are not records. Pannier cannot list
// pages that are not records, so this lists its files for the
// routed collections, which hold a few pages each and so fit one file.
func SitemapIndex(r *web.Request) *web.Response {
	root := r.Root()
	var b bytes.Buffer
	b.WriteString(xml.Header + sitemapStyle() + `<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for _, name := range append(routed, "") {
		loc := root + "/sitemaps/" + name + ".xml"
		if name == "" {
			loc = root + "/sitemap-site.xml"
		}
		b.WriteString("<sitemap><loc>")
		_ = xml.EscapeText(&b, []byte(loc))
		b.WriteString("</loc></sitemap>\n")
	}
	b.WriteString("</sitemapindex>\n")
	return document(r, "application/xml; charset=utf-8", b.Bytes())
}

// SiteSitemap lists the pages that are not records.
func SiteSitemap(r *web.Request) *web.Response {
	lib, err := guides.Load()
	if err != nil {
		return web.Fail(err)
	}
	root := r.Root()
	paths := []string{"/guides", "/starters", "/changelog"}
	for _, g := range lib.All() {
		paths = append(paths, g.Path())
	}
	for _, rel := range lib.Releases[1:] {
		paths = append(paths, "/changelog/"+rel.Version)
	}
	var b bytes.Buffer
	b.WriteString(xml.Header + sitemapStyle() + `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for _, p := range paths {
		b.WriteString("<url><loc>")
		_ = xml.EscapeText(&b, []byte(root+p))
		b.WriteString("</loc>")
		if lastmod := lib.Source.Copied; lastmod != "" && strings.HasPrefix(p, "/guides/") {
			b.WriteString("<lastmod>" + lastmod + "</lastmod>")
		}
		b.WriteString("</url>\n")
	}
	b.WriteString("</urlset>\n")
	return document(r, "application/xml; charset=utf-8", b.Bytes())
}

// LLMsTxt replaces Pannier's /llms.txt, which lists records only, with
// one that lists the guides too. Like Pannier's, it is there only while
// the site is indexed.
func LLMsTxt(r *web.Request) *web.Response {
	if !indexed(r) {
		return web.Abort(http.StatusNotFound)
	}
	lib, err := guides.Load()
	if err != nil {
		return web.Fail(err)
	}
	site := pannier.From(r).Site()
	settings, err := site.Single("settings").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	root := r.Root()
	var b strings.Builder
	name, _ := settings["site_name"].(string)
	fmt.Fprintf(&b, "# %s\n\n", name)
	if d, _ := settings["seo_description"].(string); d != "" {
		fmt.Fprintf(&b, "> %s\n\n", d)
	}
	fmt.Fprintf(&b, "Pannier %s. The guides below are Pannier's own documentation, as Markdown in its repository: %s/tree/%s/docs\n\n", lib.Source.Version, guides.Repository, lib.Source.Version)
	pages, err := site.Collection("pages").Fields("title", "_url", "summary").Limit(50).List(r)
	if err != nil {
		return web.Fail(err)
	}
	b.WriteString("## Pages\n\n")
	fmt.Fprintf(&b, "- [Home](%s/)\n- [Starters](%s/starters)\n- [Changelog](%s/changelog)\n", root, root, root)
	for _, p := range pages.Items {
		t, _ := p["title"].(string)
		u, _ := p["_url"].(string)
		line := fmt.Sprintf("- [%s](%s)", t, u)
		if s, _ := p["summary"].(string); s != "" {
			line += ": " + s
		}
		b.WriteString(line + "\n")
	}
	for _, g := range lib.Groups {
		fmt.Fprintf(&b, "\n## Guides: %s\n\n", g.Title)
		for _, guide := range g.Guides {
			fmt.Fprintf(&b, "- [%s](%s%s): %s\n", guide.Doc.Title, root, guide.Path(), describe(guide.Doc.Lede))
		}
	}
	return document(r, "text/plain; charset=utf-8", []byte(b.String()))
}

// document serves a generated text file with an ETag, kept by browsers
// and CDNs for an hour, as Pannier's sitemaps are.
func document(r *web.Request, contentType string, body []byte) *web.Response {
	res := web.HTML("")
	res.Body = body
	res.Header.Set("Content-Type", contentType)
	res.Header.Set("Cache-Control", "public, max-age=3600")
	SetHeaders(res.Header)
	return conditional(r, res, body)
}
