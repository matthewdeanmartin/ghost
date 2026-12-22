import { Info } from '../shared/info';
import { Capabilities } from '../capabilities';
import { Component, computed, inject, input, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { read } from '../api/api';
import { Spark } from '../shared/spark';
import { By, Err } from '../shared/parts';
import { SevClassPipe, ShortTimePipe } from '../shared/pipes';

/** One sensor: how the ghost reads it, what it read, what it concluded (S41). */
@Component({
  selector: 'g-sensor',
  imports: [Info, RouterLink, By, Err, Spark, SevClassPipe, ShortTimePipe],
  template: `
<div class="page-title"><h1>{{ name() }}</h1><g-info topic="sensors" /></div>
<p class="sub"><a routerLink="/observe/sensors">all sensors</a></p>
<g-err [error]="r.error()" what="this sensor" />
@if (r.hasValue()) {
  @let d = r.value();
  @if (site.has('automation')) {<p><a routerLink="/work/runbooks" [queryParams]="{sensor: name()}">{{name() === 'winget_outdated' ? 'How to review and update apps →' : 'Find runbooks for this sensor →'}}</a></p>}
  <p>tier {{ d.tier }}</p>
  @if (d.rules.length) {
    <h2>Rules</h2>
    <ul class="rules">@for (ru of d.rules; track ru.id) {<li><code>{{ ru.id }}</code>: {{ ru.knows }}</li>}</ul>
  }

  @if (name() === 'winget_outdated') {
    <h2>WinGet review</h2>
    @if (d.readings[0]?.ok) {
      <p>{{d.upgrades.length}} known updates recorded {{d.readings[0].takenAt | shortTime}}. Refresh with <code>winget upgrade</code> before acting. Older readings may lack a source or show shortened IDs.</p>
      @for (group of batches(); track group.title) {
        <section>
          <h3>{{group.title}} · {{group.items.length}}</h3>
          <p>{{group.note}}</p>
          <div style="overflow-x:auto">
            <table><thead><tr><th>App</th><th>ID</th><th>Installed</th><th>Available</th><th>Source</th></tr></thead>
            <tbody>@for (item of group.items; track $index) {
              <tr><td>{{item.name}}</td><td>{{item.id || 'Check ID'}}</td><td>{{item.installed}}</td><td>{{item.available}}</td><td>{{item.source || 'Check source'}}</td></tr>
            }</tbody></table>
          </div>
        </section>
      } @empty {<p>No matching rows were recorded. Check WinGet directly if you expected updates.</p>}
    } @else {<p>No successful current reading. Check WinGet directly before drawing conclusions.</p>}
  }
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
            <button type="button" class="pick" [attr.aria-pressed]="x.id === shown()?.id" (click)="picked.set(x.id)">{{ x.summary || 'the reading' }}</button>
          } @else {<span class="dim">{{ x.err }}</span>}</td>
      </tr>}
    </table>
    @if (shown(); as x) {
      <h3>What it measured · {{ x.takenAt | shortTime }}</h3>
      <pre class="flat">{{ x.payload }}</pre>
    }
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
  } @else {<p class="empty">No findings yet.</p>}
}`,
})
export class SensorPage {
  protected site = inject(Capabilities);
  name = input.required<string>();
  protected r = read.sensor(() => this.name());
  protected batches = computed(() => {
    const rows = this.r.value()?.upgrades ?? [];
    const everyday = /^(7zip\.7zip|Foxit\.|Mozilla\.|Google\.Chrome|Microsoft\.(Edge|Outlook)|MullvadVPN\.MullvadBrowser|Adobe\.Acrobat|VideoLAN\.)/i;
    const planned = /^(Docker\.|Microsoft\.(WSL|VisualStudio|PowerShell|VCRedist|msodbcsql)|PostgreSQL\.|Twingate\.|Yubico\.|Git\.|Python\.|GoLang\.|OpenJS\.|Anaconda\.|Rustlang\.|IBM\.|GnuPG\.|Datadog\.|Ollama\.|ElementLabs\.|Amazon\.)/i;
    return [
      { title:'Everyday file, mail and web apps', note:'Check frequently used apps first. These groups estimate disruption, not security severity.', items:rows.filter(x => everyday.test(x.id)) },
      { title:'Plan a maintenance window', note:'Check active services, connectivity and development dependencies before updating.', items:rows.filter(x => planned.test(x.id)) },
      { title:'Review individually', note:'Check what uses each app and whether its own updater already handled it.', items:rows.filter(x => !everyday.test(x.id) && !planned.test(x.id)) },
    ].filter(group => group.items.length);
  });
  protected picked = signal(0);
  /** The chosen reading, or the newest that worked. */
  protected shown = computed(() => {
    const ok = (this.r.value()?.readings ?? []).filter(x => x.ok && x.payload);
    return ok.find(x => x.id === this.picked()) ?? ok[0];
  });
  protected history = read.history(() => this.name());
}
