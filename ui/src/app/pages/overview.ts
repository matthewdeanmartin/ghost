import { Component } from '@angular/core';
import { RouterLink } from '@angular/router';
import { errorText, read } from '../api/api';
import { By } from '../shared/parts';
import { SevClassPipe, ShortPipe, ShortTimePipe } from '../shared/pipes';

@Component({
  selector: 'g-overview',
  imports: [RouterLink, By, SevClassPipe, ShortPipe, ShortTimePipe],
  template: `
<h1>What the ghost is up to</h1>
@if (o.error()) {<div class="err">Could not read the overview: {{ err() }}</div>}
@if (o.hasValue()) {
  @let v = o.value();
  <p class="sub">Last delivered run
    {{ v.lastRunAgoH < 0 ? 'never' : v.lastRunAgoH.toFixed(1) + ' hours ago' }}.</p>
  @if (v.stale) {<div class="warn"><b>No recent run.</b> The last delivered run is older than
    twice the schedule interval ({{ v.everyHours }} h). Is the scheduled task still registered?
    <code>ghost schedule status</code></div>}
  @if (v.pending.length) {<div class="warn"><b>{{ v.pending.length }} proposal(s) waiting on you.</b>
    <a routerLink="/approvals">Review them</a>.</div>}
  <div class="cards">
    <div class="card"><b>{{ v.runs }}</b><span>runs</span></div>
    <div class="card"><b>{{ v.readings }}</b><span>readings</span></div>
    <div class="card"><b>{{ v.findingsTotal }}</b><span>findings</span></div>
    <div class="card"><b>{{ v.letters }}</b><span>letters</span></div>
    <div class="card"><b>{{ v.pending.length }}</b><span>awaiting approval</span></div>
  </div>
  @if (v.failing.length) {
    <h2>Sensors failing right now</h2>
    <table><tr><th>sensor</th><th>readings</th><th>failures</th><th>last seen</th></tr>
    @for (f of v.failing; track f.sensor) {<tr><td class="mono">{{ f.sensor }}</td><td>{{ f.readings }}</td>
      <td>{{ f.failures }}</td><td class="dim">{{ f.lastSeen | shortTime }}</td></tr>}
    </table>
    <p class="sub">A failing sensor is not necessarily a failing machine: Docker being switched
    off is an environment fact, and the ghost still delivers.</p>
  }
  <h2>Recent findings</h2>
  @if (v.findings.length) {
    <table><tr><th>when</th><th>sensor</th><th>severity</th><th>finding</th><th>written by</th></tr>
    @for (f of v.findings; track f.id) {<tr>
      <td class="dim">{{ f.createdAt | shortTime }}</td>
      <td class="mono">{{ f.sensor }}</td>
      <td><span class="tag" [class]="f.severity | sevClass">{{ f.severity }}</span>
        @if (f.trigger === 'sim') { <span class="tag sim">sim</span>}
        @if (f.voided) { <span class="tag void">void</span>}</td>
      <td>{{ f.body }}@if (f.because) {<div class="because">{{ f.because }}</div>}</td>
      <td><g-by [model]="f.model" [wakingId]="f.wakingId" [temp]="f.temp" [attempt]="f.attempt" [voice]="f.voice" [rule]="f.rule" /></td>
    </tr>}
    </table>
  } @else {<div class="empty">No findings yet. Run <code>ghost run --once</code>.</div>}
  <h2>Recent runs</h2>
  <table><tr><th>run</th><th>trigger</th><th>outcome</th><th>readings</th><th>findings</th><th>started</th></tr>
  @for (r of v.recentRuns; track r.runId) {<tr>
    <td class="mono"><a [routerLink]="['/run', r.runId]">{{ r.runId | short: 22 }}</a></td>
    <td>@if (r.trigger === 'sim') {<span class="tag sim">sim</span>} @else {{{ r.trigger }}}</td>
    <td>{{ r.outcome }}</td><td>{{ r.readings }}</td><td>{{ r.findings }}</td>
    <td class="dim">{{ r.startedAt | shortTime }}</td>
  </tr>}
  </table>
}`,
})
export class OverviewPage {
  protected o = read.overview();
  protected err = () => errorText(this.o.error());
}
