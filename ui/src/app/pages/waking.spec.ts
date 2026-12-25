import { PromptPart, WakingDetail } from '../api/types';
import { renderPage } from '../testing';
import { WakingPage } from './waking';

const part = (kind: string, title: string, html: string, stable = false): PromptPart => ({
  kind, title, bytes: html.length * 10, text: title + ' as text', html, stable,
});

const w: WakingDetail = {
  id: 12, runId: 'r1', sensor: 'reflection', started: '2026-12-09T15:20:26Z', model: 'm', configured: 'm',
  voice: 'v3', attempts: 2, prompt: 'the whole prompt', promptKb: 5.8, grammar: 'root ::= x',
  severity: '', zombie: false,
  parts: [
    part('system', 'system prompt', '<p>you are the ghost</p>', true),
    part('self', 'the charter', '<h3>Who you are</h3>', true),
    // As if Go's renderer had a bug and let markup through: Angular must strip it again.
    part('memory', 'its recent days', '<ul><li>a day</li></ul><img src=x onerror="alert(1)"><script>alert(1)</script>'),
    part('task', 'today', '<p>what happened today</p>'),
  ],
  utterances: [
    { attempt: 1, temp: 0, accepted: false, reason: 'echo', label: 'rejected: echo', promptTok: 1, outTok: 9, genTokS: 0, cacheTok: 0, freshTok: 0,
      raw: 'echo echo', rawHtml: '<p>echo echo</p>' },
    { attempt: 2, temp: 0.35, accepted: true, reason: '', label: 'accepted', promptTok: 1, outTok: 2, genTokS: 0, cacheTok: 900, freshTok: 40,
      raw: 'finding: hi <script>alert(1)</script>',
      rawHtml: '<table class="kv"><tr><td>hi</td></tr></table><img src=x onerror="alert(1)"><script>alert(1)</script>' },
  ],
  readingLetterId: 0,
  outcome: ['diary entry', "in the ghost's words"],
};

describe('Waking page', () => {
  // jsdom does not lay out, so it has no scrollIntoView.
  beforeAll(() => { Element.prototype.scrollIntoView = () => {}; });

  it('maps the conversation: each part, each attempt, what came of it', async () => {
    const { el } = await render(w);
    const told = [...el.querySelectorAll('.convo-told .seg')];
    expect(told.map((s) => s.classList.contains('k-' + s.querySelector('.seg-k')?.textContent))).toEqual([true, true, true, true]);
    const said = [...el.querySelectorAll('.convo-said .seg')].map((s) =>
      [...s.querySelectorAll('span')].map((x) => x.textContent?.trim()).join(' '));
    expect(said).toEqual(['attempt 1 rejected: echo 9 tok', 'attempt 2 accepted 2 tok', "what came of it diary entry · in the ghost's words"]);
    expect(el.querySelector('.zombie')).toBeNull();
  });

  it('says what the prompt cache did, and only when the server said', async () => {
    const { el } = await render(w);
    const heads = [...el.querySelectorAll('.utt-h')].map((h) => h.textContent ?? '');
    expect(heads[0]).not.toContain('from cache');
    expect(heads[1]).toContain('900 from cache, 40 read fresh');
  });

  it('has every part on the page, and the map scrolls to it', async () => {
    const { el, f } = await render(w);
    expect(el.querySelectorAll('section.part').length).toBe(4);
    expect(el.textContent).toContain('the same every waking');
    const scrolled: string[] = [];
    Element.prototype.scrollIntoView = function () { scrolled.push(this.id); };
    el.querySelectorAll<HTMLButtonElement>('.convo-told .seg')[1].click();
    await f.whenStable();
    expect(scrolled).toEqual(['part-1']);
  });

  it('renders the Markdown, and sanitises it a second time', async () => {
    const { el } = await render(w);
    expect(el.querySelector('section.k-self .part-body h3')?.textContent).toBe('Who you are');
    expect(el.querySelector('section.k-memory li')?.textContent).toBe('a day');
    expect(el.querySelector('.utt table.kv')).not.toBeNull();
    expect(el.querySelector('section.part script, .utt script')).toBeNull();
    expect(el.querySelector('section.part [onerror], .utt [onerror]')).toBeNull();
  });

  it('calls a bot with no self a zombie', async () => {
    const { el } = await render({ ...w, zombie: true });
    expect(el.querySelector('.zombie')?.textContent).toContain('without Ghost’s diary');
  });

  it('shows the exact text as text when asked', async () => {
    const { el, f } = await render(w);
    const pres = () => [...el.querySelectorAll('pre')].map((p) => p.textContent);
    expect(pres()).toEqual(['root ::= x']);
    [...el.querySelectorAll('button')].find(b => b.textContent === 'Exact text')!.click();
    f.detectChanges();
    expect(pres()).toEqual(['the whole prompt', 'echo echo', 'finding: hi <script>alert(1)</script>', 'root ::= x']);
    expect(el.querySelectorAll('section.part').length).toBe(0);
  });

  function render(d: WakingDetail) {
    return renderPage(WakingPage, (c) => c.expectOne('/api/v1/wakings/12').flush(d), { id: '12' });
  }
});
