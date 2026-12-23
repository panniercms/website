package samples

import "github.com/panniercms/pannier/schema"

// sample:start
var Rooms = &schema.Collection{
	Name:   "rooms",
	Drafts: true, // saves stay off the site until published
	Fields: []*schema.Field{
		schema.Text("name", schema.Required),
		schema.Slug("slug", "name", schema.Unique),
		schema.RichText("description", schema.Localized),
		schema.Decimal("nightly_rate", 2),
		schema.Media("photo", schema.Accept("image/*")),
	},
}

// sample:end
