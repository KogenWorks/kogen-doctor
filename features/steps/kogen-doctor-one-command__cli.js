const { Given, When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

let builtBinary = null;

function tmpDir(label) {
  return fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), `kdoc-${label}-`)));
}

function yamlQuote(s) {
  return `'${s.replace(/'/g, "''")}'`;
}

function runDoctor(world, args) {
  const r = spawnSync(world.bin, args, { encoding: 'utf8', timeout: 100000 });
  assert.strictEqual(r.error, undefined, `could not run ${world.bin} ${args.join(' ')}: ${r.error}`);
  world.status = r.status;
  world.stdout = r.stdout || '';
  world.stderr = r.stderr || '';
  world.report = world.stdout;
}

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

Given('kogen-doctor-one-command: the kogen-doctor binary is built', function () {
  if (!builtBinary) {
    const bin = path.join(tmpDir('bin'), 'kogen-doctor');
    const r = spawnSync('go', ['build', '-o', bin, '.'], { cwd: process.cwd(), encoding: 'utf8' });
    assert.strictEqual(r.status, 0, `go build failed: ${r.stdout}${r.stderr}`);
    builtBinary = bin;
  }
  this.bin = builtBinary;
});

Given('kogen-doctor-one-command: a marker path outside the scratch repository', function () {
  this.marker = path.join(tmpDir('marker'), 'marker-file');
});

Given('kogen-doctor-one-command: a scratch repository whose project.yaml declares these checks:', function (table) {
  const dir = tmpDir('repo');
  fs.mkdirSync(path.join(dir, '.kogen'));
  const lines = ['version: 1', 'commands:', '  checks:'];
  for (const row of table.hashes()) {
    lines.push(`    - name: ${yamlQuote(row.name)}`);
    lines.push(`      run: ${yamlQuote(row.run.split('<marker>').join(this.marker || ''))}`);
  }
  fs.writeFileSync(path.join(dir, '.kogen', 'project.yaml'), lines.join('\n') + '\n');
  this.repo = dir;
});

When('kogen-doctor-one-command: I run kogen-doctor with only the scratch repository directory', function () {
  runDoctor(this, [this.repo]);
});

When('kogen-doctor-one-command: I run kogen-doctor with the word {string} and then the scratch repository directory', function (word) {
  runDoctor(this, [word, this.repo]);
});

When('kogen-doctor-one-command: I run kogen-doctor with only the directory of this repository', function () {
  this.repo = process.cwd();
  runDoctor(this, [this.repo]);
});

When('kogen-doctor-one-command: I read README.md of this repository', function () {
  this.readme = fs.readFileSync(path.join(process.cwd(), 'README.md'), 'utf8');
});

Then('kogen-doctor-one-command: the exit code is {int}', function (code) {
  assert.strictEqual(this.status, code, `exit code; stdout=${this.stdout} stderr=${this.stderr}`);
});

Then('kogen-doctor-one-command: standard error is exactly the line {string}', function (line) {
  assert.strictEqual(this.stderr, line + '\n', `stderr was ${JSON.stringify(this.stderr)}`);
});

Then('kogen-doctor-one-command: standard output is empty', function () {
  assert.strictEqual(this.stdout, '', `stdout was ${JSON.stringify(this.stdout)}`);
});

Then('kogen-doctor-one-command: the report title names the repository and a UTC start time', function () {
  const first = this.report.split('\n')[0];
  assert.ok(/^#\s/.test(first), `first report line is not a title: ${JSON.stringify(first)} (stderr=${this.stderr})`);
  assert.ok(first.includes(this.repo), `title does not name ${this.repo}: ${first}`);
  assert.ok(/\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}/.test(first) && /UTC|Z\b/.test(first), `title has no UTC timestamp: ${first}`);
});

Then('kogen-doctor-one-command: the section for {string} shows exit code {int}', function (name, code) {
  const sec = sectionOf(this.report, name);
  assert.ok(sec.some((l) => /exit/i.test(l) && new RegExp(`(^|[^0-9.])${code}([^0-9.]|$)`).test(l)), `section ${name} lacks exit code ${code}:\n${sec.join('\n')}`);
});

Then('kogen-doctor-one-command: the section for {string} has the line {string}', function (name, line) {
  const sec = sectionOf(this.report, name);
  assert.ok(sec.includes(line), `section ${name} lacks the line ${JSON.stringify(line)}:\n${sec.join('\n')}`);
});

Then('kogen-doctor-one-command: the last line of the report is {string}', function (line) {
  const lines = this.report.split('\n').filter((l) => l.trim() !== '');
  assert.strictEqual(lines[lines.length - 1], line, `report was:\n${this.report}\nstderr=${this.stderr}`);
});

Then('kogen-doctor-one-command: the marker file exists', function () {
  assert.ok(fs.existsSync(this.marker), `marker file ${this.marker} was not created; report:\n${this.report}`);
});

Then('kogen-doctor-one-command: the marker file does not exist', function () {
  assert.ok(!fs.existsSync(this.marker), `marker file ${this.marker} was created, so a check ran`);
});

Then('kogen-doctor-one-command: README.md does not contain {string}', function (text) {
  assert.ok(!this.readme.toLowerCase().includes(text.toLowerCase()), `README.md contains ${JSON.stringify(text)} (case-insensitive):\n${this.readme}`);
});

Then('kogen-doctor-one-command: README.md contains {string}', function (text) {
  assert.ok(this.readme.toLowerCase().includes(text.toLowerCase()), `README.md lacks ${JSON.stringify(text)}:\n${this.readme}`);
});
