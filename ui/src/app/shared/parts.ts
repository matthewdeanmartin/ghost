import { Component, input } from '@angular/core';
import { RouterLink } from '@angular/router';
import { errorText } from '../api/api';

/**
 * The raw-text diagnostic popup: a <details> that opens as an overlay, CSS
 * only. The text is bound as text, never
 * as HTML.
 */
@Component({
  selector: 'g-raw',
  template: `<details class="raw" [style.float]="inline() ? 'none' : null"><summary>{{ summary() }}</summary>
    <div class="rawbox"><p class="rawnote">{{ note() }}</p><pre>{{ text() }}</pre></div></details>`,
})
export class Raw {
  text = input.required<string>();
  summary = input('raw text');
  note = input('Exactly as stored, before any rendering. This is the diagnostic view.');
  inline = input(false);
}

/** Who drew each box of a conversation map. */
@Component({
  selector: 'g-legend',
  template: `<p class="legend">who wrote each box:
    <i class="map-go"></i>Go
    <i class="map-ok"></i>the model, accepted
    <i class="map-bad"></i>the model, refused
    <i class="map-void"></i>nothing returned
    <i class="map-out"></i>what came of it.
    Labels are Go's; no model text is drawn here.</p>`,
})
export class Legend {}

/** A failed read, in the server's own words. */
@Component({
  selector: 'g-err',
  template: `@if (error()) {<div class="err">Could not read {{ what() }}: {{ text() }}</div>}`,
})
export class Err {
  error = input<unknown>();
  what = input('this page');
  protected text = () => errorText(this.error());
}

/** "Written by": the model (with temperature and try) or Go. */
@Component({
  selector: 'g-by',
  imports: [RouterLink],
  template: `@if (model()) {<span class="by"><span class="llm">model</span>
      @if (wakingId()) {<a [routerLink]="['/work/wakings', wakingId()]">{{ model() }}</a>} @else {{{ model() }}}
      <br>t={{ temp().toFixed(2) }}@if (attempt() > 1) {, try {{ attempt() }}}@if (voice()) { · {{ voice() }}}
      <br><span class="go">go</span> severity</span>
    } @else if (rule()) {<span class="by"><span class="go">go</span> rule<br><span class="mono">{{ rule() }}</span></span>
    } @else {<span class="go">go</span>}`,
})
export class By {
  model = input('');
  wakingId = input(0);
  temp = input(0);
  attempt = input(1);
  voice = input('');
  /** The expert rule that concluded it, when no model wrote it (S18). */
  rule = input('');
}

/** Whether an action worked, as the next wake-up found (S42). */
@Component({
  selector: 'g-outcome',
  template: `@switch (outcome()) {
    @case ('worked') {<span class="tag outcome-worked">worked</span>}
    @case ('failed') {<span class="tag sev-warn">did not work</span>}
    @case ('unknown') {<span class="tag void">can't tell</span>}
    @case ('pending') {<span class="tag void">checked at the next wake-up</span>}
  }@if (evidence()) {<span class="dim"> {{ evidence() }}</span>}`,
})
export class Outcome {
  outcome = input('');
  evidence = input('');
}
