package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// A known-good local protocol fixture, not a doctor implementation.
func main() {
	repo := os.Args[1]
	rules, err := exec.Command("kogen-canon", "rules", repo, "--phase", "doctor").Output()
	if err != nil {
		panic(err)
	}
	checks, err := exec.Command("kogen-canon", "check", repo).Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 {
			panic(err)
		}
	}
	var code strings.Builder
	err = filepath.WalkDir(repo, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if strings.HasSuffix(path, ".go") || strings.HasSuffix(path, ".exs") {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(repo, path)
			fmt.Fprintf(&code, "%s:\n%s\n", filepath.ToSlash(rel), data)
		}
		return nil
	})
	if err != nil {
		panic(err)
	}
	post := func(input string) string {
		body, _ := json.Marshal(map[string]string{"model": "gpt-6-luna", "input": input})
		req, _ := http.NewRequest("POST", "https://api.openai.com/v1/responses", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+os.Getenv("OPENAI_API_KEY"))
		req.Header.Set("Content-Type", "application/json")
		response, err := http.DefaultClient.Do(req)
		if err != nil {
			panic(err)
		}
		defer response.Body.Close()
		data, _ := io.ReadAll(response.Body)
		var result struct {
			Output []struct {
				Content []struct{ Text string }
			}
		}
		if err := json.Unmarshal(data, &result); err != nil {
			panic(err)
		}
		return result.Output[0].Content[0].Text
	}
	readme, _ := os.ReadFile(filepath.Join(repo, "README.md"))
	feature, _ := os.ReadFile(filepath.Join(repo, "features/work.feature"))
	principles := post(string(readme) + string(feature))
	canon := post(string(rules) + code.String())
	report := "## ok\n\nExit code: 0\n\n## Room principles review\n\n" + principles + "\n\n## Canon review\n\n" + string(checks)
	if canon != "NO VIOLATIONS" {
		report += canon + "\n"
	}
	if err := os.WriteFile(filepath.Join(repo, "deterministic-marker"), []byte("ran"), 0600); err != nil {
		panic(err)
	}
	if len(os.Args) == 4 && os.Args[2] == "--out" {
		if err := os.WriteFile(os.Args[3], []byte(report), 0600); err != nil {
			panic(err)
		}
	} else {
		fmt.Print(report)
	}
}
