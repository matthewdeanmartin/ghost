// Sign-in for the agent. ChatGPT names itself with a URL it controls (a Client ID
// Metadata Document), so there is no client to register and no callback to copy.
// Only its own addresses are accepted. The owner proves it is them with a key.
import { b64url, type Env, hash, json, read, sha256, token } from './util';

const HOUR = 3600;
const REFRESH = 90 * 24 * HOUR;
const now = () => Math.floor(Date.now() / 1000);

const clientOK = (v: string) => /^https:\/\/chatgpt\.com\/oauth\/(?:[A-Za-z0-9_-]{1,100}\/)?client\.json$/.test(v);
const redirectOK = (v: string) =>
  /^https:\/\/chatgpt\.com\/(?:connector_platform_oauth_redirect|connector\/oauth\/[A-Za-z0-9_-]{1,100})$/.test(v);

export const resourceOf = (request: Request) => new URL(request.url).origin + '/mcp';

const page = (body: string, status = 200) =>
  new Response(
    `<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>Ghost hub</title>
<style>:root{color-scheme:light dark}body{font:1.05rem/1.5 system-ui;max-width:30rem;margin:12vh auto;padding:0 1rem}input,button{font:inherit;padding:.6rem;width:100%;box-sizing:border-box;margin-top:.6rem}[role=alert]{color:light-dark(#a00,#f99)}</style>${body}</html>`,
    {
      status,
      headers: {
        'Content-Type': 'text/html; charset=utf-8',
        'Cache-Control': 'no-store',
        // Not no-referrer: a browser then posts the form with "Origin: null".
        'Referrer-Policy': 'same-origin',
        'X-Content-Type-Options': 'nosniff',
        'Content-Security-Policy':
          "default-src 'none'; style-src 'unsafe-inline'; form-action 'self' https://chatgpt.com; frame-ancestors 'none'; base-uri 'none'",
      },
    },
  );

function valid(p: URLSearchParams, resource: string): boolean {
  return (
    clientOK(p.get('client_id') ?? '') &&
    redirectOK(p.get('redirect_uri') ?? '') &&
    p.get('response_type') === 'code' &&
    p.get('code_challenge_method') === 'S256' &&
    /^[A-Za-z0-9_-]{43}$/.test(p.get('code_challenge') ?? '') &&
    p.get('resource') === resource &&
    [...p.keys()].every((k) => p.getAll(k).length === 1)
  );
}

const form = (problem = '') => page(`<h1>Let ChatGPT into the ghost hub?</h1>
<p>It will be able to read every machine's cases and pen pal letters, and to answer them. Nothing it writes is run.</p>
${problem && `<p role="alert">${problem}</p>`}
<form method="post"><label>Owner key<input type="password" name="owner_key" autocomplete="current-password" required autofocus></label><button>Allow</button></form>`, problem ? 403 : 200);

async function authorize(request: Request, env: Env): Promise<Response> {
  const url = new URL(request.url);
  const p = url.searchParams;
  if (!valid(p, resourceOf(request))) return page('<h1>That link is not from ChatGPT</h1><p>Start again from the plugin’s page in ChatGPT.</p>', 400);
  if (request.method === 'GET') return form();
  if (request.headers.get('Origin') !== url.origin) return json({ error: 'bad_origin' }, 403);
  const key = new URLSearchParams((await read(request, 2048)) ?? '').get('owner_key')?.trim() ?? '';
  // Hashes are compared, so the time taken says nothing useful about the key.
  if (!/^[0-9a-f]{64}$/.test(env.OWNER_KEY_HASH ?? '') || (await hash(key)) !== env.OWNER_KEY_HASH) return form('That is not the owner key.');
  const code = token();
  await env.DB.batch([
    env.DB.prepare('DELETE FROM grants WHERE expires_at<=?').bind(now()),
    env.DB.prepare('INSERT INTO grants(id,client,redirect_uri,resource,code_hash,challenge,expires_at,created_at) VALUES(?,?,?,?,?,?,?,?)').bind(
      token(), p.get('client_id'), p.get('redirect_uri'), p.get('resource'), await hash(code), p.get('code_challenge'), now() + 300, now(),
    ),
  ]);
  const back = new URL(p.get('redirect_uri')!);
  back.searchParams.set('code', code);
  back.searchParams.set('iss', url.origin);
  if (p.has('state')) back.searchParams.set('state', p.get('state')!);
  return new Response(null, { status: 303, headers: { Location: back.href, 'Cache-Control': 'no-store', 'Referrer-Policy': 'no-referrer' } });
}

async function exchange(request: Request, env: Env): Promise<Response> {
  const p = new URLSearchParams((await read(request, 8192)) ?? '');
  if (p.get('resource') !== resourceOf(request)) return json({ error: 'invalid_target' }, 400);
  const access = token(), refresh = token();
  const set = [await hash(access), now() + HOUR, await hash(refresh), now() + REFRESH, p.get('client_id') ?? '', p.get('resource'), now()];
  const sql = 'UPDATE grants SET code_hash=NULL,access_hash=?,access_until=?,refresh_hash=?,expires_at=? WHERE client=? AND resource=? AND expires_at>? AND ';
  let done: D1Result;
  switch (p.get('grant_type')) {
    case 'authorization_code': {
      const verifier = p.get('code_verifier') ?? '';
      if (!/^[A-Za-z0-9._~-]{43,128}$/.test(verifier)) return json({ error: 'invalid_grant' }, 400);
      done = await env.DB.prepare(sql + 'code_hash=? AND redirect_uri=? AND challenge=?')
        .bind(...set, await hash(p.get('code') ?? ''), p.get('redirect_uri') ?? '', b64url(await sha256(verifier))).run();
      break;
    }
    case 'refresh_token':
      done = await env.DB.prepare(sql + 'refresh_hash=?').bind(...set, await hash(p.get('refresh_token') ?? '')).run();
      break;
    default:
      return json({ error: 'unsupported_grant_type' }, 400);
  }
  if (!done.meta.changes) return json({ error: 'invalid_grant' }, 400);
  return json({ access_token: access, refresh_token: refresh, token_type: 'Bearer', expires_in: HOUR });
}

export async function oauth(request: Request, env: Env): Promise<Response | null> {
  const { origin, pathname } = new URL(request.url);
  const get = request.method === 'GET', post = request.method === 'POST';
  if (get && (pathname === '/.well-known/oauth-protected-resource' || pathname === '/.well-known/oauth-protected-resource/mcp'))
    return json({ resource: origin + '/mcp', authorization_servers: [origin], bearer_methods_supported: ['header'] });
  if (get && pathname === '/.well-known/oauth-authorization-server')
    return json({
      issuer: origin,
      authorization_endpoint: origin + '/oauth/authorize',
      token_endpoint: origin + '/oauth/token',
      response_types_supported: ['code'],
      grant_types_supported: ['authorization_code', 'refresh_token'],
      code_challenge_methods_supported: ['S256'],
      token_endpoint_auth_methods_supported: ['none'],
      client_id_metadata_document_supported: true,
      authorization_response_iss_parameter_supported: true,
    });
  if ((get || post) && pathname === '/oauth/authorize') return authorize(request, env);
  if (post && pathname === '/oauth/token') return exchange(request, env);
  return null;
}
