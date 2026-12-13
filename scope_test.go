package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScope(t *testing.T) {
	repo := t.TempDir()
	writeFiles(t, repo, map[string]string{"pkg/a.go": "a", "pkg/deep/b.go": "b", "pkg-extra/c.go": "c", "other.go": "d"})
	scope, err := makeScope(repo, []string{"pkg", filepath.Join(repo, "other.go"), "pkg"})
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{"pkg/a.go": true, "pkg/deep/b.go": true, "pkg-extra/c.go": false, "other.go": true} {
		if got := scope.includes(repo, filepath.Join(repo, name)); got != want {
			t.Errorf("%s: got %v, want %v", name, got, want)
		}
	}
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Dir(outside), filepath.Join(repo, "escape")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{outside, "missing", "escape/outside"} {
		if _, err := makeScope(repo, []string{name}); err == nil {
			t.Errorf("got accepted %s, want rejection", name)
		}
	}
}
