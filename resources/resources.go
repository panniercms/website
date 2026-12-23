// Package resources embeds the site's views and its public files (styles,
// script, fonts and logos), so the binary needs nothing beside it.
package resources

import (
	"embed"
	"io/fs"
)

//go:embed views
var views embed.FS

// Views are the files under resources/views.
var Views = mustSub(views, "views")

func mustSub(f fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(f, dir)
	if err != nil {
		panic(err)
	}
	return sub
}
