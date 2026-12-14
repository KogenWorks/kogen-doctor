const assert = require('node:assert/strict');
const { execFileSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');

function parseModulePath(text) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-compact-module-'));
  try {
    fs.copyFileSync(path.resolve(__dirname, '../../../module_path.go'), path.join(dir, 'module_path.go'));
    fs.copyFileSync(path.join(__dirname, 'main.go.txt'), path.join(dir, 'main.go'));
    return execFileSync('go', ['run', 'module_path.go', 'main.go', text], { cwd: dir, encoding: 'utf8' });
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
}

function assertModulePath(got, want) {
  assert.equal(got, want, `modulePath got ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
}

module.exports = { parseModulePath, assertModulePath };
