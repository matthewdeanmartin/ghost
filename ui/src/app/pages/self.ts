import { Info } from '../shared/info';
import { Capabilities } from '../capabilities';
import { Component, inject, signal } from '@angular/core';
import { READ_ONLY } from '../api/read-only';
import { RouterLink } from '@angular/router';
import { read, Writes, errorText } from '../api/api';
import { Err, View } from '../shared/parts';
import { ShortTimePipe } from '../shared/pipes';

/** The charter, buddha_nature.md. */
@Component({
  selector: 'g-self',
  imports: [Err, View],
  template: `
<h1>self</h1>
<g-err [error]="r.error()" what="the charter" />
@if (r.hasValue()) {
  @let t = r.value();
  @if (t.missing) {
    <p class="note">No <code>buddha_nature.md</code> yet at <code>{{ t.path }}</code>.<br><br>
      Copy the repository's BUDDHA_NATURE.template.md here to give reflection a charter.</p>
  } @else {
    <p class="note">Who this Ghost is. The caretaker reads it, and Go takes its character card from it. The daily page is written without it, because in tests it added nothing.
      <code>{{ t.path }}</code> · {{ t.bytes }} bytes.</p>
    <g-view [(exact)]="exact" />
    @if (exact()) {<pre class="prompt whole">{{ t.text }}</pre>} @else {<div class="md" [innerHTML]="t.html"></div>}
  }
}`,
})
export class SelfPage {
  protected r = read.self();
  protected exact = signal(false);
}

@Component({
  selector: 'g-diary',
  imports: [Info, RouterLink, Err, View, ShortTimePipe],
  template: `
<div class="page-title"><h1>diary</h1><g-info topic="diary" /></div>
<g-err [error]="r.error()" what="the diary" />
@if (r.hasValue()) {
  @let d = r.value();
  <p class="sub">Kept in <code>{{ d.path }}</code> · <a routerLink="/work/wakings">The conversations behind it</a></p>
  <g-view [(exact)]="exact" />
  @if (!d.entries.length) {<p class="note">Nothing recorded yet.</p>}
  @for (e of d.entries; track $index) {
    <div class="day" [class.by-ghost]="e.author === 'ghost'" [class.by-go]="e.author === 'go'">
      <div class="day-h">{{ e.at ? (e.at | shortTime) : '(undated)' }}@if (e.byline) { · {{ e.byline }}}</div>
      @if (exact()) {<pre class="prompt whole">{{ e.body }}</pre>} @else {<div class="md day-words" [innerHTML]="e.html"></div>}
    </div>
  }
}`,
})
export class DiaryPage {
  protected r = read.diary();
  protected exact = signal(false);
}

@Component({
  selector: 'g-memory',
  imports: [Info, RouterLink, Err, ShortTimePipe],
  styles: `
    .section-panel {margin-bottom:1rem; min-width:0}
    .entry {padding:0 1rem .9rem; overflow-wrap:anywhere}
    .entry-h {margin:0 -1rem .8rem; padding:.55rem 1rem}
    .entry p {margin:0; line-height:1.55; white-space:pre-wrap}
    .entry p:not(:last-child) {margin-bottom:.6rem}
    form {display:grid; gap:.6rem; margin-top:1rem}
    textarea {box-sizing:border-box; width:100%; min-width:0}
    button {justify-self:start}
  `,
  template: `
<div class="page-title"><h1>Memory</h1><g-info topic="memory" /></div>
<g-err [error]="r.error()" what="memory" />
@if (r.hasValue()) {
  @let m = r.value();
  <section class="section-panel memory-pins">
    <h2>Active messages</h2>
    @for (msg of m.messages; track $index) {
      <article class="entry"><div class="entry-h"><b>{{ msg.sender }}</b> · expires {{ msg.expires | shortTime }}</div>
        <p>{{ msg.body }}</p>@if (msg.runId) {<a [routerLink]="['/work/runs',msg.runId]">Source run →</a>}
      </article>
    } @empty {<p class="empty">No active messages.</p>}
    @if (site.has('writes')) {
    <form (submit)="$event.preventDefault(); pin()">
      <label for="pin-body">Message from {{ m.person }}</label>
      <textarea id="pin-body" rows="2" maxlength="500" [value]="draft()" [disabled]="demo || busy()" (input)="draft.set($any($event.target).value)"></textarea>
      <button type="submit" [disabled]="demo || busy() || !draft().trim()">Pin for 24 hours</button>
      <span role="status">{{ feedback() }}</span>
    </form>}
  </section>
  <section class="section-panel">
    <h2>What happened to Ghost</h2>
    <p class="sub">Go keeps these and brings back the few that belong with today’s page.@if (m.born) { This Ghost moved in {{ m.born | shortTime }}.}</p>
    @if (m.waiting) {<p>Looking forward to: <b>{{ m.waiting }}</b></p>}
    @if (m.moments.length) {
      <table><tbody>@for (x of m.moments; track x.id) {
        <tr><td class="dim">{{ x.day }}</td><td>@if (x.kind === 'hope') {<span class="dim">Hoped to </span>}@else if (x.kind === 'like') {<span class="dim">Said </span>}{{ x.text }}</td></tr>
      }</tbody></table>
    } @else {<p class="empty">Nothing yet. The garden and the guessing game come once a day.</p>}
  </section>
  <section class="section-panel">
    <h2>Notes to itself</h2>
    @for (n of m.notes; track n.id) {
      <article class="entry" [class.dim]="n.putAwayAt">
        <div class="entry-h">{{ n.writtenBy === 'go' ? 'Go' : 'Ghost · ' + n.writtenBy }} · {{ n.job || 'reflection' }} · {{ n.writtenAt | shortTime }}</div>
        <p>{{ n.body }}</p>
        @if (n.putAwayAt) {<span>Put away {{ n.putAwayAt | shortTime }} · {{ n.why }}</span> }
        @if (n.wakingId) {<a [routerLink]="['/work/wakings', n.wakingId]">Source waking →</a>}
      </article>
    } @empty {<p class="empty">No notes yet.</p>}
  </section>
  @if (m.requests.length) {
    <section class="section-panel"><h2>Recent memory requests</h2>
      @for (req of m.requests; track req.wakingId) {
        <article class="entry"><div class="entry-h">Ghost · {{ req.sensor }} · {{ req.when | shortTime }}</div>
          <p>{{ req.action === 'recall' ? 'Look up' : req.action === 'remember' ? 'Keep' : 'Put away memory #' }} {{ req.value }}</p>
          <a [routerLink]="['/work/wakings',req.wakingId]">Read request</a> · <a [routerLink]="['/work/runs',req.runId]">Follow the decision →</a>
        </article>
      }
    </section>
  }
  <section class="section-panel"><h2>Feedback and decisions</h2>
    @for (item of m.memories; track $index) {
      <article class="entry"><div class="entry-h">{{ item.who }} · {{ item.when | shortTime }}</div>
        <p>{{ item.what }}</p>@if (item.runId) {<a [routerLink]="['/work/runs',item.runId]">Source run →</a>}
      </article>
    } @empty {<p class="empty">No feedback or decisions recorded.</p>}
  </section>
}`,
})
export class MemoryPage {
  protected site = inject(Capabilities);
  protected r = read.memory();
  protected demo = inject(READ_ONLY);
  protected draft = signal('');
  protected feedback = signal('');
  protected busy = signal(false);
  private writes = inject(Writes);
  protected pin() {
    const body = this.draft().trim();
    if (!body || this.demo || this.busy()) return;
    this.busy.set(true);
    this.feedback.set('');
    this.writes.pin({body}).subscribe({
      next: () => {this.busy.set(false); this.draft.set(''); this.feedback.set('Pinned for 24 hours.'); this.r.reload();},
      error: e => {this.busy.set(false); this.feedback.set(errorText(e));},
    });
  }
}

@Component({
  selector: 'g-mail',
  imports: [Err, View, RouterLink, ShortTimePipe],
  template: `
<h1>mail</h1>
<g-err [error]="r.error()" what="the mail" />
@if (r.hasValue()) {
  @let m = r.value();
  <p class="sub">Kept in <code>{{ m.dir }}</code> · <a routerLink="/help/thunderbird">Read in Thunderbird</a></p>
  <g-view [(exact)]="exact" />
  @if (m.replies.length) {
    <h2>From you</h2>
    @for (x of m.replies; track $index) {
      @if (x.accepted) {
        <div class="entry reply">
          <div class="entry-h">{{ x.received | shortTime }} · <b>{{ x.subject }}</b></div>
          <div class="md">{{ x.body }}</div>
        </div>
      } @else {
        <p class="dim refused">{{ x.received | shortTime }} · refused, {{ x.why }}: {{ x.from }}, "{{ x.subject }}"</p>
      }
    }
  }
  <h2>From Ghost</h2>
  @for (l of m.letters; track l.file) {
    <div class="entry">
      <div class="entry-h">{{ l.date | shortTime }} · <b>{{ l.subject }}</b> <span class="dim">· {{ l.folder }}</span></div>
      @if (exact()) {<pre>{{ l.body }}</pre>} @else {<div class="md" [innerHTML]="l.html"></div>}
    </div>
  }
  @if (!m.letters.length) {<p class="note">No letters yet.</p>}
}`,
})
export class MailPage {
  protected r = read.mail();
  protected exact = signal(false);
}
