// Package bootstrap configures the application, as in every Laravel Go app.
package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"

	"panniercms.com/site/commands"
	"panniercms.com/site/content"
	"panniercms.com/site/database/migrations"
	"panniercms.com/site/handlers"
	"panniercms.com/site/resources"
	"panniercms.com/site/routes"
)

// Options returns the application's configuration.
func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{content.Pannier},
		Routes: laravel.Routes{
			Web:    routes.Web,
			Bare:   routes.Bare,
			Health: "/up",
		},
		Middleware: handlers.Middleware,
		Views:      resources.Views,
		ViewFuncs:  handlers.ViewFuncs,
		Configure:  configure,
		Commands:   commands.All,
		Schedule:   commands.Schedule,
		Drivers:    []db.Driver{sqlite.Driver, postgres.Driver},
		Migrations: migrations.All,
	}
}

// configure fills in what an empty .env leaves out, so the site runs with
// no configuration at all.
func configure(cfg *config.Config, env *config.Env) {
	if cfg.Database.URL == "" {
		// SQLite in the storage directory: no database server needed.
		cfg.Database.URL = "sqlite:storage/site.sqlite"
	}
	if _, set := env.Lookup("APP_CIPHER"); !set {
		cfg.App.Cipher = crypt.AES256GCM
	}
}
