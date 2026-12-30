// Deploys the hub and lets computers in. Everything can be run again.
//
//   node scripts/hub.mjs deploy  staging|production
//   node scripts/hub.mjs enroll  staging|production <id> <state folder> [--ssh host] [--name "Shown name"]
//   node scripts/hub.mjs remove  staging|production <id>
//   node scripts/hub.mjs key     staging|production      copies the owner key to the clipboard
//
// What belongs to one installation (database id, address, owner key) is kept in
// ~/.ghost-hub, never in the repository.
import { spawnSync } from 'node:child_process';
import { createHash, randomBytes } from 'node:crypto';
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { homedir } from 'node:os';
import path from 'node:path';

const root = path.join(import.meta.dirname, '..');
const home = path.join(homedir(), '.ghost-hub');
const local = path.join(root, '.local');
const sha = (s) => createHash('sha256').update(s).digest('hex');
const die = (why) => {
  console.error(why);
  process.exit(1);
};

const [verb, env, ...rest] = process.argv.slice(2);
if (!['deploy', 'enroll', 'remove', 'key'].includes(verb) || !['staging', 'production'].includes(env))
  die('usage: hub.mjs deploy|enroll|remove|key staging|production ...');
const suffix = env === 'staging' ? '-staging' : '';
const worker = 'ghost-hub' + suffix;
const database = 'ghost_hub' + suffix.replace('-', '_');
const file = path.join(home, env + '.json');
const config = path.join(local, env + '.toml');
const saved = existsSync(file) ? JSON.parse(readFileSync(file, 'utf8')) : {};
const save = () => {
  mkdirSync(home, { recursive: true, mode: 0o700 });
  writeFileSync(file, JSON.stringify(saved, null, 2) + '\n', { mode: 0o600 });
};

function wrangler(args, { input, show = false, may = false } = {}) {
  const r = spawnSync(process.execPath, [path.join(root, 'node_modules/wrangler/bin/wrangler.js'), ...args], {
    cwd: root, encoding: 'utf8', input,
    stdio: show ? 'inherit' : [input === undefined ? 'ignore' : 'pipe', 'pipe', 'pipe'],
    env: { ...process.env, NO_COLOR: '1', WRANGLER_SEND_METRICS: 'false', WRANGLER_HIDE_BANNER: 'true' },
  });
  if (r.status !== 0 && !may) die(`wrangler ${args.slice(0, 3).join(' ')} failed.\n${r.stdout ?? ''}${r.stderr ?? ''}`);
  return r;
}
function signedIn() {
  const r = wrangler(['whoami', '--json'], { may: true });
  return r.status === 0 && !/"loggedIn":\s*false/.test(r.stdout) && !/not authenticated/i.test(r.stdout + r.stderr);
}
function render() {
  if (!saved.databaseId) die(`No ${env} hub here yet. Deploy it first.`);
  mkdirSync(local, { recursive: true });
  const text = readFileSync(path.join(root, 'wrangler.toml'), 'utf8')
    .replace('name = "ghost-hub"', `name = "${worker}"`)
    .replace('ENVIRONMENT = "local"', `ENVIRONMENT = "${env}"`)
    .replace('database_name = "ghost_hub"', `database_name = "${database}"`)
    .replace('00000000-0000-0000-0000-000000000000', saved.databaseId)
    .replace('main = "src/', 'main = "../src/')
    .replace('migrations_dir = "', 'migrations_dir = "../');
  writeFileSync(config, text);
}
const sql = (text) => wrangler(['d1', 'execute', database, '--remote', '--yes', '--config', config, '--command', text]);
const wait = (seconds) => new Promise((r) => setTimeout(r, seconds * 1000));
const quote = (s) => `'${s.replaceAll("'", "''")}'`;

if (verb !== 'key' && !signedIn()) {
  console.log('Cloudflare needs you once: choose Allow in the browser window that opens.');
  wrangler(['login'], { show: true });
}

if (verb === 'deploy') {
  if (!saved.databaseId) {
    const find = () => JSON.parse(wrangler(['d1', 'list', '--json']).stdout).find((d) => d.name === database)?.uuid;
    saved.databaseId = find();
    if (!saved.databaseId) {
      console.log('Creating the database ' + database);
      wrangler(['d1', 'create', database, '--no-update-config'], { may: true });
      saved.databaseId = find() ?? die('The database was not created.');
    }
    save();
  }
  render();
  console.log('Database changes');
  wrangler(['d1', 'migrations', 'apply', database, '--remote', '--config', config], { input: 'y\n' });
  console.log('Publishing ' + worker);
  const out = wrangler(['deploy', '--config', config]).stdout;
  saved.url = /https:\/\/[a-z0-9.-]+\.workers\.dev/.exec(out)?.[0] ?? saved.url ?? die('Published, but no address was printed:\n' + out);
  save();
  if (!saved.ownerKey || !saved.keySet) {
    saved.ownerKey ??= randomBytes(24).toString('base64url');
    save();
    wrangler(['secret', 'put', 'OWNER_KEY_HASH', '--config', config], { input: sha(saved.ownerKey) });
    saved.keySet = true;
    save();
  }
  // A new address answers from some of Cloudflare's machines before others, so one
  // good answer proves little.
  let health, steady = 0;
  for (let i = 0; i < 60 && steady < 5; i++) {
    if (i) await wait(2);
    health = await fetch(saved.url + '/health').then((r) => r.json()).catch(() => undefined);
    steady = health?.status === 'ok' ? steady + 1 : 0;
  }
  if (health?.status !== 'ok' || health.environment !== env) die('Published, but it does not answer at ' + saved.url);
  if (env === 'staging') await rehearse();
  console.log(`\n${env} is up, ${health.machines} computer(s).\nFor ChatGPT: ${saved.url}/mcp\nOwner key: node hub/scripts/hub.mjs key ${env}`);
}

if (verb === 'enroll') {
  const flag = (name) => (rest.includes(name) ? rest.splice(rest.indexOf(name), 2)[1] : undefined);
  const ssh = flag('--ssh'), name = flag('--name'), [id, folder] = rest;
  if (!/^[a-z0-9][a-z0-9-]{0,39}$/.test(id ?? '') || !folder) die('Give an id of small letters, digits and dashes, and the state folder.');
  if (ssh && (!/^[A-Za-z0-9][A-Za-z0-9._@-]*$/.test(ssh) || !/^[A-Za-z0-9._/~-]+$/.test(folder))) die('That host or folder has characters this script will not pass on.');
  render();
  const key = randomBytes(32).toString('base64url');
  const text = JSON.stringify({ url: saved.url, machine: id, key }, null, 2) + '\n';
  // The hub learns the new key first. If the file can't be written, run this again.
  sql(`INSERT INTO machines(id,name,key_hash,created_at) VALUES(${quote(id)},${quote(name ?? id)},'${sha(key)}','${new Date().toISOString()}') ON CONFLICT(id) DO UPDATE SET name=excluded.name,key_hash=excluded.key_hash`);
  if (ssh) {
    const r = spawnSync('ssh', ['-o', 'BatchMode=yes', ssh, `umask 077 && cat > ${folder}/hub.json.new && mv ${folder}/hub.json.new ${folder}/hub.json`], { input: text, encoding: 'utf8' });
    if (r.status !== 0) die('Could not write hub.json there: ' + r.stderr);
  } else writeFileSync(path.join(folder, 'hub.json'), text, { mode: 0o600 });
  console.log(`${id} reports to ${env}.`);
}

if (verb === 'remove') {
  if (!/^[a-z0-9-]{1,40}$/.test(rest[0] ?? '')) die('Which computer?');
  render();
  sql(`DELETE FROM machines WHERE id=${quote(rest[0])}`);
  console.log(`${rest[0]} and its cases are gone from ${env}. Delete hub.json there too.`);
}

if (verb === 'key') {
  if (!saved.ownerKey) die(`No ${env} hub here yet.`);
  const [tool, ...args] = { win32: ['clip'], darwin: ['pbcopy'] }[process.platform] ?? ['xclip', '-selection', 'clipboard'];
  const r = spawnSync(tool, args, { input: saved.ownerKey });
  console.log(r.status === 0 ? 'The owner key is on the clipboard. Paste it when the hub asks.' : 'No clipboard here. The key is in ' + file);
}

// Two invented computers, so an agent can be tried before anything real is sent.
async function rehearse() {
  const at = (h) => new Date(Date.now() - h * 3600e3).toISOString().replace(/\.\d+Z$/, 'Z');
  const c = (number, over) => ({ number, severity: 'warning', status: 'open', waiting_on: 'agent', opened_by: 'go', next_step: '', opened_at: at(30), updated_at: at(2), snooze_until: '', reason: '', ...over });
  const fact = (topic, what, value, known = true) => ({ topic, what, value, known, at: at(2) });
  const service = (name, kind, state, ...ports) => ({ name, kind, state, ports, at: at(2) });
  for (const [id, name, about, cases, letters, facts, services] of [
    ['teapot', 'Teapot (invented)', 'an invented laptop', [
      c(1, { key: 'disk/disk.low', title: 'Q: has 4 GB free', summary: 'Q: has 4 GB free of 460 GB. It lost 41 GB in nine hours.', evidence: ['disk: Q: 4 GB free', 'disk_usage: the page file is 49 GB', 'memory: commit 80 of 82 GB; terminal.exe holds 48 GB'], fixed_when: 'Q: has 20 GB free again.' }),
      c(2, { key: 'memory/memory.pressure', severity: 'critical', title: 'Memory commit is at 98% of its limit', summary: 'Programs may fail to start.', evidence: ['memory: terminal.exe 48 GB, browser.exe 1 GB'], fixed_when: 'Commit falls below the warning line.' }),
    ], ['The violet dried out while the laptop was off. I watered it first today.'],
    [fact('use', 'awake', 'the ghost ran on 14 of the last 14 days. While the computer is on, it runs every 6 hours'), fact('health', 'disk space', 'Q: 4 of 460 GB free'), fact('health', 'battery', 'a full charge holds 71% of what it did when new'), fact('backup', 'backup drive', `protects the ghost's own files. Last verified ${at(400)}. The drive is not connected`)],
    [service('photo-library', 'container', 'running, healthy', '2283 this computer only'), service('Printer Helper', 'service', 'set to start, not running')]],
    ['birdbath', 'Birdbath (invented)', 'an invented server with no screen', [
      c(1, { key: 'identity_backup/backup.stale', title: 'No backup has been checked for 15 days', opened_by: 'caretaker', summary: 'The backup drive is not connected.', evidence: ['identity_backup: connected=false'], fixed_when: 'A backup is verified.' }),
    ], [],
    [fact('use', 'awake', 'the ghost ran on 5 of the last 14 days. While the computer is on, it runs every 6 hours'), fact('health', 'drive health', 'no drive here reports its health', false)],
    [service('old-wiki', 'container', 'exited'), service('sshd', 'service', 'running')]],
  ]) {
    const key = randomBytes(32).toString('base64url');
    sql(`INSERT INTO machines(id,name,key_hash,created_at) VALUES(${quote(id)},${quote(name)},'${sha(key)}','${at(0)}') ON CONFLICT(id) DO UPDATE SET key_hash=excluded.key_hash`);
    const send = () => fetch(saved.url + '/v1/sync', { method: 'POST', headers: { Authorization: 'Bearer ' + key }, body: JSON.stringify({ version: 'rehearsal', about, profile: { at: at(0), os: 'an invented system', facts, services, idle_services: 4 }, cases, comments: [], taken: [], letters: letters.map((body, i) => ({ id: `rehearsal-${id}-${i}`, body, at: at(1) })) }) });
    let r = await send();
    for (let i = 0; i < 10 && r.status === 404; i++) {
      await wait(3);
      r = await send();
    }
    if (!r.ok) die(`The rehearsal was refused: ${r.status} ${(await r.text()).slice(0, 200)}`);
  }
}
