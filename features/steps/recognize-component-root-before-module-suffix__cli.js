'use strict';
const { Given, When, Then, After, AfterAll } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const prefix = 'recognize-component-root-before-module-suffix';
const heading = '## Go module paths for ';
let binaryDir;
let binary;
const folders = [];

Given(`${prefix}: the doctor is built`, { timeout: -1 }, function () {
  if (!binary) {
    binaryDir = fs.mkdtempSync(path.join(os.tmpdir(), 'recognize-root-bin-'));
    binary = path.join(binaryDir, 'kogen-doctor');
    const result = spawnSync('go', ['build', '-o', binary, '.'], { encoding: 'utf8' });
    assert.equal(result.status, 0, `go build: ${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  }
});

Given(`${prefix}: a checkout folder named {string} whose go.mod declares module {string}`, { timeout: -1 }, function (name, module) {
  const root = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'recognize-root-')));
  folders.push(root);
  const repo = path.join(root, name);
  fs.mkdirSync(path.join(repo, '.kogen'), { recursive: true });
  fs.writeFileSync(path.join(repo, '.kogen', 'project.yaml'), "commands:\n  checks:\n    - name: declared\n      run: 'true'\n");
  fs.writeFileSync(path.join(repo, 'README.md'), '# Fixture\n');
  fs.writeFileSync(path.join(repo, 'go.mod'), `module ${module}\n`);
  const init = spawnSync('git', ['init', '-q'], { cwd: repo, encoding: 'utf8' });
  assert.equal(init.status, 0, `git init: ${init.error || ''}\n${init.stderr}`);
  this.root = root;
  this.repo = repo;
});

When(`${prefix}: I run doctor on the checkout`, { timeout: -1 }, function () {
  const result = spawnSync(binary, [this.repo], { encoding: 'utf8', env: { PATH: '/usr/bin:/bin', HOME: this.root } });
  assert.equal(result.error, undefined, `doctor did not run: ${result.error}`);
  assert.notEqual(result.status, null, `process terminated by signal ${result.signal}`);
  this.result = result;
});

function describe(world) {
  return `exit ${world.result.status}\n${world.result.stdout}\n${world.result.stderr}`;
}

function section(world) {
  const stdout = world.result.stdout;
  const at = stdout.indexOf(heading);
  assert.notEqual(at, -1, `no module section: ${describe(world)}`);
  const rest = stdout.slice(at + heading.length);
  const body = rest.slice(rest.indexOf('\n') + 1);
  const end = body.search(/^## /m);
  return (end === -1 ? body : body.slice(0, end)).trim();
}

Then(`${prefix}: the module section is clean`, { timeout: -1 }, function () {
  assert.equal(section(this), 'Clean: no old component paths.', describe(this));
});

Then(`${prefix}: the module section lists exactly {string}`, { timeout: -1 }, function (expected) {
  const lines = section(this).split('\n').filter((line) => line.startsWith('- ')).map((line) => line.slice(2));
  assert.equal(lines.join(' | '), expected, describe(this));
});

Then(`${prefix}: the report has no module section`, { timeout: -1 }, function () {
  assert.match(this.result.stdout, /^# Checks for /, describe(this));
  assert.ok(!this.result.stdout.includes(heading), describe(this));
});

After({ timeout: -1 }, function () {
  while (folders.length > 0) fs.rmSync(folders.pop(), { recursive: true, force: true });
});

AfterAll({ timeout: -1 }, function () {
  if (binaryDir) fs.rmSync(binaryDir, { recursive: true, force: true });
});
