package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const reviewInstructions = `You review a repository's Gherkin scenarios against the rules written down in its README.
Report every scenario whose steps contradict one of these rules, and say which rule it contradicts.
Do not report scenarios that comply with the rules.
Write one line per contradicting scenario, quoting the rule word for word, in this form:
<feature file>: <scenario name> — "<the quoted rule>": <why the scenario contradicts it>
Return an empty violations array if there are none.`

const noRulesReason = "README.md has no section on principles or rules. To run this review, add a heading such as `## Principles` to README.md and write the rules below it"

var (
	readmeHeading = regexp.MustCompile(`^ {0,3}(#{1,6})(?:[ \t]|$)`)
	rulesWord     = regexp.MustCompile(`(?i)(?:^|[^\pL\pN_])_*(?:principles|rules)_*(?:[^\pL\pN_]|$)`)
	codeFence     = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})(.*)$")
)

type principlesReview struct {
	Skipped    string
	Problem    string
	Model      string
	Features   int
	Violations []string
}
type featureFile struct {
	Path string
	Text string
}

func findFeatures(repo string, scope reviewScope) ([]featureFile, error) {
	var features []featureFile
	err := walkReviewFiles(repo, func(root, path string) error {
		if filepath.Ext(path) != ".feature" || !scope.includes(root, path) {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		features = append(features, featureFile{Path: filepath.ToSlash(rel), Text: string(data)})
		return nil
	})
	sort.Slice(features, func(i, j int) bool { return features[i].Path < features[j].Path })
	return features, err
}

// ruleSections returns, in file order, every README section whose heading names principles or rules.
func ruleSections(readme string) string {
	var rules strings.Builder
	level := 0  // heading level of the section being copied; 0 outside one
	fence := "" // opening marker of the current fenced code block
	for _, line := range strings.SplitAfter(strings.TrimPrefix(readme, "\ufeff"), "\n") {
		text := strings.TrimRight(line, "\r\n")
		marker := codeFence.FindStringSubmatch(text)
		switch {
		case fence != "":
			if marker != nil && strings.HasPrefix(marker[1], fence) && strings.TrimSpace(marker[2]) == "" {
				fence = ""
			}
		case marker != nil && (marker[1][0] == '~' || !strings.Contains(marker[2], "`")):
			fence = marker[1]
		default:
			if heading := readmeHeading.FindStringSubmatch(text); heading != nil && (level == 0 || len(heading[1]) <= level) {
				level = 0
				if rulesWord.MatchString(text) {
					level = len(heading[1])
				}
			}
		}
		if level > 0 {
			rules.WriteString(line)
		}
	}
	return rules.String()
}
func reviewPrinciples(ctx context.Context, repo string, scope reviewScope) principlesReview {
	var review principlesReview
	features, err := findFeatures(repo, scope)
	if err != nil {
		review.Problem = "reading features: " + err.Error()
		return review
	}
	review.Features = len(features)
	if len(features) == 0 {
		review.Skipped = "no Gherkin feature files"
		return review
	}
	var readme []byte
	err = walkReviewFiles(repo, func(root, path string) error {
		if path != filepath.Join(root, "README.md") {
			return nil
		}
		var err error
		readme, err = os.ReadFile(path)
		return err
	})
	if err != nil {
		review.Problem = "reading features: " + err.Error()
		return review
	}
	rules := ruleSections(string(readme))
	if rules == "" {
		review.Skipped = noRulesReason
		return review
	}
	var input strings.Builder
	fmt.Fprintf(&input, "Rules from README.md:\n\n%s\n", rules)
	for _, f := range features {
		fmt.Fprintf(&input, "\nFeature file %s:\n\n%s\n", f.Path, f.Text)
	}
	review.Model, review.Violations, err = modelReview(ctx, repo, reviewInstructions, input.String())
	if err != nil {
		review.Problem = err.Error()
	}
	return review
}
func renderReview(b *strings.Builder, review principlesReview) {
	b.WriteString("## Scenario review\n\n")
	switch {
	case review.Skipped != "":
		fmt.Fprintf(b, "Not run: %s.\n\n", review.Skipped)
	case review.Problem != "":
		fmt.Fprintf(b, "Model: %s\n\nReview failed; no judgment was made: %s\n\n", review.Model, review.Problem)
	default:
		fmt.Fprintf(b, "Model: %s\n\nFeature files reviewed: %d\n\n", review.Model, review.Features)
		if len(review.Violations) == 0 {
			b.WriteString("The model reported no scenario that a principle forbids.\n\n")
		} else {
			fmt.Fprintf(b, "The model reported these scenarios as forbidden by a principle:\n\n")
			for _, v := range review.Violations {
				fmt.Fprintf(b, "- %s\n", v)
			}
			b.WriteString("\n")
		}
		b.WriteString("Model judgments can be wrong; confirm each before acting on it.\n\n")
	}
}
