const { After, Given, When, Then } = require('@cucumber/cucumber');
const { execFileSync, spawnSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const assertOutcome = require('./doctor-mix-elixir-char-literals__observer/report.cjs');

Given('doctor-mix-elixir-char-literals: the repository declares a test check running mix test', function () {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-mix-chars-'));
  const repo = path.join(root, 'repo');
  this.mixCharacters = { root, repo };
  fs.mkdirSync(path.join(repo, '.kogen'), { recursive: true });
  fs.writeFileSync(path.join(repo, '.kogen', 'project.yaml'), 'commands:\n  checks:\n    - name: test\n      run: mix test\n');
  fs.writeFileSync(path.join(repo, '.kogen', 'models.yaml'), 'models:\n  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n');
});

Given('doctor-mix-elixir-char-literals: mix.exs contains:', function (text) {
  const body = text.replace(/^/gm, '  ');
  fs.writeFileSync(path.join(this.mixCharacters.repo, 'mix.exs'), `defmodule Fixture.MixProject do\n${body}\nend\n`);
});

When('doctor-mix-elixir-char-literals: I run kogen-doctor on the repository', function () {
  const fixture = this.mixCharacters;
  const bin = path.join(fixture.root, 'bin');
  fs.mkdirSync(bin);
  const doctor = path.join(bin, 'kogen-doctor');
  execFileSync('go', ['build', '-o', doctor, '.'], { encoding: 'utf8' });
  fs.symlinkSync('/bin/sh', path.join(bin, 'sh'));
  fs.writeFileSync(path.join(bin, 'kogen-canon'), '#!/bin/sh\nexit 0\n', { mode: 0o700 });
  fs.writeFileSync(path.join(bin, 'mix'), '#!/bin/sh\nprintf "<%s>" "$@" >> "${0%/*}/mix.log"\nprintf "\\n" >> "${0%/*}/mix.log"\n', { mode: 0o700 });
  fixture.mixLog = path.join(bin, 'mix.log');
  fs.writeFileSync(fixture.mixLog, '');
  fixture.result = spawnSync(doctor, [fixture.repo], { encoding: 'utf8', env: { PATH: bin, HOME: fixture.root } });
});

Then('doctor-mix-elixir-char-literals: the completed checks and Mix calls are in this order:', function (table) {
  const { result, mixLog } = this.mixCharacters;
  assertOutcome(result, fs.readFileSync(mixLog, 'utf8'), table.hashes());
});

After(function () {
  if (this.mixCharacters) fs.rmSync(this.mixCharacters.root, { recursive: true, force: true });
});
