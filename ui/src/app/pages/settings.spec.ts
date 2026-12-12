import { WRITE_HEADER } from '../api/types';
import { finish, renderPage, settle } from '../testing';
import { SettingsPage } from './settings';

it('saves one switch and displays the state from the server', async () => {
  const desktop = { id: 'desktop', enabled: false, unavailable: '' };
  const { el, f, http } = await renderPage(SettingsPage, c =>
    c.expectOne('/api/v1/settings').flush([desktop]));
  const toggle = el.querySelector<HTMLButtonElement>('button[role="switch"]')!;
  expect(toggle.getAttribute('aria-checked')).toBe('false');
  toggle.click();
  const save = http.expectOne('/api/v1/settings/set');
  expect(save.request.method).toBe('POST');
  expect(save.request.headers.get(WRITE_HEADER)).toBe('1');
  expect(save.request.body).toEqual({ id: 'desktop', state: 'on' });
  save.flush({ ok: true });
  await settle(f);
  http.expectOne('/api/v1/settings').flush([{ ...desktop, enabled: true }]);
  await finish(f);
  expect(el.querySelector('button[role="switch"]')?.getAttribute('aria-checked')).toBe('true');
  http.verify();
});
