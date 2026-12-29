import { DatePipe } from '@angular/common';
import { Component, computed } from '@angular/core';
import { read } from '../api/api';
import type { HouseCase } from '../api/types';
import { Info } from '../shared/info';
import { Err } from '../shared/parts';

const look = `:host {display:block;max-width:80ch} article {margin-block:1rem}
  .text {white-space:pre-wrap;overflow-wrap:anywhere;line-height:1.55} h2,h3 {margin:.2rem 0 .4rem}`;

/** Trouble on this computer, and who is dealing with it. */
@Component({
  selector: 'g-cases',
  imports: [DatePipe, Err, Info],
  styles: `${look} .line {border-top:1px solid var(--line);padding-top:.5rem;margin-top:.5rem} .line p {margin:.2rem 0}`,
  template: `
<div class="page-title"><h1>Cases</h1><g-info topic="cases" /></div>
<g-err [error]="page.error()" what="the cases" />
@if (page.hasValue()) {
  @let v = page.value();
  <p>
    @if (v.hub) {
      {{ v.agent }} @if (v.state.agentSeen) {last read the cases {{ v.state.agentSeen | date: 'EEE MMM d, HH:mm' }}.} @else {has not read any cases yet.}
      @if (v.state.at) {This computer last called the hub {{ v.state.at | date: 'EEE MMM d, HH:mm' }}.}
    } @else {No agent reads these. They stay on this computer.}
  </p>
  @if (v.state.problem) {<p role="alert">{{ v.state.problem }}</p>}
  @for (c of sorted(); track c.id) {
    <article class="section-panel" [attr.aria-labelledby]="'case-' + c.id">
      <p class="dim">Case {{ c.id }} · {{ c.severity }} · {{ state(c) }} · opened by {{ who(c.openedBy) }} {{ c.openedAt | date: 'EEE MMM d, HH:mm' }}</p>
      <h2 [id]="'case-' + c.id">{{ c.title }}</h2>
      <p class="text">{{ c.summary }}</p>
      @if (c.status === 'closed' && c.reason) {<p>Closed: {{ c.reason }}</p>}
      @for (m of c.comments; track m.id) {
        <div class="line"><p class="dim">{{ who(m.author) }}, {{ m.at | date: 'EEE MMM d, HH:mm' }}</p><p class="text">{{ m.body }}</p></div>
      }
    </article>
  } @empty {<p class="empty">No cases. Go opens one when something needs somebody.</p>}
} @else if (page.isLoading()) {<p role="status">Opening the cases…</p>}
`,
})
export class CasesPage {
  protected readonly page = read.cases();
  /** Yours first: the page is mostly opened to see what is waiting. */
  protected readonly sorted = computed(() => {
    const first = (c: HouseCase) => (c.status !== 'open' ? 2 : c.waitingOn === 'person' ? 0 : 1);
    return this.page.hasValue() ? [...this.page.value().cases].sort((a, b) => first(a) - first(b)) : [];
  });
  private agent() { return this.page.hasValue() ? this.page.value().agent : 'the agent'; }
  protected who(id: string) {
    return ({ go: 'Go', ghost: 'the ghost', caretaker: 'the caretaker', agent: this.agent() } as Record<string, string>)[id] ?? id;
  }
  protected state(c: HouseCase) {
    if (c.status === 'snoozed') return 'snoozed until ' + c.snoozeUntil.slice(0, 10);
    if (c.status !== 'open') return c.status;
    return 'waiting on ' + (({ agent: this.agent(), person: 'you', machine: 'the caretaker' } as Record<string, string>)[c.waitingOn] ?? c.waitingOn);
  }
}

/** Letters between the ghost and its pen pal. */
@Component({
  selector: 'g-pen-pal',
  imports: [DatePipe, Err, Info],
  styles: look,
  template: `
<div class="page-title"><h1>Pen pal</h1><g-info topic="pen-pal" /></div>
<g-err [error]="page.error()" what="the letters" />
@if (page.hasValue()) {
  @let v = page.value();
  @for (l of v.letters; track l.id) {
    <article class="section-panel">
      <p class="dim">{{ l.author === 'ghost' ? 'From the ghost to ' + v.agent : 'From ' + v.agent }}, {{ l.at | date: 'EEE MMM d, HH:mm' }}</p>
      <p class="text">{{ l.body }}</p>
    </article>
  } @empty {<p class="empty">{{ v.hub ? 'No letters yet.' : 'The ghost has no pen pal yet. It gets one when this computer joins a hub.' }}</p>}
} @else if (page.isLoading()) {<p role="status">Opening the letters…</p>}
`,
})
export class PenPalPage {
  protected readonly page = read.cases();
}
