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

type stepDoc struct {
	keyword string
	text    string
}

type scenarioDoc struct {
	file  string
	name  string
	tags  []string
	steps []stepDoc
}

type stepFn func(t *testing.T, state *scenarioState)

var proseIDPattern = regexp.MustCompile(`^## ([A-Z]+-\d+):`)

func parseProseIDs(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	seen := map[string]string{}
	var ids []string
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".md" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		for _, line := range strings.Split(string(data), "\n") {
			match := proseIDPattern.FindStringSubmatch(strings.TrimSpace(line))
			if match == nil {
				continue
			}
			id := match[1]
			if prev, exists := seen[id]; exists {
				return nil, fmt.Errorf("duplicate prose requirement ID %s in %s and %s", id, prev, entry.Name())
			}
			seen[id] = entry.Name()
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return ids, nil
}

func parseFeatures(dir string) ([]scenarioDoc, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var scenarios []scenarioDoc
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".feature" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		var pendingTags []string
		var current *scenarioDoc
		flush := func() {
			if current != nil {
				scenarios = append(scenarios, *current)
				current = nil
			}
		}
		for _, raw := range strings.Split(string(data), "\n") {
			line := strings.TrimSpace(raw)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			if strings.HasPrefix(line, "@") {
				for _, tok := range strings.Fields(line) {
					if strings.HasPrefix(tok, "@") {
						pendingTags = append(pendingTags, strings.TrimPrefix(tok, "@"))
					}
				}
				continue
			}
			if strings.HasPrefix(line, "Feature:") {
				pendingTags = nil
				continue
			}
			if strings.HasPrefix(line, "Scenario:") {
				flush()
				current = &scenarioDoc{
					file: entry.Name(),
					name: strings.TrimSpace(strings.TrimPrefix(line, "Scenario:")),
					tags: pendingTags,
				}
				pendingTags = nil
				continue
			}
			if current == nil {
				return nil, fmt.Errorf("%s: unexpected line outside scenario: %q", entry.Name(), line)
			}
			matched := false
			for _, kw := range []string{"Given ", "When ", "Then ", "And ", "But "} {
				if strings.HasPrefix(line, kw) {
					current.steps = append(current.steps, stepDoc{
						keyword: strings.TrimSpace(kw),
						text:    strings.TrimSpace(strings.TrimPrefix(line, kw)),
					})
					matched = true
					break
				}
			}
			if !matched {
				return nil, fmt.Errorf("%s: unsupported step syntax: %q", entry.Name(), line)
			}
		}
		flush()
	}
	return scenarios, nil
}

func verifySpecAndBindings(t *testing.T, specRoot string, bindings map[string]stepFn) []scenarioDoc {
	t.Helper()
	ids, err := parseProseIDs(filepath.Join(specRoot, "spec", "prose"))
	if err != nil {
		t.Fatalf("parse prose IDs: %v", err)
	}
	if len(ids) == 0 {
		t.Fatalf("got 0 prose IDs, want at least 1")
	}
	knownIDs := map[string]bool{}
	coveredIDs := map[string]bool{}
	for _, id := range ids {
		knownIDs[id] = true
	}

	scenarios, err := parseFeatures(filepath.Join(specRoot, "spec", "features"))
	if err != nil {
		t.Fatalf("parse features: %v", err)
	}
	if len(scenarios) == 0 {
		t.Fatalf("got 0 scenarios, want at least 1")
	}

	usedBindings := map[string]bool{}
	var missingSteps []string
	var unknownTags []string
	for _, sc := range scenarios {
		if len(sc.tags) == 0 {
			t.Errorf("scenario %q (%s) has no requirement tag", sc.name, sc.file)
		}
		for _, tag := range sc.tags {
			if !knownIDs[tag] {
				unknownTags = append(unknownTags, fmt.Sprintf("%s: @%s on %q", sc.file, tag, sc.name))
				continue
			}
			coveredIDs[tag] = true
		}
		for _, st := range sc.steps {
			if _, ok := bindings[st.text]; !ok {
				missingSteps = append(missingSteps, fmt.Sprintf("%s (%q): %s %s", sc.file, sc.name, st.keyword, st.text))
				continue
			}
			usedBindings[st.text] = true
		}
	}

	var uncoveredIDs []string
	for _, id := range ids {
		if !coveredIDs[id] {
			uncoveredIDs = append(uncoveredIDs, id)
		}
	}
	var unusedBindings []string
	for text := range bindings {
		if !usedBindings[text] {
			unusedBindings = append(unusedBindings, text)
		}
	}
	sort.Strings(unusedBindings)

	if len(unknownTags) > 0 {
		t.Fatalf("unknown requirement tags: %v", unknownTags)
	}
	if len(uncoveredIDs) > 0 {
		t.Fatalf("uncovered prose IDs: %v", uncoveredIDs)
	}
	if len(missingSteps) > 0 {
		t.Fatalf("unbound steps:\n%s", strings.Join(missingSteps, "\n"))
	}
	if len(unusedBindings) > 0 {
		t.Fatalf("unused step bindings:\n%s", strings.Join(unusedBindings, "\n"))
	}
	return scenarios
}
