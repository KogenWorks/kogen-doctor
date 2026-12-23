const { Given, When, Then, setDefaultTimeout } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

setDefaultTimeout(110000);
const prefix = 'doctor-recognize-stale-canon-imports';
let binary;
let stubs;

Given(`${prefix}: the doctor binary is built`, function () {
  if (!binary) {
    binary = path.join(fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-bin-')), 'kogen-doctor');
    const result = spawnSync('go', ['build', '-o', binary, '.'], { encoding: 'utf8', timeout: 100000 });
    assert.equal(result.status, 0, `go build: ${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  }
  if (!stubs) {
    stubs = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-canon-stub-'));
    fs.writeFileSync(path.join(stubs, 'kogen-canon'), '#!/bin/sh\nexit 0\n', { mode: 0o755 });
  }
  this.repos = [];
});

Given(`${prefix}: a repository named {string}`, function (name) {
  const repo = path.join(fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-canon-paths-')), name);
  fs.mkdirSync(path.join(repo, '.kogen'), { recursive: true });
  fs.writeFileSync(path.join(repo, '.kogen', 'project.yaml'), 'version: 1\ncommands:\n  checks:\n    - name: ok\n      run: "true"\n');
  fs.writeFileSync(path.join(repo, '.kogen', 'models.yaml'), 'models:\n  review: {executor: claude-code, model: claude-sonnet-5-5, effort: high}\n');
  this.repos.push({ name, repo });
});

Given(`${prefix}: the repository file {string} contains:`, function (file, content) {
  const full = path.join(this.repos[this.repos.length - 1].repo, file);
  fs.mkdirSync(path.dirname(full), { recursive: true });
  fs.writeFileSync(full, content + '\n');
});

When(`${prefix}: I run doctor on each repository`, function () {
  for (const r of this.repos) {
    r.result = spawnSync(binary, [r.repo], { encoding: 'utf8', timeout: 100000, env: { ...process.env, PATH: `${stubs}:${process.env.PATH}`, OPENAI_API_KEY: '' } });
  }
});

Then(`${prefix}: each run exits nonzero`, function () {
  for (const r of this.repos) {
    assert.equal(r.result.error, undefined, `${r.name}: ${r.result.error}`);
    assert.notEqual(r.result.status, null, `${r.name}: terminated by signal`);
    assert.notEqual(r.result.status, 0, `${r.name}: ${r.result.stdout}\n${r.result.stderr}`);
  }
});

Then(`${prefix}: each run exits zero`, function () {
  for (const r of this.repos) assert.equal(r.result.status, 0, `${r.name}: ${r.result.error || ''}\n${r.result.stdout}\n${r.result.stderr}`);
});

Then(`${prefix}: the report for {string} identifies {string} and {string}`, function (name, file, value) {
  const r = this.repos.find((x) => x.name === name);
  assert.ok(r.result.stdout.includes(r.repo), `report does not name ${r.repo}: ${r.result.stdout}`);
  const escaped = value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  const exactPath = new RegExp(`(^|[^A-Za-z0-9._/-])${escaped}($|[^A-Za-z0-9._/-])`);
  assert.ok(r.result.stdout.split('\n').some((line) => line.includes(file) && exactPath.test(line)), `report does not associate ${file} with ${value}: ${r.result.stdout}`);
});

Then(`${prefix}: the report for {string} names its repository and says clean`, function (name) {
  const r = this.repos.find((x) => x.name === name);
  assert.ok(r.result.stdout.includes(`## Go module paths for ${r.repo}`), `report does not name ${r.repo}: ${r.result.stdout}`);
  assert.ok(r.result.stdout.includes('Clean: no old component paths.'), `report does not say clean: ${r.result.stdout}`);
});

Then(`${prefix}: the report for {string} has no Go module paths section`, function (name) {
  const r = this.repos.find((x) => x.name === name);
  assert.ok(r.result.stdout.startsWith(`# Checks for ${r.repo}`), `got no report for ${r.repo}: ${r.result.stdout}`);
  assert.ok(!r.result.stdout.includes('## Go module paths for '), `got a Go module paths section, want none: ${r.result.stdout}`);
});
