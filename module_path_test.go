package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestModulePath(t *testing.T) {
	for _, tc := range []struct {
		name, data, want string
	}{
		{"compact double quoted", "module\"example.com/app\"\n", "example.com/app"},
		{"compact raw quoted", "module`example.com/app`\n", "example.com/app"},
		{"longer identifier", "modulex example.com/app\n", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := modulePath(tc.data); got != tc.want {
				t.Fatalf("modulePath got %q; want %q", got, tc.want)
			}
		})
	}
}

func TestModulePathBOM(t *testing.T) {
	got := modulePath("\xef\xbb\xbfmodule github.com/KogenWorks/kogen-canon\n")
	want := "github.com/KogenWorks/kogen-canon"
	if got != want {
		t.Fatalf("modulePath got %q; want %q", got, want)
	}
}

func TestInspectFactoredModules(t *testing.T) {
	for _, tc := range []struct {
		name, mod string
		want      []pathFinding
	}{
		{"reproduction", "module (\n\tgithub.com/KogenAI/kogen-canon\n)\n", []pathFinding{{"go.mod", "github.com/KogenAI/kogen-canon"}}},
		{"single compact", "module(github.com/KogenAI/kogen-doctor)//note", []pathFinding{{"go.mod", "github.com/KogenAI/kogen-doctor"}}},
		{"single quoted", "module ( \"github.com/KogenAI/kogen-canon\" )", []pathFinding{{"go.mod", "github.com/KogenAI/kogen-canon"}}},
		{"multiline quoted comments", "module ( // open\n \"github.com/KogenAI/kogen-canon\"//note\n) // close", []pathFinding{{"go.mod", "github.com/KogenAI/kogen-canon"}}},
		{"multiline raw", "module (\n `github.com/KogenAI/kogen-canon`\n)", []pathFinding{{"go.mod", "github.com/KogenAI/kogen-canon"}}},
		{"clean comments", "module ( // github.com/KogenAI/kogen-canon\n // github.com/KogenAI/kogen-doctor\n github.com/KogenWorks/kogen-canon // github.com/KogenAI/kogen-canon\n)", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := filepath.Join(t.TempDir(), "kogen-canon")
			if err := os.Mkdir(repo, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(repo, "go.mod"), []byte(tc.mod), 0600); err != nil {
				t.Fatal(err)
			}
			has, got := inspectPaths(repo)
			if !has || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("inspectPaths got %v, %v; want true, %v", has, got, tc.want)
			}
		})
	}
}
