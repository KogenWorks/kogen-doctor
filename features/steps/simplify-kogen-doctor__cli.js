const { After, AfterAll, Given, When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const { execFileSync, spawnSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');

let binDir;
let doctorBin;

function yamlQuote(s) {
  return `'${s.replace(/'/g, "''")}'`;
}

Given('simplify-kogen-doctor: a repository with declared checks:', function (table) {
  this.simplifyRepo = fs.mkdtempSync(path.join(os.tmpdir(), 'simplify-kogen-doctor-repo-'));
  const configDir = path.join(this.simplifyRepo, '.kogen');
  fs.mkdirSync(configDir);
  const lines = ['commands:', '  checks:'];
  for (const row of table.hashes()) {
    lines.push(`    - name: ${yamlQuote(row.name)}`);
    lines.push(`      run: ${yamlQuote(row.run)}`);
  }
  fs.writeFileSync(path.join(configDir, 'project.yaml'), lines.join('\n') + '\n');
  fs.writeFileSync(
    path.join(configDir, 'models.yaml'),
    'models:\n  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n'
  );
});

Given('simplify-kogen-doctor: mix.exs contains:', function (text) {
  fs.writeFileSync(path.join(this.simplifyRepo, 'mix.exs'), text + '\n');
});

When('simplify-kogen-doctor: I run Doctor on the repository', function () {
  if (!doctorBin) {
    binDir = fs.mkdtempSync(path.join(os.tmpdir(), 'simplify-kogen-doctor-bin-'));
    const executable = path.join(binDir, 'kogen-doctor');
    execFileSync('go', ['build', '-trimpath', '-o', executable, '.'], { encoding: 'utf8' });
    fs.symlinkSync('/bin/sh', path.join(binDir, 'sh'));
    fs.writeFileSync(
      path.join(binDir, 'mix'),
      '#!/bin/sh\ncase "$*" in\n  "test"|"credo --strict --format oneline") exit 0 ;;\n  *) exit 2 ;;\nesac\n',
      { mode: 0o700 }
    );
    fs.writeFileSync(path.join(binDir, 'kogen-canon'), '#!/bin/sh\nexit 0\n', { mode: 0o700 });
    doctorBin = executable;
  }
  this.simplifyResult = spawnSync(doctorBin, [this.simplifyRepo], {
    encoding: 'utf8',
    env: { PATH: binDir, HOME: this.simplifyRepo },
  });
});

Then('simplify-kogen-doctor: the successful checks in order are:', function (table) {
  const { error, status, stdout, stderr } = this.simplifyResult;
  assert.ifError(error);
  const checks = Array.from(
    stdout.matchAll(/^## ([^\n]+)\n\nCommand: `([^\n]+)`\n\nExit code: ([^\n]+)$/gm),
    (match) => match.slice(1)
  );
  const got = { status, stderr, checks };
  const want = {
    status: 0,
    stderr: '',
    checks: table.hashes().map(({ name, command }) => [name, command, '0']),
  };
  assert.deepStrictEqual(got, want, `Doctor result got ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
});

After(function () {
  if (this.simplifyRepo) fs.rmSync(this.simplifyRepo, { recursive: true, force: true });
});

AfterAll(function () {
  if (binDir) fs.rmSync(binDir, { recursive: true, force: true });
});
