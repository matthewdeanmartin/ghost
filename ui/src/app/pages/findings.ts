import { READ_ONLY } from '../api/read-only';
import { Capabilities } from '../capabilities';
import { Component, inject, input, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { firstValueFrom } from 'rxjs';
import { errorText, read, Writes } from '../api/api';
import { By, Err } from '../shared/parts';
import { SevClassPipe, ShortTimePipe } from '../shared/pipes';

@Component({
  selector: 'g-findings',
  imports: [By, Err, RouterLink, SevClassPipe, ShortTimePipe],
  template: `
<h1>Findings</h1>
@if (readOnly) {<p class="note">Decisions are read-only in this demo.</p>}
@if (site.has('writes')) {
<p class="sub">Was it worth telling you? Your answer is the ground truth <code>ghost signal report</code>
  uses: the ghost cannot grade itself.</p>}
<p class="sub"><span class="llm">model</span> marks words a model wrote, with the temperature it was
  sampled at; open it to read the whole conversation. <span class="go">go</span> marks what code
  decided: <b>every severity</b>, stance and count is Go's, even on a row whose words are the model's.
  <span class="go">go</span> rule marks a finding the expert rules concluded on their own: the words are Go's,
  and the grey line under them is the facts it rested on.</p>
@if (refused()) {<div class="err">Not recorded: {{ refused() }}</div>}
<g-err [error]="r.error()" what="the findings" />
@if (r.hasValue()) {
  @if (r.value().length) {
    <table><tr><th>when</th><th>sensor</th><th>sev</th><th>stance</th><th>response</th>
      <th>finding</th><th>written by</th>@if (site.has('writes')) {<th>worth it?</th>}</tr>
      @for (f of r.value(); track f.id) {<tr>
        <td class="dim">{{ f.createdAt | shortTime }}</td>
        <td class="mono"><a [routerLink]="['/observe/sensors', f.sensor]">{{ f.sensor }}</a></td>
        <td><span class="tag" [class]="f.severity | sevClass">{{ f.severity }}</span>
          @if (f.trigger === 'sim') { <span class="tag sim">sim</span>}
          @if (f.voided) { <span class="tag void">void</span>}</td>
        <td class="mono dim">{{ f.stance }}</td>
        <td class="mono dim">{{ f.response }}</td>
        <td>{{ f.body }}@if (f.because) {<div class="because">{{ f.because }}</div>}</td>
        <td><g-by [model]="f.model" [wakingId]="f.wakingId" [temp]="f.temp" [attempt]="f.attempt" [voice]="f.voice" [rule]="f.rule" /></td>
        @if (site.has('writes')) {<td>@if (f.label) {<span class="tag sev-info">{{ f.label }}</span>} @else {
          <button class="yes" [disabled]="readOnly || busy() === f.id" (click)="label(f.id, 'yes')">worth it</button>
          <button class="no" [disabled]="readOnly || busy() === f.id" (click)="label(f.id, 'no')">noise</button>}</td>}
      </tr>}
    </table>
  } @else {<div class="empty">No findings yet.</div>}
}`,
})
export class FindingsPage {
  protected site = inject(Capabilities);
  protected readOnly = inject(READ_ONLY);
  sensor = input<string>();
  severity = input<string>();
  protected r = read.findings(() => ({ sensor: this.sensor(), severity: this.severity() }));
  private writes = inject(Writes);
  protected busy = signal(0);
  protected refused = signal('');

  protected async label(id: number, mattered: 'yes' | 'no') {
    this.busy.set(id);
    this.refused.set('');
    try {
      await firstValueFrom(this.writes.label({ id, mattered, note: '' }));
      this.r.reload();
    } catch (e) {
      this.refused.set(errorText(e));
    } finally {
      this.busy.set(0);
    }
  }
}
