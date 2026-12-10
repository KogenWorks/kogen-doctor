'use strict';
const assert = require('node:assert/strict');

function reviewRequests(requests, principles, names) {
  assert.ok(requests.length > 0 && requests.length <= 1, `expected a model request, at most 1; received ${requests.length}`);
  const request = requests[0];
  assert.match(String(request.model), /luna/i, 'requested model must be Luna');
  assert.match(String(request.model), /6/, 'requested model must be Luna 6');
  const body = JSON.stringify(request);
  assert.ok(body.includes(principles), 'request omitted the Room principle');
  for (const name of names) assert.ok(body.includes(name), `request omitted scenario ${name}`);
}
function reportViolations(report, first, second, permitted) {
  assert.ok(report.includes(first), `report omitted ${first}: ${report}`);
  assert.ok(report.includes(second), `report omitted ${second}: ${report}`);
  assert.ok(!report.includes(permitted), `report incorrectly identified ${permitted}: ${report}`);
}
module.exports = { reviewRequests, reportViolations };

if (require.main === module) {
  const good = [{ model: 'luna-6', input: 'principle alpha beta gamma' }];
  if (process.argv[2] === 'good') {
    reviewRequests(good, 'principle', ['alpha', 'beta', 'gamma']);
    reportViolations('alpha beta', 'alpha', 'beta', 'gamma');
    console.log('accepted');
  } else if (process.argv[2] === 'bad') {
    assert.throws(() => reviewRequests([], 'principle', ['alpha']));
    assert.throws(() => reviewRequests([{ model: 'other', input: 'principle alpha' }], 'principle', ['alpha']));
    assert.throws(() => reviewRequests(good, 'principle', ['missing']));
    assert.throws(() => reviewRequests([good[0], good[0]], 'principle', ['alpha']));
    assert.throws(() => reportViolations('alpha', 'alpha', 'beta', 'gamma'));
    assert.throws(() => reportViolations('alpha beta gamma', 'alpha', 'beta', 'gamma'));
    console.log('rejected');
    process.exitCode = 7;
  } else {
    process.exitCode = 2;
  }
}
