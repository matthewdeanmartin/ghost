import { READ_ONLY } from '../api/read-only';
import { build, source } from '../build-info';
import { Component, computed, inject, input, model, signal } from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { NavigationEnd, Router, RouterLink, RouterLinkActive } from '@angular/router';
import { filter, map, tap } from 'rxjs';
import { Shell } from '../api/types';
import { Capabilities } from '../capabilities';
import { ModuleDef, moduleFor } from '../modules';
import { Icon } from './icon';
import { DEFAULT_THEME, Theme, THEMES, themeFrom } from './themes';

@Component({
  selector: 'g-frame',
  imports: [Icon, RouterLink, RouterLinkActive],
  host: { '[attr.data-theme]': 'theme()', 'class': 'frame' },
  templateUrl: './frame.html',
})
export class Frame {
  protected readonly build = build;
  protected readonly source = source;
  protected readOnly = inject(READ_ONLY);
  unreadChats = input(0);
  shell = input<Shell>();
  theme = model<Theme>(DEFAULT_THEME);
  protected themes = THEMES;
  protected site = inject(Capabilities);
  protected modules = this.site.modules;
  protected menuOpen = signal(false);
  protected compact = signal(false);
  private folders = signal<Record<string, boolean>>({});
  protected readonly stationNames: Record<string, string> = {
    '': '總覽', ghost: '日誌', work: '工作流程', observe: '監測', files: '檔案', books: '書籍', docker: '容器', harness: '系統',
    'system-info': '系統資訊', chat: '對話', help: '說明',
  };
  private router = inject(Router);
  private url = toSignal(this.router.events.pipe(
    filter(e => e instanceof NavigationEnd),
    tap(e => {
      this.menuOpen.set(false);
      const path = moduleFor(e.urlAfterRedirects, this.modules).path;
      if (this.folders()[path] === false) this.folders.update(folders => ({ ...folders, [path]: true }));
    }),
    map(e => e.urlAfterRedirects),
  ), { initialValue: this.router.url });
  protected current = computed(() => moduleFor(this.url(), this.modules));
  protected page = computed(() => {
    const path = this.url().split(/[?#]/)[0];
    return this.current().pages.find(p => path === '/' + p.path || path.startsWith('/' + p.path + '/'));
  });

  protected select(value: string) { this.theme.set(themeFrom(value)); }

  protected closeMenu(content: HTMLElement) {
    if (this.menuOpen()) {
      this.menuOpen.set(false);
      content.focus();
    }
  }

  protected jumpModule(event: KeyboardEvent) {
    if (this.theme() !== 'mainframe' || event.altKey || event.ctrlKey || event.metaKey || !/^\d$/.test(event.key)) return;
    const link = (event.currentTarget as HTMLElement).querySelectorAll<HTMLAnchorElement>('.module-link')[(Number(event.key) + 9) % 10];
    if (link) {
      event.preventDefault();
      link.focus();
      link.click();
    }
  }

  protected expanded(m: ModuleDef): boolean {
    if (this.theme() === 'explorer' || this.theme() === 'workspace') {
      return this.folders()[m.path] ?? (m === this.current() || (this.theme() === 'workspace' && m.path === 'ghost'));
    }
    return m === this.current();
  }

  protected toggleFolder(m: ModuleDef) {
    const open = !this.expanded(m);
    this.folders.update(folders => ({ ...folders, [m.path]: open }));
  }
}
