import { DecimalPipe } from '@angular/common';
import { Component } from '@angular/core';
import { RouterLink } from '@angular/router';
import { read } from '../api/api';
import { Info } from '../shared/info';
import { Err } from '../shared/parts';
import { ShortTimePipe } from '../shared/pipes';

/** The OpenRouter models with a part to play, and what each has done and cost. */
@Component({
  selector: 'g-hosted',
  imports: [DecimalPipe, Err, Info, RouterLink, ShortTimePipe],
  styles: `
    article {margin-block:1rem}
    .facts {display:flex;flex-wrap:wrap;gap:.3rem 1.4rem;color:var(--dim)}
    .facts b {color:var(--ink)}
    h2 code {font-weight:400}
  `,
  template: `
<div class="page-title"><h1>OpenRouter models</h1><g-info topic="hosted" /></div>
<g-err [error]="page.error()" what="the hosted models" />
@if (page.hasValue()) {
  @let p = page.value();
  <p>{{ p.ready ? 'A key is saved.' : 'No key is saved, so none of these can be called.' }}
    Hosted calls have cost USD {{ p.expenses.year.toFixed(4) }} of USD {{ p.expenses.cap.toFixed(2) }} in the last year.
    <a routerLink="/settings">Who does what, and the key →</a> · <a routerLink="/caretaker/job">The yearly limit →</a></p>
  @for (m of p.models; track m.about.id) {
    <article class="section-panel">
      <h2>{{ m.about.name }} <span class="tag" [class]="m.inUse ? 'outcome-worked' : 'void'">{{ m.inUse ? 'in use' : 'not in use' }}</span></h2>
      <p>{{ m.about.role }}</p>
      <p class="facts">
        <code>{{ m.about.id }}</code>
        @if (m.about.maker) {
          <span>{{ m.about.maker }}</span>
          <span>USD <b>{{ m.about.in }}</b> in, <b>{{ m.about.out }}</b> out, per million tokens</span>
          <span>reads <b>{{ m.about.context | number }}</b> tokens</span>
        }
      </p>
      @if (m.about.note) {<p class="dim">{{ m.about.note }}</p>}
      @if (m.uses.length) {
        <table><thead><tr><th>Used for</th><th>Calls</th><th>Failed</th><th>Tokens in</th><th>Tokens out</th><th>USD</th><th>Last</th></tr></thead>
        <tbody>@for (u of m.uses; track u.purpose) {
          <tr><td>{{ u.purpose }}</td><td>{{ u.calls }}</td><td>{{ u.failed }}</td><td>{{ u.input | number }}</td><td>{{ u.output | number }}</td>
            <td>{{ u.cost.toFixed(5) }}</td><td class="dim">{{ u.lastAt | shortTime }}</td></tr>
        }</tbody></table>
      } @else {<p class="dim">Never called from here.</p>}
    </article>
  }
  @let a = p.assistance;
  @if (a.usage.attempts) {
    <h2>Second opinions</h2>
    <p>{{ a.usage.attempts }} asked for in the last 30 days, {{ a.usage.decisions }} answered, USD {{ a.usage.cost.toFixed(5) }}.@if (a.usage.unpriced) { {{ a.usage.unpriced }} had no reported price.}</p>
  }
  <p class="dim">Prices and sizes were read from OpenRouter’s public list on {{ p.read }}. They can change. Go refuses a call at a higher price.</p>
}`,
})
export class HostedPage {
  protected readonly page = read.hosted();
}
