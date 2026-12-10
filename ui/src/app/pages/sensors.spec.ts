import { renderPage } from '../testing';
import { SensorsPage } from './sensors';

describe('Sensors page', () => {
  it('links each sensor to its own page', async () => {
    const { el } = await renderPage(SensorsPage, (c) => c.expectOne('/api/v1/sensors').flush({
      sensors: [{ sensor: 'disk', readings: 4, failures: 0, lastSeen: '2026-12-09T15:20:36Z', lastOk: true }],
    }));
    expect(el.textContent).toContain('Every sensor the ghost reads, whether its last reading worked, and how often it fails.');
    expect(el.querySelector('td a')?.getAttribute('href')).toBe('/observe/sensors/disk');
  });
});
