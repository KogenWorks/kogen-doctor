'use strict';
const { Given, When, Then, setDefaultTimeout } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const http = require('node:http');
const https = require('node:https');
const { spawn, spawnSync } = require('node:child_process');
setDefaultTimeout(110000);
const root = path.resolve(__dirname, '../..');
const temp = () => fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-scope-'));
let binary;

function put(dir, name, text) {
  const file = path.join(dir, name);
  fs.mkdirSync(path.dirname(file), { recursive: true });
  fs.writeFileSync(file, text);
}

function repository(files) {
  const dir = temp();
  put(dir, '.kogen/project.yaml', 'version: 1\ncommands:\n  checks:\n    - name: ok\n      run: "true"\n');
  put(dir, 'README.md', 'Room principles: Work must not stop solely because a time limit was reached.\n');
  for (const [name, text] of Object.entries(files)) put(dir, name, text);
  return { dir, files };
}

function words(text) {
  return text.split(/\s+/).filter(Boolean);
}

function child(args, env) {
  return new Promise((resolve, reject) => {
    const proc = spawn(binary, args, { env, cwd: os.tmpdir() });
    let stdout = '';
    let stderr = '';
    const timer = setTimeout(() => proc.kill('SIGKILL'), 80000);
    proc.stdout.on('data', x => { stdout += x; });
    proc.stderr.on('data', x => { stderr += x; });
    proc.on('error', reject);
    proc.on('close', status => { clearTimeout(timer); resolve({ status, stdout, stderr }); });
  });
}

async function runDoctor(repo, paths) {
  const work = temp();
  const cert = path.join(work, 'cert.pem');
  const key = path.join(work, 'key.pem');
  const gen = spawnSync('openssl', ['req', '-x509', '-newkey', 'rsa:2048', '-nodes', '-days', '1', '-subj', '/CN=api.openai.com', '-addext', 'subjectAltName=DNS:api.openai.com', '-keyout', key, '-out', cert], { encoding: 'utf8', timeout: 20000 });
  assert.equal(gen.status, 0, `openssl: ${gen.stderr}`);
  put(work, 'kogen-canon', '#!/bin/sh\nif [ "$1" = rules ]; then echo "R1. Fixture rule."; fi\nexit 0\n');
  fs.chmodSync(path.join(work, 'kogen-canon'), 0o755);
  const requests = [];
  const sockets = new Set();
  const service = https.createServer({ key: fs.readFileSync(key), cert: fs.readFileSync(cert) }, (req, res) => {
    let body = '';
    req.setEncoding('utf8');
    req.on('data', x => { body += x; });
    req.on('end', () => {
      let request;
      try { request = JSON.parse(body); } catch { request = { input: body }; }
      requests.push([request.instructions, request.input].map(x => typeof x === 'string' ? x : JSON.stringify(x)).join('\n'));
      res.writeHead(200, { 'content-type': 'application/json' });
      res.end(JSON.stringify({ id: 'resp_fixture', object: 'response', status: 'completed', model: 'gpt-6-luna', output: [{ id: 'msg_fixture', type: 'message', role: 'assistant', status: 'completed', content: [{ type: 'output_text', text: 'NO VIOLATIONS', annotations: [] }] }] }));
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
  const env = { ...process.env, PATH: `${work}:${process.env.PATH}`, OPENAI_API_KEY: 'fixture-key', HTTPS_PROXY: proxyURL, https_proxy: proxyURL, NO_PROXY: '', no_proxy: '', SSL_CERT_FILE: cert };
  try {
    const result = await child([repo.dir, ...words(paths).map(name => path.join(repo.dir, name))], env);
    return { ...result, requests, repo };
  } finally {
    for (const socket of sockets) socket.destroy();
    await new Promise(resolve => proxy.close(resolve));
    service.close();
  }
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

When('doctor-review-takes-folders-or-files: I run the doctor on the repository with the paths {string}', async function (paths) {
  this.scopeResult = await runDoctor(this.scopeRepo, paths);
});

When('doctor-review-takes-folders-or-files: I run the doctor on both repositories with the paths {string}', async function (paths) {
  this.scopeResults = [];
  for (const repo of this.scopeRepos) this.scopeResults.push(await runDoctor(repo, paths));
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
