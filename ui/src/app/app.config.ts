import { ApplicationConfig, inject, provideAppInitializer, provideBrowserGlobalErrorListeners } from '@angular/core';
import { provideHttpClient, withFetch, withInterceptors } from '@angular/common/http';
import { interceptors, runtimeProviders } from './runtime';
import { Router, provideRouter, withComponentInputBinding } from '@angular/router';
import { routes, routesFor } from './app.routes';
import { firstValueFrom } from 'rxjs';
import { capabilities } from './api/api';
import { READ_ONLY } from './api/read-only';
import { Capabilities } from './capabilities';

export const appConfig: ApplicationConfig = {
  providers: [
    provideBrowserGlobalErrorListeners(),
    provideHttpClient(withFetch(), withInterceptors(interceptors)),
    provideRouter(routes, withComponentInputBinding()),
    ...runtimeProviders,
    provideAppInitializer(async () => {
      if (inject(READ_ONLY)) return; // the static demo has no local server
      const site = inject(Capabilities);
      const router = inject(Router);
      try {
        site.configure(await firstValueFrom(capabilities()));
      } catch {
        site.configure([]);
        site.failed = true;
      }
      router.resetConfig(routesFor(site));
    }),
  ],
};
