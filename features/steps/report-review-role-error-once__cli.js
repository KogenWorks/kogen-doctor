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
  fs.writeFileSync(path.join(repo, '.kogen', 'models.yaml'), lineup(review));
  fs.writeFileSync(path.join(repo, 'README.md'), '# Fixture\n\n## Principles\n\nNo hard limits on time.\n');
  fs.writeFileSync(path.join(repo, 'main.go'), 'package main\n\nfunc main() {}\n');
  world.repo = repo;
  world.home = path.join(root, 'home');
  fs.mkdirSync(world.home, { recursive: true });
}

Given(P + 'the doctor binary is built', timeout, function () {
  if (!binary) {
    binary = path.join(fs.mkdtempSync(path.join(os.tmpdir(), 'role-once-bin-')), 'kogen-doctor');
    const result = spawnSync('go', ['build', '-o', binary, '.'], { encoding: 'utf8' });
    assert.equal(result.status, 0, `go build: ${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  }
});

Given(P + 'an offline repository with a README, a Go file and no review role', timeout, function () {
  writeRepo(this, '');
});

Given(P + 'an offline repository with a README, a Go file and a review role served by anthropic', timeout, function () {
  writeRepo(this, '  review: {provider: anthropic, model: claude-haiku-5-5, effort: medium}\n');
});

When(P + 'I run doctor on the repository', timeout, function () {
  const env = { ...process.env, HOME: this.home };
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
