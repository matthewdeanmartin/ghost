import { WakingDetail } from '../api/types';
import { renderPage } from '../testing';
import { WakingPage } from './waking';

const w: WakingDetail = {
  id: 12, runId: 'r1', sensor: 'disk', started: '2026-12-09T15:20:26Z', model: 'm', configured: 'm',
  voice: 'v3', attempts: 1, prompt: '# told', promptHtml: '<h3>told</h3>', promptKb: 0.1, grammar: 'root ::= x',
  severity: 'warning',
  utterances: [{
    attempt: 1, temp: 0, accepted: true, reason: '', label: 'accepted', promptTok: 1, outTok: 2, genTokS: 0,
    raw: 'finding: hi <script>alert(1)</script>',
    // As if Go's renderer had a bug and let markup through: Angular must strip it again.
    rawHtml: '<table class="kv"><tr><td>hi</td></tr></table><img src=x onerror="alert(1)"><script>alert(1)</script>',
  }],
  mapSvg: '<svg class="convmap" viewBox="0 0 10 10"><rect class="n-go" width="5" height="5"/><text>Go</text></svg>',
};

describe('Waking page', () => {
  it('draws the Go map, renders the Markdown, and sanitises it a second time', async () => {
    const { el } = await render();
    expect(el.querySelector('h1')?.textContent).toContain('waking 12');
    expect(el.querySelector('.mapwrap svg.convmap rect.n-go')).not.toBeNull();
    expect(el.querySelector('.md h3')?.textContent).toBe('told');
    expect(el.querySelector('.utt table.kv')).not.toBeNull();
    expect(el.querySelector('.utt script')).toBeNull();
    expect(el.querySelector('.utt [onerror]')).toBeNull();
  });

  it('shows raw text as text, in the diagnostic popup', async () => {
    const { el } = await render();
    const raws = [...el.querySelectorAll('details.raw pre')].map((p) => p.textContent);
    expect(raws).toContain('finding: hi <script>alert(1)</script>');
    expect(raws).toContain('root ::= x');
  });

  function render() {
    return renderPage(WakingPage, (c) => c.expectOne('/api/v1/wakings/12').flush(w), { id: '12' });
  }
});
