package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCanonReviewFailures(t *testing.T) {
	repo := t.TempDir()
	bin := t.TempDir()
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	for _, tc := range []struct{ name, script, problem, checkProblem string }{
		{"empty rules", `if [ "$1" = check ]; then echo 'sample: 0'; fi`, "no rules", ""},
		{"check failure", `if [ "$1" = rules ]; then echo rule; else echo broken; exit 2; fi`, "review", "canon check failed"},
		{"missing role", `if [ "$1" = rules ]; then echo rule; else echo 'sample: 0'; fi`, "review", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(bin, "kogen-canon"), []byte("#!/bin/sh\n"+tc.script+"\n"), 0700); err != nil {
				t.Fatal(err)
			}
			review := reviewCanon(repo, nil)
			var report strings.Builder
			renderCanon(&report, review)
			if !strings.Contains(review.Problem, tc.problem) || !strings.Contains(review.CheckProblem, tc.checkProblem) || !strings.Contains(report.String(), "Review failed") || strings.Contains(report.String(), "reported no canon violations") {
				t.Fatalf("%+v\n%s", review, report.String())
			}
		})
	}
}

func TestCanonSourcesSymlinkRoot(t *testing.T) {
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
			var got strings.Builder
			if err := writeCanonSources(&got, tc.root, tc.scope); err != nil {
				t.Fatal(err)
			}
			if got.String() != tc.want {
				t.Errorf("got %q, want %q", got.String(), tc.want)
			}
		})
	}
}
