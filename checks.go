package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"gopkg.in/yaml.v3"
)

const checkLimit = 15 * time.Minute

type check struct {
	Name string `yaml:"name"`
	Run  string `yaml:"run"`
}
type checkResult struct {
	Check    check
	ExitCode int
	Duration time.Duration
	Output   string
}

func checksForRepo(repo string, declared []check) []check {
	for _, c := range declared {
		if c.Name == "credo" {
			return declared
		}
	}
	data, err := os.ReadFile(filepath.Join(repo, "mix.exs"))
	if err != nil || !strings.Contains(string(data), ":kogen_credo") {
		return declared
	}
	return append(declared, check{Name: "credo", Run: "mix credo --strict --format oneline"})
}

func runCheck(repo string, c check, limit time.Duration) checkResult {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "-c", c.Run)
	cmd.Dir = repo
	// Kill the entire shell job so children cannot outlive the deadline or
	// keep the combined-output pipe open after the shell has been killed.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	start := time.Now()
	output, err := cmd.CombinedOutput()
	result := checkResult{Check: c, Duration: time.Since(start), Output: string(output)}
	if err != nil {
		result.ExitCode = -1
		if exit, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exit.ExitCode()
		} else {
			result.Output += "\n" + err.Error() + "\n"
		}
	}
	if ctx.Err() == context.DeadlineExceeded {
		result.ExitCode = -1
		result.Output = strings.TrimSuffix(result.Output, "\n") + "\ntimed out after " + limit.String() + "\n"
	}
	return result
}

func renderReport(repo string, start time.Time, results []checkResult, review *principlesReview, canon ...canonReview) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Checks for %s — %s\n\n", repo, start.UTC().Format(time.RFC3339))
	passed := 0
	for _, r := range results {
		fmt.Fprintf(&b, "## %s\n\nCommand: `%s`\n\nExit code: %d\n\nDuration: %.3f seconds\n\n", r.Check.Name, r.Check.Run, r.ExitCode, r.Duration.Seconds())
		if r.ExitCode == 0 {
			passed++
		} else {
			lines := strings.Split(strings.TrimSuffix(r.Output, "\n"), "\n")
			if len(lines) > 40 {
				lines = lines[len(lines)-40:]
			}
			// Use a fence longer than any run in the output so output remains literal.
			fence := "```"
			for strings.Contains(r.Output, fence) {
				fence += "`"
			}
			fmt.Fprintf(&b, "%s\n%s\n%s\n\n", fence, strings.Join(lines, "\n"), fence)
		}
	}
	if review != nil {
		renderReview(&b, *review)
	}
	for _, c := range canon {
		renderCanon(&b, c)
	}
	fmt.Fprintf(&b, "passed %d of %d\n", passed, len(results))
	return b.String()
}

func run(args []string, stdout, stderr io.Writer) int {
	fail := func(code int, message string) int {
		fmt.Fprintln(stderr, strings.Join(strings.Fields(message), " "))
		return code
	}
	usage := "usage: kogen-doctor <repo-dir> [<path>...] [--out <file>]"
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return fail(2, usage)
	}
	repo := args[0]
	paths := args[1:]
	out := ""
	hasOut := false
	if len(paths) >= 2 && paths[len(paths)-2] == "--out" {
		hasOut = true
		out = paths[len(paths)-1]
		paths = paths[:len(paths)-2]
	}
	for _, path := range paths {
		if strings.HasPrefix(path, "-") {
			return fail(2, usage)
		}
	}
	scope, err := makeScope(repo, paths)
	if err != nil {
		fmt.Fprintln(stderr, strings.ReplaceAll(err.Error(), "\n", "\\n"))
		return 2
	}
	configPath := filepath.Join(repo, ".kogen", "project.yaml")
	data, err := os.ReadFile(configPath)
	if err != nil {
		return fail(2, err.Error())
	}
	var config struct {
		Commands struct {
			Checks []check `yaml:"checks"`
		} `yaml:"commands"`
	}
	if err := yaml.Unmarshal(data, &config); err != nil {
		return fail(2, configPath+": "+err.Error())
	}
	if len(config.Commands.Checks) == 0 {
		return fail(2, configPath+": no commands.checks")
	}
	start := time.Now()
	checks := checksForRepo(repo, config.Commands.Checks)
	results := make([]checkResult, 0, len(checks))
	for _, c := range checks {
		results = append(results, runCheck(repo, c, checkLimit))
	}
	client := &http.Client{Timeout: reviewLimit}
	review := reviewPrinciples(repo, client, reviewEndpoint, os.Getenv("OPENAI_API_KEY"), scope)
	canon := reviewCanon(repo, client, reviewEndpoint, os.Getenv("OPENAI_API_KEY"), scope)
	report := renderReport(repo, start, results, &review, canon)
	hasModules, findings := inspectPaths(repo)
	if hasModules {
		report += "\n" + renderPaths(repo, findings)
	}
	if hasOut {
		err = os.WriteFile(out, []byte(report), 0644)
	} else {
		_, err = io.WriteString(stdout, report)
	}
	if err != nil {
		return fail(1, err.Error())
	}
	if len(findings) > 0 {
		return 1
	}
	return 0
}
