declare const GHOST_BUILD: { date: string; commit: string };

export const build = typeof GHOST_BUILD === 'undefined' ? { date: '', commit: '' } : GHOST_BUILD;
export const source = 'https://github.com/matthewdeanmartin/ghost';
