import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter, Router } from '@angular/router';
import { App } from './app';
import { routesFor } from './app.routes';
import { Capabilities } from './capabilities';

function providers(...ids: string[]) {
  const site = new Capabilities();
  site.configure(ids.map(id => ({id, enabled: true, unavailable: ''})));
  return site;
}

describe('Admin providers', () => {
  it('selects local tools independently of Docker and model switching', () => {
    const site = providers('books', 'desktop', 'backups', 'picker', 'model');
    const paths = routesFor(site).map(r => r.path);
    for (const route of ['books','files/desktop','harness/backups','harness/picker']) expect(paths).toContain(route);
    for (const route of ['docker','files/downloads']) expect(paths).not.toContain(route);
    expect(site.has('switch_model')).toBe(false);
    expect(providers('model').allows('harness/picker')).toBe(false);
  });
  it('keeps the shared pages, details and redirects without unsupported routes', () => {
    const site = providers('model');
    const routes = routesFor(site);
    const paths = routes.map(r => r.path);
    expect(site.modules.map(m => m.path)).toEqual(['', 'ghost', 'caretaker', 'hive', 'work', 'observe', 'harness', 'help']);
    expect(routes.find(r => r.path === 'work')?.redirectTo).toBe('work/runs');
    for (const path of ['ghost/diary', 'ghost/memory', 'work/wakings/:id', 'observe/sensors/:name', 'harness/model', 'harness/storage'])
      expect(paths).toContain(path);
    for (const path of ['docker', 'chat', 'mail', 'ghost/mail', 'files', 'settings', 'work/approvals', 'tasks', 'system-info'])
      expect(paths).not.toContain(path);
    expect(routesFor(providers()).find(r => r.path === 'harness')?.redirectTo).toBe('harness/storage');
    expect(providers('docker').has('immich')).toBe(false);
    expect(providers('docker', 'immich').has('immich')).toBe(true);
  });

  it('renders the shared frame with no chat request when chat is absent', async () => {
    const site = providers('model');
    TestBed.configureTestingModule({imports: [App], providers: [
      provideRouter(routesFor(site)), provideHttpClient(), provideHttpClientTesting(),
      {provide: Capabilities, useValue: site},
    ]});
    const f = TestBed.createComponent(App);
    await TestBed.inject(Router).navigateByUrl('/work');
    TestBed.tick();
    const http = TestBed.inject(HttpTestingController);
    http.match('/api/v1/shell').forEach(r => r.flush({avatar:'Example', shortName:'Example', canary:true}));
    http.match('/api/v1/runs').forEach(r => r.flush([]));
    http.verify();
    await f.whenStable();
    f.detectChanges();
    const el = f.nativeElement as HTMLElement;
    expect(el.querySelector('.canary')).toBeTruthy();
    expect(el.querySelector('.appearance select')).toBeTruthy();
    expect(el.querySelector('.current .children a')?.textContent).toContain('runs');
    expect(el.querySelector('a[href="/chat"]')).toBeNull();
  });
});
