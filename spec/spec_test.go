//go:build spec

package spec_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-executor/executor/claudecode"
)

const expectedFourRules = `F1. No wrong result: the code does something else than its name, its documentation or its callers expect. Name an input or an order of events and the wrong result it gives.
F2. No hidden failure: a failure must not be answered as success, as an empty result or as a default that the caller cannot tell from a real one. Report it only where somebody would act wrongly on it.
F3. No copied logic: the same function or block of at least 8 lines is not written in two places. Name both.
F4. No test that cannot fail: a test must fail when the behaviour it names is broken.
These four are the only rules. Report a violation only if you would send a repair for it today. Style, naming, missing options and theoretical cases are not violations.`

type doctorWorld struct {
	t            *testing.T
	binary       string
	agyBinDir    string
	stubPath     string
	parent       string
	repo         string
	home         string
	logDir       string
	agyAnsDir    string
	claudeAnsDir string
	outFile      string
	trapMarker   string
	exitCode     int
	stdout       string
	stderr       string
}

type stepDef struct {
	re *regexp.Regexp
	fn func(w *doctorWorld, m []string, st gherkinStep)
}

func (w *doctorWorld) initDirs() {
	if w.repo != "" {
		return
	}
	w.parent = w.t.TempDir()
	w.repo = filepath.Join(w.parent, "repo")
	if err := os.MkdirAll(w.repo, 0755); err != nil {
		w.t.Fatal(err)
	}
	w.home = w.t.TempDir()
	w.logDir = w.t.TempDir()
	w.outFile = filepath.Join(w.t.TempDir(), "report.md")
}

func (w *doctorWorld) writeRepoFile(rel string, data []byte) {
	w.initDirs()
	full := filepath.Join(w.repo, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
		w.t.Fatal(err)
	}
	if err := os.WriteFile(full, data, 0644); err != nil {
		w.t.Fatal(err)
	}
}

func (w *doctorWorld) installAgy(answers []string) {
	w.initDirs()
	ansDir := filepath.Join(w.logDir, "agy-answers")
	if err := os.MkdirAll(ansDir, 0755); err != nil {
		w.t.Fatal(err)
	}
	for i, ans := range answers {
		if err := os.WriteFile(filepath.Join(ansDir, strconv.Itoa(i+1)), []byte(ans), 0644); err != nil {
			w.t.Fatal(err)
		}
	}
	w.agyAnsDir = ansDir
}

func (w *doctorWorld) installClaudeAnswers(answers []string, trap bool) {
	w.initDirs()
	bin := filepath.Join(w.home, ".kogen", "claude-code", claudecode.Version, "claude")
	if err := os.MkdirAll(filepath.Dir(bin), 0700); err != nil {
		w.t.Fatal(err)
	}
	_ = os.Remove(bin)
	if err := os.Symlink(w.stubPath, bin); err != nil {
		w.t.Fatal(err)
	}
	if trap {
		w.trapMarker = filepath.Join(w.logDir, "claude-called")
		return
	}
	ansDir := filepath.Join(w.logDir, "claude-answers")
	if err := os.MkdirAll(ansDir, 0755); err != nil {
		w.t.Fatal(err)
	}
	for i, ans := range answers {
		if err := os.WriteFile(filepath.Join(ansDir, strconv.Itoa(i+1)), []byte(ans), 0644); err != nil {
			w.t.Fatal(err)
		}
	}
	w.claudeAnsDir = ansDir
}

func (w *doctorWorld) runDoctor(args []string) {
	w.initDirs()
	cmd := exec.Command(w.binary, args...)
	cmd.Env = []string{
		"HOME=" + w.home,
		"PATH=" + w.agyBinDir + string(os.PathListSeparator) + os.Getenv("PATH"),
		"TMPDIR=" + os.Getenv("TMPDIR"),
		"KOGEN_CLAUDE_CODE_URL=http://127.0.0.1:9",
		"GIT_CONFIG_NOSYSTEM=1",
		"XDG_CONFIG_HOME=" + w.home,
		"SPEC_LOG_DIR=" + w.logDir,
		"SPEC_AGY_ANS_DIR=" + w.agyAnsDir,
		"SPEC_CLAUDE_ANS_DIR=" + w.claudeAnsDir,
		"SPEC_CLAUDE_VERSION=" + claudecode.Version,
		"SPEC_TRAP_MARKER=" + w.trapMarker,
	}
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	err := cmd.Run()
	w.exitCode = 0
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			w.exitCode = exitErr.ExitCode()
		} else {
			w.t.Fatalf("run doctor %v: %v", args, err)
		}
	}
	w.stdout = out.String()
	w.stderr = errOut.String()
}

func decodePrompt(raw []byte) string {
	var agyEvent struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	}
	if json.Unmarshal(raw, &agyEvent) == nil && agyEvent.Message.Content != "" {
		return agyEvent.Message.Content
	}
	return string(raw)
}

func (w *doctorWorld) agyRequests() []string {
	matches, _ := filepath.Glob(filepath.Join(w.logDir, "agy-req-*"))
	sort.Strings(matches)
	var out []string
	for _, p := range matches {
		b, err := os.ReadFile(p)
		if err != nil {
			w.t.Fatal(err)
		}
		out = append(out, decodePrompt(b))
	}
	return out
}

func (w *doctorWorld) allRequests() []string {
	agy, _ := filepath.Glob(filepath.Join(w.logDir, "agy-req-*"))
	claude, _ := filepath.Glob(filepath.Join(w.logDir, "claude-req-*"))
	all := append(agy, claude...)
	sort.Strings(all)
	var out []string
	for _, p := range all {
		b, err := os.ReadFile(p)
		if err != nil {
			w.t.Fatal(err)
		}
		out = append(out, decodePrompt(b))
	}
	return out
}

func doctorSteps() []stepDef {
	fileHeaderRe := regexp.MustCompile(`(?m)^File ([^:\n]+):$`)
	return []stepDef{
		{
			re: regexp.MustCompile(`^a fixture repo with antigravity review role "([^"]+)" effort "([^"]+)"$`),
			fn: func(w *doctorWorld, m []string, _ gherkinStep) {
				yml := fmt.Sprintf("models:\n  review:\n    executor: antigravity\n    model: %s\n    effort: %s\n", m[1], m[2])
				w.writeRepoFile(".kogen/models.yaml", []byte(yml))
			},
		},
		{
			re: regexp.MustCompile(`^a fixture repo with local-only antigravity review role "([^"]+)" effort "([^"]+)"$`),
			fn: func(w *doctorWorld, m []string, _ gherkinStep) {
				yml := fmt.Sprintf("models:\n  review:\n    executor: antigravity\n    model: %s\n    effort: %s\n", m[1], m[2])
				w.writeRepoFile(".kogen/local/models.yaml", []byte(yml))
			},
		},
		{
			re: regexp.MustCompile(`^a fixture repo with claude-code review role "([^"]+)" effort "([^"]+)"$`),
			fn: func(w *doctorWorld, m []string, _ gherkinStep) {
				yml := fmt.Sprintf("models:\n  review:\n    executor: claude-code\n    model: %s\n    effort: %s\n", m[1], m[2])
				w.writeRepoFile(".kogen/models.yaml", []byte(yml))
			},
		},
		{
			re: regexp.MustCompile(`^a fixture repo with team antigravity role and local claude-code review role "([^"]+)" effort "([^"]+)"$`),
			fn: func(w *doctorWorld, m []string, _ gherkinStep) {
				w.writeRepoFile(".kogen/models.yaml", []byte("models:\n  review:\n    executor: antigravity\n    model: unused-team\n    effort: high\n"))
				local := fmt.Sprintf("models:\n  review:\n    executor: claude-code\n    model: %s\n    effort: %s\n", m[1], m[2])
				w.writeRepoFile(".kogen/local/models.yaml", []byte(local))
			},
		},
		{
			re: regexp.MustCompile(`^a git fixture repo with antigravity review role "([^"]+)" effort "([^"]+)"$`),
			fn: func(w *doctorWorld, m []string, _ gherkinStep) {
				w.initDirs()
				cmd := exec.Command("git", "init", "-q", w.repo)
				if out, err := cmd.CombinedOutput(); err != nil {
					w.t.Fatalf("git init: %v: %s", err, out)
				}
				yml := fmt.Sprintf("models:\n  review:\n    executor: antigravity\n    model: %s\n    effort: %s\n", m[1], m[2])
				w.writeRepoFile(".kogen/models.yaml", []byte(yml))
			},
		},
		{
			re: regexp.MustCompile(`^a fixture repo with raw models yaml:$`),
			fn: func(w *doctorWorld, _ []string, st gherkinStep) {
				text := strings.ReplaceAll(st.doc, `\n`, "\n")
				w.writeRepoFile(".kogen/models.yaml", []byte(text+"\n"))
			},
		},
		{
			re: regexp.MustCompile(`^repo file "([^"]+)" with text "([^"]*)"$`),
			fn: func(w *doctorWorld, m []string, _ gherkinStep) {
				w.writeRepoFile(m[1], []byte(m[2]+"\n"))
			},
		},
		{
			re: regexp.MustCompile(`^an existing outside file "([^"]+)" next to the repo$`),
			fn: func(w *doctorWorld, m []string, _ gherkinStep) {
				w.initDirs()
				full := filepath.Join(w.parent, filepath.FromSlash(m[1]))
				if err := os.WriteFile(full, []byte("package outside\n"), 0644); err != nil {
					w.t.Fatal(err)
				}
			},
		},
		{
			re: regexp.MustCompile(`^repo file "([^"]+)" with (\d+) bytes$`),
			fn: func(w *doctorWorld, m []string, _ gherkinStep) {
				n, _ := strconv.Atoi(m[2])
				w.writeRepoFile(m[1], bytes.Repeat([]byte("a"), n))
			},
		},
		{
			re: regexp.MustCompile(`^binary repo file "([^"]+)"$`),
			fn: func(w *doctorWorld, m []string, _ gherkinStep) {
				w.writeRepoFile(m[1], []byte{0x00, 0x01, 0x02, 0xff})
			},
		},
		{
			re: regexp.MustCompile(`^antigravity answers in order:$`),
			fn: func(w *doctorWorld, _ []string, st gherkinStep) {
				var answers []string
				for _, row := range st.table[1:] {
					answers = append(answers, row[0])
				}
				w.installAgy(answers)
			},
		},
		{
			re: regexp.MustCompile(`^claude-code answers in order:$`),
			fn: func(w *doctorWorld, _ []string, st gherkinStep) {
				var answers []string
				for _, row := range st.table[1:] {
					answers = append(answers, row[0])
				}
				w.installClaudeAnswers(answers, false)
			},
		},
		{
			re: regexp.MustCompile(`^claude-code answers with structured output '(.+)'$`),
			fn: func(w *doctorWorld, m []string, _ gherkinStep) {
				w.installClaudeAnswers([]string{m[1], m[1]}, false)
			},
		},
		{
			re: regexp.MustCompile(`^a trap claude-code binary is installed$`),
			fn: func(w *doctorWorld, _ []string, _ gherkinStep) {
				w.installClaudeAnswers(nil, true)
			},
		},
		{
			re: regexp.MustCompile(`^I run doctor with raw args "([^"]*)"$`),
			fn: func(w *doctorWorld, m []string, _ gherkinStep) {
				w.initDirs()
				var args []string
				for _, tok := range strings.Fields(m[1]) {
					tok = strings.ReplaceAll(tok, "REPO", w.repo)
					tok = strings.ReplaceAll(tok, "OUT", w.outFile)
					args = append(args, tok)
				}
				w.runDoctor(args)
			},
		},
		{
			re: regexp.MustCompile(`^I run doctor on the repo with args "([^"]*)"$`),
			fn: func(w *doctorWorld, m []string, _ gherkinStep) {
				w.initDirs()
				args := []string{w.repo}
				for _, tok := range strings.Fields(m[1]) {
					tok = strings.ReplaceAll(tok, "OUT", w.outFile)
					args = append(args, tok)
				}
				w.runDoctor(args)
			},
		},
		{
			re: regexp.MustCompile(`^I run doctor through a symlink to the repo with args "([^"]*)"$`),
			fn: func(w *doctorWorld, m []string, _ gherkinStep) {
				w.initDirs()
				link := filepath.Join(w.t.TempDir(), "repo-link")
				if err := os.Symlink(w.repo, link); err != nil {
					w.t.Fatal(err)
				}
				args := []string{link}
				for _, tok := range strings.Fields(m[1]) {
					tok = strings.ReplaceAll(tok, "OUT", w.outFile)
					args = append(args, tok)
				}
				w.runDoctor(args)
			},
		},
		{
			re: regexp.MustCompile(`^I run doctor on the repo with unwritable output path$`),
			fn: func(w *doctorWorld, _ []string, _ gherkinStep) {
				w.initDirs()
				bad := filepath.Join(w.repo, "missing-dir", "report.md")
				w.runDoctor([]string{w.repo, "--out", bad})
			},
		},
		{
			re: regexp.MustCompile(`^exit code is (\d+)$`),
			fn: func(w *doctorWorld, m []string, _ gherkinStep) {
				want, _ := strconv.Atoi(m[1])
				if w.exitCode != want {
					w.t.Fatalf("exit=%d want=%d\nstdout:\n%s\nstderr:\n%s", w.exitCode, want, w.stdout, w.stderr)
				}
			},
		},
		{
			re: regexp.MustCompile(`^stdout is empty$`),
			fn: func(w *doctorWorld, _ []string, _ gherkinStep) {
				if w.stdout != "" {
					w.t.Fatalf("stdout=%q want empty", w.stdout)
				}
			},
		},
		{
			re: regexp.MustCompile(`^stderr equals "([^"]+)"$`),
			fn: func(w *doctorWorld, m []string, _ gherkinStep) {
				if strings.TrimSpace(w.stderr) != m[1] {
					w.t.Fatalf("stderr=%q want %q", w.stderr, m[1])
				}
			},
		},
		{
			re: regexp.MustCompile(`^stderr has 1 line containing "([^"]+)"$`),
			fn: func(w *doctorWorld, m []string, _ gherkinStep) {
				if strings.Count(w.stderr, "\n") != 1 || !strings.Contains(w.stderr, m[1]) {
					w.t.Fatalf("stderr=%q want 1 line containing %q", w.stderr, m[1])
				}
			},
		},
		{
			re: regexp.MustCompile(`^the output file does not exist$`),
			fn: func(w *doctorWorld, _ []string, _ gherkinStep) {
				if _, err := os.Stat(w.outFile); !os.IsNotExist(err) {
					w.t.Fatalf("expected no output file %s, err=%v", w.outFile, err)
				}
			},
		},
		{
			re: regexp.MustCompile(`^the output file contains "([^"]+)"$`),
			fn: func(w *doctorWorld, m []string, _ gherkinStep) {
				data, err := os.ReadFile(w.outFile)
				if err != nil {
					w.t.Fatal(err)
				}
				if !strings.Contains(string(data), m[1]) {
					w.t.Fatalf("output file missing %q:\n%s", m[1], string(data))
				}
			},
		},
		{
			re: regexp.MustCompile(`^the output file ends with "([^"]+)"$`),
			fn: func(w *doctorWorld, m []string, _ gherkinStep) {
				data, err := os.ReadFile(w.outFile)
				if err != nil {
					w.t.Fatal(err)
				}
				if !strings.HasSuffix(string(data), m[1]+"\n") {
					w.t.Fatalf("output file tail mismatch; want %q\n%s", m[1], string(data))
				}
			},
		},
		{
			re: regexp.MustCompile(`^report contains "([^"]+)"$`),
			fn: func(w *doctorWorld, m []string, _ gherkinStep) {
				if !strings.Contains(w.stdout, m[1]) {
					w.t.Fatalf("report missing %q:\n%s", m[1], w.stdout)
				}
			},
		},
		{
			re: regexp.MustCompile(`^report does not contain "([^"]+)"$`),
			fn: func(w *doctorWorld, m []string, _ gherkinStep) {
				if strings.Contains(w.stdout, m[1]) {
					w.t.Fatalf("report unexpectedly contains %q:\n%s", m[1], w.stdout)
				}
			},
		},
		{
			re: regexp.MustCompile(`^report contains "([^"]+)" exactly (\d+) time$`),
			fn: func(w *doctorWorld, m []string, _ gherkinStep) {
				want, _ := strconv.Atoi(m[2])
				if got := strings.Count(w.stdout, m[1]); got != want {
					w.t.Fatalf("count(%q)=%d want %d\n%s", m[1], got, want, w.stdout)
				}
			},
		},
		{
			re: regexp.MustCompile(`^report ends with "([^"]+)"$`),
			fn: func(w *doctorWorld, m []string, _ gherkinStep) {
				if !strings.HasSuffix(w.stdout, m[1]+"\n") {
					w.t.Fatalf("report tail mismatch; want %q\n%s", m[1], w.stdout)
				}
			},
		},
		{
			re: regexp.MustCompile(`^(\d+) model requests? (?:was|were) made$`),
			fn: func(w *doctorWorld, m []string, _ gherkinStep) {
				want, _ := strconv.Atoi(m[1])
				if got := len(w.allRequests()); got != want {
					w.t.Fatalf("requests=%d want=%d", got, want)
				}
			},
		},
		{
			re: regexp.MustCompile(`^(\d+) antigravity requests were made$`),
			fn: func(w *doctorWorld, m []string, _ gherkinStep) {
				want, _ := strconv.Atoi(m[1])
				if got := len(w.agyRequests()); got != want {
					w.t.Fatalf("antigravity requests=%d want=%d", got, want)
				}
			},
		},
		{
			re: regexp.MustCompile(`^request (\d+) contains files "([^"]+)" and no other files$`),
			fn: func(w *doctorWorld, m []string, _ gherkinStep) {
				idx, _ := strconv.Atoi(m[1])
				reqs := w.allRequests()
				if idx < 1 || idx > len(reqs) {
					w.t.Fatalf("request %d missing (have %d)", idx, len(reqs))
				}
				var got []string
				for _, match := range fileHeaderRe.FindAllStringSubmatch(reqs[idx-1], -1) {
					got = append(got, match[1])
				}
				var want []string
				for _, f := range strings.Split(m[2], ",") {
					want = append(want, strings.TrimSpace(f))
				}
				if !reflect.DeepEqual(got, want) {
					w.t.Fatalf("request %d files:\ngot:  %v\nwant: %v", idx, got, want)
				}
			},
		},
		{
			re: regexp.MustCompile(`^no request contains any of "([^"]+)"$`),
			fn: func(w *doctorWorld, m []string, _ gherkinStep) {
				all := strings.Join(w.allRequests(), "\n")
				for _, marker := range strings.Split(m[1], ",") {
					marker = strings.TrimSpace(marker)
					if strings.Contains(all, marker) {
						w.t.Fatalf("request leaked excluded marker %q", marker)
					}
				}
			},
		},
		{
			re: regexp.MustCompile(`^request 1 contains the four rules verbatim$`),
			fn: func(w *doctorWorld, _ []string, _ gherkinStep) {
				reqs := w.allRequests()
				if len(reqs) == 0 || !strings.Contains(reqs[0], expectedFourRules) {
					w.t.Fatalf("request 1 missing verbatim four rules")
				}
			},
		},
		{
			re: regexp.MustCompile(`^request 1 ran outside the repository directory$`),
			fn: func(w *doctorWorld, _ []string, _ gherkinStep) {
				data, err := os.ReadFile(filepath.Join(w.logDir, "agy-cwd-1"))
				if err != nil {
					w.t.Fatal(err)
				}
				cwd := strings.TrimSpace(string(data))
				realRepo, _ := filepath.EvalSymlinks(w.repo)
				realCwd, _ := filepath.EvalSymlinks(cwd)
				if realCwd == realRepo || strings.HasPrefix(realCwd, realRepo+string(filepath.Separator)) {
					w.t.Fatalf("agy ran inside repo: cwd=%s repo=%s", realCwd, realRepo)
				}
			},
		},
		{
			re: regexp.MustCompile(`^the trap claude-code binary was not invoked$`),
			fn: func(w *doctorWorld, _ []string, _ gherkinStep) {
				if _, err := os.Stat(w.trapMarker); !os.IsNotExist(err) {
					w.t.Fatalf("trap claude-code binary was unexpectedly invoked")
				}
			},
		},
	}
}

func TestLivingSpec(t *testing.T) {
	specDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	repoRoot := filepath.Dir(specDir)
	reqs := loadRequirements(t, filepath.Join(specDir, "prose"))
	featurePaths, err := filepath.Glob(filepath.Join(specDir, "features", "*.feature"))
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(featurePaths)
	if len(featurePaths) == 0 {
		t.Fatal("no feature files found")
	}
	var scenarios []gherkinScenario
	for _, fp := range featurePaths {
		parsed, err := parseFeatureFile(fp)
		if err != nil {
			t.Fatal(err)
		}
		scenarios = append(scenarios, parsed...)
	}
	verifyRequirementCoverage(t, reqs, scenarios)

	steps := doctorSteps()
	used := make([]bool, len(steps))
	for _, sc := range scenarios {
		for _, st := range sc.steps {
			hits := 0
			for i, def := range steps {
				if def.re.MatchString(st.text) {
					hits++
					used[i] = true
				}
			}
			if hits != 1 {
				t.Fatalf("%s:%d: step %q matched %d bindings", sc.file, st.line, st.text, hits)
			}
		}
	}
	for i, ok := range used {
		if !ok {
			t.Fatalf("unused step binding %q", steps[i].re.String())
		}
	}

	stubPath := filepath.Join(specDir, "stubs", "stub.sh")
	agyBinDir := t.TempDir()
	if err := os.Symlink(stubPath, filepath.Join(agyBinDir, "agy")); err != nil {
		t.Fatal(err)
	}

	binary := os.Getenv("KOGEN_DOCTOR_SPEC_BIN")
	if binary == "" {
		binary = filepath.Join(t.TempDir(), "kogen-doctor")
		buildCmd := exec.Command("go", "build", "-o", binary, ".")
		buildCmd.Dir = repoRoot
		if out, err := buildCmd.CombinedOutput(); err != nil {
			t.Fatalf("go build failed: %v\n%s", err, out)
		}
	} else if info, err := os.Stat(binary); err != nil || info.IsDir() {
		t.Fatalf("KOGEN_DOCTOR_SPEC_BIN unusable: %v", err)
	}

	ran := 0
	for _, sc := range scenarios {
		sc := sc
		ran++
		t.Run(sc.file+"/"+sc.name, func(t *testing.T) {
			t.Parallel()
			w := &doctorWorld{t: t, binary: binary, agyBinDir: agyBinDir, stubPath: stubPath}
			for _, st := range sc.steps {
				for _, def := range steps {
					if m := def.re.FindStringSubmatch(st.text); m != nil {
						def.fn(w, m, st)
						break
					}
				}
			}
		})
	}
	if ran == 0 {
		t.Fatal("executed 0 spec scenarios")
	}
}
