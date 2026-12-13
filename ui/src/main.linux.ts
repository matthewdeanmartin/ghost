import { bootstrapApplication } from '@angular/platform-browser';
import { observationConfig } from './app/linux/app.config';
import { LinuxCanary } from './app/linux-canary';

bootstrapApplication(LinuxCanary, observationConfig)
  .catch((err) => console.error(err));
