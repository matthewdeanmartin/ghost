import { Component, inject, signal } from '@angular/core';
import { firstValueFrom } from 'rxjs';
import { errorText, read, Writes } from '../api/api';
import { READ_ONLY } from '../api/read-only';
import { Err } from '../shared/parts';
import { Capabilities } from '../capabilities';

@Component({
  selector: 'g-picker',
  imports: [Err],
  styles: `
    :host {display:block; max-width: 64rem;}
    .row {display:flex; flex-wrap:wrap; gap:.6rem 1.2rem; align-items:center;}
    .row h2, .row h1 {margin:0 auto 0 0;}
    section {border-top:1px solid var(--line); padding:1.1rem 0;}
    p {margin:.6rem 0; line-height:1.5;}
    code {overflow-wrap:anywhere;}
    .metrics {font-variant-numeric:tabular-nums; margin:.8rem 0;}
    .metrics b {font-size:1.16em;}
    .tag {border:1px solid var(--line); padding:.25rem .6rem; border-radius:1rem;}
  `,
  template: `
<div class="row"><h1>Model picker</h1>
  <button (click)="pending.set(''); page.reload()" [disabled]="busy() || page.isLoading()">Refresh</button>
</div>
<g-err [error]="page.error()" what="model profiles" />
@if (error()) {<p role="alert" class="err">{{error()}}</p>}
@if (busy()) {<p role="status">Loading the new weights. The shared model is temporarily unavailable.</p>}
@if (page.isLoading()) {<p role="status">Checking the model server…</p>}
@if (page.hasValue()) {
  @let p = page.value();
  <p>{{p.machine}} · A switch affects Chat and scheduled work until another switch or a launcher restart.</p>
  @if (p.unavailable) {<p class="note">{{p.unavailable}}</p>}
  @if (locked) {<p class="note">Model selection is read-only here.</p>}
  @for (c of p.choices; track c.id) {
    <section>
      <div class="row">
        <h2>{{c.name}}</h2>
        @if (c.recommended) {<strong>Recommended</strong>}
        @if (c.id === p.resident) {<span class="tag">Running</span>}
        @else if (!c.installed) {<span class="dim">Weights unavailable</span>}
        @else if (!locked && !p.unavailable) {
          <button [disabled]="busy() || page.isLoading()" (click)="pending.set(c.id)">Choose {{c.name}}</button>
        }
      </div>
      <div class="metrics row">
        <span><b>{{c.score}}/20</b> Ghost</span>
        <span><b>{{c.rate}}</b> tok/s</span>
        @if (c.trials) {<span>{{c.trials}} free {{c.trials === 1 ? 'run' : 'runs'}}</span>}
        @if (c.peak) {
          <span><b>{{c.bee}}/32</b> Bee</span>
          <span>{{c.pairs}}/16 pairs</span><span>{{c.peak}} GiB peak</span>
        }
      </div>
      <p class="dim">{{c.tuning}}</p><p>{{c.note}}</p>
      @if (pending() === c.id && !locked && !p.unavailable) {
        <div class="row">
          <strong>Replace the shared model with {{c.name}}?</strong>
          <button (click)="switchTo(c.id,p.resident)">Switch now</button>
          <button (click)="pending.set('')">Cancel</button>
        </div>
      }
    </section>
  }
  <p class="note">Scores and speed come from saved Ghost Bench runs. Bee Bench measures decisions, pairs and peak server memory separately. Test settings and runtime versions vary. The launch settings above reflect the current recommendation for each model.</p>
}
`,
})
export class PickerPage {
  protected readonly page = read.picker();
  protected readonly locked = inject(READ_ONLY) || !inject(Capabilities).has('switch_model');
  private readonly writes = inject(Writes);
  protected readonly busy = signal(false);
  protected readonly pending = signal('');
  protected readonly error = signal('');
  protected async switchTo(id:string,resident:string) {
    if (this.locked || this.busy() || this.pending() !== id) return;
    this.pending.set('');
    this.busy.set(true);
    this.error.set('');
    try { await firstValueFrom(this.writes.switchModel({id,resident})); }
    catch (e) { this.error.set(errorText(e)); }
    finally { this.busy.set(false); this.page.reload(); }
  }
}
