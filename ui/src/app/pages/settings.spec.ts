import { WRITE_HEADER } from '../api/types';
import { finish, renderPage, settle } from '../testing';
import { SettingsPage } from './settings';

it('saves one switch and displays the state from the server', async () => {
  const desktop = { id: 'desktop', enabled: false, unavailable: '' };
  const { el, f, http } = await renderPage(SettingsPage, c => {
    c.expectOne('/api/v1/settings').flush([desktop]);
    c.match('/api/v1/settings/cloud').forEach(r=>r.flush({available:false,mode:'local',expenses:{calls:0}}));
    c.match('/api/v1/hive').forEach(r=>r.flush({jobs:[]}));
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
  http.match('/api/v1/hive').forEach(r => r.flush({jobs:[]}));
  await finish(f);
  expect(el.querySelector('button[role="switch"]')?.getAttribute('aria-checked')).toBe('true');
  http.verify();
});

it('clears saved secrets and shows estimates even in local mode', async () => {
  const view = {available:true,ready:false,mode:'local',provider:'luna',hired:false,
    expenses:{calls:3,help:1,input:40,output:8,unknown:1,total:.012,month:.011}};
  const {el,f,http} = await renderPage(SettingsPage,c=>{
    c.expectOne('/api/v1/settings').flush([]);
    c.expectOne('/api/v1/settings/cloud').flush(view);
    c.expectOne('/api/v1/hive').flush({jobs:[]});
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
  http.expectOne('/api/v1/hive').flush({jobs:[]});
  await finish(f);
  const pick=(name:string,value:string)=>{
    const radio=el.querySelector<HTMLInputElement>(`input[name=${name}][value=${value}]`)!;
    radio.checked=true;radio.dispatchEvent(new Event('change'));f.detectChanges();
  };
  expect(el.querySelector('input[name=provider]')).toBeNull();
  pick('help','local-first');
  expect(el.querySelector('input[name=provider]')).not.toBeNull();
  pick('home','cloud');
  expect(el.querySelector('input[name=help]')).toBeNull();
  pick('provider','haiku');
  expect(el.textContent).toContain('Claude Sonnet');
  Array.from(el.querySelectorAll('button')).find(b=>b.textContent?.trim()==='Save')!.click();
  const req=http.expectOne('/api/v1/settings/cloud/set');
  expect(req.request.body).toEqual({action:'policy',mode:'cloud',provider:'haiku',key:''});
  req.flush({ok:true});
  await settle(f);
  http.expectOne('/api/v1/settings/cloud').flush({...view,mode:'cloud',provider:'haiku',ready:true});
  http.expectOne('/api/v1/hive').flush({jobs:[]});
  await finish(f);
  http.verify();
});

it('offers no second opinion while a caretaker is hired', async () => {
  const {el} = await renderPage(SettingsPage,c=>{
    c.expectOne('/api/v1/settings').flush([]);
    c.expectOne('/api/v1/settings/cloud').flush({available:true,ready:true,hired:true,mode:'local',provider:'luna',expenses:{calls:0}});
    c.expectOne('/api/v1/hive').flush({jobs:[{name:'Recommending books',who:'The caretaker',model:'luna',sends:'Your genre',why:''}]});
  });
  expect(el.querySelector('input[name=help]')).toBeNull();
  expect(el.querySelector('input[name=provider]')).toBeNull();
  expect(el.textContent).toContain('The caretaker reads every gauge itself');
  expect(el.querySelector('g-who')?.textContent).toContain('Your genre');
});
