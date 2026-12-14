const assert = require('node:assert/strict');

function moduleSection({ stdout, repo }) {
  const heading = `\n## Go module paths for ${repo}\n\n`;
  const start = stdout.indexOf(heading);
  return start === -1 ? null : stdout.slice(start + heading.length);
}

function assertReports({ plain, bom }, finding) {
  const got = { plain: moduleSection(plain), bom: moduleSection(bom) };
  const body = `${finding}\n\n`;
  const want = { plain: body, bom: body };
  assert.deepEqual(got, want, `Go module paths sections got ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
}

module.exports = { assertReports };
