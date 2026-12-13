import { Component, input } from '@angular/core';
import type { HarnessModel } from '../api/types';
import { ShortTimePipe } from '../shared/pipes';

@Component({
  selector: 'g-llama-runtime',
  imports: [ShortTimePipe],
  templateUrl: './llama-runtime.html',
  styleUrl: './llama-runtime.css',
})
export class LlamaRuntime {
  readonly model = input.required<HarnessModel>();

  protected days(date: string): number | null {
    const days = Math.floor(
      (Date.parse(this.model().runtime.sampled) - Date.parse(date)) / 86400000,
    );
    return days >= 0 ? days : null;
  }

  protected gib(mib: number): string {
    return (mib / 1024).toFixed(1) + ' GiB';
  }

  protected numberOf(build: string): number {
    return Number(build.split('-')[0].slice(1)) || 0;
  }
}
