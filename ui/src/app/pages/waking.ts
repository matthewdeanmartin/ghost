import { Component, input } from '@angular/core';
import { RouterLink } from '@angular/router';
import { read } from '../api/api';
import { Err, Legend, Raw } from '../shared/parts';
import { GoMapPipe, ShortTimePipe } from '../shared/pipes';

@Component({
  selector: 'g-waking',
  imports: [RouterLink, Err, Legend, Raw, GoMapPipe, ShortTimePipe],
  template: `
<g-err [error]="r.error()" what="this waking" />
@if (r.hasValue()) {
  @let w = r.value();
  <h1>waking {{ w.id }} · {{ w.sensor }}</h1>
  <p class="note">run <code>{{ w.runId }}</code> · model <code>{{ w.model }}</code>
    @if (w.configured && w.configured !== w.model) {<span class="tag sev-warn">config expected {{ w.configured }}</span>}
    · voice <code>{{ w.voice || 'unrecorded' }}</code> · {{ w.started | shortTime }} · {{ w.attempts }} attempt(s)</p>

  <h2>map</h2>
  <div class="mapwrap" [innerHTML]="w.mapSvg | goMap"></div>
  <g-legend />
  <p class="note">Part of <a [routerLink]="['/run', w.runId]">run {{ w.runId }}</a>: the whole run's map is there.</p>

  <h2>what the bot was told</h2>
  <p class="note">This is the prompt <b>as sent</b>: {{ w.promptKb.toFixed(1) }} KB, already scrubbed and
    already summarised. It is stored rather than the upstream sensor output, because what matters
    is what the bot was given, not what a tool returned. Shown in full: a truncated prompt cannot
    answer "what did it know?", which is the only question this page exists to answer.</p>
  <div class="md"><g-raw [text]="w.prompt" /><div [innerHTML]="w.promptHtml"></div></div>

  <h2>what the bot said</h2>
  <p class="note">Every attempt, <b>including the refused ones</b>, verbatim and before validation.
    A cleaned-up transcript cannot show why something was refused.</p>
  @for (u of w.utterances; track u.attempt) {
    <div class="utt" [class.ok]="u.accepted" [class.bad]="!u.accepted">
      <div class="utt-h">attempt {{ u.attempt }} · t={{ u.temp.toFixed(2) }} · {{ u.label }}
        <span class="dim">· {{ u.promptTok }} tok in · {{ u.outTok }} tok out
          @if (u.genTokS) { · {{ u.genTokS.toFixed(1) }} tok/s}</span></div>
      <div class="md" style="padding:6px 10px">
        @if (u.raw) {<g-raw [text]="u.raw" /><div [innerHTML]="u.rawHtml"></div>}
        @else {<span class="dim">(nothing returned)</span>}
      </div>
    </div>
  }

  @if (w.grammar) {
    <h2>the grammar in force</h2>
    <p class="note">The grammar is half of what constrains the answer, so a transcript without it
      cannot explain why the answer looks as it does.</p>
    <g-raw [text]="w.grammar" summary="show the grammar" note="GBNF, as sent to the model server." [inline]="true" />
  }
}`,
})
export class WakingPage {
  id = input.required<string>();
  protected r = read.waking(() => this.id());
}
