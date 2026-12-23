package main

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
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
	parts := strings.Split(path, "/")
	for i, part := range parts {
		if current, ok := componentPaths[part]; ok {
			root := strings.Join(parts[:i+1], "/")
			return root != current
		}
	}
	return false
}

func namesComponent(path string) bool {
	for _, part := range strings.Split(path, "/") {
		if _, ok := componentPaths[part]; ok {
			return true
		}
	}
	return false
}

// inspectPaths reports whether the repository has a go.mod and involves a
// Kogen component, and lists the old component paths it uses.
func inspectPaths(repo string) (bool, []pathFinding) {
	repo, err := filepath.Abs(repo)
	if err != nil {
		return false, nil
	}
	repo, err = filepath.EvalSymlinks(repo)
	if err != nil {
		return false, nil
	}
	var modules []string
	var sources []string
	err = walkReviewFiles(repo, func(root, path string) error {
		if filepath.Base(path) == "go.mod" {
			modules = append(modules, path)
		} else if strings.HasSuffix(filepath.Base(path), ".go") {
			sources = append(sources, path)
		}
		return nil
	})
	if err != nil {
		return false, nil
	}
	if len(modules) == 0 {
		return false, nil
	}
	involved := false
	var findings []pathFinding
	add := func(file, path string) {
		rel, err := filepath.Rel(repo, file)
		if err == nil {
			findings = append(findings, pathFinding{filepath.ToSlash(rel), path})
		}
	}
	for _, file := range modules {
		name := filepath.Base(filepath.Dir(file))
		if file == filepath.Join(repo, "go.mod") {
			name = filepath.Base(filepath.Clean(repo))
		}
		involved = involved || namesComponent(name)
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		path := modulePath(string(data))
		if path != "" {
			involved = involved || namesComponent(path)
			found, old := canonPath(path)
			if found && old {
				add(file, path)
			} else if !found || (name != "kogen-canon" && componentPaths[name] != "") {
				if current, ok := componentPaths[name]; ok {
					if path != current && !strings.HasPrefix(path, current+"/") {
						add(file, path)
					}
				} else if oldImport(path) {
					add(file, path)
				}
			}
		}
		block := ""
		for _, line := range strings.Split(strings.TrimPrefix(string(data), "\uFEFF"), "\n") {
			var tokens strings.Builder
			var quote byte
			escaped := false
			for i := 0; i < len(line); i++ {
				c := line[i]
				if quote != 0 {
					tokens.WriteByte(c)
					if escaped {
						escaped = false
					} else if c == '\\' && quote == '"' {
						escaped = true
					} else if c == quote {
						quote = 0
						tokens.WriteByte(' ')
					}
				} else if c == '"' || c == '`' {
					if block == "" {
						switch strings.TrimSpace(tokens.String()) {
						case "require", "replace", "exclude", "tool":
							tokens.WriteByte(' ')
						}
					}
					quote = c
					tokens.WriteByte(c)
				} else if c == '/' && i+1 < len(line) && line[i+1] == '/' {
					break
				} else if c == '(' || c == ')' {
					tokens.WriteByte(' ')
					tokens.WriteByte(c)
					tokens.WriteByte(' ')
				} else if c == '=' && i+1 < len(line) && line[i+1] == '>' && (block == "replace" || block == "" && strings.HasPrefix(strings.TrimSpace(line), "replace")) {
					tokens.WriteString(" => ")
					i++
				} else {
					tokens.WriteByte(c)
				}
			}
			var fields []string
			start := -1
			quote = 0
			escaped = false
			text := tokens.String()
			for i, c := range text {
				if quote != 0 {
					if escaped {
						escaped = false
					} else if c == '\\' && quote == '"' {
						escaped = true
					} else if c == rune(quote) {
						quote = 0
					}
				} else if c == '"' || c == '`' {
					quote = byte(c)
				} else if unicode.IsSpace(c) {
					if start >= 0 {
						fields = append(fields, text[start:i])
						start = -1
					}
					continue
				}
				if start < 0 {
					start = i
				}
			}
			if start >= 0 {
				fields = append(fields, text[start:])
			}
			if len(fields) == 0 {
				continue
			}
			if fields[0] == ")" {
				block = ""
				continue
			}
			kind := block
			if block == "" {
				kind = fields[0]
				fields = fields[1:]
				if len(fields) > 0 && fields[0] == "(" {
					fields = fields[1:]
					if len(fields) == 0 || fields[len(fields)-1] != ")" {
						block = kind
					}
				}
			} else if fields[len(fields)-1] == ")" {
				block = ""
			}
			if (kind != "require" && kind != "replace" && kind != "exclude" && kind != "tool") || len(fields) == 0 || fields[0] == ")" {
				continue
			}
			paths := []string{fields[0]}
			if kind == "replace" {
				for i, field := range fields {
					if field == "=>" && i+1 < len(fields) {
						paths = append(paths, fields[i+1])
						break
					}
				}
			}
			for i, path := range paths {
				if unquoted, err := strconv.Unquote(path); err == nil {
					path = unquoted
				}
				if kind == "replace" && i == 1 && (strings.HasPrefix(path, ".") || strings.HasPrefix(path, "/")) {
					continue
				}
				involved = involved || namesComponent(path)
				found, old := canonPath(path)
				if (found && old) || (!found && oldImport(path)) {
					add(file, path)
				}
			}
		}
	}
	for _, file := range sources {
		parsed, _ := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
		if parsed == nil {
			continue
		}
		for _, imp := range parsed.Imports {
			path, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				continue
			}
			involved = involved || namesComponent(path)
			if oldImport(path) {
				add(file, path)
			}
		}
	}
	return involved, findings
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
