const { Given, When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

let binary;

function moduleSection(stdout) {
  const lines = stdout.split('\n');
  const start = lines.findIndex((line) => line.startsWith('## Go module paths for '));
  assert.notEqual(start, -1, `report has no Go module paths section: ${stdout}`);
  const entries = [];
  for (let i = start + 1; i < lines.length; i++) {
    if (lines[i].startsWith('## ')) break;
    if (lines[i].startsWith('- ')) entries.push(lines[i].slice(2));
  }
  return entries.length ? entries.join(' | ') : 'none';
}

Given('doctor-paths-gomod-module-inline-comment: the doctor binary is built', function () {
  if (!binary) {
    binary = path.join(fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-bin-')), 'kogen-doctor');
    const result = spawnSync('go', ['build', '-o', binary, '.'], { encoding: 'utf8', timeout: 100000 });
    assert.equal(result.status, 0, `go build: ${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  }
  this.repos = [];
});

Given('doctor-paths-gomod-module-inline-comment: a repository named {string}', function (name) {
  const parent = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-gomod-'));
  const repo = path.join(parent, name);
  fs.mkdirSync(path.join(repo, '.kogen'), { recursive: true });
  fs.writeFileSync(path.join(repo, '.kogen', 'project.yaml'), "commands:\n  checks:\n    - name: ok\n      run: 'true'\n");
  fs.writeFileSync(path.join(repo, '.kogen', 'models.yaml'), 'models:\n  review: {executor: claude-code, model: claude-sonnet-5-5, effort: medium}\n');
  this.repos.push({ name, repo });
});

Given('doctor-paths-gomod-module-inline-comment: the repository file {string} contains:', function (file, content) {
  const repo = this.repos[this.repos.length - 1].repo;
  const full = path.join(repo, file);
  fs.mkdirSync(path.dirname(full), { recursive: true });
  fs.writeFileSync(full, content + '\n');
});

When('doctor-paths-gomod-module-inline-comment: I run doctor on each repository', function () {
  const stubs = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-canon-stub-'));
  fs.writeFileSync(path.join(stubs, 'kogen-canon'), '#!/bin/sh\nexit 2\n', { mode: 0o755 });
  const env = { ...process.env, OPENAI_API_KEY: '', PATH: `${stubs}${path.delimiter}${process.env.PATH}` };
  for (const r of this.repos) {
    r.result = spawnSync(binary, [r.repo], { encoding: 'utf8', timeout: 100000, env });
  }
});

Then('doctor-paths-gomod-module-inline-comment: the run for {string} exits nonzero', function (name) {
  const r = this.repos.find((x) => x.name === name);
  assert.equal(r.result.error, undefined, `${name}: ${r.result.error}`);
  assert.notEqual(r.result.status, null, `${name}: process terminated by signal`);
  assert.notEqual(r.result.status, 0, `${name}: got exit 0, want nonzero\n${r.result.stdout}\n${r.result.stderr}`);
});

Then('doctor-paths-gomod-module-inline-comment: the run for {string} exits zero', function (name) {
  const r = this.repos.find((x) => x.name === name);
  assert.equal(r.result.error, undefined, `${name}: ${r.result.error}`);
  assert.equal(r.result.status, 0, `${name}: got exit ${r.result.status}, want 0\n${r.result.stdout}\n${r.result.stderr}`);
});

Then('doctor-paths-gomod-module-inline-comment: the Go module paths report for {string} lists exactly {string}', function (name, expected) {
  const r = this.repos.find((x) => x.name === name);
  assert.equal(r.result.error, undefined, `${name}: ${r.result.error}`);
  assert.equal(moduleSection(r.result.stdout), expected, `got module section for ${name}, want ${expected}\n${r.result.stdout}\n${r.result.stderr}`);
});
