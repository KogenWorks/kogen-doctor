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
  fs.writeFileSync(path.join(repo, '.kogen', 'models.yaml'), lineup(review));
  fs.writeFileSync(path.join(repo, 'README.md'), '# Fixture\n\n## Principles\n\nNo hard limits on time.\n');
  fs.writeFileSync(path.join(repo, 'selected', 'src', 'main.rs'), 'fn main() {}\n');
  fs.writeFileSync(path.join(repo, 'other', 'lib.rs'), 'pub fn other() {}\n');
  world.repo = repo;
  world.home = path.join(root, 'home');
  fs.mkdirSync(world.home, { recursive: true });
}

Given(P + 'the doctor binary is built', function () {
  if (!binary) {
    binary = path.join(fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-no-rules-bin-')), 'kogen-doctor');
    const result = spawnSync('go', ['build', '-o', binary, '.'], { encoding: 'utf8', timeout: 100000 });
    assert.equal(result.status, 0, `go build: ${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  }
});

Given(P + 'a repository with a README and a source file under selected, whose review role is served by anthropic', function () {
  writeRepo(this, '  review: {provider: anthropic, model: claude-haiku-5-5, effort: medium}\n');
});

Given(P + 'a repository with a README and a source file under selected, whose review role is served by Claude Code', function () {
  writeRepo(this, '  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n');
});

Given(P + 'a repository with a README and a source file under selected, whose lineup has no review role', function () {
  writeRepo(this, '');
});

When(P + 'I run doctor on the repository with only {string} in scope', function (name) {
  const env = { ...process.env, HOME: this.home };
  delete env.OPENAI_API_KEY;
  this.result = spawnSync(binary, [this.repo, name], { encoding: 'utf8', timeout: 100000, env });
  assert.equal(this.result.error, undefined, `doctor did not run: ${this.result.error}`);
});

Then(P + 'the run exits with code {int}', function (code) {
  assert.equal(this.result.status, code, `exit ${this.result.status}\n${this.result.stdout}\n${this.result.stderr}`);
});

Then(P + 'the report says the review failed and contains {string}', function (text) {
  assert.ok(this.result.stdout.includes('Review failed; no judgment was made:'), `report does not say the review failed:\n${this.result.stdout}`);
  assert.ok(this.result.stdout.includes(text), `report does not contain ${text}:\n${this.result.stdout}`);
});

Then(P + 'the report does not say the review failed', function () {
  assert.ok(!this.result.stdout.includes('Review failed'), `report says the review failed:\n${this.result.stdout}`);
});

Then(P + 'the last line of the report is {string}', function (line) {
  assert.equal(this.result.stdout.trimEnd().split('\n').at(-1), line, `report:\n${this.result.stdout}\n${this.result.stderr}`);
});
