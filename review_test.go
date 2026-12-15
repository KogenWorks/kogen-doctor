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
func TestReviewPrinciplesFailures(t *testing.T) {
	repo := project(t, "commands:\n  checks:\n    - name: ok\n      run: 'true'\n")
	writeFiles(t, repo, map[string]string{"README.md": "principles", "a.feature": "Feature: A"})
	for _, models := range []string{"", "models:\n  shape: {executor: claude-code, model: claude-sonnet-5-5, effort: high}\n", "models:\n  review: {executor: not-supported, model: unused, effort: high}\n"} {
		if models != "" {
			writeFiles(t, repo, map[string]string{".kogen/models.yaml": models})
		}
		review := reviewPrinciples(t.Context(), repo, nil)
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
			review := reviewPrinciples(t.Context(), repo, nil)
			if review.Skipped == "" || review.Problem != "" {
				t.Fatalf("%+v", review)
			}
		})
	}
}
func TestFindFeaturesSymlinkRoot(t *testing.T) {
	repo := t.TempDir()
	writeFiles(t, repo, map[string]string{"pkg/a.feature": "A", ".kogen/local/private.feature": "secret", ".kogen/public.feature": "B"})
	link := filepath.Join(t.TempDir(), "repo")
	if err := os.Symlink(repo, link); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, root string
		scope      reviewScope
		want       []featureFile
	}{
		{"physical", repo, nil, []featureFile{{".kogen/public.feature", "B"}, {"pkg/a.feature", "A"}}},
		{"symlink", link, nil, []featureFile{{".kogen/public.feature", "B"}, {"pkg/a.feature", "A"}}},
		{"scoped", link, reviewScope{".kogen"}, []featureFile{{".kogen/public.feature", "B"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := findFeatures(tc.root, tc.scope)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
func TestReviewPrinciplesDoesNotFollowReadmeSymlink(t *testing.T) {
	for _, rootKind := range []string{"physical", "symlink"} {
		t.Run(rootKind, func(t *testing.T) {
			repo := t.TempDir()
			writeFiles(t, repo, map[string]string{".kogen/local/private.md": "secret", "a.feature": "Feature: A"})
			if err := os.Symlink(filepath.Join(repo, ".kogen/local/private.md"), filepath.Join(repo, "README.md")); err != nil {
				t.Fatal(err)
			}
			root := repo
			if rootKind == "symlink" {
				root = filepath.Join(t.TempDir(), "repo")
				if err := os.Symlink(repo, root); err != nil {
					t.Fatal(err)
				}
			}
			review := reviewPrinciples(t.Context(), root, nil)
			if review.Skipped != "no README.md with Room principles" || review.Problem != "" {
				t.Fatalf("unexpected review: %+v", review)
			}
		})
	}
}
