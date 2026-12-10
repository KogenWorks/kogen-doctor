package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeFiles(t *testing.T, repo string, files map[string]string) {
	t.Helper()
	for name, data := range files {
		path := filepath.Join(repo, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func responsesBody(status, text string) string {
	data, _ := json.Marshal(map[string]any{
		"status": status,
		"output": []any{map[string]any{"type": "message", "role": "assistant", "content": []any{map[string]any{"type": "output_text", "text": text}}}},
	})
	return string(data)
}

func TestReviewPrinciples(t *testing.T) {
	repo := t.TempDir()
	writeFiles(t, repo, map[string]string{
		"README.md":                  "Room principles: no hard stops.\n",
		"features/a.feature":         "Feature: A\n  Scenario: Stop at a deadline\n",
		"nested/deep/b.feature":      "Feature: B\n  Scenario: Finish naturally\n",
		".git/x.feature":             "Feature: Git internals\n",
		"node_modules/pkg/y.feature": "Feature: Dependency\n",
		"features/notes.txt":         "Scenario: Not a feature file\n",
	})
	var requests []map[string]string
	var auth []string
	reply := responsesBody("completed", "features/a.feature: Stop at a deadline — time limit\n\n")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		var body map[string]string
		if err := json.Unmarshal(data, &body); err != nil {
			t.Errorf("request body: %v", err)
		}
		requests = append(requests, body)
		auth = append(auth, r.Header.Get("Authorization"))
		io.WriteString(w, reply)
	}))
	defer server.Close()

	review := reviewPrinciples(repo, server.Client(), server.URL, "secret")
	if len(requests) != 1 || auth[0] != "Bearer secret" || requests[0]["model"] != "gpt-6-luna" {
		t.Fatalf("requests=%v auth=%v", requests, auth)
	}
	input := requests[0]["input"]
	for _, want := range []string{"Room principles: no hard stops.", "features/a.feature", "Stop at a deadline", "nested/deep/b.feature", "Finish naturally", "node_modules/pkg/y.feature", "Dependency"} {
		if !strings.Contains(input, want) {
			t.Errorf("input omitted %q:\n%s", want, input)
		}
	}
	for _, unwanted := range []string{"Git internals", "Not a feature file"} {
		if strings.Contains(input, unwanted) {
			t.Errorf("input included %q", unwanted)
		}
	}
	if review.Problem != "" || review.Features != 3 || len(review.Violations) != 1 || review.Violations[0] != "features/a.feature: Stop at a deadline — time limit" {
		t.Fatalf("%+v", review)
	}
	report := renderReport(repo, time.Now(), nil, &review)
	if !strings.Contains(report, "- features/a.feature: Stop at a deadline — time limit\n") || strings.Contains(report, "Finish naturally") || !strings.HasSuffix(report, "passed 0 of 0\n") {
		t.Fatal(report)
	}

	reply = responsesBody("completed", "NO VIOLATIONS\n")
	review = reviewPrinciples(repo, server.Client(), server.URL, "secret")
	report = renderReport(repo, time.Now(), nil, &review)
	if review.Problem != "" || len(review.Violations) != 0 || !strings.Contains(report, "reported no scenario") {
		t.Fatalf("%+v\n%s", review, report)
	}
}

func TestReviewPrinciplesFailures(t *testing.T) {
	repo := t.TempDir()
	writeFiles(t, repo, map[string]string{"README.md": "Room principles\n", "a.feature": "Feature: A\n"})
	for _, tc := range []struct {
		name   string
		key    string
		status int
		body   string
		want   string
	}{
		{name: "missing key", want: "OPENAI_API_KEY is not set"},
		{name: "http error", key: "k", status: 404, body: `{"error":{"message":"model not found"}}`, want: "HTTP 404"},
		{name: "incomplete", key: "k", status: 200, body: `{"status":"incomplete","incomplete_details":{"reason":"max_output_tokens"},"output":[]}`, want: "max_output_tokens"},
		{name: "no text", key: "k", status: 200, body: responsesBody("completed", " "), want: "no text"},
		{name: "unreadable", key: "k", status: 200, body: "not json", want: "unreadable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.WriteHeader(tc.status)
				io.WriteString(w, tc.body)
			}))
			defer server.Close()
			review := reviewPrinciples(repo, server.Client(), server.URL, tc.key)
			report := renderReport(repo, time.Now(), nil, &review)
			if !strings.Contains(review.Problem, tc.want) || !strings.Contains(report, "Review failed") || strings.Contains(report, "reported no scenario") {
				t.Fatalf("%+v\n%s", review, report)
			}
			if tc.key == "" && calls != 0 {
				t.Fatalf("request sent without a key")
			}
		})
	}
}

func TestReviewPrinciplesSkipped(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"no features": {"README.md": "Room principles\n"},
		"no readme":   {"a.feature": "Feature: A\n"},
	} {
		t.Run(name, func(t *testing.T) {
			repo := t.TempDir()
			writeFiles(t, repo, files)
			review := reviewPrinciples(repo, http.DefaultClient, "http://127.0.0.1:1/unused", "k")
			if review.Skipped == "" || review.Problem != "" {
				t.Fatalf("%+v", review)
			}
		})
	}
}
