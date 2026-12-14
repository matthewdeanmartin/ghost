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
    c.expectOne('/api/v1/harness/backups').flush({volumes:[{id:'token',drive:'USB',freeMiB:42}]}));
  click(el,'Use USB');
  f.detectChanges();
  http.expectNone('/api/v1/harness/backup');
  click(el,'Confirm enrollment');
  const enroll = http.expectOne('/api/v1/harness/backup');
  expect(enroll.request.body).toEqual({action:'enroll',device:'token'});
  expect(enroll.request.headers.get(WRITE_HEADER)).toBe('1');
  enroll.flush({ok:true});
  await settle(f);
  http.expectOne('/api/v1/harness/backups').flush({enrolled:true,connected:false,automatic:false});
  await finish(f);
  expect(el.textContent).toContain('Daily backup off');
  expect(el.textContent).toContain('identity-recovery.key');
  expect(Array.from(el.querySelectorAll('button')).find(b => b.textContent?.includes('Back up'))?.disabled).toBe(true);
  http.verify();
});
