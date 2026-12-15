'use strict';
const { After, AfterAll, Given, When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { execFileSync, spawn } = require('node:child_process');
const slug = 'doctor-model-review-reject-unknown-fields';
const tag = `@${slug}`;
let buildDir;
const binaries = new Map();

function temp() { return fs.mkdtempSync(path.join(os.tmpdir(), `${slug}-`)); }
function write(file, contents, mode = 0o600) {
  fs.mkdirSync(path.dirname(file), { recursive: true });
  fs.writeFileSync(file, contents, { mode });
}
function build(native) {
  if (binaries.has(native)) return binaries.get(native);
  buildDir ??= temp();
  const target = path.join(buildDir, native ? 'doctor-native-fixture' : 'kogen-doctor');
  const flags = [];
  if (native) {
    const options = { encoding: 'utf8' };
    execFileSync('go', ['mod', 'download', 'github.com/KogenAI/kogen-loop']);
    const moduleDir = execFileSync('go', ['list', '-m', '-f', '{{.Dir}}', 'github.com/KogenAI/kogen-loop'], options).trim();
    assert.ok(path.isAbsolute(moduleDir), `got ${JSON.stringify(moduleDir)}, want the installed loop module path`);
    const fixtureModule = path.join(buildDir, 'loop-module');
    fs.cpSync(moduleDir, fixtureModule, { recursive: true });
    const original = path.join(fixtureModule, 'loop', 'loop.go');
    const source = fs.readFileSync(original, 'utf8');
    const entry = 'func (d *Direct) Request(ctx context.Context, r Request) (*provider.Response, []any, error) {';
    assert.equal(source.split(entry).length, 2, 'got no unique Direct.Request boundary, want the pinned loop requester');
    const substitute = `${entry}
 if args, ok := os.LookupEnv("DOCTOR_FIXTURE_FINISH_ARGUMENTS"); ok {
  return &provider.Response{Items: []map[string]any{{"type": "function_call", "call_id": "call_fixture", "name": "submit_review", "arguments": args}}}, r.Input, nil
 }
 return nil, nil, fmt.Errorf("missing fixture finish arguments")
}

func (d *Direct) originalFixtureRequest(ctx context.Context, r Request) (*provider.Response, []any, error) {`;
    const fixtureSource = path.join(buildDir, 'fixture-loop.go');
    const overlay = path.join(buildDir, 'overlay.json');
    write(fixtureSource, source.replace(entry, substitute));
    write(overlay, JSON.stringify({ Replace: { [original]: fixtureSource } }));
    const modfile = path.join(buildDir, 'fixture.mod');
    fs.copyFileSync('go.mod', modfile);
    fs.copyFileSync('go.sum', path.join(buildDir, 'fixture.sum'));
    execFileSync('go', ['mod', 'edit', '-modfile', modfile, '-replace', `github.com/KogenAI/kogen-loop=${fixtureModule}`]);
    flags.push('-modfile', modfile, '-overlay', overlay);
  }
  execFileSync('go', ['build', ...flags, '-o', target, '.']);
  binaries.set(native, target);
  return target;
}
AfterAll(function () { if (buildDir) fs.rmSync(buildDir, { recursive: true, force: true }); });
After({ tags: tag }, function () { if (this.root) fs.rmSync(this.root, { recursive: true, force: true }); });

function fixture(world, role) {
  world.root = temp();
  world.repo = path.join(world.root, 'repo');
  world.home = path.join(world.root, 'home');
  const bin = path.join(world.root, 'bin');
  fs.mkdirSync(world.home);
  world.env = { HOME: world.home, PATH: `${bin}:/usr/bin:/bin` };
  write(path.join(world.repo, '.kogen/project.yaml'), "version: 1\ncommands:\n  checks:\n    - name: fixture\n      run: 'true'\n");
  write(path.join(world.repo, '.kogen/models.yaml'), `models:\n  review: {${role}}\n`);
  write(path.join(world.repo, 'README.md'), 'Room principle: Never stop useful work solely because time elapsed.\n');
  write(path.join(world.repo, 'a.feature'), 'Feature: Work\n  Scenario: Keep working\n    Given useful work remains\n');
  write(path.join(bin, 'kogen-canon'), '#!/bin/sh\nexit 0\n', 0o700);
  return bin;
}

Given(`${slug}: the executor reports this structured_output:`, function (structured) {
  const bin = fixture(this, 'executor: antigravity, model: fixture, effort: low');
  const event = JSON.stringify({ event: 'result', result: { status: 'SUCCESS', conversation_id: 'fixture', structured_output: JSON.parse(structured) } });
  write(path.join(bin, 'agy'), `#!/bin/sh\ncat >/dev/null\ncat <<'REVIEW_RESULT'\n${event}\nREVIEW_RESULT\n`, 0o700);
});

Given(`${slug}: the native review call submits these raw arguments:`, function (args) {
  fixture(this, 'provider: chatgpt, model: gpt-6.1-terra, effort: high');
  this.arguments = args;
});

function run(binary, repo, env) {
  return new Promise((resolve, reject) => {
    const child = spawn(binary, [repo], { env });
    let stdout = '', stderr = '';
    child.stdout.setEncoding('utf8').on('data', chunk => { stdout += chunk; });
    child.stderr.setEncoding('utf8').on('data', chunk => { stderr += chunk; });
    child.once('error', reject);
    child.once('close', (status, signal) => resolve({ stdout, stderr, status, signal }));
  });
}

When(`${slug}: I run Doctor on the review repository`, { timeout: -1 }, async function () {
  const native = this.arguments !== undefined;
  const target = build(native);
  const env = native ? { ...this.env, DOCTOR_FIXTURE_FINISH_ARGUMENTS: this.arguments } : this.env;
  this.result = await run(target, this.repo, env);
});

function principlesResult(result) {
  const match = /^## Room principles review\n\nModel: [^\n]+\n\n([\s\S]*?)(?=^## |(?![\s\S]))/m.exec(result.stdout);
  assert.ok(match, `got ${JSON.stringify(result)}, want a Room principles review`);
  return match[1].trimEnd();
}
Then(`${slug}: Doctor makes no judgment, reporting {string} and exiting {int}`, function (prefix, code) {
  const got = principlesResult(this.result);
  assert.ok((got === prefix || got.startsWith(`${prefix}: `)) && !got.includes('\n'), `got ${JSON.stringify(got)}, want only a failure beginning ${JSON.stringify(prefix)}`);
  assert.equal(this.result.status, code, `got exit ${this.result.status}, want ${code}; ${this.result.stderr}`);
});
Then(`${slug}: Doctor exits {int} and reports this principles judgment:`, function (code, judgment) {
  const got = principlesResult(this.result);
  assert.equal(got, judgment, `got ${JSON.stringify(got)}, want ${JSON.stringify(judgment)}`);
  assert.equal(this.result.status, code, `got exit ${this.result.status}, want ${code}; ${this.result.stderr}`);
});
