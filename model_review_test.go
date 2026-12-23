package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-executor/executor/claudecode"
)

func TestReviewRoleLocalOverride(t *testing.T) {
	for _, localOnly := range []bool{false, true} {
		t.Run(fmt.Sprint(localOnly), func(t *testing.T) {
			repo := t.TempDir()
			if !localOnly {
				writeFiles(t, repo, map[string]string{".kogen/models.yaml": "models:\n  review: {executor: claude-code, model: claude-sonnet-5-5, effort: high}\n"})
			}
			writeFiles(t, repo, map[string]string{".kogen/local/models.yaml": "models:\n  review: {executor: antigravity, model: gemini-3.1-pro, effort: low}\n"})
			role, err := reviewRole(repo)
			if err != nil || role.Executor != "antigravity" || role.Model != "gemini-3.1-pro" || role.Effort != "low" {
				t.Fatalf("role=%+v err=%v", role, err)
			}
		})
	}
}
func TestExecutorReviewResults(t *testing.T) {
	repo := t.TempDir()
	writeFiles(t, repo, map[string]string{"README.md": "## Principles\n", "a.feature": "Feature: A", ".kogen/models.yaml": "models:\n  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n"})
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("KOGEN_CLAUDE_CODE_URL", "http://127.0.0.1:9")
	bin := filepath.Join(home, ".kogen", "claude-code", claudecode.Version, "claude")
	if err := os.MkdirAll(filepath.Dir(bin), 0700); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, result, problem string }{
		{"empty", `{"violations":[]}`, ""}, {"missing", `{}`, "missing violations"}, {"null item", `{"violations":[null]}`, "non-string violation"}, {"bad type", `{"violations":"bad"}`, "unreadable model response"}, {"unknown property", `{"violations":[],"extra":true}`, "unreadable model response"}, {"session failure", "FAIL", "executor/"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			script := fmt.Sprintf(`#!/bin/sh
if [ "$1" = --version ]; then echo '%s (Claude Code)'; exit; fi
if [ "$1" = auth ]; then echo '{"loggedIn":true,"authMethod":"claude.ai","apiProvider":"firstParty","subscriptionType":"max"}'; exit; fi
sid=''
while [ "$#" -gt 0 ]; do if [ "$1" = --session-id ] || [ "$1" = --resume ]; then sid="$2"; break; fi; shift; done
cat >/dev/null
printf '{"type":"system","subtype":"init","apiKeySource":"none","permissionMode":"acceptEdits","mcp_servers":[],"cwd":"%%s","session_id":"%%s"}\n' "$PWD" "$sid"
printf '{"type":"result","subtype":"success","is_error":false,"session_id":"%%s","result":"done","terminal_reason":"completed","stop_reason":"end_turn","structured_output":%s}\n' "$sid"
`, claudecode.Version, tc.result)
			if tc.result == "FAIL" {
				script = fmt.Sprintf("#!/bin/sh\nif [ \"$1\" = --version ]; then echo '%s (Claude Code)'; exit; fi\nif [ \"$1\" = auth ]; then echo '{\"loggedIn\":true,\"authMethod\":\"claude.ai\",\"apiProvider\":\"firstParty\",\"subscriptionType\":\"max\"}'; exit; fi\nexit 3\n", claudecode.Version)
			}
			if err := os.WriteFile(bin, []byte(script), 0700); err != nil {
				t.Fatal(err)
			}
			review := reviewPrinciples(t.Context(), repo, nil)
			var b strings.Builder
			renderReview(&b, review)
			if (tc.problem != "" && (!strings.Contains(review.Problem, tc.problem) || !strings.Contains(b.String(), "Review failed; no judgment was made:"))) || (tc.problem == "" && (review.Problem != "" || !strings.Contains(b.String(), "reported no scenario"))) {
				t.Fatalf("review=%+v report=%s", review, b.String())
			}
			if tc.name == "unknown property" && (review.Problem == "" || len(review.Violations) != 0 || review.Model != "claude-haiku-5-5" || !strings.Contains(b.String(), "Review failed; no judgment was made: unreadable model response")) {
				t.Fatalf("got review=%+v report=%s; want failed review without findings", review, b.String())
			}
		})
	}
}
func TestMissingRoleWhenReviewsCannotRun(t *testing.T) {
	repo := project(t, "commands:\n  checks:\n    - name: ok\n      run: 'true'\n")
	t.Setenv("PATH", t.TempDir())
	var out, stderr bytes.Buffer
	code := run([]string{repo}, &out, &stderr)
	if code != 1 || !strings.Contains(out.String(), "Review failed; no judgment was made:") || !strings.Contains(out.String(), "missing review role") {
		t.Fatalf("code=%d out=%s stderr=%s", code, out.String(), stderr.String())
	}
}
func TestNativeReviewRoleDoesNotStartClaude(t *testing.T) {
	repo := t.TempDir()
	writeFiles(t, repo, map[string]string{"README.md": "## Principles\n", "a.feature": "Feature: A", ".kogen/models.yaml": "models:\n  review: {provider: chatgpt, model: gpt-6.1-terra, effort: high}\n"})
	home := t.TempDir()
	t.Setenv("HOME", home)
	bin := filepath.Join(home, ".kogen", "claude-code", claudecode.Version, "claude")
	if err := os.MkdirAll(filepath.Dir(bin), 0700); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(home, "called")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\ntouch '"+marker+"'\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	review := reviewPrinciples(t.Context(), repo, nil)
	if review.Problem == "" {
		t.Fatalf("got clean review without login: %+v", review)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("Claude was started: %v", err)
	}
}

func TestReviewRoleRequiresModelAndEffort(t *testing.T) {
	for _, tc := range []struct{ name, fields string }{
		{"empty model", "model: '', effort: medium"},
		{"empty effort", "model: fixture, effort: ''"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := t.TempDir()
			writeFiles(t, repo, map[string]string{".kogen/models.yaml": "models:\n  review: {provider: chatgpt, " + tc.fields + "}\n"})
			_, err := reviewRole(repo)
			if err == nil || !strings.Contains(err.Error(), "model and effort") {
				t.Fatalf("review role error: %v", err)
			}
		})
	}
}

func TestAntigravityReviewUsesIsolatedWorkingDirectory(t *testing.T) {
	repo := t.TempDir()
	writeFiles(t, repo, map[string]string{"README.md": "## Principles\n", "a.feature": "Feature: A", ".kogen/models.yaml": "models:\n  review: {executor: antigravity, model: fixture, effort: low}\n", "outside.go": "private"})
	bin := t.TempDir()
	script := `#!/bin/sh
if [ -e outside.go ] || [ -e .kogen/models.yaml ]; then exit 1; fi
cat >/dev/null
printf '%s\n' '{"event":"result","result":{"status":"SUCCESS","conversation_id":"fixture","structured_output":{"violations":[]}}}'
`
	writeFiles(t, bin, map[string]string{"agy": script})
	if err := os.Chmod(filepath.Join(bin, "agy"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	r := reviewPrinciples(t.Context(), repo, nil)
	if r.Problem != "" || r.Skipped != "" {
		t.Fatalf("review: %+v", r)
	}
}
