package main

import (
	"os"
	"path/filepath"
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
func TestReviewPrinciplesFailures(t *testing.T) {
	repo := project(t, "commands:\n  checks:\n    - name: ok\n      run: 'true'\n")
	writeFiles(t, repo, map[string]string{"README.md": "principles", "a.feature": "Feature: A"})
	for _, models := range []string{"", "models:\n  shape: {executor: claude-code, model: claude-sonnet-5-5, effort: high}\n", "models:\n  review: {provider: chatgpt, model: gpt-6.1-terra, effort: high}\n"} {
		if models != "" {
			writeFiles(t, repo, map[string]string{".kogen/models.yaml": models})
		}
		review := reviewPrinciples(repo, nil)
		if !strings.Contains(review.Problem, "review") {
			t.Fatalf("%+v", review)
		}
	}
}
func TestReviewPrinciplesSkipped(t *testing.T) {
	for name, files := range map[string]map[string]string{"no features": {"README.md": "Room principles\n"}, "no readme": {"a.feature": "Feature: A\n"}} {
		t.Run(name, func(t *testing.T) {
			repo := t.TempDir()
			writeFiles(t, repo, files)
			review := reviewPrinciples(repo, nil)
			if review.Skipped == "" || review.Problem != "" {
				t.Fatalf("%+v", review)
			}
		})
	}
}
