'use strict';
const { Given, When, Then, setDefaultTimeout } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');
setDefaultTimeout(110000);
const root = path.resolve(__dirname, '../..');
const temp = () => fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-scope-'));
let binary;
let claudeVersion;

function put(dir, name, text) {
  const file = path.join(dir, name);
  fs.mkdirSync(path.dirname(file), { recursive: true });
  fs.writeFileSync(file, text);
}

function repository(files) {
  const dir = temp();
  put(dir, '.kogen/models.yaml', 'models:\n  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n');
  for (const [name, text] of Object.entries(files)) put(dir, name, text);
  return { dir, files };
}

function words(text) {
  return text.split(/\s+/).filter(Boolean);
}

// Stands in for the model program: it records every request and reports no violations.
const modelProgram = String.raw`#!__NODE__
const fs = require('fs');
const args = process.argv.slice(2);
if (args[0] === '--version') { console.log('__VERSION__ (Claude Code)'); process.exit(0); }
if (args[0] === 'auth') { console.log(JSON.stringify({ loggedIn: true, authMethod: 'claude.ai', apiProvider: 'firstParty', subscriptionType: 'max' })); process.exit(0); }
fs.appendFileSync(require('path').join(__dirname, 'requests.jsonl'), JSON.stringify(fs.readFileSync(0, 'utf8')) + '\n');
const session = args[args.indexOf('--session-id') + 1];
const out = (event) => process.stdout.write(JSON.stringify(event) + '\n');
out({ type: 'system', subtype: 'init', cwd: process.cwd(), session_id: session, mcp_servers: [], model: 'claude-haiku-5-5', permissionMode: 'acceptEdits', apiKeySource: 'none', claude_code_version: '__VERSION__', uuid: '00000000-0000-4000-8000-000000000001' });
out({ type: 'result', subtype: 'success', is_error: false, num_turns: 1, session_id: session, result: 'done', terminal_reason: 'completed', stop_reason: 'end_turn', permission_denials: [], structured_output: { violations: [] } });
`;

function runDoctor(repo, paths) {
  const home = temp();
  const program = path.join(home, '.kogen/claude-code', claudeVersion);
  put(program, 'claude', modelProgram.replaceAll('__NODE__', process.execPath).replaceAll('__VERSION__', claudeVersion));
  fs.chmodSync(path.join(program, 'claude'), 0o755);
  const env = { ...process.env, HOME: home, KOGEN_CLAUDE_CODE_URL: 'http://127.0.0.1:9' };
  const result = spawnSync(binary, [repo.dir, ...words(paths).map(name => path.join(repo.dir, name))], { env, cwd: os.tmpdir(), encoding: 'utf8', timeout: 80000 });
  const file = path.join(program, 'requests.jsonl');
  const requests = fs.existsSync(file) ? fs.readFileSync(file, 'utf8').trim().split('\n').map(line => JSON.parse(line)) : [];
  return { status: result.status, stdout: result.stdout, stderr: result.stderr, requests, repo };
}

function received(result, name) {
  const text = result.repo.files[name];
  return result.requests.some(r => r.includes(text));
}

function mentioned(result, name) {
  return result.requests.some(r => r.includes(name));
}

Given('doctor-review-takes-folders-or-files: the doctor is built', function () {
  if (!binary) {
    binary = path.join(temp(), 'doctor');
    const built = spawnSync('go', ['build', '-o', binary, '.'], { cwd: root, encoding: 'utf8', timeout: 90000 });
    assert.equal(built.status, 0, `go build: ${built.stdout}${built.stderr}`);
    const listed = spawnSync('go', ['list', '-m', '-f', '{{.Dir}}', 'github.com/KogenAI/kogen-executor'], { cwd: root, encoding: 'utf8', timeout: 60000 });
    assert.equal(listed.status, 0, `go list: ${listed.stderr}`);
    const source = fs.readFileSync(path.join(listed.stdout.trim(), 'executor/claudecode/runtime.go'), 'utf8');
    claudeVersion = /const Version = "([^"]+)"/.exec(source)[1];
  }
});

Given('doctor-review-takes-folders-or-files: a repository with these files:', function (table) {
  const files = {};
  for (const row of table.hashes()) files[row.path] = row.text;
  this.scopeRepo = repository(files);
});

Given('doctor-review-takes-folders-or-files: repositories with {int} and {int} source files under {string}', function (first, second, folder) {
  this.scopeRepos = [first, second].map(count => {
    const files = {};
    for (let i = 1; i <= count; i++) files[`${folder}/file_${i}.go`] = `package sample // collection file ${i} of ${count}`;
    return repository(files);
  });
});

When('doctor-review-takes-folders-or-files: I run the doctor on the repository with the paths {string}', function (paths) {
  this.scopeResult = runDoctor(this.scopeRepo, paths);
});

When('doctor-review-takes-folders-or-files: I run the doctor on both repositories with the paths {string}', function (paths) {
  this.scopeResults = [];
  for (const repo of this.scopeRepos) this.scopeResults.push(runDoctor(repo, paths));
});

Then('doctor-review-takes-folders-or-files: the model received the contents of {string} and of no other file', function (list) {
  const result = this.scopeResult;
  const wanted = list.split(',').map(x => x.trim()).filter(Boolean);
  assert.ok(result.status !== null, `doctor did not complete: ${result.stderr}`);
  assert.ok(result.requests.length > 0, `no model request was made: ${result.stdout}${result.stderr}`);
  for (const name of wanted) {
    assert.ok(Object.hasOwn(result.repo.files, name), `fixture has no file ${name}`);
    assert.ok(received(result, name), `model did not receive ${name}`);
  }
  for (const name of Object.keys(result.repo.files).filter(x => !wanted.includes(x))) {
    assert.ok(!received(result, name), `model received the contents of ${name}`);
    assert.ok(!mentioned(result, name), `model was told about ${name}`);
  }
});

Then('doctor-review-takes-folders-or-files: doctor exited non-zero naming {string}', function (name) {
  const result = this.scopeResult;
  assert.ok(result.status !== null && result.status !== 0, `doctor exited ${result.status}: ${result.stdout}`);
  const named = path.join(result.repo.dir, name);
  assert.ok(result.stderr.includes(named), `stderr does not name ${named}: ${result.stderr}`);
});

Then('doctor-review-takes-folders-or-files: no model request was made', function () {
  assert.equal(this.scopeResult.requests.length, 0, `model requests before the failure: ${this.scopeResult.requests.length}`);
});

Then('doctor-review-takes-folders-or-files: each run sent every file under {string} using at most {int} model requests', function (folder, limit) {
  for (const result of this.scopeResults) {
    const names = Object.keys(result.repo.files);
    assert.ok(result.status !== null, `doctor did not complete: ${result.stderr}`);
    assert.ok(names.every(name => name.startsWith(`${folder}/`)));
    for (const name of names) assert.ok(received(result, name), `${names.length} files: model did not receive ${name}`);
    assert.ok(result.requests.length <= limit, `${names.length} files used ${result.requests.length} model requests, bound ${limit}`);
  }
});
