# S5 — The admin site

> **As built, and superseded (note added 2026-12-09).** S5 was built in Go
> (`html/template`, no JavaScript), not with the Angular + Python stack below.
> That change was never recorded at the time. S16 moves the site to Angular
> with a Go JSON API: see [S16-angular.md](S16-angular.md).

**Goal:** a local web view over everything the ghost has recorded. Angular
frontend, Python backend, SQLite as the only source of truth.

**Done when:** the operator opens `http://127.0.0.1:8787`, sees every run,
reading, finding and letter, and can answer "why did it say that?" by clicking
from a finding to the raw reading it came from.

**Depends on:** S1 (the schema). Independent of S2/S3/S4.

---

## 1. Two jobs: see what the ghost is up to, and approve things

**CORRECTED.** An earlier draft of this sprint specified a purely read-only
window and argued that the audit trail is only trustworthy with exactly one
writer. The operator's actual requirement:

> "Admin site is for me the human to see what the ghost is up to and approve
> things."

So the site has a write path after all. The audit argument was not wrong, though,
and it shapes *how* the write path is allowed to work.

### The split that preserves the audit trail

| table | ghost | admin site |
| --- | --- | --- |
| `run`, `reading`, `finding`, `letter` | **writes** | reads only |
| `proposal` | **writes** (proposes) | reads |
| `approval` | reads | **writes** (decides) |

The observation record stays single-writer: the site can never insert, edit or
delete a reading or a finding, so "what did the ghost observe and say" remains
exactly what the ghost observed and said. What the site owns is a separate,
append-only record of **human decisions**. Those are two different kinds of fact
and they belong in two different tables with two different writers.

Enforce it, do not merely intend it:

- Open the connection read-write, but **grant nothing else** — the API layer has
  exactly two mutating endpoints (§4) and no generic write path.
- Add SQLite triggers that make the intent structural:

```sql
CREATE TRIGGER IF NOT EXISTS finding_is_append_only
BEFORE UPDATE ON finding BEGIN
  SELECT RAISE(ABORT, 'finding is append-only; the admin site may not edit it');
END;
CREATE TRIGGER IF NOT EXISTS finding_no_delete
BEFORE DELETE ON finding BEGIN
  SELECT RAISE(ABORT, 'finding is append-only');
END;
```

Same for `reading` and `letter`. A trigger survives a careless refactor; a code
comment does not. The ghost's own inserts still work because triggers fire on
UPDATE/DELETE, not INSERT.

### Approval is not the same as execution

**The site records a decision. It does not perform the action.** An approval sets
`approval.decision='approved'` and nothing else happens at that moment. The next
`ghost run` reads pending approvals and acts on them.

This matters for three reasons. It keeps the web process incapable of changing
machine state, so a browser-side bug cannot touch the laptop. It keeps every
action inside the one process that already has the safety constraints wired in.
And it means the audit trail shows the full chain — proposal, decision, and the
run that carried it out — rather than an action appearing from nowhere.

**Actions the operator has permanently reserved stay reserved.** Approving a
proposal to uninstall an application does not let the ghost uninstall it; the
operator performs all uninstalls (constraint #4). For those, approval means *"yes,
this is worth doing"* and the action's execution is a line in a letter for the
operator to run. The proposal's `kind` field records which category it is, and the
ghost refuses to execute a `kind` outside its allowlist even when approved.

---

## 1a. Schema additions

Add to `src/internal/store/schema.sql` (S1 owns the file; this is the one place a
later sprint extends it).

```sql
-- Something the ghost would like to do, or would like the operator to do.
CREATE TABLE IF NOT EXISTS proposal (
  id          INTEGER PRIMARY KEY,
  run_id      TEXT NOT NULL,
  finding_id  INTEGER REFERENCES finding(id),
  kind        TEXT NOT NULL,   -- 'ghost_action' | 'operator_action' | 'threshold_change'
  action      TEXT NOT NULL,   -- allowlisted identifier, NOT a command string
  params      TEXT NOT NULL,   -- JSON, validated against the action's schema
  rationale   TEXT NOT NULL,   -- the model's prose. display only.
  created_at  TEXT NOT NULL,
  expires_at  TEXT             -- stale proposals must not execute later (S5 §4)
);

-- The human's decision. Append-only; a change of mind is a new row.
CREATE TABLE IF NOT EXISTS approval (
  id          INTEGER PRIMARY KEY,
  proposal_id INTEGER NOT NULL REFERENCES proposal(id),
  decision    TEXT NOT NULL CHECK (decision IN ('approved','rejected','deferred')),
  note        TEXT,
  decided_at  TEXT NOT NULL,
  decided_by  TEXT NOT NULL DEFAULT 'operator'
);
CREATE INDEX IF NOT EXISTS approval_proposal ON approval(proposal_id);

-- Proof that an approved action ran, and what happened.
CREATE TABLE IF NOT EXISTS execution (
  id          INTEGER PRIMARY KEY,
  approval_id INTEGER NOT NULL REFERENCES approval(id),
  run_id      TEXT NOT NULL,
  started_at  TEXT NOT NULL,
  ended_at    TEXT,
  outcome     TEXT,            -- 'ok' | 'failed' | 'refused'
  detail      TEXT
);
```

**`action` is an allowlisted identifier, never a command string.** This is
constraint #1 restated in the data model. `proposal.action = 'docker_prune_builder'`
maps to a Go function with literal arguments; it is not
`proposal.action = 'docker builder prune -f'`. If an action identifier is not in
the registry, the ghost refuses it and writes `execution.outcome='refused'`.

The model may populate `rationale`. **The model may not populate `action` or
`params` freely** — it selects from the allowlist via the grammar, and `params`
is validated against that action's schema before the proposal is even stored. A
proposal the model could author arbitrarily is a shell by another name.

## 2. Backend

`admin/api/` — Python 3.12, FastAPI + uvicorn, `sqlite3` from stdlib.

**Bind `127.0.0.1` explicitly** (constraint #3). `uvicorn --host 127.0.0.1`.
Never `0.0.0.0`; the operator uses hotel Wi-Fi and the laptop must not serve this
to the room.

The connection is read-write (approvals need it) but **every mutating path is one
of the two endpoints in §4**. There is no generic update or delete anywhere in the
API, and the append-only triggers in §1 are the backstop.

No authentication, deliberately. The service is loopback-only on a single-user
machine, and a local attacker could read the SQLite file directly anyway — a
password would add a credential to manage and protect nothing. **Document that
reasoning in the code** so it reads as a decision rather than an oversight.

That trade-off is now load-bearing in a way it was not when this sprint was
read-only, because the site can approve things. Two consequences:

- **If the service ever binds anything but loopback, this decision is void** and
  authentication becomes mandatory before the change ships. Put that sentence in
  the code next to the bind call.
- Approving is a deliberate act, so make it hard to do by accident: the approve
  endpoint requires the proposal's `id` **and** a hash of the rationale the
  operator was shown. If the proposal changed since the page rendered, the approval
  is rejected with `409`. This is the same read-then-write guard the bench uses for
  republishing, and it stops a stale tab approving something the operator never
  actually read.

### Endpoints

```
GET /api/runs?limit=50&trigger=              list, newest first
GET /api/runs/{run_id}                        one run + its readings + findings + letters
GET /api/findings?severity=&sensor=&since=    filtered
GET /api/readings?sensor=&since=&limit=       raw payloads
GET /api/sensors                              distinct sensors + last seen + health
GET /api/letters?limit=50                     subject, message_id, path, created_at
GET /api/series/{sensor}?field=&days=30       time series for charting
GET /api/health                               db reachable, last run age, ghost version

GET /api/proposals?state=pending              open proposals + their rationale hash
GET /api/proposals/{id}                        one proposal, its finding, its reading

POST /api/proposals/{id}/decision             THE ONLY WRITE. body:
                                              {decision: approved|rejected|deferred,
                                               note?: str,
                                               rationale_hash: str}
POST /api/proposals/{id}/undecide             appends a 'deferred' row; never deletes
```

Those two POSTs are the entire write surface. Both insert into `approval` and
nothing else. `undecide` exists because the operator will change their mind, and
the right implementation of that is **a new append-only row**, not an UPDATE — the
history of decisions is itself worth keeping.

`/api/series` is the only endpoint doing real work: it extracts one numeric field
from `reading.payload` JSON across time. Use SQLite's `json_extract`; validate the
field path against an allowlist per sensor rather than passing user input into the
JSON path, and bind every parameter — no string-built SQL anywhere.

Return `voided` and `trigger` on findings and runs so the UI can visually separate
**simulated** runs (S4) and **void** model calls from real observations. Hiding
them would recreate exactly the failure the bench spent a day fixing: a system that
cannot say "this was not a real measurement".

---

## 3. Frontend

`admin/web/` — Angular, standalone components, no SSR, built to static files that
the backend serves.

### Pages

| route | shows |
| --- | --- |
| `/` | last 10 runs, last 5 letters, sensor health strip, "last run N hours ago" |
| `/runs` | run table, filterable by trigger and outcome |
| `/runs/:id` | the audit view: readings, findings, letter, side by side |
| `/findings` | filterable by severity and sensor |
| `/sensors/:name` | time series + the raw payload of the latest reading |
| `/letters` | what was actually sent, and when |
| `/approvals` | **the queue.** pending proposals, each with its rationale, the finding behind it, and the raw reading behind that. Approve / reject / defer. |
| `/approvals/history` | every decision ever made, append-only, with the execution outcome |

`/approvals` is the page that justifies the sprint, and it has one hard UI
requirement: **the operator must be able to see the raw reading before approving
anything.** Not a summary, not the model's prose alone — the actual number the
ghost read. The whole reason S1 stores readings separately from findings is so a
human can check a claim against ground truth, and an approval screen that hides
the ground truth throws that away. Show `rationale`, then `finding.body`, then the
`reading.payload` that produced it, in that order, on one screen.

Destructive or irreversible proposals get a distinct treatment: the status palette's
`critical` colour, an icon, **and** a typed confirmation. Never colour alone.

`/runs/:id` is the page that makes the rest legible. It must put **the model's
finding next to the raw reading it was derived from**, so the operator can check a
claim against ground truth in one glance. That is the whole reason S1 stores them
separately.

### Charts

Follow the existing conventions in `models/frontier.html` and
`models/report.html` so the ghost's surfaces look like one system:

- One y-axis per chart. **Never a dual-axis chart** — two measures of different
  scale become two charts.
- Categorical colours assigned in fixed order, never cycled; colour follows the
  entity, not its rank, so a filter that changes the series count must not repaint
  the survivors.
- Sequential ramps are one hue light→dark. No rainbows.
- Status colours (good/warning/critical) are **reserved** for severity and never
  reused as a series colour, and always ship with an icon or label — never colour
  alone.
- Thin marks, recessive grid, selective direct labels, a legend for ≥2 series.
- Light **and** dark mode, each validated against its own surface, not an
  automatic inversion.
- Every chart has a table view, because the operator reads tables.

---

## 4. Packaging

`ghost admin` (Go) starts uvicorn as a child process and opens the browser. One
command, no two-terminal dance. Shut the child down cleanly on Ctrl-C.

Python dependency management: a `requirements.txt` pinned to exact versions plus a
`.venv` created by `ghost admin --setup`. The operator should not need to know
Python to look at their own data.

The Angular build output is committed under `admin/web/dist/` **or** built by a
documented `npm run build` — pick one and say which in the README. A site that
needs an undocumented toolchain to render is a site that stops working in six
months.

---

## 5. Definition of done

- [ ] `ghost admin` serves on `127.0.0.1:8787` and opens a browser
- [ ] `ss -ltn` / `netstat -ano` confirms **no** `0.0.0.0` binding
- [ ] the only mutating endpoints are the two in §4; a grep of the API layer finds
      no other INSERT/UPDATE/DELETE
- [ ] append-only triggers on `reading`, `finding` and `letter` abort an UPDATE or
      DELETE attempt, proven by a test
- [ ] a stale `rationale_hash` is rejected with 409
- [ ] approving sets `approval.decision` and changes **nothing** on the machine;
      a test asserts no `exec.Command` is reachable from any HTTP handler
- [ ] the next `ghost run` picks up an approved proposal, refuses any `action`
      outside the allowlist, and records an `execution` row either way
- [ ] an expired proposal is never executed
- [ ] `/approvals` shows rationale, finding and raw reading on one screen
- [ ] a proposal of kind `operator_action` cannot be executed by the ghost even
      when approved
- [ ] every endpoint above returns real data from the live store
- [ ] `/runs/:id` shows finding and source reading together
- [ ] simulated runs and voided findings are visually distinct and never silently
      mixed into trends
- [ ] no SQL is built by string concatenation; `json_extract` paths are allowlisted
- [ ] charts pass the conventions in §3, including a validated dark mode and a
      table view
- [ ] the site renders with the ghost not running, and with an empty database
- [ ] no SSID, hostname, user path or mail address appears in any committed
      frontend asset or fixture

## 6. Out of scope

Authentication (but see §2 — the moment this binds beyond loopback, it is back in
scope and blocking). Remote access. Triggering runs from the browser. Editing or
deleting findings, readings or letters. Multi-machine views — this is one laptop's
ghost. A general action framework; the allowlist starts with whatever S3's
recommendations actually need and grows one entry at a time.
