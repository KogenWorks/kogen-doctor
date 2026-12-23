const { Given, When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

let binary;

function moduleSection(stdout) {
  const lines = stdout.split('\n');
  const start = lines.findIndex((line) => line.startsWith('## Go module paths for '));
  assert.notEqual(start, -1, `report has no Go module paths section: ${stdout}`);
  const entries = [];
  for (let i = start + 1; i < lines.length; i++) {
    if (lines[i].startsWith('## ')) break;
    if (lines[i].startsWith('- ')) entries.push(lines[i].slice(2));
  }
  return entries.length ? entries.join(' | ') : 'none';
}

Given('doctor-paths-resolve-dot-root: the doctor binary is built', function () {
  if (!binary) {
    binary = path.join(fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-bin-')), 'kogen-doctor');
    const result = spawnSync('go', ['build', '-o', binary, '.'], { encoding: 'utf8', timeout: 100000 });
    assert.equal(result.status, 0, `go build: ${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  }
});

Given('doctor-paths-resolve-dot-root: a repository directory named {string} whose go.mod declares {string}', function (name, module) {
  const repo = path.join(fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-dot-')), name);
  fs.mkdirSync(path.join(repo, '.kogen'), { recursive: true });
  fs.writeFileSync(path.join(repo, '.kogen', 'project.yaml'), "commands:\n  checks:\n    - name: ok\n      run: 'true'\n");
  fs.writeFileSync(path.join(repo, 'go.mod'), `module ${module}\n\ngo 1.22\n`);
  this.repo = repo;
});

When('doctor-paths-resolve-dot-root: I run doctor on "." inside the directory and on its absolute path', function () {
  const env = { ...process.env, OPENAI_API_KEY: '' };
  this.dot = spawnSync(binary, ['.'], { cwd: this.repo, encoding: 'utf8', timeout: 100000, env });
  this.abs = spawnSync(binary, [this.repo], { encoding: 'utf8', timeout: 100000, env });
});

Then('doctor-paths-resolve-dot-root: both module sections list exactly {string}', function (expected) {
  for (const [label, result] of [['.', this.dot], [this.repo, this.abs]]) {
    assert.equal(result.error, undefined, `${label}: ${result.error}`);
    assert.equal(moduleSection(result.stdout), expected, `got module section for ${label}, want ${expected}\n${result.stdout}\n${result.stderr}`);
  }
});

Then('doctor-paths-resolve-dot-root: neither report has a Go module paths section', function () {
  for (const [label, result] of [['.', this.dot], [this.repo, this.abs]]) {
    assert.equal(result.error, undefined, `${label}: ${result.error}`);
    assert.match(result.stdout, /^# Checks for /, `got no report for ${label}\n${result.stdout}\n${result.stderr}`);
    assert.ok(!result.stdout.includes('## Go module paths for '), `got a module section for ${label}, want none\n${result.stdout}`);
  }
});

When('doctor-paths-resolve-dot-root: I run the configured checks', function () {
  const yaml = fs.readFileSync('.kogen/project.yaml', 'utf8');
  const section = yaml.split(/\n\s*checks:\s*\n/)[1].split(/\n\s*acceptance:/)[0];
  const checks = [...section.matchAll(/- name: ([^\n]+)\n\s+run: '([^\n]*)'/g)];
  this.checks = checks.map((m) => {
    const command = m[2].replace(/''/g, "'");
    return { name: m[1].trim(), command, result: spawnSync('sh', ['-c', command], { encoding: 'utf8', timeout: 100000 }) };
  });
});

Then('doctor-paths-resolve-dot-root: all configured checks pass', function () {
  assert.ok(this.checks.length > 0, 'no checks found in .kogen/project.yaml');
  for (const c of this.checks) assert.equal(c.result.status, 0, `${c.name} (${c.command}): ${c.result.error || ''}\n${c.result.stdout}\n${c.result.stderr}`);
});
