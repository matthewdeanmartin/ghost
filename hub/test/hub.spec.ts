import { applyD1Migrations, type D1Migration } from 'cloudflare:test';
import { env as raw } from 'cloudflare:workers';
import { beforeAll, expect, it } from 'vitest';
import worker from '../src/index';
import { b64url, type Env, hash, sha256 } from '../src/util';

const env = raw as unknown as Env & { MIGRATIONS: D1Migration[] };
const HUB = 'https://hub.example', OWNER = 'the-owner-key', ATTIC = 'a'.repeat(43), SHED = 'b'.repeat(43);
const call = (path: string, init?: RequestInit) => worker.fetch(new Request(HUB + path, init), { ...env, OWNER_KEY_HASH: ownerHash });
let ownerHash = '', access = '';

const at = '2031-02-03T04:05:06Z';
const one = (over = {}) => ({ number: 1, key: 'disk/disk.low', title: 'Q: is low', severity: 'warning', status: 'open', waiting_on: 'agent', opened_by: 'go',
  summary: 'Q: has 5 GB free.', evidence: ['disk: 5 GB'], next_step: '', fixed_when: 'the rule stops applying', opened_at: at, updated_at: at, snooze_until: '', reason: '', ...over });
const sync = async (key: string, over = {}) =>
  call('/v1/sync', { method: 'POST', headers: { Authorization: 'Bearer ' + key }, body: JSON.stringify({ version: 'v', about: 'a test', cases: [], comments: [], letters: [], taken: [], ...over }) });
const rpc = async (method: string, params = {}, token = access) =>
  call('/mcp', { method: 'POST', headers: { Authorization: 'Bearer ' + token, 'Content-Type': 'application/json', Accept: 'application/json, text/event-stream' }, body: JSON.stringify({ jsonrpc: '2.0', id: 1, method, params }) });
const tool = async (name: string, args = {}) => ((await (await rpc('tools/call', { name, arguments: args })).json()) as any).result;

const verifier = 'v'.repeat(50), redirect = 'https://chatgpt.com/connector_platform_oauth_redirect', client = 'https://chatgpt.com/oauth/client.json';
const link = async (over = {}) => '/oauth/authorize?' + new URLSearchParams({ client_id: client, redirect_uri: redirect, response_type: 'code', code_challenge_method: 'S256',
  code_challenge: b64url(await sha256(verifier)), resource: HUB + '/mcp', state: 's', ...over });
const allow = async (key = OWNER, origin = HUB) => call(await link(), { method: 'POST', headers: { Origin: origin, 'Content-Type': 'application/x-www-form-urlencoded' }, body: new URLSearchParams({ owner_key: key }), redirect: 'manual' });
const trade = async (fields: Record<string, string>) => call('/oauth/token', { method: 'POST', body: new URLSearchParams({ client_id: client, resource: HUB + '/mcp', ...fields }) });

beforeAll(async () => {
  await applyD1Migrations(env.DB, env.MIGRATIONS);
  ownerHash = await hash(OWNER);
  for (const [id, key] of [['attic', ATTIC], ['shed', SHED]]) await env.DB.prepare('INSERT INTO machines(id,name,key_hash,created_at) VALUES(?,?,?,?)').bind(id, id, await hash(key!), at).run();
  const code = new URL((await allow()).headers.get('Location')!).searchParams.get('code')!;
  access = ((await (await trade({ grant_type: 'authorization_code', code, code_verifier: verifier, redirect_uri: redirect })).json()) as any).access_token;
});

it('discovers and calls Ghost tools without a legacy handshake', async () => {
  const version = '2026-07-28';
  const _meta = {
    'io.modelcontextprotocol/protocolVersion': version,
    'io.modelcontextprotocol/clientInfo': { name: 'probe', version: '1' },
    'io.modelcontextprotocol/clientCapabilities': {},
  };
  const rpc = async (method: string, name?: string) => {
    const headers = {
      Accept: 'application/json, text/event-stream',
      'Content-Type': 'application/json',
      'MCP-Protocol-Version': version,
      'Mcp-Method': method,
      ...(name && { 'Mcp-Name': name }),
      Authorization: 'Bearer ' + access,
    };
    const data = { jsonrpc: '2.0', id: 1, method, params: { _meta, ...(name && { name, arguments: {} }) } };
    const res = await call('/mcp', { method: 'POST', headers, body: JSON.stringify(data) });
    expect(res.status).toBe(200);
    return res.json();
  };
  expect(await rpc('server/discover')).toMatchObject({ result: { supportedVersions: [version] } });
  expect(await rpc('tools/list')).toMatchObject({
    result: { tools: expect.arrayContaining([expect.objectContaining({ name: 'server_info' })]) },
  });
  expect(await rpc('tools/call', 'server_info')).toMatchObject({ result: { structuredContent: { hub: 'ghost-hub' } } });
});

it('sends a stranger to sign in', async () => {
  const no = await rpc('tools/list', {}, 'x'.repeat(43));
  expect(no.status).toBe(401);
  const where = /resource_metadata="([^"]+)"/.exec(no.headers.get('WWW-Authenticate')!)![1]!;
  expect(await (await call(new URL(where).pathname)).json()).toMatchObject({ resource: HUB + '/mcp', authorization_servers: [HUB] });
  expect((await rpc('tools/list', {}, ATTIC)).status).toBe(401); // a machine's key is not the agent's
  expect((await sync(access)).status).toBe(401); // nor the other way round
});

it('lets in only ChatGPT, and only with the owner key', async () => {
  for (const bad of [{ redirect_uri: 'https://chatgpt.com.evil.example/connector_platform_oauth_redirect' }, { redirect_uri: 'https://evil.example/' }, { client_id: 'https://evil.example/client.json' }, { resource: 'https://other.example/mcp' }, { code_challenge_method: 'plain' }])
    expect((await call(await link(bad))).status, JSON.stringify(bad)).toBe(400);
  const shown = await call(await link());
  expect([shown.status, shown.headers.get('Referrer-Policy')]).toEqual([200, 'same-origin']); // no-referrer blanks the Origin checked below
  expect((await allow('wrong')).status).toBe(403);
  expect((await allow(OWNER, 'https://evil.example')).status).toBe(403);
  const unset = await worker.fetch(new Request(HUB + (await link()), { method: 'POST', headers: { Origin: HUB }, body: new URLSearchParams({ owner_key: '' }) }), env);
  expect(unset.status).toBe(403); // no key has been set
  const back = new URL((await allow()).headers.get('Location')!);
  expect(back.origin + back.pathname).toBe(redirect);
  expect([back.searchParams.get('iss'), back.searchParams.get('state')]).toEqual([HUB, 's']);
  const code = back.searchParams.get('code')!, good = { grant_type: 'authorization_code', code, code_verifier: verifier, redirect_uri: redirect };
  expect((await trade({ ...good, code_verifier: 'w'.repeat(50) })).status).toBe(400);
  const first = (await (await trade(good)).json()) as any;
  expect((await trade(good)).status).toBe(400); // a code works once
  const again = { grant_type: 'refresh_token', refresh_token: first.refresh_token };
  expect((await trade(again)).status).toBe(200);
  expect((await trade(again)).status).toBe(400); // and so does a refresh token
  expect((await rpc('tools/list', {}, first.access_token)).status).toBe(401);
});

it('keeps every computer apart', async () => {
  expect((await sync(ATTIC, { cases: [one()] })).status).toBe(200);
  expect((await sync(SHED, { cases: [one({ title: 'the shed', severity: 'critical' })] })).status).toBe(200);
  expect(((await (await sync(SHED)).json()) as any).agent_seen).toBe('');
  const { cases } = (await tool('cases')).structuredContent;
  expect(cases.map((c: any) => c.id)).toEqual(['shed#1', 'attic#1']);
  expect(((await (await sync(SHED)).json()) as any).agent_seen).not.toBe('');
  expect((await tool('cases', { machine: 'attic' })).structuredContent.cases).toHaveLength(1);
  expect((await tool('machines')).structuredContent.machines.map((m: any) => [m.id, m.open_cases, m.waiting_on_you])).toEqual([['attic', 1, 1], ['shed', 1, 1]]);
});

it('carries an answer to the computer once it says it has it', async () => {
  const say = { id: 'attic#1', text: 'Close the runaway terminal.', then: 'machine', request: 'request-0001' };
  expect((await tool('answer', say)).structuredContent).toMatchObject({ saved: true, waiting_on: 'machine' });
  expect((await tool('answer', say)).structuredContent).toMatchObject({ repeated: true });
  expect((await tool('answer', { ...say, text: 'other' })).isError).toBe(true);
  // The computer has not heard yet, so what it sends does not undo the answer.
  const heard = (await (await sync(ATTIC, { cases: [one({ summary: '4 GB now' })] })).json()) as any;
  expect(heard.answers).toMatchObject([{ id: 'request-0001', number: 1, waiting_on: 'machine', status: 'open' }]);
  expect((await tool('case', { id: 'attic#1' })).structuredContent).toMatchObject({ waiting_on: 'machine', summary: '4 GB now', rule: 'disk/disk.low', evidence: ['disk: 5 GB'] });
  expect(((await (await sync(SHED)).json()) as any).answers).toEqual([]);
  // Taking it hands the case back to the computer's own account of it.
  const line = { id: 'comment-0001', number: 1, author: 'go', body: 'Q: has room again.', at };
  const after = (await (await sync(ATTIC, { taken: ['request-0001'], cases: [one({ status: 'fixed' })], comments: [line] })).json()) as any;
  expect(after.answers).toEqual([]);
  await sync(ATTIC, { comments: [line] });
  const c = (await tool('case', { id: 'attic#1' })).structuredContent;
  expect(c.status).toBe('fixed');
  expect(c.comments.map((m: any) => m.author).sort()).toEqual(['agent', 'go']);
  expect((await tool('answer', { ...say, request: 'request-0002' })).isError).toBe(true);
});

it('snoozes to a date ahead and closes with a reason', async () => {
  expect((await tool('answer', { id: 'shed#1', text: 'Later.', then: 'snooze', until: '2020-01-01', request: 'request-0003' })).isError).toBe(true);
  expect((await tool('answer', { id: 'shed#1', text: 'Later.', then: 'snooze', until: '2099-01-01', request: 'request-0004' })).structuredContent.status).toBe('snoozed');
  expect((await tool('cases', { machine: 'shed' })).structuredContent.cases).toEqual([]);
  await env.DB.prepare(`UPDATE cases SET snooze_until='2020-01-01T00:00:00.000Z' WHERE machine='shed'`).run();
  expect((await tool('cases', { machine: 'shed' })).structuredContent.cases).toHaveLength(1);
  await tool('answer', { id: 'shed#1', text: 'Not worth it.', then: 'close', request: 'request-0005' });
  expect((await tool('case', { id: 'shed#1' })).structuredContent).toMatchObject({ status: 'closed', reason: 'Not worth it.' });
});

it('tells what a computer measured apart from what the person said', async () => {
  const before = (await tool('machine', { id: 'shed' })).structuredContent;
  expect([before.measured, before.person_says]).toEqual([null, {}]); // an older ghost sends no profile
  const fact = { topic: 'health', what: 'disk space', value: 'Q: 5 of 100 GB free', known: true, at };
  const profile = { at, os: 'TestOS', idle_services: 3, services: [{ name: 'photos', kind: 'container', state: 'running', ports: ['443 network'], at }],
    facts: [fact, { ...fact, topic: 'backup', what: 'backups', value: 'none seen', known: false }] };
  expect((await sync(SHED, { profile })).status).toBe(200);
  await sync(SHED); // a call without one keeps the last
  const say = { id: 'shed', purpose: 'Idle, for experiments', awake: 'weekends' };
  await tool('describe_machine', say);
  await tool('describe_machine', { id: 'shed', awake: '', services: 'photos matter' });
  const m = (await tool('machine', { id: 'shed' })).structuredContent;
  expect(m.person_says).toMatchObject({ purpose: { text: say.purpose }, services: { text: 'photos matter' } });
  expect(m.person_says.awake).toBeUndefined();
  expect(m.measured).toMatchObject({ os: 'TestOS', use: [], health: [{ what: 'disk space', at }], backup: [{ known: false }], services: [{ at, list: [{ name: 'photos', kind: 'container', state: 'running', ports: ['443 network'] }] }] });
  expect(m.measured.health[0].known).toBeUndefined();
  expect((await tool('machines')).structuredContent.machines.map((x: any) => x.purpose)).toEqual([null, say.purpose]);
  expect((await tool('machine', { id: 'attic' })).structuredContent.person_says).toEqual({});
  for (const [name, args] of [['machine', { id: 'cellar' }], ['describe_machine', { id: 'cellar', purpose: 'x' }], ['describe_machine', { id: 'shed' }]] as const)
    expect((await tool(name, args)).isError, name).toBe(true);
  expect((await sync(SHED, { profile: { ...profile, os: 7 } })).status).toBe(400);
});

it('keeps letters out of the cases', async () => {
  await sync(ATTIC, { letters: [{ id: 'letter-0001', body: 'The poppy opened.', at }] });
  await tool('write_letter', { machine: 'attic', text: 'What colour?', request: 'letter-0002' });
  expect((await tool('letters')).structuredContent.letters.map((l: any) => l.from).sort()).toEqual(['ghost', 'you']);
  expect(((await (await sync(ATTIC)).json()) as any).letters).toMatchObject([{ id: 'letter-0002', body: 'What colour?' }]);
  expect(((await (await sync(ATTIC, { taken: ['letter-0002'] })).json()) as any).letters).toEqual([]);
  expect((await tool('write_letter', { machine: 'cellar', text: 'Hi', request: 'letter-0003' })).isError).toBe(true);
});

it('refuses what it cannot read without repeating it', async () => {
  const no = await sync(ATTIC, { cases: [one({ status: 'SECRETWORD' })] });
  expect([no.status, await no.json()]).toEqual([400, { error: 'invalid', at: 'cases.0.status' }]);
  expect((await sync(ATTIC, { comments: [{ id: 'comment-0009', number: 1, author: 'agent', body: 'x', at }] })).status).toBe(400); // only the agent signs as the agent
  expect((await sync(ATTIC, { about: 'x'.repeat(1_600_000) })).status).toBe(413);
});
