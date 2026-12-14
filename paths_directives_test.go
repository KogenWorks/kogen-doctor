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
		{"quoted old module comment", "module \"github.com/KogenAI/kogen-canon\"//old\n", []pathFinding{{"go.mod", "github.com/KogenAI/kogen-canon"}}},
		{"unquoted old module comment", "module github.com/KogenAI/kogen-canon//old\n", []pathFinding{{"go.mod", "github.com/KogenAI/kogen-canon"}}},
		{"quoted current module comment", "module \"github.com/KogenWorks/kogen-canon\"//note\n", nil},
		{"unquoted current module comment", "module github.com/KogenWorks/kogen-canon//note\n", nil},
		{"spaced module comment", "module github.com/KogenAI/kogen-canon //old\n", []pathFinding{{"go.mod", "github.com/KogenAI/kogen-canon"}}},
		{"quoted slashes", "module \"github.com/old//kogen-canon\"//old\n", []pathFinding{{"go.mod", "github.com/old//kogen-canon"}}},
		{"single require", "module example.com/app\nrequire github.com/KogenAI/kogen-canon v0.1.0\nrequire github.com/KogenWorks/kogen-canon v1.0.0\n", []pathFinding{{"go.mod", "github.com/KogenAI/kogen-canon"}}},
		{"require block and comments", "module example.com/app\nrequire (\n github.com/old/kogen-loop/v2 v2.0.0 // indirect\n github.com/KogenWorks/kogen-canon v1.0.0 // github.com/old/kogen-build\n // github.com/old/kogen-build v1.0.0\n)\n", []pathFinding{{"go.mod", "github.com/old/kogen-loop/v2"}}},
		{"single replace", "module example.com/app\nreplace github.com/old/kogen-build v1.0.0 => github.com/old/kogen-canon v1.0.0\nreplace github.com/KogenWorks/kogen-canon => ../kogen-canon\n", []pathFinding{{"go.mod", "github.com/old/kogen-build"}, {"go.mod", "github.com/old/kogen-canon"}}},
		{"replace block", "module github.com/old/kogen-doctor\nreplace (\n github.com/old/kogen-loop => /tmp/kogen-canon\n github.com/KogenWorks/kogen-doctor => github.com/old/kogen-canon v1.0.0\n github.com/KogenWorks/kogen-canon => github.com/KogenWorks/kogen-canon v1.0.0\n // github.com/old/kogen-build => github.com/old/kogen-canon v1.0.0\n)\n", []pathFinding{{"go.mod", "github.com/old/kogen-doctor"}, {"go.mod", "github.com/old/kogen-loop"}, {"go.mod", "github.com/old/kogen-canon"}}},
		{"compact single replace", "module example.com/app\nreplace example.com/a v0.1.0=>github.com/KogenAI/kogen-canon v0.1.0\nreplace github.com/old/kogen-build=>example.com/b\nreplace github.com/old/kogen-loop v1.0.0=>github.com/old/kogen-review v1.0.0\nreplace example.com/c=>github.com/KogenWorks/kogen-canon\n", []pathFinding{{"go.mod", "github.com/KogenAI/kogen-canon"}, {"go.mod", "github.com/old/kogen-build"}, {"go.mod", "github.com/old/kogen-loop"}, {"go.mod", "github.com/old/kogen-review"}}},
		{"compact replace block", "module example.com/app\nreplace (\n example.com/a=>github.com/KogenAI/kogen-canon v0.1.0\n github.com/old/kogen-build v1.0.0=>github.com/old/kogen-loop v1.0.0\n github.com/old/kogen-review=>example.com/b\n github.com/KogenWorks/kogen-doctor=>github.com/KogenWorks/kogen-doctor v1.0.0\n)\n", []pathFinding{{"go.mod", "github.com/KogenAI/kogen-canon"}, {"go.mod", "github.com/old/kogen-build"}, {"go.mod", "github.com/old/kogen-loop"}, {"go.mod", "github.com/old/kogen-review"}}},
		{"compact local targets", "module example.com/app\nreplace github.com/KogenWorks/kogen-canon=>./kogen-canon\nreplace github.com/old/kogen-build=>/abs/kogen-canon\nreplace (\n github.com/KogenAI/kogen-loop v1.0.0=>../kogen-canon\n github.com/KogenAI/kogen-review=>/work/kogen-canon\n)\n", []pathFinding{{"go.mod", "github.com/old/kogen-build"}}},
		{"single exclude", "module example.com/app\nexclude github.com/KogenAI/kogen-canon v0.0.1\nexclude \"github.com/old/kogen-loop\" v1.0.0 // github.com/old/kogen-build\nexclude github.com/KogenWorks/kogen-canon v1.0.0\n", []pathFinding{{"go.mod", "github.com/KogenAI/kogen-canon"}, {"go.mod", "github.com/old/kogen-loop"}}},
		{"exclude block and comments", "module example.com/app\nexclude (\n \"github.com/old/kogen-shaping/v2\" v2.0.0 // indirect\n github.com/KogenWorks/kogen-canon v1.0.0 // github.com/old/kogen-build\n // github.com/old/kogen-build v1.0.0\n github.com/KogenAI/kogen-loop v1.0.0\n)\n", []pathFinding{{"go.mod", "github.com/old/kogen-shaping/v2"}}},
		{"clean excludes", "module example.com/app\n// exclude github.com/old/kogen-canon v1.0.0\nexclude github.com/KogenWorks/kogen-canon v1.0.0 // github.com/old/kogen-build\nexclude (\n github.com/KogenAI/kogen-loop v1.0.0\n // github.com/old/kogen-review v1.0.0\n)\n", nil},
		{"clean", "module example.com/app\n// require github.com/old/kogen-canon v1.0.0\nrequire github.com/KogenWorks/kogen-canon v1.0.0\nreplace github.com/KogenWorks/kogen-canon => ../kogen-canon\n", nil},
		{"compact blocks", "module example.com/app\nrequire(\n github.com/old/kogen-build v0.1.0\n github.com/KogenWorks/kogen-canon v1.0.0 // github.com/old/kogen-loop\n)\nreplace(\n github.com/old/kogen-loop => ../kogen-loop\n github.com/KogenAI/kogen-review => github.com/old/kogen-canon v1.0.0\n github.com/KogenWorks/kogen-doctor => /tmp/kogen-doctor\n)\nexclude(\n \"github.com/old/kogen-shaping/v2\" v2.0.0\n github.com/KogenAI/kogen-executor v1.0.0\n)\n", []pathFinding{{"go.mod", "github.com/old/kogen-build"}, {"go.mod", "github.com/old/kogen-loop"}, {"go.mod", "github.com/old/kogen-canon"}, {"go.mod", "github.com/old/kogen-shaping/v2"}}},
		{"single line parentheses", "module example.com/app\nrequire ( github.com/old/kogen-build v0.1.0 )\nreplace ( github.com/old/kogen-loop v1.0.0 => ../kogen-loop )\nexclude ( github.com/KogenAI/kogen-canon v0.0.1 )\nreplace github.com/old/kogen-doctor v1.0.0 => github.com/KogenWorks/kogen-canon v1.0.0\nrequire github.com/old/kogen-executor v1.0.0\nexclude github.com/KogenWorks/kogen-canon v1.0.0\n", []pathFinding{{"go.mod", "github.com/old/kogen-build"}, {"go.mod", "github.com/old/kogen-loop"}, {"go.mod", "" + "github.com/KogenAI/kogen-canon"}, {"go.mod", "github.com/old/kogen-doctor"}, {"go.mod", "github.com/old/kogen-executor"}}},
		{"quoted local paths with parentheses", "module example.com/app\nreplace github.com/KogenWorks/kogen-canon => \"./kogen-loop/(work)\"\nreplace(\n github.com/KogenWorks/kogen-doctor => \"/tmp/kogen-canon/(work)\"\n)\nreplace ( github.com/KogenAI/kogen-review => \"../kogen-build/(work)\" )\n", nil},
		{"empty parentheses leave state clear", "module example.com/app\nrequire()\nreplace ( )\nexclude()\nrequire github.com/old/kogen-build v1.0.0\n", []pathFinding{{"go.mod", "github.com/old/kogen-build"}}},
		{"clean parentheses", "module example.com/app\nrequire(\n github.com/KogenWorks/kogen-canon v1.0.0\n)\nreplace(\n github.com/KogenAI/kogen-loop => /work/kogen-loop\n github.com/KogenWorks/kogen-canon => ../kogen-canon\n)\nexclude(\n github.com/KogenWorks/kogen-doctor v0.2.0\n)\nrequire ( github.com/KogenAI/kogen-review v1.0.0 )\nreplace ( github.com/KogenAI/kogen-setup => ./kogen-setup )\nexclude ( github.com/KogenAI/kogen-shaping v0.1.0 )\n", nil},
		{"single tool", "module example.com/app\ntool github.com/KogenAI/kogen-canon\ntool \"github.com/old/kogen-loop/cmd/loop\" // github.com/old/kogen-build\ntool github.com/KogenWorks/kogen-canon\n", []pathFinding{{"go.mod", "github.com/KogenAI/kogen-canon"}, {"go.mod", "github.com/old/kogen-loop/cmd/loop"}}},
		{"tool block", "module example.com/app\ntool (\n github.com/old/kogen-build\n \"github.com/KogenAI/kogen-canon\" // github.com/old/kogen-review\n github.com/KogenWorks/kogen-doctor\n // github.com/old/kogen-loop\n)\n", []pathFinding{{"go.mod", "github.com/old/kogen-build"}, {"go.mod", "github.com/KogenAI/kogen-canon"}}},
		{"compact tools", "module example.com/app\ntool(\n github.com/old/kogen-build\n github.com/KogenWorks/kogen-canon\n)\ntool(github.com/old/kogen-loop)\ntool ( github.com/KogenAI/kogen-doctor )\ntool(github.com/KogenAI/kogen-loop)\n", []pathFinding{{"go.mod", "github.com/old/kogen-build"}, {"go.mod", "github.com/old/kogen-loop"}, {"go.mod", "github.com/KogenAI/kogen-doctor"}}},
		{"clean tools", "module example.com/app\n// tool github.com/old/kogen-canon\ntool github.com/KogenWorks/kogen-canon // github.com/old/kogen-build\ntool (\n github.com/KogenAI/kogen-loop/cmd/loop\n github.com/KogenWorks/kogen-doctor\n // github.com/old/kogen-review\n)\ntool(github.com/KogenWorks/kogen-canon)\ntool ( github.com/KogenWorks/kogen-doctor )\n", nil},
		{"missed replacement", "require (\n\texample.com/a v1.0.0)\n\nreplace example.com/b => github.com/KogenAI/kogen-canon v0.1.0\n", []pathFinding{{"go.mod", "github.com/KogenAI/kogen-canon"}}},
		{"require entry close", "require (\n github.com/old/kogen-build v1.0.0)\nreplace github.com/old/kogen-review => github.com/KogenAI/kogen-canon v0.1.0\nrequire github.com/old/kogen-loop v1.0.0\nexclude github.com/old/kogen-executor v1.0.0\ntool github.com/old/kogen-setup/cmd/setup\n", []pathFinding{{"go.mod", "github.com/old/kogen-build"}, {"go.mod", "github.com/old/kogen-review"}, {"go.mod", "github.com/KogenAI/kogen-canon"}, {"go.mod", "github.com/old/kogen-loop"}, {"go.mod", "github.com/old/kogen-executor"}, {"go.mod", "github.com/old/kogen-setup/cmd/setup"}}},
		{"replace entry close", "replace (\n github.com/old/kogen-build => github.com/old/kogen-shaping v1.0.0)\nrequire github.com/old/kogen-loop v1.0.0\nreplace github.com/old/kogen-review => github.com/KogenAI/kogen-canon v0.1.0\nexclude github.com/old/kogen-executor v1.0.0\ntool github.com/old/kogen-setup/cmd/setup\n", []pathFinding{{"go.mod", "github.com/old/kogen-build"}, {"go.mod", "github.com/old/kogen-shaping"}, {"go.mod", "github.com/old/kogen-loop"}, {"go.mod", "github.com/old/kogen-review"}, {"go.mod", "github.com/KogenAI/kogen-canon"}, {"go.mod", "github.com/old/kogen-executor"}, {"go.mod", "github.com/old/kogen-setup/cmd/setup"}}},
		{"exclude entry close", "exclude (\n github.com/old/kogen-build v1.0.0 )\ntool github.com/old/kogen-setup/cmd/setup\nrequire github.com/old/kogen-loop v1.0.0\nreplace github.com/old/kogen-review => github.com/KogenAI/kogen-canon v0.1.0\nexclude github.com/old/kogen-executor v1.0.0\n", []pathFinding{{"go.mod", "github.com/old/kogen-build"}, {"go.mod", "github.com/old/kogen-setup/cmd/setup"}, {"go.mod", "github.com/old/kogen-loop"}, {"go.mod", "github.com/old/kogen-review"}, {"go.mod", "github.com/KogenAI/kogen-canon"}, {"go.mod", "github.com/old/kogen-executor"}}},
		{"tool entry close", "tool (\n github.com/old/kogen-build/cmd/build)\nexclude github.com/old/kogen-executor v1.0.0\nrequire github.com/old/kogen-loop v1.0.0\nreplace github.com/old/kogen-review => github.com/KogenAI/kogen-canon v0.1.0\ntool github.com/old/kogen-setup/cmd/setup\n", []pathFinding{{"go.mod", "github.com/old/kogen-build/cmd/build"}, {"go.mod", "github.com/old/kogen-executor"}, {"go.mod", "github.com/old/kogen-loop"}, {"go.mod", "github.com/old/kogen-review"}, {"go.mod", "github.com/KogenAI/kogen-canon"}, {"go.mod", "github.com/old/kogen-setup/cmd/setup"}}},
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
