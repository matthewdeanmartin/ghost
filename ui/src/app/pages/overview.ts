import { Capabilities } from '../capabilities';
import { Component, inject, computed } from '@angular/core';
import { RouterLink } from '@angular/router';
import { errorText, read } from '../api/api';
import type { ActivityCount, DailyCounts } from '../api/types';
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
  <p class="sub last-run">Last run · {{ v.lastRunAgoH < 0 ? 'never' : v.lastRunAgoH.toFixed(1) + ' hours ago' }}</p>
  @if (v.stale) {<div class="warn"><b>Schedule overdue.</b> Two intervals of {{ v.everyHours }} hours passed while available without a completed scheduled run.
    @if (site.has('tasks')) {<code>ghost schedule status</code>}</div>}

  @if (v.recentRuns.at(0); as last) {
    @if (last.outcome === 'partial') {<p class="warn">Partial run · {{ last.note }}</p>}
  }
  <details class="section-panel">
    <summary>Latest job plan · {{ v.profile }} · {{ v.plan.length }} decisions</summary>
    @if (v.plan.length) {
      <table><thead><tr><th>Job</th><th>Outcome</th><th>Reason</th></tr></thead>
      <tbody>@for (item of v.plan; track $index) {
        <tr><td>{{ item.job }}</td><td>{{ item.state }}</td><td>{{ item.reason }}</td></tr>
      }</tbody></table>
    } @else {<p class="empty">No decisions recorded yet.</p>}
  </details>

  <div class="overview-lead">
    <section class="section-panel diary-lead">
      <h2><g-icon name="book" />Diary</h2>
      @if (v.diary.body) {
        <div class="day-h">{{ v.diary.at | shortTime }} · {{ v.diary.byline || v.diary.author }}</div>
        <div class="md diary-preview" [innerHTML]="v.diary.html"></div>
      } @else {<p class="empty">No diary entry yet.</p>}
      <a routerLink="/ghost/diary">Read the diary →</a>
    </section>
    <section class="section-panel jobs">
      <h2><g-icon name="work" />Work in the last 24 hours</h2>
      @for (job of activeJobs(); track job.key) {
        <div class="job-line"><a [routerLink]="job.link">{{ job.name }}</a>
          <span>@for (item of job.activity; track item.activity) {
            <span [class.problem]="item.activity.includes('incomplete') || item.activity.includes('failed') || item.activity === 'blocked'">{{ describe(item) }}</span>@if (!$last) { · }
          }</span></div>
      }
      @if (quietJobs().length) {
        <details class="other-jobs"><summary>{{ quietJobs().length }} {{ quietJobs().length === 1 ? 'job' : 'jobs' }} with no recorded changes</summary>
          <div>@for (job of quietJobs(); track job.key) {<a [routerLink]="job.link">{{ job.name }}</a>
            @for (item of job.activity; track item.activity) { ({{ describe(item) }}) }@if (!$last) { · }}</div>
        </details>
      }
    </section>
  </div>
  <nav class="metric-strip" aria-label="Lifetime totals and new records today">
    <span class="dim">Totals <small>+ today</small></span>
    @for (m of metrics; track m.key) {
      @if (site.allows(m.link)) {
        <a [routerLink]="m.link">{{ m.label }} <b>{{ m.key === 'findings' ? v.findingsTotal : v[m.key] }}</b>
          <small [attr.aria-label]="v.todayCounts[m.key] + ' new today'">+{{ v.todayCounts[m.key] }}</small></a>
      }
    }
  </nav>
  <div class="section-grid">
  <section class="section-panel reflection">
  <h2><g-icon name="ghost" />From the ghost</h2>
  @if (v.note.body) {
    <div class="day by-ghost today-note"><div class="md day-words"><p>{{ v.note.body }}</p></div>
      <div class="day-h">{{ v.note.model }} · {{ v.note.voice }} · {{ v.note.writtenAt | shortTime }}</div></div>
  } @else {
    <p class="empty">No note yet. The ghost writes one when its reflection succeeds; on days it falls back to the Go record there is none.</p>
  }
  <p class="sub">@if (v.note.runId) {<a [routerLink]="['/work/runs',v.note.runId]">This run’s evidence →</a> }@if (site.has('mail')) { <a routerLink="/ghost/mail">Read the letters →</a>}</p>
  </section>

  @if (site.has('automation')) {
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
  } @else {<p class="empty">No completed actions in the last 24 hours.</p>}
  </section>

  }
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


  </div>
  @if (v.canaryUrl) {
    <p class="sub canary-link">The canary ghost, a test avatar with no promises about stability, is at
      <a [href]="v.canaryUrl">{{ v.canaryUrl }}</a>.</p>
  }
}`,
})
export class OverviewPage {
  protected site = inject(Capabilities);
  protected o = read.overview();
  private readonly singular: Record<string, string> = {
    checks: 'check', 'checks failed': 'check failed', reviews: 'review', findings: 'finding', notes: 'note', letters: 'letter',
    ideas: 'idea', suggestions: 'suggestion', 'volumes scanned': 'volume scanned',
    'repair attempts': 'repair attempt', 'repairs verified': 'repair verified', 'repairs failed': 'repair failed',
    'repairs unverified': 'repair unverified', 'groups proposed': 'group proposed',
    'replies received': 'reply received', 'local backups': 'local backup',
  };
  protected describe(item: ActivityCount): string {
    const label = item.count === 1 ? this.singular[item.activity] ?? item.activity : item.activity;
    return `${item.count} ${label}`;
  }
  protected readonly metrics: { key: keyof DailyCounts; label: string; link: string }[] = [
    { key: 'runs', label: 'Runs', link: '/work/runs' },
    { key: 'readings', label: 'Readings', link: '/observe/sensors' },
    { key: 'findings', label: 'Findings', link: '/observe/findings' },
    { key: 'letters', label: 'Letters', link: '/ghost/mail' },
  ];
  private readonly jobs = computed(() => {
    const activity = this.o.hasValue() ? this.o.value().activity : [];
    return [
      { key: 'health', name: 'Machine health', link: '/observe/findings' },
      { key: 'storage', name: 'Drive space', link: this.site.has('files') ? '/files/drives' : '/observe/sensors' },
      { key: 'services', name: 'Local services', link: '/docker' },
      { key: 'downloads', name: 'Downloads', link: '/files/downloads' },
      { key: 'desktop', name: 'Desktop', link: '/files/desktop' },
      { key: 'pictures', name: 'Pictures', link: '/harness/tasks' },
      { key: 'books', name: 'Reading recommendations', link: '/books' },
      { key: 'ideas', name: 'Lab suggestions', link: '/work/suggestions' },
      { key: 'correspondence', name: this.site.has('mail') ? 'Diary and mail' : 'Diary', link: '/ghost/diary' },
      { key: 'backup', name: 'Continuity backup', link: '/ghost/memory' },
    ].filter(job => this.site.allows(job.link) &&
      (job.key !== 'backup' || this.site.has('automation')) &&
      (job.key !== 'pictures' || this.site.has('immich'))).map(job => {
      const recorded = activity.filter(row => row.job === job.key);
      const changes = recorded.filter(row => row.activity !== 'checks' && row.activity !== 'reviews');
      return { ...job, active: changes.length > 0, activity: changes.length ? changes : recorded };
    });
  });
  protected readonly activeJobs = computed(() => this.jobs().filter(j => j.active));
  protected readonly quietJobs = computed(() => this.jobs().filter(j => !j.active));
  protected err = () => errorText(this.o.error());
}
