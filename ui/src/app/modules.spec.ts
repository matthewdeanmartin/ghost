import { Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter, Router } from '@angular/router';
import { routes } from './app.routes';
import { MODULES, OLD_PATHS } from './modules';

@Component({ selector: 'g-stub', template: '' })
class Stub {}

describe('Modules and routes', () => {
  it('has a route with a page for every module and every page in the nav', () => {
    for (const m of MODULES) {
      const paths = m.pages.length ? m.pages.map((p) => p.path) : [m.path];
      for (const p of paths) {
        expect(routes.find((r) => r.path === p && (r.component || r.loadComponent)), p).toBeDefined();
      }
    }
  });

  it('labels the modules in order', () => {
    expect(MODULES.map((m) => m.label)).toEqual(
      ['overview', 'ghost', 'caretaker', 'bees & zombies', 'workflows', 'observability', 'files', 'Books', 'docker', 'harness', 'System Info', 'Chat', 'help']);
  });

  it('sends every old address to its new one', async () => {
    // Same redirects, stub components: only where the router lands matters.
    const stubbed = routes.map((r) => (r.component ? { ...r, component: Stub } : r));
    TestBed.configureTestingModule({ providers: [provideRouter(stubbed)] });
    const router = TestBed.inject(Router);
    const cases: Record<string, string> = {
      '/approvals': '/work/approvals', '/suggestions': '/work/suggestions',
      '/findings': '/observe/findings', '/runs': '/work/runs', '/run/abc': '/work/runs/abc',
      '/sensors': '/observe/sensors', '/wakings': '/work/wakings', '/waking/7': '/work/wakings/7',
      '/tasks': '/harness/tasks', '/buddha': '/ghost/self', '/diary': '/ghost/diary',
      '/memory': '/ghost/memory', '/mail': '/ghost/mail',
      '/ghost': '/ghost/diary', '/files': '/files/drives', '/work': '/work/approvals', '/observe': '/observe/findings',
      '/harness': '/harness/model', '/ghost/caretaker': '/caretaker/notebook', '/hive': '/hive/bees',
    };
    expect(Object.keys(OLD_PATHS).length).toBe(14);
    for (const [from, to] of Object.entries(cases)) {
      await router.navigateByUrl(from);
      expect(router.url, from).toBe(to);
    }
  });
});
