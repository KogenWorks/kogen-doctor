const assert = require('assert');
const { spawnSync } = require('child_process');
const crypto = require('crypto');
const fs = require('fs');
const os = require('os');
const path = require('path');
const { Given, When, Then } = require('@cucumber/cucumber');

const BASELINE_PROJECT_YAML = [
  'version: 1',
  'commands:',
  '  setup: []',
  '  fix:',
  "    - 'gofmt -w .'",
  '  checks:',
  '    - name: format',
  '      run: \'test -z "$(gofmt -l .)"\'',
  '    - name: compile',
  "      run: 'go build ./...'",
  '    - name: vet',
  "      run: 'go vet ./...'",
  '    - name: go-test',
  "      run: 'GOFLAGS=-trimpath go test ./...'",
  '  acceptance:',
  '    run: \'NODE_PATH="$KOGEN_CUCUMBER" "$KOGEN_NODE" "$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js" --strict --require \'\'features/steps/*.js\'\' --format "message:$KOGEN_ACCEPTANCE_REPORT" "$KOGEN_ACCEPTANCE_FEATURES"\'',
  "    steps_dir: 'features/steps'",
  ''
].join('\n');

const EXPECTED_PROJECT_YAML = BASELINE_PROJECT_YAML.replace(
  "    - name: go-test\n      run: 'GOFLAGS=-trimpath go test ./...'\n",
  "    - name: go-test\n      run: 'GOFLAGS=-trimpath go test ./...'\n    - name: spec\n      run: 'sh spec/check.sh'\n"
);

function readIfExists(filePath) {
  if (!fs.existsSync(filePath)) {
    return null;
  }
  return fs.readFileSync(filePath, 'utf8');
}

function snapshotTree(rootDir) {
  if (!fs.existsSync(rootDir)) {
    return null;
  }
  const entries = [];
  function walk(currentDir) {
    const names = fs.readdirSync(currentDir).sort();
    for (const name of names) {
      const fullPath = path.join(currentDir, name);
      const relPath = path.relative(rootDir, fullPath).split(path.sep).join('/');
      const st = fs.lstatSync(fullPath);
      if (st.isDirectory()) {
        entries.push({ path: relPath, type: 'dir', mode: st.mode & 0o777 });
        walk(fullPath);
      } else if (st.isSymbolicLink()) {
        entries.push({ path: relPath, type: 'symlink', target: fs.readlinkSync(fullPath) });
      } else {
        const hash = crypto.createHash('sha256').update(fs.readFileSync(fullPath)).digest('hex');
        entries.push({ path: relPath, type: 'file', mode: st.mode & 0o777, hash });
      }
    }
  }
  walk(rootDir);
  return entries;
}

function collectGoFiles(rootDir) {
  const results = [];
  if (!fs.existsSync(rootDir)) {
    return results;
  }
  function walk(currentDir) {
    for (const name of fs.readdirSync(currentDir).sort()) {
      const fullPath = path.join(currentDir, name);
      const st = fs.lstatSync(fullPath);
      if (st.isDirectory()) {
        walk(fullPath);
      } else if (st.isFile() && name.endsWith('.go')) {
        results.push(fullPath);
      }
    }
  }
  walk(rootDir);
  return results;
}

Given('living-spec-checked-by-every-build: the repository checkout is ready', function () {
  this.repoRoot = process.cwd();
  assert.ok(fs.existsSync(path.join(this.repoRoot, 'go.mod')), 'expected go.mod at repository root');
});

When('living-spec-checked-by-every-build: I inspect the living specification documentation and feature files', function () {
  this.specDocs = {
    readme: readIfExists(path.join(this.repoRoot, 'spec', 'README.md')),
    proseCli: readIfExists(path.join(this.repoRoot, 'spec', 'prose', '01-cli-and-scope.md')),
    proseRev: readIfExists(path.join(this.repoRoot, 'spec', 'prose', '02-review-and-report.md')),
    featureCli: readIfExists(path.join(this.repoRoot, 'spec', 'features', '01-cli-and-scope.feature')),
    featureRev: readIfExists(path.join(this.repoRoot, 'spec', 'features', '02-review-and-report.feature'))
  };
});

Then('living-spec-checked-by-every-build: the living specification README explains why no Quint model is used and how to run the check', function () {
  assert.notStrictEqual(this.specDocs.readme, null, 'expected spec/README.md to exist');
  assert.match(this.specDocs.readme, /no quint model/i, 'expected spec/README.md to explain that no Quint model is included');
  assert.ok(this.specDocs.readme.includes('sh spec/check.sh'), 'expected spec/README.md to document running sh spec/check.sh');
});

Then('living-spec-checked-by-every-build: the prose chapters and feature files cover requirements {string} through {string} and {string} through {string}', function (cliStart, cliEnd, revStart, revEnd) {
  assert.strictEqual(cliStart, 'CLI-1');
  assert.strictEqual(cliEnd, 'CLI-5');
  assert.strictEqual(revStart, 'REV-1');
  assert.strictEqual(revEnd, 'REV-5');

  assert.notStrictEqual(this.specDocs.proseCli, null, 'expected spec/prose/01-cli-and-scope.md to exist');
  assert.notStrictEqual(this.specDocs.proseRev, null, 'expected spec/prose/02-review-and-report.md to exist');
  assert.notStrictEqual(this.specDocs.featureCli, null, 'expected spec/features/01-cli-and-scope.feature to exist');
  assert.notStrictEqual(this.specDocs.featureRev, null, 'expected spec/features/02-review-and-report.feature to exist');

  for (let i = 1; i <= 5; i += 1) {
    const cliId = `CLI-${i}`;
    const revId = `REV-${i}`;
    assert.ok(this.specDocs.proseCli.includes(cliId), `expected spec/prose/01-cli-and-scope.md to include ${cliId}`);
    assert.ok(this.specDocs.featureCli.includes(cliId), `expected spec/features/01-cli-and-scope.feature to include ${cliId}`);
    assert.ok(this.specDocs.proseRev.includes(revId), `expected spec/prose/02-review-and-report.md to include ${revId}`);
    assert.ok(this.specDocs.featureRev.includes(revId), `expected spec/features/02-review-and-report.feature to include ${revId}`);
  }
});

When('living-spec-checked-by-every-build: I run the living specification check script offline', function () {
  const specDir = path.join(this.repoRoot, 'spec');
  const checkPath = path.join(specDir, 'check.sh');
  const stubPath = path.join(specDir, 'stubs', 'stub.sh');

  this.checkExists = fs.existsSync(checkPath);
  this.checkExecutable = this.checkExists && (fs.statSync(checkPath).mode & 0o111) !== 0;
  this.stubExists = fs.existsSync(stubPath);
  this.stubExecutable = this.stubExists && (fs.statSync(stubPath).mode & 0o111) !== 0;
  this.goFiles = collectGoFiles(specDir).map((filePath) => ({
    rel: path.relative(this.repoRoot, filePath).split(path.sep).join('/'),
    firstLine: fs.readFileSync(filePath, 'utf8').split('\n')[0].trim()
  }));

  this.specBefore = snapshotTree(specDir);
  if (!this.checkExists) {
    this.checkRun = null;
    this.specAfter = snapshotTree(specDir);
    return;
  }

  const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-doctor-living-spec-'));
  try {
    const res = spawnSync('sh', ['spec/check.sh'], {
      cwd: this.repoRoot,
      env: { ...process.env, TMPDIR: tmpDir },
      encoding: 'utf8',
      timeout: 110000
    });
    this.checkRun = {
      status: res.status,
      signal: res.signal,
      error: res.error ? res.error.message : null,
      stdout: res.stdout || '',
      stderr: res.stderr || ''
    };
  } finally {
    fs.rmSync(tmpDir, { recursive: true, force: true });
  }
  this.specAfter = snapshotTree(specDir);
});

Then('living-spec-checked-by-every-build: the living specification scripts are executable and Go spec files use the spec build tag', function () {
  assert.ok(this.checkExists, 'expected spec/check.sh to exist');
  assert.ok(this.checkExecutable, 'expected spec/check.sh to be executable');
  assert.ok(this.stubExists, 'expected spec/stubs/stub.sh to exist');
  assert.ok(this.stubExecutable, 'expected spec/stubs/stub.sh to be executable');
  assert.ok(this.goFiles.length > 0, 'expected Go test files under spec/');
  for (const file of this.goFiles) {
    assert.strictEqual(file.firstLine, '//go:build spec', `expected ${file.rel} to start with //go:build spec`);
  }
});

Then('living-spec-checked-by-every-build: the living specification check script exits 0 with passing tests and leaves spec unchanged', function () {
  assert.notStrictEqual(this.checkRun, null, 'expected spec/check.sh to run');
  const combined = `${this.checkRun.stdout}\n${this.checkRun.stderr}`;
  assert.strictEqual(this.checkRun.error, null, `expected sh spec/check.sh to run without spawn error: ${this.checkRun.error}`);
  assert.strictEqual(this.checkRun.status, 0, `expected sh spec/check.sh to exit 0, got ${this.checkRun.status}\n${combined}`);
  assert.ok(/\bPASS\b/.test(combined), `expected sh spec/check.sh output to report PASS\n${combined}`);
  assert.doesNotMatch(combined, /no test files|no tests to run|NO TESTS RAN/i, `expected sh spec/check.sh to execute at least one test\n${combined}`);
  assert.deepStrictEqual(this.specAfter, this.specBefore, 'expected sh spec/check.sh to leave spec/ unchanged');
});

When('living-spec-checked-by-every-build: I inspect the project configuration file', function () {
  this.projectYaml = readIfExists(path.join(this.repoRoot, '.kogen', 'project.yaml'));
});

Then('living-spec-checked-by-every-build: the project configuration registers the spec check directly after go-test without altering existing lines', function () {
  assert.notStrictEqual(this.projectYaml, null, 'expected .kogen/project.yaml to exist');
  assert.strictEqual(this.projectYaml, EXPECTED_PROJECT_YAML, 'expected .kogen/project.yaml to insert only the spec check directly after go-test');
});
