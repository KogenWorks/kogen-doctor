'use strict';
const { Given, When, Then, After, AfterAll } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const prefix = 'scenario-review-uses-project-rules: ';
const slow = { timeout: 110000 };
const noRules = 'Not run: README.md has no section on principles or rules';
let buildDir;
let binary;
let claudeVersion;

// The review program records what it receives and answers with the violations of the fixture.
const reviewProgram = String.raw`#!__NODE__
const fs = require('fs');
const path = require('path');
const args = process.argv.slice(2);
if (args[0] === '--version') { console.log('__VERSION__ (Claude Code)'); process.exit(0); }
if (args[0] === 'auth') { console.log(JSON.stringify({ loggedIn: true, authMethod: 'claude.ai', apiProvider: 'firstParty', subscriptionType: 'max' })); process.exit(0); }
const input = args.join('\n') + '\n' + fs.readFileSync(0, 'utf8');
fs.appendFileSync(path.join(__dirname, 'inputs.jsonl'), JSON.stringify(input) + '\n');
const violations = JSON.parse(fs.readFileSync(path.join(__dirname, 'violations.json'), 'utf8'));
const session = args[args.indexOf('--session-id') + 1];
const out = (event) => process.stdout.write(JSON.stringify(event) + '\n');
out({ type: 'system', subtype: 'init', cwd: process.cwd(), session_id: session, mcp_servers: [], model: 'claude-haiku-5-5', permissionMode: 'acceptEdits', apiKeySource: 'none', claude_code_version: '__VERSION__', uuid: '00000000-0000-4000-8000-000000000001' });
out({ type: 'result', subtype: 'success', is_error: false, num_turns: 1, session_id: session, result: 'done', terminal_reason: 'completed', stop_reason: 'end_turn', permission_denials: [], structured_output: { violations } });
`;

function put(dir, name, text, mode = 0o644) {
  const file = path.join(dir, name);
  fs.mkdirSync(path.dirname(file), { recursive: true });
  fs.writeFileSync(file, text, { mode });
}

function go(args) {
  const result = spawnSync('go', args, { encoding: 'utf8', timeout: 100000 });
  assert.equal(result.status, 0, `go ${args.join(' ')}: ${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  return result.stdout.trim();
}

function describe(world) {
  return `exit ${world.result.status}\n${world.result.stdout}\n${world.result.stderr}`;
}

function inputs(world) {
  const file = path.join(world.program, 'inputs.jsonl');
  return fs.existsSync(file) ? fs.readFileSync(file, 'utf8').trim().split('\n').map((line) => JSON.parse(line)) : [];
}

function onlyInput(world) {
  const all = inputs(world);
  assert.equal(all.length, 1, `got ${all.length} recorded inputs, want 1\n${describe(world)}`);
  return all[0];
}

function section(world) {
  const found = world.result.stdout.split(/^## /m).find((part) => part.startsWith('Scenario review\n'));
  assert.ok(found, `the report has no Scenario review section:\n${describe(world)}`);
  return found;
}

Given(`${prefix}Doctor is built`, slow, function () {
  if (!binary) {
    buildDir = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-rules-bin-'));
    const file = path.join(buildDir, 'kogen-doctor');
    go(['build', '-o', file, '.']);
    const executor = go(['list', '-m', '-f', '{{.Dir}}', 'github.com/KogenAI/kogen-executor']);
    const source = fs.readFileSync(path.join(executor, 'executor', 'claudecode', 'runtime.go'), 'utf8');
    claudeVersion = /const Version = "([^"]+)"/.exec(source)[1];
    binary = file;
  }
});

Given(`${prefix}a repository with a passing check and a review role`, function () {
  this.root = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-rules-')));
  this.repo = path.join(this.root, 'shop');
  this.bin = path.join(this.root, 'bin');
  this.home = path.join(this.root, 'home');
  this.program = path.join(this.home, '.kogen', 'claude-code', claudeVersion);
  this.violations = [];
  put(this.repo, '.kogen/project.yaml', "commands:\n  checks:\n    - name: ok\n      run: 'true'\n");
  put(this.repo, '.kogen/models.yaml', 'models:\n  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n');
  put(this.program, 'claude', reviewProgram.replaceAll('__NODE__', process.execPath).replaceAll('__VERSION__', claudeVersion), 0o755);
  put(this.bin, 'kogen-canon', '#!/bin/sh\nexit 0\n', 0o755);
});

Given(`${prefix}the repository has a feature file with the scenario {string}`, function (name) {
  put(this.repo, 'work.feature', `Feature: Work\n  Scenario: ${name}\n    Given a step\n`);
});

Given(`${prefix}the repository has this README.md:`, function (text) {
  put(this.repo, 'README.md', text + '\n');
});

Given(`${prefix}the repository has no feature files`, function () {
  fs.rmSync(path.join(this.repo, 'work.feature'));
});

Given(`${prefix}the repository names no review role`, function () {
  fs.rmSync(path.join(this.repo, '.kogen', 'models.yaml'));
});

Given(`${prefix}the review program reports {string}`, function (violation) {
  this.violations.push(violation);
});

When(`${prefix}I run Doctor on the repository`, slow, function () {
  put(this.program, 'violations.json', JSON.stringify(this.violations));
  const env = { HOME: this.home, PATH: `${this.bin}:${process.env.PATH}`, TMPDIR: os.tmpdir(), KOGEN_CLAUDE_CODE_URL: 'http://127.0.0.1:9' };
  this.result = spawnSync(binary, [this.repo], { encoding: 'utf8', env, timeout: 100000 });
  assert.equal(this.result.error, undefined, `Doctor did not run: ${this.result.error}`);
});

When(`${prefix}I read README.md of this repository`, function () {
  this.readme = fs.readFileSync('README.md', 'utf8');
});

Then(`${prefix}the review program was called {int} time(s)`, function (count) {
  assert.equal(inputs(this).length, count, describe(this));
});

Then(`${prefix}the recorded input contains each of:`, function (table) {
  const input = onlyInput(this);
  for (const [text] of table.raw()) assert.ok(input.includes(text), `want ${JSON.stringify(text)} in the input:\n${input}`);
});

Then(`${prefix}the recorded input contains none of:`, function (table) {
  const input = onlyInput(this);
  for (const [text] of table.raw()) assert.ok(!input.includes(text), `want no ${JSON.stringify(text)} in the input:\n${input}`);
});

Then(`${prefix}the recorded input asks which scenario contradicts which rule and to quote the rule`, function () {
  const input = onlyInput(this);
  for (const word of [/\bscenario/i, /\bcontradict/i, /\brule/i, /\bquot(e|ing)\b/i]) assert.match(input, word);
});

Then(`${prefix}neither the recorded input nor the report contains the word Room`, function () {
  section(this);
  for (const text of [...inputs(this), this.result.stdout]) assert.doesNotMatch(text, /\broom\b/i);
});

Then(`${prefix}the Scenario review section contains {string}`, function (text) {
  assert.ok(section(this).includes(text), `want ${JSON.stringify(text)} in the Scenario review section:\n${describe(this)}`);
});

Then(`${prefix}the Scenario review section does not contain {string}`, function (text) {
  assert.ok(!section(this).includes(text), `want no ${JSON.stringify(text)} in the Scenario review section:\n${describe(this)}`);
});

Then(`${prefix}after that reason the section says what heading to write in README.md`, function () {
  const advice = section(this).split(noRules)[1];
  for (const word of [/\bheading\b/i, /\b(principles|rules)\b/i, /README\.md/]) assert.match(advice, word, `the reason is not followed by what to write where:\n${describe(this)}`);
});

Then(`${prefix}the report contains {string}`, function (text) {
  assert.ok(this.result.stdout.includes(text), `want ${JSON.stringify(text)} in the report:\n${describe(this)}`);
});

Then(`${prefix}the exit status is {int}`, function (status) {
  assert.equal(this.result.status, status, describe(this));
});

Then(`${prefix}it names the {string}`, function (name) {
  assert.ok(this.readme.includes(name), `README.md does not contain ${JSON.stringify(name)}`);
});

Then(`${prefix}it shows an example section whose heading contains principles or rules`, function () {
  const example = /^[ \t]*#{1,6}[ \t].*\b(principles|rules)\b.*\n\s*[^#\s`~]/im;
  assert.match(this.readme, example, 'README.md has no example heading with principles or rules that is followed by a rule');
});

After(function () {
  if (this.root) fs.rmSync(this.root, { recursive: true, force: true });
});

AfterAll(function () {
  if (buildDir) fs.rmSync(buildDir, { recursive: true, force: true });
});
