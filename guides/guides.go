// Package guides holds Pannier's guides and changelog, copied from Pannier
// by `go run . site:guides` and embedded in the binary, and renders them.
// groups.go says in which order the site lists them.
package guides

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"image"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
	"sync"

	_ "golang.org/x/image/webp" // the guides' pictures are WebP

	"panniercms.com/site/internal/guidesync"
	"panniercms.com/site/internal/markdown"
	"panniercms.com/site/internal/search"
)

// Files are the guides as copied: *.md, security/*.md, images/ and
// CHANGELOG.md, with source.json.
//
//go:embed *.md security images source.json
var Files embed.FS

// Repository is Pannier's repository, where links to ADRs, source and
// other files lead, at the version the guides were copied from.
const Repository = "https://github.com/panniercms/pannier"

// Guide is one guide.
type Guide struct {
	// Name is its file without ".md": "forms", "security/passkeys".
	Name  string
	Group string
	Doc   *markdown.Doc
	// Prev and Next are the guides before and after it in the list.
	Prev, Next *Guide
}

// Path is the guide's address on the site.
func (g *Guide) Path() string { return "/guides/" + g.Name }

// File is the guide's file in Pannier's repository.
func (g *Guide) File() string { return "docs/" + g.Name + ".md" }

// GroupView is a group with its guides, for the list.
type GroupView struct {
	Title  string
	Guides []*Guide
}

// Release is one release's part of the changelog.
type Release struct {
	// Version is "0.6.0", Date "2026-12-22".
	Version, Date string
	Doc           *markdown.Doc
}

// Library is every guide, rendered, with the changelog and the search
// index.
type Library struct {
	Source   guidesync.Source
	Groups   []GroupView
	Releases []Release
	Index    *search.Index
	byName   map[string]*Guide
	images   map[string][2]int
}

// Guide returns the guide with this name, or nil.
func (l *Library) Guide(name string) *Guide { return l.byName[name] }

// All returns every guide, in the list's order.
func (l *Library) All() []*Guide {
	var all []*Guide
	for _, g := range l.Groups {
		all = append(all, g.Guides...)
	}
	return all
}

// Release returns the release with this version, or nil.
func (l *Library) Release(version string) *Release {
	for i := range l.Releases {
		if l.Releases[i].Version == version {
			return &l.Releases[i]
		}
	}
	return nil
}

// Version is the Pannier version the guides are for, such as "0.6".
func (l *Library) Version() string {
	v := strings.TrimPrefix(l.Source.Version, "v")
	if parts := strings.Split(v, "."); len(parts) >= 2 {
		return parts[0] + "." + parts[1]
	}
	return v
}

var (
	once    sync.Once
	library *Library
	loadErr error
)

// Load renders the embedded guides once and returns them.
func Load() (*Library, error) {
	once.Do(func() { library, loadErr = New(Files) })
	return library, loadErr
}

// MustLoad is Load for code that cannot go on without the guides.
func MustLoad() *Library {
	l, err := Load()
	if err != nil {
		panic(err)
	}
	return l
}

// Names lists the guides a directory holds, in no order: every .md file
// but the changelog.
func Names(files fs.FS) ([]string, error) {
	var names []string
	err := fs.WalkDir(files, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(p, ".md") || p == "CHANGELOG.md" {
			return nil
		}
		names = append(names, strings.TrimSuffix(p, ".md"))
		return nil
	})
	return names, err
}

// New renders the guides in files.
func New(files fs.FS) (*Library, error) {
	l := &Library{byName: map[string]*Guide{}, images: map[string][2]int{}}
	if data, err := fs.ReadFile(files, "source.json"); err == nil {
		if err := json.Unmarshal(data, &l.Source); err != nil {
			return nil, fmt.Errorf("guides/source.json: %w", err)
		}
	}
	if l.Source.Version == "" {
		return nil, fmt.Errorf("guides/source.json names no version: run go run . site:guides")
	}
	names, err := Names(files)
	if err != nil {
		return nil, err
	}
	if err := l.readImages(files); err != nil {
		return nil, err
	}
	var prev *Guide
	for _, group := range Groups {
		view := GroupView{Title: group.Title}
		for _, name := range group.Guides {
			if !slices.Contains(names, name) {
				return nil, fmt.Errorf("guides/groups.go names %q, which guides/ does not have", name)
			}
			src, err := fs.ReadFile(files, name+".md")
			if err != nil {
				return nil, err
			}
			base := path.Dir("docs/" + name + ".md")
			doc, err := markdown.Render(src, markdown.Options{Link: l.linker(base, names), Image: l.imager(base)})
			if err != nil {
				return nil, fmt.Errorf("%s.md: %w", name, err)
			}
			g := &Guide{Name: name, Group: group.Title, Doc: doc, Prev: prev}
			if prev != nil {
				prev.Next = g
			}
			prev = g
			l.byName[name] = g
			view.Guides = append(view.Guides, g)
		}
		l.Groups = append(l.Groups, view)
	}
	for _, name := range names {
		if l.byName[name] == nil {
			return nil, fmt.Errorf("guides/%s.md is in no group of guides/groups.go", name)
		}
	}
	if err := l.readChangelog(files, names); err != nil {
		return nil, err
	}
	l.Index = l.buildIndex()
	return l, nil
}

// linker rewrites a link in a file under base (a directory of Pannier's
// repository, such as "docs/security"): to another guide, to the
// changelog, to a picture of the guides, or to the file on GitHub at the
// guides' version.
func (l *Library) linker(base string, names []string) func(string) string {
	return func(dest string) string {
		return Resolve(base, dest, names, l.Source.Version)
	}
}

// Resolve is where a link written in the file at base leads on the site.
func Resolve(base, dest string, names []string, version string) string {
	if dest == "" || strings.HasPrefix(dest, "#") || strings.Contains(dest, "://") || strings.HasPrefix(dest, "mailto:") {
		return dest
	}
	p, frag, _ := strings.Cut(dest, "#")
	if frag != "" {
		frag = "#" + frag
	}
	repo := path.Clean(path.Join(base, p))
	switch name := strings.TrimSuffix(strings.TrimPrefix(repo, "docs/"), ".md"); {
	case repo == "CHANGELOG.md":
		return "/changelog" + frag
	case strings.HasPrefix(repo, "docs/images/"):
		return "/guides/images/" + strings.TrimPrefix(repo, "docs/images/")
	case strings.HasPrefix(repo, "docs/") && strings.HasSuffix(repo, ".md") && slices.Contains(names, name):
		return "/guides/" + name + frag
	}
	kind := "blob"
	if path.Ext(repo) == "" {
		kind = "tree"
	}
	if repo == "." {
		return Repository + "/tree/" + version
	}
	return Repository + "/" + kind + "/" + version + "/" + repo + frag
}

// imager gives a picture of the guides its address and size.
func (l *Library) imager(base string) func(string) (string, int, int) {
	return func(dest string) (string, int, int) {
		if strings.Contains(dest, "://") {
			return dest, 0, 0
		}
		repo := path.Clean(path.Join(base, dest))
		file := strings.TrimPrefix(repo, "docs/images/")
		size := l.images[file]
		if file == repo {
			return Resolve(base, dest, nil, l.Source.Version), 0, 0
		}
		return "/guides/images/" + file, size[0], size[1]
	}
}

func (l *Library) readImages(files fs.FS) error {
	entries, err := fs.ReadDir(files, "images")
	if err != nil {
		return nil
	}
	for _, e := range entries {
		data, err := fs.ReadFile(files, "images/"+e.Name())
		if err != nil {
			return err
		}
		if cfg, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil {
			l.images[e.Name()] = [2]int{cfg.Width, cfg.Height}
		}
	}
	return nil
}

var releaseHeading = regexp.MustCompile(`(?m)^## \[([0-9][^\]]*)\] - (\d{4}-\d{2}-\d{2})\s*$`)

// readChangelog splits CHANGELOG.md into its releases, leaving out
// Unreleased: the site shows what was released.
func (l *Library) readChangelog(files fs.FS, names []string) error {
	src, err := fs.ReadFile(files, "CHANGELOG.md")
	if err != nil {
		return err
	}
	marks := releaseHeading.FindAllSubmatchIndex(src, -1)
	// A release links to another by GitHub's anchor of its heading,
	// "#050---2026-12-20"; on the site each release has a page.
	pages := map[string]string{}
	for i, m := range marks {
		version, date := string(src[m[2]:m[3]]), string(src[m[4]:m[5]])
		page := "/changelog/" + version
		if i == 0 {
			page = "/changelog"
		}
		pages["#"+markdown.Slug("["+version+"] - "+date)] = page
	}
	base := l.linker(".", names)
	link := func(dest string) string {
		if page, ok := pages[dest]; ok {
			return page
		}
		return base(dest)
	}
	for i, m := range marks {
		end := len(src)
		if i+1 < len(marks) {
			end = marks[i+1][0]
		}
		version, date := string(src[m[2]:m[3]]), string(src[m[4]:m[5]])
		// Each release renders on its own page, its heading as the title.
		body := append([]byte("# "+version+"\n\n"), src[m[1]:end]...)
		doc, err := markdown.Render(body, markdown.Options{Link: link})
		if err != nil {
			return fmt.Errorf("CHANGELOG.md, %s: %w", version, err)
		}
		l.Releases = append(l.Releases, Release{Version: version, Date: date, Doc: doc})
	}
	if len(l.Releases) == 0 {
		return fmt.Errorf("CHANGELOG.md has no releases")
	}
	return nil
}

// buildIndex indexes every section of every guide.
func (l *Library) buildIndex() *search.Index {
	var docs []search.Doc
	for _, g := range l.All() {
		for _, s := range g.Doc.Sections {
			docs = append(docs, search.Doc{
				Guide: g.Doc.Title, Path: g.Path(), Section: s.Title, Anchor: s.ID,
				Text: s.Text, Code: s.Code,
			})
		}
	}
	return search.New(docs)
}
