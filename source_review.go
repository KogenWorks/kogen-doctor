package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"
)

const sourceRules = `F1. No wrong result: the code does something else than its name, its documentation or its callers expect. Name an input or an order of events and the wrong result it gives.
F2. No hidden failure: a failure must not be answered as success, as an empty result or as a default that the caller cannot tell from a real one. Report it only where somebody would act wrongly on it.
F3. No copied logic: the same function or block of at least 8 lines is not written in two places. Name both.
F4. No test that cannot fail: a test must fail when the behaviour it names is broken.
These four are the only rules. Report a violation only if you would send a repair for it today. Style, naming, missing options and theoretical cases are not violations.`

const sourceInstructions = "Review the repository source against the rules. Report each violation with its rule ID and source file and line. Do not report compliant code. Return an empty violations array if there are none."

// partLimit is the most bytes of file contents that one review session receives.
const partLimit = 300000

// sourcePart is a run of whole files that one review session receives.
type sourcePart struct {
	folders []string
	bytes   int
	files   []byte
}

type largeFile struct {
	path  string
	bytes int
}

// sourceParts cuts the selected source into parts, in walk order. A file above
// the limit is in no part and ends none. With an error, it returns the parts
// found before it.
func sourceParts(repo string, scope reviewScope) ([]sourcePart, []largeFile, error) {
	var parts []sourcePart
	var large []largeFile
	err := walkReviewFiles(repo, func(root, path string) error {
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
		name := filepath.ToSlash(rel)
		if len(data) > partLimit {
			large = append(large, largeFile{name, len(data)})
			return nil
		}
		if len(parts) == 0 || parts[len(parts)-1].bytes+len(data) > partLimit {
			parts = append(parts, sourcePart{})
		}
		part := &parts[len(parts)-1]
		if folder := filepath.ToSlash(filepath.Dir(rel)); !slices.Contains(part.folders, folder) {
			part.folders = append(part.folders, folder)
		}
		part.bytes += len(data)
		part.files = fmt.Appendf(part.files, "\nFile %s:\n%s\n", name, data)
		return nil
	})
	return parts, large, err
}

// reviewSource reviews the parts one after the other and returns the report.
// It reports false when the review could not start or a part failed.
func reviewSource(ctx context.Context, repo string, scope reviewScope) (string, bool) {
	parts, large, readErr := sourceParts(repo, scope)
	repoFindings, repoErr := repoChecks(repo)
	harness, harnessErr := selectHarness(ctx)
	var problems []string
	if harnessErr != nil {
		problems = append(problems, harnessErr.Error())
	}
	if readErr != nil {
		problems = append(problems, "reading repository source: "+readErr.Error())
	}
	if repoErr != nil {
		problems = append(problems, "checking repository state: "+repoErr.Error())
	}

	var body strings.Builder
	if len(problems) > 0 {
		writeFailure(&body, strings.Join(problems, "; "))
	}
	modelSet := map[string]bool{}
	reviewed := 0
	for i, part := range parts {
		fmt.Fprintf(&body, "## Part %d\n\nFolders: %s\n\nBytes: %d\n\n", i+1, strings.Join(part.folders, ", "), part.bytes)
		// An interrupted run starts no further session; its report is not written.
		if len(problems) > 0 || ctx.Err() != nil {
			continue
		}
		input := fmt.Sprintf("Rules:\n%s\n\nRepository source files:\n%s", sourceRules, part.files)
		outcome, err := reviewPart(ctx, harness, sourceInstructions, input)
		for _, m := range outcome.models {
			if m != "" {
				modelSet[m] = true
			}
		}
		if err != nil {
			writeFailure(&body, err.Error())
			continue
		}
		reviewed++
		if len(outcome.violations) == 0 {
			body.WriteString("The model reported no violations.\n\n")
			continue
		}
		for _, finding := range outcome.violations {
			fmt.Fprintf(&body, "- %s\n", oneLine(finding))
		}
		body.WriteString("\n")
	}
	if len(large) > 0 {
		body.WriteString("## Not reviewed\n\n")
		for _, file := range large {
			fmt.Fprintf(&body, "- %s: %d bytes, above the limit of %d bytes\n", file.path, file.bytes, partLimit)
		}
		body.WriteString("\n")
	}
	if len(repoFindings) > 0 {
		body.WriteString("## Repository checks\n\n")
		for _, finding := range repoFindings {
			fmt.Fprintf(&body, "- %s\n", oneLine(finding))
		}
		body.WriteString("\n")
	}
	fmt.Fprintf(&body, "reviewed %d of %d parts\n", reviewed, len(parts))

	model := harness.model
	if harness.name == harnessClaudeCode && len(modelSet) > 0 {
		names := make([]string, 0, len(modelSet))
		for name := range modelSet {
			names = append(names, name)
		}
		sort.Strings(names)
		model = strings.Join(names, ", ")
	}
	modelLine := "Model:"
	if model != "" {
		modelLine += " " + model
	}
	harnessLine := "Harness:"
	if harness.name != "" {
		harnessLine += " " + harness.name
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# Source review of %s\n\n%s\n\n%s\n\nModel judgments can be wrong; confirm each before acting on it.\n\n", repo, modelLine, harnessLine)
	b.WriteString(body.String())
	return b.String(), len(problems) == 0 && reviewed == len(parts)
}

func writeFailure(b *strings.Builder, reason string) {
	fmt.Fprintf(b, "Review failed; no judgment was made: %s\n\n", oneLine(reason))
}

// oneLine keeps a model's or an error's text from adding lines to the report.
func oneLine(text string) string {
	return strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(text)
}
