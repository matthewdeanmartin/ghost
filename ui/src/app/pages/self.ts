import { Capabilities } from '../capabilities';
import { Component, inject, signal } from '@angular/core';
import { READ_ONLY } from '../api/read-only';
import { RouterLink } from '@angular/router';
import { read, Writes, errorText } from '../api/api';
import { Err, Raw } from '../shared/parts';
import { ShortTimePipe } from '../shared/pipes';

/** The charter, buddha_nature.md. */
@Component({
  selector: 'g-self',
  imports: [Err, Raw],
  template: `
<h1>self</h1>
<g-err [error]="r.error()" what="the charter" />
@if (r.hasValue()) {
  @let t = r.value();
  @if (t.missing) {
    <p class="note">No <code>buddha_nature.md</code> yet at <code>{{ t.path }}</code>.<br><br>
      Copy the repository's BUDDHA_NATURE.template.md here to give reflection a charter.</p>
  } @else {
    <p class="note">Ghost reads this charter when it reflects on a run.
      <code>{{ t.path }}</code> · {{ t.bytes }} bytes.</p>
    <div class="md"><g-raw [text]="t.text" /><div [innerHTML]="t.html"></div></div>
  }
}`,
})
export class SelfPage {
  protected r = read.self();
}

@Component({
  selector: 'g-diary',
  imports: [RouterLink, Err, Raw, ShortTimePipe],
  template: `
<h1>diary</h1>
<g-err [error]="r.error()" what="the diary" />
@if (r.hasValue()) {
  @let d = r.value();
  <p class="note"><code>{{ d.path }}</code> · append-only, never trimmed.<br>
    Ghost writes for its next waking, including on quiet days. <b>Bold</b> words, with a
    coloured rule, are the ghost's own, written by the model named in the byline during
    reflection. Plain grey words are a Go record, written by code when reflection was
    unavailable or disabled. A byline of just "Ghost" predates bylines.
    Read the context and reply in <a routerLink="/work/wakings">wakings</a>.</p>
  @if (!d.entries.length) {<p class="note">Nothing recorded yet.</p>}
  @for (e of d.entries; track $index) {
    <div class="day" [class.by-ghost]="e.author === 'ghost'" [class.by-go]="e.author === 'go'">
      <g-raw [text]="e.body" summary="as written" />
      <div class="day-h">{{ e.at ? (e.at | shortTime) : '(undated)' }}@if (e.byline) { · {{ e.byline }}}</div>
      <div class="md day-words" [innerHTML]="e.html"></div>
    </div>
  }
}`,
})
export class DiaryPage {
  protected r = read.diary();
}

@Component({
  selector: 'g-memory',
  imports: [RouterLink, Err, ShortTimePipe],
  template: `
<h1>Memory</h1>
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
    <h2>What Ghost remembers</h2>
    @for (n of m.notes; track n.id) {
      <article class="entry" [class.dim]="n.putAwayAt">
        <div class="entry-h">{{ n.writtenBy === 'go' ? 'Go' : 'Ghost · ' + n.writtenBy }} · {{ n.job || 'reflection' }} · {{ n.writtenAt | shortTime }}</div>
        <p>{{ n.body }}</p>
        @if (n.putAwayAt) {<span>Put away {{ n.putAwayAt | shortTime }} · {{ n.why }}</span> }
        @if (n.wakingId) {<a [routerLink]="['/work/wakings', n.wakingId]">Source waking →</a>}
      </article>
    } @empty {<p class="empty">Ghost hasn’t kept a memory yet.</p>}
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
  <details class="section-panel"><summary>Feedback and decisions ({{ m.memories.length }})</summary>
    @for (item of m.memories; track $index) {
      <article class="entry"><div class="entry-h">{{ item.who }} · {{ item.when | shortTime }}</div>
        <p>{{ item.what }}</p>@if (item.runId) {<a [routerLink]="['/work/runs',item.runId]">Source run →</a>}
      </article>
    } @empty {<p class="empty">No feedback or decisions recorded.</p>}
  </details>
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
  imports: [Err, Raw, RouterLink, ShortTimePipe],
  template: `
<h1>mail</h1>
<g-err [error]="r.error()" what="the mail" />
@if (r.hasValue()) {
  @let m = r.value();
  <p class="note"><code>{{ m.dir }}</code> · read-only, newest first, no threading and no search.
    <a routerLink="/help/thunderbird">Reading these in Thunderbird</a>.</p>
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
      <div class="md"><g-raw [text]="l.body" /><div [innerHTML]="l.html"></div></div>
    </div>
  }
  @if (!m.letters.length) {<p class="note">No letters. Either nothing has needed saying, or the
    Maildir is elsewhere.</p>}
}`,
})
export class MailPage {
  protected r = read.mail();
}
