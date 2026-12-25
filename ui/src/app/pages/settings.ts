import { Capabilities } from '../capabilities';
import { Component, inject, signal, viewChild } from '@angular/core';
import { firstValueFrom } from 'rxjs';
import { errorText, read, Writes } from '../api/api';
import { READ_ONLY } from '../api/read-only';
import { Flag } from '../api/types';
import { CloudSettings } from './cloud-settings';
import { Err } from '../shared/parts';
import { Who } from '../shared/who';

@Component({
  selector: 'g-settings',
  imports: [Err, CloudSettings, Who],
  styles: `
    .features { max-width: 720px; }
    .feature { display: flex; align-items: center; justify-content: space-between; gap: 16px;
      padding-block: 14px; border-bottom: 1px solid var(--line); }
    .feature h2, .feature p { margin: 0; }
    .feature p { margin-top: 4px; }
    .feature button { min-width: 60px; }
  `,
  template: `
<h1>Settings</h1>
<g-err [error]="flags.error()" what="feature settings" />
@if (error()) {<p class="err" role="alert">{{ error() }}</p>}
@if (flags.hasValue()) {
  <div class="features">
    @for (flag of flags.value(); track flag.id) {
      @if (features[flag.id]; as feature) {
        <section class="feature">
          <div>
            <h2 [id]="flag.id + '-name'">{{ feature.name }}</h2>
            <p class="dim" [id]="flag.id + '-description'">{{ feature.description }}</p>
            @if (flag.unavailable) {<p class="note">{{ flag.unavailable }}</p>}
          </div>
          <button type="button" role="switch" [attr.aria-checked]="flag.enabled"
            [attr.aria-labelledby]="flag.id + '-name'" [attr.aria-describedby]="flag.id + '-description'"
            [disabled]="readOnly || !!flag.unavailable" [attr.aria-disabled]="busy() || flags.isLoading() ? 'true' : null"
            (click)="toggle(flag)">{{ flag.enabled ? 'On' : 'Off' }}</button>
        </section>
      }
    }
  </div>
  @if (site.providers.length) {
    <h2>Available services</h2>
    <p>{{ site.providers.join(' · ').replaceAll('_', ' ') }}</p>
  }
} @else if (flags.isLoading()) {
  <p role="status">Loading feature settings…</p>
}
@if (site.has('model')) {
  <g-cloud-settings (saved)="who()?.reload()" />
  <h2>Who does what now</h2>
  <g-who />
}
`,
})
export class SettingsPage {
  protected readonly readOnly = inject(READ_ONLY);
  protected readonly flags = read.settings();
  protected readonly busy = signal(false);
  protected readonly who = viewChild(Who);
  protected readonly error = signal('');
  private readonly writes = inject(Writes);

  protected readonly site = inject(Capabilities);
  protected readonly features: Record<string, { name: string; description: string }> = {
    desktop: { name: 'Desktop curation', description: 'Review loose Desktop files and file groups you approve.' },
    downloads: { name: 'Downloads curation', description: 'Review loose downloads and file groups you approve.' },
    hosted_sorting: { name: 'Hosted sorting', description: 'The caretaker files Downloads and the Desktop, because the model on this computer isn’t up to it. It sends file names, dates, sizes and short excerpts to OpenRouter and OpenAI. Pictures are never sent.' },
    photos: { name: 'Photo curation', description: this.site.has('immich')
      ? 'Caption and organize Pictures, and publish Ghost’s tags to Immich. New photos and videos still import when this is off.'
      : 'Caption and organize Pictures.' },
  };

  protected async toggle(flag: Flag) {
    if (this.readOnly || flag.unavailable || this.busy() || this.flags.isLoading()) return;
    this.busy.set(true);
    this.error.set('');
    try {
      await firstValueFrom(this.writes.setFeature({ id: flag.id, state: flag.enabled ? 'off' : 'on' }));
      this.flags.reload();
      this.who()?.reload();
    } catch (error) {
      this.error.set(errorText(error));
    } finally {
      this.busy.set(false);
    }
  }
}
