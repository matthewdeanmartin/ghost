import { Component, inject, signal } from '@angular/core';
import { firstValueFrom } from 'rxjs';
import { errorText, read, Writes } from '../api/api';
import { READ_ONLY } from '../api/read-only';
import { Err } from '../shared/parts';
import { DatePipe, DecimalPipe } from '@angular/common';

@Component({
  selector: 'g-backups',
  imports: [Err, DatePipe, DecimalPipe],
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
<div class="row"><h1>Identity backups</h1>
  <button [disabled]="busy() || page.isLoading()" (click)="pending.set(''); page.reload()">Refresh</button>
</div>
<p>Encrypted copies of the charter, diary and available digests. Changed files get new versions. Every previous snapshot stays on the drive.</p>
<g-err [error]="page.error()" what="backup status" />
@if (locked) {<p class="note">The demo is read-only.</p>}
@if (busy() || page.isLoading()) {<p role="status">Checking the backup drive…</p>}
@if (error()) {<p class="err" role="alert">{{error()}}</p>}
@if (page.hasValue()) {
  @let b = page.value();
  @if (b.problem) {<p class="err" role="alert">{{b.problem}}</p>}
  @if (!b.enrolled) {
    <section>
      <h2>Choose one removable drive</h2>
      <p>Enrollment creates a new folder and a private recovery key. It leaves existing files in place and never formats the drive.</p>
      @for (d of b.volumes; track d.id) {
        <div class="row">
          <strong>{{d.drive}}</strong><span>{{d.freeMiB | number}} MiB free</span>
          @if (pending() === d.id) {
            <button (click)="act('enroll',d.id)">Confirm enrollment of {{d.drive}}</button>
            <button (click)="pending.set('')">Cancel</button>
          } @else {
            <button [disabled]="locked || busy()" (click)="pending.set(d.id)">Use {{d.drive}}</button>
          }
        </div>
      } @empty {<p class="note">Connect a removable drive and refresh.</p>}
    </section>
  } @else {
    <section>
      <div class="row"><h2>{{b.connected ? b.drive + ' connected' : 'Drive unavailable'}}</h2>
        @if (b.connected) {<span>{{b.freeMiB | number}} MiB free</span>}
        <button [disabled]="locked || busy() || !b.connected || !!b.problem" (click)="act('run')">Back up and verify</button>
      </div>
      <p>Last verified {{b.lastCheck ? (b.lastCheck | date:'medium') : '—'}} · {{b.result || 'Awaiting first run'}}</p>
      <p class="note">Save <code>identity-recovery.key</code> from Ghost’s state directory separately, away from this PC and the drive. Without it you cannot recover the files.</p>
      <div class="row">
        <strong>Daily backup {{b.automatic ? 'on' : 'off'}}</strong>
        <button [disabled]="locked || busy()" (click)="act(b.automatic ? 'disable' : 'enable')">{{b.automatic ? 'Disable' : 'Enable'}} daily backup</button>
      </div>
      <p class="dim">Ghost checks on scheduled wake-ups and retries when the drive returns. An unchanged check verifies the latest copy without adding a snapshot.</p>
    </section>
    @if (b.connected) {
      <section>
        <h2>Snapshots</h2>
        <p><code>GhostBackup/{{b.repository}}</code></p>
        @for (s of b.history; track s.id) {
          <div class="row metrics">
            <b>{{s.when | date:'medium'}}</b>
            <span>{{s.changed}} of {{s.files}} files changed</span>
            <span>{{s.bytes | number}} bytes total</span>
          </div>
          <code>{{s.id}}</code>
        } @empty {<p>No snapshots on this drive yet.</p>}
        <p class="dim">Recover into a new directory with <code>ghost recover-self --repository DIR --key FILE --snapshot ID --out NEW_DIR</code>.</p>
      </section>
    }
  }
}
`,
})
export class BackupsPage {
  protected readonly page = read.backups();
  protected readonly locked = inject(READ_ONLY);
  private readonly writes = inject(Writes);
  protected readonly busy = signal(false);
  protected readonly pending = signal('');
  protected readonly error = signal('');
  protected async act(action:string,device='') {
    if (this.locked || this.busy() || (action === 'enroll' && device !== this.pending())) return;
    this.pending.set('');
    this.busy.set(true);
    this.error.set('');
    try { await firstValueFrom(this.writes.backup({action,device})); }
    catch (e) { this.error.set(errorText(e)); }
    finally { this.busy.set(false); this.page.reload(); }
  }
}
