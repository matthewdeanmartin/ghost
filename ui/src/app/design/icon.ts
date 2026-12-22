import { Component, computed, input } from '@angular/core';

// A single outline family for navigation. Unknown module paths get a folder.
const paths: Record<string, string> = {
  '': 'M3 3h7v7H3z M14 3h7v7h-7z M3 14h7v7H3z M14 14h7v7h-7z',
  ghost: 'M4 20V10a8 8 0 0 1 16 0v10l-3-2-2.5 2-2.5-2-2.5 2L7 18z M9 10v1 M15 10v1',
  caretaker: 'M12 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8z M4 21v-1a6 6 0 0 1 6-6h4a6 6 0 0 1 6 6v1 M12 14v7 M9.5 17h5',
  hive: 'm7 3 4 2.3v4.6l-4 2.3-4-2.3V5.3z m10 0 4 2.3v4.6l-4 2.3-4-2.3V5.3z m-5 9 4 2.3v4.4L12 21l-4-2.3v-4.4z',
  work: 'M3 3h6v6H3z M15 15h6v6h-6z M6 9v7a2 2 0 0 0 2 2h7 M9 6h7a2 2 0 0 1 2 2v3',
  observe: 'M2 12h5l3-8 4 16 3-8h5',
  files: 'M3 6a1 1 0 0 1 1-1h5l2 3h9a1 1 0 0 1 1 1v10a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1z',
  docker: 'm12 2 9 5v10l-9 5-9-5V7z M3 7l9 5 9-5 M12 12v10 M7 4.8l9 5',
  harness: 'M3 3h18v7H3z M3 14h18v7H3z M6 6.5h2 M6 17.5h2',
  'system-info': 'M5 5h14v14H5z M9 9h6v6H9z M8 2v3 M12 2v3 M16 2v3 M8 19v3 M12 19v3 M16 19v3 M2 8h3 M2 12h3 M2 16h3 M19 8h3 M19 12h3 M19 16h3',
  menu: 'M3 6h18 M3 12h18 M3 18h18',
  chevron: 'm9 5 7 7-7 7',
  appearance: 'M4 4h16v16H4z M12 4v16 M16 8v1 M16 12v1 M16 16v1',
  settings: 'm10 3-.6 2.5-1.8 1-2.5-.7-2 3.4 1.9 1.8v2l-1.9 1.8 2 3.4 2.5-.7 1.8 1 .6 2.5h4l.6-2.5 1.8-1 2.5.7 2-3.4-1.9-1.8v-2l1.9-1.8-2-3.4-2.5.7-1.8-1L14 3z M15 12a3 3 0 1 0-6 0 3 3 0 0 0 6 0z',
  activity: 'M3 11a9 9 0 1 1 2 7 M3 5v6h6 M12 7v5l3 2',
  chat: 'M3 4h18v13H9l-6 4z M7 9h10 M7 12h6',
  help: 'M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18z M9.5 9a2.5 2.5 0 1 1 3.5 2.3c-.6.3-1 .9-1 1.6v.6 M12 17v.5',
  book: 'M4 4h13a2 2 0 0 1 2 2v15H6a2 2 0 0 1-2-2z M4 17h15 M8 8h7',
};

@Component({
  selector: 'g-icon',
  host: { 'aria-hidden': 'true' },
  template: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"
    stroke-linejoin="round" stroke-linecap="round"><path [attr.d]="path()" /></svg>`,
})
export class Icon {
  name = input.required<string>();
  protected path = computed(() => paths[this.name() === 'books' ? 'book' : this.name()] ?? paths['files']);
}
