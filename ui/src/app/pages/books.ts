import { Component, computed, inject } from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { read } from '../api/api';
import { READ_ONLY } from '../api/read-only';
import { Err } from '../shared/parts';
import { ShortTimePipe } from '../shared/pipes';

@Component({
  selector: 'g-books',
  imports: [Err, RouterLink, ShortTimePipe],
  styles: [`
    .library-head {display:flex; align-items:baseline; gap:1rem; flex-wrap:wrap}
    .library-head h2 {margin-right:auto}
    .paths {display:grid; grid-template-columns:auto minmax(0,1fr); gap:.6rem 1rem}
    .paths dt {font-weight:600}
    .paths dd {margin:0; overflow-wrap:anywhere}
    .letter {white-space:pre-wrap; overflow-wrap:anywhere}
    @media(max-width:600px) {.paths {grid-template-columns:1fr; gap:.3rem} .paths dd {margin-bottom:.5rem}}
  `],
  template: `
<h1>Books</h1>
<g-err [error]="r.error()" what="the book library" />
@if (r.hasValue()) {
  @let p = r.value();
  <section class="section-panel">
    <div class="library-head"><h2>Calibre library</h2>
      @if (!demo && p.library) {<a href="http://127.0.0.1:8083/">Open Calibre-Web</a>}
    </div>
    @switch (p.libraryStatus) {
      @case ('ready') {<p><strong>{{ p.count }} {{ p.count === 1 ? 'book' : 'books' }}</strong> in the catalogue.</p>}
      @case ('missing') {<p class="warn">Ghost couldn’t find metadata.db in the configured folder.</p>}
      @case ('unreadable') {<p class="warn">Ghost couldn’t read the Calibre catalogue.</p>}
      @default {<p>Set <code>books.library</code> to the full Windows path of your Calibre library.</p>}
    }
    @if (p.library) {
      <dl class="paths">
        <dt>Windows library folder</dt><dd><code>{{ p.library }}</code></dd>
        <dt>Calibre-Web database location</dt><dd><code>/books</code></dd>
        <dt>Database file on Windows</dt><dd><code>{{ p.database }}</code></dd>
      </dl>
      <p>In the Calibre desktop wizard, choose the Windows library folder above. The Ghost Docker setup mounts that folder as <code>/books</code> inside Calibre-Web.</p>
      @if (p.libraryStatus === 'ready') {<p>Calibre-Web can use this existing database. Installing Calibre desktop is optional.</p>}
    }
  </section>
  <section class="section-panel">
    <h2>Reading recommendations</h2>
    @if (p.enabled) {<p>Ghost reviews free books in <strong>{{ p.genre }}</strong> weekly and sends a letter when it finds a pick.</p>}
    @else {<p>Weekly reading recommendations are turned off.</p>}
    @if (p.letterAt) {
      <h3>{{ letter() ? 'Reading letter from this run' : 'Latest reading letter' }}</h3>
      <p><a [routerLink]="['/work/runs',p.letterRun]">{{ p.letterAt | shortTime }} · Source run</a></p>
      @if (p.letterText) {
        <div class="letter">@for (part of letterParts(); track $index) {@if (part.link) {<a [href]="part.text">{{ part.text }}</a>} @else {<span>{{ part.text }}</span>}}</div>
      } @else {<p>The letter was delivered, but its text is unavailable.</p>}
    } @else {<p class="empty">Ghost hasn’t sent a reading letter yet.</p>}
  </section>
}`,
})
export class BooksPage {
  private params = toSignal(inject(ActivatedRoute).queryParamMap);
  protected letter = computed(() => this.params()?.get('letter') ?? '');
  protected r = read.books(this.letter);
  protected demo = inject(READ_ONLY);
  protected letterParts = computed(() => (this.r.hasValue() ? this.r.value().letterText : '')
    .split(/(https:\/\/(?:www\.gutenberg\.org|standardebooks\.org)\/ebooks\/[^\s<>"']+)/g)
    .map((text, i) => ({text, link: i % 2 === 1})));
}
