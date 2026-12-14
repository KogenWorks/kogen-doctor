const { After, AfterAll, Given, When, Then } = require('@cucumber/cucumber');
const { execFileSync, spawnSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const assertChecks = require('./doctor-heredoc-sigil-close__observer/report.cjs');

let bin;
let doctor;

Given('doctor-heredoc-sigil-close: the project declares the test check', function () {
  this.sigilRepo = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-sigil-repo-'));
  const config = path.join(this.sigilRepo, '.kogen');
  fs.mkdirSync(config);
  fs.writeFileSync(path.join(config, 'project.yaml'), 'commands:\n  checks:\n    - name: test\n      run: mix test\n');
  fs.writeFileSync(path.join(config, 'models.yaml'), 'models:\n  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n');
});

Given('doctor-heredoc-sigil-close: mix.exs contains:', function (text) {
  fs.writeFileSync(path.join(this.sigilRepo, 'mix.exs'), text + '\n');
});

When('doctor-heredoc-sigil-close: I run kogen-doctor on the project', function () {
  if (!doctor) {
    bin = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-sigil-bin-'));
    const executable = path.join(bin, 'kogen-doctor');
    execFileSync('go', ['build', '-o', executable, '.'], { encoding: 'utf8' });
    fs.symlinkSync('/bin/sh', path.join(bin, 'sh'));
    for (const command of ['mix', 'kogen-canon']) {
      fs.writeFileSync(path.join(bin, command), '#!/bin/sh\nexit 0\n', { mode: 0o700 });
    }
    doctor = executable;
  }
  this.sigilResult = spawnSync(doctor, [this.sigilRepo], {
    encoding: 'utf8', env: { PATH: bin, HOME: this.sigilRepo },
  });
});

Then('doctor-heredoc-sigil-close: the successful checks in order are:', function (table) {
  assertChecks(this.sigilResult, table.hashes());
});

After(function () {
  if (this.sigilRepo) fs.rmSync(this.sigilRepo, { recursive: true, force: true });
});

AfterAll(function () {
  if (bin) fs.rmSync(bin, { recursive: true, force: true });
});
