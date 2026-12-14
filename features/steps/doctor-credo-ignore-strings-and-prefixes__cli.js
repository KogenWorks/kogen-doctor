const { After, Given, When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const { execFileSync, spawnSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const assertOutcome = require('./doctor-credo-ignore-strings-and-prefixes__observer/report.cjs');

const checksFrom = (table) => table.hashes().map(({ name, command }) => ({ name, run: command }));

Given('doctor-credo-ignore-strings-and-prefixes: the repository declares these checks:', function (table) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-credo-selection-'));
  const repo = path.join(root, 'repo');
  this.credoSelection = { root, repo, checks: checksFrom(table) };
  fs.mkdirSync(path.join(repo, '.kogen'), { recursive: true });
  fs.writeFileSync(path.join(repo, '.kogen', 'models.yaml'), 'models:\n  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n');
});

Given('doctor-credo-ignore-strings-and-prefixes: the repository also declares these checks:', function (table) {
  this.credoSelection.checks.push(...checksFrom(table));
});

Given('doctor-credo-ignore-strings-and-prefixes: mix.exs contains:', function (contents) {
  fs.writeFileSync(path.join(this.credoSelection.repo, 'mix.exs'), contents + '\n');
});

When('doctor-credo-ignore-strings-and-prefixes: I run kogen-doctor on the repository', function () {
  const fixture = this.credoSelection;
  fs.writeFileSync(path.join(fixture.repo, '.kogen', 'project.yaml'), JSON.stringify({ commands: { checks: fixture.checks } }));
  const bin = path.join(fixture.root, 'bin');
  fs.mkdirSync(bin);
  const doctor = path.join(bin, 'kogen-doctor');
  execFileSync('go', ['build', '-o', doctor, '.'], { encoding: 'utf8' });
  fs.writeFileSync(path.join(bin, 'kogen-canon'), '#!/bin/sh\nexit 0\n', { mode: 0o700 });
  fs.writeFileSync(path.join(bin, 'mix'), '#!/bin/sh\nprintf "%s\\n" "$*" >> "${0%/*}/mix.log"\n', { mode: 0o700 });
  fixture.mixLog = path.join(bin, 'mix.log');
  fs.writeFileSync(fixture.mixLog, '');
  fixture.result = spawnSync(doctor, [fixture.repo], {
    encoding: 'utf8',
    env: { ...process.env, PATH: `${bin}${path.delimiter}${process.env.PATH}` },
  });
  assert.ifError(fixture.result.error);
});

Then('doctor-credo-ignore-strings-and-prefixes: the ordered completed checks and Mix calls match:', function (table) {
  const { result, mixLog } = this.credoSelection;
  assertOutcome(result, fs.readFileSync(mixLog, 'utf8'), table.hashes());
});

After(function () {
  if (this.credoSelection) fs.rmSync(this.credoSelection.root, { recursive: true, force: true });
});
