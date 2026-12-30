package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func repoChecks(repo string) ([]string, error) {
	root, err := filepath.EvalSymlinks(repo)
	if err != nil {
		return nil, err
	}
	_, err = os.Lstat(filepath.Join(root, ".git"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var findings []string
	checkIgnore := exec.Command("git", "check-ignore", "-q", ".kogen/runs/")
	checkIgnore.Dir = root
	if err := checkIgnore.Run(); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 {
			findings = append(findings, ".kogen/runs/ is not ignored by .gitignore")
		} else {
			return nil, err
		}
	}
	lsFiles := exec.Command("git", "ls-files", "-z", "--", ".kogen/intents/")
	lsFiles.Dir = root
	output, err := lsFiles.Output()
	if err != nil {
		return nil, err
	}
	for _, name := range strings.Split(string(output), "\x00") {
		if name != "" {
			findings = append(findings, fmt.Sprintf("tracked path: %s", name))
		}
	}
	return findings, nil
}
