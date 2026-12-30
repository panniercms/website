// Package content defines the site's collections and installs Pannier with
// them: Site settings, the home page, the starters, pages such as About,
// menus, redirects and the site's strings. The guides are not content: they
// are Pannier's own Markdown, copied into guides/ by `go run . site:guides`.
package content

import (
	"github.com/panniercms/pannier"
	"github.com/panniercms/pannier/menus"
	"github.com/panniercms/pannier/redirects"
	"github.com/panniercms/pannier/schema"
	"github.com/panniercms/pannier/seo"
	"github.com/panniercms/pannier/store"

	"panniercms.com/site/handlers"
	"panniercms.com/site/samples"
	"panniercms.com/site/seed"
)

// Settings is a single collection: the site's name, its line for search
// results, and where the code lives. SiteSEO makes it hold the site's
// defaults for search engines too, with the share picture, in a card
// Pannier adds.
var Settings = &schema.Collection{
	Name:   "settings",
	Icon:   "sliders-horizontal",
	Label:  "Site settings",
	Single: true,
	Fields: []*schema.Field{
		schema.Text("site_name", schema.Required, schema.Max(60)),
		schema.LongText("tagline", schema.Max(200), schema.Help("What Pannier is, in a sentence: in the footer, and in search results for pages without a description of their own.")),
		schema.URL("repository", schema.Label("Code repository"), schema.Help("Where the code is. The header and footer link to it.")),
		schema.LongText("footer", schema.Max(300), schema.Help("A sentence at the foot of every page, such as the licence.")),
	},
	SiteSEO: &schema.SiteSEO{Name: "site_name", SameAs: []string{"repository"}},
}

// Home is the home page: one record, its parts in cards (schema.Section),
// with drafts, so an editor reworks it and publishes when it is ready, and
// preview beside the form. It is not a page builder: the page's order is
// the template's (resources/views/home.html).
var Home = &schema.Collection{
	Name:   "home",
	Icon:   "house",
	Label:  "Home page",
	Single: true,
	Drafts: true,
	Fields: []*schema.Field{
		schema.Text("title", schema.Required, schema.Max(120), schema.Help("The page's name in the admin, and its title in search results when the search title is empty.")),

		schema.Text("badge", schema.Max(20), schema.Section("Top"), schema.Help("The word in the pill above the heading, such as “Beta”.")),
		schema.Text("badge_text", schema.Label("Badge text"), schema.Max(80), schema.Section("Top"), schema.Help("The rest of the pill, such as “Pannier 0.7, on Laravel Go”. It leads to the note on the beta.")),
		schema.Text("heading", schema.Required, schema.Max(80), schema.Section("Top")),
		schema.LongText("lede", schema.Label("Introduction"), schema.Max(300), schema.Section("Top"), schema.Help("What Pannier is, in two sentences.")),
		schema.Text("command", schema.Max(200), schema.Section("Top"), schema.Help("The command people copy to start, shown under the introduction.")),
		schema.URL("demo", schema.Label("Live demo"), schema.Section("Top"), schema.Help("The demo's address. A “Try the live demo” button leads there; empty shows none.")),

		schema.Media("shot_light", schema.Label("Picture of the admin, light"), schema.Accept("image/*"), schema.UploadFolder("Home"), schema.Section("The big picture"),
			schema.Help("The admin as it looks in the light theme, about 1800 by 1125 pixels.")),
		schema.Media("shot_dark", schema.Label("Picture of the admin, dark"), schema.Accept("image/*"), schema.UploadFolder("Home"), schema.Section("The big picture"),
			schema.Help("The same screen in the dark theme, for visitors whose device is dark. Give it the same size, and the same alt text.")),
		schema.Media("phone", schema.Label("Picture of the site on a phone"), schema.Accept("image/*"), schema.UploadFolder("Home"), schema.Section("The big picture"),
			schema.Help("Set over the corner of the admin's picture, about 780 by 1600 pixels.")),
		schema.LongText("picture_caption", schema.Label("Caption"), schema.Max(300), schema.Section("The big picture")),

		schema.Text("admin_kicker", schema.Label("Note above"), schema.Max(40), schema.Section("The admin")),
		schema.Text("admin_heading", schema.Label("Heading"), schema.Max(120), schema.Section("The admin")),
		schema.LongText("admin_intro", schema.Label("Introduction"), schema.Max(300), schema.Section("The admin")),
		schema.Group("tour", []*schema.Field{
			schema.Text("heading", schema.Required, schema.Max(120)),
			schema.LongText("text", schema.Max(400)),
			schema.LongText("points", schema.Max(400), schema.Help("One point per line. `code` in backquotes is shown as code.")),
			schema.Media("image_light", schema.Label("Picture, light"), schema.Required, schema.Accept("image/*"), schema.UploadFolder("Home")),
			schema.Media("image_dark", schema.Label("Picture, dark"), schema.Accept("image/*"), schema.UploadFolder("Home"), schema.Help("The same screen in the dark theme.")),
		}, schema.Label("Tour"), schema.MaxItems(4), schema.Section("The admin"), schema.Help("A picture of the admin beside a few lines each, the pictures on alternate sides.")),

		schema.Text("code_kicker", schema.Label("Note above"), schema.Max(40), schema.Section("For developers")),
		schema.Text("code_heading", schema.Label("Heading"), schema.Max(120), schema.Section("For developers")),
		schema.LongText("code_intro", schema.Label("Introduction"), schema.Max(300), schema.Section("For developers")),
		schema.Select("code_sample", samples.Names(), schema.Label("Code"), schema.Default(samples.Names()[0]), schema.Section("For developers"),
			schema.Help("Which example to show. The examples are Go code in the site's samples/ directory, compiled against the Pannier the site runs, so they always work.")),
		schema.Group("gives", []*schema.Field{
			schema.Text("label", schema.Required, schema.Max(80), schema.Help("A command, an address, or a few words.")),
			schema.Boolean("is_code", schema.Label("Show the label as code")),
			schema.LongText("text", schema.Max(200)),
		}, schema.Label("What the code gives"), schema.MaxItems(8), schema.Section("For developers")),

		schema.Text("agents_kicker", schema.Label("Note above"), schema.Max(40), schema.Section("With agents")),
		schema.Text("agents_heading", schema.Label("Heading"), schema.Max(120), schema.Section("With agents"), schema.Help("Why use Pannier when an agent could write it all. Empty leaves the section out.")),
		schema.LongText("agents_intro", schema.Label("Introduction"), schema.Max(400), schema.Section("With agents")),
		schema.Group("agents_split", []*schema.Field{
			schema.Text("heading", schema.Required, schema.Max(60)),
			schema.LongText("points", schema.Max(600), schema.Help("One point per line. `code` in backquotes is shown as code.")),
		}, schema.Label("Who writes what"), schema.MaxItems(2), schema.Section("With agents"), schema.Help("Two lists side by side: what an agent writes, then what Pannier already has, which is shown stronger.")),
		schema.RichText("agents_note", schema.Label("Note under the lists"), schema.Section("With agents")),

		schema.Text("starters_kicker", schema.Label("Note above"), schema.Max(40), schema.Section("Starters")),
		schema.Text("starters_heading", schema.Label("Heading"), schema.Max(120), schema.Section("Starters")),
		schema.LongText("starters_intro", schema.Label("Introduction"), schema.Max(300), schema.Section("Starters"), schema.Help("The starters themselves are under Starters; the one set as the lead is shown large.")),

		schema.Group("facts", []*schema.Field{
			schema.Text("title", schema.Required, schema.Max(60)),
			schema.LongText("text", schema.Max(240)),
		}, schema.Label("Facts"), schema.MaxItems(8), schema.Section("Facts"), schema.Help("Short facts in a row: languages, versions, permissions, the licence.")),

		schema.Text("start_kicker", schema.Label("Note above"), schema.Max(40), schema.Section("Start")),
		schema.Text("start_heading", schema.Label("Heading"), schema.Max(120), schema.Section("Start")),
		schema.LongText("start_intro", schema.Label("Introduction"), schema.Max(300), schema.Section("Start")),
		schema.Group("steps", []*schema.Field{
			schema.Text("label", schema.Required, schema.Max(80)),
			schema.Text("command", schema.Max(200)),
			schema.LongText("note", schema.Max(300)),
		}, schema.Label("Steps"), schema.MaxItems(5), schema.Section("Start")),
		schema.RichText("beta", schema.Label("Note on the beta"), schema.Section("Start"), schema.Help("Where Pannier stands. The badge at the top leads here.")),
	},
	SEO: &schema.SEO{Description: "lede", Image: "shot_light", Type: seo.TypeWebPage},
}

// Starters are the sites pannier-new copies. The home page shows them,
// the lead one large, and /starters shows each with more.
var Starters = &schema.Collection{
	Name:     "starters",
	Icon:     "layout-template",
	Singular: "Starter",
	Drafts:   true,
	Fields: []*schema.Field{
		schema.Text("title", schema.Required, schema.Max(120), schema.Help("Such as “Fernhallow, a guesthouse that takes bookings”.")),
		schema.Slug("slug", "title", schema.Unique, schema.Sidebar, schema.Help("Its anchor on the Starters page.")),
		schema.Text("key", schema.Required, schema.Max(40), schema.Sidebar, schema.Help("The starter's name for pannier-new, such as fernhallow.")),
		schema.LongText("summary", schema.Required, schema.Max(300), schema.Help("A sentence or two, on the home page.")),
		schema.RichText("body", schema.Label("More"), schema.Help("What is in it, on the Starters page.")),
		schema.Text("command", schema.Max(200), schema.Help("The command that installs it.")),
		schema.Media("image", schema.Required, schema.Accept("image/*"), schema.UploadFolder("Starters"), schema.Help("Its home page, about 1360 by 900 pixels.")),
		schema.Boolean("lead", schema.Label("Show large"), schema.Sidebar, schema.Help("The home page shows this one large, above the others.")),
		schema.Integer("position", schema.Sidebar, schema.Help("Lists show starters from the lowest number up.")),
	},
	Columns: []string{"key", "lead", "position"},
	SEO:     &schema.SEO{Description: "summary", Image: "image"},
}

// Pages are the site's few pages of text, such as About and Privacy, at
// their path in a tree.
var Pages = &schema.Collection{
	Name:     "pages",
	Icon:     "file-text",
	Singular: "Page",
	Drafts:   true,
	Tree:     true,
	Fields: []*schema.Field{
		schema.Text("title", schema.Required, schema.Max(120)),
		schema.Slug("slug", "title", schema.Sidebar, schema.Help("Used in the page's address. Leave empty to make one from the title.")),
		schema.LongText("summary", schema.Max(240), schema.Help("A sentence under the title, and in search results.")),
		schema.RichText("body", schema.AllowImages, schema.UploadFolder("Pages")),
	},
	SEO: &schema.SEO{Description: "summary", Type: seo.TypeWebPage},
}

// site is the sidebar group of what surrounds the content.
const site = "Site"

// Pannier is installed in bootstrap.Options as a Laravel Go package.
var Pannier = pannier.MustNew(pannier.Config{
	Collections: []*schema.Collection{
		Home, Starters, Pages,
		menus.Collection().InGroup(site),
		redirects.Collection().InGroup(site),
		Settings.InGroup(site),
		Strings.InGroup(site),
	},
	Locales: []schema.Locale{{Code: "en", Label: "English"}},
	// The site serves the admin's pictures as they were uploaded (WebP,
	// sized for the largest place they are shown) and these variants
	// where a smaller file does: Pannier writes variants as JPEG or PNG
	// only.
	ImagePresets: []store.ImagePreset{
		{Name: "card", Width: 720, Fit: store.FitWithin, Quality: 72},
		{Name: "content", Width: 1200, Fit: store.FitWithin, Quality: 72},
	},
	Site: pannier.Site{
		Routes: map[string]pannier.Route{
			"home":  {Path: "/"},
			"pages": {Path: "{_path}"},
		},
		// The guides, the starters and the changelog, in the sitemap and
		// llms.txt beside the records.
		Pages: handlers.SitePages,
	},
	// The site's own content (ADR 0055): words and pictures an editor
	// changes in the admin, loaded by `go run . pannier:seed`. The
	// container runs it at every start: it brings in what changed in
	// seed/ and leaves every record an editor changed or deleted alone.
	Seeds: []pannier.Seed{{Name: "site", Files: seed.Files, Own: true}},
})
