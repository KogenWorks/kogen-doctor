package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	termGrace           = 5 * time.Second
	harnessClaudeCode   = "claude-code"
	harnessAntigravity  = "antigravity"
	claudeModel         = "sonnet"
	claudeEffort        = "low"
	antigravityModel    = "gemini-4-hydrogen"
	antigravityEffort   = "low"
	antigravitySentence = "Do not use tools and do not wait for plan approval. Answer with the structured output."
	reviewSchema        = `{"type":"object","properties":{"violations":{"type":"array","items":{"type":"string"}}},"required":["violations"],"additionalProperties":false}`
	noHarnessMessage    = "no signed-in model found: sign in to Claude Code (claude) or Antigravity (agy)"
)

type reviewHarness struct {
	name  string
	path  string
	model string
}

type partOutcome struct {
	violations []string
	models     []string
}

func isClaudeBlockedEnv(key string) bool {
	switch key {
	case "ANTHROPIC_API_KEY",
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
		"CLAUDE_CODE_ENTRYPOINT":
		return true
	}
	return false
}

func claudeEnv() []string {
	src := os.Environ()
	out := make([]string, 0, len(src))
	for _, entry := range src {
		key, _, _ := strings.Cut(entry, "=")
		if isClaudeBlockedEnv(key) {
			continue
		}
		out = append(out, entry)
	}
	return out
}

func runInTempDir(ctx context.Context, path string, args []string, env []string, stdin io.Reader) ([]byte, []byte, error) {
	dir, err := os.MkdirTemp("", "doctor-review-")
	if err != nil {
		return nil, nil, err
	}
	defer os.RemoveAll(dir)
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = dir
	cmd.Env = env
	cmd.Stdin = stdin
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	stopped := make(chan struct{})
	var (
		cancelMu sync.Mutex
		killDone chan struct{}
	)
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		pgid := cmd.Process.Pid
		err := syscall.Kill(-pgid, syscall.SIGTERM)
		if errors.Is(err, syscall.ESRCH) {
			return nil
		}
		cancelMu.Lock()
		select {
		case <-stopped:
			cancelMu.Unlock()
			return err
		default:
		}
		if killDone == nil {
			killDone = make(chan struct{})
			go func() {
				defer close(killDone)
				timer := time.NewTimer(termGrace)
				defer timer.Stop()
				select {
				case <-timer.C:
					_ = syscall.Kill(-pgid, syscall.SIGKILL)
				case <-stopped:
				}
			}()
		}
		cancelMu.Unlock()
		return err
	}
	cmd.WaitDelay = termGrace
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()
	cancelMu.Lock()
	close(stopped)
	done := killDone
	cancelMu.Unlock()
	if done != nil {
		<-done
	}
	return stdout.Bytes(), stderr.Bytes(), err
}

func selectHarness(ctx context.Context) (reviewHarness, error) {
	if path, err := exec.LookPath("claude"); err == nil {
		if claudeSignedIn(ctx, path) {
			return reviewHarness{name: harnessClaudeCode, path: path, model: claudeModel}, nil
		}
		if ctx.Err() != nil {
			return reviewHarness{}, ctx.Err()
		}
	}
	if path, err := exec.LookPath("agy"); err == nil {
		if agySignedIn(ctx, path) {
			return reviewHarness{name: harnessAntigravity, path: path, model: antigravityModel}, nil
		}
		if ctx.Err() != nil {
			return reviewHarness{}, ctx.Err()
		}
	}
	return reviewHarness{}, fmt.Errorf(noHarnessMessage)
}

func claudeSignedIn(ctx context.Context, path string) bool {
	stdout, _, err := runInTempDir(ctx, path, []string{"auth", "status", "--json"}, claudeEnv(), nil)
	if err != nil {
		return false
	}
	var status struct {
		LoggedIn    bool   `json:"loggedIn"`
		APIProvider string `json:"apiProvider"`
		AuthMethod  string `json:"authMethod"`
	}
	if err := json.Unmarshal(stdout, &status); err != nil {
		return false
	}
	return status.LoggedIn && status.APIProvider == "firstParty" && (status.AuthMethod == "claude.ai" || status.AuthMethod == "oauth_token")
}

func agySignedIn(ctx context.Context, path string) bool {
	_, _, err := runInTempDir(ctx, path, []string{"login", "--status"}, nil, nil)
	return err == nil
}

func reviewPart(ctx context.Context, h reviewHarness, instructions, input string) (partOutcome, error) {
	switch h.name {
	case harnessClaudeCode:
		return runClaudePart(ctx, h.path, instructions, input)
	case harnessAntigravity:
		return runAntigravityPart(ctx, h.path, instructions, input)
	default:
		return partOutcome{}, fmt.Errorf(noHarnessMessage)
	}
}

func runClaudePart(ctx context.Context, path, instructions, input string) (partOutcome, error) {
	args := []string{
		"-p",
		"--model", claudeModel,
		"--effort", claudeEffort,
		"--output-format", "json",
		"--json-schema", reviewSchema,
		"--tools", "",
		"--strict-mcp-config",
		"--mcp-config", `{"mcpServers":{}}`,
		"--setting-sources", "",
		"--no-session-persistence",
		"--disable-slash-commands",
		"--system-prompt", instructions,
	}
	stdout, stderr, err := runInTempDir(ctx, path, args, claudeEnv(), strings.NewReader(input))
	if err != nil {
		if ctx.Err() != nil {
			return partOutcome{}, ctx.Err()
		}
		msg := strings.TrimSpace(string(stderr))
		if msg != "" {
			return partOutcome{}, fmt.Errorf("claude-code failed: %w: %s", err, msg)
		}
		return partOutcome{}, fmt.Errorf("claude-code failed: %w", err)
	}
	var result struct {
		IsError          bool                       `json:"is_error"`
		Result           string                     `json:"result"`
		Errors           []string                   `json:"errors"`
		ModelUsage       map[string]json.RawMessage `json:"modelUsage"`
		StructuredOutput json.RawMessage            `json:"structured_output"`
	}
	if err := json.Unmarshal(stdout, &result); err != nil {
		return partOutcome{}, fmt.Errorf("unreadable model response: %w", err)
	}
	models := make([]string, 0, len(result.ModelUsage))
	for name := range result.ModelUsage {
		models = append(models, name)
	}
	if result.IsError {
		reason := strings.Join(result.Errors, "; ")
		if reason == "" {
			reason = result.Result
		}
		if reason == "" {
			reason = "error result"
		}
		return partOutcome{models: models}, fmt.Errorf("claude-code error: %s", reason)
	}
	trimmed := bytes.TrimSpace(result.StructuredOutput)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return partOutcome{models: models}, fmt.Errorf("model review ended without a submission: missing structured output")
	}
	violations, err := decodeReview(trimmed)
	if err != nil {
		return partOutcome{models: models}, err
	}
	return partOutcome{violations: violations, models: models}, nil
}

func runAntigravityPart(ctx context.Context, path, instructions, input string) (partOutcome, error) {
	args := []string{
		"--model", antigravityModel,
		"--effort", antigravityEffort,
		"--mode", "plan",
		"--input-format", "stream-json",
		"--output-format", "stream-json",
		"-p=",
		"--json-schema", reviewSchema,
	}
	content := antigravitySentence + "\n\n" + instructions + "\n\n" + input
	payload, err := json.Marshal(map[string]any{
		"event": "user",
		"message": map[string]any{
			"role":    "user",
			"content": content,
		},
	})
	if err != nil {
		return partOutcome{}, err
	}
	payload = append(payload, '\n')
	stdout, stderr, err := runInTempDir(ctx, path, args, nil, bytes.NewReader(payload))
	if err != nil {
		if ctx.Err() != nil {
			return partOutcome{}, ctx.Err()
		}
		msg := strings.TrimSpace(string(stderr))
		if msg != "" {
			return partOutcome{}, fmt.Errorf("antigravity failed: %w: %s", err, msg)
		}
		return partOutcome{}, fmt.Errorf("antigravity failed: %w", err)
	}
	reader := bufio.NewReader(bytes.NewReader(stdout))
	for {
		line, readErr := reader.ReadBytes('\n')
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) > 0 {
			var event struct {
				Event  string `json:"event"`
				Result struct {
					Status           string          `json:"status"`
					StructuredOutput json.RawMessage `json:"structured_output"`
				} `json:"result"`
			}
			if err := json.Unmarshal(trimmed, &event); err != nil {
				return partOutcome{}, fmt.Errorf("unreadable model response: %w", err)
			}
			if event.Event == "result" {
				if event.Result.Status != "SUCCESS" {
					return partOutcome{}, fmt.Errorf("antigravity error: status %s", event.Result.Status)
				}
				so := bytes.TrimSpace(event.Result.StructuredOutput)
				if len(so) == 0 || bytes.Equal(so, []byte("null")) {
					return partOutcome{}, fmt.Errorf("model review ended without a submission: missing structured output")
				}
				violations, err := decodeReview(so)
				if err != nil {
					return partOutcome{}, err
				}
				return partOutcome{violations: violations}, nil
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return partOutcome{}, fmt.Errorf("unreadable model response: %w", readErr)
		}
	}
	return partOutcome{}, fmt.Errorf("model review ended without a result event")
}

func decodeReview(structured []byte) ([]string, error) {
	var output struct {
		Violations *[]*string `json:"violations"`
	}
	decoder := json.NewDecoder(bytes.NewReader(structured))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&output); err != nil {
		return nil, fmt.Errorf("unreadable model response: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("unreadable model response: trailing JSON value")
		}
		return nil, fmt.Errorf("unreadable model response: %w", err)
	}
	if output.Violations == nil {
		return nil, fmt.Errorf("model response missing violations")
	}
	violations := make([]string, 0, len(*output.Violations))
	for _, line := range *output.Violations {
		if line == nil {
			return nil, fmt.Errorf("model response contains a non-string violation")
		}
		violations = append(violations, *line)
	}
	return violations, nil
}
