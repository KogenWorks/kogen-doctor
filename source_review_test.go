package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeFiles(t *testing.T, repo string, files map[string]string) {
	t.Helper()
	for name, data := range files {
		path := filepath.Join(repo, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
}

// sourceText returns everything the parts would send.
func sourceText(t *testing.T, repo string, scope reviewScope) string {
	t.Helper()
	parts, _, err := sourceParts(repo, scope)
	if err != nil {
		t.Fatal(err)
	}
	var text strings.Builder
	for _, part := range parts {
		text.Write(part.files)
	}
	return text.String()
}

func TestSourcePartBounds(t *testing.T) {
	type part struct {
		folders []string
		bytes   int
	}
	for _, tc := range []struct {
		name  string
		files map[string]int
		parts []part
		large []largeFile
	}{
		{name: "no source", files: map[string]int{"notes.md": 1, "work.feature": 1}},
		{name: "exactly the limit", files: map[string]int{"a": 150000, "b/c": 150000}, parts: []part{{[]string{".", "b"}, 300000}}},
		{name: "one byte over", files: map[string]int{"a": 150000, "b/c": 150001}, parts: []part{{[]string{"."}, 150000}, {[]string{"b"}, 150001}}},
		{name: "one file at the limit", files: map[string]int{"a": 300000, "b": 1}, parts: []part{{[]string{"."}, 300000}, {[]string{"."}, 1}}},
		{name: "one file above the limit", files: map[string]int{"a": 300001}, large: []largeFile{{"a", 300001}}},
		{name: "a large file ends no part", files: map[string]int{"d/a": 100000, "d/b": 300001, "d/c": 200000}, parts: []part{{[]string{"d"}, 300000}}, large: []largeFile{{"d/b", 300001}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := t.TempDir()
			for name, size := range tc.files {
				writeFiles(t, repo, map[string]string{name: strings.Repeat("x", size)})
			}
			parts, large, err := sourceParts(repo, nil)
			if err != nil {
				t.Fatal(err)
			}
			var got []part
			for _, p := range parts {
				got = append(got, part{p.folders, p.bytes})
			}
			if !reflect.DeepEqual(got, tc.parts) || !reflect.DeepEqual(large, tc.large) {
				t.Errorf("got parts %v and large %v, want %v and %v", got, large, tc.parts, tc.large)
			}
		})
	}
}

func TestSourcesSymlinkRoot(t *testing.T) {
	repo := t.TempDir()
	writeFiles(t, repo, map[string]string{"pkg/a.go": "A", ".kogen/local/private.go": "secret", ".kogen/public.yaml": "B"})
	link := filepath.Join(t.TempDir(), "repo")
	if err := os.Symlink(repo, link); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, root string
		scope      reviewScope
		want       string
	}{
		{"physical", repo, nil, "\nFile .kogen/public.yaml:\nB\n\nFile pkg/a.go:\nA\n"},
		{"symlink", link, nil, "\nFile .kogen/public.yaml:\nB\n\nFile pkg/a.go:\nA\n"},
		{"scoped", link, reviewScope{".kogen"}, "\nFile .kogen/public.yaml:\nB\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := sourceText(t, tc.root, tc.scope); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
