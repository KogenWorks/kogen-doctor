package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestCanonReviewFailures(t *testing.T) {
	repo := t.TempDir()
	bin := t.TempDir()
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	for _, tc := range []struct {
		name, script, checkProblem, want string
	}{
		{"no rules", `if [ "$1" = check ]; then echo 'sample: 0'; echo 'skipped a folder' >&2; fi`, "", "Code review not run: there are no rules for this repository."},
		{"check failure", `if [ "$1" = rules ]; then echo rule; else echo broken; exit 2; fi`, "canon check failed: exit status 2: broken", "Review failed"},
		{"status 1 without finding", `if [ "$1" = check ]; then echo 'sample: 0'; echo broken >&2; exit 1; fi`, "canon check failed: exit status 1: sample: 0\nbroken", "Code review not run"},
		{"missing role", `if [ "$1" = rules ]; then echo rule; else echo 'sample: 0'; fi`, "", "Review failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(bin, "kogen-canon"), []byte("#!/bin/sh\n"+tc.script+"\n"), 0700); err != nil {
				t.Fatal(err)
			}
			review := reviewCanon(t.Context(), repo, nil)
			var report strings.Builder
			renderCanon(&report, review)
			if review.CheckProblem != tc.checkProblem || len(review.Checks) != 0 || !strings.Contains(report.String(), tc.want) || strings.Contains(report.String(), "reported no canon violations") {
				t.Fatalf("got %+v\n%s\nwant check problem %q and %q", review, report.String(), tc.checkProblem, tc.want)
			}
		})
	}
}

func TestCanonReviewCheckFindings(t *testing.T) {
	repo := t.TempDir()
	bin := t.TempDir()
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	script := `#!/bin/sh
if [ "$1" = rules ]; then echo rule; exit 0; fi
printf '%s\n' 'go-test-fixed-sleep c_test.go:4 fixed sleep outside a condition-checking loop' 'duplicate-code-block a.go:3 same block as b.go:3' 'go-test-fixed-sleep: 1' 'duplicate-code-block: 1' 'rule finding: 3' 'rule: 0 extra' 'rule: 0'
printf 'rule\013finding: 4\n'
exit 1
`
	if err := os.WriteFile(filepath.Join(bin, "kogen-canon"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	got := reviewCanon(t.Context(), repo, nil).Checks
	want := []string{
		"go-test-fixed-sleep c_test.go:4 fixed sleep outside a condition-checking loop",
		"duplicate-code-block a.go:3 same block as b.go:3",
		"rule finding: 3",
		"rule: 0 extra",
		"rule\vfinding: 4",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("findings %q; expected %q", got, want)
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
