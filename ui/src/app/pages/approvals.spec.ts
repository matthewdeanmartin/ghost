import { Proposal, WRITE_HEADER } from '../api/types';
import { finish, renderPage, settle } from '../testing';
import { ApprovalsPage } from './approvals';

const p: Proposal = {
  id: 7, runId: 'r', findingId: 3, kind: 'ghost_action', action: 'empty_recycle_bin', params: '{}',
  rationale: 'the bin holds 3.1 GB', createdAt: '2026-12-09T15:20:26Z', expiresAt: '', decision: '',
  decidedAt: '', note: '', sensor: 'disk', severity: 'warning', finding: 'C: is low', rationaleHash: 'abc123',
  doneAt: '', doneNote: '',
};

describe('Approvals', () => {
  it('approves with the hash of the text shown, and the write header', async () => {
    const { el, f, http } = await renderPage(ApprovalsPage, (c) => c.expectOne('/api/v1/approvals').flush([p]));
    (el.querySelector('button.yes') as HTMLButtonElement).click();
    const req = http.expectOne('/api/decide');
    expect(req.request.method).toBe('POST');
    expect(req.request.headers.get(WRITE_HEADER)).toBe('1');
    expect(req.request.body).toEqual({ id: 7, decision: 'approved', note: '', rationale_hash: 'abc123' });
    req.flush({ ok: true });
    await settle(f);
    http.expectOne('/api/v1/approvals').flush([{ ...p, decision: 'approved' }]);
    await finish(f);
    expect(el.textContent).toContain('approved');
  });

  it("shows the server's refusal and the current text after a stale-hash 409", async () => {
    const { el, f, http } = await renderPage(ApprovalsPage, (c) => c.expectOne('/api/v1/approvals').flush([p]));
    (el.querySelector('button.yes') as HTMLButtonElement).click();
    http.expectOne('/api/decide').flush('rationale changed since it was displayed', { status: 409, statusText: 'Conflict' });
    await settle(f);
    http.expectOne('/api/v1/approvals').flush([{ ...p, rationale: 'the bin holds 9 GB', rationaleHash: 'def456' }]);
    await finish(f);
    expect(el.querySelector('.err')?.textContent).toContain('rationale changed');
    expect(el.textContent).toContain('the bin holds 9 GB');
  });

  it('shows what became of a carried-out proposal, and offers no decision on it', async () => {
    const done = { ...p, decision: 'approved', doneAt: '2026-12-10T03:00:00Z', doneNote: 'applied: added one line' };
    const { el } = await renderPage(ApprovalsPage, (c) => c.expectOne('/api/v1/approvals').flush([done]));
    expect(el.textContent).toContain('applied: added one line');
    expect(el.querySelector('button.yes')).toBeNull();
  });
});
