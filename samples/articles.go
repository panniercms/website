package samples

import "github.com/panniercms/pannier/schema"

// Authors is what Articles' author field points at; the page does not show
// it.
var Authors = &schema.Collection{
	Name:   "authors",
	Fields: []*schema.Field{schema.Text("name", schema.Required)},
}

// sample:start
var Articles = &schema.Collection{
	Name:     "articles",
	Singular: "Article",
	Drafts:   true, // saves stay off the site until published
	Fields: []*schema.Field{
		schema.Text("title", schema.Required, schema.Max(200)),
		schema.Slug("slug", "title", schema.Unique),
		schema.RichText("body"),
		schema.Select("format", []string{"news", "feature"}),
		schema.Relation("author", "authors"),
	},
}

// sample:end
