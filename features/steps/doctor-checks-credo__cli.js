const { Given, When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

let builtBinary = null;

function tmpDir(label) {
  return fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), `dcc-${label}-`)));
}

function yamlQuote(s) {
  return `'${s.replace(/'/g, "''")}'`;
}

Given('doctor-checks-credo: the kogen-doctor binary is built', function () {
  if (!builtBinary) {
    const dir = tmpDir('bin');
    const bin = path.join(dir, 'kogen-doctor');
    const r = spawnSync('go', ['build', '-o', bin, '.'], { cwd: process.cwd(), encoding: 'utf8' });
    assert.strictEqual(r.status, 0, `go build failed: ${r.stdout}${r.stderr}`);
    builtBinary = bin;
  }
  this.bin = builtBinary;
  this.repos = [];
});

Given('doctor-checks-credo: a scratch repository whose project.yaml declares these checks:', function (table) {
  const dir = tmpDir('repo');
  fs.mkdirSync(path.join(dir, '.kogen'));
  const lines = ['version: 1', 'commands:', '  checks:'];
  for (const row of table.hashes()) {
    lines.push(`    - name: ${yamlQuote(row.name)}`);
    lines.push(`      run: ${yamlQuote(row.run)}`);
  }
  fs.writeFileSync(path.join(dir, '.kogen', 'project.yaml'), lines.join('\n') + '\n');
  this.repos.push(dir);
});

function lastRepo(world) {
  assert.ok(world.repos.length > 0, 'no scratch repository has been created yet');
  return world.repos[world.repos.length - 1];
}

Given('doctor-checks-credo: the scratch repository has a mix.exs that lists the dependency :kogen_credo', function () {
  fs.writeFileSync(path.join(lastRepo(this), 'mix.exs'),
    'defmodule Demo.MixProject do\n  use Mix.Project\n\n  defp deps do\n    [{:kogen_credo, "~> 0.1", only: [:dev, :test], runtime: false}]\n  end\nend\n');
});

Given('doctor-checks-credo: the scratch repository has a mix.exs that lists only the dependency :credo', function () {
  fs.writeFileSync(path.join(lastRepo(this), 'mix.exs'),
    'defmodule Demo.MixProject do\n  use Mix.Project\n\n  defp deps do\n    [{:credo, "~> 1.7", only: [:dev, :test], runtime: false}]\n  end\nend\n');
});

Given('doctor-checks-credo: the scratch repository has a mix.exs that mentions kogen_credo only in a comment', function () {
  fs.writeFileSync(path.join(lastRepo(this), 'mix.exs'),
    'defmodule Demo.MixProject do\n  use Mix.Project\n  # kogen_credo is not used here\n  defp deps, do: [{:credo, "~> 1.7"}]\nend\n');
});

function installStub(world, printed, code) {
  const dir = tmpDir('stub');
  world.stubLog = path.join(dir, 'calls.log');
  const lines = ['#!/bin/sh', `printf '%s|%s\\n' "$(pwd -P)" "$*" >> '${world.stubLog}'`];
  lines.push(printed === null ? 'echo "$@"' : `echo '${printed.replace(/'/g, "'\\''")}'`);
  lines.push(`exit ${code}`);
  const file = path.join(dir, 'mix');
  fs.writeFileSync(file, lines.join('\n') + '\n', { mode: 0o755 });
  fs.writeFileSync(path.join(dir, 'kogen-canon'), '#!/bin/sh\nexit 0\n', { mode: 0o755 });
  world.stubDir = dir;
}

Given('doctor-checks-credo: a mix stub first on PATH that prints its arguments and exits {int}', function (code) {
  installStub(this, null, code);
});

Given('doctor-checks-credo: a mix stub first on PATH that prints {string} and exits {int}', function (text, code) {
  installStub(this, text, code);
});

When('doctor-checks-credo: I run kogen-doctor checks on every scratch repository', function () {
  this.reports = [];
  this.statuses = [];
  const env = { ...process.env, PATH: `${this.stubDir}${path.delimiter}${process.env.PATH}` };
  for (const repo of this.repos) {
    const r = spawnSync(this.bin, ['checks', repo], { encoding: 'utf8', timeout: 100000, env });
    assert.strictEqual(r.error, undefined, `could not run ${this.bin}: ${r.error}`);
    this.statuses.push(r.status);
    this.reports.push(r.stdout || '');
    this.stderr = r.stderr || '';
  }
});

function headingNames(report) {
  const found = [];
  const lines = report.split('\n');
  for (let i = 1; i < lines.length; i++) {
    if (/^#{2,}\s/.test(lines[i])) found.push({ index: i, tokens: lines[i].split(/[^A-Za-z0-9_-]+/) });
  }
  return found;
}

function sectionOf(report, name) {
  const lines = report.split('\n');
  const heading = headingNames(report).find((h) => h.tokens.includes(name));
  assert.ok(heading, `no section heading for check "${name}" in report:\n${report}`);
  let end = lines.length;
  for (let i = heading.index + 1; i < lines.length; i++) {
    if (/^#{1,6}\s/.test(lines[i])) { end = i; break; }
  }
  return { start: heading.index, lines: lines.slice(heading.index, end) };
}

function first(world) {
  assert.strictEqual(world.reports.length, 1, `expected one scratch repository, got ${world.reports.length}`);
  return world.reports[0];
}

Then('doctor-checks-credo: the exit code is {int} for every run', function (code) {
  assert.ok(this.statuses.length > 0, 'kogen-doctor was not run');
  for (const s of this.statuses) assert.strictEqual(s, code, `exit codes ${this.statuses}; stderr=${this.stderr}`);
});

Then('doctor-checks-credo: the report has a section for the check {string}', function (name) {
  sectionOf(first(this), name);
});

Then('doctor-checks-credo: the report has exactly one section for the check {string}', function (name) {
  const report = first(this);
  const n = headingNames(report).filter((h) => h.tokens.includes(name)).length;
  assert.strictEqual(n, 1, `expected exactly one section for ${name}, found ${n} in report:\n${report}`);
});

Then('doctor-checks-credo: no report has a section for the check {string}', function (name) {
  assert.ok(this.reports.length > 0, 'kogen-doctor was not run');
  for (const report of this.reports) {
    const n = headingNames(report).filter((h) => h.tokens.includes(name)).length;
    assert.strictEqual(n, 0, `unexpected section for ${name} in report:\n${report}`);
  }
});

Then('doctor-checks-credo: the section for {string} shows the command {string}', function (name, command) {
  const sec = sectionOf(first(this), name).lines;
  assert.ok(sec.some((l) => l.includes(command)), `section ${name} lacks command ${command}:\n${sec.join('\n')}`);
});

Then('doctor-checks-credo: the section for {string} shows exit code {int}', function (name, code) {
  const sec = sectionOf(first(this), name).lines;
  assert.ok(sec.some((l) => /exit/i.test(l) && new RegExp(`(^|[^0-9.])${code}([^0-9.]|$)`).test(l)), `section ${name} lacks exit code ${code}:\n${sec.join('\n')}`);
});

Then('doctor-checks-credo: the section for {string} has the line {string}', function (name, line) {
  const sec = sectionOf(first(this), name).lines;
  assert.ok(sec.includes(line), `section ${name} lacks the line ${JSON.stringify(line)}:\n${sec.join('\n')}`);
});

Then('doctor-checks-credo: the section for {string} comes before the section for {string}', function (a, b) {
  const report = first(this);
  const sa = sectionOf(report, a).start;
  const sb = sectionOf(report, b).start;
  assert.ok(sa < sb, `section ${a} (line ${sa}) is not before section ${b} (line ${sb}) in report:\n${report}`);
});

Then('doctor-checks-credo: the last line of every report is {string}', function (line) {
  assert.ok(this.reports.length > 0, 'kogen-doctor was not run');
  for (const report of this.reports) {
    const lines = report.split('\n').filter((l) => l.trim() !== '');
    assert.strictEqual(lines[lines.length - 1], line, `report was:\n${report}`);
  }
});

Then('doctor-checks-credo: the mix stub was called once with the arguments {string} in the scratch repository', function (args) {
  assert.ok(fs.existsSync(this.stubLog), `mix stub was never called; report:\n${this.reports[0]}`);
  const calls = fs.readFileSync(this.stubLog, 'utf8');
  assert.strictEqual(calls, `${this.repos[0]}|${args}\n`, `mix stub calls (cwd|args): ${JSON.stringify(calls)}`);
});

Then('doctor-checks-credo: the mix stub was never called', function () {
  const calls = fs.existsSync(this.stubLog) ? fs.readFileSync(this.stubLog, 'utf8') : '';
  assert.strictEqual(calls, '', `mix stub was called: ${JSON.stringify(calls)}`);
});
