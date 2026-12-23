'use strict';
const { Given, When, Then, After, AfterAll } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const prefix = 'module-path-audit-only-for-components';
const timeout = { timeout: 110000 };
let tools;

function buildTools() {
  if (tools) return;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-audit-tools-'));
  const build = spawnSync('go', ['build', '-o', path.join(dir, 'kogen-doctor'), '.'], { encoding: 'utf8' });
  assert.equal(build.status, 0, `go build got ${build.status}, want 0: ${build.error || ''}\n${build.stdout}${build.stderr}`);
  fs.writeFileSync(path.join(dir, 'kogen-canon'), '#!/bin/sh\nexit 2\n', { mode: 0o755 });
  tools = dir;
}

function describe(result) {
  return `exit ${result.status}\n${result.stdout}\n${result.stderr}`;
}

function runDoctor(repo) {
  const result = spawnSync(path.join(tools, 'kogen-doctor'), [repo], {
    encoding: 'utf8',
    env: { ...process.env, PATH: `${tools}${path.delimiter}${process.env.PATH}` },
  });
  if (result.error) throw result.error;
  assert.ok(result.stdout.startsWith(`# Checks for ${repo} `), `got no report for ${repo}\n${describe(result)}`);
  return result;
}

Given(`${prefix}: a repository folder named {string}`, timeout, function (name) {
  buildTools();
  this.work = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-audit-')));
  this.repo = path.join(this.work, name);
  const config = path.join(this.repo, '.kogen');
  fs.mkdirSync(config, { recursive: true });
  fs.writeFileSync(path.join(config, 'project.yaml'), 'commands:\n  checks:\n    - name: ok\n      run: "true"\n');
  fs.writeFileSync(path.join(config, 'models.yaml'), 'models:\n  review: {executor: claude-code, model: claude-sonnet-5-5, effort: medium}\n');
});

Given(`${prefix}: the file {string} contains:`, function (name, content) {
  const file = path.join(this.repo, name);
  fs.mkdirSync(path.dirname(file), { recursive: true });
  fs.writeFileSync(file, content + '\n');
});

When(`${prefix}: I run doctor on the repository`, timeout, function () {
  this.result = runDoctor(this.repo);
});

When(`${prefix}: I run doctor on the repository and again without its go.mod`, timeout, function () {
  this.result = runDoctor(this.repo);
  fs.rmSync(path.join(this.repo, 'go.mod'));
  this.withoutAudit = runDoctor(this.repo);
});

Then(`${prefix}: the report contains neither {string} nor {string}`, function (first, second) {
  for (const text of [first, second]) {
    assert.ok(!this.result.stdout.includes(text), `report got ${JSON.stringify(text)}, want it absent\n${describe(this.result)}`);
  }
});

Then(`${prefix}: the Go module paths section is exactly:`, function (body) {
  const sections = this.result.stdout.split(`\n## Go module paths for ${this.repo}\n\n`).slice(1);
  assert.deepEqual(sections, [`${body}\n\n`], `module paths section got ${JSON.stringify(sections)}, want ${JSON.stringify(body)}\n${describe(this.result)}`);
});

Then(`${prefix}: the exit status is {int}`, function (status) {
  assert.equal(this.result.status, status, `exit status got ${this.result.status}, want ${status}\n${describe(this.result)}`);
});

Then(`${prefix}: both runs exit with status {int}`, function (status) {
  const got = [this.result.status, this.withoutAudit.status];
  assert.deepEqual(got, [status, status], `exit statuses with and without go.mod got ${got}, want ${status} twice\n${describe(this.result)}`);
});

When(`${prefix}: I read README.md of this repository`, function () {
  this.readme = fs.readFileSync('README.md', 'utf8');
});

Then(`${prefix}: README.md contains no 40-character revision number`, function () {
  const got = this.readme.match(/\b[0-9a-f]{40}\b/g) || [];
  assert.deepEqual(got, [], `README.md revision numbers got ${got}, want none`);
});

Then(`${prefix}: README.md does not contain {string}`, function (text) {
  assert.ok(!this.readme.includes(text), `README.md got ${JSON.stringify(text)}, want it absent`);
});

Then(`${prefix}: README.md contains {string}`, function (text) {
  assert.ok(this.readme.includes(text), `README.md lacks ${JSON.stringify(text)}`);
});

After(function () {
  if (this.work) fs.rmSync(this.work, { recursive: true, force: true });
});

AfterAll(function () {
  if (tools) fs.rmSync(tools, { recursive: true, force: true });
});
