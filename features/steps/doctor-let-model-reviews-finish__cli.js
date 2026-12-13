const { Given, When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const prefix = 'doctor-let-model-reviews-finish';
const timeout = { timeout: -1 };
const baseline = '2fb9f2eda21fd2041f2a708995e18e8be7f364c9';
let binary;

function tmpDir(label) {
  return fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), `dlmrf-${label}-`)));
}

function pinnedVersion() {
  const dir = spawnSync('go', ['list', '-m', '-f', '{{.Dir}}', 'github.com/KogenAI/kogen-executor'], { encoding: 'utf8' });
  if (dir.status === 0) {
    try {
      const source = fs.readFileSync(path.join(dir.stdout.trim(), 'executor', 'claudecode', 'runtime.go'), 'utf8');
      const match = /const Version = "([^"]+)"/.exec(source);
      if (match) return match[1];
    } catch (err) {
      return '2.1.318';
    }
  }
  return '2.1.318';
}

const fakeClaude = String.raw`#!__NODE__
const fs = require('fs');
const path = require('path');
const a = process.argv.slice(2);
const out = (o) => process.stdout.write(JSON.stringify(o) + '\n');
if (a[0] === '--version') { console.log('__VERSION__ (Claude Code)'); process.exit(0); }
if (a[0] === 'auth') { console.log(JSON.stringify({ loggedIn: true, authMethod: 'claude.ai', apiProvider: 'firstParty', subscriptionType: 'max' })); process.exit(0); }
const sid = a[a.indexOf('--session-id') + 1];
const prompt = fs.readFileSync(0, 'utf8');
const config = JSON.parse(fs.readFileSync(path.join(__dirname, 'config.json'), 'utf8'));
const dir = path.join(__dirname, 'runs');
fs.mkdirSync(dir, { recursive: true });
const stamp = process.hrtime.bigint().toString() + '-' + process.pid;
fs.writeFileSync(path.join(dir, stamp + '.argv.json'), JSON.stringify(a));
if (config.startedFile) fs.writeFileSync(config.startedFile, String(process.pid));
out({ type: 'system', subtype: 'init', cwd: process.cwd(), session_id: sid, mcp_servers: [], model: 'claude-sonnet-5-5', permissionMode: 'acceptEdits', apiKeySource: 'none', claude_code_version: '__VERSION__', uuid: '00000000-0000-4000-8000-000000000001' });
setTimeout(() => {
  if (config.mode === 'exit') process.exit(config.code);
  let structured;
  if (config.mode === 'invalid') structured = { violations: 'not an array of strings' };
  else structured = { violations: prompt.includes('CANON-RULE-ONE') ? config.canon : config.principles };
  out({ type: 'result', subtype: 'success', is_error: false, num_turns: 1, session_id: sid, result: 'done', terminal_reason: 'completed', stop_reason: 'end_turn', permission_denials: [], structured_output: structured });
}, config.pauseMs);
`;

const fakeCanon = String.raw`#!__NODE__
const a = process.argv.slice(2);
if (a[0] === 'rules') console.log('CANON-RULE-ONE: keep marker files out of the repository');
else if (a[0] === 'check') console.log('findings: 0');
`;

function installNodeScript(file, template, extra) {
  let text = template.replaceAll('__NODE__', process.execPath);
  for (const [key, value] of Object.entries(extra || {})) text = text.replaceAll(key, value);
  fs.writeFileSync(file, text);
  fs.chmodSync(file, 0o755);
}

function installClaude(world, config) {
  const dir = path.join(world.home, '.kogen', 'claude-code', pinnedVersion());
  fs.mkdirSync(dir, { recursive: true });
  installNodeScript(path.join(dir, 'claude'), fakeClaude, { __VERSION__: path.basename(dir) });
  world.started = path.join(world.root, 'started');
  fs.writeFileSync(path.join(dir, 'config.json'), JSON.stringify({ startedFile: world.started, ...config }));
  world.claudeDir = dir;
}

function section(world, heading) {
  const found = world.result.stdout.split(/^## /m).find((part) => part.startsWith(heading + '\n'));
  assert.ok(found, `report has no "${heading}" section:\n${world.result.stdout}\n${world.result.stderr}`);
  return found;
}

function runs(world) {
  const dir = path.join(world.claudeDir, 'runs');
  if (!fs.existsSync(dir)) return [];
  return fs.readdirSync(dir).filter((f) => f.endsWith('.argv.json')).sort().map((f) => JSON.parse(fs.readFileSync(path.join(dir, f), 'utf8')));
}

Given(`${prefix}: the kogen-doctor binary is built`, timeout, function () {
  if (!binary) {
    binary = path.join(tmpDir('bin'), 'kogen-doctor');
    const result = spawnSync('go', ['build', '-o', binary, '.'], { encoding: 'utf8' });
    assert.equal(result.status, 0, `go build: ${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  }
});

Given(`${prefix}: a repository with a README, a feature file, a source file and a review role served by Claude Code`, timeout, function () {
  this.root = tmpDir('world');
  this.repo = path.join(this.root, 'repo');
  this.home = path.join(this.root, 'home');
  this.bin = path.join(this.root, 'bin');
  fs.mkdirSync(path.join(this.repo, '.kogen'), { recursive: true });
  fs.mkdirSync(this.home, { recursive: true });
  fs.mkdirSync(this.bin, { recursive: true });
  fs.writeFileSync(path.join(this.repo, '.kogen', 'project.yaml'), "commands:\n  checks:\n    - name: ok\n      run: 'true'\n");
  fs.writeFileSync(path.join(this.repo, '.kogen', 'models.yaml'), 'models:\n  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n');
  fs.writeFileSync(path.join(this.repo, 'README.md'), '# Fixture\n\nRoom principles: no hard limits on time.\n');
  fs.writeFileSync(path.join(this.repo, 'marker.txt'), 'SOURCE-MARKER-9\n');
  fs.writeFileSync(path.join(this.repo, 'f.feature'), 'Feature: F\n  Scenario: SLOW-SCENARIO\n    Given a step\n');
});

Given(`${prefix}: a fake kogen-canon on the PATH`, timeout, function () {
  installNodeScript(path.join(this.bin, 'kogen-canon'), fakeCanon);
});

Given(`${prefix}: a fake Claude Code that pauses {int} seconds and then answers the principles review with {string} and the canon review with {string}`, timeout, function (seconds, principles, canon) {
  installClaude(this, { mode: 'answer', pauseMs: seconds * 1000, principles: [principles], canon: [canon] });
});

Given(`${prefix}: a fake Claude Code that pauses {int} seconds and then exits with code {int}`, timeout, function (seconds, code) {
  installClaude(this, { mode: 'exit', pauseMs: seconds * 1000, code });
});

Given(`${prefix}: a fake Claude Code that pauses {int} seconds and then returns an invalid structured response`, timeout, function (seconds) {
  installClaude(this, { mode: 'invalid', pauseMs: seconds * 1000 });
});

Given(`${prefix}: a fake Claude Code that never answers`, timeout, function () {
  installClaude(this, { mode: 'answer', pauseMs: 120000, principles: [], canon: [] });
});

When(`${prefix}: I run kogen-doctor on the repository`, timeout, function () {
  const env = { ...process.env, HOME: this.home, PATH: `${this.bin}:${process.env.PATH}`, KOGEN_CLAUDE_CODE_URL: 'http://127.0.0.1:9' };
  delete env.OPENAI_API_KEY;
  const start = Date.now();
  this.result = spawnSync(binary, [this.repo], { encoding: 'utf8', env });
  this.elapsedMs = Date.now() - start;
  assert.equal(this.result.error, undefined, `kogen-doctor did not run: ${this.result.error}`);
  assert.notEqual(this.result.status, null, 'kogen-doctor was terminated by a signal');
});

Then(`${prefix}: the Room principles review section lists {string}`, timeout, function (line) {
  const text = section(this, 'Room principles review');
  assert.ok(text.split('\n').some((l) => l.trim() === `- ${line}`), `principles section does not list ${line}:\n${text}\n${this.result.stderr}`);
});

Then(`${prefix}: the Canon review section lists {string}`, timeout, function (line) {
  const text = section(this, 'Canon review');
  assert.ok(text.split('\n').some((l) => l.trim() === `- ${line}`), `canon section does not list ${line}:\n${text}\n${this.result.stderr}`);
});

Then(`${prefix}: the run took at least {int} seconds`, timeout, function (seconds) {
  assert.ok(this.elapsedMs >= seconds * 1000, `the run took ${this.elapsedMs} ms\n${this.result.stdout}\n${this.result.stderr}`);
});

Then(`${prefix}: Claude Code ran {int} times with model {string} and effort {string}`, timeout, function (count, model, effort) {
  const all = runs(this);
  assert.equal(all.length, count, `Claude Code runs: ${all.length}\n${this.result.stdout}\n${this.result.stderr}`);
  for (const argv of all) {
    assert.equal(argv[argv.indexOf('--model') + 1], model, `argv ${JSON.stringify(argv)}`);
    assert.equal(argv[argv.indexOf('--effort') + 1], effort, `argv ${JSON.stringify(argv)}`);
  }
});

Then(`${prefix}: the Room principles review section says the review failed and does not report a clean review`, timeout, function () {
  const text = section(this, 'Room principles review');
  assert.ok(text.includes('Review failed; no judgment was made:'), `principles section does not report the failure:\n${text}`);
  assert.ok(!text.includes('reported no scenario'), `principles section presents the failed review as clean:\n${text}`);
});

Then(`${prefix}: the Canon review section says the review failed and does not report a clean review`, timeout, function () {
  const text = section(this, 'Canon review');
  assert.ok(text.includes('Review failed; no judgment was made:'), `canon section does not report the failure:\n${text}`);
  assert.ok(!text.includes('reported no canon violations'), `canon section presents the failed review as clean:\n${text}`);
});

Then(`${prefix}: model_review.go contains no elapsed-time deadline`, timeout, function () {
  const source = fs.readFileSync(path.join(process.cwd(), 'model_review.go'), 'utf8');
  const hits = source.match(/"time"|\btime\.|Deadline|Timeout|Timer|Ticker|WaitDelay|AfterFunc/g);
  assert.equal(hits, null, `model_review.go still has an elapsed-time construct: ${hits}`);
});

const cancelTest = String.raw`package main

import (
	"context"
	"os"
	"reflect"
	"testing"
	"time"
)

func TestScratchCancelModelReview(t *testing.T) {
	t.Setenv("HOME", os.Getenv("SCRATCH_HOME"))
	t.Setenv("TMPDIR", os.Getenv("SCRATCH_TMP"))
	t.Setenv("KOGEN_CLAUDE_CODE_URL", "http://127.0.0.1:9")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fn := reflect.ValueOf(modelReview)
	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	args := make([]reflect.Value, fn.Type().NumIn())
	hasContext := false
	repoSet := false
	for i := range args {
		switch {
		case fn.Type().In(i) == ctxType:
			args[i] = reflect.ValueOf(ctx)
			hasContext = true
		case fn.Type().In(i).Kind() == reflect.String && !repoSet:
			args[i] = reflect.ValueOf(os.Getenv("SCRATCH_REPO"))
			repoSet = true
		case fn.Type().In(i).Kind() == reflect.String:
			args[i] = reflect.ValueOf("x")
		default:
			t.Fatalf("unsupported modelReview parameter type %s", fn.Type().In(i))
		}
	}
	if !hasContext {
		t.Fatal("modelReview takes no context.Context parameter")
	}
	done := make(chan error, 1)
	go func() {
		out := fn.Call(args)
		err, _ := out[len(out)-1].Interface().(error)
		done <- err
	}()
	started := os.Getenv("SCRATCH_STARTED")
	limit := time.Now().Add(60 * time.Second)
	for {
		if _, err := os.Stat(started); err == nil {
			break
		}
		if time.Now().After(limit) {
			t.Fatal("the review session never started")
		}
		time.Sleep(50 * time.Millisecond)
	}
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("modelReview returned no error after its context was cancelled")
		}
	case <-time.After(25 * time.Second):
		t.Fatal("modelReview did not return within 25 seconds of its context being cancelled")
	}
}
`;

Given(`${prefix}: a scratch copy of the sources with a test that cancels an in-flight model review`, timeout, function () {
  this.scratch = tmpDir('copy');
  this.scratchTmp = tmpDir('tmp');
  for (const name of fs.readdirSync(process.cwd())) {
    if ((name.endsWith('.go') && !name.endsWith('_test.go')) || name === 'go.mod' || name === 'go.sum') {
      fs.copyFileSync(path.join(process.cwd(), name), path.join(this.scratch, name));
    }
  }
  fs.writeFileSync(path.join(this.scratch, 'zz_scratch_cancel_test.go'), cancelTest);
});

When(`${prefix}: I run that test`, timeout, function () {
  const env = { ...process.env, SCRATCH_HOME: this.home, SCRATCH_TMP: this.scratchTmp, SCRATCH_REPO: this.repo, SCRATCH_STARTED: this.started };
  this.goTest = spawnSync('go', ['test', '-count=1', '-run', '^TestScratchCancelModelReview$', '.'], { cwd: this.scratch, encoding: 'utf8', env });
  assert.equal(this.goTest.error, undefined, `go test did not run: ${this.goTest.error}`);
});

Then(`${prefix}: the test passes`, timeout, function () {
  assert.equal(this.goTest.status, 0, `go test failed:\n${this.goTest.stdout}\n${this.goTest.stderr}`);
});

Then(`${prefix}: the fake Claude Code process is no longer running`, timeout, function () {
  const pid = Number(fs.readFileSync(this.started, 'utf8'));
  const limit = Date.now() + 15000;
  let alive = true;
  while (alive && Date.now() < limit) {
    try {
      process.kill(pid, 0);
      spawnSync('sleep', ['0.2']);
    } catch (err) {
      alive = false;
    }
  }
  assert.equal(alive, false, `the fake Claude Code process ${pid} is still running 15 seconds after cancellation`);
});

Then(`${prefix}: no doctor-review temporary directory remains`, timeout, function () {
  const left = fs.readdirSync(this.scratchTmp).filter((n) => n.startsWith('doctor-review-'));
  assert.deepEqual(left, [], `temporary directories left in ${this.scratchTmp}: ${left}`);
});

Then(`${prefix}: the existing review tests pass`, timeout, function () {
  const names = '^(TestReviewRoleLocalOverride|TestExecutorReviewResults|TestMissingRoleWhenReviewsCannotRun|TestNativeReviewRoleDoesNotStartClaude)$';
  const r = spawnSync('go', ['test', '-count=1', '-v', '-run', names, '.'], { cwd: process.cwd(), encoding: 'utf8' });
  assert.equal(r.status, 0, `go test -run ${names} failed:\n${r.stdout}\n${r.stderr}`);
  for (const name of ['TestReviewRoleLocalOverride', 'TestExecutorReviewResults', 'TestMissingRoleWhenReviewsCannotRun', 'TestNativeReviewRoleDoesNotStartClaude']) {
    assert.ok(r.stdout.includes(`--- PASS: ${name} `), `${name} did not run and pass:\n${r.stdout}`);
  }
});

Then(`${prefix}: the existing unit test files are unchanged from the baseline commit`, timeout, function () {
  const files = fs.readdirSync(process.cwd()).filter((n) => n.endsWith('_test.go') && spawnSync('git', ['cat-file', '-e', `${baseline}:${n}`], { cwd: process.cwd() }).status === 0);
  assert.ok(files.includes('model_review_test.go') && files.includes('review_test.go'), `baseline test files not found: ${files}`);
  const r = spawnSync('git', ['diff', '--exit-code', '--stat', baseline, '--', ...files], { cwd: process.cwd(), encoding: 'utf8' });
  assert.equal(r.status, 0, `existing test files changed:\n${r.stdout}\n${r.stderr}`);
});
