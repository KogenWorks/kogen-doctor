const assert = require('node:assert/strict');

module.exports = function assertModuleSection(repo, stdout, expected) {
  const sections = stdout.split(`\n## Go module paths for ${repo}\n\n`);
  const got = sections.length === 2 ? sections[1] : undefined;
  const want = expected + '\n\n';
  assert.equal(got, want, `Go module paths section: got ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
};
