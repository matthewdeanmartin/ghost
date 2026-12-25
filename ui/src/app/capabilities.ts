import { Injectable } from '@angular/core';
import type { Flag } from './api/types';
import { MODULES, ModuleDef } from './modules';

// The server selects providers. Pages shared by every installation need no flag.
const requires: Record<string, string> = {
  'ghost/garden': 'garden', 'caretaker/notebook': 'model', 'caretaker/memory': 'model', 'caretaker/charter': 'model', 'caretaker/job': 'model',
  'hive/bees': 'model', 'hive/zombies': 'model', 'hive/recent': 'model', 'harness/hosted': 'model', 'ghost/mail': 'mail', 'help/thunderbird': 'mail',
  'work/approvals': 'automation', 'work/runbooks': 'automation',
  'work/suggestions': 'automation', 'help/system-map': 'automation',
  'files/drives': 'files', 'files/downloads': 'downloads', 'files/desktop': 'desktop',
  'harness/picker': 'picker', 'harness/backups': 'backups',
  books: 'books', docker: 'docker', chat: 'chat', 'system-info': 'hardware',
  'harness/tasks': 'tasks', 'harness/model': 'model', settings: 'writes',
};

@Injectable({ providedIn: 'root' })
export class Capabilities {
  // The standalone Pages demo supplies the complete simulated site.
  private enabled?: Set<string>;
  modules = MODULES;
  failed = false;

  configure(flags: Flag[]) {
    this.enabled = new Set(flags.filter(f => f.enabled).map(f => f.id));
    this.modules = MODULES.flatMap((m): ModuleDef[] => {
      if (!m.pages.length) return this.allows(m.path) ? [m] : [];
      const pages = m.pages.filter(p => this.allows(p.path));
      return pages.length ? [{ ...m, pages }] : [];
    });
  }

  get providers() { return [...(this.enabled ?? [])]; }
  has(id: string) { return this.enabled?.has(id) ?? true; }
  allows(path: string) {
    const id = requires[path.replace(/^\//, '')];
    return !id || this.has(id);
  }
}
