'use strict';
const { Given, When, Then, After, AfterAll } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const prefix = 'doctor-exit-status-reflects-findings: ';
const slow = { timeout: 110000 };
const passedLine = /^passed \d+ of \d+$/;
let buildDir;
let binary;
let claudeVersion;

// The review program records every prompt and answers with the violations of the fixture.
const reviewProgram = String.raw`#!__NODE__
const fs = require('fs');
const path = require('path');
const args = process.argv.slice(2);
if (args[0] === '--version') { console.log('__VERSION__ (Claude Code)'); process.exit(0); }
if (args[0] === 'auth') { console.log(JSON.stringify({ loggedIn: true, authMethod: 'claude.ai', apiProvider: 'firstParty', subscriptionType: 'max' })); process.exit(0); }
const prompt = fs.readFileSync(0, 'utf8');
const answers = JSON.parse(fs.readFileSync(path.join(__dirname, 'answers.json'), 'utf8'));
fs.appendFileSync(path.join(__dirname, 'prompts.jsonl'), JSON.stringify(prompt) + '\n');
if (answers.fail) process.exit(3);
const session = args[args.indexOf('--session-id') + 1];
const violations = prompt.includes('FIXTURE-RULE') ? answers.canon : answers.principles;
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

function installCanon(world, { rules, findings = [], stderr = '', code }) {
  const summary = `fixture-check: ${findings.length}`;
  const script = `#!${process.execPath}
const command = process.argv[2];
if (command === 'rules') process.stdout.write(${JSON.stringify(rules)});
if (command === 'check') {
  process.stdout.write(${JSON.stringify([...findings, summary].join('\n') + '\n')});
  process.stderr.write(${JSON.stringify(stderr)});
  process.exitCode = ${code};
}
`;
  put(world.bin, 'kogen-canon', script, 0o755);
}

const rule = 'FIXTURE-RULE: keep side effects out of init.\n';

function describe(world) {
  return `exit ${world.result.status}\n${world.report}\n${world.result.stderr}`;
}

function headings(report) {
  return report.split('\n').filter((line) => line.startsWith('## ')).map((line) => line.slice(3));
}

function causeLine(world) {
  const lines = world.report.split('\n');
  const at = lines.findIndex((line) => passedLine.test(line));
  assert.ok(at > 0, `report has no passed line:\n${describe(world)}`);
  return lines[at - 1];
}

Given(`${prefix}Doctor is built`, slow, function () {
  if (!binary) {
    buildDir = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-status-bin-'));
    const file = path.join(buildDir, 'kogen-doctor');
    go(['build', '-o', file, '.']);
    const executor = go(['list', '-m', '-f', '{{.Dir}}', 'github.com/KogenAI/kogen-executor']);
    const source = fs.readFileSync(path.join(executor, 'executor', 'claudecode', 'runtime.go'), 'utf8');
    claudeVersion = /const Version = "([^"]+)"/.exec(source)[1];
    binary = file;
  }
});

Given(`${prefix}a repository with a README, a feature file, a source file and a review role`, slow, function () {
  this.root = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-status-')));
  this.repo = path.join(this.root, 'shop');
  this.bin = path.join(this.root, 'bin');
  this.home = path.join(this.root, 'home');
  this.program = path.join(this.home, '.kogen', 'claude-code', claudeVersion);
  this.answers = { principles: [], canon: [] };
  put(this.repo, '.kogen/models.yaml', 'models:\n  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n');
  put(this.repo, 'README.md', '# Shop\n\n## Principles\n\nNo hard limits on time.\n');
  put(this.repo, 'work.feature', 'Feature: Work\n  Scenario: Stop at a deadline\n    Given a step\n');
  put(this.repo, 'main.go', 'package main\n\nfunc main() {}\n');
  put(this.program, 'claude', reviewProgram.replaceAll('__NODE__', process.execPath).replaceAll('__VERSION__', claudeVersion), 0o755);
  // PATH holds only these tools, so an installed kogen-canon is never found.
  fs.mkdirSync(this.bin);
  for (const tool of ['sh', 'touch', 'git']) {
    const found = spawnSync('sh', ['-c', `command -v ${tool}`], { encoding: 'utf8' });
    assert.equal(found.status, 0, `${tool} is not installed`);
    fs.symlinkSync(found.stdout.trim(), path.join(this.bin, tool));
  }
});

Given(`${prefix}the repository declares these checks:`, function (table) {
  const checks = table.hashes().map((row) => ({ name: row.name, run: row.run }));
  put(this.repo, '.kogen/project.yaml', JSON.stringify({ version: 1, commands: { checks } }) + '\n');
});

Given(`${prefix}kogen-canon has a rule and its check exits {int} without a finding`, function (code) {
  installCanon(this, { rules: rule, code });
});

Given(`${prefix}kogen-canon has a rule and its check exits {int} with these findings:`, function (code, table) {
  installCanon(this, { rules: rule, findings: table.raw().map((row) => row[0]), code });
});

Given(`${prefix}kogen-canon has a rule and its check exits {int} after writing {string} to standard error`, function (code, text) {
  installCanon(this, { rules: rule, stderr: text + '\n', code });
});

Given(`${prefix}kogen-canon has no rules and its check exits {int} without a finding`, function (code) {
  installCanon(this, { rules: '', code });
});

Given(`${prefix}kogen-canon is not on PATH`, function () {
  assert.ok(!fs.existsSync(path.join(this.bin, 'kogen-canon')), 'the fixture installed kogen-canon');
});

Given(`${prefix}the review program fails every request`, function () {
  this.answers.fail = true;
});

Given(`${prefix}the model reports these violations:`, function (table) {
  for (const row of table.hashes()) this.answers[row.review].push(row.violation);
});

Given(`${prefix}the repository go.mod declares the module {string}`, function (module) {
  put(this.repo, 'go.mod', `module ${module}\n`);
});

function runDoctor(world, extra) {
  put(world.program, 'answers.json', JSON.stringify(world.answers));
  const env = { HOME: world.home, PATH: world.bin, TMPDIR: os.tmpdir(), KOGEN_CLAUDE_CODE_URL: 'http://127.0.0.1:9' };
  world.result = spawnSync(binary, [world.repo, ...extra], { encoding: 'utf8', env, timeout: 100000 });
  assert.equal(world.result.error, undefined, `Doctor did not run: ${world.result.error}`);
  world.report = world.result.stdout;
}

When(`${prefix}I run Doctor on the repository`, slow, function () {
  runDoctor(this, []);
});

When(`${prefix}I run Doctor on the repository with {string} and a report file`, slow, function (flag) {
  const file = path.join(this.root, 'report.md');
  runDoctor(this, [flag, file]);
  assert.equal(this.result.stdout, '', 'the report also went to standard output');
  this.report = fs.readFileSync(file, 'utf8');
});

When(`${prefix}I read README.md of this repository`, function () {
  this.readme = fs.readFileSync('README.md', 'utf8');
});

Then(`${prefix}the exit status is {int}`, function (status) {
  assert.equal(this.result.status, status, describe(this));
});

Then(`${prefix}the review program was asked {int} time(s)`, function (count) {
  const file = path.join(this.program, 'prompts.jsonl');
  const prompts = fs.existsSync(file) ? fs.readFileSync(file, 'utf8').trim().split('\n') : [];
  assert.equal(prompts.length, count, describe(this));
});

Then(`${prefix}the check that creates {string} ran`, function (file) {
  assert.ok(fs.existsSync(path.join(this.repo, file)), describe(this));
});

Then(`${prefix}the report has these sections in this order:`, function (table) {
  assert.deepEqual(headings(this.report), table.raw().map((row) => row[0]), describe(this));
});

Then(`${prefix}the report contains {string}`, function (text) {
  assert.ok(this.report.includes(text), `want ${JSON.stringify(text)} in the report:\n${describe(this)}`);
});

Then(`${prefix}the report does not contain {string}`, function (text) {
  assert.ok(!this.report.includes(text), `want no ${JSON.stringify(text)} in the report:\n${describe(this)}`);
});

Then(`${prefix}the Canon review section says the code review was not run because {string}`, function (reason) {
  const section = this.report.split(/^## /m).find((part) => part.startsWith('Canon review\n'));
  assert.ok(section, `report has no Canon review section:\n${describe(this)}`);
  assert.match(section, /code review (was )?not run/i, describe(this));
  assert.ok(section.includes(reason), `want ${JSON.stringify(reason)} in the section:\n${describe(this)}`);
});

Then(`${prefix}the line above the passed line names {string}`, function (cause) {
  assert.ok(causeLine(this).includes(cause), `want ${cause} in ${JSON.stringify(causeLine(this))}\n${describe(this)}`);
});

Then(`${prefix}the line above the passed line names {int} of {string}`, function (count, cause) {
  const line = causeLine(this);
  // The status itself is a number too; it is not the number of a cause.
  const causes = line.replace(/status\D*\d+/i, '').split(/[,;]/);
  const named = causes.some((part) => part.includes(cause) && new RegExp(`\\b${count}\\b`).test(part));
  assert.ok(named, `want ${count} of ${JSON.stringify(cause)} in ${JSON.stringify(line)}\n${describe(this)}`);
});

Then(`${prefix}the last line of the report is {string}`, function (line) {
  const lines = this.report.split('\n').filter((text) => text !== '');
  assert.equal(lines[lines.length - 1], line, describe(this));
});

Then(`${prefix}README.md has a line for each status with its meaning:`, function (table) {
  for (const { status, words } of table.hashes()) {
    const number = new RegExp(`(^|[^\\w.])${status}([^\\w.]|$)`);
    const found = this.readme.split('\n').some((line) => {
      const text = line.toLowerCase();
      return number.test(line) && words.split(', ').every((word) => text.includes(word));
    });
    assert.ok(found, `README.md has no line with status ${status} and: ${words}`);
  }
});

After(function () {
  if (this.root) fs.rmSync(this.root, { recursive: true, force: true });
});

AfterAll(function () {
  if (buildDir) fs.rmSync(buildDir, { recursive: true, force: true });
});
