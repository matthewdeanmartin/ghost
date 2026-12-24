import { HttpTestingController } from '@angular/common/http/testing';
import { WRITE_HEADER } from '../api/types';
import { finish, renderPage, settle } from '../testing';
import { CaretakerMemoryPage, CharterPage, JobPage, NotebookPage } from './caretaker';
import { ChangesPage } from './changes';

const url = '/api/v1/ghost/caretaker';
const hive = '/api/v1/hive';
const empty = { available: true, ready: true, hired: false, model: 'openai/gpt-6-luna', yearly: 5, spent: 0.25, charter: 'Look after it.', visits: [], memories: [], room: 60 };
const page = { id: 1, runId: 'r', at: '2030-01-02T03:04:05Z', model: 'openai/gpt-6-luna', facts: 90, claims: [{ says: 'Low.', facts: ['Q: has 9 GB.'] }],
  offers: [], notebook: 'Watched the disk.', watch: ['Q:'], forGhost: '', saw: [], dropped: ['A new memory was empty.'] };

const jobs = (c: HttpTestingController) => c.expectOne(hive).flush({ hired: false, small: true, weights: 3.4, local: 'g', bees: [], zombies: [], recent: [],
  jobs: [{ name: 'Recommending books', who: 'A bee', model: 'g', sends: '', why: '' }] });

it('has the letter and the charter on the page', async () => {
  const visits = [{ ...page, letter: 'Clear the cache.' }, { ...page, id: 2, letter: '', claims: [] }];
  const { el } = await renderPage(NotebookPage, c => c.expectOne(url).flush({ ...empty, hired: true, visits }));
  expect(el.textContent).toContain('Clear the cache.');
  expect(el.textContent).toContain('Q: has 9 GB.');
  expect(el.textContent).toContain('A new memory was empty.');
  expect(el.textContent).toContain('Looked, and sent no letter.');
});

it('shows the charter', async () => {
  const { el } = await renderPage(CharterPage, c => c.expectOne(url).flush(empty));
  expect(el.textContent).toContain('Look after it.');
});

it('keeps a memory and puts one away', async () => {
  const memory = { id: 7, about: 'house', body: 'Fills from the cache.', by: 'luna', runId: 'r', at: '2030-01-02T03:04:05Z', putAwayAt: '', putAwayBy: '' };
  const { el, f, http } = await renderPage(CaretakerMemoryPage, c => c.expectOne(url).flush({ ...empty, memories: [memory] }));
  expect(el.textContent).toContain('1 of 60 in use');
  const box = el.querySelector('textarea')!;
  box.value = ' Short letters. ';
  el.querySelector<HTMLButtonElement>('form button')!.click();
  const keep = http.expectOne('/api/v1/caretaker/memory/set');
  expect(keep.request.headers.get(WRITE_HEADER)).toBe('1');
  expect(keep.request.body).toEqual({ action: 'keep', about: 'person', body: 'Short letters.' });
  keep.flush({ ok: true });
  await settle(f);
  http.expectOne(url).flush({ ...empty, memories: [memory] });
  await finish(f);
  expect(box.value).toBe('');
  Array.from(el.querySelectorAll('button')).find(b => b.textContent === 'Put away')!.click();
  const away = http.expectOne('/api/v1/caretaker/memory/set');
  expect(away.request.body).toEqual({ action: 'put_away', id: '7' });
  away.flush({ ok: true });
  await settle(f);
  http.expectOne(url).flush({ ...empty, memories: [{ ...memory, putAwayAt: '2030-01-03T03:04:05Z', putAwayBy: 'you' }] });
  await finish(f);
  expect(el.textContent).toContain('0 of 60 in use');
  expect(el.textContent).toContain('put away Jan');
  http.verify();
});

it('hires with a limit and dismisses, and the jobs follow', async () => {
  const { el, f, http } = await renderPage(JobPage, c => { c.expectOne(url).flush(empty); jobs(c); });
  const button = (label: string) => Array.from(el.querySelectorAll('button')).find(b => b.textContent?.trim() === label);
  expect(el.textContent).toContain('Nobody holds the job');
  expect(el.textContent).toContain('USD 0.2500 of USD 5.00');
  el.querySelector<HTMLInputElement>('input[type=number]')!.value = '3';
  button('Hire')!.click();
  const hire = http.expectOne(url + '/set');
  expect(hire.request.headers.get(WRITE_HEADER)).toBe('1');
  expect(hire.request.body).toEqual({ hired: 'yes', yearly: '3' });
  hire.flush({ ok: true });
  await settle(f);
  http.expectOne(url).flush({ ...empty, hired: true, yearly: 3 });
  jobs(http);
  await finish(f);
  expect(el.textContent).toContain('On duty');
  // Changing the limit keeps the caretaker.
  el.querySelector<HTMLInputElement>('input[type=number]')!.value = '4';
  button('Change the limit')!.click();
  const change = http.expectOne(url + '/set');
  expect(change.request.body).toEqual({ hired: 'yes', yearly: '4' });
  change.flush('the yearly budget must be a number', { status: 400, statusText: 'Bad Request' });
  await settle(f);
  http.expectOne(url).flush({ ...empty, hired: true });
  jobs(http);
  await finish(f);
  expect(el.querySelector('[role=alert]')?.textContent).toContain('yearly budget');
  button('Dismiss')!.click();
  const dismiss = http.expectOne(url + '/set');
  expect(dismiss.request.body.hired).toBe('no');
  dismiss.flush({ ok: true });
  await settle(f);
  http.expectOne(url).flush(empty);
  jobs(http);
  await finish(f);
  http.verify();
});

it('lets the hire come before the key', async () => {
  const { el } = await renderPage(JobPage, c => { c.expectOne(url).flush({ ...empty, ready: false, hired: true }); jobs(c); });
  expect(el.textContent).toContain('Hired, waiting for a key');
  expect(el.textContent).not.toContain('On duty');
});

it('asks again when the range changes', async () => {
  const body = { days: 7, from: '2030-01-01T00:00:00Z', to: '2030-01-08T00:00:00Z', watched: ['disk'],
    changes: Array.from({ length: 30 }, (_, i) => ({ sensor: 'disk', kind: 'shrank', text: 'Change ' + i + '.', from: '2030-01-01T00:00:00Z', to: '2030-01-08T00:00:00Z' })) };
  const { el, f, http } = await renderPage(ChangesPage, c => c.expectOne('/api/v1/observe/changes?days=7').flush(body));
  expect(el.querySelectorAll('li').length).toBe(25);
  Array.from(el.querySelectorAll('button')).find(b => b.textContent?.includes('Show all 30'))!.click();
  await settle(f);
  expect(el.querySelectorAll('li').length).toBe(30);
  Array.from(el.querySelectorAll('button')).find(b => b.textContent?.includes('A month'))!.click();
  await settle(f);
  http.expectOne('/api/v1/observe/changes?days=30').flush({ ...body, days: 30, changes: [] });
  await finish(f);
  expect(el.textContent).toContain('Nothing Ghost compares is different.');
  http.verify();
});
