package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestChecksForRepoHeredocSigilClosers(t *testing.T) {
	base := []check{{Name: "test", Run: "mix test"}}
	withCredo := []check{{Name: "test", Run: "mix test"}, {Name: "credo", Run: "mix credo --strict --format oneline"}}
	for _, sigil := range []string{"~s", "~S", "~DOC"} {
		for _, quotes := range []string{"\"\"\"", "'''"} {
			for _, tc := range []struct {
				name, body string
				want       []check
			}{
				{"midline", "  example " + quotes + " :kogen_credo\n  " + quotes, base},
				{"nonhorizontal", "\u00a0" + quotes + " :kogen_credo\n" + quotes, base},
				{"dependency", "  example " + quotes + " text\n  " + quotes + "\ndefp deps, do: [{:kogen_credo, \"~> 0.1\"}]", withCredo},
				{"column zero", "example\n" + quotes + "; :kogen_credo", withCredo},
				{"tab", "example\n\t" + quotes + "; :kogen_credo", withCredo},
				{"mixed", "example\n \t " + quotes + "; :kogen_credo", withCredo},
			} {
				t.Run(sigil+quotes+"/"+tc.name, func(t *testing.T) {
					repo := t.TempDir()
					mix := "@doc " + sigil + quotes + "\n" + tc.body + "\n"
					if err := os.WriteFile(filepath.Join(repo, "mix.exs"), []byte(mix), 0600); err != nil {
						t.Fatal(err)
					}
					if got := checksForRepo(repo, base); !reflect.DeepEqual(got, tc.want) {
						t.Fatalf("got %+v, want %+v", got, tc.want)
					}
				})
			}
		}
	}
}
