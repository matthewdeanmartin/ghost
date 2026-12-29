import { provideHttpClient, withInterceptors, HttpClient } from '@angular/common/http';
import { provideHttpClientTesting, HttpTestingController } from '@angular/common/http/testing';
import { ApplicationRef } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { firstValueFrom } from 'rxjs';
import { read, Writes } from '../api/api';
import { demoApi } from './transport';

// Exercise the real resource URLs. Adding a read requires a representative call here.
const args = {
  shell: [],
  overview: [],
  runs: [],
  run: [() => 'wakeup-29'],
  findings: [() => ({})],
  approvals: [() => false],
  suggestions: [],
  sensors: [],
  wakings: [],
  waking: [() => '102'],
  self: [],
  diary: [],
  mail: [],
  memory: [],
  tasks: [],
  settings: [], cloud: [],
  runbooks: [],
  sensor: [() => 'disk'],
  history: [() => 'disk'],
  drives: [],
  downloads: [],
  desktop: [],
  books: [], chat: [], chatNotice: [], chatThread:[() => 'reading'], recordedChats:[() => 0],
  docker: [],
  garden: [], caretaker: [], cases: [], hive: [], hosted: [], changes: [() => 7], picker: [], backups: [], harnessModel: [],
  harnessStorage: [],
} satisfies { [K in keyof typeof read]: Parameters<(typeof read)[K]> };

describe('public demo transport', () => {
  beforeEach(() =>
    TestBed.configureTestingModule({
      providers: [provideHttpClient(withInterceptors([demoApi])), provideHttpClientTesting()],
    }),
  );
  afterEach(() => TestBed.inject(HttpTestingController).verify());
  it('serves each shared read without a backend', async () => {
    const resources = TestBed.runInInjectionContext(() =>
      Object.keys(args).map((name) => {
        const key = name as keyof typeof args;
        return {
          key,
          result: Reflect.apply(read[key], undefined, args[key]) as ReturnType<typeof read.shell>,
        };
      }),
    );
    TestBed.tick();
    await TestBed.inject(ApplicationRef).whenStable();
    for (const { key, result } of resources) expect(result.hasValue(), key).toBe(true);
  });
  it('rejects every write, unknown records and unrecognized URLs', async () => {
    const w = TestBed.inject(Writes);
    for (const op of [
      w.pin({ body: 'Photo import today' }),
      w.decide({ id: 2, decision: 'approved', note: '', rationale_hash: '' }),
      w.undecide({ id: 1 }),
      w.label({ id: 3, mattered: 'yes', note: '' }),
      w.decline({ kind: 'model', ref: 'photo-queue' }),
      w.setFeature({id: 'desktop', state: 'off'}),
      w.requestRunbook({action: 'restart_immich'}),
    ])
      await expect(firstValueFrom(op)).rejects.toMatchObject({ status: 405 });
    const http = TestBed.inject(HttpClient);
    for (const url of [
      '/api/v1/runs/missing',
      '/api/v1/unknown',
      '/api/v1/sensors/unknown/series',
      'https://example.invalid/',
    ]) {
      await expect(firstValueFrom(http.get(url))).rejects.toMatchObject({ status: 404 });
    }
  });
  it('filters copies without changing the source timeline', async () => {
    const http = TestBed.inject(HttpClient);
    const get = (path: string) => firstValueFrom(http.get<unknown[]>('/api/v1/' + path));
    expect(await get('runs?trigger=manual')).toHaveLength(1);
    expect(await get('findings?sensor=disk&severity=critical')).toEqual([]);
    expect(await get('findings?sensor=immich&severity=warning')).toHaveLength(1);
    const oneDay = await firstValueFrom(
      http.get<{ points: unknown[] }[]>('/api/v1/sensors/disk/series?days=1'),
    );
    expect(oneDay[0].points.length).toBe(5);
    const pending = await get('approvals');
    pending.pop();
    expect(await get('approvals')).toHaveLength(1);
    expect((await get('approvals?state=all')).length).toBeGreaterThan(1);
  });
});
