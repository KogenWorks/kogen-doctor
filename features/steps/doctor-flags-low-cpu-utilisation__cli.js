'use strict';

const { Given, When, Then, After, AfterAll } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const prefix = 'doctor-flags-low-cpu-utilisation';
const timeout = { timeout: -1 };
const utilisationPattern = /^Utilisation: (\d+)% \((\d+\.\d) CPU seconds in (\d+\.\d) seconds on (\d+) cores\)$/;

let buildDir;
let builtBinary;

function tmpDir(label) {
  return fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), `dflcu-${label}-`)));
}

function remove(dir) {
  if (dir) fs.rmSync(dir, { recursive: true, force: true });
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

function parseUtilisationAfterDuration(report, name) {
  const nonEmpty = sectionOf(report, name).filter((l) => l.trim() !== '');
  const durIdx = nonEmpty.findIndex((l) => l.startsWith('Duration: '));
  assert.notEqual(durIdx, -1, `section ${name} lacks a Duration line:\n${nonEmpty.join('\n')}`);
  const line = nonEmpty[durIdx + 1] || '';
  assert.ok(line.startsWith('Utilisation: ') && line.endsWith(' cores)'), `expected Utilisation line right after Duration in section ${name}, got ${JSON.stringify(line)}\nsection:\n${nonEmpty.join('\n')}`);
  const match = utilisationPattern.exec(line);
  assert.ok(match, `utilisation line does not match expected format: ${JSON.stringify(line)}`);
  const cores = Number(match[4]);
  assert.equal(cores, os.cpus().length, `expected ${os.cpus().length} cores in utilisation line, got ${cores}: ${line}`);
  return {
    line,
    percent: Number(match[1]),
    cpu: Number.parseFloat(match[2]),
    wall: Number.parseFloat(match[3]),
    cores,
    nonEmpty,
    utilIdx: durIdx + 1,
  };
}

Given(`${prefix}: the kogen-doctor binary is built`, timeout, function () {
  if (!builtBinary) {
    buildDir = tmpDir('bin');
    builtBinary = path.join(buildDir, 'kogen-doctor');
    const r = spawnSync('go', ['build', '-o', builtBinary, '.'], { cwd: process.cwd(), encoding: 'utf8' });
    assert.equal(r.status, 0, `go build failed: ${r.error || ''}\n${r.stdout}\n${r.stderr}`);
  }
  this.bin = builtBinary;
  this.tempDirs = [];
});

Given(`${prefix}: a scratch repository whose project.yaml declares these checks:`, timeout, function (table) {
  const repo = tmpDir('repo');
  this.tempDirs.push(repo);
  fs.mkdirSync(path.join(repo, '.kogen'));
  const lines = ['version: 1', 'commands:', '  checks:'];
  for (const row of table.hashes()) {
    lines.push(`    - name: ${yamlQuote(row.name)}`);
    lines.push(`      run: ${yamlQuote(row.run)}`);
  }
  fs.writeFileSync(path.join(repo, '.kogen', 'project.yaml'), lines.join('\n') + '\n');
  fs.writeFileSync(
    path.join(repo, '.kogen', 'models.yaml'),
    'models:\n  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n',
  );
  this.repo = repo;
});

When(`${prefix}: I run kogen-doctor on the scratch repository`, timeout, function () {
  const stubs = tmpDir('stubs');
  this.tempDirs.push(stubs);
  fs.writeFileSync(path.join(stubs, 'kogen-canon'), '#!/bin/sh\nexit 0\n', { mode: 0o755 });
  const r = spawnSync(this.bin, [this.repo], {
    encoding: 'utf8',
    env: { ...process.env, PATH: `${stubs}${path.delimiter}${process.env.PATH}` },
  });
  assert.equal(r.error, undefined, `could not run ${this.bin}: ${r.error}`);
  assert.notEqual(r.status, null, 'kogen-doctor terminated by signal');
  this.status = r.status;
  this.report = r.stdout || '';
  this.stderr = r.stderr || '';
});

Then(`${prefix}: the exit code is {int}`, timeout, function (code) {
  assert.equal(this.status, code, `exit code: got ${this.status}, want ${code}; stderr=${this.stderr}\nreport:\n${this.report}`);
});

Then(`${prefix}: the section for {string} shows exit code {int}`, timeout, function (name, code) {
  const sec = sectionOf(this.report, name);
  assert.ok(sec.includes(`Exit code: ${code}`), `section ${name} lacks Exit code: ${code}:\n${sec.join('\n')}`);
});

Then(`${prefix}: the section for {string} has the line {string}`, timeout, function (name, line) {
  const sec = sectionOf(this.report, name);
  assert.ok(sec.includes(line), `section ${name} lacks line ${JSON.stringify(line)}:\n${sec.join('\n')}`);
});

Then(`${prefix}: the section for {string} has a utilisation line right after the Duration line matching the host core count`, timeout, function (name) {
  parseUtilisationAfterDuration(this.report, name);
});

Then(`${prefix}: the section for {string} has a utilisation line right after the Duration line with positive reported CPU seconds matching the host core count`, timeout, function (name) {
  const parsed = parseUtilisationAfterDuration(this.report, name);
  assert.ok(parsed.cpu > 0, `expected positive CPU seconds in utilisation line, got ${parsed.cpu}: ${parsed.line}`);
});

Then(`${prefix}: the section for {string} has no {string} line`, timeout, function (name, linePrefix) {
  const sec = sectionOf(this.report, name);
  const found = sec.find((l) => l.startsWith(linePrefix));
  assert.equal(found, undefined, `section ${name} unexpectedly contains ${JSON.stringify(found)}`);
});

Then(`${prefix}: the section for {string} has the waiting line right after the utilisation line:`, timeout, function (name, expected) {
  const parsed = parseUtilisationAfterDuration(this.report, name);
  const actual = parsed.nonEmpty[parsed.utilIdx + 1] || '';
  assert.equal(actual, expected.trim(), `section ${name} waiting line mismatch:\n${parsed.nonEmpty.join('\n')}`);
});

Then(`${prefix}: the last line of the report is {string}`, timeout, function (line) {
  const lines = this.report.split('\n').filter((l) => l.trim() !== '');
  assert.equal(lines[lines.length - 1], line, `report was:\n${this.report}`);
});

After(timeout, function () {
  for (const dir of this.tempDirs || []) remove(dir);
});

AfterAll(timeout, function () {
  remove(buildDir);
});
