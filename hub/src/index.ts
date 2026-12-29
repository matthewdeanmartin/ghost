import { mcp } from './mcp';
import { oauth } from './oauth';
import { sync } from './sync';
import { type Env, json } from './util';

export default {
  async fetch(request: Request, env: Env): Promise<Response> {
    const { pathname } = new URL(request.url);
    try {
      if (pathname === '/health') {
        const row = await env.DB.prepare('SELECT count(*) AS n FROM machines').first<{ n: number }>();
        return json({ status: 'ok', environment: env.ENVIRONMENT, machines: row?.n });
      }
      if (pathname === '/v1/sync') return await sync(request, env);
      if (pathname === '/mcp') return await mcp(request, env);
      return (await oauth(request, env)) ?? json({ error: 'not_found' }, 404);
    } catch (error) {
      // The message can quote a row, so only its kind is logged.
      console.error('failed', pathname, error instanceof Error ? error.name : 'unknown');
      return json({ error: 'internal' }, 500);
    }
  },
} satisfies ExportedHandler<Env>;
