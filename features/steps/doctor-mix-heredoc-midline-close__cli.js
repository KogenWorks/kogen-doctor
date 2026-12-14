const { After, Given, When, Then } = require('@cucumber/cucumber');
const { execFileSync, spawnSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const assertChecks = require('./doctor-mix-heredoc-midline-close__observer/report.cjs');

Given('doctor-mix-heredoc-midline-close: the project declares a test check and its mix.exs contains:', function (text) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-mix-heredoc-'));
  const repo = path.join(root, 'repo');
  this.heredocProject = { root, repo };
  fs.mkdirSync(path.join(repo, '.kogen'), { recursive: true });
  fs.writeFileSync(path.join(repo, '.kogen', 'project.yaml'), 'commands:\n  checks:\n    - name: test\n      run: mix test\n');
  fs.writeFileSync(path.join(repo, '.kogen', 'models.yaml'), 'models:\n  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n');
  fs.writeFileSync(path.join(repo, 'mix.exs'), text + '\n');
});

When('doctor-mix-heredoc-midline-close: I run kogen-doctor on the project', function () {
  const fixture = this.heredocProject;
  const bin = path.join(fixture.root, 'bin');
  fs.mkdirSync(bin);
  const doctor = path.join(bin, 'kogen-doctor');
  execFileSync('go', ['build', '-o', doctor, '.'], { encoding: 'utf8' });
  fs.symlinkSync('/bin/sh', path.join(bin, 'sh'));
  for (const command of ['mix', 'kogen-canon']) {
    fs.writeFileSync(path.join(bin, command), '#!/bin/sh\nexit 0\n', { mode: 0o700 });
  }
  fixture.result = spawnSync(doctor, [fixture.repo], { encoding: 'utf8', env: { PATH: bin, HOME: fixture.root } });
});

Then('doctor-mix-heredoc-midline-close: the successful checks in order are:', function (table) {
  assertChecks(this.heredocProject.result, table.hashes());
});

After(function () {
  if (this.heredocProject) fs.rmSync(this.heredocProject.root, { recursive: true, force: true });
});
