package content

import (
	"github.com/panniercms/pannier/schema"
	"github.com/panniercms/pannier/sitestrings"
)

// Strings are what the templates themselves say (ADR 0040), written here
// in English, which an editor may change under Site strings. A template
// shows one with {{str "name"}}; placeholders with {{str "found" "count" 3}}.
// A string added here works at once; `go run . pannier:migrate` gives it
// its column.
var Strings = sitestrings.Collection(
	sitestrings.String("skip_to_content", "Skip to the content", schema.Label("Skip link"), schema.Section("Every page"), schema.Help("The first link on every page, for keyboard users.")),
	sitestrings.String("menu", "Main", schema.Label("Menu's name"), schema.Section("Every page"), schema.Help("The main menu's name for screen readers.")),
	sitestrings.String("home_link", "Pannier, home", schema.Label("Logo's link"), schema.Section("Every page"), schema.Help("What screen readers say for the logo, which leads home.")),
	sitestrings.String("footer_menu", "More", schema.Section("Every page"), schema.Help("The footer menu's name for screen readers.")),
	sitestrings.String("beta_line", "Pannier is in beta ({version}), on Laravel Go, which is in beta too.", schema.Section("Every page"),
		schema.Help("At the foot of every page. {version} is the version the guides are for.")),
	sitestrings.String("copy", "Copy", schema.Section("Every page"), schema.Help("The button beside a command or code.")),
	sitestrings.String("copy_code", "the code", schema.Section("Every page"), schema.Help("After “Copy”, for screen readers: what it copies.")),
	sitestrings.String("try_demo", "Try the live demo", schema.Section("Home page"), schema.Help("The button that leads to the demo, when the home page has its address.")),
	sitestrings.String("copied", "Copied", schema.Section("Every page"), schema.Help("The button's word for a moment after a click.")),
	sitestrings.String("copied_notice", "Copied to the clipboard.", schema.Section("Every page"), schema.Help("What screen readers say after a copy.")),
	sitestrings.String("breadcrumb", "Breadcrumb", schema.Section("Every page"), schema.Help("The name screen readers give the links above a guide's title.")),

	sitestrings.String("guides", "Guides", schema.Section("Guides"), schema.Help("The guides' name in the header and above their list.")),
	sitestrings.String("guides_intro", "How to build with Pannier, from your first site to running it, as Pannier's own documentation has it.", sitestrings.Long, schema.Label("Guides, introduction"), schema.Section("Guides")),
	sitestrings.String("search_label", "Search the guides", schema.Section("Guides"), schema.Help("The search box's name and placeholder.")),
	sitestrings.String("search_button", "Search", schema.Section("Guides")),
	sitestrings.String("all_guides", "All guides", schema.Section("Guides"), schema.Help("The list's button on phones.")),
	sitestrings.String("on_this_page", "On this page", schema.Section("Guides")),
	sitestrings.String("previous", "Previous", schema.Section("Guides")),
	sitestrings.String("next", "Next", schema.Section("Guides")),
	sitestrings.String("pager", "Previous and next guide", schema.Section("Guides"), schema.Help("The name screen readers give the links at the foot of a guide.")),
	sitestrings.String("from_file", "From {file} in Pannier {version}.", schema.Section("Guides"), schema.Help("At the foot of a guide. {file} is its file in Pannier's repository.")),
	sitestrings.String("on_github", "Read or change it on GitHub", schema.Section("Guides")),

	sitestrings.String("search_title", "Search", schema.Label("Title"), schema.Section("Search")),
	sitestrings.String("search_intro", "Search every section of the guides.", schema.Label("Introduction"), schema.Section("Search")),
	sitestrings.String("found", "{count} sections found for “{query}”.", schema.Section("Search"), schema.Help("{count} is the number of sections, {query} what was searched for.")),
	sitestrings.String("found_one", "One section found for “{query}”.", schema.Section("Search")),
	sitestrings.String("found_none", "Nothing found for “{query}”. Try fewer words, or another word for it.", schema.Section("Search"), sitestrings.Long),
	sitestrings.String("corrected", "The guides do not have every word you typed, so these are for “{query}”.", schema.Label("Spelling"), schema.Section("Search"), sitestrings.Long,
		schema.Help("Above the results when a word was read as one the guides have.")),
	sitestrings.String("searching", "Results as you type", schema.Section("Search"), schema.Help("The name screen readers give the list that appears under the search box.")),
	sitestrings.String("see_all", "See every result", schema.Section("Search")),

	sitestrings.String("changelog", "Changelog", schema.Label("Title"), schema.Section("Changelog")),
	sitestrings.String("changelog_intro", "What each release of Pannier changed, and what to change when you upgrade. Newest first.", schema.Label("Introduction"), schema.Section("Changelog"), sitestrings.Long),
	sitestrings.String("released", "Released on {date}.", schema.Section("Changelog"), schema.Help("{date} is the release's date.")),
	sitestrings.String("releases", "Every release", schema.Section("Changelog"), schema.Help("Above the list of releases.")),

	sitestrings.String("starters_title", "Starters", schema.Label("Title"), schema.Section("Starters")),
	sitestrings.String("starters_intro", "A starter is a whole site you copy and make your own: collections, templates, styles and demo content. Nothing ties it to the starter afterwards.", schema.Label("Introduction"), schema.Section("Starters"), sitestrings.Long),
	sitestrings.String("install", "Install it", schema.Section("Starters"), schema.Help("Above a starter's command.")),

	sitestrings.String("not_found_title", "Page not found", schema.Label("Title"), schema.Section("Page not found")),
	sitestrings.String("not_found_text", "There is nothing at this address. It may have moved. Search the guides for what you were looking for:", schema.Label("Text"), schema.Section("Page not found"), sitestrings.Long),
	sitestrings.String("not_found_guess", "Sections that may be what you wanted:", schema.Label("Guesses"), schema.Section("Page not found"), schema.Help("Above the sections found from the words of the address.")),
	sitestrings.String("not_found_home", "Back to the home page", schema.Label("Link home"), schema.Section("Page not found")),
	sitestrings.String("preview_notice", "Preview: this page shows the working copy, which may not be published yet.", schema.Section("Every page"), sitestrings.Long),
)
