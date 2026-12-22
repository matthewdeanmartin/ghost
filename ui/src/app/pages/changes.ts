import { DatePipe } from '@angular/common';
import { Component, computed, signal } from '@angular/core';
import { read } from '../api/api';
import { Info } from '../shared/info';
import { Err } from '../shared/parts';

/** What is different between two moments the ghost recorded. Go's words only. */
@Component({
  selector: 'g-changes',
  imports: [DatePipe, Err, Info],
  styles: `
    .range {display:flex;gap:.5rem;flex-wrap:wrap;margin-block:1rem}
    .range button[aria-pressed=true] {border-color:var(--accent);box-shadow:inset 0 -3px var(--accent);font-weight:700}
    ul {list-style:none;padding:0;max-width:80ch}
    li {padding-block:.6rem;border-bottom:1px solid var(--line);overflow-wrap:anywhere}
  `,
  template: `
<h1>What changed <g-info topic="changes" /></h1>
<div class="range" role="group" aria-label="How far back">
  @for (r of ranges; track r.days) {
    <button type="button" [attr.aria-pressed]="days() === r.days" (click)="days.set(r.days)">{{ r.label }}</button>
  }
</div>
<g-err [error]="page.error()" what="changes" />
@if (page.hasValue()) {
  @let v = page.value();
  <p class="dim">{{ v.from | date: 'MMM d, HH:mm' }} to {{ v.to | date: 'MMM d, HH:mm' }}. A change happened somewhere between its two readings.</p>
  @if (v.changes.length > shown) {<p>{{ v.changes.length }} changes, the largest first.</p>}
  <ul>
    @for (c of list(); track $index) {
      <li>{{ c.text }} <span class="dim">{{ c.sensor }}</span></li>
    } @empty {
      <li>Nothing Ghost compares is different.</li>
    }
  </ul>
  @if (v.changes.length > shown && !all()) {
    <button type="button" (click)="all.set(true)">Show all {{ v.changes.length }}</button>
  }
} @else if (page.isLoading()) {<p role="status">Comparing…</p>}
`,
})
export class ChangesPage {
  protected readonly shown = 25;
  protected readonly ranges = [
    { days: 1, label: 'Since yesterday' }, { days: 7, label: 'A week' }, { days: 30, label: 'A month' }, { days: 365, label: 'A year' },
  ];
  protected readonly days = signal(7);
  protected readonly all = signal(false);
  protected readonly page = read.changes(this.days);
  protected readonly list = computed(() => {
    const rows = this.page.value()?.changes ?? [];
    return this.all() ? rows : rows.slice(0, this.shown);
  });
}
