package main

import (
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
			features, err := findFeatures(repo, nil)
			if err != nil {
				t.Fatal(err)
			}
			var source strings.Builder
			if err := writeCanonSources(&source, repo, nil); err != nil {
				t.Fatal(err)
			}
			var texts strings.Builder
			for _, f := range features {
				texts.WriteString(f.Text)
				texts.WriteByte('\n')
			}
			for _, check := range []struct {
				text, marker string
				want         bool
			}{
				{source.String(), "TRACKED", true}, {source.String(), "PUBLIC", true},
				{source.String(), "SECRET", !tc.git}, {source.String(), "HIDDEN", !tc.git}, {source.String(), "PRIVATE", false},
				{texts.String(), "TRACKED FEATURE", true}, {texts.String(), "PUBLIC FEATURE", true},
				{texts.String(), "SECRET FEATURE", !tc.git}, {texts.String(), "HIDDEN FEATURE", !tc.git}, {texts.String(), "PRIVATE FEATURE", false},
			} {
				if got := strings.Contains(check.text, check.marker); got != check.want {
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
	features, err := findFeatures(repo, nil)
	if err != nil {
		t.Fatal(err)
	}
	var source strings.Builder
	if err := writeCanonSources(&source, repo, nil); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(source.String(), "SECRET SOURCE") || !strings.Contains(source.String(), "PUBLIC SOURCE") {
		t.Fatalf("sources: %s", source.String())
	}
	if len(features) != 1 || features[0].Text != "PUBLIC FEATURE" {
		t.Fatalf("features: %+v", features)
	}
}

func TestIgnoreLookupFailureClosesReviews(t *testing.T) {
	repo := t.TempDir()
	writeFiles(t, repo, map[string]string{".git/placeholder": "", "README.md": "## Principles\n", "a.feature": "Feature: A", "a.go": "package a"})
	bin := t.TempDir()
	writeFiles(t, bin, map[string]string{"git": "#!/bin/sh\nexit 2\n", "kogen-canon": "#!/bin/sh\nif [ \"$1\" = rules ]; then echo rule; fi\n"})
	for _, name := range []string{"git", "kogen-canon"} {
		if err := os.Chmod(filepath.Join(bin, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)
	for _, report := range []string{func() string {
		var b strings.Builder
		renderReview(&b, reviewPrinciples(t.Context(), repo, nil))
		return b.String()
	}(), func() string {
		var b strings.Builder
		renderCanon(&b, reviewCanon(t.Context(), repo, nil))
		return b.String()
	}()} {
		if !strings.Contains(report, "Review failed; no judgment was made") {
			t.Fatalf("report: %s", report)
		}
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
	features, err := findFeatures(repo, nil)
	if err != nil {
		t.Fatal(err)
	}
	var source strings.Builder
	if err := writeCanonSources(&source, repo, nil); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(source.String(), "GLOBAL") || strings.Contains(source.String(), "INFO") || !strings.Contains(source.String(), "PUBLIC") {
		t.Fatalf("sources: %s", source.String())
	}
	if len(features) != 1 || features[0].Text != "PUBLIC FEATURE" {
		t.Fatalf("features: %+v", features)
	}
}
