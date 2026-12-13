package main

import (
	"os"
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
		"internal/client.go": "package internal\nimport (\n _ \"kogen-loop\"\n _ \"github.com/old/kogen-loop/subpkg\"\n _ \"github.com/KogenAI/kogen-loop/subpkg\"\n _ \"github.com/KogenAI/kogen-build/pkg\"\n)\n// github.com/old/kogen-loop\nvar s = \"kogen-loop\"\n",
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
}

func TestOldImport(t *testing.T) {
	for _, tc := range []struct {
		path string
		old  bool
	}{
		{"github.com/old/kogen-canon/pkg", true},
		{"github.com/KogenWorks/kogen-doctor/kogen-canon/pkg", true},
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
