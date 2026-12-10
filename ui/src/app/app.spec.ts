import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter, Router } from '@angular/router';
import { App } from './app';
import { Shell } from './api/types';
import { routes } from './app.routes';

@Component({ selector: 'g-stub', template: '' })
class Stub {}

const shell: Shell = {
  up: true, loaded: 'MiniCPM5-2B', ctx: 8192, configured: 'MiniCPM5-2B', mismatch: false,
  voice: 'v3-household', voiceOk: true, ladder: '0.00 -> 0.35 -> 0.80', maxTokens: 400,
  reflection: true, lastRunModel: 'MiniCPM5-2B', lastRunVoice: 'v3-household', realm: 'prod', canary: false,
  otherUrl: '',
};

async function render(s: Shell, url = '/') {
  TestBed.configureTestingModule({
    imports: [App],
    providers: [
      provideRouter(routes.map((r) => (r.component ? { ...r, component: Stub } : r))),
      provideHttpClient(), provideHttpClientTesting(),
    ],
  });
  const f = TestBed.createComponent(App);
  await TestBed.inject(Router).navigateByUrl(url);
  TestBed.tick(); // runs the resource's effect, which sends the request
  TestBed.inject(HttpTestingController).match('/api/v1/shell').forEach((r) => r.flush(s));
  await f.whenStable();
  f.detectChanges();
  return f.nativeElement as HTMLElement;
}

const labels = (el: HTMLElement, sel: string) =>
  [...el.querySelectorAll(sel)].map((a) => a.textContent?.trim());

describe('App shell', () => {
  it('shows what is in the shell, and the seven modules', async () => {
    const el = await render(shell);
    expect(el.querySelector('.shell')?.textContent).toContain('MiniCPM5-2B');
    expect(labels(el, 'nav:not(.sub) a')).toEqual(
      ['overview', 'ghost', 'workflows', 'observability', 'files', 'docker', 'harness']);
    expect(el.querySelector('nav.sub')).toBeNull();
    expect(el.querySelector('.canary')).toBeNull();
  });

  it('shows the module\'s pages under it, the current one marked', async () => {
    const el = await render(shell, '/work/runs');
    expect(labels(el, 'nav.sub a')).toEqual(['approvals', 'suggestions', 'runs', 'wakings']);
    expect(el.querySelector('nav.sub a.on')?.textContent?.trim()).toBe('runs');
    expect(el.querySelector('nav:not(.sub) a.on')?.textContent?.trim()).toBe('workflows');
  });

  it('says when the model server is down, and when this is the canary', async () => {
    const el = await render({ ...shell, up: false, canary: true, realm: 'canary', otherUrl: 'https://ghost.local/' });
    expect(el.querySelector('.shell .bad')?.textContent).toContain('model server not answering');
    expect(el.querySelector('.canary')?.textContent).toContain('CANARY');
  });
});
