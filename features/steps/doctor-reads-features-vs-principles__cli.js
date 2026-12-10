'use strict';
const { Given, When, Then, setDefaultTimeout } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const http = require('node:http');
const https = require('node:https');
const { spawn, spawnSync } = require('node:child_process');
const { reviewRequests, reportViolations } = require('./doctor-reads-features-vs-principles__observer');

setDefaultTimeout(110000);
let binary;
const temp = () => fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-review-'));
function makeRepo(principle, feature) {
  const dir = temp();
  fs.mkdirSync(path.join(dir, '.kogen'));
  fs.mkdirSync(path.join(dir, 'features'));
  fs.writeFileSync(path.join(dir, '.kogen', 'project.yaml'), 'version: 1\ncommands:\n  checks:\n    - name: ok\n      run: true\n');
  fs.writeFileSync(path.join(dir, 'README.md'), principle + '\n');
  fs.writeFileSync(path.join(dir, 'features', 'work.feature'), feature + '\n');
  return { dir, principle };
}
function runChild(bin, repo, env) {
  return new Promise((resolve) => {
    const child = spawn(bin, [repo], { env });
    let stdout = '', stderr = '';
    child.stdout.on('data', x => { stdout += x; });
    child.stderr.on('data', x => { stderr += x; });
    const timer = setTimeout(() => child.kill('SIGKILL'), 90000);
    child.on('error', e => { clearTimeout(timer); resolve({ stdout, stderr: String(e), status: null }); });
    child.on('close', status => { clearTimeout(timer); resolve({ stdout, stderr, status }); });
  });
}
async function runWithService(bin, repo) {
  const dir = temp();
  const key = path.join(dir, 'key.pem'), cert = path.join(dir, 'cert.pem');
  const gen = spawnSync('openssl', ['req', '-x509', '-newkey', 'rsa:2048', '-nodes', '-days', '1', '-subj', '/CN=api.openai.com', '-addext', 'subjectAltName=DNS:api.openai.com', '-keyout', key, '-out', cert], { encoding: 'utf8' });
  if (gen.status !== 0) throw new Error(`openssl: ${gen.stderr}`);
  const requests = [];
  const service = https.createServer({ key: fs.readFileSync(key), cert: fs.readFileSync(cert) }, (req, res) => {
    let body = '';
    req.setEncoding('utf8');
    req.on('data', chunk => { body += chunk; });
    req.on('end', () => {
      try { requests.push(JSON.parse(body)); } catch (_) { requests.push({ invalid: body }); }
      const names = [...new Set(body.match(/Count stop [0-9]+/g) || [])];
      const text = names.length ? names.map(n => `${n} — count limit forbids continued work.`).join('\n') : 'features/work.feature: Stop at a deadline — time limit forbids continued work.\nfeatures/work.feature: Stop at a count — count limit forbids continued work.';
      const response = { id: 'resp_fixture', object: 'response', status: 'completed', model: 'gpt-6-luna', output: [{ id: 'msg_fixture', type: 'message', role: 'assistant', status: 'completed', content: [{ type: 'output_text', text, annotations: [] }] }] };
      res.writeHead(200, { 'content-type': 'application/json' });
      res.end(JSON.stringify(response));
    });
  });
  const proxy = http.createServer();
  proxy.on('connect', (req, socket, head) => {
    if (req.url !== 'api.openai.com:443') { socket.destroy(); return; }
    socket.write('HTTP/1.1 200 Connection Established\r\n\r\n');
    if (head.length) socket.unshift(head);
    service.emit('connection', socket);
  });
  await new Promise(resolve => proxy.listen(0, '127.0.0.1', resolve));
  const proxyURL = `http://127.0.0.1:${proxy.address().port}`;
  const env = { ...process.env, OPENAI_API_KEY: 'fixture-key', HTTPS_PROXY: proxyURL, https_proxy: proxyURL, NO_PROXY: '', no_proxy: '', SSL_CERT_FILE: cert };
  const result = await runChild(bin, repo.dir, env);
  await new Promise(resolve => proxy.close(resolve));
  service.close();
  return { ...result, requests, repo };
}

Given('doctor-reads-features-vs-principles: the doctor is built', function () {
  if (!binary) {
    binary = path.join(temp(), 'kogen-doctor');
    const build = spawnSync('go', ['build', '-o', binary, '.'], { encoding: 'utf8' });
    assert.equal(build.status, 0, `go build: ${build.stdout}${build.stderr}`);
  }
  this.binary = binary;
});
Given('doctor-reads-features-vs-principles: a repository with these Room principles:', function (text) { this.principle = text; });
Given('doctor-reads-features-vs-principles: the repository has this feature:', function (text) { this.repo = makeRepo(this.principle, text); });
Given('doctor-reads-features-vs-principles: repositories with {int} and {int} scenarios and the same Room principle', function (a, b) {
  const principle = 'Room principles: Work must not be stopped solely because a count limit was reached.';
  this.repos = [a, b].map(count => {
    const names = Array.from({ length: count }, (_, i) => `Count stop ${i + 1}`);
    const feature = 'Feature: Work\n' + names.map(n => `  Scenario: ${n}\n    Given work remains\n    When the count limit is reached\n    Then work stops`).join('\n');
    return { ...makeRepo(principle, feature), names };
  });
});
When('doctor-reads-features-vs-principles: I run the doctor with a local model service', async function () { this.result = await runWithService(this.binary, this.repo); });
When('doctor-reads-features-vs-principles: I run the doctor on both with a local model service', async function () {
  this.results = [];
  for (const repo of this.repos) this.results.push(await runWithService(this.binary, repo));
});
Then('doctor-reads-features-vs-principles: the review sent the principles and all scenarios to GPT-6 Luna', function () {
  reviewRequests(this.result.requests, this.repo.principle, ['Stop at a deadline', 'Stop at a count', 'Finish naturally']);
  assert.equal(this.result.status, 0, `doctor: ${this.result.stderr}\n${this.result.stdout}`);
});
Then('doctor-reads-features-vs-principles: the report identifies {string} and {string} but not {string} as violations', function (a, b, good) {
  reportViolations(this.result.stdout, a, b, good);
});
Then('doctor-reads-features-vs-principles: each review sends every scenario and uses at most {int} model request', function (limit) {
  for (const result of this.results) {
    assert.ok(result.requests.length <= limit, `count ${result.repo.names.length}: ${result.requests.length} requests`);
    reviewRequests(result.requests, result.repo.principle, result.repo.names);
    assert.equal(result.status, 0, `doctor: ${result.stderr}\n${result.stdout}`);
    for (const name of result.repo.names) assert.ok(result.stdout.includes(name), `report omitted ${name}`);
  }
});

module.exports = { makeRepo, runWithService };
