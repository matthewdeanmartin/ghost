// The ONLY file that knows the API's URLs, and the only place a write is made.
//
// Each read pairs a URL with the generated type it returns (types.ts, made by
// src/cmd/tsgen from the Go structs), so a page can't ask one endpoint and
// believe it got another's shape. Writes use the same origin and header checks as approvals.
import { HttpClient, httpResource } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import {
  GardenPage, GardenRequest, CasesPage, CaretakerPage, CaretakerRequest, CaretakerMemoryRequest, HivePage, HostedPage, ChangesPage, Picker, SwitchRequest, Status, BackupRequest, RecordedPage, ChatTurn, ChatIndex, ChatDetail, ChatRequest, ChatNotice, BooksPage, PinRequest, DeclineRequest, DesktopPage, DockerPage, DownloadsPage, DrivesPage, HarnessModel, SensorDetail, HarnessStorage, Suggestion, DecideRequest, DiaryPage, Finding, LabelRequest, MailPage, MemoryPage, Overview, Proposal,
  Run, RunDetail, SensorsPage, Shell, TasksPage, Text, UndecideRequest, WakingDetail, WakingsPage,
  CloudView, CloudRequest, FeatureRequest, Flag, HistorySeries, WRITE_HEADER, WriteResult, RunbookRequest, ServiceWorkflow,
} from './types';

export const v1 = '/api/v1';

export function capabilities() {
  return inject(HttpClient).get<Flag[]>(v1 + '/capabilities');
}

// Reads are signals-based resources. Call these in an injection context
// (a component field initialiser). Parameterised reads take a signal-ish
// getter, so the resource refetches when the route changes.
export const read = {
  shell: () => httpResource<Shell>(() => `${v1}/shell`),
  overview: () => httpResource<Overview>(() => `${v1}/overview`),
  runs: (trigger: () => string = () => '') =>
    httpResource<Run[]>(() => `${v1}/runs` + (trigger() ? `?trigger=${encodeURIComponent(trigger())}` : '')),
  run: (id: () => string) => httpResource<RunDetail>(() => `${v1}/runs/${encodeURIComponent(id())}`),
  findings: (q: () => { sensor?: string; severity?: string }) =>
    httpResource<Finding[]>(() => ({ url: `${v1}/findings`, params: clean(q()) })),
  approvals: (all: () => boolean) =>
    httpResource<Proposal[]>(() => `${v1}/approvals` + (all() ? '?state=all' : '')),
  suggestions: () => httpResource<Suggestion[]>(() => `${v1}/suggestions`),
  sensors: () => httpResource<SensorsPage>(() => `${v1}/sensors`),
  wakings: () => httpResource<WakingsPage>(() => `${v1}/wakings`),
  waking: (id: () => string) => httpResource<WakingDetail>(() => id() ? `${v1}/wakings/${encodeURIComponent(id())}` : undefined),
  recordedChats: (before: () => number | undefined) => httpResource<RecordedPage>(() => {
    const cursor = before();
    return cursor === undefined ? undefined : v1 + '/chat/recorded' + (cursor ? '?before=' + cursor : '');
  }),
  self: () => httpResource<Text>(() => `${v1}/self`),
  diary: () => httpResource<DiaryPage>(() => `${v1}/diary`),
  mail: () => httpResource<MailPage>(() => `${v1}/mail`),
  memory: () => httpResource<MemoryPage>(() => `${v1}/memory`),
  tasks: () => httpResource<TasksPage>(() => `${v1}/tasks`),
  cloud: () => httpResource<CloudView>(() => `${v1}/settings/cloud`),
  settings: () => httpResource<Flag[]>(() => `${v1}/settings`),
  runbooks: () => httpResource<ServiceWorkflow[]>(() => v1 + '/runbooks'),
  sensor: (name: () => string) => httpResource<SensorDetail>(() => `${v1}/sensors/${encodeURIComponent(name())}`),
  history: (name: () => string) => httpResource<HistorySeries[]>(() => `${v1}/sensors/${encodeURIComponent(name())}/series?days=30`),
  drives: () => httpResource<DrivesPage>(() => `${v1}/files/drives`),
  desktop: () => httpResource<DesktopPage>(() => `${v1}/files/desktop`),
  downloads: () => httpResource<DownloadsPage>(() => `${v1}/files/downloads`),
  chat: () => httpResource<ChatIndex>(() => v1 + '/chat'),
  chatThread: (id: () => string) => httpResource<ChatDetail>(() => id() ? {url: v1 + '/chat/thread', params: {id: id()}} : undefined),
  chatNotice: () => httpResource<ChatNotice>(() => v1 + '/chat/notice'),
  books: (letter: () => string = () => '') => httpResource<BooksPage>(() => v1+'/books'+(letter() ? '?letter='+encodeURIComponent(letter()) : '')),
  docker: () => httpResource<DockerPage>(() => `${v1}/docker`),
  picker: () => httpResource<Picker>(() => v1 + '/harness/picker'),
  garden: () => httpResource<GardenPage>(() => v1 + '/ghost/garden'),
  caretaker: () => httpResource<CaretakerPage>(() => v1 + '/ghost/caretaker'),
  cases: () => httpResource<CasesPage>(() => v1 + '/cases'),
  hive: () => httpResource<HivePage>(() => v1 + '/hive'),
  hosted: () => httpResource<HostedPage>(() => v1 + '/harness/hosted'),
  changes: (days: () => number) => httpResource<ChangesPage>(() => `${v1}/observe/changes?days=${days()}`),
  backups: (id = () => '') => httpResource<Status>(() => v1 + '/harness/backups' + (id() ? '?repository=' + encodeURIComponent(id()) : '')),
  harnessModel: () => httpResource<HarnessModel>(() => `${v1}/harness/model`),
  harnessStorage: () => httpResource<HarnessStorage>(() => `${v1}/harness/storage`),
};

/** A subscriber only owns the stream. Closing it leaves the server job running. */
export function watchChat(id: string, update: (turn: ChatTurn) => void, settled: () => void) {
  const events = new EventSource(v1 + '/chat/events?id=' + encodeURIComponent(id));
  events.onmessage = event => update(JSON.parse(event.data) as ChatTurn);
  events.addEventListener('settled', () => { events.close(); settled(); });
  return () => events.close();
}

function clean(q: Record<string, string | undefined>): Record<string, string> {
  const out: Record<string, string> = {};
  for (const [k, v] of Object.entries(q)) if (v) out[k] = v;
  return out;
}

/** The whole write surface. */
@Injectable({ providedIn: 'root' })
export class Writes {
  private http = inject(HttpClient);

  sendChat(req: ChatRequest) { return this.post(v1 + '/chat/send', req); }
  readChat(id: string) { return this.post(v1 + '/chat/read', {id}); }
  pin(req: PinRequest): Observable<WriteResult> {
    return this.post(`${v1}/memory/pin`, req);
  }
  decline(req: DeclineRequest): Observable<WriteResult> {
    return this.post(`${v1}/suggestions/decline`, req);
  }
  garden(req: GardenRequest) { return this.post(v1 + '/ghost/garden/set', req); }
  caretaker(req: CaretakerRequest) { return this.post(v1 + '/ghost/caretaker/set', req); }
  caretakerMemory(req: Partial<CaretakerMemoryRequest>) { return this.post(v1 + '/caretaker/memory/set', req); }
  backup(req: Partial<BackupRequest> & Pick<BackupRequest, 'action' | 'device' | 'group'>) { return this.post(v1 + '/harness/backup', req); }
  switchModel(req: SwitchRequest) { return this.post(v1 + '/harness/switch', req); }
  saveCloud(req: CloudRequest) { return this.post(v1 + '/settings/cloud/set',req); }
  setFeature(req: FeatureRequest): Observable<WriteResult> {
    return this.post(`${v1}/settings/set`, req);
  }
  requestRunbook(req: RunbookRequest): Observable<WriteResult> {
    return this.post(v1 + '/runbooks/request', req);
  }

  decide(req: DecideRequest): Observable<WriteResult> {
    return this.post('/api/decide', req);
  }
  undecide(req: UndecideRequest): Observable<WriteResult> {
    return this.post('/api/undecide', req);
  }
  label(req: LabelRequest): Observable<WriteResult> {
    return this.post('/api/label', req);
  }

  private post(url: string, body: unknown): Observable<WriteResult> {
    return this.http.post<WriteResult>(url, body, { headers: { [WRITE_HEADER]: '1' } });
  }
}

/** The text a failed request should show: the server's own words if it sent any. */
export function errorText(e: unknown): string {
  const err = e as { error?: unknown; message?: string; status?: number };
  if (typeof err?.error === 'string' && err.error.trim()) return err.error.trim();
  return err?.message ?? String(e);
}
