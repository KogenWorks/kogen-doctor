const { After, Given, When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const { execFileSync, spawnSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const assertOutcome = require('./doctor-ignore-commented-kogen-credo-in-mix__observer/report.cjs');

Given('doctor-ignore-commented-kogen-credo-in-mix: the repository declares these checks:', function (table) {
  this.credoRoot = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-commented-credo-'));
  this.repo = path.join(this.credoRoot, 'repo');
  fs.mkdirSync(path.join(this.repo, '.kogen'), { recursive: true });
  const checks = table.hashes().map(({ name, command }) => ({ name, run: command }));
  fs.writeFileSync(path.join(this.repo, '.kogen', 'project.yaml'), JSON.stringify({ commands: { checks } }));
  fs.writeFileSync(path.join(this.repo, '.kogen', 'models.yaml'), 'models:\n  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n');
});

Given('doctor-ignore-commented-kogen-credo-in-mix: mix.exs contains:', function (contents) {
  fs.writeFileSync(path.join(this.repo, 'mix.exs'), contents + '\n');
});

When('doctor-ignore-commented-kogen-credo-in-mix: I run kogen-doctor on the repository', function () {
  const bin = path.join(this.credoRoot, 'bin');
  fs.mkdirSync(bin);
  const doctor = path.join(bin, 'kogen-doctor');
  execFileSync('go', ['build', '-o', doctor, '.'], { encoding: 'utf8' });
  fs.writeFileSync(path.join(bin, 'kogen-canon'), '#!/bin/sh\nexit 0\n', { mode: 0o700 });
  fs.writeFileSync(path.join(bin, 'mix'), '#!/bin/sh\nprintf "%s\\n" "$*" >> "${0%/*}/mix.log"\n', { mode: 0o700 });
  this.mixLog = path.join(bin, 'mix.log');
  fs.writeFileSync(this.mixLog, '');
  this.result = spawnSync(doctor, [this.repo], {
    encoding: 'utf8',
    env: { ...process.env, PATH: `${bin}${path.delimiter}${process.env.PATH}` },
  });
  assert.ifError(this.result.error);
});

Then('doctor-ignore-commented-kogen-credo-in-mix: the completed checks and Mix calls are exactly:', function (table) {
  assertOutcome(this.result, fs.readFileSync(this.mixLog, 'utf8'), table.hashes());
});

After(function () {
  if (this.credoRoot) fs.rmSync(this.credoRoot, { recursive: true, force: true });
});
