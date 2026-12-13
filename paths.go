package main

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

var componentPaths = map[string]string{
	"kogen-build":        "github.com/KogenAI/kogen-build",
	"kogen-canon":        "github.com/KogenWorks/kogen-canon",
	"kogen-coordinator":  "github.com/KogenAI/kogen-coordinator",
	"kogen-doctor":       "github.com/KogenWorks/kogen-doctor",
	"kogen-executor":     "github.com/KogenAI/kogen-executor",
	"kogen-loop":         "github.com/KogenAI/kogen-loop",
	"kogen-review":       "github.com/KogenAI/kogen-review",
	"kogen-setup":        "github.com/KogenAI/kogen-setup",
	"kogen-shaping":      "github.com/KogenAI/kogen-shaping",
	"kogen-verification": "github.com/KogenAI/kogen-verification",
}

type pathFinding struct{ file, path string }

func canonPath(path string) (bool, bool) {
	parts := strings.Split(path, "/")
	for i, part := range parts {
		if part == "kogen-canon" {
			return true, strings.Join(parts[:i+1], "/") != componentPaths[part]
		}
	}
	return false, false
}

func oldImport(path string) bool {
	if found, old := canonPath(path); found {
		return old
	}
	parts := strings.Split(path, "/")
	for i, part := range parts {
		if current, ok := componentPaths[part]; ok {
			root := strings.Join(parts[:i+1], "/")
			return root != current
		}
	}
	return false
}

func inspectPaths(repo string) (bool, []pathFinding) {
	repo, err := filepath.EvalSymlinks(repo)
	if err != nil {
		return false, nil
	}
	var modules []string
	var sources []string
	_ = filepath.WalkDir(repo, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.IsDir() {
			if entry.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		if entry.Name() == "go.mod" {
			modules = append(modules, path)
		} else if strings.HasSuffix(entry.Name(), ".go") {
			sources = append(sources, path)
		}
		return nil
	})
	if len(modules) == 0 {
		return false, nil
	}
	var findings []pathFinding
	add := func(file, path string) {
		rel, err := filepath.Rel(repo, file)
		if err == nil {
			findings = append(findings, pathFinding{filepath.ToSlash(rel), path})
		}
	}
	for _, file := range modules {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 2 || fields[0] != "module" {
				continue
			}
			path := fields[1]
			if unquoted, err := strconv.Unquote(path); err == nil {
				path = unquoted
			}
			name := filepath.Base(filepath.Dir(file))
			if file == filepath.Join(repo, "go.mod") {
				name = filepath.Base(filepath.Clean(repo))
			}
			if found, old := canonPath(path); found {
				if old {
					add(file, path)
					break
				}
				if _, ok := componentPaths[name]; !ok || name == "kogen-canon" {
					break
				}
			}
			if _, ok := componentPaths[name]; !ok {
				name = filepath.Base(path)
			}
			if current, ok := componentPaths[name]; ok && path != current {
				add(file, path)
			}
			break
		}
	}
	for _, file := range sources {
		parsed, _ := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
		if parsed == nil {
			continue
		}
		for _, imp := range parsed.Imports {
			path, err := strconv.Unquote(imp.Path.Value)
			if err == nil && oldImport(path) {
				add(file, path)
			}
		}
	}
	return true, findings
}

func renderPaths(repo string, findings []pathFinding) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## Go module paths for %s\n\n", repo)
	if len(findings) == 0 {
		b.WriteString("Clean: no old component paths.\n\n")
	} else {
		for _, finding := range findings {
			fmt.Fprintf(&b, "- %s: %s\n", finding.file, finding.path)
		}
		b.WriteString("\n")
	}
	return b.String()
}
