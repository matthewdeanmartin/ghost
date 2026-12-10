import { Component } from '@angular/core';
import { RouterLink } from '@angular/router';
import { errorText, read } from '../api/api';
import { Icon } from '../design/icon';
import { Outcome } from '../shared/parts';
import { SevClassPipe, ShortTimePipe } from '../shared/pipes';

/** Today (S37): what the ghost says to you, what needs you, what it did, news. */
@Component({
  selector: 'g-overview',
  imports: [Icon, Outcome, RouterLink, SevClassPipe, ShortTimePipe],
  template: `
<h1>Today</h1>
@if (o.error()) {<div class="err">Could not read the overview: {{ err() }}</div>}
@if (o.hasValue()) {
  @let v = o.value();
  <p class="sub last-run">Last delivered run · {{ v.lastRunAgoH < 0 ? 'never' : v.lastRunAgoH.toFixed(1) + ' hours ago' }}</p>
  @if (v.stale) {<div class="warn"><b>No recent run.</b> The last delivered run is older than
    twice the schedule interval ({{ v.everyHours }} h). Is the scheduled task still registered?
    <code>ghost schedule status</code></div>}

  <dl class="metrics">
    <div><dt>Runs</dt><dd>{{ v.runs }}</dd></div>
    <div><dt>Readings</dt><dd>{{ v.readings }}</dd></div>
    <div><dt>Findings</dt><dd>{{ v.findingsTotal }}</dd></div>
    <div><dt>Letters</dt><dd>{{ v.letters }}</dd></div>
  </dl>

  <div class="section-grid">
  <section class="section-panel reflection">
  <h2><g-icon name="ghost" />From the ghost</h2>
  @if (v.note.body) {
    <div class="day by-ghost today-note"><div class="md day-words"><p>{{ v.note.body }}</p></div>
      <div class="day-h">{{ v.note.model }} · {{ v.note.voice }} · {{ v.note.writtenAt | shortTime }}</div></div>
  } @else {
    <p class="empty">No note yet. The ghost writes one when its reflection succeeds; on days it falls back to the Go record there is none.</p>
  }
  <p class="sub"><a routerLink="/ghost/diary">the diary →</a> · <a routerLink="/ghost/mail">read the letters →</a></p>
  </section>

  <section class="section-panel">
  <h2><g-icon name="work" />Needs you</h2>
  @if (v.needsYou.length) {
    <ul class="today-list needs">
    @for (p of v.needsYou; track p.id) {
      <li>{{ p.rationale }} <a routerLink="/work/approvals">decide →</a></li>
    }
    </ul>
  } @else {<p class="empty">Nothing waits for you.</p>}
  </section>

  <section class="section-panel wide">
  <h2><g-icon name="activity" />Done by the ghost</h2>
  @if (v.did.length) {
    <ul class="today-list did">
    @for (d of v.did; track $index) {
      <li><span class="dim">{{ d.when | shortTime }}</span>
        @if (d.link) {<a [routerLink]="d.link">{{ d.what }}</a>} @else {{{ d.what }}}
        @if (d.outcome) { <g-outcome [outcome]="d.outcome" [evidence]="d.evidence" />}
        @if (d.undo) {<div class="undo">undo: <code>{{ d.undo }}</code></div>}</li>
    }
    </ul>
  } @else {<p class="empty">The ghost has not acted in the last two days.</p>}
  </section>

  <section class="section-panel wide">
  <h2><g-icon name="observe" />News</h2>
  @if (v.news.length) {
    <table class="news">
    @for (f of v.news; track f.id) {<tr>
      <td><span class="tag" [class]="f.severity | sevClass">{{ f.severity }}</span></td>
      <td class="mono"><a [routerLink]="['/observe/sensors', f.sensor]">{{ f.sensor }}</a></td>
      <td>{{ f.body }}</td>
      <td class="dim">@if (f.rule) {(rule {{ f.rule }})} @else {(perception)}</td>
    </tr>}
    </table>
  } @else {<p class="empty">The last wake-up found nothing to say.</p>}
  <p class="sub"><a routerLink="/observe/findings">all findings →</a></p>
  </section>

  <section class="section-panel wide">
  <h2><g-icon name="book" />The ghost's own notes</h2>
  <p class="sub">The diary is the ghost writing to itself, so the next waking does its job better.</p>
  @if (v.diary.body) {
    <div class="day" [class.by-ghost]="v.diary.author === 'ghost'" [class.by-go]="v.diary.author === 'go'">
      <div class="day-h">{{ v.diary.at ? (v.diary.at | shortTime) : '(undated)' }}@if (v.diary.byline) { · {{ v.diary.byline }}}</div>
      <div class="md day-words" [innerHTML]="v.diary.html"></div>
    </div>
  }

  </section>
  </div>
  @if (v.canaryUrl) {
    <p class="sub canary-link">The canary ghost, a test avatar with no promises about stability, is at
      <a [href]="v.canaryUrl">{{ v.canaryUrl }}</a>.</p>
  }
}`,
})
export class OverviewPage {
  protected o = read.overview();
  protected err = () => errorText(this.o.error());
}
