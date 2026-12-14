const { Given, When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { execFileSync, spawnSync } = require('node:child_process');
const { assertReports } = require('./doctor-go-mod-utf8-bom__observer/report.cjs');

const bom = '\uFEFF';
const root = path.resolve(__dirname, '../..');

function withTemp(run) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-go-mod-bom-'));
  try {
    return run(dir);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
}

Given('doctor-go-mod-utf8-bom: a go.mod starting with the UTF-8 BOM followed by {string} and a newline', function (directive) {
  this.mod = bom + directive + '\n';
});

When('doctor-go-mod-utf8-bom: I parse its module path', function () {
  this.parsed = withTemp((dir) => {
    fs.copyFileSync(path.join(root, 'module_path.go'), path.join(dir, 'module_path.go'));
    fs.copyFileSync(path.join(__dirname, 'doctor-go-mod-utf8-bom__parser/main.go.txt'), path.join(dir, 'main.go'));
    return execFileSync('go', ['run', 'module_path.go', 'main.go', this.mod], { cwd: dir, encoding: 'utf8' });
  });
});

Then('doctor-go-mod-utf8-bom: the parsed module path is {string}', function (want) {
  assert.equal(this.parsed, want, `modulePath got ${JSON.stringify(this.parsed)}, want ${JSON.stringify(want)}`);
});

Given('doctor-go-mod-utf8-bom: two kogen-doctor checkouts with go.mod text {string}, one with a leading UTF-8 BOM and one without', function (directive) {
  this.modules = { plain: directive, bom: bom + directive };
});

When('doctor-go-mod-utf8-bom: I run standalone doctor on both checkouts', function () {
  this.reports = withTemp((dir) => {
    const binary = path.join(dir, 'kogen-doctor');
    execFileSync('go', ['build', '-o', binary, '.'], { cwd: root });
    fs.writeFileSync(path.join(dir, 'kogen-canon'), '#!/bin/sh\nexit 2\n', { mode: 0o755 });
    const env = { ...process.env, PATH: `${dir}${path.delimiter}${process.env.PATH}` };
    return Object.fromEntries(Object.entries(this.modules).map(([label, mod]) => {
      const repo = path.join(dir, label, 'kogen-doctor');
      const config = path.join(repo, '.kogen');
      fs.mkdirSync(config, { recursive: true });
      fs.writeFileSync(path.join(config, 'project.yaml'), "commands:\n  checks:\n    - name: ok\n      run: 'true'\n");
      fs.writeFileSync(path.join(config, 'models.yaml'), 'models:\n  review: {executor: claude-code, model: claude-sonnet-5-5, effort: medium}\n');
      fs.writeFileSync(path.join(repo, 'go.mod'), mod, 'utf8');
      const { error, status, stdout, stderr } = spawnSync(binary, [repo], { env, encoding: 'utf8' });
      if (error) throw error;
      assert.ok(status === 0 || status === 1, `${label} doctor run got status ${status}, want 0 or 1: ${stderr}`);
      return [label, { repo, stdout }];
    }));
  });
});

Then('doctor-go-mod-utf8-bom: both Go module paths sections contain exactly {string}', function (want) {
  assertReports(this.reports, want);
});
