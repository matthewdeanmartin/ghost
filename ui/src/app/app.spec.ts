import { MODULES } from './modules';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter, Router } from '@angular/router';
import { App } from './app';
import { Shell } from './api/types';
import { routes } from './app.routes';
import { DEFAULT_THEME, THEMES } from './design/themes';

@Component({ selector: 'g-stub', template: '' })
class Stub {}

const shell: Shell = {
  avatar: 'Lenovo Ghost', shortName: 'Ghost', machineModel: 'ThinkPad X1 Extreme',
  up: true, loaded: 'MiniCPM5-2B', ctx: 8192, configured: 'MiniCPM5-2B', mismatch: false,
  voice: 'v3-household', probeError: '', voiceOk: true, ladder: '0.00 -> 0.35 -> 0.80', maxTokens: 400,
  reflection: true, cloud: '', lastRunModel: 'MiniCPM5-2B', lastRunVoice: 'v3-household', realm: 'prod', canary: false,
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
  TestBed.inject(HttpTestingController).match('/api/v1/chat/notice').forEach(r => r.flush({unread:0}));
  await f.whenStable();
  f.detectChanges();
  return f.nativeElement as HTMLElement;
}

const labels = (el: HTMLElement, sel: string) =>
  [...el.querySelectorAll(sel)].map((a) => a.textContent?.trim());

describe('App shell', () => {
  afterEach(() => localStorage.removeItem('ghost.appearance'));
  it('identifies the local avatar even when the model is offline', async () => {
    const el = await render({ ...shell, up: false, avatar: 'B-G9', shortName: 'B-G9', machineModel: 'HP Pro Mini' });
    expect(el.querySelector('.wordmark')?.textContent).toContain('B-G9');
    expect(el.querySelector('.shell')?.textContent).toContain('HP Pro Mini');
  });
  it('shows what is in the shell and the navigation modules', async () => {
    const el = await render(shell);
    expect(el.querySelector('.shell')?.textContent).toContain('MiniCPM5-2B');
    expect(labels(el, '.module-link .nav-label')).toEqual(
      ['overview', 'ghost', 'caretaker', 'bees & zombies', 'workflows', 'observability', 'files', 'Books', 'docker', 'harness', 'System Info', 'Chat', 'help']);
    expect(el.querySelector('.module-link[aria-current="page"]')?.getAttribute('href')).toBe('/');
    expect(el.querySelector('.canary')).toBeNull();
  });

  it('shows the module\'s pages under it, the current one marked', async () => {
    const el = await render(shell, '/work/runs');
    expect(labels(el, '.current .children a')).toEqual(['approvals', 'runbooks', 'suggestions', 'runs', 'cases', 'job plan', 'wakings']);
    expect(el.querySelector('.children a.on')?.textContent?.trim()).toBe('runs');
    expect(el.querySelector('.module-link.on')?.textContent?.trim()).toBe('workflows');
  });

  it('shows a Settings gear and marks it active on the Settings page', async () => {
    const el = await render(shell, '/settings');
    const gear = el.querySelector('header a[aria-label="Settings"]');
    expect(gear?.getAttribute('href')).toBe('/settings');
    expect(gear?.getAttribute('aria-current')).toBe('page');
  });

  it('switches every appearance in place and preserves a deep route and its active parent', async () => {
    localStorage.setItem('ghost.appearance', 'retired-theme');
    const el = await render(shell, '/work/runs/sample-42');
    const frame = el.querySelector('g-frame')!;
    const choice = el.querySelector('select')!;
    expect(frame.getAttribute('data-theme')).toBe(DEFAULT_THEME);
    expect([...choice.options].map(option => option.value)).toEqual(THEMES.map(theme => theme.id));
    // Start with a change. Selecting the already-active default emits no change.
    for (const { id } of [THEMES[1], ...THEMES]) {
      choice.value = id;
      choice.dispatchEvent(new Event('change'));
      TestBed.tick();
      expect(frame.getAttribute('data-theme')).toBe(id);
      expect(localStorage.getItem('ghost.appearance')).toBe(id);
      expect(TestBed.inject(Router).url).toBe('/work/runs/sample-42');
      expect(el.querySelector('.children [aria-current]')?.textContent?.trim()).toBe('runs');
    }
    TestBed.resetTestingModule();
    expect((await render(shell)).querySelector('select')?.value).toBe('explorer');
  });

  it('lists every page of every section in the sidebar themes, with nothing to unfold', async () => {
    localStorage.setItem('ghost.appearance', 'workspace');
    const el = await render(shell, '/ghost/memory');
    expect(el.querySelectorAll('.children a').length).toBe(MODULES.flatMap(m => m.pages).length);
    expect(el.querySelectorAll('nav [aria-expanded]').length).toBe(0);
  });

  it('says when the model server is down, and when this is the canary', async () => {
    const el = await render({ ...shell, up: false, canary: true, realm: 'canary', otherUrl: 'https://ghost.local/' });
    expect(el.querySelector('.shell .bad')?.textContent).toContain('model server not answering');
    expect(el.querySelector('.canary')?.textContent).toContain('CANARY');
  });
});
