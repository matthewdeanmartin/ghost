import { WakingsPage as Page } from '../api/types';
import { renderPage } from '../testing';
import { WakingsPage } from './wakings';

const page = (cache: Page['cache']): Page => ({ wakings: [], stats: {}, runCount: 0, cache });

describe('Wakings page', () => {
  it('shows what the prompt cache did, by kind of waking', async () => {
    const { el } = await render(page([
      { kind: 'perception', attempts: 4, cached: 40, fresh: 1200, sharePct: 3, savedS: 0 },
      { kind: 'reflection', attempts: 2, cached: 2600, fresh: 700, sharePct: 78, savedS: 57.8 },
    ]));
    const rows = [...el.querySelectorAll('table.cache tr')].slice(1)
      .map((r) => [...r.querySelectorAll('td')].map((d) => d.textContent?.trim()));
    expect(rows).toEqual([
      ['perception', '4', '40', '1200', '3%', '—'],
      ['reflection', '2', '2600', '700', '78%', '57.8 s'],
    ]);
  });

  it('says nothing about the cache when there is nothing to say', async () => {
    const { el } = await render(page([]));
    expect(el.querySelector('table.cache')).toBeNull();
  });

  function render(p: Page) {
    return renderPage(WakingsPage, (c) => c.expectOne('/api/v1/wakings').flush(p));
  }
});
