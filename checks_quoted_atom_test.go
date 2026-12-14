package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestChecksForRepoQuotedAtoms(t *testing.T) {
	base := []check{{Name: "test", Run: "mix test"}}
	credo := check{Name: "credo", Run: "mix credo --strict --format oneline"}
	declaredCredo := []check{base[0], {Name: "credo", Run: "custom"}}
	for _, tc := range []struct {
		name, mix      string
		declared, want []check
	}{
		{"double nil", `def deps, do: [{:"kogen_credo", "~> 0.1"}]`, nil, []check{credo}},
		{"single nil", `def deps, do: [{:'kogen_credo', "~> 0.1"}]`, nil, []check{credo}},
		{"double append", `:"kogen_credo"`, base, []check{base[0], credo}},
		{"single append", `:'kogen_credo'`, base, []check{base[0], credo}},
		{"empty declared", `:"kogen_credo"`, []check{}, []check{credo}},
		{"declared credo", `:'kogen_credo'`, declaredCredo, declaredCredo},
		{"ordinary string", `"kogen_credo"`, base, base},
		{"colon string", `":kogen_credo"`, base, base},
		{"long double", `:"kogen_credo_extra"`, base, base},
		{"long single", `:'kogen_credo_extra'`, base, base},
		{"preceding double colon", `::"kogen_credo"`, base, base},
		{"preceding single colon", `::'kogen_credo'`, base, base},
		{"comment", `# :"kogen_credo" :'kogen_credo'`, base, base},
		{"string", `' :"kogen_credo" '`, base, base},
		{"sigil", `~S/:"kogen_credo" and :'kogen_credo'/`, base, base},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := t.TempDir()
			if err := os.WriteFile(filepath.Join(repo, "mix.exs"), []byte(tc.mix), 0600); err != nil {
				t.Fatal(err)
			}
			if got := checksForRepo(repo, tc.declared); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
