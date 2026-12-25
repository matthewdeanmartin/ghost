import { DatePipe } from '@angular/common';
import { Component, computed, inject, signal, viewChild } from '@angular/core';
import { RouterLink } from '@angular/router';
import { firstValueFrom, Observable } from 'rxjs';
import { errorText, read, Writes } from '../api/api';
import { READ_ONLY } from '../api/read-only';
import { Info } from '../shared/info';
import { Err } from '../shared/parts';
import { Who } from '../shared/who';

const prose = '.text {white-space:pre-wrap;overflow-wrap:anywhere;line-height:1.55}';
const field = 'input,select,textarea {font:inherit;color:var(--ink);background:var(--surface);padding:.6rem;border:1px solid var(--line);border-radius:var(--radius);box-sizing:border-box}';

/** What the caretaker saw, decided and left for next time. */
@Component({
  selector: 'g-notebook',
  imports: [DatePipe, Err, Info, RouterLink],
  styles: `${prose} :host {display:block;max-width:80ch} article {margin-block:1rem} h3 {margin:1rem 0 .3rem}`,
  template: `
<div class="page-title"><h1>Notebook</h1><g-info topic="caretaker" /></div>
<g-err [error]="page.error()" what="the caretaker" />
@if (page.hasValue()) {
  @let v = page.value();
  <p>{{ !v.hired ? 'Nobody holds the job.' : v.ready ? v.model + ' is on duty.' : 'Hired, waiting for a key.' }} <a routerLink="/caretaker/job">The job →</a></p>
  @for (n of v.visits; track n.id) {
    <article class="section-panel">
      <p class="dim">{{ n.at | date: 'EEE MMM d, HH:mm' }} · {{ n.model }} · {{ n.facts }} facts read · <a [routerLink]="['/work/runs', n.runId]">run</a></p>
      <p class="text">{{ n.notebook }}</p>
      @if (n.watch.length) {<p>Watching: {{ n.watch.join('; ') }}</p>}
      @if (n.forGhost) {<p>Left for the ghost: {{ n.forGhost }}</p>}
      @if (n.dropped.length) {<p>Go could not use all of the reply: {{ n.dropped.join(' ') }}</p>}
      @for (o of n.offers; track o.action) {<p>Asked for {{ o.action }}: {{ o.why }} <a routerLink="/work/approvals">Approvals</a></p>}
      @if (n.letter) {
        <h3>The letter</h3>
        <p class="text">{{ n.letter }}</p>
        <ul>@for (c of n.claims; track $index) {<li>{{ c.says }} <span class="dim">{{ c.facts.join(' ') }}</span></li>}</ul>
      } @else {<p class="dim">Looked, and sent no letter.</p>}
    </article>
  } @empty {<p class="empty">No visits yet.</p>}
} @else if (page.isLoading()) {<p role="status">Opening the notebook…</p>}
`,
})
export class NotebookPage {
  protected readonly page = read.caretaker();
}

/** What the caretaker knows on every visit. The person can add and put away. */
@Component({
  selector: 'g-caretaker-memory',
  imports: [DatePipe, Err, Info],
  styles: `${prose} ${field}
    :host {display:block;max-width:80ch}
    .item {display:flex;gap:1rem;align-items:start;justify-content:space-between;border-bottom:1px solid var(--line);padding:.6rem 0}
    .item p {margin:0}
    .item:last-child {border:0}
    section {margin-block:1rem}
    form {display:grid;gap:.6rem;margin-top:1.5rem} form button {justify-self:start}
    label {display:grid;gap:.35rem}
  `,
  template: `
<div class="page-title"><h1>Caretaker’s memory</h1><g-info topic="caretaker" /></div>
<p>Read at the start of every visit, whichever model holds the job.</p>
<g-err [error]="page.error()" what="the caretaker’s memory" />
@if (page.hasValue()) {
  <p class="dim">{{ live().length }} of {{ page.value().room }} in use</p>
  @for (s of subjects; track s.id) {
    <section class="section-panel">
      <h2>{{ s.title }}</h2>
      @for (m of about(s.id); track m.id) {
        <div class="item"><div><p class="text">{{ m.body }}</p>
          <span class="dim">{{ m.by === 'you' ? 'You' : m.by }} · {{ m.at | date: 'MMM d, y' }}</span></div>
          <button type="button" [disabled]="locked || busy()" (click)="putAway(m.id)">Put away</button></div>
      } @empty {<p class="empty">{{ s.empty }}</p>}
    </section>
  }
  <form class="section-panel" (submit)="$event.preventDefault(); keep(subject.value, body)">
    <h2>Tell the caretaker something</h2>
    <label>About <select #subject [disabled]="locked || busy()">@for (s of subjects; track s.id) {<option [value]="s.id" [selected]="s.id === 'person'">{{ s.title }}</option>}</select></label>
    <label>What to remember <textarea #body rows="2" maxlength="400" required [disabled]="locked || busy()"></textarea></label>
    <button type="submit" [disabled]="locked || busy()">Remember this</button>
  </form>
  @if (error()) {<p class="err" role="alert">{{ error() }}</p>}
  @if (old().length) {
    <h2>Put away</h2>
    @for (m of old(); track m.id) {<p class="dim">{{ m.body }} · put away {{ m.putAwayAt | date: 'MMM d, y' }} by {{ m.putAwayBy }}</p>}
  }
}`,
})
export class CaretakerMemoryPage {
  protected readonly page = read.caretaker();
  protected readonly locked = inject(READ_ONLY);
  protected readonly busy = signal(false);
  protected readonly error = signal('');
  private readonly writes = inject(Writes);
  protected readonly subjects = [
    { id: 'self', title: 'Itself', empty: 'Nothing yet about how it likes to work.' },
    { id: 'person', title: 'You', empty: 'Nothing yet about you.' },
    { id: 'house', title: 'The house', empty: 'Nothing yet about this computer.' },
    { id: 'ghost', title: 'The ghost', empty: 'Nothing yet about the ghost.' },
  ];
  private readonly all = computed(() => this.page.hasValue() ? this.page.value().memories : []);
  protected readonly live = computed(() => this.all().filter(m => !m.putAwayAt));
  protected readonly old = computed(() => this.all().filter(m => m.putAwayAt));
  protected about(subject: string) { return this.live().filter(m => m.about === subject); }

  protected async keep(about: string, body: HTMLTextAreaElement) {
    if (body.value.trim() && await this.save(this.writes.caretakerMemory({ action: 'keep', about, body: body.value.trim() }))) body.value = '';
  }
  protected putAway(id: number) { return this.save(this.writes.caretakerMemory({ action: 'put_away', id: String(id) })); }
  private async save(write: Observable<unknown>) {
    if (this.locked || this.busy()) return false;
    this.busy.set(true);
    this.error.set('');
    try {
      await firstValueFrom(write);
      this.page.reload();
      return true;
    } catch (e) {
      this.error.set(errorText(e));
      return false;
    } finally {
      this.busy.set(false);
    }
  }
}

/** Who the caretaker is and what the job is, in the words it is given. */
@Component({
  selector: 'g-charter',
  imports: [Err, Info],
  styles: `${prose} :host {display:block;max-width:80ch}`,
  template: `
<div class="page-title"><h1>Caretaker’s charter</h1><g-info topic="caretaker" /></div>
<p>Read at the start of every visit. To change it, edit <code>caretaker.md</code> in Ghost’s state folder.</p>
<g-err [error]="page.error()" what="the charter" />
@if (page.hasValue()) {<div class="section-panel text">{{ page.value().charter }}</div>}`,
})
export class CharterPage {
  protected readonly page = read.caretaker();
}

/** Hiring, the yearly limit, and what the job covers now. */
@Component({
  selector: 'g-job',
  imports: [Err, Info, RouterLink, Who],
  styles: `${field}
    form {display:flex;gap:.8rem;align-items:end;flex-wrap:wrap;margin-block:1rem}
    label {display:grid;gap:.35rem} input {width:7rem}
    section p {max-width:80ch}
  `,
  template: `
<div class="page-title"><h1>The job</h1><g-info topic="caretaker" /></div>
<g-err [error]="page.error()" what="the caretaker" />
@if (page.hasValue()) {
  @let v = page.value();
  <section class="section-panel">
    <p><b>{{ !v.hired ? 'Nobody holds the job' : v.ready ? 'On duty' : 'Hired, waiting for a key' }}</b> · {{ v.model }}</p>
    <p>Hosted calls have cost USD {{ v.spent.toFixed(4) }} of USD {{ v.yearly.toFixed(2) }} in the last year. Go refuses a call that could pass the limit.</p>
    <p>A caretaker is told everything Ghost has recorded: its diary, your letters, readings, app and network names, and browsing hosts if that sensor is on. It goes to OpenRouter and OpenAI. Go removes keys and passwords it can recognize. It can't recognize them all.</p>
    @if (v.available) {
      @if (!v.ready) {<p>Save an OpenRouter key in <a routerLink="/settings">Settings</a>. {{ v.hired ? 'The first visit is the next wake-up after that.' : 'You can hire before or after.' }}</p>}
      <form (submit)="$event.preventDefault(); save(true, yearly.value)">
        <label>USD per year <input #yearly type="number" min="0" max="100" step="0.5" [value]="v.yearly" [disabled]="locked || busy()" /></label>
        <button type="submit" [disabled]="locked || busy()">{{ v.hired ? 'Change the limit' : 'Hire' }}</button>
        @if (v.hired) {<button type="button" [disabled]="locked || busy()" (click)="save(false, yearly.value)">Dismiss</button>}
      </form>
    }
    @if (error()) {<p class="err" role="alert">{{ error() }}</p>}
  </section>
}
<h2>Who does what now</h2>
<g-who />`,
})
export class JobPage {
  protected readonly page = read.caretaker();
  protected readonly locked = inject(READ_ONLY);
  protected readonly busy = signal(false);
  protected readonly error = signal('');
  private readonly writes = inject(Writes);
  private readonly who = viewChild(Who);

  protected async save(hired: boolean, yearly: string) {
    if (this.locked || this.busy()) return;
    this.busy.set(true);
    this.error.set('');
    try {
      await firstValueFrom(this.writes.caretaker({ hired: hired ? 'yes' : 'no', yearly }));
    } catch (e) {
      this.error.set(errorText(e));
    } finally {
      this.busy.set(false);
      this.page.reload();
      this.who()?.reload();
    }
  }
}
