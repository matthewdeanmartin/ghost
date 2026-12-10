import { READ_ONLY } from '../api/read-only';
import { Component, inject, input, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { firstValueFrom } from 'rxjs';
import { errorText, read, Writes } from '../api/api';
import { Proposal } from '../api/types';
import { Err } from '../shared/parts';
import { SevClassPipe, ShortPipe, ShortTimePipe } from '../shared/pipes';

@Component({
  selector: 'g-approvals',
  imports: [RouterLink, Err, SevClassPipe, ShortPipe, ShortTimePipe],
  template: `
<h1>Approvals</h1>
@if (readOnly) {<p class="note">Decisions are read-only in this demo.</p>}
<p class="sub">Approving records a decision. It does <b>not</b> run anything: the ghost re-checks its
  compiled-in allowlist at execution time, so an action that is permanently yours stays yours even
  when approved here.</p>
<p class="sub">@if (all()) {<a routerLink="/work/approvals">show pending only</a>}
  @else {<a routerLink="/work/approvals" [queryParams]="{ state: 'all' }">show all, including decided</a>}</p>
@if (refused()) {<div class="err">Not recorded: {{ refused() }}</div>}
<g-err [error]="r.error()" what="the proposals" />
@if (r.hasValue()) {
  @for (p of r.value(); track p.id) {
    <table style="margin-bottom:14px">
      <tr><th style="width:130px">proposal {{ p.id }}</th>
        <td><code>{{ p.action }}</code> <span class="dim">({{ p.kind }})</span>
          @if (p.decision) { <span class="tag sev-info">{{ p.decision }}</span>}</td></tr>
      @if (p.sensor) {<tr><th>finding</th><td><span class="tag" [class]="p.severity | sevClass">{{ p.severity }}</span>
        <span class="mono">{{ p.sensor }}</span> · {{ p.finding }}</td></tr>}
      <tr><th>rationale</th><td style="white-space:pre-wrap">{{ p.rationale }}</td></tr>
      @if (p.params !== '{}') {<tr><th>params</th><td class="mono">{{ p.params }}</td></tr>}
      <tr><th>created</th><td class="dim">{{ p.createdAt | shortTime }}@if (p.expiresAt) { · expires {{ p.expiresAt | shortTime }}}</td></tr>
      @if (p.doneAt) {<tr><th>done</th><td>{{ p.doneAt | shortTime }}: {{ p.doneNote }}</td></tr>} @else {
      <tr><th>decide</th><td>
        <button class="yes" [disabled]="readOnly || busy() === p.id" (click)="decide(p, 'approved')">approve</button>
        <button class="no" [disabled]="readOnly || busy() === p.id" (click)="decide(p, 'rejected')">reject</button>
        <button [disabled]="readOnly || busy() === p.id" (click)="decide(p, 'deferred')">defer</button>
        @if (p.decision) { <button [disabled]="readOnly || busy() === p.id" (click)="undecide(p)">undecide</button>}
        <div class="dim" style="margin-top:6px;font-size:11px">decision carries hash
          <span class="mono">{{ p.rationaleHash | short: 12 }}</span>: if the rationale changes before you
          click, the approval is refused rather than attached to text you did not read</div>
      </td></tr>}
    </table>
  } @empty {<div class="empty">Nothing waiting. The ghost proposes things when a sensor crosses a
    threshold and the runbook offers an action.</div>}
}`,
})
export class ApprovalsPage {
  protected readOnly = inject(READ_ONLY);
  /** ?state=all shows decided proposals too. */
  state = input<string>();
  protected all = () => this.state() === 'all';
  protected r = read.approvals(() => this.all());
  private writes = inject(Writes);
  protected busy = signal(0);
  protected refused = signal('');

  /** The hash is the one shown: it proves the decision was made on this text. */
  protected decide(p: Proposal, decision: 'approved' | 'rejected' | 'deferred') {
    return this.run(p.id, () => this.writes.decide({ id: p.id, decision, note: '', rationale_hash: p.rationaleHash }));
  }
  protected undecide(p: Proposal) {
    return this.run(p.id, () => this.writes.undecide({ id: p.id }));
  }

  private async run(id: number, write: () => ReturnType<Writes['undecide']>) {
    this.busy.set(id);
    this.refused.set('');
    try {
      await firstValueFrom(write());
    } catch (e) {
      this.refused.set(errorText(e));
    } finally {
      this.busy.set(0);
      this.r.reload(); // either way: after a 409 the page must show the text that is current
    }
  }
}
