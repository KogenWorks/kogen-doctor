package main

import (
	"context"
	"os"
	"path/filepath"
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
