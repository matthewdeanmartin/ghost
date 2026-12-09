import { Component } from '@angular/core';
import { KeyValuePipe } from '@angular/common';
import { RouterLink } from '@angular/router';
import { read } from '../api/api';
import { Err } from '../shared/parts';
import { ShortTimePipe } from '../shared/pipes';

@Component({
  selector: 'g-wakings',
  imports: [RouterLink, Err, ShortTimePipe, KeyValuePipe],
  template: `
<h1>wakings</h1>
<g-err [error]="r.error()" what="the wakings" />
@if (r.hasValue()) {
  @let v = r.value();
  <p class="note">Each waking records a conversation. Open a <b>reflection</b> to read what Ghost
    knew and what it wrote. A quiet run can have a diary entry and send no mail.
    A <span class="tag zombie-tag">zombie</span> was given a task and nothing of itself, no charter
    and no diary, so its only identity was its weights.
    <br>Showing {{ v.wakings.length }} recent wakings across a history of {{ v.runCount }} recent runs.</p>
  @if ((v.stats | keyvalue).length) {
    <p class="note">last 7 days, by outcome:
      @for (s of v.stats | keyvalue; track s.key) {<code>{{ s.key }}×{{ s.value }}</code> }
      <br>A refusal costs roughly 10 s, which is about what prompt caching saves over a whole
      run, so retries, not tokens, are where the time goes.</p>
  }
  <table>
    <tr><th>when</th><th>sensor</th><th>model</th><th>voice</th><th>run</th><th>prompt</th><th>attempts</th><th>took</th></tr>
    @for (w of v.wakings; track w.id) {<tr>
      <td><a [routerLink]="['/waking', w.id]">{{ w.started | shortTime }}</a></td>
      <td>{{ w.sensor }}@if (w.zombie) { <span class="tag zombie-tag" title="given a task and no self: no charter, no diary">zombie</span>}</td>
      <td class="by">{{ w.model || '—' }}
        @if (w.configured && w.configured !== w.model) { <span class="tag sev-warn">config: {{ w.configured }}</span>}</td>
      <td class="by">{{ w.voice || '—' }}</td>
      <td class="dim"><a [routerLink]="['/run', w.runId]">{{ w.runId }}</a></td>
      <td class="dim">{{ w.promptBytes }} B</td>
      <td>@if (w.retries) {<b>{{ w.chain }}</b>} @else {{{ w.chain }}}</td>
      <td class="dim">{{ w.duration }}</td>
    </tr>}
  </table>
  @if (!v.wakings.length) {<p class="note">No wakings recorded. Either nothing has needed
    judging, or this is a fresh database.</p>}
}`,
})
export class WakingsPage {
  protected r = read.wakings();
}
