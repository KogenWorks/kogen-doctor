package main

import (
	"context"
	"fmt"
	"github.com/KogenAI/kogen-loop/sys"
	"gopkg.in/yaml.v3"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"
)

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
	if err != nil {
		return declared
	}
	var quote, sigil string
	var raw bool
	type interpolation struct {
		quote, sigil string
		raw          bool
		depth        int
	}
	var stack []interpolation
	for _, line := range strings.Split(string(data), "\n") {
		for i := 0; i < len(line); i++ {
			c := line[i]
			if (sigil != "" && !raw || quote != "") && strings.HasPrefix(line[i:], "#{") {
				stack = append(stack, interpolation{quote, sigil, raw, 1})
				quote, sigil = "", ""
				i++
				continue
			}
			if sigil != "" {
				if c == '\\' && !raw {
					i++
				} else if strings.HasPrefix(line[i:], sigil) && (len(sigil) != 3 || strings.Trim(line[:i], " \t") == "") {
					i += len(sigil) - 1
					sigil = ""
				}
				continue
			}
			if quote != "" {
				if c == '\\' {
					i++
				} else if strings.HasPrefix(line[i:], quote) && (len(quote) != 3 || strings.Trim(line[:i], " \t") == "") {
					i += len(quote) - 1
					quote = ""
				}
				continue
			}
			if c == '?' && (i == 0 || !elixirNameRuneBefore(line[:i])) && i+1 < len(line) {
				if len(stack) > 0 {
					j := i + 1
					if line[j] == '\\' && j+1 < len(line) {
						j++
					}
					if line[j] == '{' || line[j] == '}' {
						i = j
						continue
					}
				}
				if line[i+1] == '"' || line[i+1] == '\'' || line[i+1] == '#' || line[i+1] == '~' {
					i++
					continue
				}
				if line[i+1] == '\\' && i+2 < len(line) && (line[i+2] == '"' || line[i+2] == '\'' || line[i+2] == '#' || line[i+2] == '~') {
					i += 2
					continue
				}
			}
			if c == '#' {
				break
			}
			if len(stack) > 0 {
				top := &stack[len(stack)-1]
				if c == '{' {
					top.depth++
				}
				if c == '}' {
					top.depth--
					if top.depth == 0 {
						quote, sigil, raw = top.quote, top.sigil, top.raw
						stack = stack[:len(stack)-1]
					}
					continue
				}
			}
			if c == '~' && i+2 < len(line) && ((line[i+1] >= 'a' && line[i+1] <= 'z') || (line[i+1] >= 'A' && line[i+1] <= 'Z')) {
				j := i + 2
				if line[i+1] >= 'A' && line[i+1] <= 'Z' {
					for j < len(line) && ((line[j] >= 'A' && line[j] <= 'Z') || (line[j] >= '0' && line[j] <= '9')) {
						j++
					}
				}
				if j == len(line) {
					continue
				}
				open := line[j]
				closers := map[byte]byte{'(': ')', '[': ']', '{': '}', '<': '>', '/': '/', '|': '|', '"': '"', '\'': '\''}
				if close, ok := closers[open]; ok {
					raw = line[i+1] >= 'A' && line[i+1] <= 'Z'
					sigil = string(close)
					i = j
					if (open == '"' || open == '\'') && strings.HasPrefix(line[i:], strings.Repeat(string(open), 3)) {
						sigil = strings.Repeat(string(close), 3)
						i += 2
					}
					continue
				}
			}
			if len(stack) == 0 && c == ':' && (i == 0 || line[i-1] != ':') && (strings.HasPrefix(line[i:], `:"kogen_credo"`) || strings.HasPrefix(line[i:], `:'kogen_credo'`)) {
				return append(declared, check{Name: "credo", Run: "mix credo --strict --format oneline"})
			}
			if c == '"' || c == '\'' {
				quote = line[i : i+1]
				if strings.HasPrefix(line[i:], strings.Repeat(quote, 3)) {
					quote = strings.Repeat(quote, 3)
					i += 2
				}
				continue
			}
			const atom = ":kogen_credo"
			if len(stack) == 0 && strings.HasPrefix(line[i:], atom) && (i == 0 || line[i-1] != ':') {
				rest := line[i+len(atom):]
				r, _ := utf8.DecodeRuneInString(rest)
				if len(rest) == 0 || !elixirNameRune(r) {
					return append(declared, check{Name: "credo", Run: "mix credo --strict --format oneline"})
				}
			}
		}
	}
	return declared
}
func elixirNameRuneBefore(s string) bool {
	r, _ := utf8.DecodeLastRuneInString(s)
	return elixirNameRune(r)
}
func elixirNameRune(r rune) bool {
	return unicode.In(r, unicode.L, unicode.Nl, unicode.Mn, unicode.Mc, unicode.Nd, unicode.Pc) || r == '@' || r == '?' || r == '!'
}
func runCheck(ctx context.Context, repo string, c check) checkResult {
	cmd := exec.CommandContext(ctx, "sh", "-c", c.Run)
	cmd.Dir = repo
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
	roleProblem := false
	if review.Skipped != "" && canon.Problem != "" {
		if _, roleErr := reviewRole(repo); roleErr != nil {
			roleProblem = true
			if canon.Problem != roleErr.Error() {
				canon.Problem += "; " + roleErr.Error()
			}
		}
	}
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
	if len(findings) > 0 || review.ModelFailed || canon.ModelFailed || roleProblem {
		return 1
	}
	return 0
}
