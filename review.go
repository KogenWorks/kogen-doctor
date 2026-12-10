package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	reviewModel    = "gpt-6-luna"
	reviewEndpoint = "https://api.openai.com/v1/responses"
	reviewLimit    = 5 * time.Minute
	noViolations   = "NO VIOLATIONS"
)

const reviewInstructions = `You review a repository's Gherkin feature files against the Room principles in its README.
Report every scenario whose steps prove behaviour that a principle forbids, for example a hard stop on time or on count.
Do not report scenarios that comply with the principles.
Write one line per violating scenario, in this form:
<feature file>: <scenario name> — <the principle it breaks and why>
If no scenario violates a principle, reply with exactly: ` + noViolations

// principlesReview is the outcome of the model review. A review whose
// Problem is set did not complete and must not be read as a clean one.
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

// findFeatures returns every Gherkin feature document in the repository,
// ordered by path. Version-control metadata is not part of the repository.
func findFeatures(repo string) ([]featureFile, error) {
	var features []featureFile
	err := filepath.WalkDir(repo, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != repo && d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || filepath.Ext(path) != ".feature" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(repo, path)
		if err != nil {
			return err
		}
		features = append(features, featureFile{Path: filepath.ToSlash(rel), Text: string(data)})
		return nil
	})
	sort.Slice(features, func(i, j int) bool { return features[i].Path < features[j].Path })
	return features, err
}

// reviewPrinciples sends the repository's README, which carries its Room
// principles, and all of its feature documents to the model in one request.
func reviewPrinciples(repo string, client *http.Client, endpoint, key string) principlesReview {
	review := principlesReview{Model: reviewModel}
	readme, err := os.ReadFile(filepath.Join(repo, "README.md"))
	if err != nil {
		if os.IsNotExist(err) {
			review.Skipped = "no README.md with Room principles"
			return review
		}
		review.Problem = err.Error()
		return review
	}
	features, err := findFeatures(repo)
	if err != nil {
		review.Problem = "reading features: " + err.Error()
		return review
	}
	review.Features = len(features)
	if len(features) == 0 {
		review.Skipped = "no Gherkin feature files"
		return review
	}
	if key == "" {
		review.Problem = "OPENAI_API_KEY is not set"
		return review
	}

	var input strings.Builder
	fmt.Fprintf(&input, "README.md (repository instructions and Room principles):\n\n%s\n", readme)
	for _, f := range features {
		fmt.Fprintf(&input, "\nFeature file %s:\n\n%s\n", f.Path, f.Text)
	}
	var body bytes.Buffer
	encoder := json.NewEncoder(&body)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(map[string]string{
		"model":        reviewModel,
		"instructions": reviewInstructions,
		"input":        input.String(),
	}); err != nil {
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
	if strings.TrimSpace(text) == noViolations {
		return review
	}
	for _, line := range strings.Split(text, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			review.Violations = append(review.Violations, line)
		}
	}
	return review
}

// responseText extracts the assistant text from a completed Responses API
// result, or describes why the result cannot be used.
func responseText(data []byte) (string, string) {
	var result struct {
		Status            string `json:"status"`
		IncompleteDetails *struct {
			Reason string `json:"reason"`
		} `json:"incomplete_details"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
		Output []struct {
			Type    string `json:"type"`
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return "", "unreadable model response: " + err.Error()
	}
	if result.Error != nil && result.Error.Message != "" {
		return "", "model returned an error: " + result.Error.Message
	}
	if result.Status != "completed" {
		reason := ""
		if result.IncompleteDetails != nil && result.IncompleteDetails.Reason != "" {
			reason = " (" + result.IncompleteDetails.Reason + ")"
		}
		return "", fmt.Sprintf("model response status is %q%s, not completed", result.Status, reason)
	}
	var text strings.Builder
	for _, item := range result.Output {
		if item.Type != "message" {
			continue
		}
		for _, c := range item.Content {
			if c.Type == "output_text" {
				text.WriteString(c.Text)
			}
		}
	}
	if strings.TrimSpace(text.String()) == "" {
		return "", "model response contained no text"
	}
	return text.String(), ""
}

func renderReview(b *strings.Builder, review principlesReview) {
	b.WriteString("## Room principles review\n\n")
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
