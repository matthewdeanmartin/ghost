import { HttpErrorResponse, HttpInterceptorFn, HttpResponse } from '@angular/common/http';
import { of, throwError } from 'rxjs';
import { v1 } from '../api/api';
import { pages } from './pages';
import { detail, findings, proposals, readingLetterId, runs, sensorDetail, sensors, series, wakings } from './story';

const staticPages: Record<string, keyof typeof pages> = {
  shell: 'shell', chat:'chat', 'chat/notice':'chatNotice',
  overview: 'overview',
  settings: 'settings', 'settings/cloud':'cloud',
  runbooks: 'runbooks',
  suggestions: 'suggestions',
  sensors: 'sensors',
  wakings: 'wakings',
  self: 'self',
  diary: 'diary',
  mail: 'mail',
  memory: 'memory',
  tasks: 'tasks',
  books: 'books',
  docker: 'docker',
  'files/drives': 'drives',
  'files/desktop': 'desktop',
  'files/downloads': 'downloads',
  'harness/picker': 'picker',
  'ghost/garden': 'garden', 'ghost/caretaker': 'caretaker', cases: 'cases', hive: 'hive', 'harness/hosted': 'hosted', 'observe/changes': 'changes',
  'harness/backups': 'backups',
  'harness/model': 'harnessModel',
  'harness/storage': 'harnessStorage',
};
function lookup(path: string, query: URLSearchParams): unknown {
  if (path === 'books' && query.has('letter') && query.get('letter') !== String(readingLetterId)) return undefined;
  if (Object.hasOwn(staticPages, path)) return pages[staticPages[path]];
  switch (path) {
    case 'chat/recorded':
      return {wakings: wakings.filter(w => !query.get('before') || w.id < Number(query.get('before')))
        .map(w => ({id:w.id,sensor:w.sensor,started:w.started,trigger:'scheduled'})),next:0};
    case 'chat/thread':
      if (wakings.some(w => query.get('id') === 'waking.' + w.id)) return {cache:'No chat reply yet',turns:[]};
      return query.get('id') === 'reading' ? {cache:'Outside the active slot',turns:[{
        id:'first',thread:'reading',prompt:'How could I start a reading journal?',model:'granite-4.1',
        answer:'After each story, write down one image that stayed with you and one question you would ask the author.',
        reasoning:'',status:'complete',problem:'',started:pages.chat.threads[0].updated,
        elapsed:3200,tps:16.7,cached:0,omitted:0,slow:false,unread:false}]} : undefined;
    case 'runs':
      return runs.filter((r) => !query.get('trigger') || r.trigger === query.get('trigger'));
    case 'findings':
      return findings.filter(
        (f) =>
          (!query.get('sensor') || f.sensor === query.get('sensor')) &&
          (!query.get('severity') || f.severity === query.get('severity')),
      );
    case 'approvals':
      return proposals.filter((p) => query.get('state') === 'all' || !p.decision);
  }
  const parts = path.split('/');
  const [area, id] = parts;
  if (area === 'runs' && parts.length === 2) {
    const run = runs.find((r) => r.runId === id);
    return run && detail(run);
  }
  if (area === 'wakings' && parts.length === 2) return wakings.find((w) => String(w.id) === id);
  if (area === 'sensors' && sensors.includes(id)) {
    if (parts.length === 2) return sensorDetail(id);
    if (parts.length === 3 && parts[2] === 'series') {
      const raw = query.get('days') ?? '';
      const days = /^-?\d+$/.test(raw) ? Math.min(90, Math.max(1, Number(raw))) : 30;
      return series(id, days);
    }
  }
  return undefined;
}

// Terminal transport: even an accidental new write or absolute URL cannot reach the network.
export const demoApi: HttpInterceptorFn = (req) => {
  const url = req.urlWithParams;
  const reject = (status: number, error: string) =>
    throwError(() => new HttpErrorResponse({ url, status, error }));
  if (req.method !== 'GET') return reject(405, 'Decisions are read-only in this demo.');
  if (!url.startsWith(v1 + '/')) return reject(404, 'Unknown demo endpoint.');
  const [path, query] = url.slice(v1.length + 1).split('?');
  const body = lookup(path, new URLSearchParams(query));
  return body === undefined
    ? reject(404, 'No simulated record found.')
    : of(new HttpResponse({ url, body: structuredClone(body) }));
};
