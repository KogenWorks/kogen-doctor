const assert = require('node:assert/strict');

module.exports = ({ error, status, stderr, stdout }, mixLog, rows) => {
  assert.ifError(error);
  const checks = Array.from(stdout.matchAll(/^## ([^\n]+)\n\nCommand: `([^\n]+)`\n\nExit code: ([^\n]+)$/gm), (match) => match.slice(1));
  const expectedChecks = rows.map(({ name, command }) => [name, command, '0']);
  const expectedLog = rows.map(({ command }) => command.split(' ').slice(1).map((arg) => `<${arg}>`).join('') + '\n').join('');
  assert.deepStrictEqual({ status, stderr, checks, mixLog }, { status: 0, stderr: '', checks: expectedChecks, mixLog: expectedLog }, 'got CLI results different from the wanted successful checks and Mix calls');
};
