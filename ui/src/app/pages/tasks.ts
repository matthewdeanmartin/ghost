import { Component } from '@angular/core';
import { RouterLink } from '@angular/router';
import { read } from '../api/api';
import { Err } from '../shared/parts';
import { ShortTimePipe } from '../shared/pipes';

const okVerdicts = new Set(['ok', 'running', 'ok (partial run)']);

@Component({
  selector: 'g-tasks',
  imports: [Err, RouterLink, ShortTimePipe],
  template: `
<h1>tasks</h1>
<p class="note">The four Windows scheduled tasks that keep the ghost alive: the wake-up, this site, the canary's site, and the model server.</p>
<p class="note">The three Windows scheduled tasks that keep the ghost alive: the wake-up, this site, and the model server.</p>
<g-err [error]="r.error()" what="the harness reading" />
@if (r.hasValue()) {
  @let t = r.value();
  <p class="sub">The ghost's own service. Every value here was read by Go
    @if (t.read) {at {{ t.takenAt | shortTime }}, and is re-read every 5 minutes}.
    Nothing on this page was written by a model.</p>
  @if (!t.read) {<div class="empty">Not read yet: the first check runs a few seconds after the site starts.</div>}
  @else if (!t.readOk) {<div class="empty">The harness check failed: {{ t.readErr }}</div>}
  @else {
    @if (t.critical.length || t.warning.length) {
      <h2>Needs attention</h2><ul>
        @for (c of t.critical; track $index) {<li><span class="tag sev-crit">critical</span> {{ c }}</li>}
        @for (w of t.warning; track $index) {<li><span class="tag sev-warn">warning</span> {{ w }}</li>}
      </ul>
    } @else {<p>All healthy.</p>}

    <h2>Scheduled and logon tasks</h2>
    <table><tr><th>task</th><th>state</th><th>last run</th><th>last result</th><th>next run</th></tr>
      @for (x of t.tasks; track x.name) {<tr>
        <td class="mono">{{ x.name }}</td>
        <td>@if (x.registered) {{{ x.status }}} @else {<span class="tag sev-warn">not registered</span>}</td>
        <td class="dim">{{ x.lastRun }}</td>
        <td>@if (ok(x.verdict)) {{{ x.verdict }}} @else {<span class="tag sev-warn">{{ x.verdict }}</span>}</td>
        <td class="dim">{{ x.nextRun }}</td>
      </tr>}
    </table>
    <p class="note"><b>Ghost</b> wakes the production ghost every {{ t.everyHours }} hours
      (<code>ghost run --prod</code>). <b>Ghost admin site</b> starts this site at logon and re-checks
      every 5 minutes, starting it again if it has died. <b>Ghost model server</b> starts llama-server
      on the NVIDIA card at logon. <b>Ghost canary site</b> serves the canary's record the same way,
      always up, with no promises about stability. All four run as you, unelevated, only while you are logged on.
      Install, inspect or remove them with <code>ghost schedule install|status|remove</code>; read the
      exact XML first with <code>ghost schedule xml</code>.</p>

    <h2>Record and logs</h2>
    <table><tr><th>what</th><th>size</th><th></th></tr>
      <tr><td>database</td><td>{{ t.dbMb.toFixed(1) }} MB</td>
        <td>@if (t.dbCheck === 'ok') {integrity ok} @else {<span class="tag sev-crit">{{ t.dbCheck }}</span>}</td></tr>
      <tr><td>write-ahead log</td><td>{{ t.walMb.toFixed(1) }} MB</td><td class="dim">warns above 256 MB</td></tr>
      @for (l of t.logs; track l.name) {<tr><td class="mono">{{ l.name }}</td>
        <td>@if (l.exists) {{{ l.mb.toFixed(1) }} MB} @else {<span class="dim">absent</span>}</td>
        <td class="dim">warns above 512 MB</td></tr>}
      <tr><td>last scheduled run</td>
        <td>@if (t.lastScheduledAgoH < 0) {<span class="dim">none yet</span>} @else {{{ t.lastScheduledAgoH.toFixed(1) }} h ago}</td>
        <td class="dim">{{ t.lastScheduledStatus }}</td></tr>
    </table>
  }

  <h2>This site</h2>
  <table>
    <tr><td>address</td><td class="mono">{{ t.url }}</td></tr>
    <tr><td>bound to</td><td>127.0.0.1 only: unreachable from any network, hotel Wi-Fi included</td></tr>
    <tr><td>encryption</td><td>@if (t.tls) {HTTPS, certificate for {{ t.certNames }}, {{ t.certDays }} days left}
      @else {<span class="tag sev-warn">plain HTTP</span>: run <code>ghost tls</code> for the steps}</td></tr>
    <tr><td>who it answers</td><td>@if (t.sameUser) {only programs running as the Windows user who runs the
      ghost. No prompt: Windows says which process opened each connection. Other accounts, containers, WSL
      and services are refused. It cannot tell your browser from other code running as you.}
      @else {<span class="tag sev-warn">any local program</span>}</td></tr>
    <tr><td>post office</td><td>{{ t.postOffice }}. Mail for you and the ghost, delivered only on this
      machine, to the same Windows user. <a routerLink="/help/thunderbird">Thunderbird</a></td></tr>
  </table>
}`,
})
export class TasksPage {
  protected r = read.tasks();
  protected ok = (v: string) => okVerdicts.has(v);
}
