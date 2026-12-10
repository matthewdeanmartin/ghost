import { SensorDetail } from '../api/types';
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

  function render(d: SensorDetail) {
    return renderPage(SensorPage, (c) => c.expectOne(`/api/v1/sensors/${d.name}`).flush(d), { name: d.name });
  }
});
