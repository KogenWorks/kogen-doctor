package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

type canonReview struct {
	Checks       []string
	CheckProblem string
	Problem      string
	Violations   []string
}

var canonSummary = regexp.MustCompile(`^.*:\s*[0-9]+\s*$`)

func reviewCanon(repo string, client *http.Client, endpoint, key string, scope reviewScope) canonReview {
	var review canonReview
	rules, err := exec.Command("kogen-canon", "rules", repo, "--phase", "doctor").CombinedOutput()
	if err != nil {
		review.Problem = fmt.Sprintf("canon rules failed: %v: %s", err, strings.TrimSpace(string(rules)))
	}
	checks, checkErr := exec.Command("kogen-canon", "check", repo).CombinedOutput()
	if checkErr != nil {
		if exit, ok := checkErr.(*exec.ExitError); !ok || exit.ExitCode() != 1 {
			review.CheckProblem = fmt.Sprintf("canon check failed: %v: %s", checkErr, strings.TrimSpace(string(checks)))
		}
	}
	if review.CheckProblem == "" {
		for _, line := range strings.Split(string(checks), "\n") {
			line = strings.TrimSpace(line)
			if line != "" && !canonSummary.MatchString(line) {
				review.Checks = append(review.Checks, line)
			}
		}
	}
	if review.Problem != "" {
		return review
	}
	if strings.TrimSpace(string(rules)) == "" {
		review.Problem = "canon rules returned no rules"
		return review
	}
	var input strings.Builder
	fmt.Fprintf(&input, "Canon rules:\n%s\nRepository source files:\n", rules)
	err = filepath.WalkDir(repo, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if path != repo && entry.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() || filepath.Ext(path) == ".md" || filepath.Ext(path) == ".feature" || !scope.includes(repo, path) {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
			return nil
		}
		rel, err := filepath.Rel(repo, path)
		if err != nil {
			return err
		}
		fmt.Fprintf(&input, "\nFile %s:\n%s\n", filepath.ToSlash(rel), data)
		return nil
	})
	if err != nil {
		review.Problem = "reading repository source: " + err.Error()
		return review
	}
	if key == "" {
		review.Problem = "OPENAI_API_KEY is not set"
		return review
	}
	var body bytes.Buffer
	encoder := json.NewEncoder(&body)
	encoder.SetEscapeHTML(false)
	err = encoder.Encode(map[string]string{"model": reviewModel, "instructions": "Review the repository source against the canon rules. Report each violation with its rule ID and source file and line. Do not report compliant code. If there are no violations, reply exactly: NO VIOLATIONS", "input": input.String()})
	if err != nil {
		review.Problem = err.Error()
		return review
	}
	req, err := http.NewRequest(http.MethodPost, endpoint, &body)
	if err != nil {
		review.Problem = err.Error()
		return review
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)
	resp, err := client.Do(req)
	if err != nil {
		review.Problem = "model request failed: " + err.Error()
		return review
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		review.Problem = "reading model response: " + err.Error()
		return review
	}
	if resp.StatusCode != http.StatusOK {
		review.Problem = fmt.Sprintf("model request returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
		return review
	}
	text, problem := responseText(data)
	if problem != "" {
		review.Problem = problem
		return review
	}
	if strings.TrimSpace(text) != noViolations {
		for _, line := range strings.Split(text, "\n") {
			if line = strings.TrimSpace(line); line != "" {
				review.Violations = append(review.Violations, line)
			}
		}
	}
	return review
}

func renderCanon(b *strings.Builder, review canonReview) {
	b.WriteString("## Canon review\n\n")
	if review.CheckProblem != "" {
		fmt.Fprintf(b, "Canon check failed: %s\n\n", review.CheckProblem)
	}
	for _, finding := range review.Checks {
		fmt.Fprintf(b, "- %s\n", finding)
	}
	if len(review.Checks) > 0 {
		b.WriteString("\n")
	}
	if review.Problem != "" {
		fmt.Fprintf(b, "Review failed; no judgment was made: %s\n\n", review.Problem)
		return
	}
	if len(review.Violations) == 0 {
		b.WriteString("The model reported no canon violations.\n\n")
	} else {
		for _, finding := range review.Violations {
			fmt.Fprintf(b, "- %s\n", finding)
		}
		b.WriteString("\n")
	}
	b.WriteString("Model judgments can be wrong; confirm each before acting on it.\n\n")
}
