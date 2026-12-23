package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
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
			report := renderReport("repo", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), []checkResult{{Check: check{Name: "bad", Run: "command"}, ExitCode: 3, Output: output.String()}}, nil, nil)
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
	report := renderReport(repo, time.Now(), []checkResult{ok, r}, nil, nil)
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
			writeFiles(t, repo, map[string]string{"README.md": "## Principles\n", "a.go": "package a", "outside.feature": "Feature: outside", ".kogen/models.yaml": "invalid: ["})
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
	writeFiles(t, repo, map[string]string{"README.md": "## Principles\n", "selected/a.go": "package a", "outside.feature": "Feature: outside", "go.mod": "module github.com/old/kogen-loop\n"})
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
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "kogen-canon"), []byte("#!/bin/sh\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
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
	if code != 1 || stdout.Len() != 0 || stderr.Len() != 0 || !strings.HasSuffix(string(data), "\nExit status 1: failed checks (1)\npassed 1 of 2\n") {
		t.Fatalf("code=%d stdout=%q stderr=%q report=%s", code, stdout.String(), stderr.String(), data)
	}
}
func TestExitCauses(t *testing.T) {
	failed, passed := checkResult{ExitCode: 3}, checkResult{}
	for _, tc := range []struct {
		name     string
		results  []checkResult
		review   principlesReview
		canon    canonReview
		oldPaths int
		want     []string
	}{
		{name: "clean", results: []checkResult{passed}},
		{name: "model findings", review: principlesReview{Violations: []string{"a"}}, canon: canonReview{Violations: []string{"b"}}},
		{name: "skipped reviews", review: principlesReview{Skipped: "no features"}, canon: canonReview{Skipped: "no rules"}},
		{name: "failed checks", results: []checkResult{failed, passed, failed}, want: []string{"failed checks (2)"}},
		{name: "canon findings", canon: canonReview{Checks: []string{"a", "b", "c"}}, want: []string{"kogen-canon findings (3)"}},
		{name: "failed check command", canon: canonReview{CheckProblem: "broken"}, want: []string{"failed kogen-canon commands (1)"}},
		{name: "both commands failed", canon: canonReview{CheckProblem: "broken", Problem: "broken", RulesFailed: true}, want: []string{"failed kogen-canon commands (2)"}},
		{name: "failed reviews", review: principlesReview{Problem: "refused"}, canon: canonReview{Problem: "refused"}, want: []string{"failed reviews (2)"}},
		{name: "role problem", canon: canonReview{Skipped: "no rules", RoleProblem: "missing"}, want: []string{"review role problems (1)"}},
		{name: "old module paths", oldPaths: 1, want: []string{"old module paths (1)"}},
		{name: "two causes in order", results: []checkResult{failed}, oldPaths: 2, want: []string{"failed checks (1)", "old module paths (2)"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := exitCauses(tc.results, tc.review, tc.canon, tc.oldPaths); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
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
		{name: "missing", declared: base, want: base},
		{name: "empty file", empty: true, declared: []check{base[0], {Name: "second", Run: "true"}}, want: []check{base[0], {Name: "second", Run: "true"}}},
		{name: "other dependency", mix: `[{:credo, "~> 1.7"}]`, declared: base, want: base},
		{name: "dependency", mix: `[{:kogen_credo, "~> 0.1"}]`, declared: base, want: []check{base[0], credo}},
		{name: "underscore suffix", mix: `def deps, do: [{:kogen_credo_helper, "~> 0.1"}]`, declared: base, want: base},
		{name: "digit suffix", mix: `def deps, do: [{:kogen_credo2, "~> 0.1"}]`, declared: base, want: base},
		{name: "commented-out dependency", mix: `# {:kogen_credo, "~> 0.1"}`, declared: base, want: []check{base[0], credo}},
		{name: "quoted atom", mix: `{:"kogen_credo", []}`, declared: base, want: base},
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
func TestReportUtilisation(t *testing.T) {
	const wantWaiting = "Waiting: low utilisation, so the command mostly waited instead of computing. Look for: a process-global resource that forces a serial chain; a small fixed pool of helpers or connections in front of many concurrent cases; a pool smaller than the concurrency limit; fixed sleeps or polled locks (measure wait against hold before replacing them)."
	for _, tc := range []struct {
		name     string
		result   checkResult
		wantUtil string
		wantWait bool
		wantPass string
	}{
		{
			name: "below 25% under 10s",
			result: checkResult{
				Check:    check{Name: "short", Run: "sleep 1"},
				ExitCode: 0,
				Duration: 9900 * time.Millisecond,
				CPUTime:  100 * time.Millisecond,
				Cores:    4,
			},
			wantUtil: "Utilisation: 0% (0.1 CPU seconds in 9.9 seconds on 4 cores)",
			wantWait: false,
			wantPass: "passed 1 of 1\n",
		},
		{
			name: "below 25% at 10s",
			result: checkResult{
				Check:    check{Name: "exact", Run: "sleep 10"},
				ExitCode: 0,
				Duration: 10 * time.Second,
				CPUTime:  2 * time.Second,
				Cores:    4,
			},
			wantUtil: "Utilisation: 5% (2.0 CPU seconds in 10.0 seconds on 4 cores)",
			wantWait: true,
			wantPass: "passed 1 of 1\n",
		},
		{
			name: "below 25% above 10s",
			result: checkResult{
				Check:    check{Name: "long", Run: "sleep 12"},
				ExitCode: 0,
				Duration: 12 * time.Second,
				CPUTime:  2400 * time.Millisecond,
				Cores:    4,
			},
			wantUtil: "Utilisation: 5% (2.4 CPU seconds in 12.0 seconds on 4 cores)",
			wantWait: true,
			wantPass: "passed 1 of 1\n",
		},
		{
			name: "at 25% at 10s",
			result: checkResult{
				Check:    check{Name: "boundary", Run: "work"},
				ExitCode: 0,
				Duration: 10 * time.Second,
				CPUTime:  10 * time.Second,
				Cores:    4,
			},
			wantUtil: "Utilisation: 25% (10.0 CPU seconds in 10.0 seconds on 4 cores)",
			wantWait: false,
			wantPass: "passed 1 of 1\n",
		},
		{
			name: "above 25% above 10s",
			result: checkResult{
				Check:    check{Name: "busy", Run: "work"},
				ExitCode: 0,
				Duration: 12 * time.Second,
				CPUTime:  24 * time.Second,
				Cores:    4,
			},
			wantUtil: "Utilisation: 50% (24.0 CPU seconds in 12.0 seconds on 4 cores)",
			wantWait: false,
			wantPass: "passed 1 of 1\n",
		},
		{
			name: "zero cpu time",
			result: checkResult{
				Check:    check{Name: "zero", Run: "true"},
				ExitCode: 0,
				Duration: 15 * time.Second,
				CPUTime:  0,
				Cores:    4,
			},
			wantUtil: "",
			wantWait: false,
			wantPass: "passed 1 of 1\n",
		},
		{
			name: "failing check exit 3",
			result: checkResult{
				Check:    check{Name: "bad", Run: "sleep 10; echo boom; exit 3"},
				ExitCode: 3,
				Duration: 10 * time.Second,
				CPUTime:  500 * time.Millisecond,
				Cores:    4,
				Output:   "boom\n",
			},
			wantUtil: "Utilisation: 1% (0.5 CPU seconds in 10.0 seconds on 4 cores)",
			wantWait: true,
			wantPass: "passed 0 of 1\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			report := renderReport("repo", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), []checkResult{tc.result}, nil, nil)
			if !strings.HasSuffix(report, tc.wantPass) {
				t.Fatalf("got report %q, want suffix %q", report, tc.wantPass)
			}
			var lines []string
			for _, line := range strings.Split(report, "\n") {
				if line != "" {
					lines = append(lines, line)
				}
			}
			durIdx := -1
			for i, line := range lines {
				if strings.HasPrefix(line, "Duration: ") {
					durIdx = i
					break
				}
			}
			if durIdx == -1 {
				t.Fatalf("missing Duration line in report:\n%s", report)
			}
			if tc.wantUtil == "" {
				if strings.Contains(report, "Utilisation:") {
					t.Fatalf("got unexpected Utilisation line in report:\n%s", report)
				}
				if strings.Contains(report, "Waiting:") {
					t.Fatalf("got unexpected Waiting line in report:\n%s", report)
				}
				return
			}
			if durIdx+1 >= len(lines) || lines[durIdx+1] != tc.wantUtil {
				got := ""
				if durIdx+1 < len(lines) {
					got = lines[durIdx+1]
				}
				t.Fatalf("utilisation line = %q, want %q", got, tc.wantUtil)
			}
			if tc.wantWait {
				if durIdx+2 >= len(lines) || lines[durIdx+2] != wantWaiting {
					got := ""
					if durIdx+2 < len(lines) {
						got = lines[durIdx+2]
					}
					t.Fatalf("waiting line = %q, want %q", got, wantWaiting)
				}
			} else if strings.Contains(report, "Waiting:") {
				t.Fatalf("got unexpected Waiting line in report:\n%s", report)
			}
		})
	}
}
func TestRunCheckCPU(t *testing.T) {
	repo := t.TempDir()
	wantCores := runtime.NumCPU()
	nap := runCheck(context.Background(), repo, check{Name: "nap", Run: "sleep 1"})
	if nap.ExitCode != 0 {
		t.Fatalf("sleep exit code = %d, want 0", nap.ExitCode)
	}
	if nap.CPUTime >= 500*time.Millisecond {
		t.Fatalf("sleep CPU time = %v, want < 500ms", nap.CPUTime)
	}
	if nap.Cores != wantCores {
		t.Fatalf("sleep cores = %d, want %d", nap.Cores, wantCores)
	}
	spin := runCheck(context.Background(), repo, check{Name: "spin", Run: "i=0; while [ $i -lt 200000 ]; do i=$((i+1)); done"})
	if spin.ExitCode != 0 {
		t.Fatalf("spin exit code = %d, want 0", spin.ExitCode)
	}
	if spin.CPUTime <= 0 {
		t.Fatalf("spin CPU time = %v, want > 0", spin.CPUTime)
	}
	if spin.Cores != wantCores {
		t.Fatalf("spin cores = %d, want %d", spin.Cores, wantCores)
	}
}
