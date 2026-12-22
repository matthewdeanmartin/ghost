import { MemoryPage as MemoryData } from '../api/types';
import { finish, renderPage, settle } from '../testing';
import { MemoryPage } from './self';

describe('Memory', () => {
  it('links a lookup to the waking and run and refreshes the page after pinning', async () => {
    const data: MemoryData = { born: '', waiting: 'see the poppy bloom', moments: [{ id: 1, day: '2030-01-02', kind: 'water', about: 'poppy', text: 'you watered the poppy' }],
      person: 'Alex', messages: [], notes: [], memories: [], counts: {},
      requests: [{ wakingId: 7, runId: 'import', sensor: 'docker_cpu', when: '', action: 'recall', value: 'thumbnail queue' }],
    };
    const { el, f, http } = await renderPage(MemoryPage, c => c.expectOne('/api/v1/memory').flush(data));
    expect(el.querySelector('a[href="/work/wakings/7"]')).toBeTruthy();
    expect(el.querySelector('a[href="/work/runs/import"]')).toBeTruthy();
    const input = el.querySelector('textarea')!;
    input.value = '  Photo import today  ';
    input.dispatchEvent(new Event('input'));
    f.detectChanges();
    el.querySelector('button')!.click();
    const post = http.expectOne('/api/v1/memory/pin');
    expect(post.request.method).toBe('POST');
    expect(post.request.body).toEqual({body: 'Photo import today'});
    post.flush({ok: true});
    await settle(f);
    http.expectOne('/api/v1/memory').flush({...data, messages: [
      {source: 'user', sender: 'Alex', body: 'Photo import today', arrived: '', expires: '', runId: ''},
    ]});
    await finish(f);
    expect(el.querySelector('.memory-pins article')?.textContent).toContain('Photo import today');
    expect(input.value).toBe('');
    http.verify();
  });
});
