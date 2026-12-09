import { Component, input } from '@angular/core';
import { RouterLink } from '@angular/router';

/**
 * The raw-text diagnostic popup: a <details> that opens as an overlay, CSS
 * only, exactly as on the classic pages. The text is bound as text, never
 * as HTML.
 */
@Component({
  selector: 'g-raw',
  template: `<details class="raw"><summary>raw</summary>
    <div class="rawbox">
      @if (note()) {<p class="rawnote">{{ note() }}</p>}
      <pre>{{ text() }}</pre>
    </div></details>`,
})
export class Raw {
  text = input.required<string>();
  note = input('');
}

/** "Written by": the model (with temperature and try) or Go. */
@Component({
  selector: 'g-by',
  imports: [RouterLink],
  template: `@if (model()) {<span class="by"><span class="llm">model</span>
      @if (wakingId()) {<a [routerLink]="['/waking', wakingId()]">{{ model() }}</a>} @else {{{ model() }}}
      <br>t={{ temp().toFixed(2) }}@if (attempt() > 1) {, try {{ attempt() }}}@if (voice()) { · {{ voice() }}}
      <br><span class="go">go</span> severity</span>
    } @else {<span class="go">go</span>}`,
})
export class By {
  model = input('');
  wakingId = input(0);
  temp = input(0);
  attempt = input(1);
  voice = input('');
}
