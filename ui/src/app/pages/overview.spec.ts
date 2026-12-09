import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { Overview } from '../api/types';
import { OverviewPage } from './overview';

const empty: Overview = {
  runs: 3, readings: 40, findingsTotal: 2, letters: 1, lastRunAgoH: 2.5, stale: false, everyHours: 6,
  recentRuns: [], pending: [], findings: [], failing: [],
};

async function render(flush: (c: HttpTestingController) => void) {
  TestBed.configureTestingModule({
    imports: [OverviewPage],
    providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()],
  });
  const f = TestBed.createComponent(OverviewPage);
  TestBed.tick(); // runs the resource's effect, which sends the request
  flush(TestBed.inject(HttpTestingController));
  await f.whenStable();
  f.detectChanges();
  return f.nativeElement as HTMLElement;
}

describe('Overview', () => {
  it('shows the counts and a finding, as text', async () => {
    const el = await render((c) => c.expectOne('/api/v1/overview').flush({
      ...empty,
      findings: [{
        id: 1, runId: 'r', trigger: 'schedule', sensor: 'disk', severity: 'warning',
        body: 'C: is low <b>really</b>', because: '', stance: '', response: '', model: 'm', temp: 0, attempt: 1,
        voice: 'v3', wakingId: 11, voided: false, createdAt: '2026-12-09T15:20:36Z', label: '',
      }],
    }));
    expect(el.querySelector('.cards')?.textContent).toContain('40');
    expect(el.textContent).toContain('2.5 hours ago');
    // Model text is text: the <b> arrives literally, not as markup.
    expect(el.querySelector('td b')).toBeNull();
    expect(el.textContent).toContain('C: is low <b>really</b>');
    expect(el.querySelector('.sev-warn')).not.toBeNull();
  });

  it("shows the server's own words when the read fails", async () => {
    const el = await render((c) => c.expectOne('/api/v1/overview')
      .flush('database is locked', { status: 500, statusText: 'Server Error' }));
    expect(el.querySelector('.err')?.textContent).toContain('database is locked');
  });
});
