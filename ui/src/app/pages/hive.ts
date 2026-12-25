import { Component, input } from '@angular/core';
import { RouterLink } from '@angular/router';
import { read } from '../api/api';
import { Worker } from '../api/types';
import { Info } from '../shared/info';
import { Err } from '../shared/parts';
import { ShortTimePipe } from '../shared/pipes';

/** One card for each kind of worker. */
@Component({
  selector: 'g-workers',
  imports: [RouterLink, ShortTimePipe],
  styles: `
    :host {display:grid;grid-template-columns:repeat(auto-fill,minmax(min(20rem,100%),1fr));gap:1rem}
    h2::first-letter {text-transform:uppercase}
    p {margin:.4rem 0}
    dl {display:flex;flex-wrap:wrap;gap:.4rem 1.4rem;margin:.7rem 0}
    dt {color:var(--dim);font-size:12px} dd {margin:0;font-size:19px;font-weight:650}
  `,
  template: `
@for (w of workers(); track w.kind) {
  <section class="section-panel">
    <h2>{{ w.name }}</h2>
    @if (w.does) {<p>{{ w.does }}</p>}
    <p><span class="dim">Now:</span> {{ w.now }}</p>
    @if (w.wakings) {
      <dl><div><dt>Called</dt><dd>{{ w.wakings }}</dd></div><div><dt>Attempts</dt><dd>{{ w.tries }}</dd></div>
        <div><dt>Refused</dt><dd>{{ w.refused }}</dd></div><div><dt>Came to nothing</dt><dd>{{ w.lost }}</dd></div></dl>
      <p><a [routerLink]="['/work/wakings', w.lastId]">Last called {{ w.lastAt | shortTime }}</a> <span class="dim">· {{ w.lastBy }}</span></p>
    } @else {<p class="dim">Never called here.</p>}
  </section>
}`,
})
class Workers {
  readonly workers = input.required<Worker[]>();
}

@Component({
  selector: 'g-bees',
  imports: [Err, Info, Workers],
  template: `
<div class="page-title"><h1>Bees</h1><g-info topic="hive" /></div>
<p>A bee is called up for one errand and forgets it afterwards.</p>
<g-err [error]="page.error()" what="the bees" />
@if (page.hasValue()) {
  @let v = page.value();
  @if (v.hired && v.small) {<p class="note">{{ v.local }} @if (v.weights) {has {{ v.weights.toFixed(1) }} billion parameters, which }is too small for most errands, so the caretaker does the skilled ones.</p>}
  <g-workers [workers]="v.bees" />
}`,
})
export class BeesPage {
  protected readonly page = read.hive();
}

@Component({
  selector: 'g-zombies',
  imports: [Err, Info, RouterLink, Workers],
  template: `
<div class="page-title"><h1>Zombies</h1><g-info topic="hive" /></div>
<p>A zombie looks at one gauge, says one thing and stops. It has never met Ghost.</p>
<g-err [error]="page.error()" what="the zombies" />
@if (page.hasValue()) {
  @let v = page.value();
  @if (v.hired) {<p class="note">They are resting. Go’s rules read the gauges, and the caretaker reads what the rules said. These are their records.</p>}
  <g-workers [workers]="v.zombies" />
  @if (!v.zombies.length) {<p class="empty">No gauge has needed a zombie yet. <a routerLink="/observe/sensors">Sensors →</a></p>}
}`,
})
export class ZombiesPage {
  protected readonly page = read.hive();
}

@Component({
  selector: 'g-recent-work',
  imports: [Err, Info, RouterLink, ShortTimePipe],
  template: `
<div class="page-title"><h1>Recent work</h1><g-info topic="hive" /></div>
<g-err [error]="page.error()" what="recent work" />
@if (page.hasValue()) {
  @let v = page.value();
  @if (v.recent.length) {
    <table><thead><tr><th>When</th><th>Job</th><th>Answered by</th><th>Attempts</th><th>Took</th><th>Run</th></tr></thead>
    <tbody>@for (w of v.recent; track w.id) {
      <tr><td><a [routerLink]="['/work/wakings', w.id]">{{ w.started | shortTime }}</a></td><td>{{ w.sensor.replaceAll('_', ' ') }}</td>
        <td>{{ w.model || '—' }}</td><td>{{ w.attempts }}</td><td class="dim">{{ w.duration }}</td>
        <td><a [routerLink]="['/work/runs', w.runId]">{{ w.runId }}</a></td></tr>
    }</tbody></table>
  } @else {<p class="empty">No bee or zombie has been called yet.</p>}
  <p class="sub"><a routerLink="/work/wakings">Every waking, Ghost’s included →</a></p>
}`,
})
export class RecentWorkPage {
  protected readonly page = read.hive();
}
