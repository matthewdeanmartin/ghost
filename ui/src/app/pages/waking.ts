import { Capabilities } from '../capabilities';
import { Component, inject, input } from '@angular/core';
import { RouterLink } from '@angular/router';
import { read } from '../api/api';
import { AttemptRubric, attemptRubric } from '../shared/attempt-rubric';
import { Err, Raw } from '../shared/parts';
import { ShortTimePipe } from '../shared/pipes';

/** What each kind of prompt part is, in the strip's own words. */
const KIND: Record<string, string> = {
  system: 'system',
  self: 'self',
  memory: 'memory',
  record: 'record',
  task: 'task',
  tools: 'tools',
};

/**
 * One waking: one conversation. At the top, its map: what the bot was told,
 * part by part, sized by bytes; then each attempt; then what came of it.
 * Every block jumps to its text below. The parts that repeat every waking
 * (the system prompt and the charter) start folded.
 */
@Component({
  selector: 'g-waking',
  imports: [RouterLink, AttemptRubric, Err, Raw, ShortTimePipe],
  template: `
<g-err [error]="r.error()" what="this waking" />
@if (r.hasValue()) {
  @let w = r.value();
  <h1>waking {{ w.id }} · {{ w.sensor }}</h1>
  <p class="note">run <a [routerLink]="['/work/runs', w.runId]"><code>{{ w.runId }}</code></a> · model <code>{{ w.model }}</code>
    @if (w.configured && w.configured !== w.model) {<span class="tag sev-warn">config expected {{ w.configured }}</span>}
    @if (site.has('chat')) { · <a routerLink="/chat" [queryParams]="{thread:'waking.' + w.id}">Continue in Chat</a>}
    · voice <code>{{ w.voice || 'unrecorded' }}</code> · {{ w.started | shortTime }} · {{ w.attempts }} attempt(s)</p>

  @if (w.zombie) {
    <div class="zombie"><b>Zombie.</b> This worker saw the evidence for this task. Ghost’s personal history belongs to its continuing conversations.</div>
  }

  <div class="convo" role="navigation" aria-label="conversation map">
    <div class="convo-row">
      <span class="convo-l">told {{ w.promptKb.toFixed(1) }} KB</span>
      <div class="convo-told">
        @for (p of w.parts; track $index) {
          <button type="button" class="seg k-{{ p.kind }}" [style.flex-grow]="p.bytes"
            [title]="p.title + ' · ' + kb(p.bytes)" (click)="jump('part-' + $index)">
            <span class="seg-k">{{ kind(p.kind) }}</span>
            <span class="seg-t">{{ p.title }}</span>
            <span class="seg-n">{{ kb(p.bytes) }}</span>
          </button>
        }
      </div>
    </div>
    <div class="convo-row">
      <span class="convo-l">said</span>
      <div class="convo-said">
        @for (u of w.utterances; track u.attempt) {
          <button type="button" class="seg" [class.ok]="u.accepted" [class.bad]="!u.accepted && u.reason !== 'void'"
            [class.void]="u.reason === 'void'" [attr.title]="rubric(u.reason, w.sensor, w.voice)"
            (click)="jump('att-' + u.attempt)">
            <span class="seg-k">attempt {{ u.attempt }}</span>
            <span class="seg-t">{{ u.accepted ? 'accepted' : u.reason === 'void' ? 'nothing returned' : 'rejected: ' + u.reason }}</span>
            <span class="seg-n">{{ u.outTok }} tok</span>
          </button>
          <span class="arrow">→</span>
        }
        <button type="button" class="seg out" (click)="jump('outcome')">
          <span class="seg-k">what came of it</span>
          <span class="seg-t">{{ w.outcome.join(' · ') }}</span>
        </button>
      </div>
    </div>
  </div>
  <p class="legend">
    <i class="k-system"></i>system prompt
    <i class="k-self"></i>self: the charter
    <i class="k-memory"></i>memory: its diary
    <i class="k-record"></i>the record
    <i class="k-task"></i>the task
    <i class="k-tools"></i>tools it may pick.
    Widths are bytes. Labels are Go's; no model text is drawn here.</p>

  <h2>what the bot was told</h2>
  <p class="note">The prompt <b>as sent</b>, already scrubbed and summarised, split into the parts
    Go built it from. The system prompt and the charter are the same waking after waking, so they
    start folded. Nothing is cut: open a part to read all of it.
    <g-raw [text]="w.prompt" summary="the whole prompt, raw" [inline]="true" /></p>
  <!-- Tracked by object, so each waking starts from its own defaults. Open
       state is the browser's: [open] only sets where a part starts. -->
  @for (p of w.parts; track p) {
    <details class="part k-{{ p.kind }}" [id]="'part-' + $index" [open]="!p.stable">
      <summary><span class="seg-k">{{ kind(p.kind) }}</span> {{ p.title }}
        <span class="dim">· {{ kb(p.bytes) }}@if (p.stable) { · the same every waking}</span></summary>
      <div class="md part-body"><g-raw [text]="p.text" /><div [innerHTML]="p.html"></div></div>
    </details>
  }

  <h2>what the bot said</h2>
  <p class="note">Each attempt shows the original reply and the harness’s validation result.</p>
  @for (u of w.utterances; track u.attempt) {
    <div class="utt" [id]="'att-' + u.attempt" [class.ok]="u.accepted" [class.bad]="!u.accepted">
      <div class="utt-h">attempt {{ u.attempt }} · t={{ u.temp.toFixed(2) }} ·
        @if (u.accepted) {{{ u.label }}} @else {
          <g-attempt-rubric [reason]="u.reason" [label]="u.label" [task]="w.sensor" [voice]="w.voice" />
        }
        <span class="dim">· {{ u.promptTok }} tok in · {{ u.outTok }} tok out
          @if (u.genTokS) { · {{ u.genTokS.toFixed(1) }} tok/s}
          @if (u.cacheTok) { · {{ u.cacheTok }} from cache, {{ u.freshTok }} read fresh}</span></div>
      <div class="md" style="padding:6px 10px">
        @if (u.raw) {<g-raw [text]="u.raw" /><div [innerHTML]="u.rawHtml"></div>}
        @else {<span class="dim">(nothing returned)</span>}
      </div>
    </div>
  }

  <h2 id="outcome">what came of it</h2>
  @for (line of w.outcome; track $index) {<p>{{ line }}</p>}
  @if (site.has('books') && w.readingLetterId) {<p><a routerLink="/books" [queryParams]="{letter:w.readingLetterId}">Read this letter</a></p>}
  <p class="note">The whole run, every conversation in it, is on
    <a [routerLink]="['/work/runs', w.runId]">run {{ w.runId }}</a>.</p>

  @if (w.grammar) {
    <h2>the grammar in force</h2>
    <p class="note">The grammar is half of what constrains the answer, so a transcript without it
      cannot explain why the answer looks as it does.</p>
    <g-raw [text]="w.grammar" summary="show the grammar" note="GBNF, as sent to the model server." [inline]="true" />
  }
}`,
})
export class WakingPage {
  protected site = inject(Capabilities);
  id = input.required<string>();
  protected r = read.waking(() => this.id());

  protected kind = (k: string) => KIND[k] ?? k;
  protected rubric = attemptRubric;
  protected kb = (b: number) => (b < 1024 ? `${b} B` : `${(b / 1024).toFixed(1)} KB`);

  /** Open the part if it is folded, and scroll to it. */
  protected jump(target: string) {
    const el = document.getElementById(target);
    if (el instanceof HTMLDetailsElement) el.open = true;
    el?.scrollIntoView({ block: 'start' });
  }
}
