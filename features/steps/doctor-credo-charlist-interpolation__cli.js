const { After, AfterAll, Given, When, Then } = require('@cucumber/cucumber');
const { execFileSync, spawnSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const assertChecks = require('./doctor-credo-charlist-interpolation__observer/report.cjs');

let bin;
let doctor;

Given('doctor-credo-charlist-interpolation: mix.exs contains:', function (text) {
  this.charlistRepo = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-charlist-repo-'));
  const config = path.join(this.charlistRepo, '.kogen');
  fs.mkdirSync(config);
  fs.writeFileSync(path.join(config, 'project.yaml'), 'commands:\n  checks:\n    - name: test\n      run: mix test\n');
  fs.writeFileSync(path.join(config, 'models.yaml'), 'models:\n  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n');
  fs.writeFileSync(path.join(this.charlistRepo, 'mix.exs'), text + '\n');
});

When('doctor-credo-charlist-interpolation: I run kogen-doctor on the project', function () {
  if (!doctor) {
    bin = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-charlist-bin-'));
    const executable = path.join(bin, 'kogen-doctor');
    execFileSync('go', ['build', '-o', executable, '.'], { encoding: 'utf8' });
    fs.symlinkSync('/bin/sh', path.join(bin, 'sh'));
    fs.writeFileSync(path.join(bin, 'mix'), '#!/bin/sh\ncase "$*" in\n  "test"|"credo --strict --format oneline") exit 0;;\n  *) exit 2;;\nesac\n', { mode: 0o700 });
    fs.writeFileSync(path.join(bin, 'kogen-canon'), '#!/bin/sh\nexit 0\n', { mode: 0o700 });
    doctor = executable;
  }
  this.charlistResult = spawnSync(doctor, [this.charlistRepo], {
    encoding: 'utf8', env: { PATH: bin, HOME: this.charlistRepo },
  });
});

Then('doctor-credo-charlist-interpolation: the successful checks in order are:', function (table) {
  assertChecks(this.charlistResult, table.hashes());
});

After(function () {
  if (this.charlistRepo) fs.rmSync(this.charlistRepo, { recursive: true, force: true });
});

AfterAll(function () {
  if (bin) fs.rmSync(bin, { recursive: true, force: true });
});
