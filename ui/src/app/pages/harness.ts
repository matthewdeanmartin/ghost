import { Capabilities } from '../capabilities';
import { Component, inject, computed } from '@angular/core';
import { LlamaRuntime } from './llama-runtime';
import { RouterLink } from '@angular/router';
import { read } from '../api/api';
import { Err } from '../shared/parts';
import { ShortTimePipe } from '../shared/pipes';

/** The model server the ghost thinks with (S38). */
@Component({
  selector: 'g-harness-model',
  imports: [Err, ShortTimePipe, RouterLink, LlamaRuntime],
  template: `
<h1>model</h1>
@if (site.has('picker')) {<a routerLink="/harness/picker">Compare and choose a model</a>}
<p><a href="bench/bees.html">Bee Bench · mini PC</a> · <a href="bench/scaling.html">CPU and GPU</a> · <a href="bench/">Ghost Bench · Lenovo</a></p>
<g-err [error]="r.error()" what="the model server" />
@if (r.hasValue()) {
  @let h = r.value();
  <g-llama-runtime [model]="h">
    <button type="button" (click)="r.reload()" [disabled]="r.isLoading()">Check again</button>
  </g-llama-runtime>
  @let a = h.assistance;
  <details class="section-panel">
    <summary>Paid assistance · {{a.status}}</summary>
    @if (a.mode==='cloud') {
      <p>{{a.model}} handles Ghost’s text work. {{a.model.includes('luna') ? 'Sol' : 'Sonnet'}} can help with one health review per day.</p>
    } @else if (a.mode!=='local') {
      <p>{{a.model}} · {{a.mode === 'hosted-first' ? 'Hosted first' : 'Local first'}} · One health review per day</p>
    }
    <p><a routerLink="/settings">Routing, credentials and estimated expenses →</a></p>
    <table class="kv">
      <caption>Health assistance · last 30 days · estimated charges</caption>
      <tr><th>Attempts</th><td>{{a.usage.attempts}}</td></tr>
      <tr><th>Decisions</th><td>{{a.usage.decisions}}</td></tr>
      <tr><th>Reported charges</th><td>USD {{a.usage.cost.toFixed(6)}}</td></tr>
      @if (a.usage.unpriced) {<tr><th>Missing prices</th><td>{{a.usage.unpriced}}</td></tr>}
    </table>
  </details>
  <h2>In the shell</h2>
  <table class="kv">
    <tr><th>avatar</th><td>{{ h.shell.avatar }} · {{ h.shell.machineModel }}</td></tr>
    <tr><th>loaded</th><td>@if (h.shell.up) {<b>{{ h.shell.loaded }}</b>} @else {<span class="bad">{{ h.runtime.profile === 'go-only' ? 'disabled by profile' : 'model server not answering' }}</span>}</td></tr>
    <tr><th>context size</th><td>{{ h.shell.ctx || '—' }}</td></tr>
    <tr><th>configured</th><td>{{ h.shell.configured }}@if (h.shell.mismatch) { <span class="bad">(not what is loaded)</span>}</td></tr>
    <tr><th>voice</th><td>{{ h.shell.voice }}</td></tr>
    <tr><th>temperature by attempt</th><td>{{ h.shell.ladder }}</td></tr>
    <tr><th>max out</th><td>{{ h.shell.maxTokens }} tok</td></tr>
    <tr><th>reflection</th><td>{{ h.shell.reflection ? 'on' : 'off' }}</td></tr>
  </table>

  @if (!h.shell.up && h.runtime.profile !== 'go-only') {
    <h2>Recover the model server</h2>
    <p>The model probe failed. <code>{{ h.shell.probeError }}</code></p>
    @if (h.runtime.profile === 'lenovo') {
    <p>Check the <a routerLink="/harness/tasks">Ghost model server task</a>.
      If it is Ready, run <code>schtasks /Run /TN "Ghost model server"</code> in PowerShell.
      If it exits again, check <code>llama-server.log</code> in the model launcher's state folder under <code>run</code>.</p>
    } @else {
      <p>Verify the local server is listening on the configured endpoint and check its startup log.</p>
    }

  }
  @if (site.has('hardware') || h.gpu.read) {
  <h2>Video memory</h2>
  @if (h.gpu.read) {
    <p class="vram-text">@if (h.gpu.totalMb) { {{ h.gpu.usedMb }} of {{ h.gpu.totalMb }} MB in use.}
      {{ h.gpu.placement }}
      <span class="dim">· {{ h.gpu.gpu }} · read {{ h.gpu.takenAt | shortTime }}</span></p>
    <svg class="bar" viewBox="0 0 720 18" width="100%" height="18" role="img" aria-label="video memory in use">
      <rect x="0" y="0" width="720" height="18" rx="4" fill="var(--panel)" stroke="var(--line)" />
      <rect x="0" y="0" [attr.width]="vramW()" height="18" rx="4" fill="var(--accent)" />
    </svg>
  } @else {<p class="empty">No GPU reading yet.</p>}}

  @if (h.runtime.profile !== 'go-only') {
  <h2>The slot</h2>
  @if (h.recovery.enabled) {
    <p>Automatic recovery is on. Ghost checks before waking and every five minutes while the admin site is running.</p>
    @if (h.recovery.attempt) {<p>Last restart attempt · {{ h.recovery.attempt | shortTime }} · {{ h.recovery.outcome }}</p>}
  }
  @if (h.slot.up) {
    <p class="slot-text">{{ h.slot.tokens }} tokens held · {{ h.slot.unknown ? 'activity unknown' : h.slot.busy ? 'busy' : 'idle' }}</p>
  } @else {<p class="empty">The model server did not answer.</p>}

  }
  @if (site.has('tasks') || h.warm.file) {
  <h2>Warm start</h2>
  @if (h.warm.file) {
    <p class="warm-text"><code>{{ h.warm.file }}</code>, {{ h.warm.sizeMb.toFixed(1) }} MB, saved {{ h.warm.savedAt | shortTime }}</p>
  } @else {<p class="empty">No warm-start file yet: one is saved after the first successful reflection.</p>}}

  <h2>What the cache saved</h2>
  @if (h.cache.length) {
    <table class="cache">
      <tr><th>waking</th><th>attempts</th><th>from cache</th><th>read fresh</th><th>share</th><th>saved</th></tr>
      @for (c of h.cache; track c.kind) {<tr>
        <td>{{ c.kind }}</td><td>{{ c.attempts }}</td><td>{{ c.cached }}</td><td>{{ c.fresh }}</td>
        <td>{{ c.sharePct }}%</td><td>@if (c.savedS) {{{ c.savedS }} s} @else {<span class="dim">—</span>}</td>
      </tr>}
    </table>
  } @else {<p class="empty">No wakings in the last 7 days.</p>}
}`,
})
export class HarnessModelPage {
  protected site = inject(Capabilities);
  protected r = read.harnessModel();
  protected vramW = computed(() => {
    const g = this.r.hasValue() ? this.r.value().gpu : null;
    if (!g || !g.totalMb) return 0;
    return Math.max(0, Math.min(720, (720 * g.usedMb) / g.totalMb));
  });
}

/** Where the ghost keeps itself, by size (S38). */
@Component({
  selector: 'g-harness-storage',
  imports: [Err, ShortTimePipe, RouterLink],
  template: `
<h1>storage</h1>
@if (site.has('backups')) {<a routerLink="/harness/backups">Identity backups</a>}
<g-err [error]="r.error()" what="the state folder" />
@if (r.hasValue()) {
  @let s = r.value();
  <p class="sub"><code>{{ s.stateDir }}</code></p>
  <table class="storage">
    <tr><th>file</th><th>size</th><th>changed</th></tr>
    @for (f of s.files; track f.name) {<tr>
      <td class="mono">{{ f.name }}</td>
      <td>@if (f.exists) {{{ f.mb.toFixed(1) }} MB@if (f.files) {&nbsp;<span class="dim">in {{ f.files }} file(s)</span>}} @else {<span class="dim">none</span>}</td>
      <td class="dim">{{ f.changed | shortTime }}</td>
    </tr>}
  </table>
}`,
})
export class HarnessStoragePage {
  protected site = inject(Capabilities);
  protected r = read.harnessStorage();
}
