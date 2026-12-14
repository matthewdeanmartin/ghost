import { Info } from '../shared/info';
import { Component } from '@angular/core';
import { KeyValuePipe } from '@angular/common';
import { RouterLink } from '@angular/router';
import { read } from '../api/api';
import { AttemptRubric } from '../shared/attempt-rubric';
import { Err } from '../shared/parts';
import { ShortTimePipe } from '../shared/pipes';

@Component({
  selector: 'g-wakings',
  imports: [Info, RouterLink, AttemptRubric, Err, ShortTimePipe, KeyValuePipe],
  template: `
<div class="page-title"><h1>wakings</h1><g-info topic="wakings" /></div>
<g-err [error]="r.error()" what="the wakings" />
@if (r.hasValue()) {
  @let v = r.value();
  <p>A waking is one conversation with the model.</p>
  <table>
    <tr><th>when</th><th>sensor</th><th>model</th><th>voice</th><th>run</th><th>prompt</th><th>attempts</th><th>took</th></tr>
    @for (w of v.wakings; track w.id) {<tr>
      <td><a [routerLink]="['/work/wakings', w.id]">{{ w.started | shortTime }}</a></td>
      <td>{{ w.sensor }}@if (w.zombie) { <span class="tag zombie-tag" title="self-contained task without Ghost’s diary">zombie</span>}</td>
      <td class="by">{{ w.model || '—' }}
        @if (w.configured && w.configured !== w.model) { <span class="tag sev-warn">config: {{ w.configured }}</span>}</td>
      <td class="by">{{ w.voice || '—' }}</td>
      <td class="dim"><a [routerLink]="['/work/runs', w.runId]">{{ w.runId }}</a></td>
      <td class="dim">{{ w.promptBytes }} B</td>
      <td><span [style.font-weight]="w.retries ? 'bold' : null">
        @for (reason of w.chain.split(' → '); track $index; let first = $first) {
          @if (!first) {{{ ' → ' }}}
          <g-attempt-rubric [reason]="reason" [task]="w.sensor" [voice]="w.voice" />
        }
      </span></td>
      <td class="dim">{{ w.duration }}</td>
    </tr>}
  </table>
  @if (!v.wakings.length) {<p class="note">No wakings yet.</p>}
  @if (v.cache.length || (v.stats | keyvalue).length) {
    <details><summary>Last 7 days · outcomes and performance</summary>
      @if ((v.stats | keyvalue).length) {
        <p class="note">Outcomes
          @for (s of v.stats | keyvalue; track s.key) {
            <code><g-attempt-rubric [reason]="s.key" [label]="s.key + '×' + s.value" /></code>{{ ' ' }}
          }
        </p>
      }
      @if (v.cache.length) {
        <p class="note">Prompt cache</p>
        <table class="cache">
          <tr><th>waking</th><th>attempts</th><th>from cache</th><th>read fresh</th><th>share</th><th>saved</th></tr>
          @for (c of v.cache; track c.kind) {<tr>
            <td>{{ c.kind }}</td><td>{{ c.attempts }}</td><td>{{ c.cached }}</td><td>{{ c.fresh }}</td>
            <td>{{ c.sharePct }}%</td><td>@if (c.savedS) {{{ c.savedS }} s} @else {<span class="dim">—</span>}</td>
          </tr>}
        </table>
      }
    </details>
  }
}`,
})
export class WakingsPage {
  protected r = read.wakings();
}
