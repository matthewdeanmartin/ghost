import { Component, DestroyRef, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { NavigationEnd, Router, RouterOutlet } from '@angular/router';
import { filter } from 'rxjs';
import { read } from './api/api';
import { Capabilities } from './capabilities';
import { Frame } from './design/frame';
import { savedTheme, saveTheme, Theme } from './design/themes';

@Component({
  selector: 'app-root',
  imports: [RouterOutlet, Frame],
  template: `<g-frame [unreadChats]="notices?.hasValue() ? notices.value().unread : 0" [shell]="shell.hasValue() ? shell.value() : undefined" [theme]="theme()" (themeChange)="choose($event)">
    <router-outlet /></g-frame>`,
})
export class App {
  protected theme = signal(savedTheme());
  protected choose(theme: Theme) {
    this.theme.set(theme);
    saveTheme(theme);
  }

  /** Asked of the model server live (cached 10 s by Go), refreshed per page. */
  protected notices = inject(Capabilities).has('chat') ? read.chatNotice() : undefined;
  protected shell = read.shell();

  constructor() {
    const notices = this.notices;
    if (notices) {
      const id = setInterval(() => { if (!document.hidden) notices.reload(); }, 5000);
      inject(DestroyRef).onDestroy(() => clearInterval(id));
    }
    const router = inject(Router);
    router.events.pipe(filter((e) => e instanceof NavigationEnd), takeUntilDestroyed())
      .subscribe(() => this.shell.reload());
  }
}
