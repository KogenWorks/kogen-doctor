'use strict';
const { Given, When, Then, After, AfterAll } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const prefix = 'doctor-scan-module-paths-through-root-link';
const marker = 'check-ran';
const heading = '## Go module paths for ';
let binaryDir;
let binary;
const folders = [];

Given(`${prefix}: the doctor is built`, { timeout: -1 }, function () {
  if (!binary) {
    binaryDir = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-scan-bin-'));
    binary = path.join(binaryDir, 'kogen-doctor');
    const result = spawnSync('go', ['build', '-o', binary, '.'], { encoding: 'utf8' });
    assert.equal(result.status, 0, `go build: ${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  }
});

Given(`${prefix}: a repository folder named {string} with a symlink to it`, { timeout: -1 }, function (name) {
  const root = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-scan-')));
  folders.push(root);
  const physical = path.join(root, name);
  fs.mkdirSync(path.join(root, 'outside'));
  fs.mkdirSync(path.join(physical, '.kogen'), { recursive: true });
  fs.writeFileSync(path.join(physical, '.kogen', 'project.yaml'), `commands:\n  checks:\n    - name: declared\n      run: 'touch ${marker}'\n`);
  fs.writeFileSync(path.join(physical, 'README.md'), '# Fixture\n');
  fs.symlinkSync(physical, path.join(root, 'link'));
  const init = spawnSync('git', ['init', '-q'], { cwd: physical, encoding: 'utf8' });
  assert.equal(init.status, 0, `git init: ${init.error || ''}\n${init.stderr}`);
  this.root = root;
  this.physical = physical;
  this.link = path.join(root, 'link');
  this.runs = [];
});

Given(`${prefix}: the repository file {string} contains:`, { timeout: -1 }, function (file, content) {
  const full = path.join(this.physical, file);
  fs.mkdirSync(path.dirname(full), { recursive: true });
  fs.writeFileSync(full, content + '\n');
});

Given(`${prefix}: the outside file {string} contains:`, { timeout: -1 }, function (file, content) {
  const full = path.join(this.root, 'outside', file);
  fs.mkdirSync(path.dirname(full), { recursive: true });
  fs.writeFileSync(full, content + '\n');
});

Given(`${prefix}: the repository path {string} is a symlink to the outside path {string}`, { timeout: -1 }, function (inside, outside) {
  const full = path.join(this.physical, inside);
  fs.mkdirSync(path.dirname(full), { recursive: true });
  fs.symlinkSync(path.join(this.root, 'outside', outside), full);
});

function runDoctor(world, label, repo, selection) {
  fs.rmSync(path.join(world.physical, marker), { force: true });
  const args = [repo, ...selection];
  const result = spawnSync(binary, args, { encoding: 'utf8', env: { PATH: '/usr/bin:/bin', HOME: world.root } });
  assert.equal(result.error, undefined, `${label}: ${result.error}`);
  assert.notEqual(result.status, null, `${label}: process terminated by signal ${result.signal}`);
  const at = result.stdout.indexOf(heading);
  let section = null;
  if (at >= 0) {
    const rest = result.stdout.slice(at + heading.length);
    section = rest.slice(rest.indexOf('\n') + 1).trim();
  }
  world.runs.push({
    label: `${label} ${selection.join(' ')}`.trim(),
    status: result.status,
    stdout: result.stdout,
    stderr: result.stderr,
    section,
    checkRan: fs.existsSync(path.join(world.physical, marker)),
  });
}

When(`${prefix}: I run doctor on the physical root and on the symlink`, { timeout: -1 }, function () {
  runDoctor(this, 'physical root', this.physical, []);
  runDoctor(this, 'symlink', this.link, []);
});

When(`${prefix}: I run doctor on the physical root and on the symlink selecting {string}`, { timeout: -1 }, function (selection) {
  runDoctor(this, 'physical root', this.physical, [selection]);
  runDoctor(this, 'symlink', this.link, [selection]);
});

function describe(run) {
  return `${run.label}: exit ${run.status}\n${run.stdout}\n${run.stderr}`;
}

function entries(run) {
  assert.notEqual(run.section, null, `no module section: ${describe(run)}`);
  return run.section.split('\n').filter((line) => line.startsWith('- ')).map((line) => line.slice(2)).join(' | ');
}

Then(`${prefix}: every run ran the declared check`, { timeout: -1 }, function () {
  assert.ok(this.runs.length > 0, 'no runs');
  for (const run of this.runs) assert.ok(run.checkRan, `declared check did not run: ${describe(run)}`);
});

Then(`${prefix}: every run exited nonzero`, { timeout: -1 }, function () {
  for (const run of this.runs) assert.notEqual(run.status, 0, describe(run));
});

Then(`${prefix}: every run exited with the same code`, { timeout: -1 }, function () {
  for (const run of this.runs) assert.equal(run.status, this.runs[0].status, `${describe(run)}\nfirst: ${describe(this.runs[0])}`);
});

Then(`${prefix}: every module section lists exactly {string}`, { timeout: -1 }, function (expected) {
  for (const run of this.runs) assert.equal(entries(run), expected, describe(run));
});

Then(`${prefix}: every module section is clean`, { timeout: -1 }, function () {
  for (const run of this.runs) {
    assert.notEqual(run.section, null, `no module section: ${describe(run)}`);
    assert.equal(run.section, 'Clean: no old component paths.', describe(run));
  }
});

Then(`${prefix}: every module section matches the first run`, { timeout: -1 }, function () {
  for (const run of this.runs) {
    assert.notEqual(run.section, null, `no module section: ${describe(run)}`);
    assert.equal(run.section, this.runs[0].section, `${describe(run)}\nfirst: ${describe(this.runs[0])}`);
  }
});

Then(`${prefix}: no run has a module section`, { timeout: -1 }, function () {
  assert.ok(this.runs.length > 0, 'no runs');
  for (const run of this.runs) assert.equal(run.section, null, describe(run));
});

After({ timeout: -1 }, function () {
  while (folders.length > 0) fs.rmSync(folders.pop(), { recursive: true, force: true });
});

AfterAll({ timeout: -1 }, function () {
  if (binaryDir) fs.rmSync(binaryDir, { recursive: true, force: true });
});
