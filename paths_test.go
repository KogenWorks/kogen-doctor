package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func TestInspectPaths(t *testing.T) {
	repo := filepath.Join(t.TempDir(), "kogen-doctor")
	if err := os.MkdirAll(filepath.Join(repo, "internal"), 0700); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"go.mod":             "module github.com/KogenWorks/kogen-doctor\n\ngo 1.22\n",
		"internal/client.go": "package internal\nimport (\n _ \"kogen-loop\"\n _ \"github.com/old/kogen-loop/subpkg\"\n _ \"github.com/KogenAI/kogen-loop/subpkg\"\n _ \"github.com/KogenAI/kogen-build/pkg\"\n _ \"github.com/KogenAI/kogen-build/internal/kogen-canon\"\n _ \"github.com/KogenWorks/kogen-doctor/internal/kogen-canon\"\n)\n// github.com/old/kogen-loop\nvar s = \"kogen-loop\"\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(repo, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	has, got := inspectPaths(repo)
	want := []pathFinding{{"internal/client.go", "kogen-loop"}, {"internal/client.go", "github.com/old/kogen-loop/subpkg"}}
	if !has || !reflect.DeepEqual(got, want) {
		t.Fatalf("has=%v findings=%v", has, got)
	}
	if err := os.WriteFile(filepath.Join(repo, "go.mod"), []byte("module kogen-doctor\n"), 0600); err != nil {
		t.Fatal(err)
	}
	_, got = inspectPaths(repo)
	want = append([]pathFinding{{"go.mod", "kogen-doctor"}}, want...)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("findings=%v", got)
	}

	canon := filepath.Join(t.TempDir(), "kogen-canon")
	if err := os.MkdirAll(canon, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(canon, "go.mod"), []byte("module github.com/old/kogen-canon\n"), 0600); err != nil {
		t.Fatal(err)
	}
	has, got = inspectPaths(canon)
	want = []pathFinding{{"go.mod", "github.com/old/kogen-canon"}}
	if !has || !reflect.DeepEqual(got, want) {
		t.Fatalf("has=%v findings=%v, want true %v", has, got, want)
	}

	for _, tc := range []struct {
		name, checkout, module string
		flagged                bool
	}{
		{"current root", "kogen-loop", "github.com/KogenAI/kogen-loop", false},
		{"version suffix", "kogen-loop", "github.com/KogenAI/kogen-loop/v2", false},
		{"package suffix", "kogen-loop", "github.com/KogenAI/kogen-loop/pkg", false},
		{"loose prefix", "kogen-loop", "github.com/KogenAI/kogen-loopish/pkg", true},
		{"other component", "kogen-loop", "github.com/KogenAI/kogen-build/pkg", true},
		{"renamed stale version", "checkout", "github.com/old/kogen-loop/v2", true},
		{"renamed stale package", "checkout", "github.com/old/kogen-loop/subpkg", true},
		{"renamed current", "checkout", "github.com/KogenAI/kogen-loop/v2", false},
		{"renamed lookalike", "checkout", "github.com/old/kogen-loopish/pkg", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := filepath.Join(t.TempDir(), tc.checkout)
			if err := os.MkdirAll(repo, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(repo, "go.mod"), []byte("module "+tc.module+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			var want []pathFinding
			if tc.flagged {
				want = []pathFinding{{"go.mod", tc.module}}
			}
			has, got := inspectPaths(repo)
			wantSection := tc.name != "renamed lookalike"
			if has != wantSection || !reflect.DeepEqual(got, want) {
				t.Fatalf("inspectPaths = %v, %v, want %v, %v", has, got, wantSection, want)
			}
		})
	}
}

func TestInspectPathsDotRoot(t *testing.T) {
	for _, tc := range []struct {
		name, dir, module string
		section           bool
		want              []pathFinding
	}{
		{"mismatched component", "kogen-doctor", "example.com/thing", true, []pathFinding{{"go.mod", "example.com/thing"}}},
		{"matching component", "kogen-doctor", "github.com/KogenWorks/kogen-doctor", true, nil},
		{"non-component", "my-app", "example.com/my-app", false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := filepath.Join(t.TempDir(), tc.dir)
			if err := os.MkdirAll(repo, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(repo, "go.mod"), []byte("module "+tc.module+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			old, err := os.Getwd()
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Chdir(repo); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := os.Chdir(old); err != nil {
					t.Fatal(err)
				}
			})
			for _, root := range []string{".", repo} {
				has, got := inspectPaths(root)
				if has != tc.section || !reflect.DeepEqual(got, tc.want) {
					t.Errorf("inspectPaths(%q) = %v, %v, want %v, %v", root, has, got, tc.section, tc.want)
				}
			}
		})
	}
}

func TestInspectPathsSymlinkRoot(t *testing.T) {
	parent := t.TempDir()
	repo := filepath.Join(parent, "kogen-doctor")
	for _, dir := range []string{repo, filepath.Join(repo, "cli"), filepath.Join(repo, "linked")} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("git", "init", "-q", repo)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, output)
	}
	files := map[string]string{
		"kogen-doctor/go.mod":        "module example.com/thing\n",
		"kogen-doctor/cli/go.mod":    "module github.com/old/kogen-loop\n",
		"kogen-doctor/cli/main.go":   "package main\nimport _ \"github.com/old/kogen-canon/pkg\"\n",
		"kogen-doctor/.git/stale.go": "package stale\nimport _ \"github.com/old/kogen-loop\"\n",
		"outside.mod":                "module github.com/old/kogen-build\n",
		"outside.go":                 "package outside\nimport _ \"github.com/old/kogen-build\"\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(parent, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for link, target := range map[string]string{
		"root-link":                  "kogen-doctor",
		"kogen-doctor/linked/go.mod": "outside.mod",
		"kogen-doctor/cli/linked.go": "outside.go",
		"kogen-doctor/linked-dir":    "kogen-doctor/cli",
	} {
		if err := os.Symlink(filepath.Join(parent, target), filepath.Join(parent, link)); err != nil {
			t.Fatal(err)
		}
	}
	want := []pathFinding{{"cli/go.mod", "github.com/old/kogen-loop"}, {"go.mod", "example.com/thing"}, {"cli/main.go", "github.com/old/kogen-canon/pkg"}}
	for _, root := range []string{repo, filepath.Join(parent, "root-link")} {
		has, got := inspectPaths(root)
		if !has || !reflect.DeepEqual(got, want) {
			t.Errorf("inspectPaths(%q) = %v, %v, want true, %v", root, has, got, want)
		}
	}
}

func TestInspectPathsIgnoredCopies(t *testing.T) {
	repo := t.TempDir()
	cmd := exec.Command("git", "init", "-q", repo)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, output)
	}
	files := map[string]string{
		".gitignore":          "scratch/\n*.generated.go\n",
		"go.mod":              "module example.com/project\n",
		"scratch/go.mod":      "module github.com/old/kogen-loop\n",
		"scratch/old.go":      "package old\nimport _ \"github.com/old/kogen-build/pkg\"\n",
		"old.generated.go":    "package old\nimport _ \"github.com/old/kogen-canon/pkg\"\n",
		"kept.generated.go":   "package old\nimport _ \"github.com/old/kogen-loop/pkg\"\n",
		".kogen/local/go.mod": "module github.com/old/kogen-doctor\n",
		".kogen/local/old.go": "package old\nimport _ \"github.com/old/kogen-canon/pkg\"\n",
	}
	for name, content := range files {
		path := filepath.Join(repo, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	cmd = exec.Command("git", "-C", repo, "add", "-f", "kept.generated.go")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git add: %v: %s", err, output)
	}
	has, got := inspectPaths(repo)
	want := []pathFinding{{"kept.generated.go", "github.com/old/kogen-loop/pkg"}}
	if !has || !reflect.DeepEqual(got, want) {
		t.Fatalf("inspectPaths = %v, %v, want true, %v", has, got, want)
	}
}

func TestOldImport(t *testing.T) {
	for _, tc := range []struct {
		path string
		old  bool
	}{
		{"github.com/old/kogen-canon/pkg", true},
		{"github.com/KogenWorks/kogen-doctor/kogen-canon/pkg", false},
		{"github.com/old/kogen-canon", true},
		{"github.com/KogenWorks/kogen-canon", false},
		{"github.com/KogenWorks/kogen-canon/pkg/rules", false},
		{"github.com/example/kogen-canon-tools/pkg", false},
		{"github.com/example/canon/pkg", false},
		{"github.com/KogenWorks/kogen-doctor/pkg", false},
		{"github.com/KogenAI/kogen-doctor/pkg", true},
		{"github.com/KogenAI/kogen-loop/pkg", false},
		{"github.com/other/kogen-loop/pkg", true},
		{"example.com/unrelated", false},
	} {
		if got := oldImport(tc.path); got != tc.old {
			t.Errorf("%s: got %v, want %v", tc.path, got, tc.old)
		}
	}
}

func TestModuleInRenamedCheckout(t *testing.T) {
	repo := t.TempDir()
	if err := os.WriteFile(filepath.Join(repo, "go.mod"), []byte("module github.com/old/kogen-loop\n"), 0600); err != nil {
		t.Fatal(err)
	}
	has, got := inspectPaths(repo)
	want := []pathFinding{{"go.mod", "github.com/old/kogen-loop"}}
	if !has || !reflect.DeepEqual(got, want) {
		t.Fatalf("has=%v findings=%v", has, got)
	}
}

func TestCanonSubmoduleDeclarations(t *testing.T) {
	for _, tc := range []struct {
		path string
		old  bool
	}{
		{"github.com/old/kogen-canon/pkg", true},
		{"github.com/KogenWorks/kogen-canon/pkg", false},
	} {
		t.Run(tc.path, func(t *testing.T) {
			repo := filepath.Join(t.TempDir(), "kogen-canon")
			if err := os.MkdirAll(repo, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(repo, "go.mod"), []byte("module "+tc.path+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			has, findings := inspectPaths(repo)
			if !has {
				t.Fatal("module not inspected")
			}
			if tc.old && !reflect.DeepEqual(findings, []pathFinding{{"go.mod", tc.path}}) {
				t.Fatalf("findings=%v", findings)
			}
			if !tc.old && len(findings) != 0 {
				t.Fatalf("findings=%v", findings)
			}
		})
	}
}

func TestOtherComponentDeclaringCanonModule(t *testing.T) {
	repo := filepath.Join(t.TempDir(), "kogen-doctor")
	if err := os.MkdirAll(repo, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "go.mod"), []byte("module github.com/KogenWorks/kogen-canon\n"), 0600); err != nil {
		t.Fatal(err)
	}
	_, findings := inspectPaths(repo)
	if !reflect.DeepEqual(findings, []pathFinding{{"go.mod", "github.com/KogenWorks/kogen-canon"}}) {
		t.Fatalf("findings=%v", findings)
	}
}

func TestInspectPathsQuotedPathAdjacentToken(t *testing.T) {
	for _, tc := range []struct {
		name, quote, open, close string
	}{
		{"double single", "\"", " ", ""},
		{"backtick single", "`", " ", ""},
		{"double block", "\"", " (\n ", "\n)"},
		{"backtick block", "`", " (\n ", "\n)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := tc.quote
			mod := "module example.com/app\n" +
				"require" + tc.open + q + "github.com/old/kogen-canon" + q + "v0.1.0" + tc.close + "\n" +
				"replace" + tc.open + q + "github.com/old/kogen-setup" + q + "v0.1.0 => " + q + "github.com/old/kogen-doctor" + q + "v0.2.0" + tc.close + "\n" +
				"exclude" + tc.open + q + "github.com/old/kogen-loop" + q + "v0.1.0" + tc.close + "\n" +
				"tool" + tc.open + q + "github.com/old/kogen-loop/cmd/loop" + q + "extra" + tc.close + "\n"
			repo := t.TempDir()
			if err := os.WriteFile(filepath.Join(repo, "go.mod"), []byte(mod), 0600); err != nil {
				t.Fatal(err)
			}
			want := []pathFinding{
				{"go.mod", "github.com/old/kogen-canon"},
				{"go.mod", "github.com/old/kogen-setup"},
				{"go.mod", "github.com/old/kogen-doctor"},
				{"go.mod", "github.com/old/kogen-loop"},
				{"go.mod", "github.com/old/kogen-loop/cmd/loop"},
			}
			has, got := inspectPaths(repo)
			if !has || !reflect.DeepEqual(got, want) {
				t.Fatalf("inspectPaths got %v, %v; want true, %v", has, got, want)
			}
		})
	}
}
