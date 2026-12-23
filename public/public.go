// Package public embeds the site's own files: its stylesheet and script,
// the fonts with their licences, and the logo. The site serves them at
// /assets/, with a version from their content so browsers keep them for a
// year and still get each change (handlers/assets.go).
package public

import "embed"

// Files are the files under public/.
//
//go:embed css js fonts img
var Files embed.FS
