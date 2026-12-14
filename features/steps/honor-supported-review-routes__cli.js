const { Given, When, Then, AfterAll } = require('@cucumber/cucumber');
const fs = require('node:fs');
const path = require('node:path');
const os = require('node:os');
const assert = require('node:assert/strict');
const { spawnSync } = require('node:child_process');
const fixture = require('./honor-supported-review-routes__driver/fixture.cjs');
const P = 'honor-supported-review-routes: ';
const timeout = { timeout: 120000 };
let build;
AfterAll(() => { if (build) fs.rmSync(build.dir, { recursive: true, force: true }); });

Given(P + 'a fixture selecting {string} with model {string} and effort {string}', timeout, function (route, model, effort) {
  if (!build) {
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-routes-bin-'));
    const bin = path.join(dir, 'kogen-doctor');
    build = { dir, bin };
    const result = spawnSync('go', ['build', '-o', bin, '.'], { encoding: 'utf8' });
    assert.equal(result.status, 0, `build Doctor: ${result.error || ''}\n${result.stderr}`);
    const modules = spawnSync('go', ['list', '-m', '-f', '{{.Dir}}', 'github.com/KogenAI/kogen-executor'], { encoding: 'utf8' });
    assert.equal(modules.status, 0, `resolve linked executor: ${modules.error || ''}\n${modules.stderr}`);
    const source = fs.readFileSync(path.join(modules.stdout.trim(), 'executor/claudecode/runtime.go'), 'utf8');
    const version = /^const Version = "([^"]+)"/m.exec(source);
    assert.ok(version, 'linked executor must declare its Claude Code runtime version');
    build.version = version[1];
  }
  this.spec = { route, model, effort };
});

When(P + 'Doctor reviews the selected folder using {string} replies and writes to {string}', timeout, async function (reply, destination) {
  this.observed = await fixture.run(build, this.spec, reply, destination);
});

Then(P + 'both scoped reviews reach only the selected route with that model and effort', function () {
  fixture.routes(this.observed, this.spec);
});

Then(P + 'Doctor reports the {string} results with exit code 0', function (reply) {
  fixture.report(this.observed, reply);
});

Then(P + 'Doctor reports both reviews failed with a cause matching {string} and exits nonzero', function (cause) {
  fixture.report(this.observed, 'failed', cause);
});

Then(P + 'no model route is contacted', function () {
  assert.deepEqual(this.observed.contacts, [], 'no route, including runtime preflights, may be contacted');
});
