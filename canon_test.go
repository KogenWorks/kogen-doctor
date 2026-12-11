package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCanonReview(t *testing.T) {
	repo := t.TempDir()
	writeFiles(t, repo, map[string]string{"src/a.go": "package a\n", ".git/private": "hidden"})
	bin := t.TempDir()
	script := "#!/bin/sh\nif [ \"$1\" = rules ]; then echo 'GC2. context first'; else echo 'sample: 0'; echo 'sample src/a.go:1 violation'; exit 1; fi\n"
	if err := os.WriteFile(filepath.Join(bin, "kogen-canon"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	reply := "GC2. src/a.go:1 context first"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		for _, want := range []string{"GC2. context first", "src/a.go", "package a"} {
			if !strings.Contains(string(data), want) {
				t.Errorf("request missing %s: %s", want, data)
			}
		}
		if strings.Contains(string(data), "hidden") {
			t.Errorf("included git metadata: %s", data)
		}
		io.WriteString(w, responsesBody("completed", reply))
	}))
	defer server.Close()
	review := reviewCanon(repo, server.Client(), server.URL, "key", nil)
	if review.Problem != "" || review.CheckProblem != "" || len(review.Checks) != 1 || len(review.Violations) != 1 {
		t.Fatalf("%+v", review)
	}
	var report strings.Builder
	renderCanon(&report, review)
	if !strings.Contains(report.String(), "sample src/a.go:1") || !strings.Contains(report.String(), reply) || strings.Contains(report.String(), "sample: 0") {
		t.Fatal(report.String())
	}
	reply = "NO VIOLATIONS"
	review = reviewCanon(repo, server.Client(), server.URL, "key", nil)
	if len(review.Violations) != 0 || review.Problem != "" {
		t.Fatalf("%+v", review)
	}
	review = reviewCanon(repo, server.Client(), server.URL, "", nil)
	if !strings.Contains(review.Problem, "OPENAI_API_KEY") {
		t.Fatalf("%+v", review)
	}
	t.Setenv("PATH", t.TempDir())
	review = reviewCanon(repo, server.Client(), server.URL, "key", nil)
	if review.Problem == "" || review.CheckProblem == "" {
		t.Fatalf("%+v", review)
	}
}

func TestCanonReviewFailures(t *testing.T) {
	repo := t.TempDir()
	bin := t.TempDir()
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, responsesBody("incomplete", "")) }))
	defer server.Close()
	for _, tc := range []struct{ name, script, problem, checkProblem string }{
		{"empty rules", "if [ \"$1\" = check ]; then echo 'sample: 0'; fi", "no rules", ""},
		{"check failure", "if [ \"$1\" = rules ]; then echo rule; else echo broken; exit 2; fi", "not completed", "canon check failed"},
		{"model failure", "if [ \"$1\" = rules ]; then echo rule; else echo 'sample: 0'; fi", "not completed", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(bin, "kogen-canon"), []byte("#!/bin/sh\n"+tc.script+"\n"), 0700); err != nil {
				t.Fatal(err)
			}
			review := reviewCanon(repo, server.Client(), server.URL, "key", nil)
			var report strings.Builder
			renderCanon(&report, review)
			if !strings.Contains(review.Problem, tc.problem) || !strings.Contains(review.CheckProblem, tc.checkProblem) || !strings.Contains(report.String(), "Review failed") || strings.Contains(report.String(), "reported no canon violations") {
				t.Fatalf("%+v\n%s", review, report.String())
			}
		})
	}
}
