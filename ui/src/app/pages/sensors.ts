import { Component } from '@angular/core';
import { RouterLink } from '@angular/router';
import { read } from '../api/api';
import { Err } from '../shared/parts';
import { ShortTimePipe } from '../shared/pipes';

@Component({
  selector: 'g-sensors',
  imports: [Err, RouterLink, ShortTimePipe],
  template: `
<h1>Sensors</h1>
<p class="note">Every sensor the ghost reads, whether its last reading worked, and how often it fails.</p>
<g-err [error]="r.error()" what="the sensors" />
@if (r.hasValue()) {
  @let v = r.value();
  <h2>Health</h2>
  <table><tr><th>sensor</th><th>readings</th><th>failures</th><th>last read</th><th>last seen</th></tr>
    @for (s of v.sensors; track s.sensor) {<tr>
      <td class="mono"><a [routerLink]="['/observe/sensors', s.sensor]">{{ s.sensor }}</a></td><td>{{ s.readings }}</td>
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
