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
	writeFiles(t, repo, map[string]string{"README.md": "## Principles\n", "a.feature": "Feature: A"})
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
func TestRuleSections(t *testing.T) {
	for _, tc := range []struct{ name, readme, want string }{
		{"stops at same level", "# Shop\nintro\n## Principles\n- a\n## Install\nrun\n", "## Principles\n- a\n"},
		{"stops at higher level", "### Project rules\n- a\n## Install\nrun\n", "### Project rules\n- a\n"},
		{"keeps lower headings", "## Rules\n#### Prices\n- a\n", "## Rules\n#### Prices\n- a\n"},
		{"any case and level", "###### House RULES\n- a\n", "###### House RULES\n- a\n"},
		{"emphasised with underscores", "## __Principles__\n- a\n# Use\n## _Project rules_\n- b\n", "## __Principles__\n- a\n## _Project rules_\n- b\n"},
		{"several sections in order", "# Principles\n- a\n# Use\nrun\n## Rules\n- b", "# Principles\n- a\n## Rules\n- b"},
		{"adjacent sections", "## Rules\n- a\n## Principles\n- b\n", "## Rules\n- a\n## Principles\n- b\n"},
		{"byte order mark and CRLF", "\ufeff## Principles\r\n- a\r\n", "## Principles\r\n- a\r\n"},
		{"heading in backtick fence", "```markdown\n## Principles\n- a\n```\n", ""},
		{"heading in tilde fence", "~~~\n```\n## Principles\n~~~\n", ""},
		{"shorter marker does not close", "````\n```\n## Principles\n````\n", ""},
		{"fence does not end a section", "## Rules\n```sh\n# comment\n```\n- a\n## Use\n", "## Rules\n```sh\n# comment\n```\n- a\n"},
		{"inline code is no fence", "```a``` text\n## Rules\n", "## Rules\n"},
		{"word in text only", "# Shop\nWe have principles and rules.\n", ""},
		{"part of a word", "## Overrules\n## Principled\n## rules_engine\n", ""},
		{"empty", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := ruleSections(tc.readme); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
func TestReviewPrinciplesSkipped(t *testing.T) {
	const noRules = "README.md has no section on principles or rules. To run this review, add a heading such as `## Principles` to README.md and write the rules below it"
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"no features", map[string]string{"README.md": "## Principles\n"}, "no Gherkin feature files"},
		{"neither rules nor features", map[string]string{"README.md": "# Shop\n"}, "no Gherkin feature files"},
		{"no readme", map[string]string{"a.feature": "Feature: A\n"}, noRules},
		{"no rules section", map[string]string{"README.md": "principles\n", "a.feature": "Feature: A\n"}, noRules},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := t.TempDir()
			writeFiles(t, repo, tc.files)
			review := reviewPrinciples(t.Context(), repo, nil)
			if review.Skipped != tc.want || review.Problem != "" {
				t.Errorf("got %+v, want skipped %q", review, tc.want)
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
			writeFiles(t, repo, map[string]string{".kogen/local/private.md": "## Principles\n", "a.feature": "Feature: A"})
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
			if review.Skipped != noRulesReason || review.Problem != "" {
				t.Fatalf("unexpected review: %+v", review)
			}
		})
	}
}
