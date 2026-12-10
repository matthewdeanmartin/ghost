import { Routes } from '@angular/router';
import { NotFound } from './notfound';
import { ApprovalsPage } from './pages/approvals';
import { FindingsPage } from './pages/findings';
import { OverviewPage } from './pages/overview';
import { RunPage } from './pages/run';
import { RunsPage } from './pages/runs';
import { DiaryPage, MailPage, MemoryPage, SelfPage } from './pages/self';
import { SuggestionsPage } from './pages/suggestions';
import { SensorsPage } from './pages/sensors';
import { TasksPage } from './pages/tasks';
import { WakingPage } from './pages/waking';
import { WakingsPage } from './pages/wakings';

// The Go-drawn run map links to /waking/:id, so that route name is a contract
// with convmap.go.
export const routes: Routes = [
  { path: '', component: OverviewPage, title: 'ghost - overview' },
  { path: 'approvals', component: ApprovalsPage, title: 'ghost - approvals' },
  { path: 'findings', component: FindingsPage, title: 'ghost - findings' },
  { path: 'runs', component: RunsPage, title: 'ghost - runs' },
  { path: 'run/:id', component: RunPage, title: 'ghost - run' },
  { path: 'suggestions', component: SuggestionsPage, title: 'ghost - suggestions' },
  { path: 'sensors', component: SensorsPage, title: 'ghost - sensors' },
  { path: 'wakings', component: WakingsPage, title: 'ghost - wakings' },
  { path: 'waking/:id', component: WakingPage, title: 'ghost - waking' },
  { path: 'tasks', component: TasksPage, title: 'ghost - tasks' },
  { path: 'buddha', component: SelfPage, title: 'ghost - self' },
  { path: 'diary', component: DiaryPage, title: 'ghost - diary' },
  { path: 'memory', component: MemoryPage, title: 'ghost - memory' },
  { path: 'mail', component: MailPage, title: 'ghost - mail' },
  { path: '**', component: NotFound, title: 'ghost - not found' },
];
