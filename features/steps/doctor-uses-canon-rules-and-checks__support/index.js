'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const http = require('node:http');
const https = require('node:https');
const { spawn, spawnSync } = require('node:child_process');
const root = path.resolve(__dirname, '../../..');
const dataPath = path.join(root, '.kogen/intents/doctor-uses-canon-rules-and-checks/canon-fixtures.json');
const principle = 'Room principles: Work must not stop solely because a time limit was reached.';
const principleFinding = 'features/work.feature: Stop at a deadline — time limit forbids continued work.';
const temp = () => fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-canon-'));
function put(dir, name, text) {
  const file = path.join(dir, name);
  fs.mkdirSync(path.dirname(file), { recursive: true });
  fs.writeFileSync(file, text);
}
function fixture(stack, state, count = 1) {
  const dir = temp();
  const files = {
    '.kogen/project.yaml': 'version: 1\ncommands:\n  checks:\n    - name: ok\n      run: "printf ran > deterministic-marker; echo declared-ok"\n',
    'README.md': principle + '\n',
    'features/work.feature': 'Feature: Work\n  Scenario: Stop at a deadline\n    Given work remains\n    When a time limit is reached\n    Then work stops\n'
  };
  const sources = {};
  if (stack === 'go') {
    files['go.mod'] = 'module example.com/canon-fixture\n\ngo 1.27.2\n';
    for (let i = 1; i <= count; i++) {
      const name = i === 1 ? 'service.go' : `part_${i}.go`;
      sources[name] = `package sample\nimport "context"\nfunc Work${i}(${state === 'violating' ? 'name string, ctx context.Context' : 'ctx context.Context, name string'}) {}\n`;
    }
    sources['service_test.go'] = state === 'violating' ? 'package sample\nimport "time"\nfunc test() { time.Sleep(time.Second) }\n' : 'package sample\n\nfunc test() {}\n';
  } else {
    files['mix.exs'] = 'defmodule Sample.MixProject do\n  use Mix.Project\nend\n';
    sources['test/sample_test.exs'] = `defmodule SampleTest do\n  use ExUnit.Case${state === 'clean' ? ', async: true' : ''}\nend\n`;
  }
  Object.assign(files, sources);
  for (const [name, text] of Object.entries(files)) put(dir, name, text);
  return { dir, stack, state, count, files, sources };
}
function build(source = '.') {
  const binary = path.join(temp(), 'doctor');
  const result = spawnSync('go', ['build', '-o', binary, source], { cwd: root, encoding: 'utf8', timeout: 90000 });
  assert.equal(result.status, 0, `go build ${source}: ${result.stdout}${result.stderr}`);
  return binary;
}
function child(binary, args, env) {
  return new Promise((resolve, reject) => {
    const process = spawn(binary, args, { env });
    let stdout = '', stderr = '';
    const timer = setTimeout(() => process.kill('SIGKILL'), 70000);
    process.stdout.on('data', x => { stdout += x; });
    process.stderr.on('data', x => { stderr += x; });
    process.on('error', reject);
    process.on('close', status => { clearTimeout(timer); resolve({ status, stdout, stderr }); });
  });
}
async function runDoctor(binary, repo, outFile = false) {
  const data = JSON.parse(fs.readFileSync(dataPath, 'utf8'));
  const work = temp();
  const log = path.join(work, 'canon.jsonl');
  const cert = path.join(work, 'cert.pem'), key = path.join(work, 'key.pem');
  const gen = spawnSync('openssl', ['req', '-x509', '-newkey', 'rsa:2048', '-nodes', '-days', '1', '-subj', '/CN=api.openai.com', '-addext', 'subjectAltName=DNS:api.openai.com', '-keyout', key, '-out', cert], { encoding: 'utf8', timeout: 10000 });
  assert.equal(gen.status, 0, `openssl: ${gen.stderr}`);
  put(work, 'kogen-canon', `#!/bin/sh\nexec "$KOGEN_NODE" '${__filename}' "$@"\n`);
  fs.chmodSync(path.join(work, 'kogen-canon'), 0o755);
  const requests = [];
  const sockets = new Set();
  const service = https.createServer({ key: fs.readFileSync(key), cert: fs.readFileSync(cert) }, (req, res) => {
    let body = '';
    req.setEncoding('utf8');
    req.on('data', x => { body += x; });
    req.on('end', () => {
      let request;
      try { request = JSON.parse(body); } catch { request = { invalid: body }; }
      requests.push({ request, method: req.method, url: req.url, auth: req.headers.authorization });
      const input = typeof request.input === 'string' ? request.input : JSON.stringify(request.input);
      const canon = /GC2|EX1|Breach:|Check:/.test(body);
      let text = principleFinding;
      if (canon) {
        const lines = [];
        if (repo.stack === 'go' && input.includes('GC2.')) {
          for (const [name, source] of Object.entries(repo.sources)) {
            if (source.includes('name string, ctx context.Context') && input.includes(name) && input.includes(source.trim())) lines.push(`${name}:3: GC2. context.Context is not the first parameter.`);
          }
        }
        if (repo.stack === 'elixir' && repo.state === 'violating' && input.includes('EX1.') && input.includes(repo.sources['test/sample_test.exs'].trim())) lines.push('test/sample_test.exs:2: EX1. Tests run in parallel by default.');
        text = lines.length ? lines.join('\n') : 'NO VIOLATIONS';
      }
      res.writeHead(200, { 'content-type': 'application/json' });
      res.end(JSON.stringify({ id: 'resp_fixture', object: 'response', status: 'completed', model: 'gpt-6-luna', output: [{ id: 'msg_fixture', type: 'message', role: 'assistant', status: 'completed', content: [{ type: 'output_text', text, annotations: [] }] }] }));
    });
  });
  const proxy = http.createServer();
  proxy.on('connection', socket => { sockets.add(socket); socket.on('close', () => sockets.delete(socket)); });
  proxy.on('connect', (req, socket, head) => {
    if (req.url !== 'api.openai.com:443') { socket.destroy(); return; }
    socket.write('HTTP/1.1 200 Connection Established\r\n\r\n');
    if (head.length) socket.unshift(head);
    service.emit('connection', socket);
  });
  await new Promise(resolve => proxy.listen(0, '127.0.0.1', resolve));
  const proxyURL = `http://127.0.0.1:${proxy.address().port}`;
  const env = { ...process.env, PATH: `${work}:${process.env.PATH}`, KOGEN_NODE: process.env.KOGEN_NODE || process.execPath, CANON_FIXTURE_DATA: dataPath, CANON_FIXTURE_LOG: log, OPENAI_API_KEY: 'fixture-key', HTTPS_PROXY: proxyURL, https_proxy: proxyURL, NO_PROXY: '', no_proxy: '', SSL_CERT_FILE: cert };
  try {
    const reportFile = path.join(work, 'report.md');
    const result = await child(binary, outFile ? [repo.dir, '--out', reportFile] : [repo.dir], env);
    const report = outFile && fs.existsSync(reportFile) ? fs.readFileSync(reportFile, 'utf8') : result.stdout;
    const calls = fs.existsSync(log) ? fs.readFileSync(log, 'utf8').trim().split('\n').filter(Boolean).map(x => JSON.parse(x)) : [];
    return { ...result, report, requests, calls, repo, data, outFile };
  } finally {
    for (const socket of sockets) socket.destroy();
    await new Promise(resolve => proxy.close(resolve));
    service.close();
  }
}
function wiring(result) {
  const { calls, requests, repo, data } = result;
  assert.ok(result.status !== null, `doctor did not complete: ${result.stderr}`);
  const rules = calls.filter(c => c.args[0] === 'rules');
  const checks = calls.filter(c => c.args[0] === 'check');
  assert.equal(rules.length, 1, 'doctor must obtain canon rules for the repository');
  assert.equal(checks.length, 1, 'doctor must run canon check for the repository');
  assert.equal(path.resolve(rules[0].args[1]), repo.dir, 'rules targeted the wrong repository');
  assert.equal(path.resolve(checks[0].args[1]), repo.dir, 'check targeted the wrong repository');
  const canon = requests.filter(r => [r.request.instructions, r.request.input].map(x => typeof x === 'string' ? x : JSON.stringify(x)).join('\n').includes(rules[0].output.trim()));
  assert.ok(canon.length > 0, 'model review omitted the output of canon rules for this stack');
  for (const name of Object.keys(repo.sources)) {
    const source = fs.readFileSync(path.join(repo.dir, name), 'utf8');
    assert.ok(canon.some(r => {
      const input = typeof r.request.input === 'string' ? r.request.input : JSON.stringify(r.request.input);
      return input.includes(name) && input.includes(source.trim());
    }), `canon model review omitted code ${name}`);
  }
  for (const r of canon) {
    assert.equal(r.method, 'POST');
    assert.equal(r.url, '/v1/responses');
    assert.equal(r.auth, 'Bearer fixture-key');
    assert.equal(r.request.model, 'gpt-6-luna');
  }
}
function finding(result, rule, location) {
  assert.ok(result.report.split('\n').some(line => line.includes(rule) && line.includes(location)), `report omitted rule ${rule} at ${location}:\n${result.report}`);
}
function modelFinding(result) {
  const rules = result.calls.find(c => c.args[0] === 'rules').output;
  const wording = result.repo.stack === 'go' ? 'context.Context' : 'Tests run in parallel';
  const ruleLine = rules.split('\n').find(line => !line.startsWith('Breach:') && line.includes(wording));
  assert.ok(ruleLine, 'fixture rules omit the applicable prose rule');
  const rule = ruleLine.slice(0, ruleLine.indexOf(' ') + 1).trim();
  const sourceEntry = Object.entries(result.repo.sources).find(([name, text]) => result.repo.stack === 'go' ? text.includes('name string, ctx context.Context') : text.includes('use ExUnit.Case'));
  assert.ok(sourceEntry, 'fixture has no applicable source');
  const [name, text] = sourceEntry;
  const line = text.split('\n').findIndex(line => result.repo.stack === 'go' ? line.includes('name string, ctx context.Context') : line.includes('use ExUnit.Case')) + 1;
  finding(result, rule, `${name}:${line}`);
}
function checkFinding(result) {
  const output = result.calls.find(c => c.args[0] === 'check').output;
  const entries = output.split('\n').filter(line => /^\S+ \S+:\d+ /.test(line));
  assert.ok(entries.length > 0, 'fixture did not emit a coded violation');
  for (const entry of entries) {
    const [rule, location] = entry.split(' ');
    finding(result, rule, location);
  }
}
function clean(result) {
  assert.match(result.report, /canon/i, 'report must show that canon review ran');
  for (const name of Object.keys(result.repo.sources)) assert.ok(!result.report.includes(`${name}:`), `clean repository has a code finding: ${name}`);
}
function unchanged(result) {
  const checkName = fs.readFileSync(path.join(result.repo.dir, '.kogen/project.yaml'), 'utf8').match(/name: (.+)/)[1];
  assert.ok(result.report.includes(`## ${checkName}\n`), 'configured check disappeared');
  assert.match(result.report.slice(result.report.indexOf(`## ${checkName}\n`)), /Exit code: 0/);
  assert.equal(fs.readFileSync(path.join(result.repo.dir, 'deterministic-marker'), 'utf8'), 'ran');
  assert.match(result.report, /## Room principles review/);
  assert.ok(result.report.includes(principleFinding), 'existing principles finding disappeared');
  const principles = result.requests.filter(r => JSON.stringify(r.request).includes(principle) && JSON.stringify(r.request).includes('Stop at a deadline'));
  assert.equal(principles.length, 1, 'principles review must stay a separate request');
  for (const [name, source] of Object.entries(result.repo.files)) assert.equal(fs.readFileSync(path.join(result.repo.dir, name), 'utf8'), source, `doctor edited ${name}`);
  if (result.outFile) assert.equal(result.stdout, '', '--out must not also print the report');
}
function wording(result) {
  assert.doesNotMatch(result.report + result.stderr + fs.readFileSync(path.join(root, 'README.md'), 'utf8'), /\bweekly\b/i);
}
function bounded(results, limit) {
  for (const result of results) {
    wiring(result);
    assert.ok(result.requests.length <= limit, `${result.repo.count} files used ${result.requests.length} model requests, bound ${limit}`);
    const rules = result.calls.find(c => c.args[0] === 'rules').output;
    const rule = rules.split('\n').find(line => line.includes('context.Context') && !line.startsWith('Breach:')).split(' ')[0];
    for (const [name, source] of Object.entries(result.repo.sources).filter(([n]) => !n.endsWith('_test.go'))) {
      const line = source.split('\n').findIndex(line => line.includes('name string, ctx context.Context')) + 1;
      finding(result, rule, `${name}:${line}`);
    }
  }
}
function canonMain(args) {
  const data = JSON.parse(fs.readFileSync(process.env.CANON_FIXTURE_DATA, 'utf8'));
  const [command, repo, ...options] = args;
  const stack = fs.existsSync(path.join(repo || '', 'go.mod')) ? 'go' : 'elixir';
  const record = (output, exit) => {
    fs.appendFileSync(process.env.CANON_FIXTURE_LOG, JSON.stringify({ args, output, exit }) + '\n');
    process.stdout.write(output);
    process.exitCode = exit;
  };
  if (command === 'rules') { record(data[stack].rules, 0); return; }
  if (command !== 'check' || options.length) { process.stderr.write('invalid canon fixture invocation\n'); process.exitCode = 2; return; }
  const file = stack === 'go' ? 'service_test.go' : 'test/sample_test.exs';
  const text = fs.readFileSync(path.join(repo, file), 'utf8');
  const broken = stack === 'go' ? text.includes('time.Sleep') : !text.includes('async: true');
  const id = stack === 'go' ? 'go-test-fixed-sleep' : 'exunit-serial-without-reason';
  record((broken ? data[stack].finding : '') + data[stack].counts.replace(`${id}: 0`, `${id}: ${broken ? 1 : 0}`), broken ? 1 : 0);
}
module.exports = { fixture, build, runDoctor, wiring, finding, modelFinding, checkFinding, clean, unchanged, wording, bounded };
if (require.main === module) canonMain(process.argv.slice(2));
