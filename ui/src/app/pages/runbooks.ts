import { Component, computed, inject, input, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { firstValueFrom } from 'rxjs';
import { errorText, read, Writes } from '../api/api';
import { READ_ONLY } from '../api/read-only';
import { Err } from '../shared/parts';

@Component({
  selector: 'g-runbooks',
  imports: [Err, RouterLink],
  styles: `
    :host { display: block; max-width: 82ch; }
    details { border: 1px solid var(--line); border-radius: var(--radius); margin: .8rem 0; background: var(--surface); }
    summary { padding: 1rem; font-weight: 650; cursor: pointer; }
    .body { padding: 0 1rem 1rem; }
    .path { padding-left: 1.6rem; }
    .path li { padding: .45rem .8rem; border-left: 2px solid var(--info-edge); }
    .path strong { display: block; }
    .branch-note { margin: .45rem 0; background: var(--panel); padding: .4rem .7rem; }
  `,
  template: `
    <h1>Runbooks</h1>
    <p>A runbook connects a measured problem to a repair. You or Ghost can request a repair for approval. Go checks the machine again before it acts.</p>
    <p><a routerLink="/work/approvals" [queryParams]="{state:'all'}">Requests and decisions →</a> · <a routerLink="/docker">Service readings and repair outcomes →</a></p>
    @if (sensor()) { <p>For sensor <b>{{ sensor() }}</b> · <a routerLink="/work/runbooks">Show all runbooks</a></p> }
    <g-err [error]="rows.error()" what="runbooks" />
    @if (rows.hasValue()) {
      @for (item of visible(); track item.workflow.action) {
        @let w = item.workflow;
        <details [open]="!!sensor() || $first"><summary>{{ w.title }}</summary>
          <div class="body"><p>{{ w.problem }}</p>
            <p class="dim">Readings: {{ w.sensor }} · {{ w.related.join(' · ') }}</p>
            <ol class="path">
              <li><strong>Open a request</strong>{{ w.rule }} Requests from you or a model go to Approvals.</li>
              <li><strong>Check the latest evidence</strong>{{ w.guard }}
                <p class="branch-note">Already healthy? {{ w.healthy }} End the repair.</p>
                <p class="branch-note">If a required check fails, Go holds or refuses the repair.</p>
              </li>
              <li><strong>Apply the repair</strong>{{ w.repair }}</li>
              <li><strong>Verify on a later reading</strong>{{ w.verify }} Go records whether it worked, failed or could not be verified.</li>
            </ol>
            <button type="button" [disabled]="demo || !!item.unavailable || busy() || requested().includes(w.action)"
              (click)="request(w.action)">Request for approval</button>
            @if (item.unavailable) { <span class="dim"> {{ item.unavailable }}</span> }
            @if (requested().includes(w.action)) { <p role="status">Request on file. <a routerLink="/work/approvals">Review the approval →</a></p> }
          </div>
        </details>
      } @empty { <p>This sensor has no associated service repair.</p> }
    }
    @if (failure()) { <p role="alert">{{ failure() }}</p> }
  `,
})
export class RunbooksPage {
  sensor = input<string>();
  protected rows = read.runbooks();
  protected visible = computed(() => (this.rows.value() ?? []).filter(({ workflow }) =>
    !this.sensor() || workflow.sensor === this.sensor() || workflow.related.includes(this.sensor()!)));
  protected demo = inject(READ_ONLY);
  protected busy = signal(false);
  protected requested = signal<string[]>([]);
  protected failure = signal('');
  private writes = inject(Writes);

  protected async request(action: string) {
    if (this.demo || this.busy()) return;
    this.busy.set(true);
    this.failure.set('');
    try {
      await firstValueFrom(this.writes.requestRunbook({ action }));
      this.requested.update(actions => [...actions, action]);
    } catch (err) {
      this.failure.set(errorText(err));
    } finally {
      this.busy.set(false);
    }
  }
}
