import { MailPage as Page } from '../api/types';
import { renderPage } from '../testing';
import { HelpThunderbirdPage } from './help';
import { MailPage } from './self';

describe('Help: Thunderbird', () => {
  it('says not yet, says why, and sends you to the mail page', async () => {
    const { el } = await renderPage(HelpThunderbirdPage,
      (c) => c.expectOne('/api/v1/mail').flush({ dir: 'X:/state/mail', letters: [] } as Page));
    const t = el.textContent?.replace(/\s+/g, ' ') ?? '';
    expect(el.querySelector('.warn')?.textContent).toContain('Not yet.');
    expect(el.querySelector('.warn a')?.getAttribute('href')).toBe('/ghost/mail');
    expect(t).toContain('Thunderbird reads only a folder\'s cur directory.');
    expect(t).toContain('This site\'s mail folder: X:/state/mail.');
    expect(t).toContain('%USERPROFILE%\\.ghost-canary\\mail');
  });

  it('is linked from the mail page', async () => {
    const { el } = await renderPage(MailPage,
      (c) => c.expectOne('/api/v1/mail').flush({ dir: 'X:/state/mail', letters: [] } as Page));
    expect(el.querySelector('a[href="/help/thunderbird"]')?.textContent).toBe('Reading these in Thunderbird');
  });
});
