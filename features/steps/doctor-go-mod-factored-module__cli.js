const { Given, When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

Given('doctor-go-mod-factored-module: checkout {string} has this go.mod:', function (name, mod) {
  this.name = name;
  this.mod = mod;
});

When('doctor-go-mod-factored-module: I run standalone doctor on the checkout', function () {
  const work = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-factored-'));
  try {
    const binary = path.join(work, 'doctor');
    const build = spawnSync('go', ['build', '-o', binary, '.'], { encoding: 'utf8' });
    if (build.error) throw build.error;
    assert.equal(build.status, 0, `go build got ${build.status}, want 0\n${build.stdout}${build.stderr}`);

    this.repo = path.join(work, 'repos', this.name);
    const config = path.join(this.repo, '.kogen');
    fs.mkdirSync(config, { recursive: true });
    fs.writeFileSync(path.join(config, 'project.yaml'), 'commands:\n  checks:\n    - name: ok\n      run: "true"\n');
    fs.writeFileSync(path.join(config, 'models.yaml'), 'models:\n  review: {executor: claude-code, model: claude-sonnet-5-5, effort: medium}\n');
    fs.writeFileSync(path.join(this.repo, 'go.mod'), this.mod + '\n');
    fs.writeFileSync(path.join(work, 'kogen-canon'), '#!/bin/sh\nexit 0\n', { mode: 0o755 });
    this.result = spawnSync(binary, [this.repo], {
      encoding: 'utf8',
      env: { ...process.env, PATH: `${work}${path.delimiter}${process.env.PATH}` },
    });
    if (this.result.error) throw this.result.error;
  } finally {
    fs.rmSync(work, { recursive: true, force: true });
  }
});

Then('doctor-go-mod-factored-module: the exit status is {int} and the module paths section reads:', function (status, expected) {
  const { stdout, stderr } = this.result;
  const heading = `\n## Go module paths for ${this.repo}\n\n`;
  const start = stdout.indexOf(heading);
  assert.notEqual(start, -1, `module paths report: got ${stdout}\n${stderr}, want ${heading.trim()}`);
  const section = stdout.slice(start + heading.length).trimEnd();
  const got = { status: this.result.status, section };
  const want = { status, section: expected };
  assert.deepEqual(got, want, `doctor got ${JSON.stringify(got)}, want ${JSON.stringify(want)}\n${stderr}`);
});
