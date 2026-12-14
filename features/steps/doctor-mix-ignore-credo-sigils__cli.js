const { After, Given, When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const { execFileSync, spawnSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const assertOutcome = require('./doctor-mix-ignore-credo-sigils__observer/report.cjs');

Given('doctor-mix-ignore-credo-sigils: the Mix project with a declared test check contains:', function (contents) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-mix-sigils-'));
  this.sigilFixture = { root, repo: path.join(root, 'repo'), bin: path.join(root, 'bin') };
  const { repo, bin } = this.sigilFixture;
  const config = path.join(repo, '.kogen');
  fs.mkdirSync(config, { recursive: true });
  fs.mkdirSync(bin);
  fs.symlinkSync('/bin/sh', path.join(bin, 'sh'));
  fs.writeFileSync(path.join(repo, 'mix.exs'), contents + '\n');
  fs.writeFileSync(path.join(config, 'project.yaml'), 'commands:\n  checks:\n    - {name: test, run: mix test}\n');
  fs.writeFileSync(path.join(config, 'models.yaml'), 'models:\n  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n');
  fs.writeFileSync(path.join(bin, 'kogen-canon'), '#!/bin/sh\nexit 0\n', { mode: 0o700 });
  fs.writeFileSync(path.join(bin, 'mix'), '#!/bin/sh\nprintf "%s\\n" "$*" >> "${0%/*}/mix.log"\n', { mode: 0o700 });
  fs.writeFileSync(path.join(bin, 'mix.log'), '');
});

When('doctor-mix-ignore-credo-sigils: I run kogen-doctor on the project', function () {
  const fixture = this.sigilFixture;
  const doctor = path.join(fixture.root, 'kogen-doctor');
  execFileSync('go', ['build', '-trimpath', '-o', doctor, '.'], { stdio: 'pipe' });
  fixture.result = spawnSync(doctor, [fixture.repo], { encoding: 'utf8', env: { PATH: fixture.bin } });
  assert.ifError(fixture.result.error);
});

Then('doctor-mix-ignore-credo-sigils: the ordered successful checks and Mix calls are:', function (table) {
  const { result, bin } = this.sigilFixture;
  assertOutcome(result, fs.readFileSync(path.join(bin, 'mix.log'), 'utf8'), table.hashes());
});

After(function () {
  if (this.sigilFixture) fs.rmSync(this.sigilFixture.root, { recursive: true, force: true });
});
