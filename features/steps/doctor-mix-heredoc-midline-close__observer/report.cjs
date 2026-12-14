const assert = require('node:assert/strict');

module.exports = ({ error, status, stdout, stderr }, rows) => {
  assert.ifError(error);
  const checks = Array.from(stdout.matchAll(/^## ([^\n]+)\n\nCommand: `([^\n]+)`\n\nExit code: ([^\n]+)$/gm), (match) => match.slice(1));
  const expected = rows.map(({ name, command }) => [name, command, '0']);
  assert.deepStrictEqual({ status, stderr, checks }, { status: 0, stderr: '', checks: expected }, 'got doctor status, stderr or ordered checks different from what the scenario wants');
};
