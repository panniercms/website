package feature_test

import (
	"encoding/json"
	"html"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/db"

	"github.com/panniercms/pannier"

	"panniercms.com/site/guides"
	"panniercms.com/site/tests"
)

// library is the guides, and the newest release in their changelog.
func library(t *testing.T) (*guides.Library, string) {
	t.Helper()
	lib, err := guides.Load()
	if err != nil {
		t.Fatal(err)
	}
	return lib, lib.Releases[0].Version
}

// Every page answers, with its content from the seed and the guides.
func TestEveryPageAnswers(t *testing.T) {
	client := tests.Seeded(t)
	lib, latest := library(t)
	for _, c := range []struct {
		path   string
		status int
		want   []string
	}{
		{"/", 200, []string{
			"<title>Pannier CMS: open-source CMS and data platform in Go</title>",
			"Content in Go. An admin for people.", "<b>Beta</b> Pannier 0.6, on Laravel Go",
			"Made for the people who write, book and publish.", "Every file in one library.",
			`<span class="k">var</span> Articles = &amp;schema.Collection{`, "Twelve lines of Go.",
			"Fernhallow, a guesthouse that takes bookings", "Studio, a small business", "Journal, a magazine",
			"Everything is free", "A site of your own in two commands.", `id="beta"`,
			`"@type":"SoftwareSourceCode"`, `"@type":"WebSite"`, `.jpg 720w, `, `.jpg 1200w, `, `.webp 1800w"`, `media="(prefers-color-scheme: dark)"`,
		}},
		{"/guides", 200, []string{"<h1>Guides</h1>", `href="/guides/first-site"`, `id="security"`, "Search engines"}},
		{"/guides/forms", 200, []string{
			"<title>Forms · Pannier CMS</title>", "<h1>Forms</h1>", `<h2 id="turning-forms-on">`,
			`aria-current="page">Forms</a>`, `rel="prev"`, `rel="next"`, "On this page",
			"https://github.com/panniercms/pannier/blob/" + lib.Source.Version + "/docs/forms.md", `"@type":"TechArticle"`, `"@type":"BreadcrumbList"`,
			`<link rel="canonical" href="http://example.com/guides/forms">`,
		}},
		{"/guides/security/passkeys", 200, []string{"<h1>Passkeys</h1>"}},
		{"/guides/first-site", 200, []string{"<h1>Your first site in 15 minutes</h1>", "pannier-new@latest mysite"}},
		{"/guides/search?q=passkey", 200, []string{`class="result-list"`, "Passkeys", "<mark>", `<meta name="robots" content="noindex`}},
		{"/guides/search?q=uplaod", 200, []string{"these are for “upload”", "The media library"}},
		{"/guides/search", 200, []string{"<h1>Search</h1>"}},
		{"/changelog", 200, []string{"<h1>Changelog</h1>", "Pannier " + latest, `href="/changelog/0.5.0"`}},
		{"/changelog/0.5.0", 200, []string{"<h1>Pannier 0.5.0</h1>", "Released on 2026-12-20."}},
		{"/starters", 200, []string{"<h1>Starters</h1>", `id="fernhallow"`, "pannier-new mysite --starter journal", `"@type":"ItemList"`}},
		{"/about", 200, []string{"<h1>About</h1>", "an open-source project", "Apache License 2.0"}},
		{"/privacy", 200, []string{"<h1>Privacy</h1>", "no cookies for visitors"}},
		{"/guides/upload-foldrs", 404, []string{"Page not found", `name="q" type="search" value="upload foldrs"`, "/guides/media#upload-folders-and-the-picker", `<meta name="robots" content="noindex`}},
		{"/nothing-here", 404, []string{"Page not found", "Search the guides"}},
		{"/changelog/9.9.9", 404, []string{"Page not found"}},
	} {
		res := client.NewBrowser().Get(c.path)
		if res.Status != c.status {
			t.Errorf("%s: %d, want %d", c.path, res.Status, c.status)
		}
		for _, w := range c.want {
			if !strings.Contains(res.Body, w) {
				t.Errorf("%s: missing %s", c.path, w)
			}
		}
	}
}

var (
	titleTag    = regexp.MustCompile(`<title>(.*?)</title>`)
	description = regexp.MustCompile(`<meta name="description" content="(.*?)">`)
	structured  = regexp.MustCompile(`(?s)<script type="application/ld\+json"[^>]*>(.*?)</script>`)
)

// Every page in the sitemaps has a title and a description of its own, of a
// length search results show, one heading, its own address as canonical, a
// picture for shared links, and structured data a search engine can read.
func TestEveryPageIsReadyForSearchEngines(t *testing.T) {
	client := tests.Seeded(t)
	loc := regexp.MustCompile(`<loc>http://example.com(.*?)</loc>`)
	var paths []string
	for _, sitemap := range loc.FindAllStringSubmatch(client.Get("/sitemap.xml").Body, -1) {
		for _, page := range loc.FindAllStringSubmatch(client.Get(sitemap[1]).Body, -1) {
			paths = append(paths, page[1])
		}
	}
	if len(paths) < 50 {
		t.Fatalf("the sitemaps list %d pages", len(paths))
	}
	titles, descriptions := map[string]string{}, map[string]string{}
	for _, path := range paths {
		body := client.NewBrowser().Get(path).Body
		read := func(re *regexp.Regexp) string {
			if m := re.FindStringSubmatch(body); m != nil {
				return html.UnescapeString(m[1])
			}
			return ""
		}
		title, desc := read(titleTag), read(description)
		if n := len([]rune(title)); n == 0 || n > 75 || !strings.Contains(title, "Pannier CMS") || titles[title] != "" {
			t.Errorf("%s: title %q (also %q)", path, title, titles[title])
		}
		if n := len([]rune(desc)); n < 40 || n > 160 || descriptions[desc] != "" {
			t.Errorf("%s: description of %d, %q (also %q)", path, n, desc, descriptions[desc])
		}
		titles[title], descriptions[desc] = path, path
		if n := strings.Count(body, "<h1"); n != 1 {
			t.Errorf("%s: %d h1", path, n)
		}
		if want := `<link rel="canonical" href="http://example.com` + path + `">`; !strings.Contains(body, want) {
			t.Errorf("%s: missing %s", path, want)
		}
		if !strings.Contains(body, `<meta property="og:image" content="http`) {
			t.Errorf("%s: no picture for shared links", path)
		}
		for _, m := range structured.FindAllStringSubmatch(body, -1) {
			var data struct {
				Graph []map[string]any `json:"@graph"`
			}
			if err := json.Unmarshal([]byte(m[1]), &data); err != nil {
				t.Errorf("%s: structured data: %v", path, err)
			}
		}
	}
}

// A visitor gets no cookie, a strict policy, and pages a cache can check.
func TestVisitorsGetNoCookiesAndStrictHeaders(t *testing.T) {
	client := tests.Seeded(t)
	for _, path := range []string{"/", "/guides/forms", "/guides/search?q=x", "/starters", "/nothing-here", "/sitemap.xml"} {
		res := client.NewBrowser().Get(path)
		if c := res.Header.Values("Set-Cookie"); len(c) > 0 {
			t.Errorf("%s sets cookies: %v", path, c)
		}
		csp := res.Header.Get("Content-Security-Policy")
		if !strings.Contains(csp, "script-src 'self' 'nonce-") || strings.Contains(csp, "unsafe-inline") || strings.Contains(csp, "unsafe-eval") {
			t.Errorf("%s: policy %q", path, csp)
		}
	}
	page := client.NewBrowser().Get("/guides/forms")
	if page.Header.Get("Cache-Control") != "no-cache" || page.Header.Get("ETag") == "" {
		t.Errorf("a page: Cache-Control %q, ETag %q", page.Header.Get("Cache-Control"), page.Header.Get("ETag"))
	}
	again := client.NewBrowser().WithHeader("If-None-Match", page.Header.Get("ETag")).Get("/guides/forms")
	if again.Status != http.StatusNotModified {
		t.Errorf("the same page with its ETag: %d, want 304", again.Status)
	}
	// No inline script or style on any page: the policy would block it.
	inline := regexp.MustCompile(`<script(?: [^>]*)?>[^<]|<style|\sstyle="|\son[a-z]+="`)
	for _, path := range []string{"/", "/guides/forms", "/starters", "/changelog", "/about"} {
		body := client.NewBrowser().Get(path).Body
		body = regexp.MustCompile(`(?s)<script type="application/ld\+json">.*?</script>`).ReplaceAllString(body, "")
		if m := inline.FindString(body); m != "" {
			t.Errorf("%s has inline code: %q", path, m)
		}
	}
	// The admin keeps its session.
	if c := client.NewBrowser().WithoutRedirects().Get("/admin/login").Header.Values("Set-Cookie"); len(c) == 0 {
		t.Error("the admin's sign-in page sets no cookie")
	}
}

// The site's files carry their version and are kept a year; without it,
// they must be checked.
func TestAssetsAreVersioned(t *testing.T) {
	client := tests.Seeded(t)
	home := client.NewBrowser().Get("/").Body
	m := regexp.MustCompile(`href="(/assets/css/site\.css\?v=[0-9a-f]+)"`).FindStringSubmatch(home)
	if m == nil {
		t.Fatal("no versioned stylesheet on the home page")
	}
	css := client.NewBrowser().Get(m[1])
	if css.Header.Get("Cache-Control") != "public, max-age=31536000, immutable" {
		t.Errorf("versioned stylesheet: %q", css.Header.Get("Cache-Control"))
	}
	if !regexp.MustCompile(`url\('/assets/fonts/inter-latin-wght-normal\.woff2\?v=[0-9a-f]+'\)`).MatchString(css.Body) {
		t.Error("the stylesheet's fonts have no version")
	}
	if got := client.NewBrowser().Get("/assets/css/site.css?v=old").Header.Get("Cache-Control"); got != "no-cache" {
		t.Errorf("old version: %q", got)
	}
	if got := client.NewBrowser().Get("/assets/../go.mod").Status; got != 404 {
		t.Errorf("a path out of public/: %d", got)
	}
}

// Search engines get every page, the guides included.
func TestSitemapAndRobots(t *testing.T) {
	client := tests.Seeded(t)
	index := client.NewBrowser().Get("/sitemap.xml").Body
	for _, w := range []string{"http://example.com/sitemaps/pages.xml", "http://example.com/sitemap-site.xml"} {
		if !strings.Contains(index, w) {
			t.Errorf("sitemap index lacks %s", w)
		}
	}
	site := client.NewBrowser().Get("/sitemap-site.xml").Body
	lib := guides.MustLoad()
	for _, g := range lib.All() {
		if !strings.Contains(site, "http://example.com"+g.Path()+"</loc>") {
			t.Errorf("sitemap lacks %s", g.Path())
		}
	}
	if got := client.NewBrowser().Get("/sitemaps/pages.xml"); got.Status != 200 || !strings.Contains(got.Body, "/about") {
		t.Errorf("Pannier's pages sitemap: %d", got.Status)
	}
	// Outside production, llms.txt is not served, as Pannier's is not.
	if got := client.NewBrowser().Get("/llms.txt").Status; got != 404 {
		t.Errorf("llms.txt outside production: %d", got)
	}
}

// A sitemap opened in a browser has a stylesheet, which the site serves.
func TestSitemapsAreReadable(t *testing.T) {
	client := tests.Seeded(t)
	style := regexp.MustCompile(`<\?xml-stylesheet type="text/css" href="(/assets/css/sitemap\.css\?v=[0-9a-f]+)"\?>`)
	for _, path := range []string{"/sitemap.xml", "/sitemap-site.xml"} {
		m := style.FindStringSubmatch(client.Get(path).AssertOK().Body)
		if m == nil {
			t.Fatalf("%s has no stylesheet", path)
		}
		client.Get(m[1]).AssertOK().AssertHeader("Content-Type", "text/css; charset=utf-8")
	}
}

// The button to the demo is there while the home page has the demo's address.
func TestTheDemoButton(t *testing.T) {
	client := tests.Seeded(t)
	client.Get("/").AssertSee(`<a class="btn btn-primary" href="https://demo.panniercms.com/demo">Try the live demo</a>`)
	for _, table := range []string{"home", "home__published"} {
		if _, err := db.Table(table).Update(client.Context(), db.Values{"demo": nil}); err != nil {
			t.Fatal(err)
		}
	}
	if strings.Contains(client.Get("/").Body, "Try the live demo") {
		t.Error("the button is there without an address")
	}
}

// site:pictures puts the pictures taken again on a home page an editor has
// changed, and leaves the rest of it as they made it.
func TestTheNewerPicturesReachAnEditedHomePage(t *testing.T) {
	client := tests.Seeded(t)
	ctx := client.Context()
	sys := pannier.From(ctx).System("Maria")
	var older, newer struct {
		SubjectID string `db:"subject_id"`
	}
	seeds := func() *db.Query { return db.Table("pannier_seeds").Select("subject_id").WhereEq("seed", "site") }
	if err := seeds().WhereEq("handle", "timeline-light.webp").FirstInto(ctx, &older); err != nil {
		t.Fatal(err)
	}
	if err := seeds().WhereEq("handle", "editor-light-2.webp").FirstInto(ctx, &newer); err != nil {
		t.Fatal(err)
	}
	// The site as it was: the seed's older picture, on a page Maria changed.
	if _, err := db.Table("pannier_seeds").WhereEq("handle", "timeline-light.webp").Update(ctx, db.Values{"handle": "editor-light.webp"}); err != nil {
		t.Fatal(err)
	}
	home, err := sys.Single("home").Draft(true).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	id := home["id"].(string)
	if _, err := sys.Collection("home").Update(ctx, id, map[string]any{"heading": "Maria's heading.", "shot_light": older.SubjectID}); err != nil {
		t.Fatal(err)
	}
	if _, err := sys.Collection("home").Publish(ctx, id); err != nil {
		t.Fatal(err)
	}

	client.Command("site:pictures").AssertSuccessful()
	live, err := sys.Single("home").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if live["shot_light"] != newer.SubjectID || live["heading"] != "Maria's heading." {
		t.Errorf("the home page has the picture %v and the heading %v", live["shot_light"], live["heading"])
	}
	// Once is enough.
	before, err := db.Table("pannier_versions").Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.Command("site:pictures").AssertSuccessful()
	if after, _ := db.Table("pannier_versions").Count(ctx); after != before {
		t.Errorf("a second run wrote %d versions", after-before)
	}
}

// Old addresses lead to the guides.
func TestRedirects(t *testing.T) {
	client := tests.Seeded(t)
	_, latest := library(t)
	for from, to := range map[string]string{
		"/docs":                "/guides",
		"/docs/forms.md":       "/guides/forms",
		"/docs/security/csp":   "/guides/security/csp",
		"/guides/forms.md":     "/guides/forms",
		"/CHANGELOG.md":        "/changelog",
		"/changelog/" + latest: "/changelog",
		"/favicon.ico":         "/assets/img/icon.svg",
	} {
		res := client.NewBrowser().WithoutRedirects().Get(from)
		if loc := res.Header.Get("Location"); res.Status < 300 || res.Status > 399 || !strings.Contains(loc, to) {
			t.Errorf("%s: %d to %q, want %s", from, res.Status, loc, to)
		}
	}
}

// The seed is the site's own content (ADR 0055), named so in History.
func TestTheSeedIsTheSitesOwn(t *testing.T) {
	client := tests.Seeded(t)
	n, err := db.Table("pannier_versions").WhereEq("actor_name", "Site content").Count(client.Context())
	if err != nil || n == 0 {
		t.Fatalf("versions by the site's content: %d, %v", n, err)
	}
	// Running it again changes nothing.
	res := client.Command("pannier:seed site --force")
	res.AssertSuccessful()
	if strings.Contains((res.Stdout+res.Stderr), "created") || strings.Contains((res.Stdout+res.Stderr), "updated") {
		t.Errorf("a second seed changed something:\n%s", (res.Stdout + res.Stderr))
	}
}

// An editor's change to the home page shows once it is published, and
// the working copy shows in preview only.
func TestTheHomePageIsContent(t *testing.T) {
	client := tests.Seeded(t)
	ctx := client.Context()
	sys := pannier.From(ctx).System("Feature test")
	home, err := sys.Single("home").Draft(true).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sys.Collection("home").Update(ctx, home["id"].(string), map[string]any{"heading": "A new heading."}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(client.NewBrowser().Get("/").Body, "A new heading.") {
		t.Error("an unpublished heading is on the site")
	}
	if _, err := sys.Collection("home").Publish(ctx, home["id"].(string)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(client.NewBrowser().Get("/").Body, "A new heading.") {
		t.Error("the published heading is not on the site")
	}
	if _, err := sys.Collection("home").Update(ctx, home["id"].(string), map[string]any{"code_sample": "rooms"}); err != nil {
		t.Fatal(err)
	}
	if _, err := sys.Collection("home").Publish(ctx, home["id"].(string)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(client.NewBrowser().Get("/").Body, "schema.Decimal(") {
		t.Error("the home page does not show the example the editor picked")
	}
}

// Searching as one types answers JSON with the results' snippets.
func TestSearchJSON(t *testing.T) {
	client := tests.Seeded(t)
	res := client.NewBrowser().Get("/guides/search.json?q=passk")
	if res.Status != 200 || !strings.Contains(res.Body, `"url":"/guides/security/passkeys`) || !strings.Contains(res.Body, `<mark>passk`) {
		t.Errorf("%d %s", res.Status, res.Body[:min(300, len(res.Body))])
	}
}
