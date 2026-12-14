package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	coordinator "github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-executor/executor"
	"github.com/KogenAI/kogen-executor/executor/antigravity"
	"github.com/KogenAI/kogen-executor/executor/claudecode"
	"github.com/KogenAI/kogen-loop/loop"
	"github.com/KogenAI/kogen-loop/provider"
	"github.com/KogenAI/kogen-loop/sys"
	"gopkg.in/yaml.v3"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func reviewRole(repo string) (coordinator.Role, error) {
	found := false
	var team []byte
	for _, name := range []string{".kogen/models.yaml", ".kogen/local/models.yaml"} {
		data, err := os.ReadFile(filepath.Join(repo, name))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return coordinator.Role{}, err
		}
		if name == ".kogen/models.yaml" {
			team = data
		}
		var doc struct {
			Models map[string]yaml.Node `yaml:"models"`
		}
		if err := yaml.Unmarshal(data, &doc); err != nil {
			return coordinator.Role{}, err
		}
		if _, ok := doc.Models["review"]; ok {
			found = true
		}
	}
	if !found {
		return coordinator.Role{}, fmt.Errorf("missing review role: configure models.review in .kogen/models.yaml or .kogen/local/models.yaml")
	}
	root := repo
	if team == nil {
		dir, err := os.MkdirTemp("", "doctor-lineup-")
		if err != nil {
			return coordinator.Role{}, err
		}
		defer os.RemoveAll(dir)
		local, err := os.ReadFile(filepath.Join(repo, ".kogen/local/models.yaml"))
		if err != nil {
			return coordinator.Role{}, err
		}
		if err = os.MkdirAll(filepath.Join(dir, ".kogen"), 0700); err != nil {
			return coordinator.Role{}, err
		}
		if err = os.WriteFile(filepath.Join(dir, ".kogen/models.yaml"), local, 0600); err != nil {
			return coordinator.Role{}, err
		}
		root = dir
	}
	cfg, err := coordinator.LoadModels(root)
	if err != nil {
		return coordinator.Role{}, fmt.Errorf("review role executor or lineup invalid: %w", err)
	}
	role := cfg.Roles["review"]
	switch role.Executor {
	case "claude-code", "antigravity":
	case "", "native":
		if role.Provider != "chatgpt" && role.Provider != "supergrok" {
			return role, fmt.Errorf("review role has unsupported provider %s", role.Provider)
		}
		if role.BaseURL != "" {
			return role, fmt.Errorf("review role has unsupported base URL")
		}
	default:
		return role, fmt.Errorf("review role has unsupported executor %s", role.Executor)
	}
	if strings.TrimSpace(role.Model) == "" || strings.TrimSpace(role.Effort) == "" {
		return role, fmt.Errorf("review role must specify model and effort in models.review")
	}
	return role, nil
}

const reviewSchema = `{"type":"object","properties":{"violations":{"type":"array","items":{"type":"string"}}},"required":["violations"],"additionalProperties":false}`

func modelReview(ctx context.Context, repo, instructions, input string) (string, []string, error) {
	role, err := reviewRole(repo)
	if err != nil {
		return role.Model, nil, err
	}
	var structured json.RawMessage
	if role.Executor == "" || role.Executor == "native" {
		var schema any
		_ = json.Unmarshal([]byte(reviewSchema), &schema)
		rd := loop.Round{Owner: "review", Role: provider.Role{Provider: role.Provider, Model: role.Model, Effort: role.Effort}, Instructions: instructions + " Submit your completed review using the finish tool.", Definitions: []any{map[string]any{"type": "function", "name": "finish", "description": "Submit the completed review", "parameters": schema}}, Terminal: []string{"finish"}}
		result, e := loop.Run(ctx, rd, []any{map[string]any{"type": "message", "role": "user", "content": input}}, &loop.Direct{Session: sys.New()}, loop.Hooks{})
		if e != nil {
			return role.Model, nil, e
		}
		if result.Terminal == nil {
			return role.Model, nil, fmt.Errorf("model review ended without a submission")
		}
		structured = json.RawMessage(result.Terminal.Arguments)
	} else {
		home, e := os.UserHomeDir()
		if e != nil {
			return role.Model, nil, e
		}
		dir, e := os.MkdirTemp("", "doctor-review-")
		if e != nil {
			return role.Model, nil, e
		}
		defer os.RemoveAll(dir)
		root, e := filepath.Abs(repo)
		if e != nil {
			return role.Model, nil, e
		}
		var adapter executor.Executor
		if role.Executor == "antigravity" {
			root = dir
			adapter = antigravity.NewReadOnly()
		} else {
			binary, e := os.Executable()
			if e != nil {
				return role.Model, nil, e
			}
			token, _ := provider.ClaudeCodeToken(home)
			adapter = claudecode.New(claudecode.Options{Home: home, HookCommand: []string{binary, claudecode.HookSubcommand}, Token: token})
		}
		session, e := adapter.Start(ctx, executor.Task{Role: executor.RoleReview, Root: root, Home: home, Dir: dir, Model: role.Model, Effort: role.Effort, Brief: executor.Brief{Stable: instructions, Dynamic: input}, Schema: json.RawMessage(reviewSchema)}, nil)
		if e != nil {
			return role.Model, nil, e
		}
		defer session.Close()
		result, e := session.Round(ctx, executor.Input{})
		if e != nil {
			return role.Model, nil, e
		}
		if result.Ending != executor.EndFinish {
			return role.Model, nil, fmt.Errorf("model review did not finish")
		}
		if len(result.Structured) == 0 {
			return role.Model, nil, fmt.Errorf("model review missing structured output")
		}
		structured = result.Structured
	}
	var output struct {
		Violations *[]*string `json:"violations"`
	}
	decoder := json.NewDecoder(bytes.NewReader(structured))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&output); err != nil {
		return role.Model, nil, fmt.Errorf("unreadable model response: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return role.Model, nil, fmt.Errorf("unreadable model response: trailing JSON value")
		}
		return role.Model, nil, fmt.Errorf("unreadable model response: %w", err)
	}
	if output.Violations == nil {
		return role.Model, nil, fmt.Errorf("model response missing violations")
	}
	violations := make([]string, 0, len(*output.Violations))
	for _, line := range *output.Violations {
		if line == nil {
			return role.Model, nil, fmt.Errorf("model response contains a non-string violation")
		}
		violations = append(violations, *line)
	}
	return role.Model, violations, nil
}
