import { Component } from '@angular/core';
import { read } from '../api/api';
import { Err } from '../shared/parts';

/** What the last wake-up decided to do, and why it left the rest. */
@Component({
  selector: 'g-plan',
  imports: [Err],
  template: `
<h1>Job plan</h1>
<g-err [error]="page.error()" what="the job plan" />
@if (page.hasValue()) {
  @let v = page.value();
  <p class="sub">What the last wake-up did with each job, and why · {{ v.profile }}</p>
  @if (v.plan.length) {
    <table><thead><tr><th>Job</th><th>Outcome</th><th>Reason</th></tr></thead>
    <tbody>@for (item of v.plan; track $index) {
      <tr><td>{{ item.job }}</td><td>{{ item.state }}</td><td>{{ item.reason }}</td></tr>
    }</tbody></table>
  } @else {<p class="empty">No decisions recorded yet.</p>}
}`,
})
export class PlanPage {
  protected readonly page = read.overview();
}
