import { Component, computed, input } from '@angular/core';
import { read } from '../api/api';
import { SeriesPoint } from '../api/types';
import { Err } from '../shared/parts';
import { ShortTimePipe } from '../shared/pipes';

/**
 * Disk free % over 30 days. Not smoothed: there are no measurements between
 * the points, and a smooth line would imply some. One series, so no legend;
 * each point has a hover target, and the numbers are one click away.
 */
@Component({
  selector: 'g-spark',
  imports: [ShortTimePipe],
  styles: `
    .hit { fill: transparent; }
    .hit:hover { fill: var(--accent); }
    .axis { font-size: 10px; fill: var(--dim); }`,
  template: `
@if (geo(); as g) {
  <svg [attr.viewBox]="'0 0 ' + W + ' ' + H" width="100%" [attr.height]="H" role="img"
       aria-label="disk free percent over time">
    <rect x="0" y="0" [attr.width]="W" [attr.height]="H" fill="#fbfbfa" />
    <polyline fill="none" stroke="#3b6ea5" stroke-width="2" stroke-linejoin="round" [attr.points]="g.line" />
    @for (p of g.pts; track $index) {
      <circle class="hit" [attr.cx]="p.x" [attr.cy]="p.y" r="5"><title>{{ p.at | shortTime }}: {{ p.v.toFixed(1) }}% free</title></circle>
    }
    <text class="axis" x="4" y="12">max {{ g.max.toFixed(1) }}</text>
    <text class="axis" x="4" [attr.y]="H - 4">min {{ g.min.toFixed(1) }}</text>
  </svg>
}`,
})
export class Spark {
  points = input.required<SeriesPoint[]>();
  protected readonly W = 720;
  protected readonly H = 120;
  protected geo = computed(() => {
    const pts = this.points();
    if (pts.length < 2) return null;
    let min = Math.min(...pts.map((p) => p.value));
    let max = Math.max(...pts.map((p) => p.value));
    if (min > 0) min = 0;
    if (max === min) max = min + 1;
    const xy = pts.map((p, i) => ({
      x: (this.W * i) / (pts.length - 1),
      y: this.H - (this.H - 8) * ((p.value - min) / (max - min)) - 4,
      at: p.at, v: p.value,
    }));
    return { pts: xy, min, max, line: xy.map((p) => `${p.x.toFixed(1)},${p.y.toFixed(1)}`).join(' ') };
  });
}

@Component({
  selector: 'g-sensors',
  imports: [Err, Spark, ShortTimePipe],
  template: `
<h1>Sensors</h1>
<g-err [error]="r.error()" what="the sensors" />
@if (r.hasValue()) {
  @let v = r.value();
  <p class="sub">{{ v.diskFree.length }} disk samples over 30 days. Not smoothed: there are no
    measurements between the points, and a smooth line would imply some.</p>
  @if (v.diskFree.length >= 2) {
    <g-spark [points]="v.diskFree" />
    <details><summary class="dim" style="font-size:12px;cursor:pointer">show the numbers</summary>
      <table><tr><th>when</th><th>free %</th></tr>
        @for (p of v.diskFree; track $index) {<tr><td class="dim">{{ p.at | shortTime }}</td><td>{{ p.value.toFixed(1) }}</td></tr>}
      </table></details>
  } @else {<div class="empty">Not enough disk history to chart yet.</div>}
  <h2>Where the space went</h2>
  @for (sc of v.space; track sc.mount) {
    <p class="note">{{ sc.mount }}, scanned {{ sc.at | shortTime }}. Go's scan, no model; it runs only
      when a volume is below the warning threshold, at most daily unless it keeps falling.</p>
    <pre class="space">{{ sc.report }}</pre>
  } @empty {
    <p class="note">No scan yet. A volume is scanned when it drops below the disk warning threshold;
      <code>ghost space</code> scans on demand.</p>
  }
  <h2>Health</h2>
  <table><tr><th>sensor</th><th>readings</th><th>failures</th><th>last read</th><th>last seen</th></tr>
    @for (s of v.sensors; track s.sensor) {<tr>
      <td class="mono">{{ s.sensor }}</td><td>{{ s.readings }}</td>
      <td>@if (s.failures) {<span class="tag sev-warn">{{ s.failures }}</span>} @else {0}</td>
      <td>@if (s.lastOk) {ok} @else {<span class="tag sev-warn">failed</span>}</td>
      <td class="dim">{{ s.lastSeen | shortTime }}</td>
    </tr>}
  </table>
}`,
})
export class SensorsPage {
  protected r = read.sensors();
}
