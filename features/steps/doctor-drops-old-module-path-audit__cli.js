'use strict';
const { Given, When, Then, After, AfterAll } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const prefix = 'doctor-drops-old-module-path-audit: ';
const slow = { timeout: 110000 };
let buildDir;
let binary;
let claudeVersion;

// Stands in for the model program: it answers every review with no violations.
const modelProgram = String.raw`#!__NODE__
const args = process.argv.slice(2);
if (args[0] === '--version') { console.log('__VERSION__ (Claude Code)'); process.exit(0); }
if (args[0] === 'auth') { console.log(JSON.stringify({ loggedIn: true, authMethod: 'claude.ai', apiProvider: 'firstParty', subscriptionType: 'max' })); process.exit(0); }
require('fs').readFileSync(0, 'utf8');
const session = args[args.indexOf('--session-id') + 1];
const out = (event) => process.stdout.write(JSON.stringify(event) + '\n');
out({ type: 'system', subtype: 'init', cwd: process.cwd(), session_id: session, mcp_servers: [], model: 'claude-haiku-5-5', permissionMode: 'acceptEdits', apiKeySource: 'none', claude_code_version: '__VERSION__', uuid: '00000000-0000-4000-8000-000000000001' });
out({ type: 'result', subtype: 'success', is_error: false, num_turns: 1, session_id: session, result: 'done', terminal_reason: 'completed', stop_reason: 'end_turn', permission_denials: [], structured_output: { violations: [] } });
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

function reportLines(world) {
  return world.result.stdout.trimEnd().split('\n');
}

Given(`${prefix}Doctor is built`, slow, function () {
  if (!binary) {
    buildDir = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-drop-bin-'));
    const file = path.join(buildDir, 'kogen-doctor');
    go(['build', '-o', file, '.']);
    const executor = go(['list', '-m', '-f', '{{.Dir}}', 'github.com/KogenAI/kogen-executor']);
    const source = fs.readFileSync(path.join(executor, 'executor', 'claudecode', 'runtime.go'), 'utf8');
    claudeVersion = /const Version = "([^"]+)"/.exec(source)[1];
    binary = file;
  }
});

Given(`${prefix}a repository in a folder named {string} with a review role`, function (folder) {
  this.root = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-drop-')));
  this.repo = path.join(this.root, folder);
  this.bin = path.join(this.root, 'bin');
  this.home = path.join(this.root, 'home');
  put(this.repo, '.kogen/models.yaml', 'models:\n  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n');
  put(this.repo, 'README.md', '# Shop\n\n## Principles\n\nNo hard limits on time.\n');
  put(this.repo, 'work.feature', 'Feature: Work\n  Scenario: Take an order\n    Given a step\n');
  put(this.repo, 'main.go', 'package main\n\nfunc main() {}\n');
  // PATH holds only these tools and the stand-in, so an installed kogen-canon is never found.
  fs.mkdirSync(this.bin);
  for (const tool of ['sh', 'git']) {
    const found = spawnSync('sh', ['-c', `command -v ${tool}`], { encoding: 'utf8' });
    assert.equal(found.status, 0, `${tool} is not installed`);
    fs.symlinkSync(found.stdout.trim(), path.join(this.bin, tool));
  }
});

Given(`${prefix}its go.mod declares {string}`, function (module) {
  put(this.repo, 'go.mod', `module ${module}\n`);
});

Given(`${prefix}a stand-in for kogen-canon that has no findings`, function () {
  put(this.bin, 'kogen-canon', '#!/bin/sh\nif [ "$1" = rules ]; then echo "FIXTURE-RULE: keep side effects out of init."; fi\n', 0o755);
});

Given(`${prefix}a stand-in for the model program that reports no violations`, function () {
  const program = modelProgram.replaceAll('__NODE__', process.execPath).replaceAll('__VERSION__', claudeVersion);
  put(path.join(this.home, '.kogen', 'claude-code', claudeVersion), 'claude', program, 0o755);
});

Given(`${prefix}its only check {string} runs {string}`, function (name, run) {
  put(this.repo, '.kogen/project.yaml', JSON.stringify({ version: 1, commands: { checks: [{ name, run }] } }) + '\n');
});

When(`${prefix}I run Doctor on the repository`, slow, function () {
  const env = { HOME: this.home, PATH: this.bin, TMPDIR: os.tmpdir(), KOGEN_CLAUDE_CODE_URL: 'http://127.0.0.1:9' };
  this.result = spawnSync(binary, [this.repo], { encoding: 'utf8', env, timeout: 100000 });
  assert.equal(this.result.error, undefined, `Doctor did not run: ${this.result.error}`);
});

Then(`${prefix}the exit status is {int}`, function (status) {
  assert.equal(this.result.status, status, describe(this));
});

Then(`${prefix}the report does not contain {string}`, function (text) {
  assert.ok(!this.result.stdout.includes(text), `want no ${JSON.stringify(text)} in the report:\n${describe(this)}`);
});

Then(`${prefix}the report has exactly these sections in this order:`, function (table) {
  const sections = reportLines(this).filter((line) => line.startsWith('## ')).map((line) => line.slice(3));
  assert.deepEqual(sections, table.raw().map((row) => row[0]), describe(this));
});

Then(`${prefix}the last line of the report is {string}`, function (line) {
  assert.equal(reportLines(this).at(-1), line, describe(this));
});

Then(`${prefix}the line above the last line of the report is {string}`, function (line) {
  assert.equal(reportLines(this).at(-2), line, describe(this));
});

After(function () {
  if (this.root) fs.rmSync(this.root, { recursive: true, force: true });
});

AfterAll(function () {
  if (buildDir) fs.rmSync(buildDir, { recursive: true, force: true });
});
