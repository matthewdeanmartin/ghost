import { BooksPage as BooksData } from '../api/types';
import { renderPage } from '../testing';
import { BooksPage } from './books';

const empty: BooksData = {
  library: 'D:\\Documents\\Books', database: 'D:\\Documents\\Books\\metadata.db',
  libraryStatus: 'ready', count: 0, enabled: true, genre: 'Science fiction',
  letterAt: '', letterRun: '', letterText: '',
};

describe('Books', () => {
  it('shows both folder paths for an existing empty library', async () => {
    const { el } = await renderPage(BooksPage, c => c.expectOne('/api/v1/books').flush(empty));
    expect([...el.querySelectorAll('dd')].map(x => x.textContent)).toEqual([empty.library, '/books', empty.database]);
    expect(el.textContent).toContain('0 books');
    expect(el.textContent).toContain('Installing Calibre desktop is optional.');
    expect(el.textContent).toContain('Ghost hasn’t sent a reading letter yet.');
  });

  it('keeps a missing catalogue distinct from zero books and displays the delivered recommendation', async () => {
    const url = 'https://www.gutenberg.org/ebooks/35';
    const { el } = await renderPage(BooksPage, c => c.expectOne('/api/v1/books').flush({
      ...empty, libraryStatus: 'missing', letterAt:'2026-01-01T12:00:00Z', letterRun:'review', letterText:'Read this book. '+url,
    }));
    expect(el.textContent).toContain('couldn’t find metadata.db');
    expect(el.textContent).not.toContain('0 books');
    expect(el.querySelector('.letter a')?.getAttribute('href')).toBe(url);
    expect(el.querySelector('a[href="/work/runs/review"]')).toBeTruthy();
  });
});
