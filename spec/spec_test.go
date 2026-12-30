//go:build spec

package spec_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type runResult struct {
	code   int
	stdout string
	stderr string
}

type stubCall struct {
	route string
	cwd   string
	argv  []string
	stdin string
}

type scenarioState struct {
	doctorBin   string
	specRoot    string
	root        string
	repo        string
	home        string
	binDir      string
	symlinkRepo string
	outsideFile string
	results     map[string]runResult
	logs        map[string][]stubCall
	outFiles    map[string]string
}

func newScenarioState(t *testing.T, doctorBin, specRoot string) *scenarioState {
	t.Helper()
	root := t.TempDir()
	realRoot, err := filepath.EvalSymlinks(root)
	if err == nil {
		root = realRoot
	}
	home := filepath.Join(root, "home")
	binDir := filepath.Join(root, "bin")
	if err := os.MkdirAll(home, 0755); err != nil {
		t.Fatalf("mkdir home: %v", err)
	}
	if err := os.MkdirAll(binDir, 0755); err != nil {
		t.Fatalf("mkdir bin: %v", err)
	}
	stubPath := filepath.Join(specRoot, "spec", "stubs", "stub.sh")
	if err := os.Symlink(stubPath, filepath.Join(binDir, "agy")); err != nil {
		t.Fatalf("symlink agy: %v", err)
	}
	if err := os.Symlink(stubPath, filepath.Join(binDir, "claude")); err != nil {
		t.Fatalf("symlink claude: %v", err)
	}
	return &scenarioState{
		doctorBin: doctorBin,
		specRoot:  specRoot,
		root:      root,
		repo:      filepath.Join(root, "repo"),
		home:      home,
		binDir:    binDir,
		results:   map[string]runResult{},
		logs:      map[string][]stubCall{},
		outFiles:  map[string]string{},
	}
}

func writeFile(t *testing.T, base, rel string, content []byte) string {
	t.Helper()
	full := filepath.Join(base, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(full), err)
	}
	if err := os.WriteFile(full, content, 0644); err != nil {
		t.Fatalf("write %s: %v", full, err)
	}
	return full
}

func (s *scenarioState) runDoctor(t *testing.T, key string, args []string, extraEnv map[string]string) runResult {
	t.Helper()
	logDir := filepath.Join(s.root, "logs", key)
	if err := os.MkdirAll(logDir, 0755); err != nil {
		t.Fatalf("mkdir logDir: %v", err)
	}
	cmd := exec.Command(s.doctorBin, args...)
	env := []string{
		"HOME=" + s.home,
		"TMPDIR=" + s.root,
		"PATH=" + s.binDir + ":/usr/bin:/bin",
		"SPEC_LOG_DIR=" + logDir,
	}
	for k, v := range extraEnv {
		env = append(env, k+"="+v)
	}
	cmd.Env = env
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		exitErr, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("run %v: %v", args, err)
		}
		code = exitErr.ExitCode()
	}
	res := runResult{code: code, stdout: stdout.String(), stderr: stderr.String()}
	s.results[key] = res
	s.logs[key] = readStubCalls(t, logDir)
	return res
}

func readStubCalls(t *testing.T, logDir string) []stubCall {
	t.Helper()
	countBytes, err := os.ReadFile(filepath.Join(logDir, "count"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatalf("read count: %v", err)
	}
	var count int
	if _, err := fmt.Sscanf(strings.TrimSpace(string(countBytes)), "%d", &count); err != nil {
		t.Fatalf("parse count: %v", err)
	}
	calls := make([]stubCall, 0, count)
	for i := 1; i <= count; i++ {
		prefix := filepath.Join(logDir, fmt.Sprintf("call-%d", i))
		route, err := os.ReadFile(prefix + ".route")
		if err != nil {
			t.Fatalf("read route %d: %v", i, err)
		}
		cwd, err := os.ReadFile(prefix + ".cwd")
		if err != nil {
			t.Fatalf("read cwd %d: %v", i, err)
		}
		argvBytes, err := os.ReadFile(prefix + ".argv")
		if err != nil {
			t.Fatalf("read argv %d: %v", i, err)
		}
		stdin, err := os.ReadFile(prefix + ".stdin")
		if err != nil {
			t.Fatalf("read stdin %d: %v", i, err)
		}
		calls = append(calls, stubCall{
			route: strings.TrimSpace(string(route)),
			cwd:   strings.TrimSpace(string(cwd)),
			argv:  strings.Split(strings.TrimSuffix(string(argvBytes), "\n"), "\n"),
			stdin: string(stdin),
		})
	}
	return calls
}

func promptContent(t *testing.T, call stubCall) string {
	t.Helper()
	if call.route == "claude" {
		return call.stdin
	}
	var payload struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	}
	if err := json.Unmarshal([]byte(call.stdin), &payload); err != nil {
		t.Fatalf("decode agy stdin: %v", err)
	}
	return payload.Message.Content
}

func extractSentFiles(t *testing.T, call stubCall) []string {
	t.Helper()
	content := promptContent(t, call)
	_, after, ok := strings.Cut(content, "\nRepository source files:\n")
	if !ok {
		t.Fatalf("prompt missing Repository source files section:\n%s", content)
	}
	var files []string
	for _, line := range strings.Split(after, "\n") {
		if strings.HasPrefix(line, "File ") && strings.HasSuffix(line, ":") {
			files = append(files, strings.TrimSuffix(strings.TrimPrefix(line, "File "), ":"))
		}
	}
	return files
}

func argValue(argv []string, flag string) string {
	for i := 0; i < len(argv)-1; i++ {
		if argv[i] == flag {
			return argv[i+1]
		}
	}
	return ""
}

func runGit(t *testing.T, dir string, home string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=/usr/bin:/bin",
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=Spec",
		"GIT_AUTHOR_EMAIL=spec@example.com",
		"GIT_COMMITTER_NAME=Spec",
		"GIT_COMMITTER_EMAIL=spec@example.com",
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func buildBindings() map[string]stepFn {
	return map[string]stepFn{
		"a valid repository with one Go file": func(t *testing.T, s *scenarioState) {
			writeFile(t, s.repo, "a.go", []byte("package a\n// MARKER_A\n"))
		},
		"I run kogen-doctor with invalid argument combinations": func(t *testing.T, s *scenarioState) {
			cases := map[string][]string{
				"empty":      {},
				"leading":    {"--out", "report.md"},
				"unknown":    {s.repo, "--bogus"},
				"dup_out":    {s.repo, "--out", "a.md", "--out", "b.md"},
				"no_out_val": {s.repo, "--out"},
				"flag_out":   {s.repo, "--out", "--next"},
				"empty_eq":   {s.repo, "--out="},
			}
			for name, args := range cases {
				s.runDoctor(t, name, args, nil)
			}
		},
		"every invalid invocation exits 2 with usage on stderr and empty stdout": func(t *testing.T, s *scenarioState) {
			for name, res := range s.results {
				if res.code != 2 {
					t.Errorf("%s: got exit %d, want 2 (stderr=%q)", name, res.code, res.stderr)
				}
				if res.stdout != "" {
					t.Errorf("%s: got stdout %q, want empty", name, res.stdout)
				}
				if !strings.Contains(res.stderr, "usage: kogen-doctor <repo-dir> [<path>...] [--out <file>]") {
					t.Errorf("%s: got stderr %q, want usage", name, res.stderr)
				}
			}
		},
		"a valid repository with two scoped Go files": func(t *testing.T, s *scenarioState) {
			writeFile(t, s.repo, "one/a.go", []byte("package one\n"))
			writeFile(t, s.repo, "two/b.go", []byte("package two\n"))
		},
		"I run kogen-doctor with --out in separated and equals forms in every position": func(t *testing.T, s *scenarioState) {
			cases := []struct {
				name string
				args func(out string) []string
			}{
				{"sep_before", func(out string) []string { return []string{s.repo, "--out", out, "one", "two"} }},
				{"sep_middle", func(out string) []string { return []string{s.repo, "one", "--out", out, "two"} }},
				{"sep_after", func(out string) []string { return []string{s.repo, "one", "two", "--out", out} }},
				{"eq_before", func(out string) []string { return []string{s.repo, "--out=" + out, "one", "two"} }},
				{"eq_middle", func(out string) []string { return []string{s.repo, "one", "--out=" + out, "two"} }},
				{"eq_after", func(out string) []string { return []string{s.repo, "one", "two", "--out=" + out} }},
			}
			for _, tc := range cases {
				out := filepath.Join(s.root, tc.name+".md")
				s.outFiles[tc.name] = out
				s.runDoctor(t, tc.name, tc.args(out), nil)
			}
		},
		"every invocation exits 0 with empty stdout and writes a complete report file": func(t *testing.T, s *scenarioState) {
			for name, out := range s.outFiles {
				res := s.results[name]
				if res.code != 0 {
					t.Errorf("%s: got exit %d, want 0 (stderr=%q)", name, res.code, res.stderr)
				}
				if res.stdout != "" {
					t.Errorf("%s: got stdout %q, want empty", name, res.stdout)
				}
				data, err := os.ReadFile(out)
				if err != nil {
					t.Errorf("%s: read out %s: %v", name, out, err)
					continue
				}
				if !strings.Contains(string(data), "reviewed 1 of 1 parts\n") {
					t.Errorf("%s: got report %q, want complete report", name, string(data))
				}
				calls := s.logs[name]
				if len(calls) != 1 {
					t.Errorf("%s: got %d calls, want 1", name, len(calls))
					continue
				}
				gotFiles := extractSentFiles(t, calls[0])
				wantFiles := []string{"one/a.go", "two/b.go"}
				if !reflect.DeepEqual(gotFiles, wantFiles) {
					t.Errorf("%s: got sent files %v, want %v", name, gotFiles, wantFiles)
				}
			}
		},
		"a valid repository with an outside sibling file": func(t *testing.T, s *scenarioState) {
			writeFile(t, s.repo, "a.go", []byte("package a\n"))
			s.outsideFile = writeFile(t, s.root, "outside.go", []byte("package outside\n"))
		},
		"I run kogen-doctor with a missing path and with an escaping path and --out": func(t *testing.T, s *scenarioState) {
			missOut := filepath.Join(s.root, "miss.md")
			escOut := filepath.Join(s.root, "esc.md")
			s.outFiles["missing"] = missOut
			s.outFiles["escape"] = escOut
			s.runDoctor(t, "missing", []string{s.repo, "nope.go", "--out", missOut}, nil)
			s.runDoctor(t, "escape", []string{s.repo, "../outside.go", "--out", escOut}, nil)
		},
		"both invocations exit 2 with empty stdout and do not create the output file": func(t *testing.T, s *scenarioState) {
			for _, name := range []string{"missing", "escape"} {
				res := s.results[name]
				if res.code != 2 {
					t.Errorf("%s: got exit %d, want 2 (stderr=%q)", name, res.code, res.stderr)
				}
				if res.stdout != "" {
					t.Errorf("%s: got stdout %q, want empty", name, res.stdout)
				}
				if _, err := os.Stat(s.outFiles[name]); !os.IsNotExist(err) {
					t.Errorf("%s: output file %s exists, want absent", name, s.outFiles[name])
				}
				if len(s.logs[name]) != 0 {
					t.Errorf("%s: got %d model calls, want 0", name, len(s.logs[name]))
				}
			}
		},
		"I run kogen-doctor for clean, findings, unwritable output, and missing repo dir cases": func(t *testing.T, s *scenarioState) {
			s.runDoctor(t, "clean", []string{s.repo}, map[string]string{"SPEC_MODE": "empty"})
			s.runDoctor(t, "findings", []string{s.repo}, map[string]string{
				"SPEC_MODE":     "findings",
				"SPEC_FINDINGS": `["F1: a.go:1 - wrong result"]`,
			})
			unwritableDir := filepath.Join(s.root, "no-such-dir")
			s.runDoctor(t, "unwritable", []string{s.repo, "--out", filepath.Join(unwritableDir, "report.md")}, map[string]string{"SPEC_MODE": "empty"})
			s.runDoctor(t, "missing_repo", []string{filepath.Join(s.root, "missing-repo")}, nil)
		},
		"exit codes are 0 for clean, 0 for findings, 1 for unwritable output, and 2 for missing repo": func(t *testing.T, s *scenarioState) {
			wants := map[string]int{
				"clean":        0,
				"findings":     0,
				"unwritable":   1,
				"missing_repo": 2,
			}
			for name, want := range wants {
				got := s.results[name].code
				if got != want {
					t.Errorf("%s: got exit %d, want %d (stderr=%q)", name, got, want, s.results[name].stderr)
				}
			}
		},
		"a repository with pkg, pkg/sub, pkg2, and a symlinked repo root": func(t *testing.T, s *scenarioState) {
			writeFile(t, s.repo, "pkg/a.go", []byte("package pkg // MARKER_PKG\n"))
			writeFile(t, s.repo, "pkg/sub/b.go", []byte("package sub // MARKER_PKG_SUB\n"))
			writeFile(t, s.repo, "pkg2/c.go", []byte("package pkg2 // MARKER_PKG2\n"))
			s.symlinkRepo = filepath.Join(s.root, "repo-link")
			if err := os.Symlink(s.repo, s.symlinkRepo); err != nil {
				t.Fatalf("symlink repo: %v", err)
			}
		},
		"I run kogen-doctor scoped to pkg via real path, via symlinked path, and to file pkg/a.go": func(t *testing.T, s *scenarioState) {
			s.runDoctor(t, "real", []string{s.repo, "pkg"}, nil)
			s.runDoctor(t, "symlink", []string{s.symlinkRepo, "pkg"}, nil)
			s.runDoctor(t, "file", []string{s.repo, "pkg/a.go"}, nil)
		},
		"folder runs send exact pkg and pkg/sub files and file run sends only pkg/a.go without pkg2": func(t *testing.T, s *scenarioState) {
			wants := map[string][]string{
				"real":    {"pkg/a.go", "pkg/sub/b.go"},
				"symlink": {"pkg/a.go", "pkg/sub/b.go"},
				"file":    {"pkg/a.go"},
			}
			for name, wantFiles := range wants {
				res := s.results[name]
				if res.code != 0 {
					t.Errorf("%s: got exit %d, want 0 (stderr=%q)", name, res.code, res.stderr)
				}
				calls := s.logs[name]
				if len(calls) != 1 {
					t.Fatalf("%s: got %d calls, want 1", name, len(calls))
				}
				gotFiles := extractSentFiles(t, calls[0])
				if !reflect.DeepEqual(gotFiles, wantFiles) {
					t.Errorf("%s: got sent files %v, want %v", name, gotFiles, wantFiles)
				}
			}
		},
		"a Git repository containing source, markdown, feature, binary, kogen, and ignored files": func(t *testing.T, s *scenarioState) {
			writeFile(t, s.repo, ".kogen/models.yaml", []byte("MARKER_KOGEN\n"))
			writeFile(t, s.repo, ".kogen/local/secret.txt", []byte("MARKER_LOCAL\n"))
			writeFile(t, s.repo, ".gitignore", []byte("ignored.go\n"))
			writeFile(t, s.repo, "keep.go", []byte("package keep // MARKER_KEEP\n"))
			writeFile(t, s.repo, "README.md", []byte("MARKER_MD\n"))
			writeFile(t, s.repo, "spec.feature", []byte("Feature: MARKER_FEATURE\n"))
			writeFile(t, s.repo, "bin.dat", []byte{'M', 'A', 'R', 'K', 0, 'B', 'I', 'N'})
			writeFile(t, s.repo, "ignored.go", []byte("package ignored // MARKER_IGNORED\n"))
			runGit(t, s.repo, s.home, "init", "-q", "--template=")
		},
		"I run kogen-doctor on the Git repository": func(t *testing.T, s *scenarioState) {
			s.runDoctor(t, "git", []string{s.repo}, nil)
		},
		"it exits 0 and sends only the expected Git source files": func(t *testing.T, s *scenarioState) {
			res := s.results["git"]
			if res.code != 0 {
				t.Fatalf("got exit %d, want 0 (stderr=%q)", res.code, res.stderr)
			}
			calls := s.logs["git"]
			if len(calls) != 1 {
				t.Fatalf("got %d calls, want 1", len(calls))
			}
			gotFiles := extractSentFiles(t, calls[0])
			wantFiles := []string{".gitignore", "keep.go"}
			if !reflect.DeepEqual(gotFiles, wantFiles) {
				t.Errorf("got sent files %v, want %v", gotFiles, wantFiles)
			}
			prompt := promptContent(t, calls[0])
			for _, bad := range []string{"MARKER_MD", "MARKER_FEATURE", "MARKER_KOGEN", "MARKER_LOCAL", "MARKER_IGNORED", "MARK\x00BIN"} {
				if strings.Contains(prompt, bad) {
					t.Errorf("prompt leaked %q", bad)
				}
			}
		},
		"a non-Git repository containing source, markdown, feature, binary, and kogen files": func(t *testing.T, s *scenarioState) {
			writeFile(t, s.repo, ".kogen/models.yaml", []byte("MARKER_KOGEN\n"))
			writeFile(t, s.repo, ".kogen/local/secret.txt", []byte("MARKER_LOCAL\n"))
			writeFile(t, s.repo, "keep.go", []byte("package keep // MARKER_KEEP\n"))
			writeFile(t, s.repo, "notes.md", []byte("MARKER_MD\n"))
			writeFile(t, s.repo, "case.feature", []byte("Feature: MARKER_FEATURE\n"))
			writeFile(t, s.repo, "bin.dat", []byte{0xff, 0xfe, 'M', 'A', 'R', 'K'})
		},
		"I run kogen-doctor on the non-Git repository": func(t *testing.T, s *scenarioState) {
			s.runDoctor(t, "nongit", []string{s.repo}, nil)
		},
		"it exits 0 and sends only the expected non-Git source files": func(t *testing.T, s *scenarioState) {
			res := s.results["nongit"]
			if res.code != 0 {
				t.Fatalf("got exit %d, want 0 (stderr=%q)", res.code, res.stderr)
			}
			calls := s.logs["nongit"]
			if len(calls) != 1 {
				t.Fatalf("got %d calls, want 1", len(calls))
			}
			gotFiles := extractSentFiles(t, calls[0])
			wantFiles := []string{"keep.go"}
			if !reflect.DeepEqual(gotFiles, wantFiles) {
				t.Errorf("got sent files %v, want %v", gotFiles, wantFiles)
			}
			prompt := promptContent(t, calls[0])
			for _, bad := range []string{"MARKER_MD", "MARKER_FEATURE", "MARKER_KOGEN", "MARKER_LOCAL", "\xff\xfeMARK"} {
				if strings.Contains(prompt, bad) {
					t.Errorf("prompt leaked %q", bad)
				}
			}
		},
		"a repository with two 180000-byte files and one 300001-byte file": func(t *testing.T, s *scenarioState) {
			p1 := append([]byte("// PACK_1\n"), bytes.Repeat([]byte("a"), 180000-len("// PACK_1\n"))...)
			p2 := append([]byte("// PACK_2\n"), bytes.Repeat([]byte("b"), 180000-len("// PACK_2\n"))...)
			big := append([]byte("// PACK_BIG\n"), bytes.Repeat([]byte("c"), 300001-len("// PACK_BIG\n"))...)
			writeFile(t, s.repo, "p1.go", p1)
			writeFile(t, s.repo, "p2.go", p2)
			writeFile(t, s.repo, "big.go", big)
		},
		"I run kogen-doctor on the packing repository": func(t *testing.T, s *scenarioState) {
			s.runDoctor(t, "pack", []string{s.repo}, nil)
		},
		"it exits 0 with two parts, lists the oversized file under Not reviewed, and sends only the two fitting files": func(t *testing.T, s *scenarioState) {
			res := s.results["pack"]
			if res.code != 0 {
				t.Fatalf("got exit %d, want 0 (stdout=%q stderr=%q)", res.code, res.stdout, res.stderr)
			}
			calls := s.logs["pack"]
			if len(calls) != 2 {
				t.Fatalf("got %d calls, want 2", len(calls))
			}
			if !strings.Contains(calls[0].stdin, "PACK_1") || strings.Contains(calls[0].stdin, "PACK_2") {
				t.Errorf("part 1 did not contain only PACK_1")
			}
			if !strings.Contains(calls[1].stdin, "PACK_2") || strings.Contains(calls[1].stdin, "PACK_1") {
				t.Errorf("part 2 did not contain only PACK_2")
			}
			for i, call := range calls {
				if strings.Contains(call.stdin, "PACK_BIG") {
					t.Errorf("call %d leaked PACK_BIG", i)
				}
			}
			if !strings.Contains(res.stdout, "## Not reviewed\n\n- big.go: 300001 bytes, above the limit of 300000 bytes\n") {
				t.Errorf("report missing oversized file entry:\n%s", res.stdout)
			}
			if !strings.Contains(res.stdout, "reviewed 2 of 2 parts\n") {
				t.Errorf("report missing reviewed 2 of 2 parts:\n%s", res.stdout)
			}
		},
		"a repository containing only excluded files": func(t *testing.T, s *scenarioState) {
			writeFile(t, s.repo, "README.md", []byte("only markdown\n"))
			writeFile(t, s.repo, "only.feature", []byte("Feature: only\n"))
			writeFile(t, s.repo, ".kogen/models.yaml", []byte("models: {}\n"))
		},
		"I run kogen-doctor on the empty-selection repository": func(t *testing.T, s *scenarioState) {
			s.runDoctor(t, "empty", []string{s.repo}, nil)
		},
		"it exits 0 with zero model calls and reports reviewed 0 of 0 parts": func(t *testing.T, s *scenarioState) {
			res := s.results["empty"]
			if res.code != 0 {
				t.Fatalf("got exit %d, want 0 (stderr=%q)", res.code, res.stderr)
			}
			if len(s.logs["empty"]) != 0 {
				t.Errorf("got %d calls, want 0", len(s.logs["empty"]))
			}
			if !strings.Contains(res.stdout, "reviewed 0 of 0 parts\n") {
				t.Errorf("report missing reviewed 0 of 0 parts:\n%s", res.stdout)
			}
		},
		"a repository with one Go file for clean and findings runs": func(t *testing.T, s *scenarioState) {
			writeFile(t, s.repo, "a.go", []byte("package a\n"))
		},
		"I run kogen-doctor for both clean and findings modes": func(t *testing.T, s *scenarioState) {
			s.runDoctor(t, "clean", []string{s.repo}, map[string]string{"SPEC_MODE": "empty"})
			s.runDoctor(t, "findings", []string{s.repo}, map[string]string{
				"SPEC_MODE":     "findings",
				"SPEC_FINDINGS": `["F1: a.go:1 - fixture finding"]`,
			})
		},
		"prompts contain verbatim F1-F4 rules, cwd is outside the repo, and reports match the required structure": func(t *testing.T, s *scenarioState) {
			rules := []string{
				"F1. No wrong result: the code does something else than its name, its documentation or its callers expect. Name an input or an order of events and the wrong result it gives.",
				"F2. No hidden failure: a failure must not be answered as success, as an empty result or as a default that the caller cannot tell from a real one. Report it only where somebody would act wrongly on it.",
				"F3. No copied logic: the same function or block of at least 8 lines is not written in two places. Name both.",
				"F4. No test that cannot fail: a test must fail when the behaviour it names is broken.",
			}
			for _, mode := range []string{"clean", "findings"} {
				res := s.results[mode]
				if res.code != 0 {
					t.Errorf("%s: got exit %d, want 0", mode, res.code)
				}
				calls := s.logs[mode]
				if len(calls) != 1 {
					t.Fatalf("%s: got %d calls, want 1", mode, len(calls))
				}
				content := promptContent(t, calls[0])
				for _, rule := range rules {
					if !strings.Contains(content, rule) {
						t.Errorf("%s: prompt missing rule %q", mode, rule)
					}
				}
				cwd := calls[0].cwd
				if cwd == s.repo || strings.HasPrefix(cwd, s.repo+string(filepath.Separator)) {
					t.Errorf("%s: got cwd %q inside repo %q", mode, cwd, s.repo)
				}
				for _, header := range []string{
					"# Source review of " + s.repo,
					"Model: stub-sonnet",
					"Harness: claude-code",
					"Model judgments can be wrong; confirm each before acting on it.",
					"## Part 1",
					"Folders: ",
					"Bytes: ",
					"reviewed 1 of 1 parts",
				} {
					if !strings.Contains(res.stdout, header) {
						t.Errorf("%s: report missing %q:\n%s", mode, header, res.stdout)
					}
				}
			}
			if !strings.Contains(s.results["clean"].stdout, "The model reported no violations.") {
				t.Errorf("clean report missing no violations line")
			}
			if !strings.Contains(s.results["findings"].stdout, "- F1: a.go:1 - fixture finding") {
				t.Errorf("findings report missing finding line")
			}
		},
		"a repository with a lineup marker and one Go file": func(t *testing.T, s *scenarioState) {
			writeFile(t, s.repo, ".kogen/models.yaml", []byte("models: {review: {executor: lineup-marker}}\n"))
			writeFile(t, s.repo, "a.go", []byte("package a\n"))
		},
		"I run kogen-doctor with Claude signed in, only Antigravity signed in, and oauth_token auth": func(t *testing.T, s *scenarioState) {
			s.runDoctor(t, "claude", []string{s.repo}, map[string]string{
				"SPEC_CLAUDE_SIGNED_IN": "1",
				"SPEC_AGY_SIGNED_IN":    "1",
			})
			s.runDoctor(t, "agy", []string{s.repo}, map[string]string{
				"SPEC_CLAUDE_SIGNED_IN": "0",
				"SPEC_AGY_SIGNED_IN":    "1",
			})
			s.runDoctor(t, "oauth", []string{s.repo}, map[string]string{
				"SPEC_CLAUDE_SIGNED_IN":   "1",
				"SPEC_CLAUDE_AUTH_METHOD": "oauth_token",
				"SPEC_AGY_SIGNED_IN":      "0",
			})
		},
		"each run selects the expected harness and model and ignores the lineup marker": func(t *testing.T, s *scenarioState) {
			wants := map[string]struct{ route, harness, model, argModel, argEffort string }{
				"claude": {"claude", "claude-code", "stub-sonnet", "sonnet", "low"},
				"agy":    {"agy", "antigravity", "gemini-4-hydrogen", "gemini-4-hydrogen", "low"},
				"oauth":  {"claude", "claude-code", "stub-sonnet", "sonnet", "low"},
			}
			for name, want := range wants {
				res := s.results[name]
				if res.code != 0 {
					t.Errorf("%s: got exit %d, want 0 (stdout=%q stderr=%q)", name, res.code, res.stdout, res.stderr)
				}
				calls := s.logs[name]
				if len(calls) != 1 {
					t.Fatalf("%s: got %d calls, want 1", name, len(calls))
				}
				if calls[0].route != want.route {
					t.Errorf("%s: got route %q, want %q", name, calls[0].route, want.route)
				}
				if got := argValue(calls[0].argv, "--model"); got != want.argModel {
					t.Errorf("%s: got --model %q, want %q", name, got, want.argModel)
				}
				if got := argValue(calls[0].argv, "--effort"); got != want.argEffort {
					t.Errorf("%s: got --effort %q, want %q", name, got, want.argEffort)
				}
				if strings.Contains(calls[0].stdin, "lineup-marker") {
					t.Errorf("%s: leaked lineup-marker", name)
				}
				if !strings.Contains(res.stdout, "\nModel: "+want.model+"\n\nHarness: "+want.harness+"\n") {
					t.Errorf("%s: got report=%s, want Model: %s Harness: %s", name, res.stdout, want.model, want.harness)
				}
			}
		},
		"I run kogen-doctor with neither program signed in": func(t *testing.T, s *scenarioState) {
			s.runDoctor(t, "none", []string{s.repo}, map[string]string{
				"SPEC_CLAUDE_SIGNED_IN": "0",
				"SPEC_AGY_SIGNED_IN":    "0",
			})
		},
		"it exits 1 with empty Model and Harness headers, one failure diagnostic, and zero model calls": func(t *testing.T, s *scenarioState) {
			res := s.results["none"]
			if res.code != 1 {
				t.Errorf("got exit %d, want 1 (stderr=%q)", res.code, res.stderr)
			}
			if len(s.logs["none"]) != 0 {
				t.Errorf("got %d calls, want 0", len(s.logs["none"]))
			}
			if !strings.Contains(res.stdout, "\nModel:\n\nHarness:\n") {
				t.Errorf("got report=%s, want empty Model: and Harness:", res.stdout)
			}
			count := strings.Count(res.stdout, "Review failed; no judgment was made: no signed-in model found: sign in to Claude Code (claude) or Antigravity (agy)")
			if count != 1 {
				t.Errorf("got %d failure diagnostics, want 1:\n%s", count, res.stdout)
			}
		},
		"I run kogen-doctor for unknown field, missing violations, non-string element, missing submission, and trailing JSON modes": func(t *testing.T, s *scenarioState) {
			for _, mode := range []string{"unknown_field", "missing_violations", "non_string", "no_submission", "trailing_json"} {
				s.runDoctor(t, mode, []string{s.repo}, map[string]string{"SPEC_MODE": mode})
			}
		},
		"every invalid response exits 1 with Review failed and no clean judgment": func(t *testing.T, s *scenarioState) {
			for _, mode := range []string{"unknown_field", "missing_violations", "non_string", "no_submission", "trailing_json"} {
				res := s.results[mode]
				if res.code != 1 {
					t.Errorf("%s: got exit %d, want 1", mode, res.code)
				}
				if len(s.logs[mode]) != 1 {
					t.Errorf("%s: got %d calls, want 1", mode, len(s.logs[mode]))
				}
				if !strings.Contains(res.stdout, "Review failed; no judgment was made:") {
					t.Errorf("%s: missing failure line:\n%s", mode, res.stdout)
				}
				if strings.Contains(res.stdout, "The model reported no violations.") {
					t.Errorf("%s: falsely reported clean judgment:\n%s", mode, res.stdout)
				}
			}
		},
		"a two-part repository where part 1 fails and part 2 succeeds": func(t *testing.T, s *scenarioState) {
			p1 := append([]byte("// PART_1\n"), bytes.Repeat([]byte("a"), 180000-len("// PART_1\n"))...)
			p2 := append([]byte("// PART_2\n"), bytes.Repeat([]byte("b"), 180000-len("// PART_2\n"))...)
			writeFile(t, s.repo, "p1.go", p1)
			writeFile(t, s.repo, "p2.go", p2)
		},
		"I run kogen-doctor on the two-part repository": func(t *testing.T, s *scenarioState) {
			s.runDoctor(t, "twopart", []string{s.repo}, map[string]string{"SPEC_FAIL_FIRST": "1"})
		},
		"it exits 1 with two model calls, part 1 failed, part 2 reviewed, and reviewed 1 of 2 parts": func(t *testing.T, s *scenarioState) {
			res := s.results["twopart"]
			if res.code != 1 {
				t.Fatalf("got exit %d, want 1", res.code)
			}
			if len(s.logs["twopart"]) != 2 {
				t.Fatalf("got %d calls, want 2 (stdout=%q stderr=%q)", len(s.logs["twopart"]), res.stdout, res.stderr)
			}
			part1, part2, ok := strings.Cut(res.stdout, "## Part 2")
			if !ok {
				t.Fatalf("missing ## Part 2 section:\n%s", res.stdout)
			}
			if !strings.Contains(part1, "Review failed; no judgment was made:") || strings.Contains(part1, "The model reported no violations.") {
				t.Errorf("unexpected part 1 outcome:\n%s", part1)
			}
			if !strings.Contains(part2, "The model reported no violations.") || strings.Contains(part2, "Review failed; no judgment was made:") {
				t.Errorf("unexpected part 2 outcome:\n%s", part2)
			}
			if !strings.Contains(res.stdout, "reviewed 1 of 2 parts\n") {
				t.Errorf("missing reviewed 1 of 2 parts:\n%s", res.stdout)
			}
		},
	}
}

func TestLivingSpec(t *testing.T) {
	doctorBin := os.Getenv("SPEC_DOCTOR_BIN")
	specRoot := os.Getenv("SPEC_ROOT")
	if doctorBin == "" || specRoot == "" {
		t.Fatalf("got SPEC_DOCTOR_BIN=%q SPEC_ROOT=%q, want both set by spec/check.sh", doctorBin, specRoot)
	}
	bindings := buildBindings()
	scenarios := verifySpecAndBindings(t, specRoot, bindings)
	for _, sc := range scenarios {
		sc := sc
		t.Run(sc.name, func(t *testing.T) {
			t.Parallel()
			state := newScenarioState(t, doctorBin, specRoot)
			for _, st := range sc.steps {
				bindings[st.text](t, state)
			}
		})
	}
}
