// Package guidesync copies Pannier's guides into the site's guides/
// directory: docs/*.md, docs/security/*.md, docs/images and CHANGELOG.md,
// from the Pannier module at the version in go.mod, or from a checkout.
// The site:guides command runs it; guides/source.json records what was
// copied, so the site can say which version it shows and link to GitHub at
// that version.
package guidesync

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"
)

// Module is Pannier's module path.
const Module = "github.com/panniercms/pannier"

// Excluded are the guides only contributors need, left out of the site.
var Excluded = []string{"ideas.md", "first-issues.md"}

// Source is guides/source.json: where the guides came from.
type Source struct {
	// Version is Pannier's version in go.mod, which links to GitHub use.
	Version string `json:"version"`
	// From says where the files were copied from: the module at Version,
	// or a checkout with its git description.
	From string `json:"from"`
	// Copied is the day the files were copied.
	Copied string `json:"copied"`
	// Files are the files copied, relative to guides/, so the next run
	// removes those the source no longer has and leaves the site's own.
	Files []string `json:"files"`
}

// Options say what to copy where.
type Options struct {
	// Root is the site's module directory, which holds go.mod and guides/.
	Root string
	// From is a Pannier checkout to copy from instead of the module.
	From string
	// Now is the time of the copy.
	Now time.Time
}

// Run copies the guides and returns what it wrote.
func Run(opt Options) (Source, error) {
	version, dir, err := moduleVersion(opt.Root)
	if err != nil {
		return Source{}, err
	}
	src := Source{Version: version, From: "module " + Module + "@" + version, Copied: opt.Now.UTC().Format("2006-01-02")}
	if opt.From != "" {
		dir, err = filepath.Abs(opt.From)
		if err != nil {
			return Source{}, err
		}
		src.From = "checkout " + describe(dir)
	}
	return Copy(dir, filepath.Join(opt.Root, "guides"), src)
}

// Copy copies the guides of the Pannier tree at dir into out and writes
// out/source.json from src. Files an earlier copy made that dir no longer
// has are removed; the site's own files in out are left.
func Copy(dir, out string, src Source) (Source, error) {
	if _, err := os.Stat(filepath.Join(dir, "docs")); err != nil {
		return Source{}, fmt.Errorf("%s has no docs directory: give --from a Pannier checkout", dir)
	}
	files, err := collect(dir)
	if err != nil {
		return Source{}, err
	}
	old, _ := Read(out)
	for _, f := range old.Files {
		if !slices.Contains(files, f) {
			if err := os.Remove(filepath.Join(out, f)); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return Source{}, err
			}
		}
	}
	for _, f := range files {
		from := filepath.Join(dir, "docs", f)
		if f == "CHANGELOG.md" {
			from = filepath.Join(dir, f)
		}
		if err := copyFile(from, filepath.Join(out, f)); err != nil {
			return Source{}, err
		}
	}
	src.Files = files
	data, err := json.MarshalIndent(src, "", "  ")
	if err != nil {
		return Source{}, err
	}
	return src, os.WriteFile(filepath.Join(out, "source.json"), append(data, '\n'), 0o644)
}

// Read reads guides/source.json in dir.
func Read(dir string) (Source, error) {
	var s Source
	data, err := os.ReadFile(filepath.Join(dir, "source.json"))
	if err != nil {
		return s, err
	}
	return s, json.Unmarshal(data, &s)
}

// collect lists the files to copy, relative to guides/.
func collect(dir string) ([]string, error) {
	var files []string
	for _, pattern := range []string{"docs/*.md", "docs/security/*.md", "docs/images/*"} {
		matches, err := filepath.Glob(filepath.Join(dir, pattern))
		if err != nil {
			return nil, err
		}
		for _, m := range matches {
			rel, _ := filepath.Rel(filepath.Join(dir, "docs"), m)
			rel = filepath.ToSlash(rel)
			if info, err := os.Stat(m); err != nil || info.IsDir() || slices.Contains(Excluded, rel) {
				continue
			}
			files = append(files, rel)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "CHANGELOG.md")); err != nil {
		return nil, fmt.Errorf("%s has no CHANGELOG.md", dir)
	}
	files = append(files, "CHANGELOG.md")
	sort.Strings(files)
	return files, nil
}

// moduleVersion returns Pannier's version in go.mod and the directory the
// module cache holds it in, downloading it if needed.
func moduleVersion(root string) (version, dir string, err error) {
	run := func(args ...string) ([]byte, error) {
		cmd := exec.Command("go", args...)
		cmd.Dir = root
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("go %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
		}
		return out, nil
	}
	out, err := run("list", "-m", "-f", "{{.Version}}", Module)
	if err != nil {
		return "", "", err
	}
	version = strings.TrimSpace(string(out))
	out, err = run("mod", "download", "-json", Module+"@"+version)
	if err != nil {
		return "", "", err
	}
	var mod struct{ Dir string }
	if err := json.Unmarshal(out, &mod); err != nil {
		return "", "", err
	}
	return version, mod.Dir, nil
}

// describe names a checkout's commit, such as v0.6.0-1-gdb88103, or says
// it has none.
func describe(dir string) string {
	out, err := exec.Command("git", "-C", dir, "describe", "--tags", "--match", "v*", "--always", "--dirty").Output()
	if err != nil {
		return "(not a git checkout)"
	}
	return strings.TrimSpace(string(out))
}

func copyFile(from, to string) error {
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	return os.WriteFile(to, data, 0o644)
}
