const { After, AfterAll, Given, When, Then } = require('@cucumber/cucumber');
const { execFileSync, spawnSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const observe = require('./doctor-credo-raw-sigil-backslash__observer/report.cjs');

let bin;
let doctor;

Given('doctor-credo-raw-sigil-backslash: a project declaring only the check {string} with command {string}', function (name, command) {
  this.repo = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-credo-raw-sigil-repo-'));
  const config = path.join(this.repo, '.kogen');
  fs.mkdirSync(config);
  fs.writeFileSync(path.join(config, 'project.yaml'), JSON.stringify({ commands: { checks: [{ name, run: command }] } }));
  fs.writeFileSync(path.join(config, 'models.yaml'), 'models:\n  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n');
});

Given('doctor-credo-raw-sigil-backslash: mix.exs contains:', function (text) {
  fs.writeFileSync(path.join(this.repo, 'mix.exs'), text + '\n');
});

When('doctor-credo-raw-sigil-backslash: I run Doctor on the project', function () {
  if (!doctor) {
    bin = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-credo-raw-sigil-bin-'));
    const executable = path.join(bin, 'kogen-doctor');
    execFileSync('go', ['build', '-trimpath', '-o', executable, '.'], { encoding: 'utf8' });
    fs.symlinkSync('/bin/sh', path.join(bin, 'sh'));
    for (const command of ['mix', 'kogen-canon']) {
      fs.writeFileSync(path.join(bin, command), '#!/bin/sh\nexit 0\n', { mode: 0o700 });
    }
    doctor = executable;
  }
  this.result = spawnSync(doctor, [this.repo], { encoding: 'utf8', env: { PATH: bin, HOME: this.repo } });
});

Then('doctor-credo-raw-sigil-backslash: the successful checks in order are:', function (table) {
  observe(this.result, table.hashes());
});

After(function () {
  if (this.repo) fs.rmSync(this.repo, { recursive: true, force: true });
});

AfterAll(function () {
  if (bin) fs.rmSync(bin, { recursive: true, force: true });
});
