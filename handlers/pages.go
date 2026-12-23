package handlers

import (
	"errors"
	"html/template"
	"net/http"
	"strings"

	"go.laravel.com/web"

	"github.com/panniercms/pannier"
	"github.com/panniercms/pannier/seo"
	"github.com/panniercms/pannier/store"

	"panniercms.com/site/internal/markdown"
	"panniercms.com/site/internal/search"
	"panniercms.com/site/samples"
)

// homePaths are what the home page reads with itself: its pictures.
var homePaths = []string{"shot_light", "shot_dark", "phone", "tour.image_light", "tour.image_dark"}

// HomePage is the data of the home page.
type HomePage struct {
	Layout
	Home store.Record
	// Lead is the starter shown large, Starters the others.
	Lead     store.Record
	Starters []store.Record
	// Code is the example the home page shows, and File its name.
	Code template.HTML
}

// Home shows the home page. An editor previews the working copy from the
// admin's editor, or with ?preview while signed in.
func Home(r *web.Request) *web.Response {
	c, preview := pannier.From(r).Reader(r)
	home, err := c.Single("home").Expand(homePaths...).Draft(preview).Get(r)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return failed(r, err)
	}
	meta, _ := home[pannier.SEOKey].(*seo.Meta)
	if meta == nil {
		if meta, err = pageMeta(r, seo.Page{Path: "/"}); err != nil {
			return web.Fail(err)
		}
	}
	data := HomePage{Home: home}
	if data.Layout, err = newLayout(r, meta, ""); err != nil {
		return web.Fail(err)
	}
	data.Preview = preview
	starters, err := pannier.From(r).Site().Collection("starters").Expand("image").Sort("position").Limit(12).List(r)
	if err != nil {
		return web.Fail(err)
	}
	for _, s := range starters.Items {
		if lead, _ := s["lead"].(bool); lead && data.Lead == nil {
			data.Lead = s
			continue
		}
		data.Starters = append(data.Starters, s)
	}
	name, _ := home["code_sample"].(string)
	sample := samples.Find(name)
	code, err := sample.Code()
	if err != nil {
		return web.Fail(err)
	}
	data.Code = template.HTML(markdown.CodeFigure(code, "go", sample.File)) // #nosec G203 -- CodeFigure escapes
	data.JSONLD = []any{seo.Thing{
		"@type":               "SoftwareSourceCode",
		"name":                "Pannier",
		"description":         meta.Description,
		"codeRepository":      data.Settings["repository"],
		"programmingLanguage": "Go",
		"license":             "https://www.apache.org/licenses/LICENSE-2.0",
		"version":             strings.TrimPrefix(data.Library.Source.Version, "v"),
	}}
	return web.View("home", data)
}

// PagePage is the data of a page such as About.
type PagePage struct {
	Layout
	Page store.Record
}

// Page shows a page at its path in the tree, such as /about. It is the
// site's fallback route, so any other address gets the 404 page.
func Page(r *web.Request) *web.Response {
	path := strings.Trim(r.URL.Path, "/")
	if path == "" || r.Method != http.MethodGet && r.Method != http.MethodHead {
		return NotFound(r)
	}
	c, preview := pannier.From(r).Reader(r)
	page, err := c.Collection("pages").Draft(preview).AtPath(r, path)
	if err != nil {
		return failed(r, err)
	}
	meta, _ := page[pannier.SEOKey].(*seo.Meta)
	data := PagePage{Page: page}
	if data.Layout, err = newLayout(r, meta, ""); err != nil {
		return web.Fail(err)
	}
	data.Preview = preview
	return web.View("page", data)
}

// StartersData is the data of the Starters page.
type StartersData struct {
	Layout
	Starters []store.Record
}

// StartersPage lists the starters with what each holds.
func StartersPage(r *web.Request) *web.Response {
	title, err := text(r, "starters_title")
	if err != nil {
		return web.Fail(err)
	}
	intro, err := text(r, "starters_intro")
	if err != nil {
		return web.Fail(err)
	}
	starters, err := pannier.From(r).Site().Collection("starters").Expand("image").Sort("position").Limit(12).List(r)
	if err != nil {
		return web.Fail(err)
	}
	var items []any
	for i, s := range starters.Items {
		t, _ := s["title"].(string)
		items = append(items, seo.Thing{"@type": "ListItem", "position": i + 1, "name": t})
	}
	meta, err := pageMeta(r, seo.Page{Title: title, Description: intro, JSONLD: []any{
		seo.Thing{"@type": "ItemList", "name": title, "itemListElement": items},
	}})
	if err != nil {
		return web.Fail(err)
	}
	data := StartersData{Starters: starters.Items}
	if data.Layout, err = newLayout(r, meta, "starters"); err != nil {
		return web.Fail(err)
	}
	return web.View("starters", data)
}

// NotFoundData is the data of the 404 page: sections of the guides found
// from the words of the address, so /guides/upload-folders finds the
// guide that has them.
type NotFoundData struct {
	Layout
	Guesses []search.Result
}

// NotFound renders the 404 page.
func NotFound(r *web.Request) *web.Response {
	title, err := text(r, "not_found_title")
	if err != nil {
		return web.Fail(err)
	}
	meta, err := pageMeta(r, seo.Page{Title: title, NoIndex: true})
	if err != nil {
		return web.Fail(err)
	}
	data := NotFoundData{}
	if data.Layout, err = newLayout(r, meta, ""); err != nil {
		return web.Fail(err)
	}
	words := search.Words(strings.ReplaceAll(r.URL.Path, "guides", " "))
	if len(words) > 0 {
		data.Query = strings.Join(words, " ")
		ans := data.Library.Index.Search(data.Query, 5)
		data.Guesses = ans.Results
	}
	return web.View("notfound", data).WithStatus(http.StatusNotFound)
}
