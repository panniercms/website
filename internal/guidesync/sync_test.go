package guidesync

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Copying from a checkout takes the guides, security guides, pictures and
// changelog, leaves out the contributors' guides, removes what the source
// no longer has and keeps the site's own files.
func TestRunFromACheckout(t *testing.T) {
	src, site := t.TempDir(), t.TempDir()
	write := func(root, name, text string) {
		t.Helper()
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(src, "docs/api.md", "# API\n")
	write(src, "docs/ideas.md", "# Ideas\n")
	write(src, "docs/security/csp.md", "# CSP\n")
	write(src, "docs/images/a.webp", "x")
	write(src, "docs/adr/0001-x.md", "# ADR\n")
	write(src, "CHANGELOG.md", "# Changelog\n")
	// The site's module, which names Pannier, and what it held before.
	write(site, "go.mod", "module example.com/site\n\ngo 1.27\n")
	write(site, "guides/gone.md", "# Gone\n")
	write(site, "guides/first-site.md", "# Mine\n")
	write(site, "guides/source.json", `{"version": "v0.5.0", "files": ["gone.md"]}`)

	got, err := Copy(src, filepath.Join(site, "guides"), Source{Version: "v0.6.0", From: "test"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"CHANGELOG.md", "api.md", "images/a.webp", "security/csp.md"}
	if !slices.Equal(got.Files, want) {
		t.Errorf("copied %v, want %v", got.Files, want)
	}
	exists := func(name string) bool { _, err := os.Stat(filepath.Join(site, "guides", name)); return err == nil }
	for _, name := range want {
		if !exists(name) {
			t.Errorf("%s was not copied", name)
		}
	}
	if exists("ideas.md") || exists("adr/0001-x.md") {
		t.Error("a contributors' guide or an ADR was copied")
	}
	if exists("gone.md") || !exists("first-site.md") {
		t.Error("the old copy's file was kept, or the site's own was removed")
	}
	if s, err := Read(filepath.Join(site, "guides")); err != nil || s.Version != "v0.6.0" {
		t.Errorf("source.json: %+v, %v", s, err)
	}
}
