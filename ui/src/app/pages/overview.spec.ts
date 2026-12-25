import { Overview } from '../api/types';
import { renderPage } from '../testing';
import { OverviewPage } from './overview';
import { PlanPage } from './plan';

const noNote = { body: '', model: '', voice: '', writtenAt: '', runId: '' };
const noDiary = { at: '', author: '', byline: '', body: '', html: '' };
const empty: Overview = {
  profile: 'go-only', plan: [],
  todayCounts: { runs: 1, readings: 5, findings: 0, letters: 0 }, activity: [],
  runs: 3, readings: 40, findingsTotal: 2, letters: 1, lastRunAgoH: 2.5, stale: false, everyHours: 6,
  recentRuns: [], pending: [], findings: [], failing: [],
  note: noNote, did: [], needsYou: [], news: [], diary: noDiary, canaryUrl: '',
};
const finding = {
  id: 1, runId: 'r', trigger: 'schedule', sensor: 'disk', severity: 'warning',
  body: 'C: is low <b>really</b>', because: '', stance: '', response: '', model: 'm', temp: 0, attempt: 1,
  voice: 'v3', wakingId: 11, voided: false, createdAt: '2026-12-09T15:20:36Z', label: '', rule: 'disk.low',
};

describe('Overview', () => {
  it('says so, verbatim, when each section is empty', async () => {
    const { el } = await render(empty);
    const t = el.textContent ?? '';
    expect(t).toContain('No reflection yet.');
    expect(t).toContain('Nothing waits for you.');
    expect(t).toContain('No completed actions in the last 24 hours.');
    expect(t).toContain('The last wake-up found nothing to say.');
    expect(t).toContain('No recorded changes: Machine health');
    expect(t).toContain('2.5 hours ago');
    expect([...el.querySelectorAll('.metric-strip a')].map(a => a.getAttribute('href'))).toEqual(
      ['/work/runs','/observe/sensors','/observe/findings','/ghost/mail']);
    expect(el.querySelector('.metric-strip a small')?.textContent).toBe('+1');
    expect(el.querySelector('.canary-link')).toBeNull();
    expect([...el.querySelectorAll('h2')].map((h) => h.textContent)).toEqual(
      ['Diary', 'Work in the last 24 hours', 'From the ghost', 'Needs you', 'Done by the ghost', 'News']);
  });

  it('says why scheduled work was deferred, on its own page', async () => {
    const plan = { ...empty, plan: [{ job: 'sensor/startup_items', state: 'deferred', reason: 'already observed today' }] };
    const { el } = await renderPage(PlanPage, (c) => c.expectOne('/api/v1/overview').flush(plan));
    expect(el.textContent).toContain('go-only');
    expect(el.textContent).toContain('already observed today');
  });

  it('links to the job plan', async () => {
    const { el } = await render({ ...empty, plan: [{ job: 'x', state: 'done', reason: '' }] });
    expect(el.querySelector('a[href="/work/plan"]')?.textContent).toContain('1 decisions');
    expect(el.textContent).not.toContain('Schedule overdue');
  });

  it('shows the note, what needs you, what it did, the news and the diary', async () => {
    const { el } = await render({
      ...empty,
      activity: [{ job:'pictures', activity:'imported', count:4 }],
      note: { body: 'All calm; Downloads is tidier.', model: 'granite', voice: 'v3', writtenAt: '2026-12-09T15:20:36Z', runId: 'r' },
      needsYou: [{ id: 4, rationale: 'Docker is stopped', decision: '' } as Overview['needsYou'][0]],
      did: [
        { when: '2026-12-09T15:20:36Z', what: 'moved 2 file(s) in Downloads', undo: 'ghost tidy undo --run r --prod', link: '/work/runs/r', outcome: '', evidence: '' },
        { when: '2026-12-09T14:20:36Z', what: 'restart Docker Desktop', undo: '', link: '/work/runs/r', outcome: 'failed', evidence: 'the app is up and the engine is unreachable' },
        { when: '2026-12-09T13:20:36Z', what: 'start Docker', undo: '', link: '/work/runs/r', outcome: 'pending', evidence: '' },
      ],
      news: [finding],
      diary: { at: '2026-12-09T15:20:36Z', author: 'ghost', byline: 'Ghost (granite)', body: 'x', html: '<p>Quiet.</p>' },
      canaryUrl: 'https://ghost.local:8443/',
    });
    expect(el.querySelector('.today-note')?.textContent).toContain('All calm; Downloads is tidier.');
    expect(el.querySelector('.today-note')?.textContent).toContain('granite · v3 ·');
    expect(el.querySelector('.job-line')?.textContent).toContain('4 imported');
    expect(el.querySelector('.needs')?.textContent).toContain('Docker is stopped');
    expect(el.querySelector('.needs a')?.getAttribute('href')).toBe('/work/approvals');
    expect(el.querySelector('.did code')?.textContent).toBe('ghost tidy undo --run r --prod');
    const outcomes = [...el.querySelectorAll('.did g-outcome')].map((o) => o.textContent?.replace(/\s+/g, ' ').trim());
    expect(outcomes).toEqual(['did not work the app is up and the engine is unreachable', 'checked at the next wake-up']);
    // Model text is text: the <b> arrives literally, not as markup.
    expect(el.querySelector('.news b')).toBeNull();
    expect(el.querySelector('.news')?.textContent).toContain('(rule disk.low)');
    expect(el.textContent).toContain('Quiet.');
    expect(el.querySelector('.canary-link a')?.getAttribute('href')).toBe('https://ghost.local:8443/');
  });

  it("shows the server's own words when the read fails", async () => {
    const { el } = await renderPage(OverviewPage, (c) => c.expectOne('/api/v1/overview')
      .flush('database is locked', { status: 500, statusText: 'Server Error' }));
    expect(el.querySelector('.err')?.textContent).toContain('database is locked');
  });

  function render(o: Overview) {
    return renderPage(OverviewPage, (c) => c.expectOne('/api/v1/overview').flush(o));
  }
});
