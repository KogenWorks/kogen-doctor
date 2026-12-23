package main

import (
	"context"
	"fmt"
	"github.com/KogenAI/kogen-loop/sys"
	"gopkg.in/yaml.v3"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"syscall"
	"time"
)

type check struct {
	Name string `yaml:"name"`
	Run  string `yaml:"run"`
}
type checkResult struct {
	Check    check
	ExitCode int
	Duration time.Duration
	CPUTime  time.Duration
	Cores    int
	Output   string
}

const (
	lowUtilisationFraction = 0.25
	lowUtilisationMinWall  = 10 * time.Second
	waitingLine            = "Waiting: low utilisation, so the command mostly waited instead of computing. Look for: a process-global resource that forces a serial chain; a small fixed pool of helpers or connections in front of many concurrent cases; a pool smaller than the concurrency limit; fixed sleeps or polled locks (measure wait against hold before replacing them)."
)

var kogenCredo = regexp.MustCompile(`:kogen_credo(?:[^\pL\pN_]|$)`)

func checksForRepo(repo string, declared []check) []check {
	for _, c := range declared {
		if c.Name == "credo" {
			return declared
		}
	}
	data, err := os.ReadFile(filepath.Join(repo, "mix.exs"))
	if err != nil {
		return declared
	}
	if kogenCredo.Match(data) {
		return append(declared, check{Name: "credo", Run: "mix credo --strict --format oneline"})
	}
	return declared
}
func runCheck(ctx context.Context, repo string, c check) checkResult {
	cmd := exec.CommandContext(ctx, "sh", "-c", c.Run)
	cmd.Dir = repo
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	start := time.Now()
	output, err := cmd.CombinedOutput()
	result := checkResult{Check: c, Duration: time.Since(start), Cores: runtime.NumCPU(), Output: string(output)}
	if cmd.ProcessState != nil {
		result.CPUTime = cmd.ProcessState.UserTime() + cmd.ProcessState.SystemTime()
	}
	if err != nil {
		result.ExitCode = -1
		if exit, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exit.ExitCode()
		} else {
			result.Output += "\n" + err.Error() + "\n"
		}
	}
	return result
}

// exitCauses lists why a run ends with status 1, as the report names them.
func exitCauses(results []checkResult, review principlesReview, canon canonReview, oldPaths int) []string {
	failedChecks, failedCommands, failedReviews, roleProblems := 0, 0, 0, 0
	for _, r := range results {
		if r.ExitCode != 0 {
			failedChecks++
		}
	}
	if canon.CheckProblem != "" {
		failedCommands++
	}
	if canon.RulesFailed {
		failedCommands++
	} else if canon.Problem != "" {
		failedReviews++
	}
	if review.Problem != "" {
		failedReviews++
	}
	if canon.RoleProblem != "" {
		roleProblems++
	}
	var causes []string
	for _, cause := range []struct {
		name  string
		count int
	}{
		{"failed checks", failedChecks},
		{"kogen-canon findings", len(canon.Checks)},
		{"failed kogen-canon commands", failedCommands},
		{"failed reviews", failedReviews},
		{"review role problems", roleProblems},
		{"old module paths", oldPaths},
	} {
		if cause.count > 0 {
			causes = append(causes, fmt.Sprintf("%s (%d)", cause.name, cause.count))
		}
	}
	return causes
}
func renderReport(repo string, start time.Time, results []checkResult, review *principlesReview, causes []string, canon ...canonReview) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Checks for %s — %s\n\n", repo, start.UTC().Format(time.RFC3339))
	passed := 0
	for _, r := range results {
		fmt.Fprintf(&b, "## %s\n\nCommand: `%s`\n\nExit code: %d\n\nDuration: %.3f seconds\n\n", r.Check.Name, r.Check.Run, r.ExitCode, r.Duration.Seconds())
		if r.CPUTime > 0 && r.Duration > 0 && r.Cores > 0 {
			utilisation := r.CPUTime.Seconds() / (r.Duration.Seconds() * float64(r.Cores))
			fmt.Fprintf(&b, "Utilisation: %.0f%% (%.1f CPU seconds in %.1f seconds on %d cores)\n\n", math.Round(utilisation*100), r.CPUTime.Seconds(), r.Duration.Seconds(), r.Cores)
			if utilisation < lowUtilisationFraction && r.Duration >= lowUtilisationMinWall {
				fmt.Fprintf(&b, "%s\n\n", waitingLine)
			}
		}
		if r.ExitCode == 0 {
			passed++
		} else {
			lines := strings.Split(strings.TrimSuffix(r.Output, "\n"), "\n")
			if len(lines) > 40 {
				lines = lines[len(lines)-40:]
			}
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
	if len(causes) > 0 {
		fmt.Fprintf(&b, "Exit status 1: %s\n", strings.Join(causes, ", "))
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
	var paths []string
	out := ""
	hasOut := false
	for i := 1; i < len(args); i++ {
		arg := args[i]
		if arg == "--out" || strings.HasPrefix(arg, "--out=") {
			if hasOut {
				return fail(2, usage)
			}
			hasOut = true
			if arg == "--out" {
				if i+1 == len(args) || strings.HasPrefix(args[i+1], "-") {
					return fail(2, usage)
				}
				i++
				out = args[i]
			} else {
				out = strings.TrimPrefix(arg, "--out=")
			}
			if out == "" {
				return fail(2, usage)
			}
		} else if strings.HasPrefix(arg, "-") {
			return fail(2, usage)
		} else {
			paths = append(paths, arg)
		}
	}
	scope, err := makeScope(repo, paths)
	if err != nil {
		fmt.Fprintln(stderr, strings.ReplaceAll(err.Error(), "\n", `\n`))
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
		results = append(results, runCheck(context.Background(), repo, c))
	}
	session := sys.New()
	stop := session.WatchSignals()
	review := reviewPrinciples(session.Context(), repo, scope)
	var canon canonReview
	if session.Err() == nil {
		canon = reviewCanon(session.Context(), repo, scope)
	}
	stop()
	if in, ok := session.Err().(*sys.Interrupted); ok {
		return fail(in.ExitCode(), in.Error())
	}
	// With no principles review, a role error shows only if the canon review did not already fail on it.
	if review.Skipped != "" {
		if _, roleErr := reviewRole(repo); roleErr != nil && canon.Problem != roleErr.Error() {
			canon.RoleProblem = roleErr.Error()
		}
	}
	audited, findings := inspectPaths(repo)
	causes := exitCauses(results, review, canon, len(findings))
	report := renderReport(repo, start, results, &review, causes, canon)
	if audited {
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
	if len(causes) > 0 {
		return 1
	}
	return 0
}
