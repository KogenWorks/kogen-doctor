const { Given, When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const repoRoot = process.cwd();

// Runs argv with stdout and stderr merged in order, as a terminal would show them.
function runMerged(world, cwd, argv) {
  const r = spawnSync('sh', ['-c', 'exec "$@" 2>&1', 'sh', ...argv], {
    cwd,
    encoding: 'utf8',
    timeout: 100000,
  });
  world.status = r.status;
  world.output = r.stdout || '';
  world.runDescription = `${argv.join(' ')} (cwd ${cwd}, status ${r.status}, signal ${r.signal})`;
}

function summaryOf(world) {
  const lines = world.output.split('\n');
  const idx = lines.lastIndexOf('check summary:');
  assert.ok(idx >= 0, `no line "check summary:" in the output of ${world.runDescription}:\n${world.output}`);
  const entries = [];
  for (let i = idx + 1; i < lines.length && /^(PASS|FAIL) /.test(lines[i]); i++) entries.push(lines[i]);
  return { lines, idx, entries };
}

Given('kogen-doctor-check-all-failures: a scratch directory with a command list:', function (table) {
  const dir = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'kdcaf-')));
  const list = path.join(dir, 'commands.txt');
  fs.writeFileSync(list, table.hashes().map((r) => r.command).join('\n') + '\n');
  this.scratch = dir;
  this.list = list;
});

When('kogen-doctor-check-all-failures: I run make check in the repository', function () {
  runMerged(this, repoRoot, ['make', 'check']);
});

When('kogen-doctor-check-all-failures: I run the check runner script on the command list in the scratch directory', function () {
  runMerged(this, this.scratch, ['sh', path.join(repoRoot, 'scripts', 'check.sh'), this.list]);
});

Then('kogen-doctor-check-all-failures: the exit code is zero', function () {
  assert.strictEqual(this.status, 0, `expected exit 0 from ${this.runDescription}:\n${this.output}`);
});

Then('kogen-doctor-check-all-failures: the exit code is not zero', function () {
  assert.ok(this.status !== null && this.status !== 0, `expected a non-zero exit from ${this.runDescription}:\n${this.output}`);
});

Then('kogen-doctor-check-all-failures: the summary lists these commands in order:', function (table) {
  const { entries } = summaryOf(this);
  const expected = table.hashes().map((r) => `${r.result} ${r.command}`);
  assert.deepStrictEqual(entries, expected, `summary lines after "check summary:" in the output of ${this.runDescription}:\n${this.output}`);
});

Then('kogen-doctor-check-all-failures: the output of each failed command appears under its FAIL line above the summary:', function (table) {
  const { lines, idx, entries } = summaryOf(this);
  const failCount = entries.filter((e) => e.startsWith('FAIL ')).length;
  const headers = lines.slice(0, idx).filter((l) => l.startsWith('== FAIL '));
  assert.strictEqual(headers.length, failCount, `expected one "== FAIL <command>" line per FAIL summary line, got ${headers.length} for ${failCount}:\n${this.output}`);
  for (const row of table.hashes()) {
    const start = lines.indexOf(`== FAIL ${row.command}`);
    assert.ok(start >= 0 && start < idx, `no line "== FAIL ${row.command}" above the summary:\n${this.output}`);
    let end = start + 1;
    while (end < idx && !lines[end].startsWith('== FAIL ')) end++;
    const section = lines.slice(start + 1, end).join('\n');
    assert.ok(section.includes(row.text), `output "${row.text}" of "${row.command}" is not under its FAIL line, section was:\n${section}\nfull output:\n${this.output}`);
  }
});

Then('kogen-doctor-check-all-failures: the scratch directory contains these files:', function (table) {
  for (const row of table.hashes()) {
    assert.ok(fs.existsSync(path.join(this.scratch, row.file)), `command did not run in the working directory: ${row.file} missing in ${this.scratch}; output:\n${this.output}`);
  }
});
