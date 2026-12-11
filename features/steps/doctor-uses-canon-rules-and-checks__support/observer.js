'use strict';
const assert = require('node:assert/strict');
const s = require('./index');
const copy = value => JSON.parse(JSON.stringify(value));
async function main() {
  const binary = s.build('./features/steps/doctor-uses-canon-rules-and-checks__support/driver.go');
  const results = [];
  for (const stack of ['go', 'elixir']) {
    for (const state of ['violating', 'clean']) results.push(await s.runDoctor(binary, s.fixture(stack, state), state === 'clean'));
  }
  for (const r of results) {
    s.wiring(r); s.unchanged(r); s.wording(r);
    if (r.repo.state === 'clean') s.clean(r);
    else { s.modelFinding(r); s.checkFinding(r); }
  }
  const batch = await Promise.all([2, 12].map(n => s.runDoctor(binary, s.fixture('go', 'violating', n))));
  s.bounded(batch, 2);
  if (process.argv[2] === 'bad') {
    const go = results[0], clean = results[1];
    let bad = copy(go); bad.calls = bad.calls.filter(c => c.args[0] !== 'check');
    assert.throws(() => s.wiring(bad));
    bad = copy(go); bad.requests = bad.requests.filter(r => !JSON.stringify(r.request).includes('GC2.'));
    assert.throws(() => s.wiring(bad));
    bad = copy(go); bad.requests.forEach(r => { r.request.input = r.request.input.replace(go.repo.sources['service.go'].trim(), 'omitted'); });
    assert.throws(() => s.wiring(bad));
    bad = copy(go); bad.report = bad.report.replaceAll('service.go:3', 'unknown');
    assert.throws(() => s.modelFinding(bad));
    bad = copy(go); bad.report = bad.report.replaceAll('go-test-fixed-sleep', 'unknown');
    assert.throws(() => s.checkFinding(bad));
    bad = copy(clean); bad.report += '\nservice.go:3: GC2. invented violation\n';
    assert.throws(() => s.clean(bad));
    bad = copy(go); bad.report += '\nWeekly check-up\n';
    assert.throws(() => s.wording(bad));
    bad = copy(go); bad.report = bad.report.replace('## Room principles review', 'omitted').replace('features/work.feature: Stop at a deadline', 'omitted');
    assert.throws(() => s.unchanged(bad));
    bad = copy(batch); bad[1].requests.push(...bad[1].requests);
    assert.throws(() => s.bounded(bad, 2));
    console.log('rejected');
    process.exitCode = 7;
  } else {
    assert.equal(process.argv[2], 'good');
    console.log('accepted');
  }
}
main().catch(error => { console.error(error); process.exitCode = 1; });
