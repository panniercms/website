// Command site runs panniercms.com: Pannier's own website, built with
// Pannier, with its admin at /admin.
//
// With no arguments it serves the site. With a command name it runs that
// command, such as `go run . pannier:migrate` or `go run . site:guides`.
package main

import (
	laravel "go.laravel.com"

	"panniercms.com/site/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
