const { Given, When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

let binary;

function pinnedVersion() {
  const dir = spawnSync('go', ['list', '-m', '-f', '{{.Dir}}', 'github.com/KogenAI/kogen-executor'], { encoding: 'utf8', timeout: 60000 });
  if (dir.status === 0) {
    try {
      const source = fs.readFileSync(path.join(dir.stdout.trim(), 'executor', 'claudecode', 'runtime.go'), 'utf8');
      const match = /const Version = "([^"]+)"/.exec(source);
      if (match) return match[1];
    } catch (err) {
      return '2.1.318';
    }
  }
  return '2.1.318';
}

const fakeClaude = String.raw`#!__NODE__
const fs = require('fs');
const path = require('path');
const a = process.argv.slice(2);
const out = (o) => process.stdout.write(JSON.stringify(o) + '\n');
if (a[0] === '--version') { console.log('__VERSION__ (Claude Code)'); process.exit(0); }
if (a[0] === 'auth') { console.log(JSON.stringify({ loggedIn: true, authMethod: 'claude.ai', apiProvider: 'firstParty', subscriptionType: 'max' })); process.exit(0); }
const sid = a[a.indexOf('--session-id') + 1];
const prompt = fs.readFileSync(0, 'utf8');
const dir = path.join(__dirname, 'prompts');
fs.mkdirSync(dir, { recursive: true });
const stamp = process.hrtime.bigint().toString() + '-' + process.pid;
fs.writeFileSync(path.join(dir, stamp + '.txt'), prompt);
fs.writeFileSync(path.join(dir, stamp + '.argv.json'), JSON.stringify(a));
const answers = JSON.parse(fs.readFileSync(path.join(__dirname, 'answers.json'), 'utf8'));
const lines = prompt.includes('CANON-RULE-ONE') ? answers.canon : answers.principles;
const at = a.indexOf('--json-schema');
if (at < 0) { console.error('fake claude: no --json-schema given'); process.exit(2); }
const schema = JSON.parse(a[at + 1]);
const structured = {};
for (const [key, prop] of Object.entries(schema.properties || {})) {
  if (prop.type === 'array' && prop.items && prop.items.type === 'string') structured[key] = lines;
  else if (prop.type === 'string') structured[key] = lines.join('\n');
}
out({ type: 'system', subtype: 'init', cwd: process.cwd(), session_id: sid, mcp_servers: [], model: 'claude-sonnet-5-5', permissionMode: 'acceptEdits', apiKeySource: 'none', claude_code_version: '__VERSION__', uuid: '00000000-0000-4000-8000-000000000001' });
out({ type: 'result', subtype: 'success', is_error: false, num_turns: 1, session_id: sid, result: 'done', terminal_reason: 'completed', stop_reason: 'end_turn', permission_denials: [], structured_output: structured });
`;

const fakeCanon = String.raw`#!__NODE__
const a = process.argv.slice(2);
if (a[0] === 'rules') console.log('CANON-RULE-ONE: keep marker files out of the repository');
else if (a[0] === 'check') console.log('findings: 0');
`;

function writeRepo(world, featureCount, models) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-v3-'));
  const repo = path.join(root, 'repo');
  fs.mkdirSync(path.join(repo, '.kogen'), { recursive: true });
  fs.writeFileSync(path.join(repo, '.kogen', 'project.yaml'), "commands:\n  checks:\n    - name: ok\n      run: 'true'\n");
  if (models !== null) fs.writeFileSync(path.join(repo, '.kogen', 'models.yaml'), models);
  fs.writeFileSync(path.join(repo, 'README.md'), '# Fixture\n\nRoom principles: README-MARKER-5, no hard limits on time.\n');
  fs.writeFileSync(path.join(repo, 'marker.txt'), 'SOURCE-MARKER-9\n');
  for (let i = 1; i <= featureCount; i++) {
    fs.writeFileSync(path.join(repo, `f${i}.feature`), `Feature: F${i}\n  Scenario: FEATURE-MARKER-${i}\n    Given a step\n`);
  }
  world.root = root;
  world.repo = repo;
  world.home = path.join(root, 'home');
  world.bin = path.join(root, 'bin');
  fs.mkdirSync(world.home, { recursive: true });
  fs.mkdirSync(world.bin, { recursive: true });
}

const lineup = (review) => `models:\n  shape: {executor: claude-code, model: claude-sonnet-5-5, effort: high}\n  build: {executor: claude-code, model: claude-sonnet-5-5, effort: high}\n${review}`;

Given('doctor-review-through-executor-v3: the doctor binary is built', function () {
  if (!binary) {
    binary = path.join(fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-v3-bin-')), 'kogen-doctor');
    const result = spawnSync('go', ['build', '-o', binary, '.'], { encoding: 'utf8', timeout: 100000 });
    assert.equal(result.status, 0, `go build: ${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  }
});

Given('doctor-review-through-executor-v3: a repository with a README, {int} feature file(s) and a source file, whose lineup names a review role served by Claude Code', function (count) {
  writeRepo(this, count, lineup('  review: {executor: claude-code, model: claude-haiku-5-5, effort: low}\n'));
});

Given('doctor-review-through-executor-v3: a repository with a README, {int} feature file(s) and a source file, whose lineup names only the shape and build roles', function (count) {
  writeRepo(this, count, lineup(''));
});

Given('doctor-review-through-executor-v3: a repository with a README, {int} feature file(s) and a source file, and no lineup file', function (count) {
  writeRepo(this, count, null);
});

Given('doctor-review-through-executor-v3: a fake kogen-canon on the PATH', function () {
  const file = path.join(this.bin, 'kogen-canon');
  fs.writeFileSync(file, fakeCanon.replaceAll('__NODE__', process.execPath));
  fs.chmodSync(file, 0o755);
});

function installClaude(world, principles, canon) {
  const dir = path.join(world.home, '.kogen', 'claude-code', pinnedVersion());
  fs.mkdirSync(dir, { recursive: true });
  const file = path.join(dir, 'claude');
  fs.writeFileSync(file, fakeClaude.replaceAll('__NODE__', process.execPath).replaceAll('__VERSION__', path.basename(dir)));
  fs.chmodSync(file, 0o755);
  fs.writeFileSync(path.join(dir, 'answers.json'), JSON.stringify({ principles, canon }));
  world.claudeDir = dir;
}

Given('doctor-review-through-executor-v3: a fake Claude Code that answers the principles review with {string} and the canon review with {string}', function (principles, canon) {
  installClaude(this, [principles], [canon]);
});

Given('doctor-review-through-executor-v3: a fake Claude Code that reports no violations', function () {
  installClaude(this, [], []);
});

When('doctor-review-through-executor-v3: I run doctor on the repository', function () {
  const env = { ...process.env, HOME: this.home, PATH: `${this.bin}:${process.env.PATH}`, KOGEN_CLAUDE_CODE_URL: 'http://127.0.0.1:9' };
  delete env.OPENAI_API_KEY;
  this.result = spawnSync(binary, [this.repo], { encoding: 'utf8', timeout: 100000, env });
  assert.equal(this.result.error, undefined, `doctor did not run: ${this.result.error}`);
});

function prompts(world) {
  const dir = path.join(world.claudeDir, 'prompts');
  if (!fs.existsSync(dir)) return [];
  return fs.readdirSync(dir).filter((f) => f.endsWith('.txt')).sort().map((f) => ({
    text: fs.readFileSync(path.join(dir, f), 'utf8'),
    argv: JSON.parse(fs.readFileSync(path.join(dir, f.replace(/\.txt$/, '.argv.json')), 'utf8')),
  }));
}

function section(world, heading) {
  const found = world.result.stdout.split(/^## /m).find((part) => part.startsWith(heading + '\n'));
  assert.ok(found, `report has no "${heading}" section:\n${world.result.stdout}\n${world.result.stderr}`);
  return found;
}

Then('doctor-review-through-executor-v3: no root Go file or README.md contains {string}', function (literal) {
  const files = fs.readdirSync('.', { withFileTypes: true }).filter((e) => e.isFile() && (e.name.endsWith('.go') || e.name === 'README.md')).map((e) => e.name);
  assert.ok(files.includes('README.md') && files.some((f) => f.endsWith('.go')), `expected README.md and root Go files, found ${files}`);
  const hits = files.filter((f) => fs.readFileSync(f, 'utf8').includes(literal));
  assert.deepEqual(hits, [], `files containing ${literal}: ${hits}`);
});

Then('doctor-review-through-executor-v3: the run exits with code {int}', function (code) {
  assert.equal(this.result.status, code, `exit ${this.result.status}\n${this.result.stdout}\n${this.result.stderr}`);
});

Then('doctor-review-through-executor-v3: the run exits with a nonzero code', function () {
  assert.notEqual(this.result.status, null, 'doctor was terminated by a signal');
  assert.notEqual(this.result.status, 0, `doctor exited zero\n${this.result.stdout}\n${this.result.stderr}`);
});

Then('doctor-review-through-executor-v3: the Room principles review section lists {string} and names model {string}', function (line, model) {
  const text = section(this, 'Room principles review');
  assert.ok(text.split('\n').some((l) => l.trim() === `- ${line}`), `principles section does not list ${line}:\n${text}`);
  assert.ok(text.includes(`Model: ${model}`), `principles section does not name model ${model}:\n${text}`);
});

Then('doctor-review-through-executor-v3: the Canon review section lists {string}', function (line) {
  const text = section(this, 'Canon review');
  assert.ok(text.split('\n').some((l) => l.trim() === `- ${line}`), `canon section does not list ${line}:\n${text}`);
});

Then('doctor-review-through-executor-v3: Claude Code ran {int} time(s)', function (count) {
  assert.equal(prompts(this).length, count, `Claude Code runs\n${this.result.stdout}\n${this.result.stderr}`);
});

Then('doctor-review-through-executor-v3: every Claude Code run used model {string} with effort {string}', function (model, effort) {
  const runs = prompts(this);
  assert.ok(runs.length > 0, `Claude Code never ran\n${this.result.stdout}\n${this.result.stderr}`);
  for (const run of runs) {
    assert.equal(run.argv[run.argv.indexOf('--model') + 1], model, `argv ${JSON.stringify(run.argv)}`);
    assert.equal(run.argv[run.argv.indexOf('--effort') + 1], effort, `argv ${JSON.stringify(run.argv)}`);
  }
});

Then('doctor-review-through-executor-v3: one Claude Code prompt contains both {string} and {string}', function (first, second) {
  const runs = prompts(this);
  assert.ok(runs.some((r) => r.text.includes(first) && r.text.includes(second)), `no prompt of ${runs.length} contains both ${first} and ${second}\n${this.result.stdout}\n${this.result.stderr}`);
});

Then('doctor-review-through-executor-v3: the Room principles review section says the review failed and names the missing role {string}', function (role) {
  const text = section(this, 'Room principles review');
  const expression = new RegExp(`no judgment was made: .*\\b${role}\\b`);
  assert.ok(text.split('\n').some((l) => expression.test(l)), `principles section does not report the missing ${role} role:\n${text}`);
});
