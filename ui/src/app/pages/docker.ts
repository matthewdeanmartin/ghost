import { Capabilities } from '../capabilities';
import { Component, inject } from '@angular/core';
import { READ_ONLY } from '../api/read-only';
import { RouterLink } from '@angular/router';
import { read } from '../api/api';
import { DockerAction } from '../api/types';
import { Err, Outcome } from '../shared/parts';
import { ShortTimePipe } from '../shared/pipes';

const engineWords: Record<string, string> = {
  ok: 'answering',
  unreachable: 'not answering (the app is up)',
  down: 'not running',
};

const sigWords: Record<string, string> = {
  pause_failed: 'Resource Saver pause failed',
  engine_no_route: 'no route to the engine',
  engine_refused: 'engine refused connections',
  vm_no_answer: 'VM did not answer',
  wsl_failed: 'WSL failed',
  update_offline: 'update check offline',
};

/** Enough of Docker to see what the ghost did to it, and why (S40). */
@Component({
  selector: 'g-docker',
  imports: [Err, Outcome, ShortTimePipe, RouterLink],
  template: `
<h1>docker</h1>
<g-err [error]="r.error()" what="Docker" />
@if (r.hasValue()) {
  @let p = r.value();
  @let d = p.desktop;
  <section class="desktop">
    <h2>Docker Desktop @if (d.takenAt) {<span class="asof">as of {{ d.takenAt | shortTime }}</span>}</h2>
    @if (!d.takenAt) {<p class="empty">No reading yet.</p>} @else {
      <p>app: {{ d.appRunning ? 'running' : 'not running' }} · engine: {{ engine(d.engine, d.engineErr) }}</p>
      <p>version {{ d.desktopVersion }} · Resource Saver: {{ d.resourceSaver ? 'on' : 'off' }}</p>
      @if (d.resourceSaver) {<p class="warn saver">Resource Saver paused and hung Docker's VM on 2026-12-10; the ghost watches for it.</p>}
      <p>docker on PATH: {{ d.clientVersion }} at <code>{{ d.clientPath }}</code></p>
      @if (d.cliShadowed) {<p class="warn shadowed">Older than the {{ d.bundledCli }} Docker Desktop ships.</p>}
      <h3>Known failures in its log (two days)</h3>
      @if (d.signatures.length) {
        <table class="sigs"><tr><th>failure</th><th>times</th><th>first</th><th>last</th></tr>
          @for (s of d.signatures; track s.id) {<tr>
            <td>{{ sig(s.id) }}</td><td>{{ s.count }}</td>
            <td class="dim">{{ s.first | shortTime }}</td><td class="dim">{{ s.last | shortTime }}</td></tr>}
        </table>
      } @else {<p class="empty sigs-none">None.</p>}
      <h3>Other errors in its log</h3>
      @if (d.unknown.length) {
        <ul class="unknown">@for (u of d.unknown; track $index) {<li><code>{{ u.count }}×</code> <span class="mono">{{ u.text }}</span></li>}</ul>
      } @else {<p class="empty unknown-none">None.</p>}
    }
  </section>

  @let c = p.containers;
  <section class="containers">
    <h2>Containers @if (c.takenAt) {<span class="asof">as of {{ c.takenAt | shortTime }}</span>}</h2>
    <p><a routerLink="/observe/sensors/docker_cpu">Container CPU readings and findings</a></p>
    @if (!c.takenAt) {<p class="empty">No reading yet.</p>}
    @else if (c.daemonDown) {<p class="empty">Docker is not running.</p>}
    @else {
      <p>{{ c.running }} running, {{ c.stopped }} stopped, {{ c.unhealthy }} unhealthy</p>
      @if (c.list.length) {
        <table><tr><th>name</th><th>state</th><th>health</th><th>status</th></tr>
          @for (x of c.list; track x.name) {<tr><td class="mono">{{ x.name }}</td><td>{{ x.state }}</td>
            <td>{{ x.health }}</td><td class="dim">{{ x.status }}</td></tr>}
        </table>
      }
      @if (c.hidden) {<p class="dim">{{ c.hidden }} lab container(s) not shown</p>}
    }
  </section>

  @if (site.has('immich') && p.immich.configured) {
    @let i = p.immich;
    <section class="immich">
      <h2>Immich @if (i.takenAt) {<span class="asof">as of {{ i.takenAt | shortTime }}</span>}</h2>
      @if (!i.takenAt) {<p class="empty">No reading yet.</p>} @else {
        <p>{{ i.up }} of 3 up · {{ i.answering ? 'answering' : 'not answering' }}@if (i.version) { · version {{ i.version }}}@if (i.latest) { · latest {{ i.latest }}}</p>
        @if (i.exposed) {<p class="warn exposed">Port 2283 is open to the network. To keep it on this laptop, change its ports line to '127.0.0.1:2283:2283'.</p>}
      }
    </section>
  }

  @if (p.calibre.configured) {
    @let c = p.calibre;
    <section>
      <h2>Calibre-Web @if (c.takenAt) {<span class="asof">as of {{ c.takenAt | shortTime }}</span>}</h2>
      @if (!c.takenAt) {<p class="empty">No reading yet.</p>}
      @else if (c.dockerDown) {<p>Docker is stopped.</p>}
      @else {
        <p>{{ c.up ? 'Container running' : 'Container stopped or missing' }} · {{ c.answering ? 'sign-in page answering' : 'no response' }}
          @if (c.version) { · installed {{ c.version }}} @if (c.latest) { · latest {{ c.latest }}}</p>
        @if (c.exposed) {<p class="warn">The book library has a port open beyond loopback.</p>}
      }
      <p><a routerLink="/books">Books and library setup</a></p>
      @if (!readOnly) {<a href="http://127.0.0.1:8083/">Open Calibre-Web</a>}
    </section>
  }
  @let k = p.disk;
  <section class="space">
    <h2>Space @if (k.takenAt) {<span class="asof">as of {{ k.takenAt | shortTime }}</span>}</h2>
    @if (!k.takenAt) {<p class="empty">No reading yet.</p>}
    @else if (k.daemonDown) {<p class="empty">Docker is not running.</p>}
    @else {<p>reclaimable: images {{ k.imagesGb.toFixed(1) }} GB, volumes {{ k.volumesGb.toFixed(1) }} GB, build cache {{ k.buildCacheGb.toFixed(1) }} GB</p>}
  </section>

  <section class="did">
    <h2>What the ghost did</h2>
    @for (a of p.actions; track $index) {
      <div class="action"><span class="dim">{{ a.at | shortTime }}</span> {{ a.summary }} ·
        <span class="tag" [class]="stateClass(a)">{{ a.state }}</span>@if (a.note) { · {{ a.note }}}
        @if (a.outcome) { · <g-outcome [outcome]="a.outcome" [evidence]="a.evidence" />}
        @if (a.findingBody) {<div class="because">{{ a.findingBody }}</div>}</div>
    } @empty {<p class="empty">The ghost has not touched Docker in the last 30 days.</p>}
  </section>
}`,
})
export class DockerPage {
  protected site = inject(Capabilities);
  protected readOnly = inject(READ_ONLY);
  protected r = read.docker();
  protected engine(e: string, err: string): string {
    if (e === 'error') return `error: ${err}`;
    return engineWords[e] ?? e;
  }
  protected sig(id: string): string {
    return sigWords[id] ?? id;
  }
  protected stateClass(a: DockerAction): string {
    return a.state === 'waiting for you' ? 'sev-warn' : a.state === 'declined' ? 'void' : 'sev-info';
  }
}
