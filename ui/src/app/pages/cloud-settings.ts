import { Component, inject, output, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { firstValueFrom } from 'rxjs';
import { read, Writes } from '../api/api';
import { READ_ONLY } from '../api/read-only';
import { Err } from '../shared/parts';

@Component({
  selector: 'g-cloud-settings',
  imports: [Err, RouterLink],
  styles: `
    :host {display:block;max-width:720px}
    .row {display:flex;gap:.8rem;align-items:end;flex-wrap:wrap;margin-block:1rem}
    label {display:grid;gap:.35rem;min-width:0}
    fieldset {border:0;margin:0 0 1rem;padding:0} legend {font-weight:650;padding:0;margin-bottom:.3rem}
    .option {display:flex;gap:.7rem;align-items:baseline;padding:.45rem 0}
    .option b {display:block}
    input:not([type=radio]) {color:var(--ink);background:var(--surface);padding:.6rem;border:1px solid var(--line);border-radius:var(--radius);max-width:100%;box-sizing:border-box}
    .row label {flex:1}
    .bill {display:grid;grid-template-columns:repeat(auto-fit,minmax(145px,1fr));gap:1rem}
    strong {display:block;font-size:1.15rem;margin-top:.35rem}
  `,
  template: `
  <g-err [error]="page.error()" what="cloud settings" />
  @if (page.hasValue()) {
    @let v = page.value();
    @let b = v.expenses;
    @if (v.available) {
      <h2>OpenRouter key</h2>
      <section class="section-panel">
        <p>{{v.ready ? 'A key is saved.' : 'No key yet. Without one, everything stays on this computer.'}} <a routerLink="/harness/hosted">The models it can call →</a></p>
        <form class="row" (submit)="$event.preventDefault(); saveKey(token)">
          <label>{{v.ready ? 'Replace key' : 'OpenRouter key'}}
            <input #token type="password" autocomplete="new-password" maxlength="512" required [disabled]="locked || busy()" />
          </label>
          <button type="submit" [disabled]="locked || busy()">Save in Windows Credential Manager</button>
        </form>
      </section>

      @let selected = mode() || v.mode;
      @let provider = choice() || v.provider;
      <h2>What Ghost runs on</h2>
      <section class="section-panel">
        <fieldset [disabled]="locked || busy()">
          <legend class="sr-only">What Ghost runs on</legend>
          <label class="option"><input type="radio" name="home" value="local" [checked]="selected!=='cloud'" (change)="mode.set(v.mode==='cloud' ? 'local' : v.mode)" />
            <span><b>The model on this computer</b>It writes the diary, plays in the garden and answers in Chat. {{v.hired ? 'The caretaker does the work that needs more judgment.' : 'It also makes the judgments, because nobody is hired as caretaker.'}}</span></label>
          <label class="option"><input type="radio" name="home" value="cloud" [checked]="selected==='cloud'" (change)="mode.set('cloud')" />
            <span><b>A model on OpenRouter</b>All of Ghost’s thinking happens there. Its diary, memories, chats and readings leave this computer, and every call costs money.</span></label>
        </fieldset>
        @if (selected!=='cloud') {
          @if (v.hired) {
            <p>Ghost doesn’t ask for second opinions while a caretaker is hired. The caretaker reads every gauge itself.</p>
          } @else {
            <fieldset [disabled]="locked || busy()">
              <legend>When a health reading is hard to judge</legend>
              @for (h of help; track h.id) {
                <label class="option"><input type="radio" name="help" [value]="h.id" [checked]="selected===h.id" (change)="mode.set(h.id)" />
                  <span><b>{{h.label}}</b>{{h.means}}</span></label>
              }
            </fieldset>
          }
        }
        @if (selected==='cloud' || (selected!=='local' && !v.hired)) {
          <fieldset [disabled]="locked || busy()">
            <legend>Which hosted model</legend>
            <label class="option"><input type="radio" name="provider" value="luna" [checked]="provider==='luna'" (change)="choice.set('luna')" /><span><b>GPT-6 Luna</b></span></label>
            <label class="option"><input type="radio" name="provider" value="haiku" [checked]="provider==='haiku'" (change)="choice.set('haiku')" /><span><b>Claude Haiku 5.5</b></span></label>
          </fieldset>
        }
        @if (selected==='cloud') {
          <p>Known secrets are filtered. Other personal information can leave this PC.@if (!v.hired) { {{provider==='luna' ? 'GPT-6.2 Sol' : 'Claude Sonnet 5.5'}} can give a second opinion on one health review a day.} The yearly limit covers all of it.</p>
        }
        <button type="button" [disabled]="locked || busy() || (selected!=='local' && !v.ready)" (click)="savePolicy(selected,provider)">Save</button>
        <span role="status">{{notice()}}</span>
      </section>
    }
    @if (v.mode!=='local' || b.calls>0) {
      <h2>OpenRouter expenses</h2>
      <section class="section-panel">
        <div class="bill">
          <div>This month<strong>USD {{b.month.toFixed(6)}}</strong></div>
          <div>All time<strong>USD {{b.total.toFixed(6)}}</strong></div>
          @if (b.cap) {<div>Last year, of USD {{b.cap.toFixed(2)}}<strong>USD {{b.year.toFixed(6)}}</strong></div>}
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
  readonly saved = output();
  protected help = [
    {id:'local',label:'Decide here',means:'The model on this computer does its best. Nothing is sent.'},
    {id:'local-first',label:'Ask when stuck',means:'It can ask a hosted model once a day, when it wants to or when its own answer was refused. A few predefined health facts are sent.'},
    {id:'hosted-first',label:'Ask first',means:'A hosted model judges one reading a day. The model here takes over if that fails.'},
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
      this.notice.set(action==='key' ? 'Key saved.' : 'Saved. Reload any open Chat page.');
      this.mode.set('');
      this.choice.set('');
      this.page.reload();
      this.saved.emit();
    } catch {
      this.notice.set(action==='key' ? 'Unable to save the key. Check its format.' : 'Unable to save this choice.');
    } finally {this.busy.set(false);}
  }
}
