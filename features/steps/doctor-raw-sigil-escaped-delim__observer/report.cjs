const assert = require('node:assert/strict');

module.exports = ({ error, status, stdout, stderr }, rows) => {
  assert.ifError(error);
  const checks = Array.from(stdout.matchAll(/^## ([^\n]+)\n\nCommand: `([^\n]+)`\n\nExit code: ([^\n]+)$/gm), (match) => match.slice(1));
  const got = { status, stderr, checks };
  const want = { status: 0, stderr: '', checks: rows.map(({ name, command }) => [name, command, '0']) };
  assert.deepStrictEqual(got, want, `Doctor result got ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
};
