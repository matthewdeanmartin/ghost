import { HistorySeries, SensorDetail } from '../api/types';
import { renderPage } from '../testing';
import { SensorPage } from './sensor';

describe('Sensor page', () => {
  it('links to sensor help even before the first reading', async () => {
    const d: SensorDetail = { upgrades: [], name: 'cpu_load', tier: '0: every wake-up', rules: [], readings: [], findings: [] };
    const { el } = await render(d);
    const t = el.textContent ?? '';
    expect(el.querySelector('g-info a')?.getAttribute('href')).toContain('/help/guide?topic=sensors');
    expect(t).toContain('No readings yet.');
    expect(t).toContain('No findings yet.');
    expect([...el.querySelectorAll('h2')].map((h) => h.textContent)).toEqual(
      ['Recent readings', 'Its findings']);
  });

  it('shows its rules and readings, flattened', async () => {
    const d: SensorDetail = {
      upgrades: [], name: 'disk', tier: '0: every wake-up',
      rules: [{ id: 'disk.low', knows: 'Windows needs room.' }],
      readings: [{ id: 1, runId: 'r', takenAt: '2026-12-09T15:20:36Z', ok: true, err: '', severity: 'info',
        summary: 'C: 70 GB free of 500 GB', payload: '  volumes: free gb 70\n' }],
      findings: [],
    };
    const { el } = await render(d);
    expect(el.querySelector('.rules')?.textContent).toContain('disk.low: Windows needs room.');
    expect(el.querySelector('.readings .pick')?.textContent).toBe('C: 70 GB free of 500 GB');
    expect(el.querySelector('pre.flat')?.textContent).toContain('free gb 70');
  });

  it('shows one reading in full, the newest that worked until another is chosen', async () => {
    const reading = (id: number, ok: boolean) => ({ id, runId: 'r', takenAt: '2026-12-09T15:20:36Z', ok, err: ok ? '' : 'timed out',
      severity: 'info', summary: 'reading ' + id, payload: 'payload ' + id });
    const { el, f } = await render({ upgrades: [], name: 'disk', tier: '0', rules: [], findings: [],
      readings: [reading(3, false), reading(2, true), reading(1, true)] });
    expect(el.querySelector('pre.flat')?.textContent).toBe('payload 2');
    el.querySelectorAll<HTMLButtonElement>('.pick')[1].click();
    f.detectChanges();
    expect([...el.querySelectorAll('pre.flat')].map(x => x.textContent)).toEqual(['payload 1']);
  });

  it('shows the warning line, and the numbers under the chart', async () => {
    const points = [
      { at: '2026-12-01T01:00:00Z', value: 62 },
      { at: '2026-12-01T02:00:00Z', value: 85 },
      { at: '2026-12-02T01:00:00Z', value: 91 },
    ];
    const { el } = await render({ upgrades: [], name: 'memory', tier: '0', rules: [], readings: [], findings: [] },
      [{ label: 'Memory commit', unit: '%', warning: 90, warningLabel: 'Warning at', points }]);
    expect(el.querySelector('line[stroke-dasharray]')).toBeTruthy();
    const targets = [...el.querySelectorAll<SVGCircleElement>('circle.hit')];
    expect(targets.map(p => p.textContent)).toEqual(points.map(p => `${p.at} · ${p.value} %`));
    expect(Number(targets[1].getAttribute('cx'))).toBeLessThan(100);
    expect(el.querySelector('g-spark .numbers')?.textContent).toBe('Latest 91 % · lowest 62 · highest 91 · 3 measurements');
  });

  it('groups recorded WinGet updates without executing anything', async () => {
    const {el} = await render({ name:'winget_outdated', tier:'2', rules:[], findings:[],
      readings:[{id:1,runId:'one',takenAt:'2026-01-01T12:00:00Z',ok:true,err:'',severity:'info',summary:'3 updates',payload:''}],
      upgrades:['7zip.7zip','Microsoft.WSL','Example.App'].map(id=>({id,name:id,source:'winget',installed:'1.0',available:'2.0'})) });
    expect(el.textContent).toContain('Plan a maintenance window · 1');
    expect(el.textContent).toContain('Everyday file, mail and web apps · 1');
    expect(el.textContent).toContain('Review individually · 1');
    expect(el.querySelectorAll('button:not(.pick)').length).toBe(0);
  });

  function render(d: SensorDetail, history: HistorySeries[] = []) {
    return renderPage(SensorPage, (c) => {
      c.expectOne(`/api/v1/sensors/${d.name}`).flush(d);
      c.expectOne(`/api/v1/sensors/${d.name}/series?days=30`).flush(history);
    }, { name: d.name });
  }
});
