import { finish, renderPage, settle } from '../testing';
import { GardenPage } from './garden';
import { WRITE_HEADER } from '../api/types';

it('keeps replay separate from the operator switch', async () => {
  const state = { pots:[], count:0, visits:[] };
  const {el, f, http} = await renderPage(GardenPage, c =>
    c.expectOne('/api/v1/ghost/garden').flush({enabled:false,state,guesses:[],record:"no guess has been settled yet."}));
  const click = (label:string) => {
    Array.from(el.querySelectorAll('button')).find(b => b.textContent?.trim()===label)!.click();
    f.detectChanges();
  };
  click('Replay Granite’s garden experiments');
  expect(el.querySelector('figcaption')?.textContent).toContain('flower sketch');
  expect(el.textContent).toContain('In bloom');
  expect(el.querySelectorAll('.labels strong').length).toBe(3);
  const search = el.querySelector<HTMLInputElement>('input[type=search]')!;
  search.value='wind';
  search.dispatchEvent(new Event('input'));
  f.detectChanges();
  expect(el.querySelectorAll('.notebook article').length).toBe(1);
  expect(el.textContent).toContain('Seeds can travel by wind.');
  click('All moves');
  expect(el.querySelector<HTMLInputElement>('input[type=search]')?.value).toBe('');
  click('1');
  expect(el.textContent).toContain('poppy watered.');
  http.verify();
  click('Back to garden');
  click('Allow visits');
  const post = http.expectOne('/api/v1/ghost/garden/set');
  expect(post.request.headers.get(WRITE_HEADER)).toBe('1');
  expect(post.request.body).toEqual({action:'enable'});
  post.flush({ok:true});
  await settle(f);
  http.expectOne('/api/v1/ghost/garden').flush({enabled:true,state,guesses:[],record:"no guess has been settled yet."});
  await finish(f);
  expect(el.textContent).toContain('Pause visits');
  http.verify();
});
