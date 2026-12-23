'use strict';
const { Given, When, Then, After, AfterAll } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const prefix = 'doctor-reviews-source-for-four-faults-in-parts: ';
const slow = { timeout: 110000 };
let buildDir;
let binary;
let claudeVersion;

// Stands in for the model program: it records every request and gives the next answer of the list.
const modelProgram = String.raw`#!__NODE__
const fs = require('fs');
const path = require('path');
const args = process.argv.slice(2);
if (args[0] === '--version') { console.log('__VERSION__ (Claude Code)'); process.exit(0); }
if (args[0] === 'auth') { console.log(JSON.stringify({ loggedIn: true, authMethod: 'claude.ai', apiProvider: 'firstParty', subscriptionType: 'max' })); process.exit(0); }
const file = path.join(__dirname, 'requests.jsonl');
const earlier = fs.existsSync(file) ? fs.readFileSync(file, 'utf8').trim().split('\n').length : 0;
fs.appendFileSync(file, JSON.stringify(fs.readFileSync(0, 'utf8')) + '\n');
const answer = JSON.parse(fs.readFileSync(path.join(__dirname, 'answers.json'), 'utf8'))[earlier];
if (answer === 'FAIL') process.exit(3);
const session = args[args.indexOf('--session-id') + 1];
const out = (event) => process.stdout.write(JSON.stringify(event) + '\n');
out({ type: 'system', subtype: 'init', cwd: process.cwd(), session_id: session, mcp_servers: [], model: 'claude-haiku-5-5', permissionMode: 'acceptEdits', apiKeySource: 'none', claude_code_version: '__VERSION__', uuid: '00000000-0000-4000-8000-000000000001' });
out({ type: 'result', subtype: 'success', is_error: false, num_turns: 1, session_id: session, result: 'done', terminal_reason: 'completed', stop_reason: 'end_turn', permission_denials: [], structured_output: { violations: answer ? [answer] : [] } });
`;

function put(dir, name, text, mode = 0o644) {
  const file = path.join(dir, name);
  fs.mkdirSync(path.dirname(file), { recursive: true });
  fs.writeFileSync(file, text, { mode });
}

function go(args) {
  const result = spawnSync('go', args, { encoding: 'utf8', timeout: 100000 });
  assert.equal(result.status, 0, `go ${args.join(' ')}: ${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  return result.stdout.trim();
}

// Every file has its own text, so a whole file is found in a request by its content.
function content(name, bytes) {
  const line = `content of ${name}\n`;
  return line.repeat(Math.ceil(bytes / line.length)).slice(0, bytes);
}

function addSource(world, name, bytes) {
  world.files[name] = content(name, bytes);
  put(world.repo, name, world.files[name]);
}

function requests(world) {
  const file = path.join(world.program, 'requests.jsonl');
  return fs.existsSync(file) ? fs.readFileSync(file, 'utf8').trim().split('\n').map((line) => JSON.parse(line)) : [];
}

function describe(world) {
  return `exit ${world.result.status}\n${world.result.stdout}\n${world.result.stderr}`;
}

function sections(world) {
  return world.result.stdout.split(/^## /m).slice(1).map((part) => {
    const [heading, ...body] = part.split('\n');
    return { heading, body };
  });
}

// Reads 200000, 200,000 and 200 000 as the same number.
function hasNumber(text, number) {
  return text.replace(/(\d)[,_ ](?=\d{3}(?!\d))/g, '$1').match(/\d+/g)?.includes(String(number)) ?? false;
}

function assertWhole(world, request, names) {
  for (const [name, text] of Object.entries(world.files)) {
    const parts = request.split(text).length - 1;
    if (names.includes(name)) assert.equal(parts, 1, `want ${name} whole and once in the request, got it ${parts} times\n${describe(world)}`);
    else assert.ok(!request.includes(`content of ${name}\n`), `want no content of ${name} in the request\n${describe(world)}`);
  }
}

Given(`${prefix}Doctor is built`, slow, function () {
  if (!binary) {
    buildDir = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-parts-bin-'));
    const file = path.join(buildDir, 'kogen-doctor');
    go(['build', '-o', file, '.']);
    const executor = go(['list', '-m', '-f', '{{.Dir}}', 'github.com/KogenAI/kogen-executor']);
    const source = fs.readFileSync(path.join(executor, 'executor', 'claudecode', 'runtime.go'), 'utf8');
    claudeVersion = /const Version = "([^"]+)"/.exec(source)[1];
    binary = file;
  }
});

Given(`${prefix}a repository without .kogen\\/project.yaml and a PATH without kogen-canon`, function () {
  this.root = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-parts-')));
  this.repo = path.join(this.root, 'shop');
  this.bin = path.join(this.root, 'bin');
  this.home = path.join(this.root, 'home');
  this.program = path.join(this.home, '.kogen', 'claude-code', claudeVersion);
  this.files = {};
  this.answers = [];
  fs.mkdirSync(this.repo);
  put(this.program, 'claude', modelProgram.replaceAll('__NODE__', process.execPath).replaceAll('__VERSION__', claudeVersion), 0o755);
  // PATH holds only these tools, so an installed kogen-canon is never found.
  fs.mkdirSync(this.bin);
  for (const tool of ['sh', 'git']) {
    const found = spawnSync('sh', ['-c', `command -v ${tool}`], { encoding: 'utf8' });
    assert.equal(found.status, 0, `${tool} is not installed`);
    fs.symlinkSync(found.stdout.trim(), path.join(this.bin, tool));
  }
});

const role = (model) => `models:\n  review: {executor: claude-code, model: ${model}, effort: low}\n`;

Given(`${prefix}a private review role with model {string}`, function (model) {
  put(this.repo, '.kogen/local/models.yaml', role(model));
});

Given(`${prefix}a review role`, function () {
  put(this.repo, '.kogen/models.yaml', role('claude-haiku-5-5'));
});

Given(`${prefix}a lineup without a review role`, function () {
  put(this.repo, '.kogen/models.yaml', 'models:\n  shape: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n');
});

Given(`${prefix}these source files:`, function (table) {
  for (const { path: name, bytes } of table.hashes()) addSource(this, name, Number(bytes));
});

Given(`${prefix}Git ignores {string}`, function (pattern) {
  const init = spawnSync('git', ['init', '-q', this.repo], { encoding: 'utf8' });
  assert.equal(init.status, 0, `git init: ${init.stderr}`);
  put(this.repo, '.gitignore', `${pattern}\n`);
});

Given(`${prefix}the model program answers in this order:`, function (table) {
  this.answers = table.hashes().map((row) => row.answer);
});

function runDoctor(world, names) {
  put(world.program, 'answers.json', JSON.stringify(world.answers));
  const env = { HOME: world.home, PATH: world.bin, TMPDIR: os.tmpdir(), KOGEN_CLAUDE_CODE_URL: 'http://127.0.0.1:9' };
  world.result = spawnSync(binary, [world.repo, ...names], { encoding: 'utf8', env, timeout: 100000, maxBuffer: 1 << 26 });
  assert.equal(world.result.error, undefined, `Doctor did not run: ${world.result.error}`);
}

When(`${prefix}I run Doctor on the whole repository`, slow, function () {
  runDoctor(this, []);
});

When(`${prefix}I run Doctor on {string}`, slow, function (names) {
  runDoctor(this, names.split(' '));
});

When(`${prefix}I run Doctor on {string} with {int} and then with {int} source files of {int} bytes`, slow, function (folder, first, second, bytes) {
  this.runs = [first, second].map((count) => {
    for (let i = 1; i <= count; i++) addSource(this, `${folder}/file-${i}.go`, bytes);
    const earlier = requests(this).length;
    runDoctor(this, [folder]);
    return { count, names: Object.keys(this.files), requests: requests(this).slice(earlier) };
  });
});

When(`${prefix}I read README.md of this repository`, function () {
  this.readme = fs.readFileSync('README.md', 'utf8');
});

Then(`${prefix}the exit status is {int}`, function (status) {
  assert.equal(this.result.status, status, describe(this));
});

Then(`${prefix}these requests were made, each with these files whole and no other file:`, function (table) {
  const want = table.hashes().map((row) => row.files.split(', '));
  const got = requests(this);
  assert.equal(got.length, want.length, `got ${got.length} requests, want ${want.length}\n${describe(this)}`);
  want.forEach((names, i) => assertWhole(this, got[i], names));
});

Then(`${prefix}each of the two runs made {int} request(s) with every file whole`, function (want) {
  for (const run of this.runs) {
    assert.equal(run.requests.length, want, `${run.count} files: got ${run.requests.length} requests, want ${want}\n${describe(this)}`);
    assert.equal(run.names.length, run.count);
    for (const name of run.names) assert.equal(run.requests.join('\n').split(this.files[name]).length - 1, 1, `${run.count} files: want ${name} whole and once`);
  }
});

Then(`${prefix}no request was made`, function () {
  assert.equal(requests(this).length, 0, describe(this));
});

Then(`${prefix}every request contains this text word for word:`, function (text) {
  const got = requests(this);
  assert.ok(got.length > 0, `no request was made\n${describe(this)}`);
  for (const request of got) assert.ok(request.includes(text), `the request does not contain the text of the rules\n${describe(this)}`);
});

Then(`${prefix}every request asks for the rule ID, file and line of each violation`, function () {
  const got = requests(this);
  assert.ok(got.length > 0, `no request was made\n${describe(this)}`);
  for (const request of got) assert.match(request, /rule ID[^.]*\bfile\b[^.]*\bline\b/);
});

Then(`${prefix}the report names the model {string}`, function (model) {
  assert.ok(this.result.stdout.split(/^## /m)[0].includes(model), `want ${model} above the first section\n${describe(this)}`);
});

Then(`${prefix}the report has these sections:`, function (table) {
  const got = sections(this);
  const want = table.hashes();
  assert.deepEqual(got.map((section) => section.heading), want.map((row) => row.heading), describe(this));
  want.forEach((row, i) => {
    const { body } = got[i];
    const findings = body.filter((line) => line.startsWith('- ')).map((line) => line.slice(2));
    const details = body.filter((line) => !line.startsWith('- '));
    const words = details.join('\n').split(/[\s,:`]+/);
    for (const folder of row.folders.split(', ')) assert.ok(words.includes(folder), `want folder ${folder} in ${row.heading}\n${describe(this)}`);
    assert.ok(hasNumber(details.join('\n'), row.bytes), `want ${row.bytes} bytes in ${row.heading}\n${describe(this)}`);
    const failure = details.find((line) => line.startsWith('Review failed; no judgment was made:'));
    if (row.findings === 'FAIL') {
      assert.match(failure ?? '', /made: \S/, `want the reason of the failure in ${row.heading}\n${describe(this)}`);
      assert.deepEqual(findings, [], describe(this));
    } else {
      assert.equal(failure, undefined, describe(this));
      assert.deepEqual(findings, [row.findings], describe(this));
    }
  });
});

Then(`${prefix}the report lists these files under {string}, each with its size and the limit of {int} bytes:`, function (heading, limit, table) {
  const section = sections(this).at(-1);
  assert.equal(section?.heading, heading, `want ${heading} after the parts\n${describe(this)}`);
  for (const { path: name, bytes } of table.hashes()) {
    const line = section.body.find((text) => text.includes(name));
    assert.ok(line, `want ${name} under ${heading}\n${describe(this)}`);
    assert.ok(hasNumber(line, bytes), `want the size ${bytes} in ${JSON.stringify(line)}`);
    assert.ok(hasNumber(line, limit), `want the limit ${limit} as the reason in ${JSON.stringify(line)}`);
  }
});

Then(`${prefix}the output contains {string} exactly once`, function (text) {
  const count = (this.result.stdout + this.result.stderr).split(text).length - 1;
  assert.equal(count, 1, `got ${JSON.stringify(text)} ${count} times, want once\n${describe(this)}`);
});

Then(`${prefix}the last line of the report is {string}`, function (line) {
  assert.equal(this.result.stdout.trimEnd().split('\n').at(-1), line, describe(this));
});

Then(`${prefix}README.md has a line for each status with its meaning:`, function (table) {
  for (const { status, words } of table.hashes()) {
    const number = new RegExp(`(^|[^\\w.,])${status}([^\\w.,]|$)`);
    const found = this.readme.split('\n').some((line) => number.test(line) && words.split(', ').every((word) => line.toLowerCase().includes(word)));
    assert.ok(found, `README.md has no line with status ${status} and: ${words}`);
  }
});

After(function () {
  if (this.root) fs.rmSync(this.root, { recursive: true, force: true });
});

AfterAll(function () {
  if (buildDir) fs.rmSync(buildDir, { recursive: true, force: true });
});
