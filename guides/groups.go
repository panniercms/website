package guides

// Groups are the guides in the order the site lists them, grouped as
// Pannier's README groups them. A guide is named by its file in guides/
// without ".md" ("security/passkeys"). Every guide in the directory must be
// in a group, and every name here must be a guide: TestEveryGuideIsGrouped
// fails otherwise, so a release that adds or removes a guide is caught.
var Groups = []Group{
	{Title: "Start", Guides: []string{
		"first-site", "starters", "application", "collections", "upgrading",
	}},
	{Title: "Build a site or an application", Guides: []string{
		"api", "local-api", "hooks", "applications", "calendar-sync",
		"rich-text", "media", "links", "trees", "rules", "localisation",
		"seo", "menus", "strings", "forms", "preview",
	}},
	{Title: "The admin and teams", Guides: []string{
		"admin-layout", "dashboard", "duplicating", "comments", "workflows",
		"releases", "notifications", "ai", "permissions", "translating",
		"accessibility",
	}},
	{Title: "Run it", Guides: []string{
		"deploy", "system", "backups", "audit", "mail", "webhooks", "background",
		"payments", "agents",
	}},
	{Title: "Security", Guides: []string{
		"security/accounts", "security/passkeys", "security/two-step-sign-in",
		"security/cryptography", "security/csp", "security/preview",
		"security/forms", "security/webhooks",
	}},
}

// Group is a heading of the guides' list and the guides under it.
type Group struct {
	Title  string
	Guides []string
}
