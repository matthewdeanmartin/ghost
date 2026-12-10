import { finish, renderPage, settle } from '../testing';
import { Suggestion, WRITE_HEADER } from '../api/types';
import { SuggestionsPage } from './suggestions';

describe('Suggestions', () => {
  it('records a decline and replaces the button with its permanent state', async () => {
    const item: Suggestion = { id: 1, kind: 'idea', ref: 'Read together', text: 'Read together',
      model: 'test', suggestedAt: '2026-12-09T10:00:00Z', declined: false };
    const url = '/api/v1/suggestions';
    const { el, f, http } = await renderPage(SuggestionsPage, c => c.expectOne(url).flush([item]));
    const button = el.querySelector('button')!;
    expect(button.textContent).toContain('Not interested');
    button.click();
    const req = http.expectOne(url + '/decline');
    expect(req.request.method).toBe('POST');
    expect(req.request.headers.get(WRITE_HEADER)).toBe('1');
    expect(req.request.body).toEqual({ kind: item.kind, ref: item.ref });
    req.flush({ ok: true });
    await settle(f);
    http.expectOne(url).flush([{ ...item, declined: true }]);
    await finish(f);
    expect(el.querySelector('button')).toBeNull();
    expect(el.textContent).toContain("Declined, won't be suggested again");
  });
});
