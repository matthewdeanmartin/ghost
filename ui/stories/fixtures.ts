import { HttpErrorResponse, HttpInterceptorFn, HttpResponse } from '@angular/common/http';
import { of, throwError } from 'rxjs';
import { Finding, Overview, Run, Shell } from '../src/app/api/types';

// Handwritten examples for the component workshop.
export const shell: Shell = {
  avatar: 'Lenovo Ghost', shortName: 'Ghost', machineModel: 'ThinkPad X1 Extreme',
  up: true, loaded: 'Granite 4.1 3B', ctx: 5120, configured: 'Granite 4.1 3B', mismatch: false,
  voice: 'v3-household', probeError: '', voiceOk: true, ladder: '0.00 → 0.35', maxTokens: 400,
  reflection: true, lastRunModel: '', lastRunVoice: '', realm: 'canary', canary: false, otherUrl: '',
};

const at = '2026-05-18T09:30:00';
const runs: Run[] = ['09:30', '03:30', '21:30'].map((time, i) => ({
  runId: 'sample-' + (42 - i), trigger: 'schedule', outcome: 'delivered', note: '',
  startedAt: (i === 2 ? '2026-05-17T' : '2026-05-18T') + time + ':00', endedAt: '',
  readings: 18, findings: i === 0 ? 1 : 0, letters: 0, voids: 0,
  model: shell.loaded, voice: shell.voice,
}));

const finding: Finding = {
  id: 1, runId: runs[0].runId, trigger: 'schedule', sensor: 'disk', severity: 'info',
  body: 'Free space has held steady for the last seven days.', because: '', stance: 'watch',
  response: 'observe', model: '', temp: 0, attempt: 1, voice: '', wakingId: 0, voided: false,
  createdAt: at, label: 'yes', rule: 'disk.trend',
};

const overview: Overview = {
  todayCounts: { runs: 2, readings: 36, findings: 1, letters: 0 },
  activity: [{ job: 'downloads', activity: 'filed', count: 3 }],
  runs: 42, readings: 756, findingsTotal: 12, letters: 3, lastRunAgoH: 1.5, everyHours: 6,
  stale: false, recentRuns: runs, pending: [], findings: [finding], failing: [],
  note: { body: 'The laptop had a quiet morning. Disk space is steady, and the scheduled checks finished on time.',
    model: shell.loaded, voice: shell.voice, writtenAt: at, runId: runs[0].runId },
  did: [{ when: at, what: 'Filed three items in Downloads', link: '/files/downloads', undo: '', outcome: '', evidence: '' }],
  needsYou: [], news: [finding], diary: { at, author: 'ghost', byline: shell.loaded,
    body: 'Check the disk trend again next week.', html: '<p>Check the disk trend again next week.</p>' }, canaryUrl: '',
};

const readings: Record<string, unknown> = {
  overview, runs, findings: [finding], approvals: [], suggestions: [],
  diary: { entries: [overview.diary], path: 'days.md' },
  self: { missing: true, path: 'buddha_nature.md' }, memory: { person:'Alex', requests:[], messages:[], memories: [], counts: {}, notes: [] },
  mail: { letters: [], dir: 'mail' }, sensors: { sensors: [] },
  'sensors/disk': { name: 'disk', tier: '', rules: [], readings: [], findings: [finding] },
  wakings: { wakings: [], stats: {}, runCount: 0, cache: [] },
  'files/drives': { takenAt: '', drives: [], space: [] },
  'files/desktop': { files: { enabled: false, dir: 'Desktop', folders: [], loose: 3, runs: [] },
    mode: 'off', previewsRemaining: 0, lastPreviewAt: '', lastPreview: [], preview: [] },
  'files/downloads': { enabled: false, dir: 'Downloads', folders: [], loose: 0, runs: [] },
  books: { library: 'D:\\Documents\\Books', database: 'D:\\Documents\\Books\\metadata.db', libraryStatus: 'ready', count: 0, enabled: true, genre: 'Science fiction', letterAt: '', letterRun: '', letterText: '' },
  docker: { desktop: {}, containers: {}, immich: {}, disk: {}, actions: [] },
  'harness/model': { shell, runtime: {
    profile: 'local', sampled: '2026-12-13T12:00:00Z', checked: '', lastOk: '', lastBuild: '', build: '',
    total: 0, available: 0, resident: 0, peak: 0, budget: 0, recordAt: '', recordError: false,
    record: { installed: '', configured: '', benchmark: '', release: '', releaseBuild: '', published: '', prerelease: false, graphics: '', budgetPercent: 0 },
    launchAt: '', backend: '', threads: 0, cacheType: '', requested: '', offloaded: '',
  }, gpu: { read: false }, slot: { up: false }, cache: [], warm: {} },
  'harness/storage': { stateDir: 'state', files: [] },
  tasks: { read: false, readOk: false, critical: [], warning: [], tasks: [], logs: [], dbMb: 0, walMb: 0 },
};
for (const run of runs) {
  readings['runs/' + run.runId] = { run, readings: 18, failed: 0, wakings: [], letters: [], mapSvg: '' };
}

export const fixtureApi: HttpInterceptorFn = req => {
  const body = readings[req.url.replace(/^\/api\/v1\//, '')];
  if (req.method === 'GET' && body !== undefined) return of(new HttpResponse({ body }));
  return throwError(() => new HttpErrorResponse({ status: 404, error: 'No workshop example for this request.' }));
};
