// Package commands holds the site's own console commands.
package commands

import (
	"context"
	"flag"
	"os"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"panniercms.com/site/internal/guidesync"
)

// All lists the site's commands.
var All = []laravel.Command{&Guides{}, &Pictures{}}

// Guides copies Pannier's guides into guides/: run it after moving go.mod
// to a new Pannier release, then commit guides/.
type Guides struct {
	from string
}

func (*Guides) Name() string { return "site:guides" }
func (*Guides) Description() string {
	return "Copy Pannier's guides and changelog into guides/, from the version in go.mod"
}

func (g *Guides) Flags(flags *flag.FlagSet) {
	flags.StringVar(&g.from, "from", "", "Copy from a Pannier checkout in this `directory` instead of the module")
}

func (g *Guides) Run(ctx context.Context, c *console.Console) error {
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	src, err := guidesync.Run(guidesync.Options{Root: root, From: g.from, Now: time.Now()})
	if err != nil {
		return err
	}
	c.Successf("Copied %d files from %s into guides/ (links go to Pannier %s on GitHub).", len(src.Files), src.From, src.Version)
	c.Line("Run go test ./guides/... ./tests/... to check the groups and links, then commit guides/.")
	return nil
}
