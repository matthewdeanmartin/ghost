import { Info } from '../shared/info';
import { Capabilities } from '../capabilities';
import { Component, inject, input } from '@angular/core';
import { RouterLink } from '@angular/router';
import { read } from '../api/api';
import { Err } from '../shared/parts';
import { ShortPipe, ShortTimePipe } from '../shared/pipes';

@Component({
  selector: 'g-runs',
  imports: [Info, RouterLink, Err, ShortPipe, ShortTimePipe],
  template: `
<div class="page-title"><h1>Runs</h1><g-info topic="runs" /></div>
<g-err [error]="r.error()" what="the runs" />
@if (r.hasValue()) {
  <table><tr><th>run</th><th>trigger</th><th>outcome</th><th>readings</th><th>findings</th>@if (site.has('mail')) {<th>letters</th>}
    <th>void</th><th>model / voice</th><th>started</th><th>note</th></tr>
    @for (x of r.value(); track x.runId) {<tr>
      <td class="mono"><a [routerLink]="['/work/runs', x.runId]">{{ x.runId | short: 24 }}</a></td>
      <td>@if (x.trigger === 'sim') {<span class="tag sim">Replay</span>} @else {{{ x.trigger }}}</td>
      <td>{{ x.outcome }}</td><td>{{ x.readings }}</td><td>{{ x.findings }}</td>@if (site.has('mail')) {<td>{{ x.letters }}</td>}
      <td>@if (x.voids) {<span class="tag void">{{ x.voids }}</span>}</td>
      <td class="by">@if (x.model) {{{ x.model }}<br>{{ x.voice }}} @else {—}</td>
      <td class="dim">{{ x.startedAt | shortTime }}</td>
      <td class="dim">{{ x.note | short: 60 }}</td>
    </tr>}
  </table>
}`,
})
export class RunsPage {
  protected site = inject(Capabilities);
  /** ?trigger=schedule etc., bound from the query string. */
  trigger = input<string>();
  protected r = read.runs(() => this.trigger() ?? '');
}
