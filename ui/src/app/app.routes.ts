import type { Capabilities } from './capabilities';
import { Route, Routes } from '@angular/router';
import { MODULES, OLD_PATHS, SETTINGS, titleOf } from './modules';
import { NotFound } from './notfound';
import { ApprovalsPage } from './pages/approvals';
import { FindingsPage } from './pages/findings';
import { HelpThunderbirdPage } from './pages/help';
import { GlossaryPage } from './pages/glossary';
import { OverviewPage } from './pages/overview';
import { ChatPage } from './pages/chat';
import { BooksPage } from './pages/books';
import { DesktopPage, DownloadsPage, DrivesPage } from './pages/files';
import { SensorPage } from './pages/sensor';
import { RunPage } from './pages/run';
import { RunsPage } from './pages/runs';
import { DiaryPage, MailPage, MemoryPage, SelfPage } from './pages/self';
import { SensorsPage } from './pages/sensors';
import { SettingsPage } from './pages/settings';
import { SuggestionsPage } from './pages/suggestions';
import { TasksPage } from './pages/tasks';
import { WakingPage } from './pages/waking';
import { WakingsPage } from './pages/wakings';

/**
 * The component behind every path in MODULES, plus the detail pages that are
 * not in the sub-nav. A path in MODULES without a component here fails the
 * routes spec.
 */
const COMPONENTS: Record<string, Route['component']> = {
  '': OverviewPage,
  'ghost/diary': DiaryPage,
  'ghost/self': SelfPage,
  'ghost/memory': MemoryPage,
  'ghost/mail': MailPage,
  'help/thunderbird': HelpThunderbirdPage,
  'help/glossary': GlossaryPage,
  'work/approvals': ApprovalsPage,
  'work/suggestions': SuggestionsPage,
  'work/runs': RunsPage,
  'work/wakings': WakingsPage,
  'observe/findings': FindingsPage,
  'observe/sensors': SensorsPage,
  'files/drives': DrivesPage,
  'files/desktop': DesktopPage,
  'files/downloads': DownloadsPage,
  books: BooksPage,
  chat: ChatPage,
  'harness/tasks': TasksPage,
};

/** Detail pages: reached by a link, not in the sub-nav. */
const DETAILS: Routes = [
  { path: SETTINGS.path, component: SettingsPage, title: titleOf(SETTINGS) },
  // The Go-drawn run map (convmap.go) links here: a contract.
  { path: 'work/wakings/:id', component: WakingPage, title: 'ghost - workflows - waking' },
  { path: 'work/runs/:id', component: RunPage, title: 'ghost - workflows - run' },
  { path: 'observe/sensors/:name', component: SensorPage, title: 'ghost - observability - sensor' },
];

const lazyPages: Record<string, Route['loadComponent']> = {
  docker: () => import('./pages/docker').then(module => module.DockerPage),
  'system-info': () => import('./pages/system-info').then(module => module.SystemInfoPage),
  'harness/picker': () => import('./pages/picker').then(module => module.PickerPage),
  'ghost/garden': () => import('./pages/garden').then(module => module.GardenPage),
  'caretaker/notebook': () => import('./pages/caretaker').then(module => module.NotebookPage),
  'caretaker/memory': () => import('./pages/caretaker').then(module => module.CaretakerMemoryPage),
  'caretaker/charter': () => import('./pages/caretaker').then(module => module.CharterPage),
  'caretaker/job': () => import('./pages/caretaker').then(module => module.JobPage),
  'hive/bees': () => import('./pages/hive').then(module => module.BeesPage),
  'hive/zombies': () => import('./pages/hive').then(module => module.ZombiesPage),
  'hive/recent': () => import('./pages/hive').then(module => module.RecentWorkPage),
  'harness/hosted': () => import('./pages/hosted').then(module => module.HostedPage),
  'work/cases': () => import('./pages/cases').then(module => module.CasesPage),
  'ghost/pen-pal': () => import('./pages/cases').then(module => module.PenPalPage),
  'work/plan': () => import('./pages/plan').then(module => module.PlanPage),
  'observe/changes': () => import('./pages/changes').then(module => module.ChangesPage),
  'harness/backups': () => import('./pages/backups').then(module => module.BackupsPage),
  'harness/model': () => import('./pages/harness').then(module => module.HarnessModelPage),
  'harness/storage': () => import('./pages/harness').then(module => module.HarnessStoragePage),
  'help/database': () => import('./pages/database').then(module => module.DatabasePage),
  'help/guide': () => import('./pages/guide').then(module => module.GuidePage),
  'help/system-map': () => import('./pages/system-map').then(module => module.SystemMapPage),
  'work/runbooks': () => import('./pages/runbooks').then(module => module.RunbooksPage),
};

function pageFor(path: string) {
  return lazyPages[path] ? { loadComponent: lazyPages[path] } : { component: COMPONENTS[path] };
}

export function routesFor(site?: Capabilities): Routes {
  const out: Routes = [];
  for (const m of site?.modules ?? MODULES) {
    if (m.pages.length === 0) {
      out.push({ path: m.path, ...pageFor(m.path), title: titleOf(m), pathMatch: 'full' });
      continue;
    }
    out.push({ path: m.path, redirectTo: m.pages[0].path, pathMatch: 'full' });
    for (const p of m.pages) {
      out.push({ path: p.path, ...pageFor(p.path), title: titleOf(m, p.label) });
    }
  }
  out.push(...DETAILS.filter(r => !site || site.allows(r.path!.split('/:')[0])));
  for (const [from, to] of Object.entries(OLD_PATHS)) {
    if (site && !site.allows(to.split('/:')[0])) continue;
    out.push({ path: from, redirectTo: to, pathMatch: 'full' });
  }
  out.push({ path: '**', component: NotFound, title: 'ghost - not found' });
  return out;
}

export const routes: Routes = routesFor();
