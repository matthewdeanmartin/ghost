import { Component, inject } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { NavigationEnd, Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { filter } from 'rxjs';
import { read } from './api/api';

/** The frame of every page: nav, the canary banner, the shell strip. */
@Component({
  selector: 'app-root',
  imports: [RouterOutlet, RouterLink, RouterLinkActive],
  templateUrl: './app.html',
})
export class App {
  protected nav = [
    { to: '/', label: 'overview', exact: true },
    { to: '/approvals', label: 'approvals' },
    { to: '/suggestions', label: 'suggestions' },
    { to: '/findings', label: 'findings' },
    { to: '/runs', label: 'runs' },
    { to: '/sensors', label: 'sensors' },
    { to: '/wakings', label: 'wakings' },
    { to: '/tasks', label: 'tasks' },
  ];
  protected self = [
    { to: '/buddha', label: 'self' },
    { to: '/diary', label: 'diary' },
    { to: '/memory', label: 'memory' },
    { to: '/mail', label: 'mail' },
  ];

  /** Asked of the model server live (cached 10 s by Go), refreshed per page. */
  protected shell = read.shell();

  constructor() {
    inject(Router).events.pipe(filter((e) => e instanceof NavigationEnd), takeUntilDestroyed())
      .subscribe(() => this.shell.reload());
  }
}
