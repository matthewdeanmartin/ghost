import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { ApplicationRef } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { demoApi } from '../demo/transport';
import { CasesPage, PenPalPage } from './cases';

describe('cases', () => {
  beforeEach(() => TestBed.configureTestingModule({ providers: [provideRouter([]), provideHttpClient(withInterceptors([demoApi]))] }));
  const show = async (page: typeof CasesPage | typeof PenPalPage) => {
    const f = TestBed.createComponent<CasesPage | PenPalPage>(page);
    f.detectChanges();
    await TestBed.inject(ApplicationRef).whenStable();
    f.detectChanges();
    return (f.nativeElement as HTMLElement).textContent!.replace(/\s+/g, ' ');
  };
  it('says who has each case and what was said', async () => {
    const text = await show(CasesPage);
    expect(text).toContain('waiting on you');
    expect(text).toContain('Dot last read the cases');
    expect(text.indexOf('Case 2')).toBeLessThan(text.indexOf('Case 1'));
    expect(text).not.toContain('No letters');
  });
  it('keeps letters on their own page', async () => {
    const text = await show(PenPalPage);
    expect(text).toContain('From the ghost to Dot');
    expect(text).not.toContain('Case 2');
  });
});
