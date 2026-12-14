const { After, AfterAll, Given, When, Then } = require('@cucumber/cucumber');
const { execFileSync, spawnSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const assertChecks = require('./doctor-credo-digit-sigils__observer/report.cjs');

let bin;
let doctor;

Given('doctor-credo-digit-sigils: mix.exs contains:', function (text) {
  this.digitSigilRepo = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-digit-sigil-repo-'));
  const config = path.join(this.digitSigilRepo, '.kogen');
  fs.mkdirSync(config);
  fs.writeFileSync(path.join(config, 'project.yaml'), 'commands:\n  checks:\n    - name: test\n      run: mix test\n');
  fs.writeFileSync(path.join(config, 'models.yaml'), 'models:\n  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n');
  fs.writeFileSync(path.join(this.digitSigilRepo, 'mix.exs'), text + '\n');
});

When('doctor-credo-digit-sigils: I run Doctor on the project', function () {
  if (!doctor) {
    bin = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-digit-sigil-bin-'));
    const executable = path.join(bin, 'kogen-doctor');
    execFileSync('go', ['build', '-trimpath', '-o', executable, '.'], { encoding: 'utf8' });
    fs.symlinkSync('/bin/sh', path.join(bin, 'sh'));
    for (const command of ['mix', 'kogen-canon']) {
      fs.writeFileSync(path.join(bin, command), '#!/bin/sh\nexit 0\n', { mode: 0o700 });
    }
    doctor = executable;
  }
  this.digitSigilResult = spawnSync(doctor, [this.digitSigilRepo], {
    encoding: 'utf8', env: { PATH: bin, HOME: this.digitSigilRepo },
  });
});

Then('doctor-credo-digit-sigils: the successful checks in order are:', function (table) {
  assertChecks(this.digitSigilResult, table.hashes());
});

After(function () {
  if (this.digitSigilRepo) fs.rmSync(this.digitSigilRepo, { recursive: true, force: true });
});

AfterAll(function () {
  if (bin) fs.rmSync(bin, { recursive: true, force: true });
});
