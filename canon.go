package main

import (
	"bytes"
	"context"
	"fmt"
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
	ModelFailed  bool
	Violations   []string
}

var canonSummary = regexp.MustCompile(`^[^\s\p{Z}\x{0085}\x0b]+:[\s\p{Z}\x{0085}\x0b]*[0-9]+$`)

func reviewCanon(ctx context.Context, repo string, scope reviewScope) canonReview {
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
	err = writeCanonSources(&input, repo, scope)
	if err != nil {
		review.Problem = "reading repository source: " + err.Error()
		return review
	}
	_, review.Violations, err = modelReview(ctx, repo, "Review the repository source against the canon rules. Report each violation with its rule ID and source file and line. Do not report compliant code. Return an empty violations array if there are none.", input.String())
	if err != nil {
		review.Problem = err.Error()
		review.ModelFailed = true
	}
	return review
}
func writeCanonSources(input *strings.Builder, repo string, scope reviewScope) error {
	return walkReviewFiles(repo, func(root, path string) error {
		if filepath.Ext(path) == ".md" || filepath.Ext(path) == ".feature" || !scope.includes(root, path) {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		fmt.Fprintf(input, "\nFile %s:\n%s\n", filepath.ToSlash(rel), data)
		return nil
	})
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
