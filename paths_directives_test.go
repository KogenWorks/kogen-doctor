package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestInspectPathsDirectives(t *testing.T) {
	noSection := map[string]bool{"old path only in attached comment": true, "local targets": true}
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
		{"reported quoted replacement", "replace (\n\tgithub.com/KogenAI/kogen-build v0.1.0 => \"./a//b\")\nrequire github.com/old/kogen-build v0.1.0\n", []pathFinding{{"go.mod", "github.com/old/kogen-build"}}},
		{"double quoted replacement and directives", "module example.com/app\nreplace (\n github.com/KogenAI/kogen-build v0.1.0 => \"./a\\\"//b\") // github.com/old/kogen-coordinator\nrequire github.com/old/kogen-build v0.1.0\nreplace github.com/old/kogen-review => github.com/old/kogen-canon v0.1.0\nexclude github.com/old/kogen-executor v0.1.0\ntool \"github.com/old//kogen-shaping/cmd/shaping\" // github.com/old/kogen-setup\n", []pathFinding{{"go.mod", "github.com/old/kogen-build"}, {"go.mod", "github.com/old/kogen-review"}, {"go.mod", "github.com/old/kogen-canon"}, {"go.mod", "github.com/old/kogen-executor"}, {"go.mod", "github.com/old//kogen-shaping/cmd/shaping"}}},
		{"backtick replacement and directives", "module example.com/app\nreplace (\n github.com/KogenAI/kogen-build v0.1.0 => `./a//b`) // github.com/old/kogen-coordinator\nrequire github.com/old/kogen-build v0.1.0\nreplace github.com/old/kogen-review => github.com/old/kogen-canon v0.1.0\nexclude github.com/old/kogen-executor v0.1.0\ntool `github.com/old//kogen-shaping/cmd/shaping` // github.com/old/kogen-setup\n", []pathFinding{{"go.mod", "github.com/old/kogen-build"}, {"go.mod", "github.com/old/kogen-review"}, {"go.mod", "github.com/old/kogen-canon"}, {"go.mod", "github.com/old/kogen-executor"}, {"go.mod", "github.com/old//kogen-shaping/cmd/shaping"}}},
		{"old path only in attached comment", "module example.com/app\ntool example.com/helper//github.com/old/kogen-build\n", nil},
		{"double relative single", "module example.com/app\nreplace github.com/KogenWorks/kogen-canon => \"../kogen-canon copy\"\n", nil},
		{"double relative block", "module example.com/app\nreplace (\n github.com/KogenWorks/kogen-canon => \"../kogen-canon copy\"\n)\n", nil},
		{"double absolute", "module example.com/app\nreplace github.com/KogenWorks/kogen-canon => \"/work/kogen-canon copy\"\nreplace (\n github.com/KogenAI/kogen-build => \"\\x2fwork/kogen-canon copy\"\n)\n", nil},
		{"backtick local", "module example.com/app\nreplace github.com/KogenWorks/kogen-canon => `../kogen-canon copy`\nreplace github.com/KogenAI/kogen-build => `/work/kogen-canon copy`\nreplace (\n github.com/KogenAI/kogen-loop => `../kogen-canon copy`\n github.com/KogenAI/kogen-review => `/work/kogen-canon copy`\n)\n", nil},
		{"obsolete targets and left operand", "module example.com/app\nreplace github.com/KogenWorks/kogen-canon => \"github.com/KogenAI/kogen-canon\" v0.1.0\nreplace (\n github.com/KogenAI/kogen-build => `github.com/old/kogen-build` v0.1.0\n github.com/old/kogen-loop => \"../kogen-canon copy\"\n)\n", []pathFinding{{"go.mod", "github.com/KogenAI/kogen-canon"}, {"go.mod", "github.com/old/kogen-build"}, {"go.mod", "github.com/old/kogen-loop"}}},
		{"double single", "require\"github.com/KogenAI/kogen-canon\" v1\nreplace\"github.com/old/kogen-build\"=>\"github.com/KogenAI/kogen-canon\" v1\nexclude\"github.com/old/kogen-loop\" v1\ntool\"github.com/KogenAI/kogen-canon/cmd\"\n", []pathFinding{{"go.mod", "github.com/KogenAI/kogen-canon"}, {"go.mod", "github.com/old/kogen-build"}, {"go.mod", "github.com/KogenAI/kogen-canon"}, {"go.mod", "github.com/old/kogen-loop"}, {"go.mod", "github.com/KogenAI/kogen-canon/cmd"}}},
		{"backtick single", "require`github.com/KogenAI/kogen-canon` v1\nreplace`github.com/old/kogen-build`=>`github.com/KogenAI/kogen-canon` v1\nexclude`github.com/old/kogen-loop` v1\ntool`github.com/KogenAI/kogen-canon/cmd`\n", []pathFinding{{"go.mod", "github.com/KogenAI/kogen-canon"}, {"go.mod", "github.com/old/kogen-build"}, {"go.mod", "github.com/KogenAI/kogen-canon"}, {"go.mod", "github.com/old/kogen-loop"}, {"go.mod", "github.com/KogenAI/kogen-canon/cmd"}}},
		{"double blocks", "require(\"github.com/KogenAI/kogen-canon\" v1)\nreplace(\n\"github.com/old/kogen-build\"=>\"github.com/KogenAI/kogen-canon\" v1\n)\nexclude(\"github.com/old/kogen-loop\" v1)\ntool(\"github.com/KogenAI/kogen-canon/cmd\")\n", []pathFinding{{"go.mod", "github.com/KogenAI/kogen-canon"}, {"go.mod", "github.com/old/kogen-build"}, {"go.mod", "github.com/KogenAI/kogen-canon"}, {"go.mod", "github.com/old/kogen-loop"}, {"go.mod", "github.com/KogenAI/kogen-canon/cmd"}}},
		{"backtick blocks", "require(`github.com/KogenAI/kogen-canon` v1)\nreplace(`github.com/old/kogen-build`=>`github.com/KogenAI/kogen-canon` v1)\nexclude(\n`github.com/old/kogen-loop` v1\n)\ntool(`github.com/KogenAI/kogen-canon/cmd`)\n", []pathFinding{{"go.mod", "github.com/KogenAI/kogen-canon"}, {"go.mod", "github.com/old/kogen-build"}, {"go.mod", "github.com/KogenAI/kogen-canon"}, {"go.mod", "github.com/old/kogen-loop"}, {"go.mod", "github.com/KogenAI/kogen-canon/cmd"}}},
		{"local targets", "replace\"example.com/old\"=>\"./kogen-canon\"\nreplace`example.com/old`=>`../kogen-canon`\nreplace\"example.com/old\"=>\"/work/kogen-canon\"\nreplace(\n`example.com/old`=>`./kogen-canon`\n\"example.com/old\"=>\"../kogen-canon\"\n`example.com/old`=>`/work/kogen-canon`\n)\n", nil},
		{"compact quoted old sources with local targets", "replace\"github.com/old/kogen-build\"=>\"./kogen-canon\"\nreplace(\n`github.com/old/kogen-loop`=>`../kogen-canon`\n\"github.com/old/kogen-review\"=>\"/work/kogen-canon\"\n)\n", []pathFinding{{"go.mod", "github.com/old/kogen-build"}, {"go.mod", "github.com/old/kogen-loop"}, {"go.mod", "github.com/old/kogen-review"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := t.TempDir()
			if err := os.WriteFile(filepath.Join(repo, "go.mod"), []byte(tc.mod), 0600); err != nil {
				t.Fatal(err)
			}
			has, got := inspectPaths(repo)
			if has == noSection[tc.name] || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("inspectPaths got %v, %v; want %v, %v", has, got, !noSection[tc.name], tc.want)
			}
		})
	}
}

func TestInspectPathsSection(t *testing.T) {
	const app = "module example.com/app\n"
	for _, tc := range []struct {
		name, file, content string
		want                bool
	}{
		{"unrelated module", "go.mod", app + "require example.com/money v1.2.0\nreplace example.com/money => ../money\n", false},
		{"longer name", "go.mod", "module example.com/kogen-loop-tools\nrequire example.com/kogen-loop-tools v1.0.0\n", false},
		{"local replace targets", "go.mod", app + "replace example.com/runner => ../kogen-loop\nreplace example.com/setup => /work/kogen-setup\n", false},
		{"module", "go.mod", "module github.com/KogenAI/kogen-loop\n", true},
		{"require", "go.mod", app + "require github.com/KogenAI/kogen-loop v1.0.0\n", true},
		{"replace left side", "go.mod", app + "replace github.com/KogenAI/kogen-loop => ../loop\n", true},
		{"replace right side", "go.mod", app + "replace example.com/runner => github.com/KogenAI/kogen-loop v1.0.0\n", true},
		{"exclude", "go.mod", app + "exclude github.com/KogenAI/kogen-loop v1.0.0\n", true},
		{"tool", "go.mod", app + "tool github.com/KogenAI/kogen-loop/cmd/loop\n", true},
		{"import", "main.go", "package main\n\nimport _ \"github.com/KogenAI/kogen-loop/sys\"\n", true},
		{"folder name without module", "tools/kogen-setup/go.mod", "go 1.22\n", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := filepath.Join(t.TempDir(), "app")
			for name, content := range map[string]string{"go.mod": app, tc.file: tc.content} {
				path := filepath.Join(repo, name)
				if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(content), 0600); err != nil {
					t.Fatal(err)
				}
			}
			has, got := inspectPaths(repo)
			if has != tc.want || got != nil {
				t.Fatalf("inspectPaths got %v, %v; want %v, no findings", has, got, tc.want)
			}
		})
	}
}
