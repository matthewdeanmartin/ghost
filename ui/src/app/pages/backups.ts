import { Component, computed, inject, signal } from '@angular/core';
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
    details {border-top:1px solid var(--line); padding:.9rem 0;}
    summary {cursor:pointer;line-height:1.6;}
    .entry {padding:.45rem 0; font-size:.95rem;}
    .entry span:first-child {flex:1 1 16rem; overflow-wrap:anywhere;}
    .tag {border:1px solid var(--line); padding:.25rem .6rem; border-radius:1rem;}
  `,
  template: `
<div class="row"><h1>Backups</h1>
  <button [disabled]="busy() || page.isLoading()" (click)="pending.set(''); page.reload()">Refresh</button>
</div>
<p>Ghost’s identity snapshots include the charter, diary, available digests and, when present, garden history, collected cards and open notes to self. Every previous snapshot stays on the drive.</p>
<g-err [error]="page.error()" what="backup status" />
@if (locked) {<p class="note">Read-only examples. Choose a backup format to preview its recovery instructions.</p>
  <div class="row">
    <button [attr.aria-pressed]="!previewEncrypted()" (click)="previewEncrypted.set(false)">Readable example</button>
    <button [attr.aria-pressed]="previewEncrypted()" (click)="previewEncrypted.set(true)">Encrypted example</button>
  </div>}
@if (busy() || page.isLoading()) {<p role="status">Checking the backup drive…</p>}
@if (error()) {<p class="err" role="alert">{{error()}}</p>}
@if (page.hasValue()) {
  @let b = display()!;
  @if (b.problem) {<p class="err" role="alert">{{b.problem}}</p>}
  @if (!b.enrolled) {
    <section>
      <h2>Choose one removable drive</h2>
      <p>Enrollment creates a new folder. Existing files stay in place.</p>
      <label><input type="checkbox" [disabled]="busy() || locked" [checked]="encrypted()" (change)="encrypted.set(!encrypted());pending.set('')"> Encrypt Ghost’s identity</label>
      @if (encrypted()) {
        <p class="note">Identity only. Save the recovery key separately. Household file copying is unavailable on encrypted repositories.</p>
      } @else {
        <p class="note">Readable without a key. Anyone with the drive can read the diary, notes and any household files you choose.</p>
      }
      <p>Choose the format before enrolling. It stays fixed for this repository.</p>
      @for (d of b.volumes; track d.id) {
        <div class="row">
          <strong>{{d.drive}}</strong><span>{{d.freeMiB | number}} MiB free</span>
          @if (pending() === d.id) {
            <button [disabled]="busy() || locked" (click)="act(encrypted() ? 'encrypt' : 'enroll',d.id)">Confirm {{encrypted() ? 'encrypted' : 'readable'}} backup on {{d.drive}}</button>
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
        <button [disabled]="locked || busy() || !b.connected || !!b.problem" (click)="act('run')">Back up Ghost and verify</button>
      </div>
      <p>Last verified {{b.lastCheck ? (b.lastCheck | date:'medium') : '—'}} · {{b.result || 'Awaiting first run'}}</p>
      @if (b.encrypted) {<p class="note">Save <code>identity-recovery.key</code> from Ghost’s state directory separately, away from this PC and the drive. Keep a second copy in a safe place. Test a restore with that copy. Losing every copy permanently locks these snapshots.</p>} @else {
        <p>Readable without a key. Open <code>Files</code> for household copies and <code>Identity</code> for Ghost’s changed documents.</p>
      }
      <div class="row">
        <strong>Scheduled backups {{b.automatic ? 'on' : 'off'}}</strong>
        <button [disabled]="locked || busy()" (click)="act(b.automatic ? 'disable' : 'enable')">{{b.automatic ? 'Disable' : 'Enable'}} scheduled backups</button>
      </div>
      <p class="dim">Ghost checks identity daily. Eligible scheduled wake-ups also review household coverage at most hourly. Unchanged files keep their previous versions.</p>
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
            <span>{{s.memory ? 'Includes memory' : 'Documents only'}}</span>
          </div>
          <code>{{s.id}}</code>
        } @empty {<p>No snapshots on this drive yet.</p>}
        <p class="dim">Restore offline into a new, private directory with <code>ghost recover-self --repository DIR {{b.encrypted ? '--key FILE ' : ''}}--snapshot latest --out NEW_DIR</code>.</p>
      </section>
    }
  }
  @let c = b.coverage;
  <section>
    <div class="row">
      <h2>Household files</h2>
      <button [disabled]="busy() || locked" (click)="act('scan')">Check coverage</button>
      @if (b.enrolled && !b.encrypted) {
        <button [disabled]="busy() || locked || !b.connected || !!b.problem" (click)="act('copy')">Copy next batch</button>
      }
    </div>
    <p>Check local file names, dates and sizes in Desktop, Pictures and Documents up to two folders deep, plus loose files in Downloads. Installers, disk images and generic archives are excluded.</p>
    <div class="row">
      <strong>{{c.excludeArchives ? 'Archives and likely account exports excluded on this machine' : 'Likely personal archives available for review'}}</strong>
      <button [disabled]="busy() || locked" (click)="act(c.excludeArchives ? 'review-archives' : 'exclude-archives')">{{c.excludeArchives ? 'Restore previous archive choices' : 'Exclude archives and exports'}}</button>
    </div>
    <p>Ghost reviews group totals on scheduled runs. Only your selections authorize copying. Downloads and personal archives require individual selection.</p>
    @if (!b.enrolled || b.encrypted) {<p class="note">File copying requires a readable drive enrollment.</p>}
    @if (c.problem) {<p class="err" role="alert">{{c.problem}}</p>}
    @if (c.scanned) {
      @let plan = estimate();
      <div class="row metrics"><b>{{plan.saved}} copies on record</b>
        <span>{{plan.count}} pending · {{plan.bytes / 1048576 | number:'1.0-1'}} MiB selected</span>
        <span>{{plan.undecided}} awaiting a choice</span>
      </div>
      @if (b.connected && plan.bytes > 0 && plan.bytes > (b.freeMiB - 16) * 1048576) {
        <p class="note">Your selections exceed the available space after reserving 16 MiB. Earlier versions will stay on the drive.</p>
      }
      <p class="dim">Checked {{c.scanned | date:'medium'}} · {{b.connected ? 'Previously verified copies' : 'Last known copies'}} · 24 files or 32 MiB per batch, or one larger file up to 256 MiB.</p>
      @if (c.limited) {<p class="note">Partial inventory. Some folders were unavailable, too deep or at the scan limit.</p>}
      @for (g of c.groups; track g.id) {
        <details>
          <summary><strong>{{g.folder}} · {{g.kind}}</strong> — {{g.saved}} of {{g.count}} saved · {{g.bytes / 1048576 | number:'1.0-1'}} MiB · {{g.choice === 'include' ? 'Included' : g.choice === 'skip' ? 'Skipped' : 'By selection'}}
            @if (g.advice) {<span class="tag">Ghost suggests {{g.advice === 'ask' ? 'review' : g.advice}}</span>}
          </summary>
          @if (g.oversize) {<p class="note">{{g.oversize}} over the size limit</p>}
          @if (b.enrolled && !b.encrypted) {
            <div class="row">
              @if (g.folder !== 'Downloads' && g.kind !== 'Likely personal archives') {
                <button [disabled]="locked || busy() || g.choice === 'include'" (click)="act('include','',g.id)">Include current and future files</button>
              }
              <button [disabled]="locked || busy() || g.choice === 'skip'" (click)="act('skip','',g.id)">Skip group</button>
              <button [disabled]="locked || busy() || g.choice === 'review'" (click)="act('review','',g.id)">Return to review</button>
            </div>
            <p class="dim">Individual choices override the group. Skipping keeps existing copies.</p>
          }
          @for (f of g.items; track f.id) {
            <div class="row entry">
              <span>{{f.name}}</span><span>{{f.bytes / 1048576 | number:'1.0-2'}} MiB {{f.saved ? '· Saved' : ''}}</span>
              @if (b.enrolled && !b.encrypted && f.bytes <= 268435456) {
                <select [attr.aria-label]="'Backup choice for ' + f.name" [disabled]="busy() || locked" [value]="f.choice || 'review'" (change)="act($any($event.target).value,'',f.id)">
                  <option value="review">Use group choice</option>
                  <option value="include">Include</option>
                  <option value="skip">Skip</option>
                </select>
              }
            </div>
          }
        </details>
      } @empty {<p>No matching files found.</p>}
    }
  </section>
}
`,
})
export class BackupsPage {
  protected readonly page = read.backups();
  protected readonly locked = inject(READ_ONLY);
  private readonly writes = inject(Writes);
  protected readonly busy = signal(false);
  protected readonly encrypted = signal(false);
  protected readonly pending = signal('');
  protected readonly error = signal('');
  protected readonly previewEncrypted = signal(false);
  protected readonly display = computed(() => {
    const data = this.page.value();
    if (!data || !this.locked || !this.previewEncrypted()) return data;
    return {...data, encrypted:true, coverage:{...data.coverage, groups:data.coverage.groups.map(g => ({
      ...g, choice:'review', saved:0, items:g.items.map(f => ({...f, saved:false, choice:''}))
    }))}};
  });
  protected readonly estimate = computed(() => {
    const total = {count:0, bytes:0, saved:0, undecided:0};
    for (const group of this.display()?.coverage.groups ?? []) {
      for (const file of group.items) {
        const choice = file.choice && file.choice !== 'review' ? file.choice : group.choice;
        if (file.saved) total.saved++;
        else if (choice === 'include' && file.bytes <= 268435456) {
          total.count++;
          total.bytes += file.bytes;
        } else if (choice === 'review') total.undecided++;
      }
    }
    return total;
  });
  protected async act(action:string,device='',group='') {
    if (this.locked || this.busy() || ((action === 'enroll' || action === 'encrypt') && device !== this.pending())) return;
    this.pending.set('');
    this.busy.set(true);
    this.error.set('');
    try { await firstValueFrom(this.writes.backup({action,device,group})); }
    catch (e) { this.error.set(errorText(e)); }
    finally { this.busy.set(false); this.page.reload(); }
  }
}
