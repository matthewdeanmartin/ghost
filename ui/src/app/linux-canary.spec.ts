import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { LinuxCanary } from './linux-canary';

it('shows the canary, job decisions and selected Linux readings without polling chat', async () => {
  TestBed.configureTestingModule({ imports: [LinuxCanary], providers: [provideHttpClient(), provideHttpClientTesting()] });
  const f = TestBed.createComponent(LinuxCanary);
  const api = TestBed.inject(HttpTestingController);
  TestBed.tick();
  api.expectOne('/api/v1/shell').flush({ avatar: 'Ser Horse' });
  api.expectOne('/api/v1/overview').flush({
    runs: 1, readings: 3, findingsTotal: 0, recentRuns: [{ trigger: 'schedule', outcome: 'ok' }],
    findings: [], plan: [
      { job: 'sensor/linux_memory', state: 'done', reason: 'observed' },
      { job: 'sensor/linux_thermal', state: 'deferred', reason: 'unavailable' },
    ],
  });
  api.expectOne('/api/v1/sensors/linux_cpu').flush({ readings: [{ id: 1, ok: true, payload: 'BusyPercent' }] });
  await f.whenStable();
  f.detectChanges();
  const el: HTMLElement = f.nativeElement;
  expect(el.textContent).toContain('CANARY');
  expect(el.textContent).toContain('Ser Horse');
  expect(el.textContent).toContain('BusyPercent');
  const buttons = el.querySelectorAll('section button');
  expect(buttons[1].hasAttribute('disabled')).toBe(true);
  (buttons[0] as HTMLButtonElement).click();
  TestBed.tick();
  api.expectOne('/api/v1/sensors/linux_memory').flush({ readings: [{ id: 2, ok: true, payload: 'AvailableKiB' }] });
  await f.whenStable();
  f.detectChanges();
  expect(el.textContent).toContain('AvailableKiB');
  api.verify();
});
