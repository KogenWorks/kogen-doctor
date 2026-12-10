const { Given, When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

let binary;
Given('doctor-reports-old-module-paths: the doctor binary is built', function () {
  if (!binary) {
    binary = path.join(fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-bin-')), 'kogen-doctor');
    const result = spawnSync('go', ['build', '-o', binary, '.'], { encoding: 'utf8', timeout: 100000 });
    assert.equal(result.status, 0, `go build: ${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  }
  this.repos = [];
});

Given('doctor-reports-old-module-paths: a repository named {string}', function (name) {
  const parent = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-paths-'));
  const repo = path.join(parent, name);
  fs.mkdirSync(path.join(repo, '.kogen'), { recursive: true });
  fs.writeFileSync(path.join(repo, '.kogen', 'project.yaml'), "commands:\n  checks:\n    - name: ok\n      run: 'true'\n");
  this.repos.push({ name, repo });
});

Given('doctor-reports-old-module-paths: the repository file {string} contains:', function (file, content) {
  const repo = this.repos[this.repos.length - 1].repo;
  const full = path.join(repo, file);
  fs.mkdirSync(path.dirname(full), { recursive: true });
  fs.writeFileSync(full, content + '\n');
});

When('doctor-reports-old-module-paths: I run doctor on each repository', function () {
  for (const repo of this.repos) {
    repo.result = spawnSync(binary, [repo.repo], { encoding: 'utf8', timeout: 100000, env: { ...process.env, OPENAI_API_KEY: '' } });
  }
});

Then('doctor-reports-old-module-paths: each run exits nonzero', function () {
  for (const r of this.repos) {
    assert.equal(r.result.error, undefined, `${r.name}: ${r.result.error}`);
    assert.notEqual(r.result.status, 0, `${r.name}: ${r.result.stdout}\n${r.result.stderr}`);
    assert.notEqual(r.result.status, null, `${r.name}: process terminated by signal`);
  }
});

Then('doctor-reports-old-module-paths: each run exits zero', function () {
  for (const r of this.repos) assert.equal(r.result.status, 0, `${r.name}: ${r.result.error || ''}\n${r.result.stdout}\n${r.result.stderr}`);
});

Then('doctor-reports-old-module-paths: the report for {string} identifies {string} and {string}', function (name, file, value) {
  const r = this.repos.find((x) => x.name === name);
  assert.ok(r.result.stdout.includes(name), `report does not name ${name}: ${r.result.stdout}`);
  const escaped = value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  const exactPath = new RegExp(`(^|[^A-Za-z0-9._/-])${escaped}($|[^A-Za-z0-9._/-])`);
  assert.ok(r.result.stdout.split('\n').some((line) => line.includes(file) && exactPath.test(line)), `report does not associate ${file} with ${value}: ${r.result.stdout}`);
});

Then('doctor-reports-old-module-paths: every report names its repository and says clean', function () {
  for (const r of this.repos) {
    assert.ok(r.result.stdout.includes(r.name), `report does not name ${r.name}: ${r.result.stdout}`);
    assert.match(r.result.stdout, /\bclean\b/i, `report does not say clean: ${r.result.stdout}`);
  }
});

When('doctor-reports-old-module-paths: I run the configured checks', function () {
  const yaml = fs.readFileSync('.kogen/project.yaml', 'utf8');
  const section = yaml.split(/\n\s*checks:\s*\n/)[1].split(/\n\s*acceptance:/)[0];
  const checks = [...section.matchAll(/- name: ([^\n]+)\n\s+run: '([^\n]*)'/g)];
  this.checks = checks.map((m) => ({ name: m[1].trim(), command: m[2].replace(/''/g, "'"), result: spawnSync('sh', ['-c', m[2].replace(/''/g, "'")], { encoding: 'utf8', timeout: 100000 }) }));
});

Then('doctor-reports-old-module-paths: all configured checks pass', function () {
  assert.ok(this.checks.length > 0, 'no checks found in .kogen/project.yaml');
  for (const c of this.checks) assert.equal(c.result.status, 0, `${c.name} (${c.command}): ${c.result.error || ''}\n${c.result.stdout}\n${c.result.stderr}`);
});
