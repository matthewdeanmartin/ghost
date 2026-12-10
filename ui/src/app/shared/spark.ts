import { Component, computed, input, signal } from '@angular/core';
import { SeriesPoint } from '../api/types';
import { ShortTimePipe } from './pipes';

/**
 * A series over 30 days (disk free GB on the drives page). Not smoothed: there are no measurements between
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
       [attr.aria-label]="label()">
    <rect x="0" y="0" [attr.width]="W" [attr.height]="H" fill="var(--panel)" />
    <polyline fill="none" stroke="var(--accent)" stroke-width="2" stroke-linejoin="round" [attr.points]="g.line" />
    @if (warningLabel()) {
      <line [attr.x1]="left" [attr.x2]="W - 5" [attr.y1]="g.warningY" [attr.y2]="g.warningY"
        stroke="var(--warn)" stroke-dasharray="6 4" />
    }
    @for (p of g.pts; track $index) {
      <circle [attr.cx]="p.x" [attr.cy]="p.y" r="2" fill="var(--accent)" />
      <circle class="hit" [attr.cx]="p.x" [attr.cy]="p.y" r="5"><title>{{ p.at }} · {{ p.v }}{{ unit() }}</title></circle>
    }
    <text class="axis" x="4" y="13">{{ g.max.toFixed(1) }}</text>
    <text class="axis" x="4" [attr.y]="H - 20">{{ g.min.toFixed(1) }}</text>
    <text class="axis" [attr.x]="left" [attr.y]="H - 3">{{ g.pts[0].at | shortTime }}</text>
    @if (g.pts.length > 1) {
      <text class="axis" text-anchor="end" [attr.x]="W - 5" [attr.y]="H - 3">{{ g.pts[g.pts.length - 1].at | shortTime }}</text>
    }
  </svg>
  @if (warningLabel()) {<p class="dim">{{ warningLabel() }} {{ warning() }}{{ unit() }} (dashed line)</p>}
  <details (toggle)="showTable.set(table.open)" #table>
    <summary>View {{ points().length }} measurements</summary>
    @if (showTable()) {
      <table><caption>{{ label() }}</caption><tr><th>Time (UTC)</th><th>Value</th></tr>
        @for (p of points(); track $index) {<tr><td>{{ p.at }}</td><td>{{ p.value }}{{ unit() }}</td></tr>}
      </table>
    }
  </details>
}`,
})
export class Spark {
  points = input.required<SeriesPoint[]>();
  unit = input('% free');
  label = input('disk free percent over time');
  warning = input(0);
  warningLabel = input('');
  protected showTable = signal(false);
  protected readonly left = 42;
  protected readonly W = 720;
  protected readonly H = 120;
  protected geo = computed(() => {
    const pts = this.points();
    if (!pts.length) return null;
    const values = pts.map((p) => p.value);
    if (this.warningLabel()) values.push(this.warning());
    const min = Math.min(0, ...values);
    const max = Math.max(min + 1, ...values);
    const start = Date.parse(pts[0].at);
    const span = Date.parse(pts[pts.length - 1].at) - start;
    const y = (v: number) => this.H - 22 - (this.H - 30) * (v - min) / (max - min);
    const xy = pts.map((p) => ({
      x: span ? this.left + (this.W - this.left - 5) * (Date.parse(p.at) - start) / span : this.W / 2,
      y: y(p.value),
      at: p.at, v: p.value,
    }));
    return { pts: xy, min, max, warningY: y(this.warning()), line: xy.map((p) => `${p.x.toFixed(1)},${p.y.toFixed(1)}`).join(' ') };
  });
}
