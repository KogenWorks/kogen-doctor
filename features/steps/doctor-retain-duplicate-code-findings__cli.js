const { Given, When, Then, setDefaultTimeout } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

setDefaultTimeout(110000);
const prefix = 'doctor-retain-duplicate-code-findings';
let binary;

function canonFindings(stdout) {
  const lines = stdout.split('\n');
  const start = lines.indexOf('## Canon review');
  assert.notEqual(start, -1, `report has no Canon review section: ${stdout}`);
  const found = [];
  for (const line of lines.slice(start + 1)) {
    if (line.startsWith('## ') || /^passed \d+ of \d+$/.test(line)) break;
    if (line.startsWith('- ')) found.push(line.slice(2));
  }
  return found;
}

Given(`${prefix}: the doctor binary is built`, function () {
  if (!binary) {
    binary = path.join(fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-bin-')), 'kogen-doctor');
    const result = spawnSync('go', ['build', '-o', binary, '.'], { encoding: 'utf8', timeout: 100000 });
    assert.equal(result.status, 0, `go build: ${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  }
  this.stubs = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-canon-stub-'));
});

Given(`${prefix}: a repository with no review role`, function () {
  this.repo = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-canon-repo-'));
  fs.mkdirSync(path.join(this.repo, '.kogen'));
  fs.writeFileSync(path.join(this.repo, '.kogen', 'project.yaml'), 'version: 1\ncommands:\n  checks:\n    - name: ok\n      run: "true"\n');
  fs.writeFileSync(path.join(this.repo, 'a.go'), 'package x\n');
});

Given(`${prefix}: kogen-canon check exits {int} and prints:`, function (code, output) {
  fs.writeFileSync(path.join(this.stubs, 'canon-output'), output + '\n');
  fs.writeFileSync(path.join(this.stubs, 'kogen-canon'), `#!/bin/sh\nif [ "$1" = rules ]; then echo rule; exit 0; fi\ncat '${path.join(this.stubs, 'canon-output')}'\nexit ${code}\n`, { mode: 0o755 });
});

When(`${prefix}: I run doctor on the repository`, function () {
  this.result = spawnSync(binary, [this.repo], { encoding: 'utf8', timeout: 100000, env: { ...process.env, PATH: `${this.stubs}:${process.env.PATH}`, OPENAI_API_KEY: '' } });
  assert.equal(this.result.error, undefined, `doctor: ${this.result.error}`);
  assert.notEqual(this.result.status, null, 'doctor terminated by signal');
});

Then(`${prefix}: the Canon review lists exactly these findings:`, function (expected) {
  assert.deepEqual(canonFindings(this.result.stdout), expected.split('\n'), this.result.stdout);
});

Then(`${prefix}: the Canon review lists no findings`, function () {
  assert.deepEqual(canonFindings(this.result.stdout), [], this.result.stdout);
});

Then(`${prefix}: the report has no count summary lines`, function () {
  const summaries = this.result.stdout.split('\n').filter((line) => /^[-\s]*\S+:\s*\d+\s*$/.test(line) && !/^(Exit code|Duration)/.test(line));
  assert.deepEqual(summaries, [], this.result.stdout);
});

Then(`${prefix}: the Canon review says no model judgment was made`, function () {
  const lines = this.result.stdout.split('\n');
  const start = lines.indexOf('## Canon review');
  assert.ok(lines.slice(start + 1).some((line) => line.startsWith('Review failed; no judgment was made')), this.result.stdout);
});
