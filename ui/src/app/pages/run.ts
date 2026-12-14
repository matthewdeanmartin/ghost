import { Info } from '../shared/info';
import { Component, input } from '@angular/core';
import { RouterLink } from '@angular/router';
import { read } from '../api/api';
import { Err, Legend } from '../shared/parts';
import { GoMapPipe, ShortTimePipe } from '../shared/pipes';

@Component({
  selector: 'g-run',
  imports: [Info, RouterLink, Err, Legend, GoMapPipe, ShortTimePipe],
  template: `
<g-err [error]="r.error()" what="this run" />
@if (r.hasValue()) {
  @let d = r.value();
  <div class="page-title"><h1>run {{ d.run.runId }}</h1><g-info topic="runs" /></div>
  <p class="note">{{ d.run.trigger === 'sim' ? 'Replay' : d.run.trigger }} · {{ d.run.outcome }} · started {{ d.run.startedAt | shortTime }}
    @if (d.run.model) { · model <code>{{ d.run.model }}</code>}
    @if (d.run.voice) { · voice <code>{{ d.run.voice }}</code>}</p>
  <div class="mapwrap" [innerHTML]="d.mapSvg | goMap"></div>
  <g-legend />
  <h2>wakings</h2>
  <table><tr><th>waking</th><th>sensor</th><th>attempts</th></tr>
    @for (w of d.wakings; track w.id) {
      <tr><td><a [routerLink]="['/work/wakings', w.id]">{{ w.id }}</a></td><td>{{ w.sensor }}@if (w.zombie) { <span class="tag zombie-tag" title="self-contained task without Ghost’s diary">zombie</span>}</td><td>{{ w.attempts }}</td></tr>
    }
  </table>
  @if (!d.wakings.length) {<p class="note">No conversations in this run.</p>}
}`,
})
export class RunPage {
  id = input.required<string>();
  protected r = read.run(() => this.id());
}
