import { renderPage } from '../testing';
import { RunbooksPage } from './runbooks';

it('opens WinGet guidance without a service request or installer', async () => {
  const {el,http}=await renderPage(RunbooksPage,c=>c.expectOne('/api/v1/runbooks').flush([]),{sensor:'winget_outdated'});
  expect(el.querySelector('section h2')?.textContent).toBe('Review available app updates');
  expect(el.textContent).toContain('winget upgrade --id PACKAGE_ID --exact --source SOURCE');
  expect(el.textContent).not.toContain('no associated service repair');
  expect(el.querySelector('button')).toBeNull();
  http.verify();
});

it('shows one runbook at a time, chosen by address', async () => {
  const flow = (action: string) => ({ unavailable: '', workflow: { action, title: 'Fix ' + action, problem: 'It broke: ' + action, sensor: 's', related: [],
    rule: '', guard: '', healthy: '', repair: '', verify: '' } });
  const {el} = await renderPage(RunbooksPage, c => c.expectOne('/api/v1/runbooks').flush([flow('one'), flow('two')]), {runbook: 'two'});
  expect([...el.querySelectorAll('nav a')].map(a => a.textContent)).toEqual(['Review app updates', 'Fix one', 'Fix two']);
  expect(el.querySelectorAll('section').length).toBe(1);
  expect(el.textContent).toContain('It broke: two');
});
