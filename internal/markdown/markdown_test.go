package markdown

import (
	"strings"
	"testing"
)

// Anchors are GitHub's, so the links the guides have keep working.
func TestSlugsAreGitHubs(t *testing.T) {
	var s Slugger
	for _, c := range []struct{ text, want string }{
		{"`llms.txt`", "llmstxt"},
		{"Search engine fields: `Collection.SEO`", "search-engine-fields-collectionseo"},
		{"Trailing slashes (0.6)", "trailing-slashes-06"},
		{"`_url`", "_url"},
		{"What's new", "whats-new"},
		{"Où ça", "où-ça"},
		{"Checks", "checks"},
		{"Checks", "checks-1"},
	} {
		if got := s.Slug(c.text); got != c.want {
			t.Errorf("Slug(%q) = %q, want %q", c.text, got, c.want)
		}
	}
}

func TestRender(t *testing.T) {
	doc, err := Render([]byte("# Forms\n\nFirst [para](x.md).\n\n## Turning `forms` on\n\n```go\n// a comment\nx := \"s\"\n```\n\n| A | B |\n| --- | --- |\n| 1 | 2 |\n\n<script>alert(1)</script>\n"), Options{Link: func(d string) string { return "/guides/" + strings.TrimSuffix(d, ".md") }})
	if err != nil {
		t.Fatal(err)
	}
	html := string(doc.HTML)
	for _, want := range []string{
		`<p class="lede">First <a href="/guides/x">para</a>.</p>`,
		`<h2 id="turning-forms-on">Turning <code>forms</code> on <a class="anchor" href="#turning-forms-on"`,
		`<span class="c">// a comment</span>`, `<span class="s">&#34;s&#34;</span>`,
		`<div class="table-wrap" tabindex="0" role="region" aria-label="Table 1, under “Turning forms on”"><table>`,
		`<button class="copy" type="button" hidden>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in\n%s", want, html)
		}
	}
	if strings.Contains(html, "<script>") || strings.Contains(html, "<h1") {
		t.Errorf("raw HTML or the title in the body:\n%s", html)
	}
	if doc.Title != "Forms" || len(doc.Headings) != 1 || doc.Sections[1].Code == "" {
		t.Errorf("title %q, headings %v, sections %+v", doc.Title, doc.Headings, doc.Sections)
	}
}
