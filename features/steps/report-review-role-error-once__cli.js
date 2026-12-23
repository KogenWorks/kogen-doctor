const { Given, When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const P = 'report-review-role-error-once: ';
const timeout = { timeout: -1 };
let binary;

const lineup = (review) => `models:\n  shape: {executor: claude-code, model: claude-sonnet-5-5, effort: high}\n  build: {provider: chatgpt, model: gpt-6.1-terra, effort: high}\n${review}`;

function writeRepo(world, review) {
  const root = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'role-once-')));
  const repo = path.join(root, 'repo');
  fs.mkdirSync(path.join(repo, '.kogen'), { recursive: true });
  fs.writeFileSync(path.join(repo, '.kogen', 'project.yaml'), "commands:\n  checks:\n    - name: ok\n      run: 'true'\n");
  fs.writeFileSync(path.join(repo, '.kogen', 'models.yaml'), lineup(review));
  fs.writeFileSync(path.join(repo, 'README.md'), '# Fixture\n\nRoom principles: no hard limits on time.\n');
  fs.writeFileSync(path.join(repo, 'main.go'), 'package main\n\nfunc main() {}\n');
  world.repo = repo;
  world.home = path.join(root, 'home');
  world.bin = path.join(root, 'bin');
  fs.mkdirSync(world.home, { recursive: true });
  fs.mkdirSync(world.bin, { recursive: true });
}

function installCanon(world, script) {
  const file = path.join(world.bin, 'kogen-canon');
  fs.writeFileSync(file, `#!${process.execPath}\nconst a = process.argv.slice(2);\n${script}\n`);
  fs.chmodSync(file, 0o755);
}

function section(world, heading) {
  const found = world.result.stdout.split(/^## /m).find((part) => part.startsWith(heading + '\n'));
  assert.ok(found, `report has no "${heading}" section:\n${world.result.stdout}\n${world.result.stderr}`);
  return found;
}

Given(P + 'the doctor binary is built', timeout, function () {
  if (!binary) {
    binary = path.join(fs.mkdtempSync(path.join(os.tmpdir(), 'role-once-bin-')), 'kogen-doctor');
    const result = spawnSync('go', ['build', '-o', binary, '.'], { encoding: 'utf8' });
    assert.equal(result.status, 0, `go build: ${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  }
});

Given(P + 'an offline repository with a README, a Go file, a passing check, no features and no review role', timeout, function () {
  writeRepo(this, '');
});

Given(P + 'an offline repository with a README, a Go file, a passing check, no features and a review role served by chatgpt', timeout, function () {
  writeRepo(this, '  review: {provider: chatgpt, model: gpt-6.1-terra, effort: medium}\n');
});

Given(P + 'a kogen-canon on the PATH that returns rules', timeout, function () {
  installCanon(this, "if (a[0] === 'rules') console.log('CANON-RULE-ONE: keep marker files out of the repository');\nif (a[0] === 'check') console.log('findings: 0');");
});

Given(P + 'a kogen-canon on the PATH that returns no rules', timeout, function () {
  installCanon(this, "if (a[0] === 'check') console.log('findings: 0');");
});

When(P + 'I run doctor on the repository', timeout, function () {
  const env = { ...process.env, HOME: this.home, PATH: `${this.bin}:${process.env.PATH}` };
  delete env.OPENAI_API_KEY;
  this.result = spawnSync(binary, [this.repo], { encoding: 'utf8', env });
  assert.equal(this.result.error, undefined, `doctor did not run: ${this.result.error}`);
});

Then(P + 'the run exits with code {int}', timeout, function (code) {
  assert.equal(this.result.status, code, `exit ${this.result.status}\n${this.result.stdout}\n${this.result.stderr}`);
});

Then(P + 'the report contains {string} exactly once', timeout, function (text) {
  const count = this.result.stdout.split(text).length - 1;
  assert.equal(count, 1, `report contains ${JSON.stringify(text)} ${count} times:\n${this.result.stdout}\n${this.result.stderr}`);
});

Then(P + 'the Canon review section contains {string}', timeout, function (text) {
  const body = section(this, 'Canon review');
  assert.ok(body.includes(text), `Canon review section does not contain ${JSON.stringify(text)}:\n${body}`);
});

Then(P + 'the Canon review section does not contain {string}', timeout, function (text) {
  const body = section(this, 'Canon review');
  assert.ok(!body.includes(text), `Canon review section contains ${JSON.stringify(text)}:\n${body}`);
});

Then(P + 'the Room principles review section contains {string}', timeout, function (text) {
  const body = section(this, 'Room principles review');
  assert.ok(body.includes(text), `Room principles review section does not contain ${JSON.stringify(text)}:\n${body}`);
});

Then(P + 'the report says the check passed', timeout, function () {
  assert.ok(this.result.stdout.includes('passed 1 of 1'), `report:\n${this.result.stdout}\n${this.result.stderr}`);
});
