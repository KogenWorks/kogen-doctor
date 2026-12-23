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
  fs.mkdirSync(path.join(repo, '.kogen'), { recursive: true });
  fs.writeFileSync(path.join(repo, '.kogen/models.yaml'), 'models: [\n');
  fs.writeFileSync(path.join(repo, 'a.go'), 'a'.repeat(200000));
  fs.writeFileSync(path.join(repo, 'outside.go'), 'b'.repeat(200000));
  return { directory, repo, out: path.join(directory, 'report.md') };
}

function run(binary, input, args) {
  const result = spawnSync(binary, [input.repo, ...args.map(arg => arg.replaceAll('outFile', input.out))], {
    cwd: input.directory,
    env: { PATH: ['/usr/bin', '/bin'].join(path.delimiter) },
    encoding: 'utf8',
  });
  if (result.error) throw result.error;
  return result;
}

function writtenReport(input, result, failure, lastLine) {
  assert.equal(result.status, 1, `doctor exit: got ${result.status}, want 1; stderr: ${result.stderr}`);
  assert.equal(result.stdout, '', 'the report must go to the requested file, not stdout');
  assert.equal(result.stderr, '');
  const report = fs.readFileSync(input.out, 'utf8');
  assert.ok(report.split('\n')[0].includes(input.repo), 'the output file must contain the fixture report');
  assert.ok(report.includes(failure), `the report did not contain: ${failure}`);
  if (!report.endsWith(`\n${lastLine}\n`)) throw new Error(`the report did not end with: ${lastLine}`);
}

if (require.main === module) {
  const directory = temporary();
  try {
    const binary = build(directory);
    const input = fixture(directory);
    const paths = process.argv[2] === 'selected' ? ['a.go'] : [];
    writtenReport(input, run(binary, input, [...paths, '--out', 'outFile']), 'Review failed; no judgment was made:', 'reviewed 0 of 1 parts');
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

  Given(prefix + 'a built doctor and a repository without a usable review role, with a.go and an outside source file that need a part each', function () {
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

  Then(prefix + 'the report is written only to outFile and says {string} and {string}', function (failure, lastLine) {
    writtenReport(this.outFixture, this.outResult, failure, lastLine);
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
