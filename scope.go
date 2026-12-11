package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type reviewScope []string

func makeScope(repo string, names []string) (reviewScope, error) {
	root, err := filepath.Abs(repo)
	if err != nil {
		return nil, err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil && len(names) > 0 {
		return nil, fmt.Errorf("invalid path: %s", names[0])
	}
	var scope reviewScope
	for _, name := range names {
		if name == "" {
			return nil, fmt.Errorf("invalid path: %s", name)
		}
		path := name
		if !filepath.IsAbs(path) {
			path = filepath.Join(root, path)
		}
		path, err = filepath.EvalSymlinks(path)
		if err != nil {
			return nil, fmt.Errorf("invalid path: %s", name)
		}
		rel, err := filepath.Rel(root, path)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return nil, fmt.Errorf("invalid path: %s", name)
		}
		if _, err := os.Stat(path); err != nil {
			return nil, fmt.Errorf("invalid path: %s", name)
		}
		scope = append(scope, rel)
	}
	return scope, nil
}

func (scope reviewScope) includes(repo, path string) bool {
	if len(scope) == 0 {
		return true
	}
	rel, err := filepath.Rel(repo, path)
	if err != nil {
		return false
	}
	for _, selected := range scope {
		if selected == "." || rel == selected || strings.HasPrefix(rel, selected+string(filepath.Separator)) {
			return true
		}
	}
	return false
}
