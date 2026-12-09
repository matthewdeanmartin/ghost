import { SevClassPipe, ShortPipe, ShortTimePipe } from './pipes';

describe('pipes', () => {
  it('shortTime formats RFC 3339 and passes through what it cannot parse', () => {
    const p = new ShortTimePipe();
    expect(p.transform('2026-12-09T15:20:36Z')).toMatch(/^Dec \d+ \d\d:\d\d$/);
    expect(p.transform('')).toBe('');
    expect(p.transform('not a time at all, honestly')).toBe('not a time at al');
  });
  it('sevClass', () => {
    const p = new SevClassPipe();
    expect([p.transform('critical'), p.transform('warning'), p.transform('info')])
      .toEqual(['sev-crit', 'sev-warn', 'sev-info']);
  });
  it('short', () => {
    expect(new ShortPipe().transform('abcdef', 3)).toBe('abc...');
  });
});
