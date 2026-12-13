const { Given, When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const prefix = 'doctor-let-declared-checks-finish';
const timeout = { timeout: -1 };
let binary;

function tmpDir(label) {
  return fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), `dldcf-${label}-`)));
}

function yamlQuote(s) {
  return `'${s.replace(/'/g, "''")}'`;
}

function sectionOf(report, name) {
  const lines = report.split('\n');
  const start = lines.findIndex((l) => l === `## ${name}`);
  assert.notEqual(start, -1, `no section for check "${name}" in report:\n${report}`);
  let end = lines.length;
  for (let i = start + 1; i < lines.length; i++) {
    if (/^#{1,6}\s/.test(lines[i])) {
      end = i;
      break;
    }
  }
  return lines.slice(start, end);
}

Given(`${prefix}: the kogen-doctor binary is built`, timeout, function () {
  if (!binary) {
    binary = path.join(tmpDir('bin'), 'kogen-doctor');
    const r = spawnSync('go', ['build', '-o', binary, '.'], { cwd: process.cwd(), encoding: 'utf8' });
    assert.equal(r.status, 0, `go build failed: ${r.error || ''}\n${r.stdout}\n${r.stderr}`);
  }
  this.bin = binary;
  this.marker = path.join(tmpDir('marker'), 'marker-file');
});

Given(`${prefix}: a scratch repository whose project.yaml declares these checks:`, timeout, function (table) {
  const repo = tmpDir('repo');
  fs.mkdirSync(path.join(repo, '.kogen'));
  const lines = ['version: 1', 'commands:', '  checks:'];
  for (const row of table.hashes()) {
    lines.push(`    - name: ${yamlQuote(row.name)}`);
    lines.push(`      run: ${yamlQuote(row.run.split('<marker>').join(this.marker))}`);
  }
  fs.writeFileSync(path.join(repo, '.kogen', 'project.yaml'), lines.join('\n') + '\n');
  this.repo = repo;
});

When(`${prefix}: I run kogen-doctor on the scratch repository`, timeout, function () {
  const stubs = tmpDir('stubs');
  fs.writeFileSync(path.join(stubs, 'kogen-canon'), '#!/bin/sh\nexit 1\n', { mode: 0o755 });
  const r = spawnSync(this.bin, [this.repo], { encoding: 'utf8', env: { ...process.env, PATH: `${stubs}:${process.env.PATH}`, OPENAI_API_KEY: '' } });
  assert.equal(r.error, undefined, `could not run ${this.bin}: ${r.error}`);
  assert.notEqual(r.status, null, 'kogen-doctor terminated by signal');
  this.report = r.stdout;
  this.stderr = r.stderr;
});

Then(`${prefix}: the section for {string} shows exit code {int}`, timeout, function (name, code) {
  const sec = sectionOf(this.report, name);
  assert.ok(sec.includes(`Exit code: ${code}`), `section ${name} lacks exit code ${code}:\n${sec.join('\n')}`);
});

Then(`${prefix}: the section for {string} shows a duration of at least {int} seconds`, timeout, function (name, seconds) {
  const sec = sectionOf(this.report, name);
  const line = sec.find((l) => l.startsWith('Duration: '));
  assert.ok(line, `section ${name} lacks a duration:\n${sec.join('\n')}`);
  assert.ok(parseFloat(line.slice('Duration: '.length)) >= seconds, `section ${name} duration ${line} is shorter than ${seconds} seconds`);
});

Then(`${prefix}: the section for {string} has the line {string}`, timeout, function (name, line) {
  const sec = sectionOf(this.report, name);
  assert.ok(sec.includes(line), `section ${name} lacks the line ${JSON.stringify(line)}:\n${sec.join('\n')}`);
});

Then(`${prefix}: the report does not say a check timed out`, timeout, function () {
  assert.ok(!/timed out/i.test(this.report), `report was:\n${this.report}`);
});

Then(`${prefix}: the marker file contains {string}`, timeout, function (text) {
  assert.ok(fs.existsSync(this.marker), `marker file ${this.marker} was not created; report:\n${this.report}`);
  assert.equal(fs.readFileSync(this.marker, 'utf8'), `${text}\n`);
});

Then(`${prefix}: the last line of the report is {string}`, timeout, function (line) {
  const lines = this.report.split('\n').filter((l) => l.trim() !== '');
  assert.equal(lines[lines.length - 1], line, `report was:\n${this.report}`);
});

Then(`${prefix}: the production check runner has no elapsed-time cutoff`, timeout, function () {
  const source = fs.readFileSync(path.join(process.cwd(), 'checks.go'), 'utf8');
  const cutoff = source.match(/checkLimit|WithTimeout|WithDeadline|time\.After|time\.Tick|time\.NewTimer|SetDeadline|WaitDelay|timed out/g);
  assert.equal(cutoff, null, `checks.go still has an elapsed-time cutoff: ${cutoff}`);
});

Then(`${prefix}: the TestRunCheck regression passes and no longer expects a timeout`, timeout, function () {
  const test = fs.readFileSync(path.join(process.cwd(), 'checks_test.go'), 'utf8');
  assert.ok(!/timed out|checkLimit/.test(test), 'checks_test.go still expects a timeout');
  const r = spawnSync('go', ['test', '-count=1', '-run', '^TestRunCheck$', '.'], { cwd: process.cwd(), encoding: 'utf8' });
  assert.equal(r.status, 0, `go test -run ^TestRunCheck$ . failed:\n${r.stdout}\n${r.stderr}`);
});
