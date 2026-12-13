import { ApplicationConfig } from '@angular/core';
import { provideHttpClient, withFetch } from '@angular/common/http';

export const observationConfig: ApplicationConfig = {
  providers: [provideHttpClient(withFetch())],
};
