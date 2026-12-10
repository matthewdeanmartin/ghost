import { HistorySeries, SensorDetail } from '../api/types';
import { renderPage } from '../testing';
import { SensorPage } from './sensor';

describe('Sensor page', () => {
  it('says so, verbatim, when there is nothing', async () => {
    const d: SensorDetail = { name: 'cpu_load', tier: '0: every wake-up', rules: [], readings: [], findings: [] };
    const { el } = await render(d);
    const t = el.textContent ?? '';
    expect(t).toContain('No rule speaks for this sensor: when it is interesting, a small model judges it.');
    expect(t).toContain('No readings yet.');
    expect(t).toContain('It has never produced a finding.');
    expect([...el.querySelectorAll('h2')].map((h) => h.textContent)).toEqual(
      ['How the ghost reads it', 'Recent readings', 'Its findings']);
  });

  it('shows its rules and readings, flattened', async () => {
    const d: SensorDetail = {
      name: 'disk', tier: '0: every wake-up',
      rules: [{ id: 'disk.low', knows: 'Windows needs room.' }],
      readings: [{ id: 1, runId: 'r', takenAt: '2026-12-09T15:20:36Z', ok: true, err: '', severity: 'info',
        summary: 'C: 70 GB free of 500 GB', payload: '  volumes: free gb 70\n' }],
      findings: [],
    };
    const { el } = await render(d);
    expect(el.querySelector('.rules')?.textContent).toContain('disk.low: Windows needs room.');
    expect(el.querySelector('.readings summary')?.textContent).toBe('C: 70 GB free of 500 GB');
    expect(el.querySelector('pre.flat')?.textContent).toContain('free gb 70');
  });

  it('shows the warning line and the same measurements in the history table', async () => {
    const points = [
      { at: '2026-12-01T01:00:00Z', value: 62 },
      { at: '2026-12-01T02:00:00Z', value: 85 },
      { at: '2026-12-02T01:00:00Z', value: 91 },
    ];
    const { el, f } = await render({ name: 'memory', tier: '0', rules: [], readings: [], findings: [] },
      [{ label: 'Memory commit', unit: '%', warning: 90, warningLabel: 'Warning at', points }]);
    expect(el.querySelector('line[stroke-dasharray]')).toBeTruthy();
    const targets = [...el.querySelectorAll<SVGCircleElement>('circle.hit')];
    expect(targets.map(p => p.textContent)).toEqual(points.map(p => `${p.at} · ${p.value} %`));
    expect(Number(targets[1].getAttribute('cx'))).toBeLessThan(100);
    const details = el.querySelector<HTMLDetailsElement>('g-spark details')!;
    details.open = true;
    details.dispatchEvent(new Event('toggle'));
    f.detectChanges();
    expect([...details.querySelectorAll('td')].map(x => x.textContent)).toEqual(points.flatMap(p => [p.at, `${p.value} %`]));
  });

  function render(d: SensorDetail, history: HistorySeries[] = []) {
    return renderPage(SensorPage, (c) => {
      c.expectOne(`/api/v1/sensors/${d.name}`).flush(d);
      c.expectOne(`/api/v1/sensors/${d.name}/series?days=30`).flush(history);
    }, { name: d.name });
  }
});
