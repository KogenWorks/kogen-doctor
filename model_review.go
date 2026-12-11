package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	coordinator "github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-executor/executor"
	"github.com/KogenAI/kogen-executor/executor/claudecode"
	"github.com/KogenAI/kogen-loop/provider"
	"gopkg.in/yaml.v3"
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
		return coordinator.Role{}, fmt.Errorf("missing review role")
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
		return coordinator.Role{}, err
	}
	role := cfg.Roles["review"]
	if role.Executor != "claude-code" {
		return role, fmt.Errorf("review role requires executor: claude-code")
	}
	return role, nil
}

func modelReview(repo, instructions, input string) (string, []string, error) {
	role, err := reviewRole(repo)
	if err != nil {
		return role.Model, nil, err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return role.Model, nil, err
	}
	binary, err := os.Executable()
	if err != nil {
		return role.Model, nil, err
	}
	dir, err := os.MkdirTemp("", "doctor-review-")
	if err != nil {
		return role.Model, nil, err
	}
	defer os.RemoveAll(dir)
	root, err := filepath.Abs(repo)
	if err != nil {
		return role.Model, nil, err
	}
	token, _ := provider.ClaudeCodeToken(home)
	adapter := claudecode.New(claudecode.Options{Home: home, HookCommand: []string{binary, claudecode.HookSubcommand}, Token: token})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	session, err := adapter.Start(ctx, executor.Task{Role: executor.RoleReview, Root: root, Home: home, Dir: dir, Model: role.Model, Effort: role.Effort, Brief: executor.Brief{Stable: instructions, Dynamic: input}, Schema: json.RawMessage(`{"type":"object","properties":{"violations":{"type":"array","items":{"type":"string"}}},"required":["violations"],"additionalProperties":false}`)}, nil)
	if err != nil {
		return role.Model, nil, err
	}
	defer session.Close()
	result, err := session.Round(ctx, executor.Input{})
	if err != nil {
		return role.Model, nil, err
	}
	var output struct {
		Violations *[]*string `json:"violations"`
	}
	if result.Ending != executor.EndFinish {
		return role.Model, nil, fmt.Errorf("model review did not finish")
	}
	if err := json.Unmarshal(result.Structured, &output); err != nil {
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
