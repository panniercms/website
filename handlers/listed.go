package handlers

import (
	"context"
	"fmt"
	"time"

	"github.com/panniercms/pannier"
	"github.com/panniercms/pannier/seo"

	"panniercms.com/site/guides"
)

// SitePages lists the pages that are not records, for the sitemap and
// llms.txt (Pannier's Site.Pages, in content/content.go): the guides, in
// their groups, the starters and the changelog. Search is left out: its
// results repeat the guides.
func SitePages(ctx context.Context) ([]seo.Page, error) {
	lib, err := guides.Load()
	if err != nil {
		return nil, err
	}
	site := pannier.From(ctx).Site()
	var out []seo.Page
	for _, p := range []struct{ path, title, intro string }{
		{"/guides", "guides", "guides_intro"},
		{"/starters", "starters_title", "starters_intro"},
		{"/changelog", "changelog", "changelog_intro"},
	} {
		page := seo.Page{Path: p.path}
		if page.Title, err = site.StringIn(ctx, p.title, ""); err != nil {
			return nil, err
		}
		if page.Description, err = site.StringIn(ctx, p.intro, ""); err != nil {
			return nil, err
		}
		out = append(out, page)
	}
	copied, err := time.Parse(time.DateOnly, lib.Source.Copied)
	if err != nil {
		return nil, fmt.Errorf("guides/source.json: %w", err)
	}
	for _, group := range lib.Groups {
		for _, g := range group.Guides {
			out = append(out, seo.Page{Path: g.Path(), Title: g.Doc.Title, Description: describe(g.Doc.Lede),
				Section: "Guides: " + group.Title, Updated: copied})
		}
	}
	// The newest release is /changelog itself.
	for _, rel := range lib.Releases[1:] {
		out = append(out, seo.Page{Path: "/changelog/" + rel.Version, Title: "Pannier " + rel.Version, Section: "Earlier releases"})
	}
	return out, nil
}
