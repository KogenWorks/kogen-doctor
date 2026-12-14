const { After, Given, When, Then } = require('@cucumber/cucumber');
const { execFileSync, spawnSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const observe = require('./doctor-credo-tilde-char-literal__observer/report.cjs');

Given('doctor-credo-tilde-char-literal: a repository declaring only mix test with this mix.exs:', function (text) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-tilde-'));
  this.tildeFixture = { root };
  const repo = path.join(root, 'repo');
  const bin = path.join(root, 'bin');
  fs.mkdirSync(path.join(repo, '.kogen'), { recursive: true });
  fs.mkdirSync(bin);
  fs.writeFileSync(path.join(repo, '.kogen', 'project.yaml'), 'commands:\n  checks:\n    - name: test\n      run: mix test\n');
  fs.writeFileSync(path.join(repo, '.kogen', 'models.yaml'), 'models:\n  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n');
  fs.writeFileSync(path.join(repo, 'mix.exs'), text + '\n');
  fs.symlinkSync('/bin/sh', path.join(bin, 'sh'));
  fs.writeFileSync(path.join(bin, 'kogen-canon'), '#!/bin/sh\nexit 0\n', { mode: 0o700 });
  fs.writeFileSync(path.join(bin, 'mix'), '#!/bin/sh\nprintf "<%s>" "$@" >> "$HOME/mix.log"\nprintf "\\n" >> "$HOME/mix.log"\n', { mode: 0o700 });
  fs.writeFileSync(path.join(root, 'mix.log'), '');
});

When('doctor-credo-tilde-char-literal: I run kogen-doctor on the repository', { timeout: 120000 }, function () {
  const { root } = this.tildeFixture;
  const bin = path.join(root, 'bin');
  const doctor = path.join(bin, 'kogen-doctor');
  execFileSync('go', ['build', '-trimpath', '-o', doctor, '.'], { stdio: 'pipe' });
  this.tildeFixture.result = spawnSync(doctor, [path.join(root, 'repo')], { encoding: 'utf8', env: { PATH: bin, HOME: root } });
});

Then('doctor-credo-tilde-char-literal: the successful checks run in this order:', function (table) {
  const { root, result } = this.tildeFixture;
  observe(result, fs.readFileSync(path.join(root, 'mix.log'), 'utf8'), table.hashes());
});

After(function () {
  if (this.tildeFixture) fs.rmSync(this.tildeFixture.root, { recursive: true, force: true });
});
