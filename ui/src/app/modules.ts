/**
 * The admin site's modules and their pages (S36), as data. The nav draws
 * from this and app.routes.ts builds its routes from it, so a page cannot be
 * in the nav without a route, or the reverse.
 */
export interface PageDef { path: string; label: string; }
export interface ModuleDef { path: string; label: string; pages: PageDef[]; }

export const SETTINGS: ModuleDef = { path: 'settings', label: 'Settings', pages: [] };

export const MODULES: ModuleDef[] = [
  { path: '', label: 'overview', pages: [] },
  {
    path: 'ghost', label: 'ghost', pages: [
      { path: 'ghost/diary', label: 'diary' },
      { path: 'ghost/self', label: 'self' },
      { path: 'ghost/memory', label: 'memory' },
      { path: 'ghost/garden', label: 'garden' },
      { path: 'ghost/mail', label: 'mail' },
      { path: 'ghost/pen-pal', label: 'pen pal' },
    ],
  },
  {
    path: 'caretaker', label: 'caretaker', pages: [
      { path: 'caretaker/notebook', label: 'notebook' },
      { path: 'caretaker/memory', label: 'memory' },
      { path: 'caretaker/charter', label: 'charter' },
      { path: 'caretaker/job', label: 'the job' },
    ],
  },
  {
    path: 'hive', label: 'bees & zombies', pages: [
      { path: 'hive/bees', label: 'bees' },
      { path: 'hive/zombies', label: 'zombies' },
      { path: 'hive/recent', label: 'recent work' },
    ],
  },
  {
    path: 'work', label: 'workflows', pages: [
      { path: 'work/approvals', label: 'approvals' },
      { path: 'work/runbooks', label: 'runbooks' },
      { path: 'work/suggestions', label: 'suggestions' },
      { path: 'work/runs', label: 'runs' },
      { path: 'work/cases', label: 'cases' },
      { path: 'work/plan', label: 'job plan' },
      { path: 'work/wakings', label: 'wakings' },
    ],
  },
  {
    path: 'observe', label: 'observability', pages: [
      { path: 'observe/findings', label: 'findings' },
      { path: 'observe/changes', label: 'what changed' },
      { path: 'observe/sensors', label: 'sensors' },
    ],
  },
  {
    path: 'files', label: 'files', pages: [
      { path: 'files/drives', label: 'drives' },
      { path: 'files/downloads', label: 'downloads' },
      { path: 'files/desktop', label: 'desktop' },
    ],
  },
  { path: 'books', label: 'Books', pages: [] },
  { path: 'docker', label: 'docker', pages: [] },
  {
    path: 'harness', label: 'harness', pages: [
      { path: 'harness/model', label: 'model' },
      { path: 'harness/picker', label: 'model picker' },
      { path: 'harness/hosted', label: 'OpenRouter models' },
      { path: 'harness/backups', label: 'backups' },
      { path: 'harness/tasks', label: 'tasks' },
      { path: 'harness/storage', label: 'storage' },
    ],
  },
  {
    path: 'system-info', label: 'System Info', pages: [],
  },
  { path: 'chat', label: 'Chat', pages: [] },
  {
    path: 'help', label: 'help', pages: [
      { path: 'help/system-map', label: 'system map' },
      { path: 'help/thunderbird', label: 'thunderbird' },
      { path: 'help/database', label: 'database' },
      { path: 'help/guide', label: 'page guide' },
      { path: 'help/glossary', label: 'glossary' },
    ],
  },
];

/** Old URLs and where they live now. Letters link to them. */
export const OLD_PATHS: Record<string, string> = {
  approvals: 'work/approvals',
  suggestions: 'work/suggestions',
  findings: 'observe/findings',
  runs: 'work/runs',
  'run/:id': 'work/runs/:id',
  sensors: 'observe/sensors',
  wakings: 'work/wakings',
  'waking/:id': 'work/wakings/:id',
  tasks: 'harness/tasks',
  buddha: 'ghost/self',
  diary: 'ghost/diary',
  memory: 'ghost/memory',
  mail: 'ghost/mail',
  'ghost/caretaker': 'caretaker/notebook',
};

/** The module a URL belongs to: the first path segment, '' for the overview. */
export function moduleFor(url: string, modules = MODULES): ModuleDef {
  const seg = url.replace(/^\//, '').split(/[/?#]/)[0];
  if (seg === SETTINGS.path) return SETTINGS;
  return modules.find((m) => m.path !== '' && m.path === seg) ?? modules[0];
}

/** The title of a page: ghost - module - page. */
export function titleOf(m: ModuleDef, page?: string): string {
  return page ? `ghost - ${m.label} - ${page}` : `ghost - ${m.label}`;
}
