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
		{"compact blocks", "module example.com/app\nrequire(\n github.com/old/kogen-build v0.1.0\n github.com/KogenWorks/kogen-canon v1.0.0 // github.com/old/kogen-loop\n)\nreplace(\n github.com/old/kogen-loop => ../kogen-loop\n github.com/KogenAI/kogen-review => github.com/old/kogen-canon v1.0.0\n github.com/KogenWorks/kogen-doctor => /tmp/kogen-doctor\n)\nexclude(\n \"github.com/old/kogen-shaping/v2\" v2.0.0\n github.com/KogenAI/kogen-executor v1.0.0\n)\n", []pathFinding{{"go.mod", "github.com/old/kogen-build"}, {"go.mod", "github.com/old/kogen-loop"}, {"go.mod", "github.com/old/kogen-canon"}, {"go.mod", "github.com/old/kogen-shaping/v2"}}},
		{"single line parentheses", "module example.com/app\nrequire ( github.com/old/kogen-build v0.1.0 )\nreplace ( github.com/old/kogen-loop v1.0.0 => ../kogen-loop )\nexclude ( github.com/KogenAI/kogen-canon v0.0.1 )\nreplace github.com/old/kogen-doctor v1.0.0 => github.com/KogenWorks/kogen-canon v1.0.0\nrequire github.com/old/kogen-executor v1.0.0\nexclude github.com/KogenWorks/kogen-canon v1.0.0\n", []pathFinding{{"go.mod", "github.com/old/kogen-build"}, {"go.mod", "github.com/old/kogen-loop"}, {"go.mod", "github.com/KogenAI/kogen-canon"}, {"go.mod", "github.com/old/kogen-doctor"}, {"go.mod", "github.com/old/kogen-executor"}}},
		{"quoted local paths with parentheses", "module example.com/app\nreplace github.com/KogenWorks/kogen-canon => \"./kogen-loop/(work)\"\nreplace(\n github.com/KogenWorks/kogen-doctor => \"/tmp/kogen-canon/(work)\"\n)\nreplace ( github.com/KogenAI/kogen-review => \"../kogen-build/(work)\" )\n", nil},
		{"empty parentheses leave state clear", "module example.com/app\nrequire()\nreplace ( )\nexclude()\nrequire github.com/old/kogen-build v1.0.0\n", []pathFinding{{"go.mod", "github.com/old/kogen-build"}}},
		{"clean parentheses", "module example.com/app\nrequire(\n github.com/KogenWorks/kogen-canon v1.0.0\n)\nreplace(\n github.com/KogenAI/kogen-loop => /work/kogen-loop\n github.com/KogenWorks/kogen-canon => ../kogen-canon\n)\nexclude(\n github.com/KogenWorks/kogen-doctor v0.2.0\n)\nrequire ( github.com/KogenAI/kogen-review v1.0.0 )\nreplace ( github.com/KogenAI/kogen-setup => ./kogen-setup )\nexclude ( github.com/KogenAI/kogen-shaping v0.1.0 )\n", nil},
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
