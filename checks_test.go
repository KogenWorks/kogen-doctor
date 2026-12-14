package main

import (
	"bytes"
	"context"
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
				if strings.Contains(report, fmt.Sprintf("\nline-%d\n", i)) != (i >= start) {
					t.Errorf("line %d report: %s", i, report)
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
	if err := os.WriteFile(filepath.Join(repo, "input"), []byte("from repo\n"), 0600); err != nil {
		t.Fatal(err)
	}
	r := runCheck(context.Background(), repo, check{Name: "bad", Run: "cat input; echo error >&2; exit 3"})
	if r.ExitCode != 3 || r.Output != "from repo\nerror\n" {
		t.Fatalf("%+v", r)
	}
	if r = runCheck(context.Background(), repo, check{Run: "true"}); r.ExitCode != 0 {
		t.Fatalf("%+v", r)
	}
	ok := runCheck(context.Background(), repo, check{Name: "slow-ok", Run: "sleep 1; echo final-ok"})
	if ok.ExitCode != 0 || ok.Output != "final-ok\n" || ok.Duration < time.Second {
		t.Fatalf("slow success: %+v", ok)
	}
	r = runCheck(context.Background(), repo, check{Name: "slow-bad", Run: "sleep 1; echo final-bad; exit 7"})
	if r.ExitCode != 7 || r.Output != "final-bad\n" || r.Duration < time.Second {
		t.Fatalf("slow failure: %+v", r)
	}
	report := renderReport(repo, time.Now(), []checkResult{ok, r}, nil)
	if !strings.Contains(report, "final-bad\n") || !strings.Contains(report, "Exit code: 7") || !strings.HasSuffix(report, "passed 1 of 2\n") {
		t.Fatal(report)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan checkResult, 1)
	go func() { done <- runCheck(ctx, repo, check{Run: "echo started; sleep 30; echo finished"}) }()
	time.Sleep(100 * time.Millisecond)
	cancel()
	select {
	case r = <-done:
		if r.ExitCode == 0 || !strings.Contains(r.Output, "started\n") || strings.Contains(r.Output, "finished") || r.Duration > 5*time.Second {
			t.Fatalf("interrupted: %+v", r)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("interrupted check did not return")
	}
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
	for _, args := range [][]string{nil, {"repo", "--out"}, {"repo", "--out="}, {"repo", "--out", ""}, {"repo", "--out", "--unknown"}, {"repo", "--unknown", "file"}, {"--unknown"}, {"repo", "--out", "file", "--out", "file"}, {"repo", "--out=file", "--out=file"}, {"repo", "--out=file", "--out", "file"}, {"repo", "--out", "file", "--out=file"}} {
		var stdout, stderr bytes.Buffer
		if code := run(args, &stdout, &stderr); code != 2 || stdout.Len() != 0 || stderr.String() != "usage: kogen-doctor <repo-dir> [<path>...] [--out <file>]\n" {
			t.Fatalf("args=%v code=%d stdout=%q stderr=%q", args, code, stdout.String(), stderr.String())
		}
	}
}
func TestOutputFlagForms(t *testing.T) {
	for _, tc := range []struct {
		name   string
		equals bool
		scoped bool
	}{
		{"separated before path", false, true},
		{"equals whole repository", true, false},
		{"equals before path", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := project(t, "commands:\n  checks:\n    - name: local\n      run: 'true'\n")
			writeFiles(t, repo, map[string]string{"README.md": "principles", "a.go": "package a", "outside.feature": "Feature: outside", ".kogen/models.yaml": "invalid: ["})
			out := filepath.Join(t.TempDir(), "report")
			args := []string{repo}
			if tc.equals {
				args = append(args, "--out="+out)
			} else {
				args = append(args, "--out", out)
			}
			if tc.scoped {
				args = append(args, "a.go")
			}
			var stdout, stderr bytes.Buffer
			code := run(args, &stdout, &stderr)
			data, err := os.ReadFile(out)
			if err != nil {
				t.Fatal(err)
			}
			want := "Review failed; no judgment was made:"
			if tc.scoped {
				want = "Not run: no Gherkin feature files."
			}
			if stdout.Len() != 0 || stderr.Len() != 0 || !strings.Contains(string(data), want) || !strings.Contains(string(data), "passed 1 of 1") {
				t.Fatalf("got code=%d stdout=%q stderr=%q report=%q; want written report containing %q", code, stdout.String(), stderr.String(), data, want)
			}
		})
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
	repo := project(t, "commands:\n  checks:\n    - name: first\n      run: 'test \"$(cat report.md)\" = old && echo first > marker; exit 3'\n    - name: second\n      run: 'test \"$(cat report.md)\" = old && test \"$(cat marker)\" = first'\n")
	writeFiles(t, repo, map[string]string{".kogen/models.yaml": "models:\n  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n"})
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
		t.Fatal(err)
	}
}
func TestChecksForRepo(t *testing.T) {
	base := []check{{Name: "ok", Run: "true"}}
	credo := check{Name: "credo", Run: "mix credo --strict --format oneline"}
	for _, tc := range []struct {
		name, mix         string
		unreadable, empty bool
		declared, want    []check
	}{
		{name: "dependency after single-quoted charlist interpolation", mix: `[note: '#{"'" }', deps: [{:kogen_credo, "~> 0.1"}]]`, declared: base, want: []check{base[0], credo}},
		{name: "dependency after triple-single-quoted charlist interpolation", mix: `[note: '''
#{inspect('''
inner charlist
''') <> "'"}
''', deps: [{:kogen_credo, "~> 0.1"}]]`, declared: base, want: []check{base[0], credo}},
		{name: "mentions inside interpolated single-quoted charlist", mix: `[note: '#{"' :kogen_credo" <> inspect({:kogen_credo, []})} :kogen_credo', deps: []]`, declared: base, want: base},
		{name: "mentions inside interpolated triple-single-quoted charlist", mix: `[note: '''
#{inspect('''
inner charlist
''') <> inspect({:kogen_credo, []})}
:kogen_credo
''', deps: []]`, declared: base, want: base},
		{name: "reported interpolation", mix: `def note, do: "prefix #{":kogen_credo"}"`, declared: base, want: base},
		{name: "nested interpolation", mix: `def note, do: "prefix #{inspect({:tag, "}"}) <> ":kogen_credo"} #{"inner #{":kogen_credo"}"}"`, declared: base, want: base},
		{name: "interpolated heredoc", mix: "def note, do: \"\"\"\nprefix #{\"\"\"\n:kogen_credo\n\"\"\"}\nstill heredoc text :kogen_credo\n\"\"\"", declared: base, want: base},
		{name: "interpolated sigil", mix: `def note, do: ~s(prefix #{") :kogen_credo"})`, declared: base, want: base},
		{name: "unquoted after interpolation", mix: `def note, do: "prefix #{"# inner"}"; defp deps, do: [{:kogen_credo, []}]`, declared: base, want: []check{base[0], credo}},
		{name: "double quoted after interpolation", mix: "def note, do: \"\"\"\nprefix #{\"\"\"\ninner\n\"\"\"}\nsuffix\n\"\"\"; defp deps, do: [{:\"kogen_credo\", []}]", declared: base, want: []check{base[0], credo}},
		{name: "single quoted after interpolation", mix: `def note, do: ~s(prefix #{")"}); defp deps, do: [{:'kogen_credo', []}]`, declared: base, want: []check{base[0], credo}},
		{name: "brace character in interpolation", mix: `"#{?}} :kogen_credo"`, declared: base, want: base},
		{name: "opening brace character in interpolation", mix: `"#{?{}"; :kogen_credo`, declared: base, want: []check{base[0], credo}},
		{name: "escaped brace character in interpolation", mix: `"#{?\}} :kogen_credo"`, declared: base, want: base},
		{name: "nested charlist interpolation", mix: `"#{'#{"'"} :kogen_credo'}"`, declared: base, want: base},
		{name: "parenthesized sigil", mix: `~s(:kogen_credo)`, declared: base, want: base},
		{name: "bracketed raw sigil", mix: `~S[:kogen_credo]`, declared: base, want: base},
		{name: "uppercase sigil name", mix: `~FOO(:kogen_credo)`, declared: base, want: base},
		{name: "uppercase name raw closer", mix: `~FOO(a); :kogen_credo`, declared: base, want: []check{base[0], credo}},
		{name: "word list sigil", mix: `~w(:kogen_credo)`, declared: base, want: base},
		{name: "slash sigil", mix: `~s/:kogen_credo/`, declared: base, want: base},
		{name: "quoted raw sigil", mix: `~S":kogen_credo"`, declared: base, want: base},
		{name: "escaped sigil closer", mix: `~s(a\) :kogen_credo)`, declared: base, want: base},
		{name: "escaped quoted sigil closer", mix: `~s"\" :kogen_credo"`, declared: base, want: base},
		{name: "raw sigil closer", mix: `~S(a); defp deps, do: [{:kogen_credo, "~> 0.1"}]`, declared: base, want: []check{base[0], credo}},
		{name: "raw escaped parenthesis", mix: `~S(foo\) :kogen_credo)`, declared: base, want: []check{base[0], credo}},
		{name: "raw escaped quote", mix: `~S"foo\" :kogen_credo"`, declared: base, want: []check{base[0], credo}},
		{name: "raw three backslashes", mix: `~S(foo\\\) :kogen_credo)`, declared: base, want: []check{base[0], credo}},
		{name: "raw quoted dependency", mix: `[desc: ~S"trailing\", deps: [{:kogen_credo, "~> 0.1"}]]`, declared: base, want: []check{base[0], credo}},
		{name: "raw parenthesized dependency", mix: `[desc: ~S(path\), deps: [{:kogen_credo, "~> 0.1"}]]`, declared: base, want: []check{base[0], credo}},
		{name: "raw word list dependency", mix: `[desc: ~W[path\], deps: [{:kogen_credo, "~> 0.1"}]]`, declared: base, want: []check{base[0], credo}},
		{name: "raw regex dependency", mix: `[desc: ~R/path\/, deps: [{:kogen_credo, "~> 0.1"}]]`, declared: base, want: []check{base[0], credo}},
		{name: "raw charlist dependency", mix: `[desc: ~C'path\', deps: [{:kogen_credo, "~> 0.1"}]]`, declared: base, want: []check{base[0], credo}},
		{name: "raw multi-letter dependency", mix: `[desc: ~FOO"path\", deps: [{:kogen_credo, "~> 0.1"}]]`, declared: base, want: []check{base[0], credo}},
		{name: "raw two backslashes", mix: `~S(foo\\) <> :kogen_credo`, declared: base, want: []check{base[0], credo}},
		{name: "raw backslash before non-delimiter", mix: `~S(foo\bar); :kogen_credo`, declared: base, want: []check{base[0], credo}},
		{name: "dependency after sigil", mix: `~s(# "literal"); defp deps, do: [{:kogen_credo, "~> 0.1"}]`, declared: base, want: []check{base[0], credo}},
		{name: "sigil heredoc", mix: "~s\"\"\"\n# \" :kogen_credo\n\"\"\"; :kogen_credo", declared: base, want: []check{base[0], credo}},
		{name: "digit sigil parentheses", mix: `~V1(:kogen_credo)`, declared: base, want: base},
		{name: "digit sigil interleaved", mix: `~A0B9(:kogen_credo)`, declared: base, want: base},
		{name: "digit sigil brackets", mix: `~V1[:kogen_credo]`, declared: base, want: base},
		{name: "digit sigil braces", mix: `~V1{:kogen_credo}`, declared: base, want: base},
		{name: "digit sigil angles", mix: `~V1<:kogen_credo>`, declared: base, want: base},
		{name: "digit sigil slash", mix: `~V1/:kogen_credo/`, declared: base, want: base},
		{name: "digit sigil pipe", mix: `~V1|:kogen_credo|`, declared: base, want: base},
		{name: "digit sigil double quote", mix: `~HTTP2":kogen_credo"`, declared: base, want: base},
		{name: "digit sigil single quote", mix: `~V1':kogen_credo'`, declared: base, want: base},
		{name: "digit sigil dependency", mix: `~V1(literal); {:kogen_credo, []}`, declared: base, want: []check{base[0], credo}},
		{name: "digit sigil raw closer", mix: `~HTTP2"literal"; {:kogen_credo, []}`, declared: base, want: []check{base[0], credo}},
		{name: "digit sigil double heredoc", mix: "~HTTP2\"\"\"\n example \"\"\" :kogen_credo\n \"\"\"", declared: base, want: base},
		{name: "digit sigil single heredoc", mix: "~V1'''\n example ''' :kogen_credo\n '''", declared: base, want: base},
		{name: "digit sigil double heredoc dependency", mix: "~DOC2\"\"\"\n literal\n \"\"\"; {:kogen_credo, []}", declared: base, want: []check{base[0], credo}},
		{name: "digit sigil single heredoc dependency", mix: "~DOC2'''\n literal\n '''; {:kogen_credo, []}", declared: base, want: []check{base[0], credo}},
		{name: "missing", declared: base, want: base},
		{name: "empty file", empty: true, declared: []check{base[0], {Name: "second", Run: "true"}}, want: []check{base[0], {Name: "second", Run: "true"}}},
		{name: "other dependency", mix: `[{:credo, "~> 1.7"}]`, declared: base, want: base},
		{name: "name without colon", mix: "# kogen_credo is not used", declared: base, want: base},
		{name: "dependency", mix: `[{:kogen_credo, "~> 0.1"}]`, declared: base, want: append(append([]check{}, base...), credo)},
		{name: "double quote character", mix: "defp quote_char, do: ?\"\ndefp deps, do: [{:kogen_credo, \"~> 0.1\"}]", declared: base, want: []check{base[0], credo}},
		{name: "single quote character", mix: "defp quote_char, do: ?'\ndefp deps, do: [{:kogen_credo, \"~> 0.1\"}]", declared: base, want: []check{base[0], credo}},
		{name: "hash character earlier line", mix: "defp quote_char, do: ?#\ndefp deps, do: [{:kogen_credo, \"~> 0.1\"}]", declared: base, want: []check{base[0], credo}},
		{name: "hash character same line", mix: "defp quote_char, do: ?#; defp deps, do: [{:kogen_credo, \"~> 0.1\"}]", declared: base, want: []check{base[0], credo}},
		{name: "escaped double quote character", mix: "defp quote_char, do: ?\\\"\ndefp deps, do: [{:kogen_credo, \"~> 0.1\"}]", declared: base, want: []check{base[0], credo}},
		{name: "escaped single quote character", mix: "defp quote_char, do: ?\\'\ndefp deps, do: [{:kogen_credo, \"~> 0.1\"}]", declared: base, want: []check{base[0], credo}},
		{name: "escaped hash literal same line", mix: `?\#; {:kogen_credo, []}`, declared: base, want: []check{base[0], credo}},
		{name: "tilde character before dependency", mix: `{?~s(x, {:kogen_credo, "~> 0.1"})`, declared: base, want: []check{base[0], credo}},
		{name: "escaped tilde character before dependency", mix: `{?\~s(x, {:kogen_credo, "~> 0.1"})`, declared: base, want: []check{base[0], credo}},
		{name: "predicate before comment", mix: `foo?# {:kogen_credo, []}`, declared: base, want: base},
		{name: "unicode predicate before comment", mix: `é?# {:kogen_credo, []}`, declared: base, want: base},
		{name: "predicate before quoted mention", mix: `foo?":kogen_credo"`, declared: base, want: base},
		{name: "dependency after multiple checks", mix: `:kogen_credo`, declared: []check{base[0], {Name: "second", Run: "echo second"}}, want: []check{base[0], {Name: "second", Run: "echo second"}, credo}},
		{name: "full-line comment", mix: `# {:kogen_credo, "~> 0.1"}`, declared: base, want: base},
		{name: "inline comment", mix: `defp deps, do: [] # {:kogen_credo, "~> 0.1"}`, declared: base, want: base},
		{name: "dependency before inline comment", mix: "# unrelated\n[{:kogen_credo, \"~> 0.1\"}] # active", declared: base, want: append(append([]check{}, base...), credo)},
		{name: "hash in string before dependency", mix: `[{:other, "#tag"}, {:kogen_credo, "~> 0.1"}]`, declared: base, want: []check{base[0], credo}},
		{name: "matching substring in string", mix: `"# :kogen_credo"`, declared: base, want: base},
		{name: "double quoted mention", mix: `def project, do: [description: "Uses :kogen_credo"]`, declared: base, want: base},
		{name: "single quoted mention", mix: `def project, do: [description: 'Uses :kogen_credo']`, declared: base, want: base},
		{name: "underscore suffix", mix: `def deps, do: [{:kogen_credo_helper, "~> 0.1"}]`, declared: base, want: base},
		{name: "digit suffix", mix: `def deps, do: [{:kogen_credo2, "~> 0.1"}]`, declared: base, want: base},
		{name: "double quoted heredoc", mix: "description = \"\"\"\nA \"quote\" and :kogen_credo\n\"\"\"", declared: base, want: base},
		{name: "single quoted heredoc", mix: "description = '''\nA 'quote' and :kogen_credo\n'''", declared: base, want: base},
		{name: "double midline", mix: "\"\"\"\nexample: \"\"\" :kogen_credo\n\"\"\"", declared: base, want: base},
		{name: "single midline", mix: "'''\nexample: ''' :kogen_credo\n'''", declared: base, want: base},
		{name: "double nonhorizontal", mix: "\"\"\"\n\u00a0\"\"\" :kogen_credo\n\"\"\"", declared: base, want: base},
		{name: "single nonhorizontal", mix: "'''\n\u00a0''' :kogen_credo\n'''", declared: base, want: base},
		{name: "double column zero", mix: "\"\"\"\ntext\n\"\"\"; {:kogen_credo, []}", declared: base, want: []check{base[0], credo}},
		{name: "double spaces", mix: "\"\"\"\ntext\n  \"\"\"; {:kogen_credo, []}", declared: base, want: []check{base[0], credo}},
		{name: "double tabs", mix: "\"\"\"\ntext\n\t\"\"\"; {:kogen_credo, []}", declared: base, want: []check{base[0], credo}},
		{name: "double mixed", mix: "\"\"\"\ntext\n \t \"\"\"; {:kogen_credo, []}", declared: base, want: []check{base[0], credo}},
		{name: "single column zero", mix: "'''\ntext\n'''; {:kogen_credo, []}", declared: base, want: []check{base[0], credo}},
		{name: "single spaces", mix: "'''\ntext\n  '''; {:kogen_credo, []}", declared: base, want: []check{base[0], credo}},
		{name: "single tabs", mix: "'''\ntext\n\t'''; {:kogen_credo, []}", declared: base, want: []check{base[0], credo}},
		{name: "single mixed", mix: "'''\ntext\n \t '''; {:kogen_credo, []}", declared: base, want: []check{base[0], credo}},
		{name: "dependency after heredoc", mix: "description = \"\"\"\n# text\n\"\"\"\n[{:kogen_credo, []}]", declared: base, want: []check{base[0], credo}},
		{name: "typespec operator", mix: "@type name ::kogen_credo()", declared: base, want: base},
		{name: "combining mark suffix", mix: ":kogen_credo\u0301", declared: base, want: base},
		{name: "escaped quote before comment", mix: `"escaped \" quote" # :kogen_credo`, declared: base, want: base},
		{name: "empty declared checks", mix: `:kogen_credo`, declared: []check{}, want: []check{credo}},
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
			} else if tc.mix != "" || tc.empty {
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
