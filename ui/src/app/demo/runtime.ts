import { HashLocationStrategy, LocationStrategy } from '@angular/common';
import { READ_ONLY } from '../api/read-only';
import { demoApi } from './transport';

export const interceptors = [demoApi];
export const runtimeProviders = [
  { provide: LocationStrategy, useClass: HashLocationStrategy },
  { provide: READ_ONLY, useValue: true },
];
