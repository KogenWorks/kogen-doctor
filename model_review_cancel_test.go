package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/KogenAI/kogen-executor/executor/claudecode"
)

func TestModelReviewCancellation(t *testing.T) {
	repo := t.TempDir()
	writeFiles(t, repo, map[string]string{".kogen/models.yaml": "models:\n  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n"})
	home := t.TempDir()
	tmp := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("TMPDIR", tmp)
	t.Setenv("KOGEN_CLAUDE_CODE_URL", "http://127.0.0.1:9")
	bin := filepath.Join(home, ".kogen", "claude-code", claudecode.Version, "claude")
	if err := os.MkdirAll(filepath.Dir(bin), 0700); err != nil {
		t.Fatal(err)
	}
	started := filepath.Join(home, "started")
	script := fmt.Sprintf("#!/bin/sh\nif [ \"$1\" = --version ]; then echo '%s (Claude Code)'; exit; fi\nif [ \"$1\" = auth ]; then echo '{\"loggedIn\":true,\"authMethod\":\"claude.ai\",\"apiProvider\":\"firstParty\",\"subscriptionType\":\"max\"}'; exit; fi\ncat >/dev/null\ntouch '%s'\nexec tail -f /dev/null\n", claudecode.Version, started)
	if err := os.WriteFile(bin, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, _, err := modelReview(ctx, repo, "instructions", "input")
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
