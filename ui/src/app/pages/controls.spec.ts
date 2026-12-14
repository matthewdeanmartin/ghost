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
  expect(el.querySelectorAll('select').length).toBe(0);
  click(el,'my letter.pdf');
  f.detectChanges();
  click(el,'Include normal');
  const post=http.expectOne('/api/v1/harness/backup');
  expect(post.request.body).toEqual({action:'include-normal',device:'',group:'one'});
  post.flush({ok:true});
  await settle(f);
  http.expectOne('/api/v1/harness/backups').flush(page);
  await finish(f);
  http.verify();
});

it('keeps a suggested password volume high-only and requires matching input', async () => {
  const page={coverage:{groups:[]},volumes:[{id:'token',drive:'USB',suggestion:'Travel',priority:'high',protection:'password'}]};
  const {el,f,http}=await renderPage(BackupsPage,c => c.expectOne('/api/v1/harness/backups').flush(page));
  click(el,'Use USB');
  f.detectChanges();
  expect(el.textContent).not.toContain('Confirm readable');
  const fields=el.querySelectorAll<HTMLInputElement>('input[type=password]');
  fields[0].value='fictional example';
  click(el,'Confirm password');
  http.expectNone('/api/v1/harness/backup');
  fields[1].value=fields[0].value;
  click(el,'Confirm password');
  const req=http.expectOne('/api/v1/harness/backup');
  expect(req.request.body).toMatchObject({action:'password',priority:'high',device:'token',password:'fictional example'});
  expect(fields[0].value).toBe('');
  req.flush({ok:true});
  await settle(f);
  http.expectOne('/api/v1/harness/backups').flush(page);
  await finish(f);
  http.verify();
});

it('targets the selected repository and the reviewed list revision', async () => {
  const page={enrolled:true,repository:'a',destinations:[{id:'a',name:'Desk'},{id:'b',name:'Travel'}],
    coverage:{groups:[{id:'x',folder:'Desktop',kind:'Documents',choice:'review',items:[{id:'file',name:'note.docx',proposed:true,bytes:10}]}],scanned:'2026-01-01',revision:'seen'}};
  const {el,f,http}=await renderPage(BackupsPage,c=>c.expectOne('/api/v1/harness/backups').flush(page));
  click(el,'Travel');
  await settle(f);
  http.expectOne('/api/v1/harness/backups?repository=b').flush({...page,repository:'b',encrypted:true,password:true});
  await settle(f);
  click(el,'Approve all suggested');
  const req=http.expectOne('/api/v1/harness/backup');
  expect(req.request.body).toMatchObject({repository:'b',action:'approve-list',group:'seen'});
  req.flush({ok:true});
  await settle(f);
  http.expectOne('/api/v1/harness/backups?repository=b').flush({...page,repository:'b'});
  await finish(f);
  http.verify();
});

it('summarizes a thousand files across folders before the searchable list', async () => {
  const groups = ['Desktop','Documents'].map(folder=>({
    id:folder,folder,kind:'Images',choice:'review',policy:'',
    items:Array.from({length:510},(_,i)=>({id:folder+i,name:folder+i+'.png',bytes:512,proposed:i===1}))
  }));
  const page={enrolled:true,repository:'desk',coverage:{groups,scanned:'2026-01-01',revision:'seen'}};
  const {el,f,http}=await renderPage(BackupsPage,c=>c.expectOne('/api/v1/harness/backups').flush(page));
  expect(el.querySelectorAll('.category').length).toBe(1);
  expect(el.querySelectorAll('.file').length).toBe(1020);
  expect(el.querySelectorAll('#household details,#file-list details,select,.exception').length).toBe(0);
  expect(el.textContent).toContain('Approve all suggested (2)');
  const input=el.querySelector<HTMLInputElement>('input[type=search]')!;
  input.value='documents123';
  input.dispatchEvent(new Event('input'));
  f.detectChanges();
  expect(el.querySelectorAll('.file').length).toBe(1);
  click(el,'Documents123.png');
  f.detectChanges();
  expect(el.querySelectorAll('.exception').length).toBe(1);
  click(el.querySelector<HTMLElement>('.category')!,'Exclude');
  const req=http.expectOne('/api/v1/harness/backup');
  expect(req.request.body).toMatchObject({repository:'desk',action:'category-skip',group:'Images',revision:'seen'});
  req.flush({ok:true});
  await settle(f);
  http.expectOne('/api/v1/harness/backups').flush({...page,coverage:{...page.coverage,groups:groups.map(g=>({...g,policy:'skip'}))}});
  await finish(f);
  expect(el.textContent).toContain('Approve all suggested (0)');
  expect(el.querySelector('.file')?.textContent).toContain('Excluded');
  http.verify();
});

it('runs identity and file backup without asking again when Windows remembers the password', async () => {
  const page={enrolled:true,connected:true,password:true,encrypted:true,remembered:true,automatic:false,
    repository:'travel',drive:'USB',history:[{id:'i',when:'2026-01-01T09:00:00Z',files:5,memory:true,bytes:1234,changed:5}],
    contents:{files:0,versions:0,bytes:69498,partial:false},coverage:{groups:[]},destinations:[{id:'travel',name:'Travel',connected:true,result:'unchanged'}],
    result:'unchanged',lastCheck:'2026-01-01T12:00:00Z'};
  const {el,f,http}=await renderPage(BackupsPage,c=>c.expectOne('/api/v1/harness/backups').flush(page));
  expect(el.textContent).not.toContain('unchanged');
  expect(el.textContent).toContain('identity files matched the last snapshot');
  expect(el.textContent).not.toContain('Copy next batch');
  expect(el.textContent).not.toContain('Destination passphrase');
  expect(el.textContent).toContain('Windows remembers');
  expect(el.textContent).toContain('No household files saved here yet');
  expect(el.textContent).toContain('1 identity snapshot');
  expect(el.textContent).toContain('67.9 KiB in backups');
  click(el,'Back up now');
  const req=http.expectOne('/api/v1/harness/backup');
  expect(req.request.body).toEqual({action:'now',repository:'travel',device:'',group:''});
  req.flush({ok:true});
  await settle(f);
  http.expectOne('/api/v1/harness/backups').flush({...page,manual:{running:true,message:'Copying files',copied:48,remaining:8}});
  await finish(f);
  expect(el.textContent).toContain('48');
  expect(el.textContent).toContain('8 remaining');
  expect(el.querySelector<HTMLButtonElement>('.run-now')?.disabled).toBe(true);
  http.verify();
});
