import { Routes } from '@angular/router';
import { ClassicFallback } from './classic';
import { OverviewPage } from './pages/overview';

// Route names match the classic pages', so a link written for one works in
// the other. Pages not ported yet fall through to ClassicFallback (S16).
export const routes: Routes = [
  { path: '', component: OverviewPage, title: 'ghost - overview' },
  { path: '**', component: ClassicFallback },
];
