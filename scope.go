package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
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

func walkReviewFiles(repo string, visit func(root, path string) error) error {
	root, err := filepath.EvalSymlinks(repo)
	if err != nil {
		return err
	}
	ignored := map[string]bool{}
	_, err = os.Lstat(filepath.Join(root, ".git"))
	hasGit := err == nil
	if hasGit {
		cmd := exec.Command("git", "ls-files", "--others", "--ignored", "--exclude-standard", "--directory", "-z")
		cmd.Dir = root
		output, err := cmd.Output()
		if err != nil {
			return err
		}
		for _, name := range strings.Split(string(output), "\x00") {
			if name != "" {
				ignored[filepath.Join(root, filepath.FromSlash(name))] = true
			}
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	var paths []string
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path != root && (entry.Name() == ".git" || path == filepath.Join(root, ".kogen", "local") || ignored[path]) {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		paths = append(paths, path)
		return nil
	})
	if err != nil {
		return err
	}
	if len(paths) > 0 {
		if hasGit {
			var input strings.Builder
			for _, path := range paths {
				rel, err := filepath.Rel(root, path)
				if err != nil {
					return err
				}
				input.WriteString(filepath.ToSlash(rel))
				input.WriteByte(0)
			}
			cmd := exec.Command("git", "check-ignore", "--stdin", "-z")
			cmd.Dir = root
			cmd.Stdin = strings.NewReader(input.String())
			output, err := cmd.Output()
			if err != nil {
				if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 {
					return err
				}
			}
			for _, name := range bytes.Split(output, []byte{0}) {
				if len(name) > 0 {
					ignored[filepath.Join(root, filepath.FromSlash(string(name)))] = true
				}
			}
		}
	}
	for _, path := range paths {
		if !ignored[path] {
			if err := visit(root, path); err != nil {
				return err
			}
		}
	}
	return nil
}
