package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestReviewFileFiltering(t *testing.T) {
	for _, tc := range []struct {
		name string
		git  bool
	}{{"git", true}, {"without git", false}} {
		t.Run(tc.name, func(t *testing.T) {
			repo := t.TempDir()
			if tc.git {
				cmd := exec.Command("git", "init", "-q", repo)
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("git init: %v: %s", err, out)
				}
			}
			writeFiles(t, repo, map[string]string{
				".gitignore": "secret*\n", "nested/.gitignore": "hidden*\n",
				"tracked.go": "TRACKED", "tracked.feature": "TRACKED FEATURE",
				"public.go": "PUBLIC", "public.feature": "PUBLIC FEATURE",
				"secret.go": "SECRET", "secret.feature": "SECRET FEATURE",
				"nested/hidden.go": "HIDDEN", "nested/hidden.feature": "HIDDEN FEATURE",
				".kogen/local/private.go": "PRIVATE", ".kogen/local/private.feature": "PRIVATE FEATURE",
			})
			if tc.git {
				cmd := exec.Command("git", "-C", repo, "add", "tracked.go", "tracked.feature")
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("git add: %v: %s", err, out)
				}
			}
			source := sourceText(t, repo, nil)
			for _, check := range []struct {
				marker string
				want   bool
			}{
				{"TRACKED", true}, {"PUBLIC", true}, {"SECRET", !tc.git}, {"HIDDEN", !tc.git}, {"PRIVATE", false}, {"FEATURE", false},
			} {
				if got := strings.Contains(source, check.marker); got != check.want {
					t.Errorf("contains %q: got %v, want %v", check.marker, got, check.want)
				}
			}
		})
	}
}

func TestNestedCheckoutIgnoreRules(t *testing.T) {
	repo := t.TempDir()
	for _, dir := range []string{repo, filepath.Join(repo, "nested")} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command("git", "init", "-q", dir).CombinedOutput(); err != nil {
			t.Fatalf("git init: %v: %s", err, out)
		}
	}
	writeFiles(t, repo, map[string]string{"nested/.gitignore": "secret*\n", "nested/secret.go": "SECRET SOURCE", "nested/secret.feature": "SECRET FEATURE", "nested/public.go": "PUBLIC SOURCE", "nested/public.feature": "PUBLIC FEATURE"})
	source := sourceText(t, repo, nil)
	if strings.Contains(source, "SECRET SOURCE") || !strings.Contains(source, "PUBLIC SOURCE") {
		t.Fatalf("sources: %s", source)
	}
}

func TestIgnoreLookupFailureClosesReviews(t *testing.T) {
	repo := t.TempDir()
	writeFiles(t, repo, map[string]string{".git/placeholder": "", "a.go": "package a", ".kogen/local/models.yaml": "models:\n  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n"})
	bin := t.TempDir()
	writeFiles(t, bin, map[string]string{"git": "#!/bin/sh\nexit 2\n", "agy": "#!/bin/sh\nexit 0\n"})
	if err := os.Chmod(filepath.Join(bin, "git"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(bin, "agy"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	var stdout, stderr bytes.Buffer
	code := run([]string{repo}, &stdout, &stderr)
	report := stdout.String()
	if code != 1 || !strings.Contains(report, "Review failed; no judgment was made: reading repository source:") || !strings.HasSuffix(report, "reviewed 0 of 0 parts\n") {
		t.Fatalf("code=%d report=%s stderr=%s", code, report, stderr.String())
	}
}

func TestGitStandardExcludes(t *testing.T) {
	repo := t.TempDir()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("XDG_CONFIG_HOME", home)
	if out, err := exec.Command("git", "init", "-q", repo).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	writeFiles(t, home, map[string]string{"git/ignore": "global*\n"})
	writeFiles(t, repo, map[string]string{".git/info/exclude": "info*\n", "global.go": "GLOBAL", "global.feature": "GLOBAL FEATURE", "info.go": "INFO", "info.feature": "INFO FEATURE", "public.go": "PUBLIC", "public.feature": "PUBLIC FEATURE"})
	source := sourceText(t, repo, nil)
	if strings.Contains(source, "GLOBAL") || strings.Contains(source, "INFO") || !strings.Contains(source, "PUBLIC") {
		t.Fatalf("sources: %s", source)
	}
}
