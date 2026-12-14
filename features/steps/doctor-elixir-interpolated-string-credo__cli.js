const { After, AfterAll, Given, When, Then } = require('@cucumber/cucumber');
const { execFileSync, spawnSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const assertChecks = require('./doctor-elixir-interpolated-string-credo__observer/report.cjs');

let bin;
let doctor;

Given('doctor-elixir-interpolated-string-credo: the project declares a test check', function () {
  this.interpolationRepo = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-interpolation-repo-'));
  const config = path.join(this.interpolationRepo, '.kogen');
  fs.mkdirSync(config);
  fs.writeFileSync(path.join(config, 'project.yaml'), 'commands:\n  checks:\n    - name: test\n      run: mix test\n');
  fs.writeFileSync(path.join(config, 'models.yaml'), 'models:\n  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n');
});

Given('doctor-elixir-interpolated-string-credo: mix.exs contains:', function (text) {
  fs.writeFileSync(path.join(this.interpolationRepo, 'mix.exs'), text + '\n');
});

When('doctor-elixir-interpolated-string-credo: I run kogen-doctor on the project', function () {
  if (!doctor) {
    bin = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-interpolation-bin-'));
    const executable = path.join(bin, 'kogen-doctor');
    execFileSync('go', ['build', '-o', executable, '.'], { encoding: 'utf8' });
    fs.symlinkSync('/bin/sh', path.join(bin, 'sh'));
    fs.writeFileSync(path.join(bin, 'mix'), '#!/bin/sh\ncase "$*" in\n  "test"|"credo --strict --format oneline") exit 0;;\n  *) exit 2;;\nesac\n', { mode: 0o700 });
    fs.writeFileSync(path.join(bin, 'kogen-canon'), '#!/bin/sh\nexit 0\n', { mode: 0o700 });
    doctor = executable;
  }
  this.interpolationResult = spawnSync(doctor, [this.interpolationRepo], { encoding: 'utf8', env: { PATH: bin, HOME: this.interpolationRepo } });
});

Then('doctor-elixir-interpolated-string-credo: the successful checks in order are:', function (table) {
  assertChecks(this.interpolationResult, table.hashes());
});

After(function () {
  if (this.interpolationRepo) fs.rmSync(this.interpolationRepo, { recursive: true, force: true });
});

AfterAll(function () {
  if (bin) fs.rmSync(bin, { recursive: true, force: true });
});
