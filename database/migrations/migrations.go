// Package migrations lists the application's own migrations.
//
// Pannier's tables come from the Pannier package, and collection tables
// from `pannier:migrate`, which plans changes from content/content.go. The
// site has no tables of its own.
package migrations

import "go.laravel.com/db"

// All lists the application's migrations.
var All = []db.Migration{}
