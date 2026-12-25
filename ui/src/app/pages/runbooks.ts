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
    nav { display: flex; flex-wrap: wrap; gap: .5rem; margin: 1rem 0; }
    nav a { padding: .4rem .8rem; border: 1px solid var(--line); border-radius: var(--radius); background: var(--surface); text-decoration: none; }
    nav a[aria-current] { background: var(--accent); color: var(--surface); }
    .path { padding-left: 1.6rem; }
    .path li { padding: .45rem .8rem; border-left: 2px solid var(--info-edge); }
    .path strong { display: block; }
    .branch-note { margin: .45rem 0; background: var(--panel); padding: .4rem .7rem; }
  `,
  template: `
    <h1>Runbooks</h1>
    <p>Some checks need only a review. For service repairs, you or Ghost can request approval and Go checks the machine before acting.</p>
    <p><a routerLink="/work/approvals" [queryParams]="{state:'all'}">Requests and decisions →</a> · <a routerLink="/docker">Service readings and repair outcomes →</a></p>
    @if (sensor()) { <p>For sensor <b>{{ sensor() }}</b> · <a routerLink="/work/runbooks">Show all runbooks</a></p> }
    <g-err [error]="rows.error()" what="runbooks" />
    <nav aria-label="Runbooks">
      @for (b of books(); track b.id) {
        <a [routerLink]="[]" [queryParams]="{runbook: b.id}" queryParamsHandling="merge" [attr.aria-current]="b.id === chosen() ? 'true' : null">{{ b.title }}</a>
      }
    </nav>
    @if (chosen() === 'winget') {
      <section class="section-panel">
        <h2>Review available app updates</h2>
          <p>Ghost checks daily at most. The reminder starts at 15 known upgrades. The count alone cannot tell you which fixes are urgent.</p>
          <p><a routerLink="/observe/sensors/winget_outdated">See the latest recorded packages and versions →</a></p>
          <ol class="path">
            <li><strong>Refresh the list in PowerShell</strong>
              <code>winget upgrade</code> lists candidates. Check <code>winget pin list</code> for deliberate holds. If the scan failed or a version is unknown, check the app itself.</li>
            <li><strong>Choose a small batch</strong>
              Start with everyday apps that open external files, mail or web pages. Check the publisher’s release notes. Save work and close each app before updating it.
              <p class="branch-note">Plan downtime separately for network access, sign-in tools, Docker, WSL, databases, compilers and shared runtimes. Make sure you can reconnect and test your projects.</p></li>
            <li><strong>Update one app yourself</strong>
              Use its own updater or replace PACKAGE_ID and SOURCE with the exact values from the fresh list.
              <p><code>winget upgrade --id PACKAGE_ID --exact --source SOURCE</code></p>
              Check the publisher. An administrator prompt needs you. Ghost cannot approve it or assume that an update can run unattended. Avoid blanket upgrades, overriding pins or forcing a restart.</li>
            <li><strong>Check the result</strong>
              Reopen the app and test a normal task. Check <code>winget list --id PACKAGE_ID --exact</code> and repeat <code>winget upgrade</code>. If anything fails, stop the batch and keep the error for diagnosis.</li>
          </ol>
          <p>Ghost can list and group updates. Only you run installers. This review never queues a repair. Any future automation must wait until a release is at least 60 days old and space upgrade sessions at least 14 days apart.</p>
      </section>
    }
    @if (rows.hasValue()) {
      @if (current(); as item) {
        @let w = item.workflow;
        <section class="section-panel"><h2>{{ w.title }}</h2>
          <p>{{ w.problem }}</p>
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
        </section>
      } @else if (!books().length) { <p>This sensor has no associated service repair.</p> }
    }
    @if (failure()) { <p role="alert">{{ failure() }}</p> }
  `,
})
export class RunbooksPage {
  sensor = input<string>();
  runbook = input<string>();
  protected books = computed(() => [
    ...(!this.sensor() || this.sensor() === 'winget_outdated' ? [{ id: 'winget', title: 'Review app updates' }] : []),
    ...this.visible().map(({ workflow }) => ({ id: workflow.action, title: workflow.title })),
  ]);
  protected chosen = computed(() => this.books().find(b => b.id === this.runbook())?.id ?? this.books()[0]?.id);
  protected current = computed(() => this.visible().find(r => r.workflow.action === this.chosen()));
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
