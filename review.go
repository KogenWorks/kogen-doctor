package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const reviewInstructions = `You review a repository's Gherkin feature files against the Room principles in its README.
Report every scenario whose steps prove behaviour that a principle forbids, for example a hard stop on time or on count.
Do not report scenarios that comply with the principles.
Write one line per violating scenario, in this form:
<feature file>: <scenario name> — <the principle it breaks and why>
Return an empty violations array if there are none.`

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
	root, err := filepath.EvalSymlinks(repo)
	if err != nil {
		return nil, err
	}
	var features []featureFile
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && (d.Name() == ".git" || path == filepath.Join(root, ".kogen", "local")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || filepath.Ext(path) != ".feature" || !scope.includes(root, path) {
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

func reviewPrinciples(repo string, scope reviewScope) principlesReview {
	var review principlesReview
	readmePath := filepath.Join(repo, "README.md")
	info, err := os.Lstat(readmePath)
	if err == nil && info.Mode()&os.ModeSymlink != 0 {
		review.Skipped = "no README.md with Room principles"
		return review
	}
	readme, err := os.ReadFile(readmePath)
	if err != nil {
		if os.IsNotExist(err) {
			review.Skipped = "no README.md with Room principles"
		} else {
			review.Problem = err.Error()
		}
		return review
	}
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
	var input strings.Builder
	fmt.Fprintf(&input, "README.md (repository instructions and Room principles):\n\n%s\n", readme)
	for _, f := range features {
		fmt.Fprintf(&input, "\nFeature file %s:\n\n%s\n", f.Path, f.Text)
	}
	review.Model, review.Violations, err = modelReview(repo, reviewInstructions, input.String())
	if err != nil {
		review.Problem = err.Error()
	}
	return review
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
