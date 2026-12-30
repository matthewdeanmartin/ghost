// One call a ghost makes. It sends what changed at its end and takes away what the
// agent said. Calls can be repeated: a line is kept once, and an answer is handed
// out again until the machine says it has it.
import { z } from 'zod';
import { bearer, type Env, hash, json, read } from './util';

const text = (n: number) => z.string().max(n);
const id = z.string().regex(/^[A-Za-z0-9_-]{8,80}$/);
const stamp = z.iso.datetime();
export const Status = z.enum(['open', 'snoozed', 'fixed', 'closed']);
export const Waiting = z.enum(['agent', 'person', 'machine']);
const Profile = z.object({
  at: stamp, os: text(200), idle_services: z.int().min(0),
  facts: z.array(z.object({ topic: z.enum(['use', 'health', 'backup']), what: text(100), value: text(1000), known: z.boolean(), at: text(40) })).max(40),
  services: z.array(z.object({ name: text(200), kind: text(40), state: text(100), ports: z.array(text(40)).max(20), at: text(40) })).max(100),
});
export type Profile = z.infer<typeof Profile>;
const Body = z.object({
  version: text(80), about: text(200),
  profile: Profile.optional(), // ghosts from before December 30, 2026 do not send one
  cases: z.array(z.object({
    number: z.int().positive(), key: text(200), title: text(300), severity: z.enum(['info', 'warning', 'critical']),
    status: Status, waiting_on: Waiting, opened_by: text(40), summary: text(4000), evidence: z.array(text(4000)).max(20),
    next_step: text(1000), fixed_when: text(500), opened_at: stamp, updated_at: stamp, snooze_until: text(40), reason: text(1000),
  })).max(200),
  comments: z.array(z.object({ id, number: z.int().positive(), author: text(40).refine((a) => a !== 'agent'), body: text(4000), at: stamp })).max(200),
  letters: z.array(z.object({ id, body: text(4000), at: stamp })).max(50),
  taken: z.array(id).max(400),
});

export async function sync(request: Request, env: Env): Promise<Response> {
  if (request.method !== 'POST') return json({ error: 'method' }, 405, { Allow: 'POST' });
  const key = bearer(request);
  const machine = key && (await env.DB.prepare('SELECT id FROM machines WHERE key_hash=?').bind(await hash(key)).first<string>('id'));
  if (!machine) return json({ error: 'unknown_machine' }, 401);
  const raw = await read(request, 1_500_000);
  if (raw === null) return json({ error: 'too_large' }, 413);
  let body: z.infer<typeof Body>;
  try {
    body = Body.parse(JSON.parse(raw));
  } catch (error) {
    // Where the fault is, never what was sent.
    return json({ error: 'invalid', at: error instanceof z.ZodError ? error.issues[0]?.path.join('.') : 'body' }, 400);
  }
  const at = new Date().toISOString();
  // An answer the machine has not taken yet outranks the status it sends.
  const waiting = `EXISTS (SELECT 1 FROM comments c WHERE c.machine=cases.machine AND c.number=cases.number AND c.author='agent' AND c.taken_at IS NULL AND c.waiting_on<>'')`;
  const keep = (column: string) => `${column}=CASE WHEN ${waiting} THEN cases.${column} ELSE excluded.${column} END`;
  const taken = JSON.stringify(body.taken);
  await env.DB.batch([
    env.DB.prepare('UPDATE machines SET last_seen=?,version=?,about=?,profile=coalesce(?,profile) WHERE id=?').bind(at, body.version, body.about, body.profile ? JSON.stringify(body.profile) : null, machine),
    env.DB.prepare(`UPDATE comments SET taken_at=? WHERE machine=? AND author='agent' AND taken_at IS NULL AND id IN (SELECT value FROM json_each(?))`).bind(at, machine, taken),
    env.DB.prepare(`UPDATE letters SET taken_at=? WHERE machine=? AND author='agent' AND taken_at IS NULL AND id IN (SELECT value FROM json_each(?))`).bind(at, machine, taken),
    env.DB.prepare(`INSERT INTO cases(machine,number,key,title,severity,status,waiting_on,opened_by,summary,evidence,next_step,fixed_when,opened_at,updated_at,snooze_until,reason)
 SELECT ?1,value->>'number',value->>'key',value->>'title',value->>'severity',value->>'status',value->>'waiting_on',value->>'opened_by',value->>'summary',value->'evidence',
 value->>'next_step',value->>'fixed_when',value->>'opened_at',value->>'updated_at',value->>'snooze_until',value->>'reason' FROM json_each(?2) WHERE true
 ON CONFLICT(machine,number) DO UPDATE SET key=excluded.key,title=excluded.title,severity=excluded.severity,opened_by=excluded.opened_by,summary=excluded.summary,evidence=excluded.evidence,
 next_step=excluded.next_step,fixed_when=excluded.fixed_when,updated_at=excluded.updated_at,${['status', 'waiting_on', 'snooze_until', 'reason'].map(keep).join(',')}`).bind(machine, JSON.stringify(body.cases)),
    env.DB.prepare(`INSERT OR IGNORE INTO comments(machine,id,number,author,body,at) SELECT ?1,value->>'id',value->>'number',value->>'author',value->>'body',value->>'at' FROM json_each(?2)`).bind(machine, JSON.stringify(body.comments)),
    env.DB.prepare(`INSERT OR IGNORE INTO letters(machine,id,author,body,at) SELECT ?1,value->>'id','ghost',value->>'body',value->>'at' FROM json_each(?2)`).bind(machine, JSON.stringify(body.letters)),
  ]);
  const [answers, letters, agent] = await env.DB.batch([
    env.DB.prepare(`SELECT id,number,body,at,status,waiting_on,snooze_until FROM comments WHERE machine=? AND author='agent' AND taken_at IS NULL ORDER BY at LIMIT 200`).bind(machine),
    env.DB.prepare(`SELECT id,body,at FROM letters WHERE machine=? AND author='agent' AND taken_at IS NULL ORDER BY at LIMIT 50`).bind(machine),
    env.DB.prepare('SELECT seen_at FROM agent'),
  ]);
  return json({ answers: answers!.results, letters: letters!.results, agent_seen: (agent!.results[0] as { seen_at: string } | undefined)?.seen_at ?? '' });
}
