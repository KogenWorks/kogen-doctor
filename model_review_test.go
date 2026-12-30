package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func writeFakeBin(t *testing.T, dir, name, script string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestHarnessSelectionAndPrecedence(t *testing.T) {
	for _, tc := range []struct {
		name        string
		claudeAuth  string
		claudeExit  int
		agyExit     int
		wantHarness string
		wantModel   string
		wantOK      bool
	}{
		{
			name:        "claude.ai preferred over agy",
			claudeAuth:  `{"loggedIn":true,"apiProvider":"firstParty","authMethod":"claude.ai"}`,
			claudeExit:  0,
			agyExit:     0,
			wantHarness: "claude-code",
			wantModel:   "fake-sonnet",
			wantOK:      true,
		},
		{
			name:        "oauth_token accepted",
			claudeAuth:  `{"loggedIn":true,"apiProvider":"firstParty","authMethod":"oauth_token"}`,
			claudeExit:  0,
			agyExit:     1,
			wantHarness: "claude-code",
			wantModel:   "fake-sonnet",
			wantOK:      true,
		},
		{
			name:        "claude logged out falls back to agy",
			claudeAuth:  `{"loggedIn":false,"apiProvider":"firstParty","authMethod":"claude.ai"}`,
			claudeExit:  0,
			agyExit:     0,
			wantHarness: "antigravity",
			wantModel:   "gemini-4-hydrogen",
			wantOK:      true,
		},
		{
			name:        "claude wrong provider falls back to agy",
			claudeAuth:  `{"loggedIn":true,"apiProvider":"bedrock","authMethod":"claude.ai"}`,
			claudeExit:  0,
			agyExit:     0,
			wantHarness: "antigravity",
			wantModel:   "gemini-4-hydrogen",
			wantOK:      true,
		},
		{
			name:        "claude wrong authMethod falls back to agy",
			claudeAuth:  `{"loggedIn":true,"apiProvider":"firstParty","authMethod":"api_key"}`,
			claudeExit:  0,
			agyExit:     0,
			wantHarness: "antigravity",
			wantModel:   "gemini-4-hydrogen",
			wantOK:      true,
		},
		{
			name:        "neither signed in",
			claudeAuth:  `{"loggedIn":false}`,
			claudeExit:  1,
			agyExit:     1,
			wantHarness: "",
			wantModel:   "",
			wantOK:      false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := t.TempDir()
			writeFiles(t, repo, map[string]string{
				"a.go":               "package a",
				".kogen/models.yaml": "models: {review: {executor: lineup-marker}}",
			})
			bin := t.TempDir()
			marker := filepath.Join(t.TempDir(), "called")
			claudeScript := "#!/bin/sh\n" +
				`if [ "$1" = auth ]; then printf '%s\n' '` + tc.claudeAuth + `'; exit ` + string(rune('0'+tc.claudeExit)) + `; fi` + "\n" +
				`touch '` + marker + `'` + "\n" +
				`cat >/dev/null` + "\n" +
				`printf '%s\n' '{"type":"result","is_error":false,"modelUsage":{"fake-sonnet":{}},"structured_output":{"violations":[]}}'` + "\n"
			agyScript := "#!/bin/sh\n" +
				`if [ "$1" = login ]; then exit ` + string(rune('0'+tc.agyExit)) + `; fi` + "\n" +
				`touch '` + marker + `'` + "\n" +
				`cat >/dev/null` + "\n" +
				`printf '%s\n' '{"event":"result","result":{"status":"SUCCESS","structured_output":{"violations":[]}}}'` + "\n"
			writeFakeBin(t, bin, "claude", claudeScript)
			writeFakeBin(t, bin, "agy", agyScript)
			t.Setenv("PATH", bin+":/usr/bin:/bin")

			var stdout, stderr bytes.Buffer
			code := run([]string{repo}, &stdout, &stderr)
			report := stdout.String()
			if tc.wantOK {
				if code != 0 {
					t.Fatalf("got code=%d report=%s stderr=%s, want 0", code, report, stderr.String())
				}
				if !strings.Contains(report, "\nModel: "+tc.wantModel+"\n\nHarness: "+tc.wantHarness+"\n") {
					t.Fatalf("got report=%s, want Model: %s and Harness: %s", report, tc.wantModel, tc.wantHarness)
				}
			} else {
				if code != 1 {
					t.Fatalf("got code=%d, want 1", code)
				}
				if !strings.Contains(report, "\nModel:\n\nHarness:\n") {
					t.Fatalf("got report=%s, want empty Model: and Harness:", report)
				}
				if !strings.Contains(report, "Review failed; no judgment was made: no signed-in model found: sign in to Claude Code (claude) or Antigravity (agy)") {
					t.Fatalf("got report=%s, want no signed-in model message", report)
				}
				if _, err := os.Stat(marker); !os.IsNotExist(err) {
					t.Fatalf("got model call marker %v, want no model call", err)
				}
			}
		})
	}
}

func TestClaudeStripsBlockedEnvAndUsesExactFlags(t *testing.T) {
	blocked := []string{
		"ANTHROPIC_API_KEY",
		"ANTHROPIC_AUTH_TOKEN",
		"ANTHROPIC_BASE_URL",
		"ANTHROPIC_PROFILE",
		"ANTHROPIC_MODEL",
		"CLAUDE_CODE_USE_BEDROCK",
		"CLAUDE_CODE_USE_VERTEX",
		"CLAUDE_CODE_USE_FOUNDRY",
		"CLAUDE_CODE_EFFORT_LEVEL",
		"CLAUDECODE",
		"CLAUDE_CODE_SESSION_ID",
		"CLAUDE_CODE_CHILD_SESSION",
		"CLAUDE_CODE_ENTRYPOINT",
	}
	for _, key := range blocked {
		t.Setenv(key, "should-be-removed")
	}
	t.Setenv("DOCTOR_KEEP_ME", "kept")

	logDir := t.TempDir()
	bin := t.TempDir()
	script := `#!/bin/sh
if [ "$1" = auth ]; then
  env > "` + logDir + `/auth.env"
  printf '%s\n' '{"loggedIn":true,"apiProvider":"firstParty","authMethod":"claude.ai"}'
  exit 0
fi
env > "` + logDir + `/run.env"
printf '%s\n' "$@" > "` + logDir + `/run.argv"
cat > "` + logDir + `/run.stdin"
printf '%s\n' '{"type":"result","is_error":false,"modelUsage":{"z-model":{},"a-model":{}},"structured_output":{"violations":["F1: a.go:1 bad"]}}'
`
	writeFakeBin(t, bin, "claude", script)
	t.Setenv("PATH", bin+":/usr/bin:/bin")

	repo := t.TempDir()
	writeFiles(t, repo, map[string]string{"a.go": "package a\n"})
	report, complete := reviewSource(t.Context(), repo, nil)
	if !complete {
		t.Fatalf("got incomplete report: %s", report)
	}
	if !strings.Contains(report, "\nModel: a-model, z-model\n\nHarness: claude-code\n") {
		t.Fatalf("got report=%s, want sorted modelUsage keys", report)
	}
	for _, envFile := range []string{"auth.env", "run.env"} {
		data, err := os.ReadFile(filepath.Join(logDir, envFile))
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(string(data), "\n")
		for _, key := range blocked {
			for _, line := range lines {
				if strings.HasPrefix(line, key+"=") {
					t.Errorf("%s leaked %s", envFile, key)
				}
			}
		}
		if !slices.Contains(lines, "DOCTOR_KEEP_ME=kept") {
			t.Errorf("%s dropped DOCTOR_KEEP_ME", envFile)
		}
	}
	argvBytes, err := os.ReadFile(filepath.Join(logDir, "run.argv"))
	if err != nil {
		t.Fatal(err)
	}
	argv := strings.Split(strings.TrimSuffix(string(argvBytes), "\n"), "\n")
	wantArgs := []string{
		"-p",
		"--model", "sonnet",
		"--effort", "low",
		"--output-format", "json",
		"--json-schema", reviewSchema,
		"--tools", "",
		"--strict-mcp-config",
		"--mcp-config", `{"mcpServers":{}}`,
		"--setting-sources", "",
		"--no-session-persistence",
		"--disable-slash-commands",
		"--system-prompt", sourceInstructions,
	}
	if !slices.Equal(argv, wantArgs) {
		t.Fatalf("got argv=%q, want %q", argv, wantArgs)
	}
}

func TestClaudeReviewResults(t *testing.T) {
	for _, tc := range []struct {
		name      string
		response  string
		exitCode  string
		problem   string
		wantModel string
	}{
		{"empty", `{"type":"result","is_error":false,"modelUsage":{"m1":{}},"structured_output":{"violations":[]}}`, "0", "", "m1"},
		{"no modelUsage falls back to sonnet", `{"type":"result","is_error":false,"structured_output":{"violations":[]}}`, "0", "", "sonnet"},
		{"is_error true", `{"type":"result","is_error":true,"errors":["boom"],"structured_output":{"violations":[]}}`, "0", "claude-code error: boom", "sonnet"},
		{"missing structured output", `{"type":"result","is_error":false}`, "0", "missing structured output", "sonnet"},
		{"missing violations", `{"type":"result","is_error":false,"structured_output":{}}`, "0", "missing violations", "sonnet"},
		{"null item", `{"type":"result","is_error":false,"structured_output":{"violations":[null]}}`, "0", "non-string violation", "sonnet"},
		{"bad type", `{"type":"result","is_error":false,"structured_output":{"violations":"bad"}}`, "0", "unreadable model response", "sonnet"},
		{"unknown property", `{"type":"result","is_error":false,"structured_output":{"violations":[],"extra":true}}`, "0", "unreadable model response", "sonnet"},
		{"exit failure", ``, "3", "claude-code failed", "sonnet"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := t.TempDir()
			writeFiles(t, repo, map[string]string{"a.go": "package a"})
			bin := t.TempDir()
			agyMarker := filepath.Join(t.TempDir(), "agy-called")
			claudeScript := "#!/bin/sh\n" +
				`if [ "$1" = auth ]; then printf '%s\n' '{"loggedIn":true,"apiProvider":"firstParty","authMethod":"claude.ai"}'; exit 0; fi` + "\n" +
				`cat >/dev/null` + "\n" +
				`printf '%s\n' '` + tc.response + `'` + "\n" +
				`exit ` + tc.exitCode + "\n"
			agyScript := "#!/bin/sh\ntouch '" + agyMarker + "'\nexit 0\n"
			writeFakeBin(t, bin, "claude", claudeScript)
			writeFakeBin(t, bin, "agy", agyScript)
			t.Setenv("PATH", bin+":/usr/bin:/bin")

			report, complete := reviewSource(t.Context(), repo, nil)
			failed := strings.Contains(report, "Review failed; no judgment was made:")
			clean := strings.Contains(report, "The model reported no violations.")
			wantSuffix := "reviewed 1 of 1 parts\n"
			if tc.problem != "" {
				wantSuffix = "reviewed 0 of 1 parts\n"
			}
			if complete != (tc.problem == "") || failed != (tc.problem != "") || clean != (tc.problem == "") || !strings.Contains(report, tc.problem) || !strings.HasSuffix(report, wantSuffix) {
				t.Fatalf("got complete=%v report=%s; want problem %q", complete, report, tc.problem)
			}
			if !strings.Contains(report, "\nModel: "+tc.wantModel+"\n\nHarness: claude-code\n") {
				t.Fatalf("got report=%s; want Model: %s", report, tc.wantModel)
			}
			if _, err := os.Stat(agyMarker); !os.IsNotExist(err) {
				t.Fatalf("got agy fallback call, want none")
			}
		})
	}
}

func TestAntigravityReviewUsesExactProtocolAndIsolatedDir(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "kept-for-agy")
	repo := t.TempDir()
	writeFiles(t, repo, map[string]string{"outside.go": "private"})
	bin := t.TempDir()
	logDir := t.TempDir()
	script := `#!/bin/sh
if [ "$1" = login ]; then exit 0; fi
if [ -e outside.go ]; then exit 8; fi
env > "` + logDir + `/agy.env"
printf '%s\n' "$@" > "` + logDir + `/agy.argv"
cat > "` + logDir + `/agy.stdin"
printf '%s\n' '{"event":"result","result":{"status":"SUCCESS","structured_output":{"violations":[]}}}'
`
	writeFakeBin(t, bin, "agy", script)
	t.Setenv("PATH", bin+":/usr/bin:/bin")

	report, complete := reviewSource(t.Context(), repo, nil)
	if !complete || !strings.HasSuffix(report, "reviewed 1 of 1 parts\n") {
		t.Fatalf("got incomplete report: %s", report)
	}
	if !strings.Contains(report, "\nModel: gemini-4-hydrogen\n\nHarness: antigravity\n") {
		t.Fatalf("got report=%s, want gemini-4-hydrogen and antigravity", report)
	}
	envData, err := os.ReadFile(filepath.Join(logDir, "agy.env"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(envData), "ANTHROPIC_API_KEY=kept-for-agy") {
		t.Fatalf("agy env was unexpectedly stripped")
	}
	argvBytes, err := os.ReadFile(filepath.Join(logDir, "agy.argv"))
	if err != nil {
		t.Fatal(err)
	}
	argv := strings.Split(strings.TrimSuffix(string(argvBytes), "\n"), "\n")
	wantArgs := []string{
		"--model", "gemini-4-hydrogen",
		"--effort", "low",
		"--mode", "plan",
		"--input-format", "stream-json",
		"--output-format", "stream-json",
		"-p=",
		"--json-schema", reviewSchema,
	}
	if !slices.Equal(argv, wantArgs) {
		t.Fatalf("got argv=%q, want %q", argv, wantArgs)
	}
	stdinBytes, err := os.ReadFile(filepath.Join(logDir, "agy.stdin"))
	if err != nil {
		t.Fatal(err)
	}
	trimmed := strings.TrimSuffix(string(stdinBytes), "\n")
	if strings.Contains(trimmed, "\n") {
		t.Fatalf("got multi-line agy stdin, want one line: %q", trimmed)
	}
	var msg struct {
		Event   string `json:"event"`
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
	}
	if err := json.Unmarshal([]byte(trimmed), &msg); err != nil {
		t.Fatalf("invalid agy stdin JSON: %v", err)
	}
	if msg.Event != "user" || msg.Message.Role != "user" {
		t.Fatalf("got event=%q role=%q, want user/user", msg.Event, msg.Message.Role)
	}
	if !strings.HasPrefix(msg.Message.Content, antigravitySentence+"\n\n"+sourceInstructions+"\n\nRules:\n") {
		t.Fatalf("unexpected agy content prefix: %q", msg.Message.Content)
	}
}
