import { Component, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { NavigationEnd, Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { filter } from 'rxjs';
import { read } from './api/api';
import { MODULES, moduleFor } from './modules';

/** The frame of every page: the two-row nav, the canary banner, the shell strip. */
@Component({
  selector: 'app-root',
  imports: [RouterOutlet, RouterLink, RouterLinkActive],
  templateUrl: './app.html',
})
export class App {
  protected modules = MODULES;
  private url = signal('/');
  /** The module the URL is under; its pages make the second row. */
  protected current = computed(() => moduleFor(this.url()));

  /** Asked of the model server live (cached 10 s by Go), refreshed per page. */
  protected shell = read.shell();

  constructor() {
    const router = inject(Router);
    router.events.pipe(filter((e) => e instanceof NavigationEnd), takeUntilDestroyed())
      .subscribe((e) => {
        this.url.set((e as NavigationEnd).urlAfterRedirects);
        this.shell.reload();
      });
  }
}
