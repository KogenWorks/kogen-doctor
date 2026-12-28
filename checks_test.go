package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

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
			repo := t.TempDir()
			source := strings.Repeat("a", 200000)
			writeFiles(t, repo, map[string]string{"a.go": source, "b.go": source})
			t.Setenv("PATH", t.TempDir())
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
			want := "reviewed 0 of 2 parts\n"
			if tc.scoped {
				want = "reviewed 0 of 1 parts\n"
			}
			if code != 1 || stdout.Len() != 0 || stderr.Len() != 0 || !strings.Contains(string(data), "Review failed; no judgment was made:") || !strings.HasSuffix(string(data), want) {
				t.Fatalf("got code=%d stdout=%q stderr=%q report=%q; want status 1 and a written report ending %q", code, stdout.String(), stderr.String(), data, want)
			}
		})
	}
}
func TestInvalidPathWritesNothing(t *testing.T) {
	repo := t.TempDir()
	var stdout, stderr bytes.Buffer
	out := filepath.Join(repo, "report")
	if code := run([]string{repo, "missing", "--out", out}, &stdout, &stderr); code != 2 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "missing") || strings.Count(stderr.String(), "\n") != 1 {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatalf("unexpected file %s: %v", out, err)
	}
}
func TestInvalidPathSpelling(t *testing.T) {
	repo := t.TempDir()
	for _, name := range []string{"", "missing  file"} {
		var stdout, stderr bytes.Buffer
		out := filepath.Join(repo, "report")
		code := run([]string{repo, name, "--out", out}, &stdout, &stderr)
		if code != 2 || stdout.Len() != 0 || stderr.String() != "invalid path: "+name+"\n" {
			t.Fatalf("name=%q code=%d stdout=%q stderr=%q", name, code, stdout.String(), stderr.String())
		}
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Fatalf("unexpected file %s: %v", out, err)
		}
	}
}
func TestInvalidRepository(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"file": ""})
	for _, tc := range []struct{ name, repo string }{
		{"missing", filepath.Join(dir, "absent")},
		{"file", filepath.Join(dir, "file")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			out := filepath.Join(t.TempDir(), "report")
			code := run([]string{tc.repo, "--out", out}, &stdout, &stderr)
			if code != 2 || stdout.Len() != 0 || strings.Count(stderr.String(), "\n") != 1 || !strings.Contains(stderr.String(), tc.repo) {
				t.Errorf("got code=%d stdout=%q stderr=%q; want status 2 and one line naming %s", code, stdout.String(), stderr.String(), tc.repo)
			}
			if _, err := os.Stat(out); !os.IsNotExist(err) {
				t.Errorf("got file %s: %v; want no report", out, err)
			}
		})
	}
}
func TestOutputWriteFailure(t *testing.T) {
	repo := t.TempDir()
	t.Setenv("PATH", t.TempDir())
	var stdout, stderr bytes.Buffer
	code := run([]string{repo, "--out", filepath.Join(repo, "absent", "report.md")}, &stdout, &stderr)
	if code != 1 || strings.Count(stderr.String(), "\n") != 1 || !strings.Contains(stderr.String(), "report.md") {
		t.Fatalf("code=%d stderr=%q", code, stderr.String())
	}
}
func TestWatchSignalsFirstSignalWins(t *testing.T) {
	for _, tc := range []struct {
		name     string
		first    syscall.Signal
		second   syscall.Signal
		wantCode int
		wantMsg  string
	}{
		{"SIGINT then SIGTERM", syscall.SIGINT, syscall.SIGTERM, 130, "interrupted by interrupt"},
		{"SIGTERM then SIGHUP", syscall.SIGTERM, syscall.SIGHUP, 143, "interrupted by terminated"},
		{"SIGHUP then SIGINT", syscall.SIGHUP, syscall.SIGINT, 129, "interrupted by hangup"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			guard := make(chan os.Signal, 2)
			signal.Notify(guard, tc.first, tc.second)
			defer signal.Stop(guard)
			ctx, stop, interrupted := watchSignals(context.Background())
			defer stop()
			if err := syscall.Kill(os.Getpid(), tc.first); err != nil {
				t.Fatalf("send first signal %v: %v", tc.first, err)
			}
			<-ctx.Done()
			<-guard
			if err := syscall.Kill(os.Getpid(), tc.second); err != nil {
				t.Fatalf("send second signal %v: %v", tc.second, err)
			}
			<-guard
			stop()
			var got *interruptedError
			if !errors.As(interrupted(), &got) {
				t.Fatalf("got %v, want *interruptedError", interrupted())
			}
			if got.exitCode() != tc.wantCode || got.Error() != tc.wantMsg {
				t.Fatalf("got code=%d msg=%q, want code=%d msg=%q", got.exitCode(), got.Error(), tc.wantCode, tc.wantMsg)
			}
		})
	}
}
