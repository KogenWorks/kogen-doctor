const { Given, When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const P = 'doctor-report-invalid-executor-without-rules: ';
let binary;

const lineup = (review) => `models:\n  shape: {executor: claude-code, model: claude-sonnet-5-5, effort: high}\n  build: {provider: chatgpt, model: gpt-6.1-terra, effort: high}\n${review}`;

function writeRepo(world, review) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-no-rules-'));
  const repo = path.join(root, 'repo');
  fs.mkdirSync(path.join(repo, '.kogen'), { recursive: true });
  fs.mkdirSync(path.join(repo, 'selected', 'src'), { recursive: true });
  fs.mkdirSync(path.join(repo, 'other'), { recursive: true });
  fs.writeFileSync(path.join(repo, '.kogen', 'project.yaml'), "commands:\n  checks:\n    - name: ok\n      run: 'true'\n");
  fs.writeFileSync(path.join(repo, '.kogen', 'models.yaml'), lineup(review));
  fs.writeFileSync(path.join(repo, 'README.md'), '# Fixture\n\nRoom principles: no hard limits on time.\n');
  fs.writeFileSync(path.join(repo, 'selected', 'src', 'main.rs'), 'fn main() {}\n');
  fs.writeFileSync(path.join(repo, 'other', 'lib.rs'), 'pub fn other() {}\n');
  world.repo = repo;
  world.home = path.join(root, 'home');
  world.bin = path.join(root, 'bin');
  fs.mkdirSync(world.home, { recursive: true });
  fs.mkdirSync(world.bin, { recursive: true });
}

Given(P + 'the doctor binary is built', function () {
  if (!binary) {
    binary = path.join(fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-no-rules-bin-')), 'kogen-doctor');
    const result = spawnSync('go', ['build', '-o', binary, '.'], { encoding: 'utf8', timeout: 100000 });
    assert.equal(result.status, 0, `go build: ${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  }
});

Given(P + 'a repository with a passing check, a README and a source file under selected, whose review role is served by chatgpt', function () {
  writeRepo(this, '  review: {provider: chatgpt, model: gpt-6.1-terra, effort: medium}\n');
});

Given(P + 'a repository with a passing check, a README and a source file under selected, whose review role is served by Claude Code', function () {
  writeRepo(this, '  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n');
});

Given(P + 'a repository with a passing check, a README and a source file under selected, whose lineup has no review role', function () {
  writeRepo(this, '');
});

Given(P + 'a kogen-canon on the PATH that succeeds with no rules', function () {
  const file = path.join(this.bin, 'kogen-canon');
  fs.writeFileSync(file, `#!${process.execPath}\nconst a = process.argv.slice(2);\nif (a[0] === 'check') console.log('findings: 0');\n`);
  fs.chmodSync(file, 0o755);
});

When(P + 'I run doctor on the repository with only that source file in scope', function () {
  const env = { ...process.env, HOME: this.home, PATH: `${this.bin}:${process.env.PATH}` };
  delete env.OPENAI_API_KEY;
  this.result = spawnSync(binary, [this.repo, 'selected/src/main.rs'], { encoding: 'utf8', timeout: 100000, env });
  assert.equal(this.result.error, undefined, `doctor did not run: ${this.result.error}`);
});

function section(world, heading) {
  const found = world.result.stdout.split(/^## /m).find((part) => part.startsWith(heading + '\n'));
  assert.ok(found, `report has no "${heading}" section:\n${world.result.stdout}\n${world.result.stderr}`);
  return found;
}

Then(P + 'the run exits with code {int}', function (code) {
  assert.equal(this.result.status, code, `exit ${this.result.status}\n${this.result.stdout}\n${this.result.stderr}`);
});

Then(P + 'the Canon review section says the code review was not run and contains {string}', function (text) {
  const body = section(this, 'Canon review');
  assert.ok(/code review (was )?not run/i.test(body), `canon section does not say the code review was not run:\n${body}`);
  assert.ok(!body.includes('Review failed'), `canon section says the review failed:\n${body}`);
  assert.ok(body.includes(text), `canon section does not contain ${text}:\n${body}`);
});

Then(P + 'the Room principles review section says {string}', function (text) {
  const body = section(this, 'Room principles review');
  assert.ok(body.includes(text), `principles section does not say ${text}:\n${body}`);
});

Then(P + 'the report says the check passed', function () {
  assert.ok(this.result.stdout.includes('passed 1 of 1'), `report:\n${this.result.stdout}\n${this.result.stderr}`);
});
