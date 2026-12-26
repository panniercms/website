package guides_test

import (
	"io/fs"
	"net/url"
	"slices"
	"strings"
	"testing"

	"panniercms.com/site/guides"
	"panniercms.com/site/internal/search"
)

// Every guide in guides/ is in a group of groups.go, and every name there
// is a guide, so a release that adds, renames or removes one fails here
// until groups.go says where it goes.
func TestEveryGuideIsGrouped(t *testing.T) {
	names, err := guides.Names(guides.Files)
	if err != nil {
		t.Fatal(err)
	}
	grouped := map[string]string{}
	for _, g := range guides.Groups {
		for _, name := range g.Guides {
			if other, dup := grouped[name]; dup {
				t.Errorf("%s is in %q and %q", name, other, g.Title)
			}
			grouped[name] = g.Title
			if !slices.Contains(names, name) {
				t.Errorf("groups.go names %s, which guides/ does not have: remove it, or run site:guides", name)
			}
		}
	}
	for _, name := range names {
		if grouped[name] == "" {
			t.Errorf("guides/%s.md is in no group of groups.go", name)
		}
	}
}

// Every link from a guide or the changelog to the site leads to a guide,
// a release or a picture that exists, at an anchor the page has; a
// guide's own links into Pannier's repository are at the guides' version.
func TestEveryInternalLinkAndAnchor(t *testing.T) {
	lib, err := guides.Load()
	if err != nil {
		t.Fatal(err)
	}
	type page struct {
		name    string
		anchors []string
		links   []string
	}
	var pages []page
	for _, g := range lib.All() {
		pages = append(pages, page{g.Path(), g.Doc.Anchors, g.Doc.Links})
	}
	for _, r := range lib.Releases {
		pages = append(pages, page{"/changelog/" + r.Version, r.Doc.Anchors, r.Doc.Links})
	}
	checked := 0
	for _, p := range pages {
		for _, link := range p.links {
			u, err := url.Parse(link)
			if err != nil {
				t.Errorf("%s: %q is not a URL: %v", p.name, link, err)
				continue
			}
			switch {
			case u.Host == "github.com" && strings.HasPrefix(u.Path, "/panniercms/pannier/"):
				// Written in full by the guide: the issues, and what to
				// copy from the starters as they are now.
				repo := strings.TrimPrefix(u.Path, "/panniercms/pannier")
				if repo == "/issues" || strings.HasPrefix(repo, "/tree/main/") {
					continue
				}
				if !strings.Contains(u.Path, "/"+lib.Source.Version+"/") && !strings.HasSuffix(u.Path, "/"+lib.Source.Version) {
					t.Errorf("%s: %s does not point at %s", p.name, link, lib.Source.Version)
				}
				continue
			case u.Scheme != "" || u.Host != "":
				continue
			}
			checked++
			anchors := p.anchors
			switch {
			case u.Path == "":
			case u.Path == "/changelog":
				anchors = lib.Releases[0].Doc.Anchors
			case strings.HasPrefix(u.Path, "/changelog/"):
				r := lib.Release(strings.TrimPrefix(u.Path, "/changelog/"))
				if r == nil {
					t.Errorf("%s: %s leads to no release", p.name, link)
					continue
				}
				anchors = r.Doc.Anchors
			case strings.HasPrefix(u.Path, "/guides/images/"):
				if _, err := fs.Stat(guides.Files, "images/"+strings.TrimPrefix(u.Path, "/guides/images/")); err != nil {
					t.Errorf("%s: picture %s is missing", p.name, link)
				}
				continue
			case strings.HasPrefix(u.Path, "/guides/"):
				g := lib.Guide(strings.TrimPrefix(u.Path, "/guides/"))
				if g == nil {
					t.Errorf("%s: %s leads to no guide", p.name, link)
					continue
				}
				anchors = g.Doc.Anchors
			default:
				t.Errorf("%s: %s leads nowhere the guides know", p.name, link)
				continue
			}
			if u.Fragment != "" && !slices.Contains(anchors, u.Fragment) {
				t.Errorf("%s: %s: the page has no heading #%s", p.name, link, u.Fragment)
			}
		}
	}
	if checked < 100 {
		t.Errorf("only %d internal links checked; expected the guides' hundreds", checked)
	}
}

// Links are rewritten as the site needs them.
func TestResolve(t *testing.T) {
	names := []string{"api", "security/cryptography", "trees"}
	for _, c := range []struct{ base, dest, want string }{
		{"docs", "api.md#single-documents", "/guides/api#single-documents"},
		{"docs", "security/cryptography.md", "/guides/security/cryptography"},
		{"docs/security", "../trees.md", "/guides/trees"},
		{"docs", "../CHANGELOG.md", "/changelog"},
		{".", "docs/api.md", "/guides/api"},
		{"docs", "adr/0033-seo.md", "https://github.com/panniercms/pannier/blob/v0.6.0/docs/adr/0033-seo.md"},
		{"docs", "../app", "https://github.com/panniercms/pannier/tree/v0.6.0/app"},
		{"docs", "../CONTRIBUTING.md#releasing", "https://github.com/panniercms/pannier/blob/v0.6.0/CONTRIBUTING.md#releasing"},
		{"docs", "ideas.md", "https://github.com/panniercms/pannier/blob/v0.6.0/docs/ideas.md"},
		{"docs", "images/site.webp", "/guides/images/site.webp"},
		{"docs", "#here", "#here"},
		{"docs", "https://go.dev/dl/", "https://go.dev/dl/"},
	} {
		if got := guides.Resolve(c.base, c.dest, names, "v0.6.0"); got != c.want {
			t.Errorf("Resolve(%q, %q) = %q, want %q", c.base, c.dest, got, c.want)
		}
	}
}

// Searches people make find the guide that answers them, misspelt too.
func TestSearchFindsTheRightGuide(t *testing.T) {
	lib, err := guides.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ q, want string }{
		{"upload", "/guides/media"},
		{"trailing slash", "#trailing-slashes"},
		{"passkey", "/guides/security/passkeys"},
		{"deposit", "/guides/"},
		{"backup", "/guides/backups"},
		{"uplaod", "/guides/media"},
		{"trailng slsh", "#trailing-slashes"},
		{"paskey", "/guides/security/passkeys"},
		{"depsit", "/guides/"},
		{"passk", "/guides/security/passkeys"},
	} {
		ans := lib.Index.Search(c.q, 3)
		if len(ans.Results) == 0 {
			t.Errorf("%q found nothing", c.q)
			continue
		}
		found := false
		for _, r := range ans.Results {
			found = found || strings.Contains(r.URL(), c.want)
		}
		if !found {
			t.Errorf("%q: the first results are %s, %s…; want one at %s", c.q, ans.Results[0].URL(), ans.Results[min(1, len(ans.Results)-1)].URL(), c.want)
		}
	}
	if ans := lib.Index.Search("uplaod", 3); ans.Corrected != "upload" {
		t.Errorf(`"uplaod" was read as %q, want "upload"`, ans.Corrected)
	}
	if ans := lib.Index.Search("deposit", 5); !slices.ContainsFunc(ans.Results, func(r search.Result) bool { return strings.HasPrefix(r.URL(), "/guides/payments") }) {
		t.Errorf(`"deposit" does not find the payments guide`)
	}
}
