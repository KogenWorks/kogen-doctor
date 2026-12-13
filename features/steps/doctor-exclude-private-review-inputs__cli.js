'use strict';
const { Given, When, Then, setDefaultTimeout } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

setDefaultTimeout(-1);
const prefix = 'doctor-exclude-private-review-inputs';
let binary;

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
const dir = path.join(__dirname, 'prompts');
fs.mkdirSync(dir, { recursive: true });
fs.writeFileSync(path.join(dir, process.hrtime.bigint().toString() + '-' + process.pid + '.txt'), prompt);
const at = a.indexOf('--json-schema');
if (at < 0) { console.error('fake claude: no --json-schema given'); process.exit(2); }
const schema = JSON.parse(a[at + 1]);
const structured = {};
for (const [key, prop] of Object.entries(schema.properties || {})) {
  if (prop.type === 'array') structured[key] = [];
}
out({ type: 'system', subtype: 'init', cwd: process.cwd(), session_id: sid, mcp_servers: [], model: 'claude-sonnet-5-5', permissionMode: 'acceptEdits', apiKeySource: 'none', claude_code_version: '__VERSION__', uuid: '00000000-0000-4000-8000-000000000001' });
out({ type: 'result', subtype: 'success', is_error: false, num_turns: 1, session_id: sid, result: 'done', terminal_reason: 'completed', stop_reason: 'end_turn', permission_denials: [], structured_output: structured });
`;

const fakeCanon = String.raw`#!__NODE__
const a = process.argv.slice(2);
if (a[0] === 'rules') console.log('CANON-RULE-ONE: keep private files out of the repository');
else if (a[0] === 'check') console.log('findings: 0');
`;

function put(dir, name, text) {
  const file = path.join(dir, name);
  fs.mkdirSync(path.dirname(file), { recursive: true });
  fs.writeFileSync(file, text);
}

function gitEnv(home) {
  return { ...process.env, HOME: home, GIT_CONFIG_NOSYSTEM: '1' };
}

function baseFiles(dir) {
  put(dir, '.kogen/project.yaml', "commands:\n  checks:\n    - name: ok\n      run: 'true'\n");
  put(dir, '.kogen/models.yaml', 'models:\n  shape: {executor: claude-code, model: claude-sonnet-5-5, effort: high}\n  build: {executor: claude-code, model: claude-sonnet-5-5, effort: high}\n  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n');
  put(dir, '.kogen/local/models.yaml', 'models:\n  review: {executor: claude-code, model: claude-sonnet-5-5, effort: high}\n# LOCAL-MODELS-MARKER\n');
  put(dir, '.kogen/local/deep/settings.yaml', 'token: LOCAL-NESTED-MARKER\n');
  put(dir, 'README.md', '# Fixture\n\nRoom principles: README-MARKER, no hard limits on time.\n');
  put(dir, 'x.feature', 'Feature: X\n  Scenario: LEGIT-FEATURE-MARKER\n    Given a step\n');
  put(dir, 'pkg/y.feature', 'Feature: Y\n  Scenario: Y-MARKER\n    Given a step\n');
  put(dir, 'a.go', 'package main // LEGIT-SOURCE-MARKER\n');
  put(dir, 'pkg/b.go', 'package pkg // B-MARKER\n');
}

function gitCheckout() {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-private-git-'));
  const home = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-private-gith-'));
  baseFiles(root);
  put(root, '.gitignore', '.env\nsecrets/\n.kogen/local/\n');
  put(root, '.env', 'API_KEY=ENV-SECRET-MARKER\n');
  put(root, 'secrets/key.go', 'package secrets // IGNORED-DIR-MARKER\n');
  put(root, 'secrets/private.feature', 'Feature: Private\n  Scenario: IGNORED-FEATURE-MARKER\n    Given a step\n');
  put(root, 'pkg/inner/.gitignore', 'token.*\n');
  put(root, 'pkg/inner/legit.go', 'package inner // INNER-LEGIT-MARKER\n');
  put(root, 'pkg/inner/token.go', 'package inner // NESTED-IGNORED-MARKER\n');
  put(root, 'pkg/inner/token.feature', 'Feature: Token\n  Scenario: NESTED-IGNORED-FEATURE-MARKER\n    Given a step\n');
  const init = spawnSync('git', ['init', '-q'], { cwd: root, encoding: 'utf8', env: gitEnv(home) });
  assert.equal(init.status, 0, `git init: ${init.stderr}`);
  const add = spawnSync('git', ['add', 'a.go', 'x.feature', '.gitignore'], { cwd: root, encoding: 'utf8', env: gitEnv(home) });
  assert.equal(add.status, 0, `git add: ${add.stderr}`);
  return { root, runs: [] };
}

function plainCheckout() {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-private-plain-'));
  baseFiles(root);
  return { root, runs: [] };
}

function builtBinary() {
  if (!binary) {
    binary = path.join(fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-private-bin-')), 'kogen-doctor');
    const result = spawnSync('go', ['build', '-o', binary, '.'], { encoding: 'utf8' });
    assert.equal(result.status, 0, `go build: ${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  }
  return binary;
}

function runDoctor(repo, paths, absolute) {
  const home = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-private-home-'));
  const bin = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-private-path-'));
  const claudeDir = path.join(home, '.kogen', 'claude-code', pinnedVersion());
  put(claudeDir, 'claude', fakeClaude.replaceAll('__NODE__', process.execPath).replaceAll('__VERSION__', path.basename(claudeDir)));
  fs.chmodSync(path.join(claudeDir, 'claude'), 0o755);
  put(bin, 'kogen-canon', fakeCanon.replaceAll('__NODE__', process.execPath));
  fs.chmodSync(path.join(bin, 'kogen-canon'), 0o755);
  const names = paths.split(/\s+/).filter(Boolean).map(name => (absolute ? path.join(fs.realpathSync(repo.root), name) : name));
  const env = { ...gitEnv(home), PATH: `${bin}:${process.env.PATH}`, KOGEN_CLAUDE_CODE_URL: 'http://127.0.0.1:9' };
  delete env.OPENAI_API_KEY;
  const result = spawnSync(builtBinary(), [repo.root, ...names], { encoding: 'utf8', env, cwd: os.tmpdir() });
  assert.equal(result.error, undefined, `doctor did not run: ${result.error}`);
  const promptDir = path.join(claudeDir, 'prompts');
  const prompts = fs.existsSync(promptDir) ? fs.readdirSync(promptDir).sort().map(f => fs.readFileSync(path.join(promptDir, f), 'utf8')) : [];
  repo.runs.push({ args: [repo.root, ...names], status: result.status, stdout: result.stdout, stderr: result.stderr, prompts });
}

function runsOf(world, subject) {
  const runs = world.repos.flatMap(repo => repo.runs);
  assert.ok(runs.length > 0, 'doctor was never run');
  if (subject === 'every run') return runs;
  const match = /^run (\d+)$/.exec(subject);
  assert.ok(match, `unknown subject ${subject}`);
  const run = runs[Number(match[1]) - 1];
  assert.ok(run, `there is no ${subject}`);
  return [run];
}

function headers(run, kind) {
  const expression = kind === 'feature' ? /^Feature file (.+):$/ : /^File (.+):$/;
  return run.prompts.flatMap(prompt => prompt.split('\n').map(line => expression.exec(line)).filter(Boolean).map(match => match[1])).sort();
}

function describe(run) {
  return `args ${JSON.stringify(run.args)}, exit ${run.status}\n${run.stdout}\n${run.stderr}\nprompts: ${run.prompts.length}`;
}

function list(text) {
  return text.split(',').map(x => x.trim()).filter(Boolean).sort();
}

Given(`${prefix}: the doctor is built`, function () {
  builtBinary();
});

Given(`${prefix}: a recording Claude Code and a Canon double that need no network and no credentials`, function () {
  assert.ok(fakeClaude.length > 0 && fakeCanon.length > 0);
});

Given(`${prefix}: a Git checkout with legitimate sources and features, ignored local files at the top and nested, and private settings, each carrying a synthetic marker`, function () {
  this.repos = [gitCheckout()];
});

Given(`${prefix}: a checkout without Git metadata with legitimate sources and features and private settings carrying synthetic markers`, function () {
  this.repos = [plainCheckout()];
});

When(`${prefix}: I run doctor with the paths {string}`, function (paths) {
  runDoctor(this.repos[0], paths, false);
});

When(`${prefix}: I run doctor with the absolute paths {string}`, function (paths) {
  runDoctor(this.repos[0], paths, true);
});

Then(`${prefix}: {string} exited with code {int}`, function (subject, code) {
  for (const run of runsOf(this, subject)) assert.equal(run.status, code, describe(run));
});

Then(`${prefix}: {string} reviewed exactly these feature files once each: {string}`, function (subject, names) {
  for (const run of runsOf(this, subject)) assert.deepEqual(headers(run, 'feature'), list(names), describe(run));
});

Then(`${prefix}: {string} reviewed exactly these source files once each: {string}`, function (subject, names) {
  for (const run of runsOf(this, subject)) assert.deepEqual(headers(run, 'source'), list(names), describe(run));
});

Then(`${prefix}: {string} sent a request containing each of {string}`, function (subject, markers) {
  for (const run of runsOf(this, subject)) {
    for (const marker of list(markers)) {
      assert.ok(run.prompts.some(prompt => prompt.includes(marker)), `no request contains ${marker}\n${describe(run)}`);
    }
  }
});

Then(`${prefix}: {string} sent no request containing any of {string}`, function (subject, markers) {
  for (const run of runsOf(this, subject)) {
    assert.ok(run.prompts.length > 0, `no review request was recorded\n${describe(run)}`);
    for (const marker of list(markers)) {
      for (const prompt of run.prompts) assert.ok(!prompt.includes(marker), `a request contains ${marker}\n${describe(run)}`);
    }
  }
});
