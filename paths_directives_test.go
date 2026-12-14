package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestInspectPathsDirectives(t *testing.T) {
	for _, tc := range []struct {
		name, mod string
		want      []pathFinding
	}{
		{"single require", "module example.com/app\nrequire github.com/KogenAI/kogen-canon v0.1.0\nrequire github.com/KogenWorks/kogen-canon v1.0.0\n", []pathFinding{{"go.mod", "github.com/KogenAI/kogen-canon"}}},
		{"require block and comments", "module example.com/app\nrequire (\n github.com/old/kogen-loop/v2 v2.0.0 // indirect\n github.com/KogenWorks/kogen-canon v1.0.0 // github.com/old/kogen-build\n // github.com/old/kogen-build v1.0.0\n)\n", []pathFinding{{"go.mod", "github.com/old/kogen-loop/v2"}}},
		{"single replace", "module example.com/app\nreplace github.com/old/kogen-build v1.0.0 => github.com/old/kogen-canon v1.0.0\nreplace github.com/KogenWorks/kogen-canon => ../kogen-canon\n", []pathFinding{{"go.mod", "github.com/old/kogen-build"}, {"go.mod", "github.com/old/kogen-canon"}}},
		{"replace block", "module github.com/old/kogen-doctor\nreplace (\n github.com/old/kogen-loop => /tmp/kogen-canon\n github.com/KogenWorks/kogen-doctor => github.com/old/kogen-canon v1.0.0\n github.com/KogenWorks/kogen-canon => github.com/KogenWorks/kogen-canon v1.0.0\n // github.com/old/kogen-build => github.com/old/kogen-canon v1.0.0\n)\n", []pathFinding{{"go.mod", "github.com/old/kogen-doctor"}, {"go.mod", "github.com/old/kogen-loop"}, {"go.mod", "github.com/old/kogen-canon"}}},
		{"single exclude", "module example.com/app\nexclude github.com/KogenAI/kogen-canon v0.0.1\nexclude \"github.com/old/kogen-loop\" v1.0.0 // github.com/old/kogen-build\nexclude github.com/KogenWorks/kogen-canon v1.0.0\n", []pathFinding{{"go.mod", "github.com/KogenAI/kogen-canon"}, {"go.mod", "github.com/old/kogen-loop"}}},
		{"exclude block and comments", "module example.com/app\nexclude (\n \"github.com/old/kogen-shaping/v2\" v2.0.0 // indirect\n github.com/KogenWorks/kogen-canon v1.0.0 // github.com/old/kogen-build\n // github.com/old/kogen-build v1.0.0\n github.com/KogenAI/kogen-loop v1.0.0\n)\n", []pathFinding{{"go.mod", "github.com/old/kogen-shaping/v2"}}},
		{"clean excludes", "module example.com/app\n// exclude github.com/old/kogen-canon v1.0.0\nexclude github.com/KogenWorks/kogen-canon v1.0.0 // github.com/old/kogen-build\nexclude (\n github.com/KogenAI/kogen-loop v1.0.0\n // github.com/old/kogen-review v1.0.0\n)\n", nil},
		{"clean", "module example.com/app\n// require github.com/old/kogen-canon v1.0.0\nrequire github.com/KogenWorks/kogen-canon v1.0.0\nreplace github.com/KogenWorks/kogen-canon => ../kogen-canon\n", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := t.TempDir()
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
