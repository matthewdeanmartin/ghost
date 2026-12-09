import { Component } from '@angular/core';
import { RouterLink } from '@angular/router';

/** Any path the site has no page for. */
@Component({
  selector: 'g-notfound',
  imports: [RouterLink],
  template: `<h1>no such page</h1>
<p class="note">There is nothing at this address. The old server-rendered pages under
  <code>/classic/</code> were retired in S16; every page is in the nav above.
  <a routerLink="/">Back to the overview.</a></p>`,
})
export class NotFound {}
