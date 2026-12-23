// Package seed holds the site's own content: the home page, the starters,
// About and Privacy, the menus, Site settings and the pictures, as JSON,
// Markdown and image files. `go run . pannier:seed` loads it into an empty
// database; after that the admin is where it changes, and running the seed
// again leaves what an editor changed alone (docs/starters.md, "A site's
// own content").
package seed

import "embed"

// Files are the seed's files, embedded so the binary needs nothing beside
// it.
//
//go:embed seed.json content media
var Files embed.FS
