/** A stable key is stored locally, so display names can change freely. */
export const THEMES = [
  { id: 'workspace', name: 'Workspace' },
  { id: 'postbox', name: 'Postbox' },
  { id: 'timeline', name: 'Timeline' },
  { id: 'metro', name: 'Taipei Metro' },
  { id: 'mainframe', name: 'Big Blue' },
  { id: 'explorer', name: 'Explorer' },
] as const;

export type Theme = typeof THEMES[number]['id'];
export const DEFAULT_THEME: Theme = 'workspace';

export function themeFrom(value: unknown): Theme {
  return THEMES.find(theme => theme.id === value)?.id ?? DEFAULT_THEME;
}

const key = 'ghost.appearance';
export function savedTheme(): Theme {
  try { return themeFrom(localStorage.getItem(key)); }
  catch { return DEFAULT_THEME; }
}

export function saveTheme(theme: Theme): void {
  try { localStorage.setItem(key, theme); }
  catch { /* The current tab still uses the selection when storage is unavailable. */ }
}
