'use strict';
const { Given, When, Then, setDefaultTimeout } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const support = require('./doctor-uses-canon-rules-and-checks__support');
setDefaultTimeout(110000);
let binary;
Given('doctor-uses-canon-rules-and-checks: the doctor executable is built', function () {
  if (!binary) binary = support.build();
  this.canonBinary = binary;
});
Given('doctor-uses-canon-rules-and-checks: a {string} {string} repository', function (state, stack) {
  assert.ok(['clean', 'violating'].includes(state));
  assert.ok(['go', 'elixir'].includes(stack));
  this.canonRepo = support.fixture(stack, state);
});
Given('doctor-uses-canon-rules-and-checks: violating Go repositories with {int} and {int} source files', function (first, second) {
  this.canonRepos = [first, second].map(count => support.fixture('go', 'violating', count));
});
When('doctor-uses-canon-rules-and-checks: I run doctor with local canon and model services', async function () {
  this.canonResult = await support.runDoctor(this.canonBinary, this.canonRepo);
});
When('doctor-uses-canon-rules-and-checks: I run doctor with local canon and model services and write the report with --out', async function () {
  this.canonResult = await support.runDoctor(this.canonBinary, this.canonRepo, true);
});
When('doctor-uses-canon-rules-and-checks: I run doctor on both with local canon and model services', async function () {
  this.canonResults = await Promise.all(this.canonRepos.map(repo => support.runDoctor(this.canonBinary, repo)));
});
Then('doctor-uses-canon-rules-and-checks: the model reads the stack\'s canon rules and code and canon checks run', function () {
  support.wiring(this.canonResult);
});
Then('doctor-uses-canon-rules-and-checks: the report identifies the violated prose rule and its code location', function () {
  support.modelFinding(this.canonResult);
});
Then('doctor-uses-canon-rules-and-checks: the report identifies the coded canon violation and its code location', function () {
  support.checkFinding(this.canonResult);
});
Then('doctor-uses-canon-rules-and-checks: the report has no canon findings', function () {
  support.clean(this.canonResult);
});
Then('doctor-uses-canon-rules-and-checks: deterministic checks and principles review stay unchanged', function () {
  support.unchanged(this.canonResult);
});
Then('doctor-uses-canon-rules-and-checks: doctor text does not contain {string}', function (word) {
  assert.equal(word, 'weekly');
  support.wording(this.canonResult);
});
Then('doctor-uses-canon-rules-and-checks: both reports identify every context-parameter violation using at most {int} model requests per repository', function (limit) {
  support.bounded(this.canonResults, limit);
});
Then('doctor-uses-canon-rules-and-checks: both runs obtain canon rules once and run canon checks once', function () {
  for (const result of this.canonResults) support.wiring(result);
});
