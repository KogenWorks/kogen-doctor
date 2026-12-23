'use strict';
const { Given, When, Then, setDefaultTimeout } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

setDefaultTimeout(110000);
let binary;
const prefix = 'doctor-symlinked-root-review-parity';

function pinnedVersion() {
  const dir = spawnSync('go', ['list', '-m', '-f', '{{.Dir}}', 'github.com/KogenAI/kogen-executor'], { encoding: 'utf8', timeout: 60000 });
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
const answers = JSON.parse(fs.readFileSync(path.join(__dirname, 'answers.json'), 'utf8'));
const lines = prompt.includes('CANON-RULE-ONE') ? answers.canon : answers.principles;
const at = a.indexOf('--json-schema');
if (at < 0) { console.error('fake claude: no --json-schema given'); process.exit(2); }
const schema = JSON.parse(a[at + 1]);
const structured = {};
for (const [key, prop] of Object.entries(schema.properties || {})) {
  if (prop.type === 'array' && prop.items && prop.items.type === 'string') structured[key] = lines;
  else if (prop.type === 'string') structured[key] = lines.join('\n');
}
out({ type: 'system', subtype: 'init', cwd: process.cwd(), session_id: sid, mcp_servers: [], model: 'claude-sonnet-5-5', permissionMode: 'acceptEdits', apiKeySource: 'none', claude_code_version: '__VERSION__', uuid: '00000000-0000-4000-8000-000000000001' });
out({ type: 'result', subtype: 'success', is_error: false, num_turns: 1, session_id: sid, result: 'done', terminal_reason: 'completed', stop_reason: 'end_turn', permission_denials: [], structured_output: structured });
`;

const fakeCanon = String.raw`#!__NODE__
const a = process.argv.slice(2);
if (a[0] === 'rules') console.log('CANON-RULE-ONE: keep marker files out of the repository');
else if (a[0] === 'check') console.log('findings: 0');
`;

function put(dir, name, text) {
  const file = path.join(dir, name);
  fs.mkdirSync(path.dirname(file), { recursive: true });
  fs.writeFileSync(file, text);
}

function makeRepository(extra) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-symlink-'));
  const physical = path.join(root, 'physical');
  const link = path.join(root, 'link');
  const outside = path.join(root, 'outside');
  put(physical, '.kogen/project.yaml', "commands:\n  checks:\n    - name: ok\n      run: 'true'\n");
  put(physical, '.kogen/models.yaml', 'models:\n  shape: {executor: claude-code, model: claude-sonnet-5-5, effort: high}\n  build: {executor: claude-code, model: claude-sonnet-5-5, effort: high}\n  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n');
  put(physical, '.kogen/local/settings.yaml', 'token: PRIVATE-SETTINGS-TOKEN\n');
  put(physical, 'README.md', '# Fixture\n\n## Principles\n\nREADME-MARKER, no hard limits on time.\n');
  put(physical, 'x.feature', 'Feature: X\n  Scenario: X-MARKER\n    Given a step\n');
  put(physical, 'pkg/y.feature', 'Feature: Y\n  Scenario: Y-MARKER\n    Given a step\n');
  put(physical, 'other/z.feature', 'Feature: Z\n  Scenario: Z-MARKER\n    Given a step\n');
  put(physical, 'a.go', 'package main // A-MARKER\n');
  put(physical, 'pkg/b.go', 'package pkg // B-MARKER\n');
  put(physical, 'other/c.go', 'package other // C-MARKER\n');
  for (let i = 1; i <= extra; i++) {
    put(physical, `bulk/f_${i}.go`, `package bulk // BULK-SOURCE-${i}\n`);
    put(physical, `bulk/f_${i}.feature`, `Feature: Bulk ${i}\n  Scenario: BULK-FEATURE-${i}\n    Given a step\n`);
  }
  put(outside, 'x.go', 'package outside // OUTSIDE-TOKEN\n');
  put(outside, 'outside.feature', 'Feature: Outside\n  Scenario: OUTSIDE-TOKEN\n    Given a step\n');
  fs.symlinkSync(outside, path.join(physical, 'escape'));
  fs.symlinkSync(physical, link);
  return { root, physical, link, extra, runs: [] };
}

function builtBinary() {
  if (!binary) {
    binary = path.join(fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-symlink-bin-')), 'kogen-doctor');
    const result = spawnSync('go', ['build', '-o', binary, '.'], { encoding: 'utf8', timeout: 100000 });
    assert.equal(result.status, 0, `go build: ${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  }
  return binary;
}

function runDoctor(world, repo, rootKind, paths, spelling) {
  const home = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-symlink-home-'));
  const bin = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-symlink-path-'));
  const claudeDir = path.join(home, '.kogen', 'claude-code', pinnedVersion());
  put(claudeDir, 'claude', fakeClaude.replaceAll('__NODE__', process.execPath).replaceAll('__VERSION__', path.basename(claudeDir)));
  fs.chmodSync(path.join(claudeDir, 'claude'), 0o755);
  put(claudeDir, 'answers.json', JSON.stringify(world.answers || { principles: [], canon: [] }));
  put(bin, 'kogen-canon', fakeCanon.replaceAll('__NODE__', process.execPath));
  fs.chmodSync(path.join(bin, 'kogen-canon'), 0o755);
  const start = rootKind === 'symlink' ? repo.link : repo.physical;
  const base = spelling === 'symlink' ? repo.link : spelling === 'physical' ? repo.physical : null;
  const args = [start, ...paths.split(/\s+/).filter(Boolean).map(name => (base ? path.join(base, name) : name))];
  const env = { ...process.env, HOME: home, PATH: `${bin}:${process.env.PATH}`, KOGEN_CLAUDE_CODE_URL: 'http://127.0.0.1:9' };
  delete env.OPENAI_API_KEY;
  const result = spawnSync(builtBinary(), args, { encoding: 'utf8', timeout: 100000, env, cwd: repo.root });
  assert.equal(result.error, undefined, `doctor did not run: ${result.error}`);
  const promptDir = path.join(claudeDir, 'prompts');
  const prompts = fs.existsSync(promptDir) ? fs.readdirSync(promptDir).sort().map(f => fs.readFileSync(path.join(promptDir, f), 'utf8')) : [];
  repo.runs.push({ args, status: result.status, stdout: result.stdout, stderr: result.stderr, prompts });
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

Given(`${prefix}: a repository whose root is reached through a symlink and also through its physical path`, function () {
  this.repos = [makeRepository(0)];
});

Given(`${prefix}: repositories with {int} and {int} feature files and source files under {string}, each reached through a symlink at its root`, function (first, second, folder) {
  assert.equal(folder, 'bulk');
  this.repos = [makeRepository(first), makeRepository(second)];
});

Given(`${prefix}: a fake Claude Code that answers the principles review with {string} and the canon review with {string}`, function (principles, canon) {
  this.answers = { principles: [principles], canon: [canon] };
});

Given(`${prefix}: a fake Claude Code that reports no violations`, function () {
  this.answers = { principles: [], canon: [] };
});

When(`${prefix}: I run doctor on the physical root with the paths {string}`, function (paths) {
  runDoctor(this, this.repos[0], 'physical', paths, null);
});

When(`${prefix}: I run doctor on the symlink with the paths {string}`, function (paths) {
  runDoctor(this, this.repos[0], 'symlink', paths, null);
});

When(`${prefix}: I run doctor on the symlink with the paths {string} written under the symlink`, function (paths) {
  runDoctor(this, this.repos[0], 'symlink', paths, 'symlink');
});

When(`${prefix}: I run doctor on the symlink with the paths {string} written under the physical root`, function (paths) {
  runDoctor(this, this.repos[0], 'symlink', paths, 'physical');
});

When(`${prefix}: I run doctor on the symlink of each repository with no paths`, function () {
  for (const repo of this.repos) runDoctor(this, repo, 'symlink', '', null);
});

Then(`${prefix}: {string} exited with code {int}`, function (subject, code) {
  for (const run of runsOf(this, subject)) assert.equal(run.status, code, describe(run));
});

Then(`${prefix}: {string} named {string} on standard error`, function (subject, name) {
  for (const run of runsOf(this, subject)) assert.ok(run.stderr.includes(name), `stderr does not name ${name}\n${describe(run)}`);
});

Then(`${prefix}: {string} made no Claude Code request`, function (subject) {
  for (const run of runsOf(this, subject)) assert.equal(run.prompts.length, 0, describe(run));
});

Then(`${prefix}: {string} reviewed exactly these feature files once each: {string}`, function (subject, names) {
  for (const run of runsOf(this, subject)) assert.deepEqual(headers(run, 'feature'), list(names), describe(run));
});

Then(`${prefix}: {string} reviewed exactly these source files once each: {string}`, function (subject, names) {
  for (const run of runsOf(this, subject)) assert.deepEqual(headers(run, 'source'), list(names), describe(run));
});

Then(`${prefix}: {string} sent nothing containing {string}`, function (subject, text) {
  for (const run of runsOf(this, subject)) {
    assert.ok(run.prompts.length > 0, `no review was sent\n${describe(run)}`);
    for (const prompt of run.prompts) assert.ok(!prompt.includes(text), `a prompt contains ${text}\n${describe(run)}`);
  }
});

Then(`${prefix}: the report of {string} shows the check {string} with exit code 0 and lists {string} and {string}`, function (subject, name, principles, canon) {
  for (const run of runsOf(this, subject)) {
    const section = run.stdout.split(/^## /m).find(part => part.startsWith(`${name}\n`));
    assert.ok(section && /Exit code: 0\n/.test(section), `check ${name} not reported as passing\n${describe(run)}`);
    const lines = run.stdout.split('\n').map(line => line.trim());
    assert.ok(lines.includes(`- ${principles}`), `report does not list ${principles}\n${describe(run)}`);
    assert.ok(lines.includes(`- ${canon}`), `report does not list ${canon}\n${describe(run)}`);
  }
});

Then(`${prefix}: each run used at most {int} Claude Code requests and reviewed every file under {string}`, function (limit, folder) {
  for (const repo of this.repos) {
    for (const run of repo.runs) {
      assert.ok(run.prompts.length <= limit, `${repo.extra} files used ${run.prompts.length} Claude Code requests, bound ${limit}\n${describe(run)}`);
      for (let i = 1; i <= repo.extra; i++) {
        assert.ok(headers(run, 'source').includes(`${folder}/f_${i}.go`), `${repo.extra} files: source ${i} not reviewed\n${describe(run)}`);
        assert.ok(headers(run, 'feature').includes(`${folder}/f_${i}.feature`), `${repo.extra} files: feature ${i} not reviewed\n${describe(run)}`);
      }
    }
  }
});
