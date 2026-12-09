import { Component, inject } from '@angular/core';
import { Router } from '@angular/router';

/**
 * Strangler fallback (S16): any route the Angular UI doesn't have yet goes to
 * the classic page of the same name, so links (including those inside the
 * Go-drawn conversation maps) keep working while pages move over one by one.
 * /classic/ is served by Go and never reaches this app, so it cannot loop.
 */
@Component({
  selector: 'g-classic',
  template: `<p class="sub">Not in the new UI yet: opening the classic page…</p>`,
})
export class ClassicFallback {
  constructor() {
    const url = inject(Router).url;
    location.replace('/classic' + (url === '/' ? '/' : url));
  }
}
