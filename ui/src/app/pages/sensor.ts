import { Capabilities } from '../capabilities';
import { Component, inject, input } from '@angular/core';
import { RouterLink } from '@angular/router';
import { read } from '../api/api';
import { Spark } from '../shared/spark';
import { By, Err } from '../shared/parts';
import { SevClassPipe, ShortTimePipe } from '../shared/pipes';

/** One sensor: how the ghost reads it, what it read, what it concluded (S41). */
@Component({
  selector: 'g-sensor',
  imports: [RouterLink, By, Err, Spark, SevClassPipe, ShortTimePipe],
  template: `
<h1>{{ name() }}</h1>
<p class="sub"><a routerLink="/observe/sensors">all sensors</a></p>
<g-err [error]="r.error()" what="this sensor" />
@if (r.hasValue()) {
  @let d = r.value();
  <h2>How the ghost reads it</h2>
  @if (site.has('automation')) {<p><a routerLink="/work/runbooks" [queryParams]="{sensor: name()}">Find runbooks for this sensor →</a></p>}
  <p>tier {{ d.tier }}</p>
  @if (d.rules.length) {
    <ul class="rules">@for (ru of d.rules; track ru.id) {<li><code>{{ ru.id }}</code>: {{ ru.knows }}</li>}</ul>
  } @else {<p class="empty">No rule speaks for this sensor: when it is interesting, a small model judges it.</p>}

  <g-err [error]="history.error()" what="sensor history" />
  @if (history.hasValue() && history.value().length) {
    <h2>History</h2>
    @for (s of history.value(); track s.label) {
      <h3>{{ s.label }} · last 30 days</h3>
      <g-spark [points]="s.points" [label]="s.label" [unit]="' ' + s.unit"
        [warning]="s.warning" [warningLabel]="s.warningLabel" />
    }
  }

  <h2>Recent readings</h2>
  @if (d.readings.length) {
    <table class="readings"><tr><th>when</th><th>ok</th><th>severity</th><th>summary</th></tr>
      @for (x of d.readings; track x.id) {<tr>
        <td class="dim">{{ x.takenAt | shortTime }}</td>
        <td>@if (x.ok) {ok} @else {<span class="tag sev-warn">failed</span>}</td>
        <td>@if (x.severity) {<span class="tag" [class]="x.severity | sevClass">{{ x.severity }}</span>}</td>
        <td>@if (x.ok) {
            <details><summary>{{ x.summary || 'the reading' }}</summary><pre class="flat">{{ x.payload }}</pre></details>
          } @else {<span class="dim">{{ x.err }}</span>}</td>
      </tr>}
    </table>
  } @else {<p class="empty">No readings yet.</p>}

  <h2>Its findings</h2>
  @if (d.findings.length) {
    <table><tr><th>when</th><th>sev</th><th>finding</th><th>written by</th></tr>
      @for (f of d.findings; track f.id) {<tr>
        <td class="dim">{{ f.createdAt | shortTime }}</td>
        <td><span class="tag" [class]="f.severity | sevClass">{{ f.severity }}</span></td>
        <td>{{ f.body }}@if (f.because) {<div class="because">{{ f.because }}</div>}</td>
        <td><g-by [model]="f.model" [wakingId]="f.wakingId" [temp]="f.temp" [attempt]="f.attempt" [voice]="f.voice" [rule]="f.rule" /></td>
      </tr>}
    </table>
  } @else {<p class="empty">It has never produced a finding.</p>}
}`,
})
export class SensorPage {
  protected site = inject(Capabilities);
  name = input.required<string>();
  protected r = read.sensor(() => this.name());
  protected history = read.history(() => this.name());
}
