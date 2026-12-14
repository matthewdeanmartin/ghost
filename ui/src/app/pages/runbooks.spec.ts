import { renderPage } from '../testing';
import { RunbooksPage } from './runbooks';

it('opens WinGet guidance without a service request or installer', async () => {
  const {el,http}=await renderPage(RunbooksPage,c=>c.expectOne('/api/v1/runbooks').flush([]),{sensor:'winget_outdated'});
  expect(el.querySelector('details')?.open).toBe(true);
  expect(el.textContent).toContain('winget upgrade --id PACKAGE_ID --exact --source SOURCE');
  expect(el.textContent).not.toContain('no associated service repair');
  expect(el.querySelector('button')).toBeNull();
  http.verify();
});
