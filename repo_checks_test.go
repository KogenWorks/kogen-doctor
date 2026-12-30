package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runGitForTest(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(
		os.Environ(),
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=Test",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test",
		"GIT_COMMITTER_EMAIL=test@example.com",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v: %s", args, err, out)
	}
	return string(out)
}

func TestRepoChecks(t *testing.T) {
	for _, tc := range []struct {
		name       string
		isGit      bool
		gitignore  string
		tracked    []string
		wantSubstr []string
		forbid     []string
	}{
		{
			name:      "non-git directory",
			isGit:     false,
			gitignore: "*.log\n",
			forbid:    []string{".kogen/runs/", ".kogen/intents/"},
		},
		{
			name:      "clean repository",
			isGit:     true,
			gitignore: ".kogen/runs/\n",
			forbid:    []string{".kogen/runs/", ".kogen/intents/"},
		},
		{
			name:       "missing runs ignore rule",
			isGit:      true,
			gitignore:  "*.log\n",
			wantSubstr: []string{".kogen/runs/"},
			forbid:     []string{".kogen/intents/"},
		},
		{
			name:       "tracked intents file",
			isGit:      true,
			gitignore:  ".kogen/runs/\n",
			tracked:    []string{".kogen/intents/sample/intent.md"},
			wantSubstr: []string{".kogen/intents/sample/intent.md"},
			forbid:     []string{".kogen/runs/"},
		},
		{
			name:       "both findings reported",
			isGit:      true,
			gitignore:  "*.log\n",
			tracked:    []string{".kogen/intents/sample/intent.md"},
			wantSubstr: []string{".kogen/runs/", ".kogen/intents/sample/intent.md"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := t.TempDir()
			files := map[string]string{
				"a.go":       "package a\n",
				".gitignore": tc.gitignore,
			}
			for _, rel := range tc.tracked {
				files[rel] = "# sample intent\n"
			}
			writeFiles(t, repo, files)
			if tc.isGit {
				runGitForTest(t, repo, "init", "-q", "--template=")
				runGitForTest(t, repo, "add", "a.go", ".gitignore")
				for _, rel := range tc.tracked {
					runGitForTest(t, repo, "add", "-f", rel)
				}
				runGitForTest(t, repo, "commit", "-q", "-m", "fixture")
			}

			findings, err := repoChecks(repo)
			if err != nil {
				t.Fatalf("got err=%v, want nil", err)
			}
			joined := strings.Join(findings, "\n")
			for _, want := range tc.wantSubstr {
				if !strings.Contains(joined, want) {
					t.Errorf("got findings %q, want substring %q", joined, want)
				}
			}
			for _, bad := range tc.forbid {
				if strings.Contains(joined, bad) {
					t.Errorf("got findings %q, want no substring %q", joined, bad)
				}
			}
			for _, rel := range tc.tracked {
				if _, err := os.Stat(filepath.Join(repo, filepath.FromSlash(rel))); err != nil {
					t.Errorf("got stat error %v for %s, want file preserved", err, rel)
				}
				tracked := strings.TrimSpace(runGitForTest(t, repo, "ls-files", "--", rel))
				if tracked != rel {
					t.Errorf("got tracked %q, want %q", tracked, rel)
				}
			}
		})
	}
}
