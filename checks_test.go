package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestReportTail(t *testing.T) {
	for _, count := range []int{39, 40, 41, 65} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			var output strings.Builder
			for i := 1; i <= count; i++ {
				fmt.Fprintf(&output, "line-%d\n", i)
			}
			report := renderReport("repo", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), []checkResult{{Check: check{Name: "bad", Run: "command"}, ExitCode: 3, Output: output.String()}}, nil)
			start := 1
			if count > 40 {
				start = count - 39
			}
			for i := 1; i <= count; i++ {
				present := strings.Contains(report, fmt.Sprintf("\nline-%d\n", i))
				if present != (i >= start) {
					t.Errorf("line %d present=%v, report:\n%s", i, present, report)
				}
			}
			if !strings.HasSuffix(report, "passed 0 of 1\n") {
				t.Fatal(report)
			}
		})
	}
}
func TestRunCheck(t *testing.T) {
	repo := t.TempDir()
	t.Run("combined output and working directory", func(t *testing.T) {
		if err := os.WriteFile(filepath.Join(repo, "input"), []byte("from repo\n"), 0600); err != nil {
			t.Fatal(err)
		}
		r := runCheck(repo, check{Name: "bad", Run: "cat input; echo error >&2; exit 3"}, time.Second)
		if r.ExitCode != 3 || r.Output != "from repo\nerror\n" {
			t.Fatalf("%+v", r)
		}
	})
	t.Run("success", func(t *testing.T) {
		r := runCheck(repo, check{Run: "true"}, time.Second)
		if r.ExitCode != 0 {
			t.Fatalf("%+v", r)
		}
	})
	t.Run("timeout kills shell children", func(t *testing.T) {
		r := runCheck(repo, check{Run: "echo started; sleep 30; echo finished"}, 100*time.Millisecond)
		if r.ExitCode == 0 || !strings.Contains(r.Output, "started\n") || !strings.Contains(r.Output, "timed out") || strings.Contains(r.Output, "finished") {
			t.Fatalf("%+v", r)
		}
		if r.Duration > 5*time.Second {
			t.Fatalf("timeout did not promptly terminate children: %s", r.Duration)
		}
		report := renderReport(repo, time.Now(), []checkResult{r}, nil)
		if !strings.Contains(report, "timed out") || !strings.HasSuffix(report, "passed 0 of 1\n") {
			t.Fatal(report)
		}
	})
}
func project(t *testing.T, data string) string {
	t.Helper()
	repo := t.TempDir()
	if err := os.Mkdir(filepath.Join(repo, ".kogen"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, ".kogen", "project.yaml"), []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	return repo
}
func TestConfigErrors(t *testing.T) {
	for _, data := range []string{"version: 1\n", "commands: {}\n", "commands:\n  checks: []\n", "commands: ["} {
		repo := project(t, data)
		var stdout, stderr bytes.Buffer
		code := run([]string{repo}, &stdout, &stderr)
		if code != 2 || stdout.Len() != 0 || strings.Count(stderr.String(), "\n") != 1 || !strings.Contains(stderr.String(), "project.yaml") {
			t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
		}
	}
}
func TestUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"repo", "--out"}, {"repo", "--unknown", "file"}, {"--unknown"}, {"repo", "--out", "file", "extra"}} {
		var stdout, stderr bytes.Buffer
		if code := run(args, &stdout, &stderr); code != 2 || stdout.Len() != 0 || stderr.String() != "usage: kogen-doctor <repo-dir> [<path>...] [--out <file>]\n" {
			t.Fatalf("args=%v code=%d stdout=%q stderr=%q", args, code, stdout.String(), stderr.String())
		}
	}
}
func TestInvalidPathBeforeChecks(t *testing.T) {
	repo := project(t, "commands:\n  checks:\n    - name: mark\n      run: touch marker\n")
	var stdout, stderr bytes.Buffer
	out := filepath.Join(repo, "report")
	if code := run([]string{repo, "missing", "--out", out}, &stdout, &stderr); code != 2 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "missing") || strings.Count(stderr.String(), "\n") != 1 {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	for _, path := range []string{filepath.Join(repo, "marker"), out} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("unexpected file %s: %v", path, err)
		}
	}
}
func TestInvalidPathSpelling(t *testing.T) {
	repo := project(t, "commands:\n  checks:\n    - name: mark\n      run: touch marker\n")
	for _, name := range []string{"", "missing  file"} {
		var stdout, stderr bytes.Buffer
		out := filepath.Join(repo, "report")
		code := run([]string{repo, name, "--out", out}, &stdout, &stderr)
		if code != 2 || stdout.Len() != 0 || stderr.String() != "invalid path: "+name+"\n" {
			t.Fatalf("name=%q code=%d stdout=%q stderr=%q", name, code, stdout.String(), stderr.String())
		}
		for _, path := range []string{filepath.Join(repo, "marker"), out} {
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatalf("unexpected file %s: %v", path, err)
			}
		}
	}
}

func TestScopedRunKeepsWholeRepositoryChecks(t *testing.T) {
	repo := project(t, "commands:\n  checks:\n    - name: mark\n      run: touch marker\n")
	writeFiles(t, repo, map[string]string{"README.md": "principles", "selected/a.go": "package a", "outside.feature": "Feature: outside", "go.mod": "module github.com/old/kogen-loop\n"})
	bin := t.TempDir()
	canon := "#!/bin/sh\nprintf '%s\n' \"$*\" >> \"$CANON_LOG\"\nif [ \"$1\" = rules ]; then echo rules; fi\n"
	if err := os.WriteFile(filepath.Join(bin, "kogen-canon"), []byte(canon), 0700); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(t.TempDir(), "log")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("CANON_LOG", log)
	t.Setenv("OPENAI_API_KEY", "")
	var stdout, stderr bytes.Buffer
	code := run([]string{repo, "selected"}, &stdout, &stderr)
	calls, err := os.ReadFile(log)
	if err != nil || string(calls) != "rules "+repo+" --phase doctor\ncheck "+repo+"\n" {
		t.Fatalf("canon calls=%q err=%v", calls, err)
	}
	if _, err := os.Stat(filepath.Join(repo, "marker")); err != nil {
		t.Fatal(err)
	}
	if code != 1 || !strings.Contains(stdout.String(), "Not run: no Gherkin feature files") || !strings.Contains(stdout.String(), "github.com/old/kogen-loop") {
		t.Fatalf("code=%d stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
}

func TestOutputWrittenAfterAllChecks(t *testing.T) {
	// Both commands must see the old report, and the second must run despite
	// the first failing. This also establishes configured execution order.
	repo := project(t, "commands:\n  checks:\n    - name: first\n      run: 'test \"$(cat report.md)\" = old && echo first > marker; exit 3'\n    - name: second\n      run: 'test \"$(cat report.md)\" = old && test \"$(cat marker)\" = first'\n")
	out := filepath.Join(repo, "report.md")
	if err := os.WriteFile(out, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := run([]string{repo, "--out", out}, &stdout, &stderr)
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if code != 0 || stdout.Len() != 0 || stderr.Len() != 0 || !strings.HasSuffix(string(data), "passed 1 of 2\n") {
		t.Fatalf("code=%d stdout=%q stderr=%q report=%s", code, stdout.String(), stderr.String(), data)
	}
}
func TestOutputWriteFailure(t *testing.T) {
	repo := project(t, "commands:\n  checks:\n    - name: mark\n      run: touch marker\n")
	var stdout, stderr bytes.Buffer
	code := run([]string{repo, "--out", filepath.Join(repo, "absent", "report.md")}, &stdout, &stderr)
	if code != 1 || strings.Count(stderr.String(), "\n") != 1 {
		t.Fatalf("code=%d stderr=%q", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(repo, "marker")); err != nil {
		t.Fatal("check did not run before write failure:", err)
	}
}
func TestChecksForRepo(t *testing.T) {
	base := []check{{Name: "ok", Run: "true"}}
	credo := check{Name: "credo", Run: "mix credo --strict --format oneline"}
	for _, tc := range []struct {
		name       string
		mix        string
		unreadable bool
		declared   []check
		want       []check
	}{
		{name: "missing", declared: base, want: base},
		{name: "other dependency", mix: "[{:credo, \"~> 1.7\"}]", declared: base, want: base},
		{name: "name without colon", mix: "# kogen_credo is not used", declared: base, want: base},
		{name: "dependency", mix: "[{:kogen_credo, \"~> 0.1\"}]", declared: base, want: append(append([]check{}, base...), credo)},
		{name: "literal substring in comment", mix: "# :kogen_credo", declared: base, want: append(append([]check{}, base...), credo)},
		{name: "unreadable", unreadable: true, declared: base, want: base},
		{name: "declared credo", mix: ":kogen_credo", declared: []check{base[0], {Name: "credo", Run: "echo declared"}}, want: []check{base[0], {Name: "credo", Run: "echo declared"}}},
		{name: "exact name match", mix: ":kogen_credo", declared: []check{{Name: "Credo", Run: "true"}}, want: []check{{Name: "Credo", Run: "true"}, credo}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := t.TempDir()
			path := filepath.Join(repo, "mix.exs")
			if tc.unreadable {
				if err := os.Mkdir(path, 0700); err != nil {
					t.Fatal(err)
				}
			} else if tc.mix != "" {
				if err := os.WriteFile(path, []byte(tc.mix), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if got := checksForRepo(repo, tc.declared); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("checks = %+v, want %+v", got, tc.want)
			}
		})
	}
}
