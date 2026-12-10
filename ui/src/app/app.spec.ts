import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { App } from './app';
import { Shell } from './api/types';

const shell: Shell = {
  up: true, loaded: 'MiniCPM5-2B', ctx: 8192, configured: 'MiniCPM5-2B', mismatch: false,
  voice: 'v3-household', voiceOk: true, ladder: '0.00 -> 0.35 -> 0.80', maxTokens: 400,
  reflection: true, lastRunModel: 'MiniCPM5-2B', lastRunVoice: 'v3-household', realm: 'prod', canary: false,
};

async function render(s: Shell) {
  TestBed.configureTestingModule({
    imports: [App],
    providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()],
  });
  const f = TestBed.createComponent(App);
  TestBed.tick(); // runs the resource's effect, which sends the request
  TestBed.inject(HttpTestingController).match('/api/v1/shell').forEach((r) => r.flush(s));
  await f.whenStable();
  f.detectChanges();
  return f.nativeElement as HTMLElement;
}

describe('App shell', () => {
  it('shows what is in the shell, and every page in the nav', async () => {
    const el = await render(shell);
    expect(el.querySelector('.shell')?.textContent).toContain('MiniCPM5-2B');
    expect(el.querySelectorAll('nav a').length).toBe(12);
    expect(el.querySelector('a[href="/suggestions"]')?.textContent).toContain('suggestions');
    expect(el.querySelector('.canary')).toBeNull();
  });

  it('says when the model server is down, and when this is the canary', async () => {
    const el = await render({ ...shell, up: false, canary: true, realm: 'canary' });
    expect(el.querySelector('.shell .bad')?.textContent).toContain('model server not answering');
    expect(el.querySelector('.canary')?.textContent).toContain('CANARY');
  });
});
