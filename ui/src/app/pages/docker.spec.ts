import { TestBed } from '@angular/core/testing';
import { DockerPage as Page } from '../api/types';
import { renderPage } from '../testing';
import { DockerPage } from './docker';

const empty: Page = {
  desktop: { takenAt: '', appRunning: false, engine: '', engineErr: '', desktopVersion: '', resourceSaver: false,
    clientVersion: '', clientPath: '', bundledCli: '', cliShadowed: false, signatures: [], unknown: [] },
  containers: { takenAt: '', daemonDown: false, running: 0, stopped: 0, unhealthy: 0, list: [], hidden: 0 },
  immich: { configured: false, takenAt: '', up: 0, answering: false, version: '', latest: '', exposed: false, dockerDown: false },
  calibre: { configured: false, takenAt: '', up: 0, answering: false, version: '', latest: '', exposed: false, dockerDown: false },
  disk: { takenAt: '', daemonDown: false, imagesGb: 0, volumesGb: 0, buildCacheGb: 0 },
  actions: [],
};
const at = '2026-12-09T15:20:36Z';

describe('Docker page', () => {
  it('says so, verbatim, when there is nothing', async () => {
    const { el } = await render(empty);
    expect(el.querySelectorAll('.empty').length).toBeGreaterThanOrEqual(3);
    expect(el.textContent).toContain('No reading yet.');
    expect(el.textContent).toContain('The ghost has not touched Docker in the last 30 days.');
    expect(el.querySelector('.immich')).toBeNull();
  });

  it('shows a hung engine, Resource Saver, the old CLI and what the ghost did', async () => {
    const { el } = await render({
      ...empty,
      desktop: { ...empty.desktop, takenAt: at, appRunning: true, engine: 'unreachable', resourceSaver: true,
        desktopVersion: '4.99.0', clientVersion: '20.10.10', clientPath: 'X', bundledCli: '29.9.3', cliShadowed: true,
        signatures: [{ id: 'pause_failed', count: 2, first: at, last: at }] },
      containers: { ...empty.containers, takenAt: at, daemonDown: true },
      immich: { ...empty.immich, configured: true, takenAt: at, up: 3, answering: true, exposed: true },
      actions: [{ at, action: 'restart_docker_desktop', summary: 'restart Docker Desktop', state: 'by the ghost',
        note: 'restarted Docker Desktop and its VM', findingBody: 'The engine stopped answering.',
        outcome: 'worked', evidence: 'the engine answers' }],
    });
    const t = el.textContent ?? '';
    expect(t).toContain('engine: not answering (the app is up)');
    expect(el.querySelector('.saver')?.textContent).toBe("Resource Saver paused and hung Docker's VM on 2026-12-10; the ghost watches for it.");
    expect(el.querySelector('.shadowed')?.textContent).toBe('Older than the 29.9.3 Docker Desktop ships.');
    expect(el.querySelector('.sigs')?.textContent).toContain('Resource Saver pause failed');
    expect(el.querySelector('.unknown-none')?.textContent).toBe('None.');
    expect(t).toContain('Docker is not running.');
    expect(el.querySelector('.exposed')?.textContent).toBe("Port 2283 is open to the network. To keep it on this laptop, change its ports line to '127.0.0.1:2283:2283'.");
    expect(el.querySelector('.did')?.textContent).toContain('by the ghost');
    expect(el.querySelector('.did g-outcome')?.textContent?.replace(/\s+/g, ' ').trim()).toBe('worked the engine answers');
  });

  it('names the other engine states', async () => {
    for (const [engine, words] of [['ok', 'answering'], ['down', 'not running'], ['error', 'error: boom']]) {
      const { el } = await render({ ...empty, desktop: { ...empty.desktop, takenAt: at, engine, engineErr: 'boom' } });
      expect(el.textContent).toContain(`engine: ${words}`);
      TestBed.resetTestingModule();
    }
  });

  function render(p: Page) {
    return renderPage(DockerPage, (c) => c.expectOne('/api/v1/docker').flush(p));
  }
});
