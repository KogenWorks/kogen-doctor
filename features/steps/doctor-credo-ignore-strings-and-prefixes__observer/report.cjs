const assert = require('node:assert/strict');

module.exports = ({ status, stderr, stdout }, mixLog, rows) => {
  const checks = Array.from(stdout.matchAll(/^## ([^\n]+)\n\nCommand: `([^\n]+)`\n\nExit code: ([^\n]+)$/gm), (match) => match.slice(1));
  const expected = rows.map(({ name, command }) => [name, command, '0']);
  const expectedLog = rows.filter(({ command }) => command.startsWith('mix ')).map(({ command }) => command.slice(4) + '\n').join('');
  assert.deepStrictEqual({ status, stderr, checks, mixLog }, { status: 0, stderr: '', checks: expected, mixLog: expectedLog });
};
