const { Given, When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

Given('doctor-paths-quoted-gomod-slashes: the repository go.mod is:', function (mod) {
  this.mod = mod;
});

When('doctor-paths-quoted-gomod-slashes: I run standalone doctor on the repository', function () {
  const work = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-paths-'));
  try {
    const binary = path.join(work, 'kogen-doctor');
    const build = spawnSync('go', ['build', '-o', binary, '.'], { encoding: 'utf8' });
    if (build.error) throw build.error;
    assert.equal(build.status, 0, `go build got ${build.status}, want 0\n${build.stdout}${build.stderr}`);
    this.repo = path.join(work, 'fixture');
    const config = path.join(this.repo, '.kogen');
    fs.mkdirSync(config, { recursive: true });
    fs.writeFileSync(path.join(config, 'project.yaml'), 'commands:\n  checks:\n    - name: ok\n      run: true\n');
    fs.writeFileSync(path.join(config, 'models.yaml'), 'models:\n  review: {executor: claude-code, model: claude-sonnet-5-5, effort: medium}\n');
    fs.writeFileSync(path.join(this.repo, 'go.mod'), this.mod + '\n');
    fs.writeFileSync(path.join(work, 'kogen-canon'), '#!/bin/sh\nexit 2\n', { mode: 0o755 });
    const result = spawnSync(binary, [this.repo], {
      encoding: 'utf8',
      env: { ...process.env, PATH: `${work}${path.delimiter}${process.env.PATH}` },
    });
    if (result.error) throw result.error;
    assert.ok(result.status === 0 || result.status === 1,
      `doctor got status ${result.status}, want 0 or 1\n${result.stderr}`);
    this.stdout = result.stdout;
  } finally {
    fs.rmSync(work, { recursive: true, force: true });
  }
});

Then('doctor-paths-quoted-gomod-slashes: the Go module paths section contains exactly:', function (expected) {
  const heading = `\n## Go module paths for ${this.repo}\n\n`;
  const start = this.stdout.indexOf(heading);
  const got = start === -1 ? '<section missing>' : this.stdout.slice(start + heading.length).trimEnd();
  assert.equal(got, expected, `Go module paths section got ${JSON.stringify(got)}, want ${JSON.stringify(expected)}`);
});

Then('doctor-paths-quoted-gomod-slashes: the report has no Go module paths section', function () {
  assert.match(this.stdout, /^# Checks for /, `got no report: ${this.stdout}`);
  assert.ok(!this.stdout.includes('## Go module paths for '), `got a Go module paths section, want none\n${this.stdout}`);
});
