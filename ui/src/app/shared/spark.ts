import { Component, computed, input } from '@angular/core';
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
    @for (p of g.pts; track $index) {
      <circle class="hit" [attr.cx]="p.x" [attr.cy]="p.y" r="5"><title>{{ p.at | shortTime }}: {{ p.v.toFixed(1) }}{{ unit() }}</title></circle>
    }
    <text class="axis" x="4" y="12">max {{ g.max.toFixed(1) }}</text>
    <text class="axis" x="4" [attr.y]="H - 4">min {{ g.min.toFixed(1) }}</text>
  </svg>
}`,
})
export class Spark {
  points = input.required<SeriesPoint[]>();
  unit = input('% free');
  label = input('disk free percent over time');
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
