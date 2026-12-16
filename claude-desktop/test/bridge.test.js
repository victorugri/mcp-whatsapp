'use strict';
// node --test claude-desktop/test/bridge.test.js   (needs WHATSAPP_CLAUDE_EXE or server/whatsapp-mcp.exe)
// Uses a temporary store with no account, so nothing can reach a real chat.
const { test, after } = require('node:test');
const assert = require('node:assert');
const { spawn } = require('node:child_process');
const fs = require('node:fs');
const http = require('node:http');
const os = require('node:os');
const path = require('node:path');
const readline = require('node:readline');

const PORT = 47999;
const data = fs.mkdtempSync(path.join(os.tmpdir(), 'wa-bridge-'));
const env = { ...process.env, WHATSAPP_CLAUDE_PORT: String(PORT), WHATSAPP_CLAUDE_DATA: data };
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const up = () => new Promise((ok) => http.get(`http://127.0.0.1:${PORT}/healthz`, (r) => { r.resume(); ok(r.statusCode === 200); }).on('error', () => ok(false)));
async function until(want, ms = 25000) {
  for (const end = Date.now() + ms; Date.now() < end; await sleep(200)) if (await up() === want) return true;
  return false;
}
const open = [];
function client() {
  const p = spawn(process.execPath, [path.join(__dirname, '../server/index.js')], { env, stdio: ['pipe', 'pipe', 'ignore'] });
  const waiting = new Map();
  let n = 0;
  readline.createInterface({ input: p.stdout }).on('line', (l) => { const m = JSON.parse(l); waiting.get(m.id)(m); });
  const call = (method, params) => new Promise((r) => { const id = ++n; waiting.set(id, r); p.stdin.write(JSON.stringify({ jsonrpc: '2.0', id, method, params }) + '\n'); });
  const c = { call, tool: async (name, args = {}) => (await call('tools/call', { name, arguments: args })).result, close: () => new Promise((r) => { p.on('exit', r); p.stdin.end(); }) };
  open.push(c);
  return c;
}
after(() => fs.rmSync(data, { recursive: true, force: true, maxRetries: 10, retryDelay: 300 }));

test('handshake, tool filter and unpaired behaviour', async () => {
  const c = client();
  const init = (await c.call('initialize', { protocolVersion: '2025-06-18' })).result;
  assert.equal(init.protocolVersion, '2025-06-18');
  const names = (await c.call('tools/list')).result.tools.map((t) => t.name);
  assert.ok(names.includes('send_message') && names.includes('list_messages'));
  for (const bad of ['leave_group', 'block_contact', 'delete_message', 'pairing_status']) {
    assert.ok(!names.includes(bad));
    assert.ok((await c.tool(bad)).isError);
  }
  const status = JSON.parse((await c.tool('get_status')).content[0].text);
  assert.equal(status.paired, false);
  assert.match(status.hint, new RegExp(`:${PORT}/pair`));
  assert.match((await c.tool('send_message', { recipient: '5500000000000', message: 'x' })).content[0].text, /"Success": false/);
  await c.close();
  assert.ok(await until(false, 5000), 'daemon must stop with the bridge');
});

test('two bridges share one daemon and survive each other closing', async () => {
  const [a, b] = [client(), client()];
  const r = await Promise.all([a.tool('get_status'), b.tool('get_status')]);
  for (const x of r) assert.ok(!x.isError, JSON.stringify(x));
  await a.close();
  assert.ok(!(await b.tool('get_status')).isError);
  await b.close();
  assert.ok(await until(false, 5000));
});
