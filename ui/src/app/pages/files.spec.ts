import { Drive, DownloadsPage as Dl, DrivesPage as Dr } from '../api/types';
import { renderPage } from '../testing';
import { DesktopPage, DownloadsPage, DrivesPage } from './files';

const drive = (d: Partial<Drive>): Drive => ({
  mount: 'C:', totalGb: 500, freeGb: 70, status: 'ok', hasRate: true, medianGbPerDay: 0, days: 12,
  daysToFull: 0, dayGb: 0, series: [], skipped: '', ...d,
});

describe('Drives page', () => {
  it('says each rate sentence verbatim', async () => {
    const p: Dr = {
      takenAt: '2026-12-09T15:20:36Z', warnGb: 20, critGb: 5, fillDays: 30, jumpGb: 20, space: [],
      drives: [
        drive({ mount: 'C:', medianGbPerDay: 1.5, daysToFull: 12.3, dayGb: 2 }),
        drive({ mount: 'D:' }),
        drive({ mount: 'E:', hasRate: false, days: 3, dayGb: -1 }),
        drive({ mount: 'Z:', skipped: 'known dead' }),
      ],
    };
    const { el } = await renderPage(DrivesPage, (c) => c.expectOne('/api/v1/files/drives').flush(p));
    const rates = [...el.querySelectorAll('.rate')].map((x) => x.textContent?.trim());
    expect(rates).toEqual([
      'Its median day over the last 12 days adds 1.5 GB: full in about 12.3 days.',
      'Its median day over the last 12 days adds nothing: it is not filling.',
      'Not enough history for a rate yet (3 of 7 days).',
    ]);
    expect([...el.querySelectorAll('.day')].map((x) => x.textContent?.trim())).toContain('Since yesterday: +2.0 GB');
    expect(el.querySelector('.skipped')?.textContent?.trim()).toBe('Z:: not measured (known dead)');
    expect(el.textContent).toContain("Low means under 20 GB free; above that it only speaks when a drive's ordinary day fills it within 30 days, or once when a day takes 20 GB.");
  });

  it('says when there is no reading', async () => {
    const p: Dr = { takenAt: '', warnGb: 20, critGb: 5, fillDays: 30, jumpGb: 20, space: [], drives: [] };
    const { el } = await renderPage(DrivesPage, (c) => c.expectOne('/api/v1/files/drives').flush(p));
    expect(el.textContent).toContain('No reading yet.');
  });
});

describe('Downloads page', () => {
  it('shows folders and runs, and the empty states verbatim', async () => {
    const off: Dl = { enabled: false, dir: '%USERPROFILE%\\Downloads', folders: [], loose: 0, runs: [] };
    const { el } = await renderPage(DownloadsPage, (c) => c.expectOne('/api/v1/files/downloads').flush(off));
    expect(el.textContent).toContain('Tidying is off. Turn it on with tidy.enabled in config.local.json.');
    expect(el.textContent).toContain('Nothing moved in the last 30 days.');
  });

  it('lists what was moved with its undo', async () => {
    const p: Dl = {
      enabled: true, dir: 'D', loose: 3,
      folders: [{ name: 'Installers', files: 1000, capped: true }, { name: 'Archives', files: 2, capped: false }],
      runs: [{ runId: 'r', at: '2026-12-09T15:20:36Z', moved: 2, undone: 0, folders: ['Archives', 'Installers'],
        undo: 'ghost tidy undo --run r --prod', moves: [{ from: 'a.msi', to: 'Installers\\a.msi', undone: false }] }],
    };
    const { el } = await renderPage(DownloadsPage, (c) => c.expectOne('/api/v1/files/downloads').flush(p));
    expect(el.querySelector('.loose')?.textContent).toContain('3 loose file(s)');
    expect([...el.querySelectorAll('.folders li')].map((x) => x.textContent?.trim())).toEqual(['Installers: 1000+', 'Archives: 2']);
    expect(el.querySelector('.tidy-run')?.textContent).toContain('moved 2 file(s) into Archives, Installers');
    expect(el.querySelector('.undo code')?.textContent).toBe('ghost tidy undo --run r --prod');
    expect(el.querySelector('.moves li')?.textContent?.trim()).toBe('a.msi → Installers\\a.msi');
  });
});

describe('Desktop page', () => {
  it('shows the proposed destination while preview mode keeps files in place', async () => {
    const { el } = await renderPage(DesktopPage, c => c.expectOne('/api/v1/files/desktop').flush({
      mode: 'preview', previewsRemaining: 2, lastPreviewAt: '', lastPreview: [],
      files: { dir: 'Desktop', enabled: true, loose: 2, folders: [], runs: [] },
      preview: [{ from: 'chart.pdf', to: 'documents/chart.pdf', undone: false }],
    }));
    expect(el.textContent).toContain('Preview mode');
    expect(el.textContent).toContain('chart.pdf → documents/chart.pdf');
  });
});
