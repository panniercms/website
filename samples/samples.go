// Package samples holds the code the home page shows, as Go that compiles
// against the Pannier in go.mod: `go vet ./...` and the tests build it,
// and TestSamplesAreValid gives each to Pannier, so an example on the site
// never stops working after an upgrade. The page shows the lines between
// "// sample:start" and "// sample:end" of each file, without the
// indentation those lines share.
package samples

import (
	"embed"
	"fmt"
	"slices"
	"strings"

	"github.com/panniercms/pannier/schema"
)

//go:embed *.go
var files embed.FS

// Sample is an example the home page may show.
type Sample struct {
	// Name is what the home page's editor picks, File the name shown
	// above the code.
	Name, File string
	// Collections are what the code declares, for the test.
	Collections []*schema.Collection
}

// All are the examples, the default first.
var All = []Sample{
	{Name: "articles", File: "content.go", Collections: []*schema.Collection{Articles, Authors}},
	{Name: "rooms", File: "content.go", Collections: []*schema.Collection{Rooms}},
}

// Names lists the examples' names, for the home page's field.
func Names() []string {
	var names []string
	for _, s := range All {
		names = append(names, s.Name)
	}
	return names
}

// Find returns the example with this name, or the first.
func Find(name string) Sample {
	if i := slices.IndexFunc(All, func(s Sample) bool { return s.Name == name }); i >= 0 {
		return All[i]
	}
	return All[0]
}

// Code returns the lines of the example's file that the page shows.
func (s Sample) Code() (string, error) {
	data, err := files.ReadFile(s.Name + ".go")
	if err != nil {
		return "", err
	}
	text := string(data)
	_, rest, ok := strings.Cut(text, "// sample:start\n")
	if !ok {
		return "", fmt.Errorf("samples/%s.go has no // sample:start line", s.Name)
	}
	body, _, ok := strings.Cut(rest, "// sample:end")
	if !ok {
		return "", fmt.Errorf("samples/%s.go has no // sample:end line", s.Name)
	}
	return strings.TrimRight(body, "\n\t "), nil
}
