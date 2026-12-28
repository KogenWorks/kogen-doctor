package main

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestModelReviewCancellation(t *testing.T) {
	home := t.TempDir()
	tmp := t.TempDir()
	bin := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("TMPDIR", tmp)
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	started := filepath.Join(home, "started")
	script := "#!/bin/sh\n" +
		`if [ "$1" = auth ]; then printf '%s\n' '{"loggedIn":true,"apiProvider":"firstParty","authMethod":"claude.ai"}'; exit 0; fi` + "\n" +
		`cat >/dev/null` + "\n" +
		`touch '` + started + `'` + "\n" +
		`exec tail -f /dev/null` + "\n"
	path := writeFakeBin(t, bin, "claude", script)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := reviewPart(ctx, reviewHarness{name: harnessClaudeCode, path: path, model: claudeModel}, "instructions", "input")
		done <- err
	}()
	deadline := time.NewTimer(25 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
wait:
	for {
		select {
		case err := <-done:
			t.Fatalf("review ended before cancellation: got %v, want running session", err)
		case <-deadline.C:
			t.Fatal("got no session start, want running session")
		case <-ticker.C:
			if _, err := os.Stat(started); err == nil {
				break wait
			}
		}
	}
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("got nil error, want cancellation error")
		}
	case <-deadline.C:
		t.Fatal("got no result, want cancellation error")
	}
	matches, err := filepath.Glob(filepath.Join(tmp, "doctor-review-*"))
	if err != nil || len(matches) != 0 {
		t.Fatalf("got temporary directories %v, error %v; want none", matches, err)
	}
}

func TestModelReviewCancelSendsTermThenKill(t *testing.T) {
	t.Run("SIGTERM sent first", func(t *testing.T) {
		home := t.TempDir()
		tmp := t.TempDir()
		bin := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("TMPDIR", tmp)
		t.Setenv("PATH", bin+":/usr/bin:/bin")
		started := filepath.Join(home, "started")
		termed := filepath.Join(home, "termed")
		script := "#!/bin/sh\n" +
			`trap 'printf term > '\''` + termed + `'\''; exit 143' TERM` + "\n" +
			`cat >/dev/null` + "\n" +
			`touch '` + started + `'` + "\n" +
			`sleep 30 &` + "\n" +
			`wait` + "\n"
		path := writeFakeBin(t, bin, "claude", script)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		done := make(chan error, 1)
		go func() {
			_, err := reviewPart(ctx, reviewHarness{name: harnessClaudeCode, path: path, model: claudeModel}, "instructions", "input")
			done <- err
		}()
		waitForFile(t, started, done)
		start := time.Now()
		cancel()
		select {
		case err := <-done:
			if err == nil {
				t.Fatal("got nil error, want cancellation error")
			}
		case <-time.After(4 * time.Second):
			t.Fatal("got no exit within 4s after SIGTERM, want prompt exit on SIGTERM")
		}
		if elapsed := time.Since(start); elapsed >= 4*time.Second {
			t.Fatalf("got elapsed %v, want prompt SIGTERM exit before 5s grace", elapsed)
		}
		data, err := os.ReadFile(termed)
		if err != nil || string(data) != "term" {
			t.Fatalf("got termed=%q err=%v, want %q", data, err, "term")
		}
	})

	t.Run("SIGKILL after 5s grace kills process group", func(t *testing.T) {
		home := t.TempDir()
		tmp := t.TempDir()
		bin := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("TMPDIR", tmp)
		t.Setenv("PATH", bin+":/usr/bin:/bin")
		started := filepath.Join(home, "started")
		childPIDFile := filepath.Join(home, "child.pid")
		script := "#!/bin/sh\n" +
			`trap '' TERM` + "\n" +
			`cat >/dev/null` + "\n" +
			`sh -c 'trap "" TERM; echo $$ > '\''` + childPIDFile + `'\''; while :; do sleep 1; done' &` + "\n" +
			`while [ ! -s '` + childPIDFile + `' ]; do sleep 0.01; done` + "\n" +
			`touch '` + started + `'` + "\n" +
			`while :; do sleep 1; done` + "\n"
		path := writeFakeBin(t, bin, "claude", script)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		done := make(chan error, 1)
		go func() {
			_, err := reviewPart(ctx, reviewHarness{name: harnessClaudeCode, path: path, model: claudeModel}, "instructions", "input")
			done <- err
		}()
		waitForFile(t, started, done)
		rawPID, err := os.ReadFile(childPIDFile)
		if err != nil {
			t.Fatalf("read child pid: %v", err)
		}
		childPID, err := strconv.Atoi(strings.TrimSpace(string(rawPID)))
		if err != nil {
			t.Fatalf("parse child pid %q: %v", rawPID, err)
		}
		t.Cleanup(func() { _ = syscall.Kill(childPID, syscall.SIGKILL) })
		start := time.Now()
		cancel()
		select {
		case err := <-done:
			if err == nil {
				t.Fatal("got nil error, want cancellation error")
			}
		case <-time.After(15 * time.Second):
			t.Fatal("got no exit within 15s, want SIGKILL after 5s grace")
		}
		if elapsed := time.Since(start); elapsed < 4*time.Second {
			t.Fatalf("got elapsed %v, want ~5s SIGTERM grace before SIGKILL", elapsed)
		}
		deadDeadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadDeadline) {
			if err := syscall.Kill(childPID, 0); err != nil {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		if err := syscall.Kill(childPID, 0); err == nil {
			t.Fatalf("got grandchild pid %d still alive, want process group killed", childPID)
		}
	})
}

func waitForFile(t *testing.T, path string, done <-chan error) {
	t.Helper()
	deadline := time.NewTimer(25 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case err := <-done:
			t.Fatalf("review ended before start: got %v, want running session", err)
		case <-deadline.C:
			t.Fatalf("got no start marker %s, want running session", path)
		case <-ticker.C:
			if _, err := os.Stat(path); err == nil {
				return
			}
		}
	}
}
