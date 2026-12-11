import { HarnessModel, HarnessStorage } from '../api/types';
import { renderPage } from '../testing';
import { HarnessModelPage, HarnessStoragePage } from './harness';

const shell: HarnessModel['shell'] = {
  up: true, loaded: 'granite', ctx: 5120, configured: 'granite', mismatch: false,
  voice: 'v3', probeError: '', voiceOk: true, ladder: '0.00 -> 0.35', maxTokens: 400,
  reflection: true, lastRunModel: 'granite', lastRunVoice: 'v3', realm: 'prod', canary: false, otherUrl: '',
};
const empty: HarnessModel = {
  shell, cache: [],
  gpu: { placement: '', read: false, takenAt: '', gpu: '', usedMb: 0, totalMb: 0, processes: 0 },
  slot: { up: false, tokens: 0, busy: false },
  warm: { file: '', sizeMb: 0, savedAt: '' },
};

describe('Harness model page', () => {
  it('shows the probe failure and how to start the task', async () => {
    const { el } = await renderPage(HarnessModelPage, (c) => c.expectOne('/api/v1/harness/model').flush({
      ...empty, shell: { ...shell, up: false, loaded: '', probeError: 'connection refused' },
    }));
    expect(el.textContent).toContain('connection refused');
    expect(el.textContent).toContain('schtasks /Run /TN "Ghost model server"');
    expect(el.querySelector('button')?.textContent).toContain('Check again');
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
      slot: { up: true, tokens: 2400, busy: true },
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
    expect(el.textContent).toContain('Where the ghost keeps itself. Sizes only; nothing here is read.');
    const rows = [...el.querySelectorAll('table.storage tr')].slice(1).map((r) => r.querySelectorAll('td')[1].textContent?.trim());
    expect(rows).toEqual(['20.0 MB', '1.0 MB\u00a0in 12 file(s)', 'none']);
  });
});
