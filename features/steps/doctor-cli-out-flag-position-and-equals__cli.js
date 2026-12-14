'use strict';

const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { execFileSync, spawnSync } = require('node:child_process');

const prefix = 'doctor-cli-out-flag-position-and-equals: ';
const root = path.resolve(__dirname, '../..');
const temporary = () => fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-out-'));
const remove = (dir) => fs.rmSync(dir, { recursive: true, force: true });

function build(directory) {
  const binary = path.join(directory, 'kogen-doctor');
  execFileSync('go', ['build', '-o', binary, '.'], { cwd: root, stdio: 'pipe' });
  return binary;
}

function fixture(directory) {
  const repo = path.join(directory, 'repo');
  const bin = path.join(directory, 'bin');
  fs.mkdirSync(path.join(repo, '.kogen'), { recursive: true });
  fs.mkdirSync(bin);
  fs.writeFileSync(path.join(repo, '.kogen/project.yaml'), 'commands:\n  checks:\n    - name: ok\n      run: "true"\n');
  fs.writeFileSync(path.join(repo, '.kogen/models.yaml'), 'models: [\n');
  fs.writeFileSync(path.join(repo, 'README.md'), '# Fixture principles\n');
  fs.writeFileSync(path.join(repo, 'a.go'), 'package fixture\n');
  fs.writeFileSync(path.join(repo, 'outside.feature'), 'Feature: Outside the selected path\n');
  fs.writeFileSync(path.join(bin, 'kogen-canon'), '#!/bin/sh\nexit 0\n', { mode: 0o700 });
  return { directory, repo, bin, out: path.join(directory, 'report.md') };
}

function run(binary, input, args) {
  const result = spawnSync(binary, [input.repo, ...args.map(arg => arg.replaceAll('outFile', input.out))], {
    cwd: input.directory,
    env: { PATH: [input.bin, '/usr/bin', '/bin'].join(path.delimiter) },
    encoding: 'utf8',
  });
  if (result.error) throw result.error;
  return result;
}

function writtenReport(input, result, scopeNotice) {
  assert.equal(result.status, 0, `doctor exit: got ${result.status}, want 0; stderr: ${result.stderr}`);
  assert.equal(result.stdout, '', 'the report must go to the requested file, not stdout');
  assert.equal(result.stderr, '');
  const report = fs.readFileSync(input.out, 'utf8');
  assert.ok(report.startsWith(`# Checks for ${input.repo} — `), 'the output file must contain the fixture report');
  assert.ok(report.endsWith('passed 1 of 1\n'), 'the report must include the passing check summary');
  const principles = report.split(/^## /m).find(section => section.startsWith('Room principles review\n'));
  if (!principles?.includes(scopeNotice)) throw new Error(`Room principles review did not contain: ${scopeNotice}`);
}

if (require.main === module) {
  const directory = temporary();
  try {
    const binary = build(directory);
    const input = fixture(directory);
    const paths = process.argv[2] === 'selected' ? ['a.go'] : [];
    writtenReport(input, run(binary, input, [...paths, '--out', 'outFile']), 'Not run: no Gherkin feature files.');
  } catch (error) {
    process.stderr.write(`${error.message}\n`);
    process.exitCode = 1;
  } finally {
    remove(directory);
  }
} else {
  const { Given, When, Then, After, AfterAll } = require('@cucumber/cucumber');
  let buildDirectory;
  let binary;

  Given(prefix + 'a built doctor and a repository with a passing check, a.go and an outside feature', function () {
    if (!binary) {
      buildDirectory = temporary();
      binary = build(buildDirectory);
    }
    this.outFixtureDirectory = temporary();
    this.outFixture = fixture(this.outFixtureDirectory);
  });

  When(prefix + 'I run doctor on that repository with arguments {string}', function (args) {
    this.outResult = run(binary, this.outFixture, args.split(' '));
  });

  Then(prefix + 'the report is written only to outFile and its Room principles review contains {string}', function (scopeNotice) {
    writtenReport(this.outFixture, this.outResult, scopeNotice);
  });

  Then(prefix + 'doctor exits with code 2 and prints only this usage line to stderr:', function (line) {
    assert.deepEqual(
      [this.outResult.status, this.outResult.stdout, this.outResult.stderr],
      [2, '', line + '\n'],
    );
  });

  After(function () {
    if (this.outFixtureDirectory) remove(this.outFixtureDirectory);
  });
  AfterAll(function () {
    if (buildDirectory) remove(buildDirectory);
  });
}
