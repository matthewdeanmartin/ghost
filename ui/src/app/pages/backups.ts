import { Info } from '../shared/info';
import { Component, computed, effect, inject, signal } from '@angular/core';
import { firstValueFrom } from 'rxjs';
import { errorText, read, Writes } from '../api/api';
import { READ_ONLY } from '../api/read-only';
import { Err } from '../shared/parts';
import { DatePipe, DecimalPipe } from '@angular/common';

@Component({
  selector: 'g-backups',
  imports: [Info, Err, DatePipe, DecimalPipe],
  styles: `
    :host {display:block; max-width: 64rem;}
    .row {display:flex; flex-wrap:wrap; gap:.6rem 1.2rem; align-items:center;}
    .row h2, .row .page-title {margin:0 auto 0 0;}
    section {border-top:1px solid var(--line); padding:1.1rem 0;}
    p {margin:.6rem 0; line-height:1.5;}
    code {overflow-wrap:anywhere;}
    .metrics {font-variant-numeric:tabular-nums; margin:.8rem 0;}
    .metrics b {font-size:1.16em;}
    details {border-top:1px solid var(--line); padding:.9rem 0;}
    summary {cursor:pointer;line-height:1.6;}
    .entry {padding:.45rem 0; font-size:.95rem;}
    .entry span:first-child {flex:1 1 16rem; overflow-wrap:anywhere;}
    nav {margin:.6rem 0;}
    .inventory {display:grid;grid-template-columns:repeat(auto-fit,minmax(min(14rem,100%),1fr));gap:1rem;background:var(--panel);padding:1rem;margin-bottom:1rem;}
    .inventory strong {display:block;font-size:1.12rem;margin-bottom:.3rem;}
    .run-now {font-size:1.06rem;font-weight:bold;padding:.65rem 1.2rem;color:var(--surface);background:var(--ink);}
    .result {padding:.75rem 1rem;border-left:.25rem solid var(--accent);background:var(--panel);}
    .review {background:var(--panel);border:1px solid var(--line);padding:1rem;margin:1rem 0;}
    .review > div {flex:1 1 20rem;}
    .review strong {display:block;margin-bottom:.25rem;}
    .category,.file {display:grid;align-items:center;gap:.4rem 1rem;padding:.65rem 0;border-top:1px solid var(--line);font-variant-numeric:tabular-nums;}
    .category {grid-template-columns:1fr 1fr auto;}
    .actions {display:flex;flex-wrap:wrap;gap:.3rem;}
    .actions button,.filters button {font-size:.9rem;padding:.35rem .6rem;}
    button[aria-pressed=true] {box-shadow:inset 0 0 0 2px var(--accent);font-weight:bold;}
    .file {grid-template-columns:minmax(0,1fr) 7rem 15rem;font-size:.93rem;content-visibility:auto;contain-intrinsic-size:auto 4rem;}
    .file .filename {display:block;text-align:left;white-space:normal;overflow-wrap:anywhere;background:none;border:0;padding:0;color:var(--ink);font:inherit;opacity:1;}
    .filename:enabled:hover {text-decoration:underline;}
    .filters {position:sticky;top:0;background:var(--surface);z-index:1;gap:.35rem;padding:.6rem 0;}
    .filters input {flex:1 1 16rem;min-width:0;}
    .exception {margin-bottom:.7rem;}
    @media(max-width:850px){.category {grid-template-columns:1fr 1fr;} .actions{grid-column:1/-1;}}
    @media(max-width:640px){.file{grid-template-columns:1fr 2fr;} .file>div{grid-column:1/-1;}}
  `,
  template: `
<div class="row"><div class="page-title"><h1>Backups</h1><g-info topic="backups" /></div>
  <button [disabled]="busy() || page.isLoading()" (click)="choose(selected()); page.reload()">Refresh</button>
</div>
<g-err [error]="page.error()" what="backup status" />
@if (locked) {
  <div class="row">
    <button [attr.aria-pressed]="!previewEncrypted()" (click)="previewEncrypted.set(false)">Readable example</button>
    <button [attr.aria-pressed]="previewEncrypted()" (click)="previewEncrypted.set(true)">Encrypted example</button>
  </div>}
@if (writing() || (page.isLoading() && !page.hasValue())) {<p role="status">Checking the backup drive…</p>}
@if (error()) {<p class="err" role="alert">{{error()}}</p>}
@if (page.hasValue()) {
  @let b = display()!;
  @if (b.problem) {<p class="err" role="alert">{{b.problem}}</p>}
  <nav class="row" aria-label="Backup sections">
    <a href="#household" (click)="$event.preventDefault(); household.scrollIntoView()">Choose files</a>
    @if (b.enrolled && b.connected) {<a href="#snapshots" (click)="$event.preventDefault(); jumpToHistory()">Snapshots</a>}
  </nav>
  <section>
    <h2>Destinations</h2>
    @for (d of b.destinations; track d.id) {
      <div class="row entry">
        <button [attr.aria-pressed]="d.id === b.repository" [disabled]="busy() || locked" (click)="choose(d.id)">{{d.name}}</button>
        <span>{{d.connected ? 'Connected' : 'Away'}} · {{d.protection}} · {{d.priority === 'high' ? 'High only' : 'All selected'}}</span>
        @if (!d.connected && d.lastSeen) {<span>Last seen {{d.lastSeen | date:'medium'}}</span>}
        @if (d.id !== b.repository && d.problem) {<span class="note">{{d.problem}}</span>}
        @if (d.id !== b.repository && d.lastCheck) {<span>Identity last verified {{d.lastCheck | date:'medium'}}</span>}
      </div>
    }
    @if (!b.enrolled || b.volumes?.length) {
      <h3>Add a removable drive</h3>
      <p>Enrollment creates a folder and leaves existing files in place. Protection stays fixed for this repository.</p>
      @for (d of b.volumes; track d.id) {
        <div class="row">
          <strong>{{d.drive}} {{d.suggestion}}</strong><span>{{d.freeMiB | number}} MiB free</span>
          @if (d.suggestion) {<span>{{d.protection}} · {{d.priority === 'high' ? 'High only' : 'All selected'}}</span>}
          <button [disabled]="locked || busy()" (click)="pending.set(d.id); applyPolicy(d.protection,d.priority)">Use {{d.drive}}</button>
        </div>
      } @empty {<p>Connect a removable drive and refresh.</p>}
      @if (b.volumes?.length && !suggested()) {
        <label><input type="checkbox" [checked]="encrypted()" (change)="encrypted.set(!encrypted());portable.set(false)"> Encrypt Ghost’s identity with a recovery key only</label>
        <div><label><input type="checkbox" [checked]="portable()" (change)="portable.set(!portable());encrypted.set(false)"> Password archives for identity and household files</label></div>
        <label><input type="checkbox" [checked]="high()" (change)="high.set(!high())"> High priority only</label>
      }
      @for (d of b.volumes; track d.id) {
        @if (pending() === d.id) {
          <div class="row">
            <label>Name <input #nickname [value]="d.suggestion || ''" [disabled]="!!d.suggestion" maxlength="48"></label>
            <label>Reserve MiB <input #reserve type="number" min="16" value="16" [disabled]="!!d.suggestion"></label>
          </div>
          @if (portable()) {
            <label><input type="checkbox" [checked]="remember()" (change)="remember.set(!remember())"> Remember for backups under this Windows account</label>
            <p>Save this passphrase separately. No reset is possible. Keep old passwords for old generations.</p>
            <div class="row">
              <label>Passphrase <input #first type="password" autocomplete="new-password"></label>
              <label>Repeat <input #again type="password" autocomplete="new-password"></label>
              <button [disabled]="busy() || locked" (click)="enrollPassword(d.id, first, again, nickname.value, reserve.valueAsNumber)">Confirm password backup on {{d.drive}}</button>
            </div>
          } @else {
            <p>{{encrypted() ? 'Identity only. Save the recovery key separately.' : 'Anyone with the drive can read the diary, notes and selected household files.'}}</p>
            <button [disabled]="busy() || locked" (click)="act(encrypted() ? 'encrypt' : 'enroll',d.id,'','',nickname.value,reserve.valueAsNumber)">Confirm {{encrypted() ? 'encrypted' : 'readable'}} backup on {{d.drive}}</button>
          }
          <button (click)="choose(b.repository || '')">Cancel</button>
        }
      }
    }
  </section>
  @if (b.enrolled) {
    <section>
      @if (b.password && !b.remembered) {
        <div class="row">
          <label>Backup passphrase <input type="password" autocomplete="off" #secret (input)="password.set(secret.value)" [value]="password()"></label>
          <label><input type="checkbox" [checked]="remember()" (change)="remember.set(!remember())"> Remember for backups under this Windows account</label>
        </div>
      }
      @if (b.connected && b.contents) {
        <h2>Saved on {{b.drive}}</h2>
        @if (b.contents.partial || b.problem) {<p class="note">Only part of the backup could be confirmed. Counts may be incomplete.</p>}
        <div class="inventory">
          @if (!b.encrypted || b.password) {
            <div>
              <strong>{{b.contents.files | number}} household {{b.contents.files === 1 ? 'file' : 'files'}}</strong>
              @if (b.contents.files) {
                {{b.contents.versions | number}} saved versions · Last copied {{b.contents.lastFiles | date:'medium'}}
              } @else if (!b.contents.partial) {No household files saved here yet.}
              <div>{{summary().selected - summary().saved | number}} eligible files pending</div>
            </div>
          }
          <div>
            <strong>{{b.history.length | number}} identity {{b.history.length === 1 ? 'snapshot' : 'snapshots'}}</strong>
            @if (b.history[0]; as latest) {
              Latest saved {{latest.when | date:'medium'}}
              <div>{{latest.files}} files {{latest.memory ? 'including Ghost’s memory' : 'without a memory export'}}</div>
            } @else {No verified identity snapshot yet.}
          </div>
          <div><strong>{{size(b.contents.bytes)}} in backups</strong>
            {{b.password ? 'Encrypted archives' : 'Backup data'}} including older versions
            <div class="dim">{{size(b.freeMiB * 1048576)}} free</div>
          </div>
        </div>
      }
      <div class="row">
        <button class="run-now" [disabled]="locked || busy() || !b.connected || !!b.problem || page.isLoading()" (click)="act('now')">{{b.manual?.running ? 'Backing up…' : 'Back up now'}}</button>
        @if (!b.connected) {<span>Connect this drive and refresh to start a backup.</span>}
      </div>
      @if (b.encrypted && !b.password) {
        <p>Backs up and verifies Ghost’s identity only.</p>
      } @else {
        <p>Verifies Ghost’s identity, then copies and verifies new or changed files from your selection. You can leave this page while it runs.</p>
      }
      @if (b.manual?.message) {
        <div class="result" [class.err]="b.manual.failed" role="status">
          <strong>{{b.manual.running ? 'In progress' : 'Last manual backup'}}</strong>
          @if (b.manual.finished) { · {{b.manual.finished | date:'medium'}}}
          <div>{{b.manual.message}}</div>
          @if (!b.encrypted || b.password) {
            <div>Household files copied and verified this run · {{b.manual.copied | number}}
              @if (b.manual.remaining) { · {{b.manual.remaining | number}} {{b.manual.running ? 'remaining' : 'deferred'}}}
            </div>
          }
          @if (b.manual.limited) {<div>Some folders could not be fully scanned.</div>}
        </div>
      }
      <p>
        @if (b.result === 'failed') {
          Ghost’s last identity check failed.
          @if (b.lastCheck) {Last successful check {{b.lastCheck | date:'medium'}}.}
        } @else if (b.lastCheck) {
          Ghost’s identity was verified {{b.lastCheck | date:'medium'}}.
          @if (b.result === 'unchanged') {The identity files matched the last snapshot, so Ghost reused it.}
          @else if (b.result === 'created') {Ghost saved a new identity snapshot.}
        } @else {Ghost’s identity has not been backed up here yet.}
      </p>
      @if (b.password) {
        @if (b.remembered) {<p>Windows remembers the passphrase for backups on this PC. You still need it to restore.</p>}
        <details><summary>Manage passphrase</summary>
          @if (b.remembered) {
            <button [disabled]="locked || busy()" (click)="act('forget')">Forget passphrase and disable scheduled backups</button>
          }
          <p>Keep the old passphrase for earlier archives. A change starts a fresh generation and turns off scheduling.</p>
          <div class="row">
            <label>Current passphrase <input #current type="password" autocomplete="off"></label>
            <label>New passphrase <input #newPass type="password" autocomplete="new-password"></label>
            <label>Repeat <input #repeatPass type="password" autocomplete="new-password"></label>
            <button [disabled]="locked || busy()" (click)="enrollPassword('',newPass,repeatPass,'',16,current)">Change passphrase</button>
          </div>
        </details>
      }
      @if (b.password) {<p>Restore with Ghost Restore or 7-Zip. Keep the passphrase separately.</p>}
      @else if (b.encrypted) {<p class="note">Save <code>{{b.keyPath || 'identity-recovery.key'}}</code> from Ghost’s state directory separately, away from this PC and the drive. Keep a second copy in a safe place. Test a restore with that copy. Losing every copy permanently locks these snapshots.</p>} @else {
        <p>Readable without a key. Open <code>Files</code> for household copies and <code>Identity</code> for Ghost’s changed documents.</p>
      }
      <div class="row">
        <button [disabled]="locked || busy()" (click)="act(b.highOnly ? 'limit-all' : 'limit-high')">{{b.highOnly ? 'High only · allow all selected' : 'All selected · limit to high'}}</button>
        <span>{{b.reserve || 16}} MiB reserved</span>
        <strong>Scheduled backups {{b.automatic ? 'on' : 'off'}}</strong>
        <button [disabled]="locked || busy()" (click)="act(b.automatic ? 'disable' : 'enable')">{{b.automatic ? 'Disable' : 'Enable'}} scheduled backups</button>
      </div>
      @if (b.password && !b.remembered) {<p>Scheduling saves the passphrase under this Windows account.</p>}
      @if (b.lastCheck) {
        <details><summary>Record a restore drill</summary>
          @for (d of b.destinations; track d.id) {
            @if (d.id === b.repository) {<p>{{d.lastDrill ? 'Last restore you confirmed on ' + (d.lastDrill | date:'medium') : 'No restore drill recorded for this drive.'}}</p>}
          }
          <p>Only confirm after restoring to a separate folder and checking the contents yourself.</p>
          <button [disabled]="busy() || locked" (click)="act('confirm-drill')">I restored and checked this backup</button>
        </details>
      }
      <details><summary>Retire this destination</summary><button [disabled]="busy() || locked" (click)="act('retire')">Stop future writes and keep previous copies</button></details>
      <p class="dim">Ghost checks identity daily. Eligible scheduled wake-ups also review household coverage at most hourly. Unchanged files keep their previous versions.</p>
    </section>
  }
  @let c = b.coverage;
  @let canChoose = b.enrolled && (!b.encrypted || b.password);
  @let disabled = !canChoose || busy() || page.isLoading() || locked;
  <section id="household" #household>
    <div class="row">
      <h2>Household files</h2>
      <button [disabled]="busy() || locked" (click)="act('scan')">Check coverage</button>
    </div>
    @if (!canChoose) {<p class="note">File copying requires a readable or password destination.</p>}
    @if (c.problem) {<p class="err" role="alert">{{c.problem}}</p>}
    @if (c.scanned) {
      @let plan = summary();
      <div class="review row">
        <div>
          <strong>{{plan.suggested | number}} suggested · {{plan.suggestedBytes / 1048576 | number:'1.0-1'}} MiB</strong>
          <div>High priority for these names only. Exclusions stay in effect.</div>
        </div>
        <button [disabled]="disabled || !plan.suggested" (click)="act('approve-list','',c.revision)">Approve all suggested ({{plan.suggested | number}})</button>
      </div>
      <div class="row metrics" aria-live="polite">
        <b>{{plan.selected | number}} selected · {{plan.bytes / 1048576 | number:'1.0-1'}} MiB</b>
        <span>{{plan.saved | number}} saved · {{plan.selected - plan.saved | number}} pending</span>
        <span>{{plan.excluded | number}} excluded · {{rows().length | number}} scanned</span>
      </div>
      @if (b.connected && plan.pendingBytes > (b.freeMiB - (b.reserve || 16)) * 1048576) {
        <p class="note">Pending files exceed available space after the reserve. Earlier versions stay on the drive.</p>
      }
      @if (c.limited) {<p class="note">Partial inventory. Some folders were unavailable, too deep or at the scan limit.</p>}
      <h3>Categories</h3>
      <p>Include covers current and future files across folders. Downloads and personal archives need individual approval. Exclude blocks the whole category, including previously selected files. Existing copies stay on the drive.</p>
      @for (cat of categories(); track cat.kind) {
        <div class="category" role="group" [attr.aria-label]="cat.kind">
          <div><strong>{{cat.kind}}</strong>
            @if (cat.policy === 'skip') { · Excluded}
            @else if (cat.policy === 'high') { · High priority}
            @else if (cat.policy === 'include') { · Included}
            <div class="dim">{{cat.count | number}} files · {{cat.bytes / 1048576 | number:'1.0-1'}} MiB</div>
          </div>
          <div>{{cat.selected | number}} selected · {{cat.suggested | number}} suggested
            @if (cat.individual) {<div class="dim">{{cat.individual | number}} individual only</div>}
          </div>
          <div class="actions">
            @if (cat.bulk) {
              <button [disabled]="disabled" [attr.aria-pressed]="cat.policy === (b.highOnly ? 'high' : 'include')"
                (click)="act(b.highOnly ? 'category-high':'category-include','',cat.kind)">{{b.highOnly ? 'Include high' : 'Include'}}</button>
            }
            <button [disabled]="disabled" [attr.aria-pressed]="cat.policy === 'skip'" (click)="act('category-skip','',cat.kind)">Exclude</button>
            <button [disabled]="disabled" [attr.aria-pressed]="!cat.policy || cat.policy === 'review'" (click)="act('category-review','',cat.kind)">Use file rules</button>
          </div>
        </div>
      } @empty {<p>No matching files found.</p>}
      <div class="row entry">
        <span>{{c.excludeArchives ? 'Archives and likely account exports excluded for this destination' : 'Likely personal archives available for review'}}</span>
        <button [disabled]="busy() || locked" (click)="act(c.excludeArchives ? 'review-archives' : 'exclude-archives')">{{c.excludeArchives ? 'Restore previous archive choices' : 'Exclude archives and exports'}}</button>
      </div>
      <p class="dim">Last scan {{c.scanned | date:'medium'}} · {{c.skipped || 0}} deferred ({{(c.skippedBytes || 0) / 1048576 | number:'1.0-1'}} MiB). Check coverage to refresh estimates.</p>
    } @else {<p>Check coverage to see categories and suggested files before copying anything.</p>}
  </section>
  @if (c.scanned) {
    <section id="file-list">
      <h2>Files</h2>
      <p>Choose a filename to make an exception. Filters only change what you see.</p>
      <div class="filters row">
        <input type="search" aria-label="Find files" placeholder="Search filenames, folders or categories" [value]="query()" (input)="query.set($any($event.target).value)">
        @for (label of filters; track label) {
          <button [attr.aria-pressed]="filter() === label" (click)="filter.set(label)">{{label}}</button>
        }
        <span>{{visible().length | number}} files</span>
        <button (click)="household.scrollIntoView()">↑ Categories</button>
      </div>
      @for (r of visible(); track r.file.id) {
        <div class="file">
          <div>
            <button class="filename" [disabled]="disabled || r.blocked || r.large" (click)="editing.set(editing()===r.file.id ? '' : r.file.id)">{{r.file.name}}</button>
            <div class="dim">{{r.group.folder}} · {{r.group.kind}} @if (r.group.advice) { · Ghost suggests {{r.group.advice}} }</div>
          </div>
          <span>{{r.file.bytes / 1048576 | number:'1.0-2'}} MiB</span>
          <span>{{r.state}} @if (r.selected && r.high) { · High }
            @if (r.file.copies) {<small> · {{r.file.copies}} on record</small>}
            @if (r.selected && r.file.reason && r.file.reason !== 'Ready' && r.file.reason !== 'Outside priority limit') {<small> · {{r.file.reason}}</small>}
          </span>
        </div>
        @if (editing() === r.file.id && !r.blocked && !r.large) {
          <div class="actions exception">
            <button [disabled]="disabled" (click)="act('include-high','',r.file.id)">Include high</button>
            @if (!b.highOnly) {
              <button [disabled]="disabled" (click)="act('include-normal','',r.file.id)">Include normal</button>
            }
            <button [disabled]="disabled" (click)="act('skip','',r.file.id)">Exclude file</button>
            <button [disabled]="disabled" (click)="act('reset-file','',r.file.id)">Use category rule</button>
            <button (click)="editing.set('')">Cancel</button>
          </div>
        }
      } @empty {<p>No matching files.</p>}
    </section>
  }
  @if (b.enrolled) {
    @if (b.connected) {
      <section id="snapshots">
        <div class="row"><h2>Snapshots</h2><a href="#household" (click)="$event.preventDefault(); household.scrollIntoView()">Back to categories</a></div>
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
        @if (!b.password) {<p class="dim">Restore offline into a new, private directory with <code>ghost recover-self --repository DIR {{b.encrypted ? '--key FILE ' : ''}}--snapshot latest --out NEW_DIR</code>.</p>}
      </section>
    }
  }
}
`,
})
export class BackupsPage {
  protected readonly selected = signal('');
  protected readonly page = read.backups(this.selected);
  protected readonly password = signal('');
  protected readonly remember = signal(true);
  protected readonly portable = signal(false);
  protected readonly high = signal(false);
  protected readonly suggested = computed(() => this.page.value()?.volumes?.some(d => d.id === this.pending() && d.suggestion));
  protected applyPolicy(mode:string,priority:string) {
    if (!mode && this.suggested()) return;
    if (mode) {this.encrypted.set(mode==='key'); this.portable.set(mode==='password'); this.high.set(priority==='high');}
  }
  protected choose(id:string) {
    this.password.set(''); this.pending.set(''); this.error.set(''); this.selected.set(id); this.query.set(''); this.filter.set('All'); this.editing.set('');
    this.portable.set(false);this.encrypted.set(false);this.high.set(false);
  }
  protected enrollPassword(id:string,a:HTMLInputElement,b:HTMLInputElement,name:string,reserve:number,current?:HTMLInputElement) {
    if (a.value!==b.value || [...a.value].length<12) {this.error.set('Enter the same passphrase twice, at least 12 characters.');return;}
    const pass=a.value; a.value=b.value='';
    if (id) void this.act('password',id,'',pass,name,reserve);
    else if (current) { const old=current.value; current.value=''; void this.act('change-password','','',old,'',16,pass); }
  }
  protected readonly locked = inject(READ_ONLY);
  private readonly writes = inject(Writes);
  private readonly writing = signal(false);
  protected readonly busy = computed(()=> this.writing() || !!this.page.value()?.manual?.running);
  constructor() {
    effect(onCleanup => {
      if (!this.page.hasValue() || this.page.isLoading() || !this.page.value()?.manual?.running) return;
      const timer = setTimeout(()=>this.page.reload(),3000);
      onCleanup(()=>clearTimeout(timer));
    });
  }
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
  protected size(bytes:number) {
    if (bytes < 1024) return bytes + ' bytes';
    if (bytes < 1048576) return (bytes/1024).toFixed(1)+' KiB';
    if (bytes < 1073741824) return (bytes/1048576).toFixed(1)+' MiB';
    return (bytes/1073741824).toFixed(2)+' GiB';
  }
  protected jumpToHistory() { document.getElementById('snapshots')?.scrollIntoView(); }
  protected readonly query = signal('');
  protected readonly editing = signal('');
  protected readonly filters = ['All','Suggested','Selected','Excluded','Pending'];
  protected readonly filter = signal('All');
  protected readonly rows = computed(() => {
    const data = this.display();
    return (data?.coverage.groups ?? []).flatMap(group => {
      const bulk = group.folder !== 'Downloads' && group.kind !== 'Likely personal archives';
      const blocked = group.policy === 'skip';
      const included = bulk && (group.policy === 'include' || group.policy === 'high');
      return group.items.map(file => {
        const choice = file.choice && file.choice !== 'review' ? file.choice : included ? 'include' : group.choice;
        const large = file.bytes > 268435456;
        const high = file.priority && file.priority !== 'inherit' ? file.priority === 'high' :
          (bulk && group.policy === 'high') || group.priority === 'high';
        const suggested = !blocked && bulk && !large && choice === 'review' && !!file.proposed;
        const excluded = blocked || choice === 'skip';
        const selected = !excluded && !large && choice === 'include' && (!data?.highOnly || high);
        const state = excluded ? 'Excluded' : large ? 'Over 256 MiB' : suggested ? 'Suggested' :
          selected ? (file.saved ? 'Saved' : 'Pending') : choice === 'include' ? 'Normal · outside limit' : 'Unselected';
        return {group,file,bulk,blocked,large,high,suggested,excluded,selected,state};
      });
    });
  });
  protected readonly visible = computed(() => {
    const query = this.query().trim().toLowerCase();
    const filter = this.filter();
    return this.rows().filter(r => (filter === 'All' || filter === r.state || (filter === 'Selected' && r.selected))
      && (!query || [r.group.kind,r.group.folder,r.file.name].some(s => s.toLowerCase().includes(query))));
  });
  protected readonly categories = computed(() => {
    const cats = new Map<string,{kind:string,policy:string,bulk:boolean,count:number,bytes:number,selected:number,suggested:number,individual:number}>();
    for (const r of this.rows()) {
      const kind = r.group.kind;
      const cat = cats.get(kind) ?? {kind,policy:r.group.policy,bulk:false,count:0,bytes:0,selected:0,suggested:0,individual:0};
      cat.count++;
      cat.bytes += r.file.bytes;
      if (r.bulk) cat.bulk = true;
      else cat.individual++;
      if (r.suggested) cat.suggested++;
      if (r.selected) cat.selected++;
      cats.set(kind,cat);
    }
    return [...cats.values()].sort((a,b)=>a.kind.localeCompare(b.kind));
  });
  protected readonly summary = computed(() => {
    const total = {selected:0,bytes:0,saved:0,excluded:0,suggested:0,suggestedBytes:0,pendingBytes:0};
    for (const r of this.rows()) {
      if (r.suggested) { total.suggested++; total.suggestedBytes += r.file.bytes; }
      if (r.excluded) total.excluded++;
      if (r.selected) {
        total.selected++;
        total.bytes += r.file.bytes;
        if (r.file.saved) total.saved++;
        else total.pendingBytes += r.file.bytes;
      }
    }
    return total;
  });
  protected async act(action:string,device='',group='',pass='',name='',reserve=16,newPassword='') {
    if (this.locked || this.busy() || ((action === 'enroll' || action === 'encrypt' || action === 'password') && device !== this.pending())) return;
    this.pending.set('');
    this.writing.set(true);
    this.error.set('');
    const repository=this.display()?.repository;
    const password=pass || (['now','enable'].includes(action) ? this.password() : '');
    this.password.set('');
    try { await firstValueFrom(this.writes.backup({action,device,group,
      ...((action==='now' || action==='password') && password && this.remember() ? {remember:true} : {}),
      ...(action.startsWith('category-') ? {revision:this.display()?.coverage.revision} : {}),
      ...(newPassword ? {newPassword} : {}), ...(repository ? {repository} : {}), ...(password ? {password} : {}),
      ...(device && this.high() ? {priority:'high'} : {}), ...(name ? {name} : {}), ...(reserve!==16 ? {reserve} : {})
    })); this.editing.set(''); if(action==='retire') this.choose(''); }
    catch (e) { this.error.set(errorText(e)); }
    finally { this.writing.set(false); this.page.reload(); }
  }
}
