import { Component } from '@angular/core';
import { KeyValuePipe } from '@angular/common';
import { RouterLink } from '@angular/router';
import { read } from '../api/api';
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
  imports: [RouterLink, Err, ShortTimePipe, KeyValuePipe],
  template: `
<h1>memory</h1>
<g-err [error]="r.error()" what="the memory" />
@if (r.hasValue()) {
  @let m = r.value();
  <p class="note">A memory here is something that <b>changes future behaviour</b>: not the
    machine's past, which is on <a routerLink="/work/runs">runs</a>, and not the ghost's own
    narration, which is on <a routerLink="/ghost/diary">diary</a>.<br><br>
    <b>labels</b> are the operator saying a finding mattered or did not, which moves the
    thresholds and the priors. <b>decisions</b> are proposals approved, declined or deferred:
    standing instruction about what may happen again. <b>suggestions</b> are things already
    offered, which must not be offered again until the cooldown expires.<br><br>
    All three come from the existing append-only tables. There is no separate memory file,
    deliberately: "what does it remember" should be answerable from what actually constrains
    it, not from a second store that could disagree.
    @for (c of m.counts | keyvalue; track c.key) { <code>{{ c.key }}×{{ c.value }}</code>}</p>
  <table><tr><th>when</th><th>kind</th><th>what</th><th>who</th></tr>
    @for (x of m.memories; track $index) {<tr>
      <td class="dim">{{ x.when | shortTime }}</td><td>{{ x.kind }}</td><td>{{ x.what }}</td><td class="dim">{{ x.who }}</td>
    </tr>}
  </table>
  @if (!m.memories.length) {<p class="note">Nothing remembered yet. Label a finding or decide a
    proposal and it appears here.</p>}
  <h2>Notes to self</h2>
  <p class="note">Messages the ghost leaves a later waking. <b>Not memories:</b> each is written to be
    read and then put away, by the ghost when it has done its job or by Go after five showings or
    a week. Put away is hidden from the ghost, never erased.</p>
  @if (m.notes.length) {
    <table><tr><th>#</th><th>written</th><th>note</th><th>shown</th><th>by</th><th>put away</th></tr>
      @for (n of m.notes; track n.id) {<tr [class.dim]="n.putAwayAt">
        <td class="mono">{{ n.id }}</td><td class="dim">{{ n.writtenAt | shortTime }}</td>
        <td>{{ n.body }}</td><td>{{ n.shown }}</td>
        <td>@if (n.wakingId) {<a [routerLink]="['/work/wakings', n.wakingId]">{{ n.writtenBy }}</a>} @else {{{ n.writtenBy }}}</td>
        <td>@if (n.putAwayAt) {{{ n.putAwayAt | shortTime }}: {{ n.why }}} @else {<span class="tag sev-info">open</span>}</td>
      </tr>}
    </table>
  } @else {<p class="note">No notes yet. The reflection may leave one with a <code>to self:</code> line.</p>}
}`,
})
export class MemoryPage {
  protected r = read.memory();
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
    <h2>From the ghost</h2>
  }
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
