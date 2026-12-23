// Package routes holds the site's routes. Pannier adds its admin, API,
// robots.txt and the collections' sitemaps itself.
package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"panniercms.com/site/handlers"
)

// Web registers the site's pages, in Laravel Go's web group (sessions and
// CSRF for the admin, the edit bar for signed-in editors). A visitor who
// sends no cookie gets none back (handlers.Middleware).
func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", handlers.Home).Name("home")
	route.Get("/guides", handlers.Guides).Name("guides")
	route.Get("/guides/search", handlers.Search).Name("guides.search")
	route.Get("/guides/{name...}", handlers.Guide).Name("guides.show")
	route.Get("/changelog", handlers.Changelog).Name("changelog")
	route.Get("/changelog/{version}", handlers.Release).Name("changelog.release")
	route.Get("/starters", handlers.StartersPage).Name("starters")
	// The sitemap index and llms.txt list the guides beside the content.
	// They are here rather than in Bare, which Pannier's own come before;
	// the web group's cookies are dropped for them as for any
	// visitor's page.
	route.Get("/sitemap.xml", handlers.SitemapIndex).Name("sitemap")
	route.Get("/llms.txt", handlers.LLMsTxt).Name("llms")
	// Pages such as /about are at their path in the tree, so they are the
	// fallback, as in the starters; anything else gets the 404 page,
	// which offers search.
	route.Fallback(handlers.Page)
}

// Bare registers what needs no session at all: the site's files, the
// guides' pictures, the results of searching as one types, and the
// sitemap of the pages that are not records.
func Bare(route *routing.Router, cfg *config.Config) {
	route.Get("/assets/{file...}", handlers.Asset).Name("assets")
	route.Get("/guides/images/{file}", handlers.GuideImage).Name("guides.image")
	route.Get("/guides/search.json", handlers.SearchJSON).Name("guides.search.json")
	route.Get("/sitemap-site.xml", handlers.SiteSitemap).Name("sitemap.site")
	route.Get("/favicon.ico", handlers.Favicon).Name("favicon")
	route.Get("/apple-touch-icon.png", handlers.TouchIcon).Name("touch-icon")
}
