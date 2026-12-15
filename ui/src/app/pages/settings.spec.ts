import { WRITE_HEADER } from '../api/types';
import { finish, renderPage, settle } from '../testing';
import { SettingsPage } from './settings';

it('saves one switch and displays the state from the server', async () => {
  const desktop = { id: 'desktop', enabled: false, unavailable: '' };
  const { el, f, http } = await renderPage(SettingsPage, c => {
    c.expectOne('/api/v1/settings').flush([desktop]);
    c.match('/api/v1/settings/cloud').forEach(r=>r.flush({available:false,mode:'local',expenses:{calls:0}}));
  });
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

it('clears saved secrets and shows estimates even in local mode', async () => {
  const view = {available:true,ready:false,mode:'local',provider:'luna',
    expenses:{calls:3,help:1,input:40,output:8,unknown:1,total:.012,month:.011}};
  const {el,f,http} = await renderPage(SettingsPage,c=>{
    c.expectOne('/api/v1/settings').flush([]);
    c.expectOne('/api/v1/settings/cloud').flush(view);
  });
  expect(el.textContent).toContain('USD 0.012000');
  const input=el.querySelector<HTMLInputElement>('input[type=password]')!;
  input.value='fake-test-value';
  el.querySelector<HTMLButtonElement>('button[type=submit]')!.click();
  expect(input.value).toBe('');
  const key=http.expectOne('/api/v1/settings/cloud/set');
  expect(key.request.headers.get(WRITE_HEADER)).toBe('1');
  expect(key.request.body.key).toBe('fake-test-value');
  key.flush({ok:true});
  await settle(f);
  http.expectOne('/api/v1/settings/cloud').flush({...view,ready:true});
  await finish(f);
  const [route,provider]=el.querySelectorAll('select');
  route.value='cloud';route.dispatchEvent(new Event('change'));f.detectChanges();
  provider.value='haiku';provider.dispatchEvent(new Event('change'));f.detectChanges();
  expect(el.textContent).toContain('Claude Sonnet');
  Array.from(el.querySelectorAll('button')).find(b=>b.textContent?.includes('Apply routing'))!.click();
  const req=http.expectOne('/api/v1/settings/cloud/set');
  expect(req.request.body).toEqual({action:'policy',mode:'cloud',provider:'haiku',key:''});
  req.flush({ok:true});
  await settle(f);
  http.expectOne('/api/v1/settings/cloud').flush({...view,mode:'cloud',provider:'haiku',ready:true});
  await finish(f);
  http.verify();
});
