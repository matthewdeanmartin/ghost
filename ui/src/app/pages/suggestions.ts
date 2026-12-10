import { READ_ONLY } from '../api/read-only';
import { Component, inject, signal } from '@angular/core';
import { firstValueFrom } from 'rxjs';
import { errorText, read, Writes } from '../api/api';
import { Suggestion } from '../api/types';
import { ShortTimePipe } from '../shared/pipes';
import { Err } from '../shared/parts';

@Component({
  selector: 'g-suggestions',
  imports: [ShortTimePipe, Err],
  template: `
<h1>Suggestions</h1>
@if (readOnly) {<p class="note">Decisions are read-only in this demo.</p>}
<g-err [error]="items.error()" what="the suggestions" />
@if (error()) {<p class="err">{{ error() }}</p>}
@if (items.hasValue()) {
  @for (item of items.value(); track item.kind + item.id) {
    <article>
      <p>{{ item.text }} @if (item.model) {<span class="dim">~ {{ item.model }}</span>}</p>
      <time class="dim">{{ item.suggestedAt | shortTime }}</time>
      @if (item.declined) {<span>Declined, won't be suggested again</span>}
      @else {<button [disabled]="readOnly || busy()" (click)="decline(item)">Not interested</button>}
    </article>
  } @empty {<p class="empty">No suggestions yet. They come at most once a day, when the model is free.</p>}
}`,
})
export class SuggestionsPage {
  protected readOnly = inject(READ_ONLY);
  protected items = read.suggestions();
  protected error = signal('');
  protected busy = signal(false);
  private writes = inject(Writes);

  protected async decline(item: Suggestion) {
    this.busy.set(true);
    this.error.set('');
    try {
      await firstValueFrom(this.writes.decline({ kind: item.kind, ref: item.ref }));
      this.items.reload();
    } catch (error) {
      this.error.set(errorText(error));
    } finally {
      this.busy.set(false);
    }
  }
}
