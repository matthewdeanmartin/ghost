import { Component } from '@angular/core';
import { read } from '../api/api';
import { Err } from './parts';

/** Who does which job under the settings in force, and what each sends away. */
@Component({
  selector: 'g-who',
  imports: [Err],
  styles: `:host {display:block;overflow-x:auto} td:first-child {font-weight:600}`,
  template: `
<g-err [error]="page.error()" what="who does what" />
@if (page.hasValue()) {
  <table>
    <thead><tr><th>Job</th><th>Who does it</th><th>What leaves this computer</th></tr></thead>
    <tbody>@for (j of page.value().jobs; track j.name) {
      <tr><td>{{ j.name }}</td>
        <td><b>{{ j.who }}</b>@if (j.model) { · {{ j.model }}}@if (j.why) {<br><span class="dim">{{ j.why }}</span>}</td>
        <td>@if (j.sends) {{{ j.sends }}} @else {<span class="dim">Nothing</span>}</td></tr>
    }</tbody>
  </table>
}`,
})
export class Who {
  protected readonly page = read.hive();
  reload() { this.page.reload(); }
}
