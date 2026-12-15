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
	"github.com/KogenAI/kogen-loop/tools"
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
	var requester loop.Requester = &loop.Direct{Session: sys.New()}
	if role.Executor != "" && role.Executor != "native" {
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
		requester = &executorReview{session: session}
	}
	violations, err := runReview(ctx, provider.Role{Provider: role.Provider, Model: role.Model, Effort: role.Effort}, instructions, input, requester)
	return role.Model, violations, err
}

type executorReview struct {
	session executor.Session
	turns   int
}

func (r *executorReview) Request(ctx context.Context, req loop.Request) (*provider.Response, []any, error) {
	var in executor.Input
	if r.turns > 0 {
		in.Feedback = req.Input[len(req.Input)-1].(map[string]any)["content"].(string)
	}
	result, err := r.session.Round(ctx, in)
	if err != nil {
		return nil, nil, err
	}
	if result.Ending != executor.EndFinish {
		return nil, nil, fmt.Errorf("model review did not finish")
	}
	r.turns++
	response := &provider.Response{}
	if len(result.Structured) != 0 {
		response.Items = []map[string]any{{"type": "function_call", "name": "submit_review", "call_id": fmt.Sprintf("review_%d", r.turns), "arguments": string(result.Structured)}}
	}
	return response, req.Input, nil
}

func runReview(ctx context.Context, role provider.Role, instructions, input string, requester loop.Requester) ([]string, error) {
	var schema any
	_ = json.Unmarshal([]byte(reviewSchema), &schema)
	var submission, previous string
	var violations []string
	var problem error
	g := loop.GoalLoop{
		Round: loop.Round{
			Owner: "review", Role: role, Instructions: instructions + " Submit the violations array using submit_review.",
			Definitions: []any{map[string]any{"type": "function", "name": "submit_review", "description": "Submit the review findings", "parameters": schema}},
			Terminal:    []string{"submit_review"},
		},
		Intent: input, Requester: requester,
		Hooks: loop.Hooks{
			AfterResponse: func(_ context.Context, resp *provider.Response, _ []any) error {
				submission = ""
				for _, call := range tools.Calls(resp.Items) {
					if call.Name == "submit_review" {
						submission = call.Arguments
					}
				}
				return nil
			},
		},
		Goal: func(context.Context) ([]string, error) {
			if problem != nil && submission == previous {
				return nil, problem
			}
			previous = submission
			if submission == "" {
				problem = fmt.Errorf("model review ended without a submission: missing structured output")
			} else {
				violations, problem = decodeReview([]byte(submission))
			}
			if problem != nil {
				return []string{problem.Error()}, nil
			}
			return nil, nil
		},
	}
	result, err := g.Run(ctx, []any{map[string]any{"type": "message", "role": "user", "content": input}})
	if err != nil {
		return nil, err
	}
	if result.Outcome != loop.GoalReached {
		return nil, problem
	}
	return violations, nil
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
