'use strict';
const assert = require('node:assert/strict');
const Module = require('node:module');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');
const load = Module._load;
Module._load = function (id, ...args) {
  if (id === '@cucumber/cucumber') return { Given() {}, When() {}, Then() {}, setDefaultTimeout() {} };
  return load.call(this, id, ...args);
};
const { makeRepo, runWithService } = require('../doctor-reads-features-vs-principles__cli');
const { reviewRequests, reportViolations } = require('./index');

(async () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-control-'));
  const bin = path.join(dir, 'driver');
  const build = spawnSync('go', ['build', '-o', bin, './features/steps/doctor-reads-features-vs-principles__driver/main.go'], { encoding: 'utf8' });
  assert.equal(build.status, 0, `driver build: ${build.stderr}`);
  const repo = makeRepo('Room principles: no time or count hard stop.', 'Feature: Work\nScenario: Stop at a deadline\nScenario: Stop at a count\nScenario: Finish naturally');
  if (process.argv[2] === 'bad') process.env.CONTROL_BAD = '1';
  process.env.CONTROL_URL = 'https://api.openai.com/control';
  const result = await runWithService(bin, repo);
  assert.equal(result.status, 0, `driver: ${result.stderr}`);
  const check = () => reviewRequests(result.requests, repo.principle, ['Stop at a deadline', 'Stop at a count', 'Finish naturally']);
  if (process.argv[2] === 'bad') {
    assert.throws(check);
    console.log('rejected');
    process.exitCode = 7;
  } else {
    check();
    reportViolations(result.stdout, 'Stop at a deadline', 'Stop at a count', 'Finish naturally');
    console.log('accepted');
  }
})().catch(err => { console.error(err); process.exitCode = 1; });
