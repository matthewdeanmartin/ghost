import { Routes } from '@angular/router';
import { ClassicFallback } from './classic';
import { ApprovalsPage } from './pages/approvals';
import { FindingsPage } from './pages/findings';
import { OverviewPage } from './pages/overview';
import { RunPage } from './pages/run';
import { RunsPage } from './pages/runs';
import { DiaryPage, MailPage, MemoryPage, SelfPage } from './pages/self';
import { SensorsPage } from './pages/sensors';
import { TasksPage } from './pages/tasks';
import { WakingPage } from './pages/waking';
import { WakingsPage } from './pages/wakings';

// Route names match the classic pages', so a link written for one works in
// the other, including those inside the Go-drawn conversation maps.
export const routes: Routes = [
  { path: '', component: OverviewPage, title: 'ghost - overview' },
  { path: 'approvals', component: ApprovalsPage, title: 'ghost - approvals' },
  { path: 'findings', component: FindingsPage, title: 'ghost - findings' },
  { path: 'runs', component: RunsPage, title: 'ghost - runs' },
  { path: 'run/:id', component: RunPage, title: 'ghost - run' },
  { path: 'sensors', component: SensorsPage, title: 'ghost - sensors' },
  { path: 'wakings', component: WakingsPage, title: 'ghost - wakings' },
  { path: 'waking/:id', component: WakingPage, title: 'ghost - waking' },
  { path: 'tasks', component: TasksPage, title: 'ghost - tasks' },
  { path: 'buddha', component: SelfPage, title: 'ghost - self' },
  { path: 'diary', component: DiaryPage, title: 'ghost - diary' },
  { path: 'memory', component: MemoryPage, title: 'ghost - memory' },
  { path: 'mail', component: MailPage, title: 'ghost - mail' },
  // Anything else: the classic page of that name, if there is one (S16).
  { path: '**', component: ClassicFallback },
];
