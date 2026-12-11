import { MailPage as Page } from '../api/types';
import { renderPage } from '../testing';
import { HelpThunderbirdPage } from './help';
import { MailPage } from './self';

describe('Help: Thunderbird', () => {
  it('gives the settings for both post offices and says what a reply does', async () => {
    const { el } = await renderPage(HelpThunderbirdPage,
      (c) => c.expectOne('/api/v1/mail').flush({ dir: 'X:/state/mail', letters: [], replies: [] } as Page));
    const t = el.textContent?.replace(/\s+/g, ' ') ?? '';
    const cells = [...el.querySelectorAll('.settings td.mono')].map((c) => c.textContent);
    expect(cells).toEqual(['1110', '1111', '2525', '2526']);
    expect(t).toContain('From Ghost / Inbox');
    expect(t).toContain('your local inbox for letters from Ghost');
    expect(t).toContain('Approve, Reject or Defer');
    expect(t).toContain('user name reader');
    expect(t).toContain('it goes to ghost@localhost');
    expect(el.querySelector('a[href="/ghost/mail"]')).not.toBeNull();
    expect(t).toContain("This site's mailbox: X:/state/mail.");
  });

  it('is linked from the mail page, which shows what you wrote', async () => {
    const { el } = await renderPage(MailPage,
      (c) => c.expectOne('/api/v1/mail').flush({ dir: 'X:/state/mail', letters: [], replies: [
        { received: '2026-12-10T17:00:00Z', from: 'me@localhost', subject: 'Re: hi', body: 'Watch the GPU.', accepted: true, why: '' },
        { received: '2026-12-10T17:01:00Z', from: 'x@example.invalid', subject: 'spam', body: '', accepted: false, why: 'sender does not match the configured address' },
      ] } as Page));
    expect(el.querySelector('.reply .md')?.textContent).toBe('Watch the GPU.');
    expect(el.querySelector('.refused')?.textContent).toContain('refused, sender does not match the configured address: x@example.invalid, "spam"');
    expect(el.querySelector('a[href="/help/thunderbird"]')?.textContent).toBe('Reading these in Thunderbird');
  });
});
