import { Component, input } from '@angular/core';
import { read } from '../api/api';
import { Drive, DownloadsPage as FolderData } from '../api/types';
import { Err } from '../shared/parts';
import { ShortTimePipe } from '../shared/pipes';
import { Spark } from '../shared/spark';

/** What the ghost measures about each drive (S39). */
@Component({
  selector: 'g-drives',
  imports: [Err, Spark, ShortTimePipe],
  template: `
<h1>drives</h1>
<g-err [error]="r.error()" what="the drives" />
@if (r.hasValue()) {
  @let p = r.value();
  <p class="note">What the ghost measures about each drive. Low means under {{ p.warnGb }} GB free; above that it only speaks when a drive's ordinary day fills it within {{ p.fillDays }} days, or once when a day takes {{ p.jumpGb }} GB.</p>
  @if (p.takenAt) {<p class="sub">as of {{ p.takenAt | shortTime }}</p>}
  @if (!p.drives.length) {<p class="empty">No reading yet.</p>}
  @for (d of p.drives; track d.mount) {
    @if (d.skipped) {
      <p class="dim skipped">{{ d.mount }}: not measured ({{ d.skipped }})</p>
    } @else {
      <div class="drive">
        <h2>{{ d.mount }} <span class="tag" [class]="statusClass(d)">{{ d.status }}</span></h2>
        <p class="free">{{ d.freeGb }} GB free of {{ d.totalGb }} GB</p>
        <svg class="bar" viewBox="0 0 720 18" width="100%" height="18" role="img" aria-label="space used">
          <rect x="0" y="0" width="720" height="18" rx="4" fill="var(--panel)" stroke="var(--line)" />
          <rect x="0" y="0" [attr.width]="usedW(d)" height="18" rx="4" fill="var(--accent)" />
        </svg>
        <p class="rate">{{ rate(d) }}</p>
        <p class="day">Since yesterday: {{ signed(d.dayGb) }} GB</p>
        @if (d.series.length) {
          <g-spark [points]="d.series" unit=" GB free" [label]="d.mount + ' free space over 30 days'"
            [warning]="p.warnGb" warningLabel="Low space below" />
        }
      </div>
    }
  }
  <h2>Where the space went</h2>
  @for (sc of p.space; track sc.mount) {
    <p class="note">{{ sc.mount }}, scanned {{ sc.at | shortTime }}. Go's scan, no model; it runs only
      when a volume is below the warning threshold, at most daily unless it keeps falling.</p>
    <pre class="space">{{ sc.report }}</pre>
  } @empty {
    <p class="note">No scan yet. A volume is scanned when it drops below the disk warning threshold;
      <code>ghost space</code> scans on demand.</p>
  }
}`,
})
export class DrivesPage {
  protected r = read.drives();

  protected rate(d: Drive): string {
    if (!d.hasRate) return `Not enough history for a rate yet (${d.days} of 7 days).`;
    if (d.medianGbPerDay > 0) {
      return `Its median day over the last ${d.days} days adds ${d.medianGbPerDay} GB: full in about ${d.daysToFull} days.`;
    }
    return `Its median day over the last ${d.days} days adds nothing: it is not filling.`;
  }
  protected signed(x: number): string {
    return (x > 0 ? '+' : '') + x.toFixed(1);
  }
  protected usedW(d: Drive): number {
    return d.totalGb ? Math.max(0, Math.min(720, (720 * (d.totalGb - d.freeGb)) / d.totalGb)) : 0;
  }
  protected statusClass(d: Drive): string {
    return d.status === 'critical' ? 'sev-crit' : d.status === 'low' ? 'sev-warn' : 'sev-info';
  }
}

@Component({
  selector: 'g-folder-contents',
  imports: [ShortTimePipe],
  template: `@let p = folder();
  <p class="sub"><code>{{ p.dir }}</code></p>
  <h2>Now</h2>
  <p class="loose">{{ p.loose }} loose file(s)</p>
  @if (p.folders.length) {
    <ul class="folders">
      @for (f of p.folders; track f.name) {<li>{{ f.name }}: {{ f.files }}@if (f.capped) {+}</li>}
    </ul>
  }
  <h2>What the ghost moved</h2>
  @for (run of p.runs; track run.runId) {
    <div class="tidy-run">
      <p>{{ run.at | shortTime }}: moved {{ run.moved }} file(s) into {{ run.folders.join(', ') }}</p>
      @if (run.undo) {<p class="undo">undo: <code>{{ run.undo }}</code></p>} @else {<p class="dim">undone</p>}
      <details><summary class="dim">the moves</summary>
        <ul class="moves">@for (m of run.moves; track $index) {
          <li [class.dim]="m.undone">{{ m.from }} → {{ m.to }}</li>}
        </ul>
        @if (run.moves.length < run.moved) {<p class="dim">and {{ run.moved - run.moves.length }} more</p>}
      </details>
    </div>
  } @empty {<p class="empty">Nothing moved in the last 30 days.</p>}
`,
})
class FolderContents {
  readonly folder = input.required<FolderData>();
}

/** What is in Downloads now, and what the ghost moved (S39). */
@Component({
  selector: 'g-downloads',
  imports: [Err, FolderContents],
  template: `
<h1>downloads</h1>
<p class="note">The ghost files loose downloads into topic folders once a day, inside Downloads only, never overwriting, at most three folders deep. Every run can be undone.</p>
<g-err [error]="r.error()" what="Downloads" />
@if (r.hasValue()) {
  @let p = r.value();
  @if (!p.enabled) {<p class="warn">Tidying is off. Turn it on with tidy.enabled in config.local.json.</p>}
  <g-folder-contents [folder]="p" />
}`,
})
export class DownloadsPage {
  protected r = read.downloads();
}

@Component({
  selector: 'g-desktop',
  imports: [Err, FolderContents, ShortTimePipe],
  template: `
<h1>desktop</h1>
<g-err [error]="r.error()" what="Desktop" />
@if (r.hasValue()) {
  @let p = r.value();
  @if (!p.files.enabled) {
    <p class="note">Desktop tidying is off. Set desktop.mode to preview in config.local.json to review proposed moves.</p>
  } @else {
    <p class="note">Ghost checks loose files daily. Shortcuts, files changed in the last 14 days, and files you put back stay on the Desktop.</p>
    @if (p.mode === 'preview') {<p>Preview mode. Files stay in place.</p>}
    @else if (p.previewsRemaining > 0) {<p>Automatic filing starts after {{ p.previewsRemaining }} more daily previews with eligible files.</p>}
    @else {<p>Automatic filing is on.</p>}
    <h2>Proposed moves</h2>
    @if (p.lastPreviewAt) {
      <details><summary>Last scheduled preview · {{ p.lastPreviewAt | shortTime }}</summary>
        <ul>@for (m of p.lastPreview; track m.from) {<li>{{ m.from }} → {{ m.to }}</li>}</ul>
        @if (!p.lastPreview.length) {<p>No eligible files at that review.</p>}
      </details>
    }
    <ul>@for (m of p.preview; track m.from) {<li>{{ m.from }} → {{ m.to }}</li>}</ul>
    @if (!p.preview.length) {<p class="empty">No eligible files to move.</p>}
  }
  <g-folder-contents [folder]="p.files" />
}`,
})
export class DesktopPage {
  protected r = read.desktop();
}
