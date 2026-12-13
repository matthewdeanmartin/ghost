import { Component, signal } from '@angular/core';
import { DatePipe } from '@angular/common';
import { read } from './api/api';

@Component({
  selector: 'app-root',
  imports: [DatePipe],
  template: `
    <header>CANARY · Linux · Read only · Go observations</header>
    <main>
      <button type="button" (click)="refresh()">Refresh</button>
      <h1>{{ shell.value()?.avatar || 'Ghost' }}</h1>
      @if (overview.value(); as data) {
        <p>{{ data.runs }} runs · {{ data.readings }} readings · {{ data.findingsTotal }} findings</p>
        @if (data.stale) { <p role="alert">Two eligible intervals passed without a scheduled observation.</p> }
        @if (!data.runs) { <p>Waiting for the first canary observation.</p> }
        @if (data.recentRuns[0]; as last) {
          <h2>Last observation</h2>
          <p>{{ last.startedAt | date:'medium' }} · {{ last.trigger }} · {{ last.outcome || 'in progress' }}</p>
          <section>
            @for (item of data.plan; track item.job) {
              <button type="button" [disabled]="item.state === 'deferred'"
                [attr.aria-pressed]="selected() === item.job.slice(7)"
                (click)="selected.set(item.job.slice(7))">
                <strong>{{ names[item.job] || item.job }}</strong>
                {{ item.state }} · {{ item.reason }}
              </button>
            }
          </section>
          <h2>{{ names['sensor/' + selected()] }} history</h2>
          @for (row of detail.value()?.readings; track row.id; let first = $first) {
            <details [open]="first"><summary>{{ row.takenAt | date:'medium' }} · {{ row.ok ? 'Observed' : 'Unavailable' }}</summary>
            <pre>{{ row.ok ? row.payload : row.err }}</pre></details>
          } @empty { <p>No readings available.</p> }
          <h2>Recent findings</h2>
          @for (item of data.findings; track item.id) {
            <p><strong>{{ item.severity }}</strong> · {{ item.body }}</p>
          } @empty { <p>No recent findings.</p> }
        }
      } @else if (overview.error()) { <p role="alert">Could not read the local record.</p> }
    </main>`,
  styles: `
    header { background:var(--canary-bg);color:var(--canary-ink);padding:1rem;text-align:center;font-weight:700 }
    main { max-width:58rem;margin:2rem auto;padding:0 1rem;color:var(--ink) }
    main > button { float:right }
    section { display:grid;grid-template-columns:repeat(auto-fit,minmax(12rem,1fr));gap:.75rem }
    button { text-align:left;padding:1rem;border:1px solid var(--line);border-radius:.6rem;background:var(--panel);color:var(--ink) }
    button[aria-pressed=true] { background:var(--nav-selected);color:var(--nav-active) }
    button strong { display:block;margin-bottom:.5rem }
    details { border-bottom:1px solid var(--line);padding:.75rem 0 }
    pre { white-space:pre-wrap }
  `,
})
export class LinuxCanary {
  protected readonly names: Record<string, string> = {
    'sensor/linux_cpu': 'Processor', 'sensor/linux_memory': 'Memory',
    'sensor/linux_disk': 'Storage', 'sensor/linux_thermal': 'Temperature',
  };
  protected readonly shell = read.shell();
  protected readonly overview = read.overview();
  protected readonly selected = signal('linux_cpu');
  protected readonly detail = read.sensor(this.selected);
  protected refresh() {
    this.overview.reload();
    this.detail.reload();
  }
}
