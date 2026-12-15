import { HarnessModel, HarnessStorage } from '../api/types';
import { renderPage } from '../testing';
import { HarnessModelPage, HarnessStoragePage } from './harness';

const shell: HarnessModel['shell'] = {
  avatar: 'Lenovo Ghost', shortName: 'Ghost', machineModel: 'ThinkPad X1 Extreme',
  up: true, loaded: 'granite', ctx: 5120, configured: 'granite', mismatch: false,
  voice: 'v3', probeError: '', voiceOk: true, ladder: '0.00 -> 0.35', maxTokens: 400,
  reflection: true, cloud: '', lastRunModel: 'granite', lastRunVoice: 'v3', realm: 'prod', canary: false, otherUrl: '',
};
const empty: HarnessModel = {
    assistance: {model:'openai/gpt-6-luna', mode:'local-first', status:'Off', usage:{attempts:0,decisions:0,unpriced:0,cost:0,usedToday:false}},
  recovery: {enabled:false,attempt:'',outcome:''},
  shell, cache: [],
  runtime: {
    profile: 'lenovo', sampled: '2026-12-13T12:00:00Z', checked: '', lastOk: '', lastBuild: '', build: '',
    total: 0, available: 0, resident: 0, peak: 0, budget: 0, recordAt: '', recordError: false,
    record: { installed: '', configured: '', benchmark: '', release: '', releaseBuild: '', published: '', prerelease: false, graphics: '', budgetPercent: 0 },
    launchAt: '', backend: '', threads: 0, cacheType: '', requested: '', offloaded: '',
  },
  gpu: { placement: '', read: false, takenAt: '', gpu: '', usedMb: 0, totalMb: 0, processes: 0 },
  slot: { up: false, tokens: 0, busy: false, unknown: false },
  warm: { file: '', sizeMb: 0, savedAt: '' },
};

describe('Harness model page', () => {
  it('shows the probe failure and how to start the task', async () => {
    const { el } = await renderPage(HarnessModelPage, (c) => c.expectOne('/api/v1/harness/model').flush({
      ...empty, shell: { ...shell, up: false, loaded: '', probeError: 'connection refused' },
    }));
    expect(el.textContent).toContain('connection refused');
    expect(el.querySelector('a[href="bench/bees.html"]')?.textContent).toContain('Bee Bench');
    expect(el.querySelector('a[href="bench/"]')?.textContent).toContain('Lenovo');
    expect(el.textContent).toContain('schtasks /Run /TN "Ghost model server"');
    expect(el.querySelector('button')?.textContent).toContain('Check again');
  });

  it('keeps observed, installed and benchmark builds separate on a shared-memory machine', async () => {
    const runtime = {
      ...empty.runtime, profile: 'local', build: 'b12774-171527522', total: 65536, available: 32768,
      budget: 21504, peak: 22000, resident: 2048, recordAt: empty.runtime.sampled,
      record: { ...empty.runtime.record, graphics: 'shared', installed: 'b12977', configured: 'b12977',
        benchmark: 'b12774', release: 'v1.1.1', releaseBuild: 'b12977', published: '2026-12-04', budgetPercent: 33 },
    };
    const { el } = await renderPage(HarnessModelPage, (c) => c.expectOne('/api/v1/harness/model').flush({
      ...empty, runtime, slot: { ...empty.slot, up: true, unknown: true },
    }));
    const t = el.querySelector('g-llama-runtime')?.textContent;
    expect(t).toContain('b12774-171527522');
    expect(t).toContain('9 days old');
    expect(t).toContain('Peak exceeded budget');
    expect(t).toContain('share system RAM');
    expect(t).toContain('differs from the configured build');
    expect(t).toContain('Online');
    expect(t).not.toContain('Idle');
    expect(el.querySelector('a[href$="/tag/v1.1.1"]')).not.toBeNull();
  });

  it('preserves the last build offline and avoids laptop instructions on a local profile', async () => {
    const { el } = await renderPage(HarnessModelPage, (c) => c.expectOne('/api/v1/harness/model').flush({
      ...empty, shell: { ...shell, up: false }, runtime: {
        ...empty.runtime, profile: 'local', lastOk: empty.runtime.sampled, lastBuild: 'b12977', recordError: true,
      },
    }));
    expect(el.textContent).toContain('Last known b12977 · stale');
    expect(el.textContent).toContain('Cannot read the runtime record');
    expect(el.textContent).not.toContain('schtasks');
  });

  it('does not advise starting a model when the profile disables it', async () => {
    const { el } = await renderPage(HarnessModelPage, (c) => c.expectOne('/api/v1/harness/model').flush({
      ...empty, shell: { ...shell, up: false }, runtime: { ...empty.runtime, profile: 'go-only' },
    }));
    expect(el.textContent).toContain('Model probes disabled');
    expect(el.textContent).not.toContain('Recover the model server');
  });

  it('says so, verbatim, when there is nothing to show', async () => {
    const { el } = await renderPage(HarnessModelPage, (c) => c.expectOne('/api/v1/harness/model').flush(empty));
    const t = el.textContent ?? '';
    expect(t).toContain('No GPU reading yet.');
    expect(t).toContain('The model server did not answer.');
    expect(t).toContain('No warm-start file yet: one is saved after the first successful reflection.');
    expect([...el.querySelectorAll('h2')].map((h) => h.textContent)).toEqual(
      ['In the shell', 'Video memory', 'The slot', 'Warm start', 'What the cache saved']);
  });

  it('shows video memory, the slot and the warm file', async () => {
    const { el } = await renderPage(HarnessModelPage, (c) => c.expectOne('/api/v1/harness/model').flush({
      ...empty,
      gpu: { placement: 'Endpoint placement confirmed.', read: true, takenAt: '2026-12-09T15:20:36Z', gpu: 'card', usedMb: 3000, totalMb: 4096, processes: 1 },
      slot: { up: true, tokens: 2400, busy: true, unknown: false },
      warm: { file: 'ghost-ab.bin', sizeMb: 12.34, savedAt: '2026-12-09T15:20:36Z' },
    }));
    expect(el.querySelector('.vram-text')?.textContent).toContain('3000 of 4096 MB in use.');
    expect(el.querySelector('.vram-text')?.textContent).toContain('Endpoint placement confirmed.');
    expect(el.querySelector('.slot-text')?.textContent).toContain('2400 tokens held · busy');
    expect(el.querySelector('.warm-text')?.textContent).toContain('ghost-ab.bin, 12.3 MB, saved');
    expect(el.querySelector('svg.bar')).not.toBeNull();
  });
});

describe('Harness storage page', () => {
  it('lists sizes', async () => {
    const p: HarnessStorage = {
      stateDir: '%USERPROFILE%\\.ghost',
      files: [
        { name: 'ghost.db', exists: true, mb: 20.04, files: 0, changed: '2026-12-09T15:20:36Z' },
        { name: 'mail', exists: true, mb: 1, files: 12, changed: '' },
        { name: 'digest.md', exists: false, mb: 0, files: 0, changed: '' },
      ],
    };
    const { el } = await renderPage(HarnessStoragePage, (c) => c.expectOne('/api/v1/harness/storage').flush(p));
    expect(el.textContent).toContain(p.stateDir);
    const rows = [...el.querySelectorAll('table.storage tr')].slice(1).map((r) => r.querySelectorAll('td')[1].textContent?.trim());
    expect(rows).toEqual(['20.0 MB', '1.0 MB\u00a0in 12 file(s)', 'none']);
  });
});

it('shows the last recovery result even when the model is offline', async () => {
  const { el } = await renderPage(HarnessModelPage, c => c.expectOne('/api/v1/harness/model').flush({
    ...empty, recovery:{enabled:true,attempt:'2026-12-14T12:00:00Z',outcome:'Model readiness was not confirmed'}
  }));
  expect(el.textContent).toContain('Automatic recovery is on');
  expect(el.textContent).toContain('Model readiness was not confirmed');
});
