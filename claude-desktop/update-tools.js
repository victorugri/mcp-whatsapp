'use strict';
// Refresh server/tools.json (the tools Claude can see) from the built server.
//   node claude-desktop/update-tools.js             refresh the current list
//   node claude-desktop/update-tools.js +edit_message -send_file   add / remove tools
const { spawn } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');

const FILE = path.join(__dirname, 'server/tools.json');
const EXE = process.env.WHATSAPP_CLAUDE_EXE || path.join(__dirname, 'server/whatsapp-mcp.exe');
const URL_BASE = 'http://127.0.0.1:47998';
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

(async () => {
  const names = new Set(JSON.parse(fs.readFileSync(FILE, 'utf8')).map((t) => t.name));
  for (const a of process.argv.slice(2)) {
    if (a[0] === '+') names.add(a.slice(1));
    else if (a[0] === '-') names.delete(a.slice(1));
    else throw new Error(`Use +tool or -tool, not ${a}`);
  }
  const store = fs.mkdtempSync(path.join(os.tmpdir(), 'wa-tools-'));
  let proc = null;
  let stopped;
  // Without internet the daemon exits soon after it starts listening, so launch it again.
  const launch = () => {
    const p = proc = spawn(EXE, ['-store', store, 'serve', '-addr', '127.0.0.1:47998'], { stdio: 'ignore' });
    stopped = new Promise((r) => p.on('close', r));
    p.on('error', () => {});
    stopped.then(() => { if (proc === p) proc = null; });
  };
  try {
    let all;
    for (const end = Date.now() + 20000; Date.now() < end && !all; await sleep(20)) {
      if (!proc) launch();
      const r = await fetch(`${URL_BASE}/mcp`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Accept: 'application/json, text/event-stream' },
        body: JSON.stringify({ jsonrpc: '2.0', id: 1, method: 'tools/list', params: {} }),
      }).catch(() => null);
      if (r) all = (await r.json()).result.tools;
    }
    if (!all) throw new Error(`No answer from ${EXE}`);
    const missing = [...names].filter((n) => !all.some((t) => t.name === n));
    if (missing.length) throw new Error(`The server has no tool named: ${missing.join(', ')}`);
    fs.writeFileSync(FILE, JSON.stringify(all.filter((t) => names.has(t.name)), null, 1) + '\n');
    console.log(`${names.size} of ${all.length} tools exposed`);
  } finally {
    if (proc) { proc.kill(); await stopped; }
    fs.rmSync(store, { recursive: true, force: true, maxRetries: 10, retryDelay: 300 });
  }
})().catch((e) => { console.error(e.message); process.exitCode = 1; });
