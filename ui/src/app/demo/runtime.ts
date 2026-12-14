import { HashLocationStrategy, LocationStrategy } from '@angular/common';
import { READ_ONLY } from '../api/read-only';
import { Capabilities } from '../capabilities';
import { demoApi } from './transport';

export const interceptors = [demoApi];
export const runtimeProviders = [
  { provide: Capabilities, useFactory: () => {
    const site = new Capabilities();
    const ids = ['writes','model','chat','mail','automation','files','desktop','downloads','books',
      'calibre_web','garden','backups','picker','switch_model','tasks','hardware','docker','immich'];
    site.configure(ids.map(id => ({id, enabled:true, unavailable:''})));
    return site;
  }},
  { provide: LocationStrategy, useClass: HashLocationStrategy },
  { provide: READ_ONLY, useValue: true },
];
