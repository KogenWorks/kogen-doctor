const { Given, When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

let builtBinary = null;

function tmpDir(label) {
  return fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), `dcr-${label}-`)));
}

function yamlQuote(s) {
  return `'${s.replace(/'/g, "''")}'`;
}

function writeProject(world, rows) {
  const dir = tmpDir('repo');
  fs.mkdirSync(path.join(dir, '.kogen'));
  const lines = ['version: 1', 'commands:', '  checks:'];
  for (const row of rows) {
    const run = row.run.split('<marker>').join(world.marker || '');
    lines.push(`    - name: ${yamlQuote(row.name)}`);
    lines.push(`      run: ${yamlQuote(run)}`);
  }
  fs.writeFileSync(path.join(dir, '.kogen', 'project.yaml'), lines.join('\n') + '\n');
  world.repo = dir;
}

function sh(cwd, args) {
  const r = spawnSync('git', ['-c', 'user.name=t', '-c', 'user.email=t@example.com', ...args], { cwd, encoding: 'utf8' });
  assert.strictEqual(r.status, 0, `git ${args.join(' ')} failed: ${r.stdout}${r.stderr}`);
  return r.stdout;
}

Given('doctor-checks-report: the kogen-doctor binary is built', function () {
  if (!builtBinary) {
    const dir = tmpDir('bin');
    const bin = path.join(dir, 'kogen-doctor');
    const r = spawnSync('go', ['build', '-o', bin, '.'], { cwd: process.cwd(), encoding: 'utf8' });
    assert.strictEqual(r.status, 0, `go build failed: ${r.stdout}${r.stderr}`);
    builtBinary = bin;
  }
  this.bin = builtBinary;
});

Given('doctor-checks-report: a marker path outside the scratch repository', function () {
  this.marker = path.join(tmpDir('marker'), 'marker-file');
});

Given('doctor-checks-report: a scratch repository whose project.yaml declares these checks:', function (table) {
  writeProject(this, table.hashes());
});

Given('doctor-checks-report: a scratch directory without a project.yaml', function () {
  this.repo = tmpDir('empty');
});

Given('doctor-checks-report: the scratch repository is a git repository with all its files committed', function () {
  sh(this.repo, ['init', '-q']);
  fs.writeFileSync(path.join(this.repo, 'tracked.txt'), 'hello\n');
  sh(this.repo, ['add', '-A']);
  sh(this.repo, ['commit', '-q', '-m', 'initial']);
  assert.strictEqual(sh(this.repo, ['status', '--porcelain']), '', 'scratch repository must start clean');
});

function run(world, extra) {
  const r = spawnSync(world.bin, ['checks', world.repo, ...extra], { encoding: 'utf8', timeout: 100000 });
  world.status = r.status;
  world.stdout = r.stdout || '';
  world.stderr = r.stderr || '';
  assert.strictEqual(r.error, undefined, `could not run ${world.bin}: ${r.error}`);
}

When('doctor-checks-report: I run kogen-doctor checks on the scratch repository', function () {
  run(this, []);
  this.report = this.stdout;
});

When('doctor-checks-report: I run kogen-doctor checks on the scratch repository with --out to a file outside it', function () {
  this.reportFile = path.join(tmpDir('out'), 'report.md');
  run(this, ['--out', this.reportFile]);
  this.report = fs.existsSync(this.reportFile) ? fs.readFileSync(this.reportFile, 'utf8') : '';
});

Then('doctor-checks-report: the exit code is {int}', function (code) {
  assert.strictEqual(this.status, code, `exit code; stdout=${this.stdout} stderr=${this.stderr}`);
});

function sectionOf(report, name) {
  const lines = report.split('\n');
  let start = -1;
  for (let i = 1; i < lines.length; i++) {
    if (/^#{2,}\s/.test(lines[i]) && lines[i].split(/[^A-Za-z0-9_-]+/).includes(name)) { start = i; break; }
  }
  assert.ok(start >= 0, `no section heading for check "${name}" in report:\n${report}`);
  let end = lines.length;
  for (let i = start + 1; i < lines.length; i++) {
    if (/^#{1,6}\s/.test(lines[i])) { end = i; break; }
  }
  return lines.slice(start, end);
}

Then('doctor-checks-report: the report has a section for the check {string}', function (name) {
  sectionOf(this.report, name);
});

Then('doctor-checks-report: the report title names the scratch repository and a UTC start time', function () {
  const first = this.report.split('\n')[0];
  assert.ok(/^#\s/.test(first), `first report line is not a title: ${first}`);
  assert.ok(first.includes(this.repo), `title does not name ${this.repo}: ${first}`);
  assert.ok(/\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}/.test(first), `title has no timestamp: ${first}`);
  assert.ok(/UTC|Z\b/.test(first), `title does not say the time is UTC: ${first}`);
});

Then('doctor-checks-report: the section for {string} shows the command {string}', function (name, command) {
  const sec = sectionOf(this.report, name);
  assert.ok(sec.some((l) => l.includes(command)), `section ${name} lacks command ${command}:\n${sec.join('\n')}`);
});

Then('doctor-checks-report: the section for {string} shows exit code {int}', function (name, code) {
  const sec = sectionOf(this.report, name);
  assert.ok(sec.some((l) => /exit/i.test(l) && new RegExp(`(^|[^0-9.])${code}([^0-9.]|$)`).test(l)), `section ${name} lacks exit code ${code}:\n${sec.join('\n')}`);
});

Then('doctor-checks-report: the section for {string} states a duration in seconds', function (name) {
  const sec = sectionOf(this.report, name);
  assert.ok(sec.some((l) => /(duration|seconds|elapsed|took)/i.test(l) && /\d/.test(l)), `section ${name} lacks a duration:\n${sec.join('\n')}`);
});

Then('doctor-checks-report: the section for {string} has the line {string}', function (name, line) {
  const sec = sectionOf(this.report, name);
  assert.ok(sec.includes(line), `section ${name} lacks the line ${JSON.stringify(line)}:\n${sec.join('\n')}`);
});

Then('doctor-checks-report: the last line of the report is {string}', function (line) {
  const lines = this.report.split('\n').filter((l) => l.trim() !== '');
  assert.strictEqual(lines[lines.length - 1], line, `report was:\n${this.report}`);
});

Then('doctor-checks-report: the marker file exists', function () {
  assert.ok(fs.existsSync(this.marker), `marker file ${this.marker} was not created; report:\n${this.report}`);
});

Then('doctor-checks-report: git status --porcelain in the scratch repository is empty', function () {
  assert.strictEqual(sh(this.repo, ['status', '--porcelain']), '');
});

Then('doctor-checks-report: the report file exists outside the scratch repository', function () {
  assert.ok(fs.existsSync(this.reportFile), `report file ${this.reportFile} was not written; stderr=${this.stderr}`);
  assert.ok(!this.reportFile.startsWith(this.repo + path.sep));
});

Then('doctor-checks-report: standard error is one line naming project.yaml', function () {
  assert.ok(this.stderr.endsWith('\n'), `stderr must end with a newline: ${JSON.stringify(this.stderr)}`);
  const lines = this.stderr.split('\n').filter((l) => l !== '');
  assert.strictEqual(lines.length, 1, `stderr was: ${JSON.stringify(this.stderr)}`);
  assert.ok(lines[0].includes('project.yaml'), `stderr does not name project.yaml: ${lines[0]}`);
});
