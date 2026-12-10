package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	repo := os.Args[1]
	principle, err := os.ReadFile(filepath.Join(repo, "README.md"))
	if err != nil {
		panic(err)
	}
	feature, err := os.ReadFile(filepath.Join(repo, "features", "work.feature"))
	if err != nil {
		panic(err)
	}
	model := "luna-6"
	if os.Getenv("CONTROL_BAD") == "1" {
		model = "other"
	}
	payload, err := json.Marshal(map[string]string{"model": model, "input": string(principle) + string(feature)})
	if err != nil {
		panic(err)
	}
	resp, err := http.Post(os.Getenv("CONTROL_URL"), "application/json", bytes.NewReader(payload))
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}
	var result struct {
		Output []struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		panic(err)
	}
	fmt.Println(result.Output[0].Content[0].Text)
}
