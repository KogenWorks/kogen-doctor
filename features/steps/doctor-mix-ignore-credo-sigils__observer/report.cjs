const assert = require('node:assert/strict');

module.exports = ({ status, stderr, stdout }, mixLog, rows) => {
  const checks = Array.from(stdout.matchAll(/^## ([^\n]+)\n\nCommand: `([^\n]+)`\n\nExit code: ([^\n]+)$/gm), (match) => match.slice(1));
  const expectedChecks = rows.map(({ name, command }) => [name, command, '0']);
  const expectedLog = rows.map(({ command }) => command.slice('mix '.length) + '\n').join('');
  assert.deepStrictEqual({ status, stderr, checks, mixLog }, { status: 0, stderr: '', checks: expectedChecks, mixLog: expectedLog });
};
