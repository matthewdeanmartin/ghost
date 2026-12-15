import { Component, inject, signal } from '@angular/core';
import { firstValueFrom } from 'rxjs';
import { read, Writes } from '../api/api';
import { READ_ONLY } from '../api/read-only';
import { Err } from '../shared/parts';

@Component({
  selector: 'g-cloud-settings',
  imports: [Err],
  styles: `
    :host {display:block;max-width:720px}
    .row {display:flex;gap:.8rem;align-items:end;flex-wrap:wrap;margin-block:1rem}
    label {display:grid;gap:.35rem;min-width:0}
    input,select {color:var(--ink);background:var(--surface);padding:.6rem;border:1px solid var(--line);border-radius:var(--radius);max-width:100%;box-sizing:border-box}
    label:first-child {flex:1}
    .bill {display:grid;grid-template-columns:repeat(auto-fit,minmax(145px,1fr));gap:1rem}
    strong {display:block;font-size:1.15rem;margin-top:.35rem}
  `,
  template: `
  <g-err [error]="page.error()" what="cloud settings" />
  @if (page.hasValue()) {
    @let v = page.value();
    @let b = v.expenses;
    @if (v.available) {
      <h2>Inference</h2>
      <section class="section-panel">
        <b>OpenRouter · {{v.ready ? 'Key saved' : 'No key yet'}}</b>
        <form class="row" (submit)="$event.preventDefault(); saveKey(token)">
          <label>{{v.ready ? 'Replace key' : 'OpenRouter key'}}
            <input #token type="password" autocomplete="new-password" maxlength="512" required [disabled]="locked || busy()" />
          </label>
          <button type="submit" [disabled]="locked || busy()">Save in Windows Credential Manager</button>
        </form>
        <div class="row">
          <label>Routing
            <select #route [disabled]="locked || busy()" (change)="mode.set(route.value)">
              @for (m of modes; track m.id) {<option [value]="m.id" [selected]="m.id === (mode() || v.mode)">{{m.label}}</option>}
            </select>
          </label>
          <label>Provider
            <select #provider [disabled]="locked || busy() || (mode() || v.mode)==='local'" (change)="choice.set(provider.value)">
              <option value="luna" [selected]="(choice() || v.provider)==='luna'">GPT-6 Luna</option>
              <option value="haiku" [selected]="(choice() || v.provider)==='haiku'">Claude Haiku 5.5</option>
            </select>
          </label>
        </div>
        @let selected = mode() || v.mode;
        @if (selected==='cloud') {
          <p>Ghost sends text work including diary, memory, chat and sensor context to OpenRouter. Known secrets are filtered. Other personal information can leave this PC.</p>
          <p>Every call can incur charges. Eligible health reviews can consult {{(choice() || v.provider)==='luna' ? 'GPT-6.2 Sol' : 'Claude Sonnet 5.5'}} once a day. Set a spending limit on your provider key.</p>
        } @else if (selected!=='local') {
          <p>Only predefined health observations leave this PC, once a day at most. {{selected==='local-first' ? 'Ghost asks on request or after a failed review.' : 'The provider reviews first. The local model handles unavailable or inconclusive results.'}}</p>
        }
        <button type="button" [disabled]="locked || busy() || (selected!=='local' && !v.ready)" (click)="savePolicy(selected,choice() || v.provider)">Apply routing</button>
        <span role="status">{{notice()}}</span>
      </section>
    }
    @if (v.mode!=='local' || b.calls>0) {
      <h2>OpenRouter expenses</h2>
      <section class="section-panel">
        <div class="bill">
          <div>This month<strong>USD {{b.month.toFixed(6)}}</strong></div>
          <div>All time<strong>USD {{b.total.toFixed(6)}}</strong></div>
          <div>Attempts<strong>{{b.calls}}</strong></div>
        </div>
        <p>{{b.help}} assistance attempts · {{b.input}} input and {{b.output}} output tokens for whole-Ghost calls</p>
        <p>Estimates for this installation. Check OpenRouter for final charges. @if (b.unknown) { {{b.unknown}} attempts have no reported price. }</p>
        <button type="button" [disabled]="busy()" (click)="page.reload()">Refresh expenses</button>
      </section>
    }
  }`,
})
export class CloudSettings {
  protected page = read.cloud();
  protected locked = inject(READ_ONLY);
  private writes = inject(Writes);
  protected modes = [
    {id:'local',label:'Local only'}, {id:'local-first',label:'Local with paid assistance'},
    {id:'hosted-first',label:'Hosted health reviews first'}, {id:'cloud',label:'Whole Ghost cloud'},
  ];
  protected mode = signal('');
  protected choice = signal('');
  protected busy = signal(false);
  protected notice = signal('');
  protected saveKey(input: HTMLInputElement) {
    const key = input.value.trim();
    input.value = '';
    return this.save('key',key,'','');
  }
  protected savePolicy(mode:string,provider:string) {
    return this.save('policy','',mode,provider);
  }
  private async save(action:string,key:string,mode:string,provider:string) {
    if (this.locked || this.busy()) return;
    this.busy.set(true);
    this.notice.set('');
    try {
      await firstValueFrom(this.writes.saveCloud({action,key,mode,provider}));
      this.notice.set(action==='key' ? 'Key saved.' : 'Routing saved. Reload any open Chat page.');
      this.page.reload();
    } catch {
      this.notice.set(action==='key' ? 'Unable to save the key. Check its format.' : 'Unable to change routing.');
    } finally {this.busy.set(false);}
  }
}
