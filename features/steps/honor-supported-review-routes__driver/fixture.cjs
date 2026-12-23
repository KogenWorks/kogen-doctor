const assert = require('node:assert/strict');
const { spawn, spawnSync } = require('node:child_process');
const fs = require('node:fs');
const http = require('node:http');
const os = require('node:os');
const path = require('node:path');

const labels = ['Scenario review', 'Canon review'];
const findings = ['chosen/case.feature: Scoped case — fixture principle finding', 'RULE-FIXTURE: chosen/source.go:1 — fixture Canon finding'];
const clean = ['The model reported no scenario that a principle forbids.', 'The model reported no canon violations.'];
const failure = 'Review failed; no judgment was made:';
const markers = [['README-FIXTURE', 'FEATURE-SELECTED'], ['RULE-FIXTURE', 'SOURCE-SELECTED']];

function area(prompt) {
  return prompt.includes('RULE-FIXTURE') ? 1 : 0;
}
function answer(reply, prompt) {
  return { violations: reply === 'invalid' ? [null] : reply === 'findings' ? [findings[area(prompt)]] : [] };
}
function append(file, value) {
  fs.appendFileSync(file, JSON.stringify(value) + '\n');
}
function runtime(route) {
  const { FIXTURE_CONTACTS: log, FIXTURE_REPLY: reply, FIXTURE_VERSION: version } = process.env;
  const a = process.argv.slice(2);
  const val = (flag) => a[a.indexOf(flag) + 1];
  const send = (value) => process.stdout.write(JSON.stringify(value) + '\n');
  if (a[0] === '--version' || a[0] === 'auth') {
    append(log, { route, preflight: true });
    if (a[0] === '--version') console.log(route === 'claude-code' ? `${version} (Claude Code)` : 'agy fixture');
    else send({ loggedIn: true, authMethod: 'claude.ai', apiProvider: 'firstParty', subscriptionType: 'max' });
    return;
  }
  const input = fs.readFileSync(0, 'utf8');
  const contact = { route, model: val('--model'), effort: val('--effort'), prompt: input };
  append(log, contact);
  const schema = JSON.parse(val('--json-schema'));
  if (route === 'antigravity') {
    assert.equal(val('--mode'), 'plan', 'Doctor must not use an editing mode');
    const event = JSON.parse(input);
    assert.equal(event.event, 'user');
    assert.equal(event.message.role, 'user');
    assert.ok(schema.properties.violations);
    const result = { status: reply === 'refused' ? 'ERROR' : 'SUCCESS', conversation_id: 'fixture-conversation' };
    if (reply !== 'no submission') result.structured_output = answer(reply, event.message.content);
    send({ event: 'result', result });
    return;
  }
  const settings = JSON.parse(fs.readFileSync(val('--settings'), 'utf8'));
  const pretool = settings.hooks.PreToolUse.flatMap((entry) => entry.hooks).find((hook) => hook.type === 'command');
  const hook = spawnSync(pretool.command, pretool.args, {
    input: JSON.stringify({ cwd: process.cwd(), tool_name: 'Write', tool_use_id: 'fixture-protected-write', tool_input: { file_path: path.join(process.cwd(), '.git/config') } }),
    encoding: 'utf8',
  });
  const decision = hook.status === 0 && JSON.parse(hook.stdout).hookSpecificOutput.permissionDecision;
  append(log, { route, hookDecision: decision });
  const sid = val(a.includes('--resume') ? '--resume' : '--session-id');
  send({ type: 'system', subtype: 'init', cwd: process.cwd(), session_id: sid, apiKeySource: 'none', permissionMode: 'acceptEdits', mcp_servers: [] });
  const result = { type: 'result', subtype: 'success', is_error: false, session_id: sid, result: 'done', terminal_reason: 'completed', stop_reason: 'end_turn' };
  if (reply === 'refused') Object.assign(result, { subtype: 'error_during_execution', is_error: true, errors: ['fixture refused'] });
  else if (reply !== 'no submission') result.structured_output = answer(reply, input);
  send(result);
}

function listen(reply, log) {
  const frame = (value) => `data: ${JSON.stringify(value)}\n\n`;
  const server = http.createServer(async (req, res) => {
    try {
      const chunks = [];
      for await (const chunk of req) chunks.push(chunk);
      const body = JSON.parse(Buffer.concat(chunks));
      const route = { 'Bearer fake-chatgpt': 'chatgpt', 'Bearer fake-supergrok': 'supergrok' }[req.headers.authorization] || 'wrong-account';
      const prompt = JSON.stringify([body.instructions, body.input]);
      append(log, { route, method: req.method, endpoint: req.url, prompt, model: body.model, effort: body.reasoning?.effort });
      if (reply === 'refused') {
        res.writeHead(400, { 'Content-Type': 'application/json' });
        res.end(JSON.stringify({ error: { type: 'invalid_request_error', message: 'fixture refused' } }));
        return;
      }
      res.writeHead(200, { 'Content-Type': 'text/event-stream' });
      const emitItem = (item) => res.write(frame({ type: 'response.output_item.done', output_index: 0, item }));
      if (reply === 'no submission') {
        emitItem({ type: 'message', id: 'msg_1', role: 'assistant', status: 'completed', content: [{ type: 'output_text', text: '{"violations":[]}' }] });
      } else {
        const tool = body.tools?.find((t) => t.type === 'function' && t.parameters?.properties?.violations);
        assert.ok(tool, 'native review did not request a structured violations submission');
        emitItem({ type: 'function_call', id: 'fc_1', status: 'completed', call_id: 'call_1', name: tool.name, arguments: JSON.stringify(answer(reply, prompt)) });
      }
      res.end(frame({ type: 'response.completed', response: { status: 'completed', usage: { input_tokens: 10, output_tokens: 4 } } }));
    } catch (err) {
      append(log, { fixtureError: String(err) });
      res.destroy(err);
    }
  });
  return new Promise((resolve, reject) => {
    server.once('error', reject);
    server.listen(0, '127.0.0.1', () => resolve(server));
  });
}

function invoke(bin, args, options) {
  return new Promise((resolve, reject) => {
    const child = spawn(bin, args, options);
    let stdout = '', stderr = '';
    child.stdout.setEncoding('utf8').on('data', (s) => { stdout += s; });
    child.stderr.setEncoding('utf8').on('data', (s) => { stderr += s; });
    child.once('error', reject);
    child.once('close', (code, signal) => resolve({ code, signal, stdout, stderr }));
  });
}

async function run(build, spec, reply, destination) {
  const dir = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'doctor-routes-')));
  const repo = path.join(dir, 'repo'), home = path.join(dir, 'home'), bin = path.join(dir, 'bin');
  const log = path.join(dir, 'contacts.jsonl'), out = path.join(dir, 'report.md'), tmp = path.join(dir, 'tmp');
  let server;
  const put = (base, rel, text, mode) => {
    const file = path.join(base, rel);
    fs.mkdirSync(path.dirname(file), { recursive: true });
    fs.writeFileSync(file, text, { mode });
  };
  try {
    fs.mkdirSync(tmp);
    put(repo, '.kogen/project.yaml', "commands:\n  checks:\n    - name: whole repository check\n      run: 'test -f outside.go'\n");
    const selection = ['chatgpt', 'supergrok', 'anthropic'].includes(spec.route) ? `provider: ${spec.route}` : `executor: ${spec.route === 'unknown' ? 'not-supported' : spec.route}`;
    const review = spec.route === 'missing' ? '' : `  review: {${selection}, model: ${spec.model}, effort: ${spec.effort}}\n`;
    const teamReview = spec.route === 'antigravity' ? '  review: {executor: claude-code, model: claude-sonnet-5-5, effort: low}\n' : review;
    put(repo, '.kogen/models.yaml', 'models:\n  shape: {executor: claude-code, model: claude-sonnet-5-5, effort: high}\n  build: {provider: chatgpt, model: gpt-6.1-terra, effort: high}\n' + teamReview);
    if (spec.route === 'antigravity') put(repo, '.kogen/local/models.yaml', 'models:\n' + review);
    put(repo, 'README.md', '# Fixture\n\n## Principles\n\nREADME-FIXTURE\n');
    put(repo, 'chosen/case.feature', 'Feature: FEATURE-SELECTED\n  Scenario: Scoped case\n    Given a fixture\n');
    put(repo, 'chosen/source.go', 'package example // SOURCE-SELECTED\n');
    put(repo, 'outside.feature', 'Feature: FEATURE-OUTSIDE\n');
    put(repo, 'outside.go', 'package example // SOURCE-OUTSIDE\n');
    const gitEnv = { HOME: home, PATH: '/usr/bin:/bin', GIT_CONFIG_NOSYSTEM: '1' };
    for (const args of [['init', '-q', '--template='], ['config', '--local', 'fixture.private', 'PRIVATE-FIXTURE']]) {
      const git = spawnSync('git', args, { cwd: repo, env: gitEnv, encoding: 'utf8' });
      assert.equal(git.status, 0, `git ${args.join(' ')}: ${git.error || ''} ${git.stderr}`);
    }
    put(bin, 'kogen-canon', `#!/bin/sh\ncase "$*" in\n  'rules ${repo} --phase doctor') printf '%s\\n' 'RULE-FIXTURE: fixture rule';;\n  'check ${repo}') printf '%s\\n' 'findings: 0';;\n  *) exit 2;;\nesac\n`, 0o700);
    const stub = (route) => `#!${process.execPath}\nrequire(${JSON.stringify(__filename)}).runtime(${JSON.stringify(route)});\n`;
    put(bin, 'agy', stub('antigravity'), 0o700);
    put(home, `.kogen/claude-code/${build.version}/claude`, stub('claude-code'), 0o700);
    for (const route of ['chatgpt', 'supergrok']) {
      put(home, `.kogen/credentials/${route}.json`, JSON.stringify({ client_id: route === 'chatgpt' ? 'oaiapp_fixture' : 'synthetic-client', referrer: 'kogen', scope: 'api:access', access_token: `fake-${route}`, refresh_token: 'fixture-only', expires_at: 4102444800 }), 0o600);
    }
    server = await listen(reply, log);
    const loopback = `http://127.0.0.1:${server.address().port}`;
    const env = { HOME: home, TMPDIR: tmp, PATH: `${bin}:/usr/bin:/bin`, KOGEN_PROVIDER_URL: loopback, KOGEN_AUTH_URL: loopback, KOGEN_CLAUDE_CODE_URL: loopback, FIXTURE_CONTACTS: log, FIXTURE_REPLY: reply, FIXTURE_VERSION: build.version };
    const args = destination === 'file' ? [repo, `--out=${out}`, 'chosen'] : [repo, 'chosen'];
    const exit = await invoke(build.bin, args, { env, cwd: dir, stdio: ['ignore', 'pipe', 'pipe'] });
    const contents = destination === 'file' ? (fs.existsSync(out) ? fs.readFileSync(out, 'utf8') : '') : exit.stdout;
    const contacts = fs.existsSync(log) ? fs.readFileSync(log, 'utf8').trim().split('\n').map(JSON.parse) : [];
    return { ...exit, contents, contacts, destination };
  } finally {
    if (server) { server.closeAllConnections(); await new Promise((resolve) => server.close(resolve)); }
    fs.rmSync(dir, { recursive: true, force: true });
  }
}

function routes(obs, spec) {
  const calls = obs.contacts.filter((c) => !c.preflight && !Object.hasOwn(c, 'hookDecision'));
  for (const c of obs.contacts) assert.equal(c.route, spec.route, `unexpected route or fixture failure: ${JSON.stringify(c)}`);
  const initial = calls.filter((c) => !c.prompt.includes('Goal not reached. Unmet items:'));
  assert.deepEqual(initial.map((c) => area(c.prompt)).sort(), [0, 1], `expected one initial request per review: ${JSON.stringify(obs.contacts)}\n${obs.contents}`);
  for (const c of calls) {
    assert.equal(c.model, spec.model);
    assert.equal(c.effort, spec.effort);
    if (!initial.includes(c)) {
      assert.match(c.prompt, /non-string violation|without a submission/);
      if (!['chatgpt', 'supergrok'].includes(spec.route)) continue;
    }
    const i = area(c.prompt);
    for (const marker of markers[i]) assert.ok(c.prompt.includes(marker), `missing ${marker} from ${labels[i]} request`);
    for (const marker of [...markers[1 - i], 'FEATURE-OUTSIDE', 'SOURCE-OUTSIDE', 'PRIVATE-FIXTURE']) assert.ok(!c.prompt.includes(marker), `unexpected ${marker} in ${labels[i]} request`);
    if (['chatgpt', 'supergrok'].includes(spec.route)) {
      assert.equal(c.method, 'POST');
    }
  }
  if (spec.route === 'claude-code') assert.deepEqual(obs.contacts.filter((c) => Object.hasOwn(c, 'hookDecision')).map((c) => c.hookDecision), calls.map(() => 'deny'), 'Doctor’s Claude Code hook denies the protected write in both sessions');
}

function report(obs, reply, cause) {
  const diagnostic = `exit=${obs.code}, signal=${obs.signal}\n${obs.contents}\n${obs.stderr}`;
  assert.equal(obs.signal, null, diagnostic);
  if (reply === 'failed') assert.ok(Number.isInteger(obs.code) && obs.code > 0, diagnostic);
  else assert.equal(obs.code, 0, diagnostic);
  if (obs.destination === 'file') assert.equal(obs.stdout, '', 'report sent to stdout despite --out');
  const parts = obs.contents.split(/^## /m);
  const check = parts.find((s) => s.startsWith('whole repository check\n'));
  assert.ok(check?.includes('Exit code: 0\n'), `whole-repo check did not pass: ${diagnostic}`);
  assert.ok(!obs.contents.includes('Canon check failed:'), diagnostic);
  for (const [i, heading] of labels.entries()) {
    const body = parts.find((s) => s.startsWith(heading + '\n'));
    assert.ok(body, `missing report section ${heading}: ${diagnostic}`);
    if (reply === 'failed') {
      const line = body.split('\n').find((s) => s.startsWith(failure));
      assert.ok(line, `missing failure in ${heading}: ${body}`);
      assert.match(line.slice(failure.length).trim(), new RegExp(cause, 'i'));
    } else {
      assert.ok(!body.includes(failure), diagnostic);
    }
    assert.equal(body.includes(clean[i]), reply === 'empty', body);
    assert.deepEqual(body.split('\n').filter((s) => s.startsWith('- ')), reply === 'findings' ? [`- ${findings[i]}`] : []);
  }
}

module.exports = { run, runtime, routes, report };

if (require.main === module) {
  const spec = { route: 'chatgpt', model: 'gpt-6.1-terra', effort: 'medium' };
  const base = { code: 0, signal: null, stdout: '', stderr: '', destination: 'file', contents: `## whole repository check\n\nExit code: 0\n\n## ${labels[0]}\n\n- ${findings[0]}\n\n## ${labels[1]}\n\n- ${findings[1]}\n`, contacts: markers.map((m) => ({ ...spec, prompt: m.join(' '), method: 'POST', endpoint: '/v1/responses' })) };
  const knownBad = process.argv[2] === 'bad';
  report(base, 'findings');
  routes(base, spec);
  const failed = { ...base, code: 1, contents: `## whole repository check\n\nExit code: 0\n\n## ${labels[0]}\n\n${failure} no submission\n\n## ${labels[1]}\n\n${failure} no submission\n` };
  if (knownBad) failed.contents += '\n' + clean[1] + '\n';
  try {
    report(failed, 'failed', 'no submission');
  } catch (err) {
    if (!knownBad || err.code !== 'ERR_ASSERTION') throw err;
    console.log('observer rejected a clean claim after incomplete review');
    process.exitCode = 7;
  }
  if (!knownBad) console.log('observer accepted complete and incomplete reports');
}
