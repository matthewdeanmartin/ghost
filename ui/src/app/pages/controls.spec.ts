import { finish, renderPage, settle } from '../testing';
import { PickerPage } from './picker';
import { BackupsPage } from './backups';
import { WRITE_HEADER } from '../api/types';

function click(el: HTMLElement, text: string) {
  const b = Array.from(el.querySelectorAll('button')).find(x => x.textContent?.includes(text));
  expect(b?.disabled).toBe(false);
  b!.click();
}

it('confirms a switch against the last observed resident and refreshes', async () => {
  const model = { resident:'one', machine:'fixture', choices:[
    {id:'one', name:'First', installed:true}, {id:'two', name:'Second', installed:true}
  ]};
  const { el, f, http } = await renderPage(PickerPage, c =>
    c.expectOne('/api/v1/harness/picker').flush(model));
  click(el,'Choose Second');
  f.detectChanges();
  http.expectNone('/api/v1/harness/switch');
  click(el,'Switch now');
  const switcher = http.expectOne('/api/v1/harness/switch');
  expect(switcher.request.headers.get(WRITE_HEADER)).toBe('1');
  expect(switcher.request.body).toEqual({id:'two',resident:'one'});
  switcher.flush({ok:true});
  await settle(f);
  http.expectOne('/api/v1/harness/picker').flush({...model,resident:'two'});
  await finish(f);
  expect(el.textContent).toContain('Choose First');
  http.verify();
});

it('confirms the device and keeps daily backup separate from enrollment', async () => {
  const { el, f, http } = await renderPage(BackupsPage, c =>
    c.expectOne('/api/v1/harness/backups').flush({coverage:{groups:[]},volumes:[{id:'token',drive:'USB',freeMiB:42}]}));
  click(el,'Use USB');
  f.detectChanges();
  http.expectNone('/api/v1/harness/backup');
  click(el,'Confirm readable backup');
  const enroll = http.expectOne('/api/v1/harness/backup');
  expect(enroll.request.body).toEqual({action:'enroll',device:'token',group:''});
  expect(enroll.request.headers.get(WRITE_HEADER)).toBe('1');
  enroll.flush({ok:true});
  await settle(f);
  http.expectOne('/api/v1/harness/backups').flush({coverage:{groups:[]},enrolled:true,connected:false,automatic:false});
  await finish(f);
  expect(el.textContent).toContain('Scheduled backups off');
  expect(el.textContent).not.toContain('identity-recovery.key');
  expect(Array.from(el.querySelectorAll('button')).find(b => b.textContent?.includes('Back up'))?.disabled).toBe(true);
  http.verify();
});

it('keeps encryption opt-in and prevents plaintext copying on encrypted drives', async () => {
  const { el, f, http } = await renderPage(BackupsPage, c =>
    c.expectOne('/api/v1/harness/backups').flush({coverage:{groups:[]},volumes:[{id:'token',drive:'USB',freeMiB:42}]}));
  const checkbox = el.querySelector<HTMLInputElement>('input[type=checkbox]')!;
  expect(checkbox.checked).toBe(false);
  checkbox.click();
  f.detectChanges();
  click(el,'Use USB');
  f.detectChanges();
  click(el,'Confirm encrypted backup');
  const enroll = http.expectOne('/api/v1/harness/backup');
  expect(enroll.request.body.action).toBe('encrypt');
  enroll.flush({ok:true});
  await settle(f);
  http.expectOne('/api/v1/harness/backups').flush({enrolled:true,encrypted:true,coverage:{groups:[]}});
  await finish(f);
  expect(el.textContent).toContain('identity-recovery.key');
  expect(el.textContent).not.toContain('Copy next batch');
  http.verify();
});

it('selects individual downloads using opaque IDs', async () => {
  const page = {enrolled:true,connected:true,coverage:{scanned:'2026-01-01',groups:[
    {id:'g',folder:'Downloads',kind:'Documents',choice:'review',items:[{id:'one',bytes:64,name:'my letter.pdf',choice:''}]}
  ]}};
  const { el, f, http } = await renderPage(BackupsPage, c =>
    c.expectOne('/api/v1/harness/backups').flush(page));
  expect(el.textContent).not.toContain('Include current and future');
  const choice = el.querySelector('select')!;
  choice.value='include';
  choice.dispatchEvent(new Event('change'));
  const post=http.expectOne('/api/v1/harness/backup');
  expect(post.request.body).toEqual({action:'include',device:'',group:'one'});
  post.flush({ok:true});
  await settle(f);
  http.expectOne('/api/v1/harness/backups').flush(page);
  await finish(f);
  http.verify();
});
