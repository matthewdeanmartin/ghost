import { InjectionToken } from '@angular/core';

export const READ_ONLY = new InjectionToken<boolean>('Read-only demo', {
  providedIn: 'root',
  factory: () => false,
});
