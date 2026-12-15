const { Given, When, Then, After, AfterAll } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const prefix = 'doctor-paths-subpackage-named-kogen-canon';
let tools;
let binary;

Given(`${prefix}: the Doctor binary is built`, { timeout: -1 }, function () {
  if (binary) return;
  tools = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-path-tools-'));
  const target = path.join(tools, 'kogen-doctor');
  const build = spawnSync('go', ['build', '-o', target, '.'], { encoding: 'utf8' });
  if (build.error) throw build.error;
  assert.equal(build.status, 0, `go build: got ${build.status}, want 0\n${build.stdout}${build.stderr}`);
  fs.writeFileSync(path.join(tools, 'kogen-canon'), '#!/bin/sh\nexit 2\n', { mode: 0o755 });
  binary = target;
});

Given(`${prefix}: a checkout named {string}`, function (name) {
  this.work = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-path-fixture-'));
  this.repo = path.join(fs.realpathSync(this.work), name);
  const config = path.join(this.repo, '.kogen');
  fs.mkdirSync(config, { recursive: true });
  fs.writeFileSync(path.join(config, 'project.yaml'), 'commands:\n  checks:\n    - name: ok\n      run: true\n');
  fs.writeFileSync(path.join(config, 'models.yaml'), 'models:\n  review: {executor: claude-code, model: claude-sonnet-5-5, effort: medium}\n');
});

Given(`${prefix}: the file {string} contains:`, function (name, contents) {
  const file = path.join(this.repo, name);
  fs.mkdirSync(path.dirname(file), { recursive: true });
  fs.writeFileSync(file, contents + '\n');
});

When(`${prefix}: I run standalone Doctor on the checkout`, function () {
  this.result = spawnSync(binary, [this.repo], {
    encoding: 'utf8',
    env: { ...process.env, PATH: `${tools}${path.delimiter}${process.env.PATH}` },
  });
  if (this.result.error) throw this.result.error;
});

Then(`${prefix}: Doctor exits {int} and the Go module paths section is exactly:`, function (status, expected) {
  const sections = this.result.stdout.split(`\n## Go module paths for ${this.repo}\n\n`);
  const got = { status: this.result.status, body: sections.length === 2 ? sections[1] : undefined };
  const want = { status, body: expected + '\n\n' };
  assert.deepEqual(got, want, `Go module paths got ${JSON.stringify(got)}, want ${JSON.stringify(want)}\n${this.result.stderr}`);
});

After(function () {
  if (this.work) fs.rmSync(this.work, { recursive: true, force: true });
});

AfterAll(function () {
  if (tools) fs.rmSync(tools, { recursive: true, force: true });
});
