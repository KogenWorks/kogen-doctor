//go:build spec

package spec_test

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

type gherkinStep struct {
	keyword string
	text    string
	line    int
	doc     string
	table   [][]string
}

type gherkinScenario struct {
	feature string
	file    string
	name    string
	line    int
	tags    []string
	steps   []gherkinStep
}

func parseFeatureFile(path string) ([]gherkinScenario, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	var featureName string
	var featureTags []string
	var pendingTags []string
	var bgSteps []gherkinStep
	type rawScenario struct {
		name     string
		line     int
		outline  bool
		tags     []string
		steps    []gherkinStep
		examples [][]string
	}
	var scenarios []rawScenario
	mode := "header"
	var cur *rawScenario
	var curSteps *[]gherkinStep
	var inDoc bool
	var docIndent int
	var docLines []string
	var inExamples bool

	flushDoc := func() {
		if curSteps != nil && len(*curSteps) > 0 {
			(*curSteps)[len(*curSteps)-1].doc = strings.Join(docLines, "\n")
		}
		inDoc = false
		docLines = nil
	}

	for idx, rawLine := range lines {
		lineNo := idx + 1
		trimmed := strings.TrimSpace(rawLine)
		if inDoc {
			if trimmed == `"""` {
				flushDoc()
				continue
			}
			lineText := rawLine
			if len(lineText) >= docIndent && strings.TrimSpace(lineText[:docIndent]) == "" {
				lineText = lineText[docIndent:]
			} else {
				lineText = strings.TrimLeft(lineText, " \t")
			}
			docLines = append(docLines, lineText)
			continue
		}
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if trimmed == `"""` {
			if curSteps == nil || len(*curSteps) == 0 {
				return nil, fmt.Errorf("%s:%d: docstring without preceding step", path, lineNo)
			}
			inDoc = true
			docIndent = len(rawLine) - len(strings.TrimLeft(rawLine, " \t"))
			docLines = nil
			continue
		}
		if strings.HasPrefix(trimmed, "@") {
			for _, tok := range strings.Fields(trimmed) {
				if strings.HasPrefix(tok, "@") {
					pendingTags = append(pendingTags, tok)
				}
			}
			continue
		}
		if strings.HasPrefix(trimmed, "Feature:") {
			featureName = strings.TrimSpace(strings.TrimPrefix(trimmed, "Feature:"))
			featureTags = append([]string(nil), pendingTags...)
			pendingTags = nil
			mode = "feature"
			continue
		}
		if strings.HasPrefix(trimmed, "Background:") {
			mode = "background"
			inExamples = false
			curSteps = &bgSteps
			pendingTags = nil
			continue
		}
		if strings.HasPrefix(trimmed, "Scenario Outline:") || strings.HasPrefix(trimmed, "Scenario:") {
			outline := strings.HasPrefix(trimmed, "Scenario Outline:")
			prefix := "Scenario:"
			if outline {
				prefix = "Scenario Outline:"
			}
			tags := append([]string(nil), featureTags...)
			tags = append(tags, pendingTags...)
			pendingTags = nil
			scenarios = append(scenarios, rawScenario{
				name:    strings.TrimSpace(strings.TrimPrefix(trimmed, prefix)),
				line:    lineNo,
				outline: outline,
				tags:    tags,
			})
			cur = &scenarios[len(scenarios)-1]
			curSteps = &cur.steps
			mode = "scenario"
			inExamples = false
			continue
		}
		if strings.HasPrefix(trimmed, "Examples:") {
			if cur == nil || !cur.outline {
				return nil, fmt.Errorf("%s:%d: Examples outside Scenario Outline", path, lineNo)
			}
			inExamples = true
			continue
		}
		if strings.HasPrefix(trimmed, "|") {
			cells := splitTableRow(trimmed)
			if inExamples {
				cur.examples = append(cur.examples, cells)
			} else if curSteps != nil && len(*curSteps) > 0 {
				(*curSteps)[len(*curSteps)-1].table = append((*curSteps)[len(*curSteps)-1].table, cells)
			} else {
				return nil, fmt.Errorf("%s:%d: table without preceding step", path, lineNo)
			}
			continue
		}
		kw, rest, ok := splitStepKeyword(trimmed)
		if ok {
			if curSteps == nil {
				return nil, fmt.Errorf("%s:%d: step outside Background or Scenario", path, lineNo)
			}
			inExamples = false
			*curSteps = append(*curSteps, gherkinStep{keyword: kw, text: rest, line: lineNo})
			continue
		}
		if mode == "feature" {
			continue
		}
		return nil, fmt.Errorf("%s:%d: unexpected line %q", path, lineNo, trimmed)
	}
	if inDoc {
		return nil, fmt.Errorf("%s: unterminated docstring", path)
	}
	if featureName == "" {
		return nil, fmt.Errorf("%s: missing Feature header", path)
	}
	var out []gherkinScenario
	for _, sc := range scenarios {
		if len(sc.steps) == 0 {
			return nil, fmt.Errorf("%s:%d: scenario %q has no steps", path, sc.line, sc.name)
		}
		hasThen := false
		for _, st := range sc.steps {
			if st.keyword == "Then" {
				hasThen = true
			}
		}
		if !hasThen {
			return nil, fmt.Errorf("%s:%d: scenario %q has no Then step", path, sc.line, sc.name)
		}
		if !sc.outline {
			steps := append([]gherkinStep(nil), bgSteps...)
			steps = append(steps, sc.steps...)
			out = append(out, gherkinScenario{
				feature: featureName,
				file:    filepath.Base(path),
				name:    sc.name,
				line:    sc.line,
				tags:    sc.tags,
				steps:   steps,
			})
			continue
		}
		if len(sc.examples) < 2 {
			return nil, fmt.Errorf("%s:%d: outline %q has no example rows", path, sc.line, sc.name)
		}
		header := sc.examples[0]
		for rowIdx, row := range sc.examples[1:] {
			if len(row) != len(header) {
				return nil, fmt.Errorf("%s:%d: outline %q row %d column mismatch", path, sc.line, sc.name, rowIdx+1)
			}
			subst := func(s string) string {
				for i, col := range header {
					s = strings.ReplaceAll(s, "<"+col+">", row[i])
				}
				return s
			}
			var steps []gherkinStep
			for _, st := range append(append([]gherkinStep(nil), bgSteps...), sc.steps...) {
				cp := st
				cp.text = subst(st.text)
				cp.doc = subst(st.doc)
				if len(st.table) > 0 {
					cp.table = make([][]string, len(st.table))
					for r := range st.table {
						cp.table[r] = make([]string, len(st.table[r]))
						for c := range st.table[r] {
							cp.table[r][c] = subst(st.table[r][c])
						}
					}
				}
				steps = append(steps, cp)
			}
			out = append(out, gherkinScenario{
				feature: featureName,
				file:    filepath.Base(path),
				name:    fmt.Sprintf("%s #%d", subst(sc.name), rowIdx+1),
				line:    sc.line,
				tags:    sc.tags,
				steps:   steps,
			})
		}
	}
	return out, nil
}

func splitTableRow(line string) []string {
	inner := strings.TrimPrefix(line, "|")
	inner = strings.TrimSuffix(inner, "|")
	var cells []string
	var cur strings.Builder
	escaped := false
	for i := 0; i < len(inner); i++ {
		ch := inner[i]
		if escaped {
			cur.WriteByte(ch)
			escaped = false
			continue
		}
		if ch == '\\' && i+1 < len(inner) && (inner[i+1] == '|' || inner[i+1] == '\\') {
			escaped = true
			continue
		}
		if ch == '|' {
			cells = append(cells, strings.TrimSpace(cur.String()))
			cur.Reset()
			continue
		}
		cur.WriteByte(ch)
	}
	cells = append(cells, strings.TrimSpace(cur.String()))
	return cells
}

func splitStepKeyword(line string) (string, string, bool) {
	for _, kw := range []string{"Given ", "When ", "Then ", "And ", "But "} {
		if strings.HasPrefix(line, kw) {
			return strings.TrimSpace(kw), strings.TrimSpace(strings.TrimPrefix(line, kw)), true
		}
	}
	return "", "", false
}

func loadRequirements(t *testing.T, proseDir string) map[string]string {
	t.Helper()
	entries, err := filepath.Glob(filepath.Join(proseDir, "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(entries)
	re := regexp.MustCompile(`\*\*([A-Z]+-\d+) — ([^*]+?)\*\*`)
	reqs := map[string]string{}
	for _, path := range entries {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range re.FindAllStringSubmatch(string(data), -1) {
			if _, exists := reqs[m[1]]; exists {
				t.Fatalf("duplicate requirement id %s in %s", m[1], path)
			}
			reqs[m[1]] = m[2]
		}
	}
	if len(reqs) == 0 {
		t.Fatalf("no requirements found in %s", proseDir)
	}
	return reqs
}

func verifyRequirementCoverage(t *testing.T, reqs map[string]string, scenarios []gherkinScenario) {
	t.Helper()
	tagRe := regexp.MustCompile(`^@([A-Z]+-\d+)$`)
	covered := map[string]bool{}
	for _, sc := range scenarios {
		reqCount := 0
		for _, tag := range sc.tags {
			m := tagRe.FindStringSubmatch(tag)
			if m == nil {
				continue
			}
			reqCount++
			if _, ok := reqs[m[1]]; !ok {
				t.Fatalf("%s:%d: tag %s is not defined in prose", sc.file, sc.line, tag)
			}
			covered[m[1]] = true
		}
		if reqCount == 0 {
			t.Fatalf("%s:%d: scenario %q has no requirement tag", sc.file, sc.line, sc.name)
		}
	}
	for id := range reqs {
		if !covered[id] {
			t.Fatalf("requirement %s has no scenario", id)
		}
	}
}
