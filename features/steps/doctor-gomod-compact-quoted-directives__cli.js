const { Given, When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

Given('doctor-gomod-compact-quoted-directives: the repository go.mod contains:', function (mod) {
  this.mod = mod;
});

When('doctor-gomod-compact-quoted-directives: I run standalone doctor on the repository', { timeout: -1 }, function () {
  const work = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-gomod-'));
  try {
    const binary = path.join(work, 'kogen-doctor');
    const build = spawnSync('go', ['build', '-o', binary, '.'], { encoding: 'utf8' });
    if (build.error) throw build.error;
    assert.equal(build.status, 0, `go build got ${build.status}, want 0\n${build.stdout}${build.stderr}`);
    this.repo = path.join(fs.realpathSync(work), 'fixture');
    const config = path.join(this.repo, '.kogen');
    fs.mkdirSync(config, { recursive: true });
    fs.writeFileSync(path.join(config, 'project.yaml'), 'commands:\n  checks:\n    - name: ok\n      run: true\n');
    fs.writeFileSync(path.join(config, 'models.yaml'), 'models:\n  review: {executor: claude-code, model: claude-sonnet-5-5, effort: medium}\n');
    fs.writeFileSync(path.join(this.repo, 'go.mod'), this.mod + '\n');
    fs.writeFileSync(path.join(work, 'kogen-canon'), '#!/bin/sh\nexit 0\n', { mode: 0o755 });
    this.result = spawnSync(binary, [this.repo], {
      encoding: 'utf8',
      env: { PATH: [work, '/usr/bin', '/bin'].join(path.delimiter) },
    });
    if (this.result.error) throw this.result.error;
  } finally {
    fs.rmSync(work, { recursive: true, force: true });
  }
});

Then('doctor-gomod-compact-quoted-directives: doctor exits {int} and the Go module paths section is exactly:', function (status, body) {
  const heading = `\n## Go module paths for ${this.repo}\n\n`;
  const sections = this.result.stdout.split(heading);
  const got = [this.result.status, ...sections.slice(1)];
  const want = [status, `${body}\n\n`];
  assert.deepEqual(got, want, `module report got ${JSON.stringify(got)}, want ${JSON.stringify(want)}\n${this.result.stderr}`);
});

Then('doctor-gomod-compact-quoted-directives: doctor exits {int} and the report has no Go module paths section', function (status) {
  const { stdout, stderr } = this.result;
  assert.equal(this.result.status, status, `doctor got ${this.result.status}, want ${status}\n${stdout}\n${stderr}`);
  assert.match(stdout, /^# Checks for /, `got no report: ${stdout}\n${stderr}`);
  assert.ok(!stdout.includes('## Go module paths for '), `got a Go module paths section, want none\n${stdout}`);
});
