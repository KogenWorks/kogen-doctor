package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestInspectPathsBOM(t *testing.T) {
	for _, tc := range []struct {
		name, mod string
		want      []pathFinding
	}{
		{"module", "module github.com/KogenAI/kogen-old\nrequire github.com/KogenAI/kogen-canon v0.1.0\n", []pathFinding{{"go.mod", "github.com/KogenAI/kogen-old"}, {"go.mod", "github.com/KogenAI/kogen-canon"}}},
		{"dependency", "require github.com/KogenAI/kogen-canon v0.1.0\n", []pathFinding{{"go.mod", "github.com/KogenAI/kogen-canon"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, prefix := range []struct{ name, value string }{{"plain", ""}, {"bom", "\xef\xbb\xbf"}} {
				t.Run(prefix.name, func(t *testing.T) {
					repo := filepath.Join(t.TempDir(), "kogen-doctor")
					if err := os.Mkdir(repo, 0700); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(filepath.Join(repo, "go.mod"), []byte(prefix.value+tc.mod), 0600); err != nil {
						t.Fatal(err)
					}
					has, got := inspectPaths(repo)
					if !has || !reflect.DeepEqual(got, tc.want) {
						t.Fatalf("inspectPaths got %v, %v; want true, %v", has, got, tc.want)
					}
				})
			}
		})
	}
}
