# S5 — The admin site

**Goal:** a local web view over everything the ghost has recorded. Angular
frontend, Python backend, SQLite as the only source of truth.

**Done when:** the operator opens `http://127.0.0.1:8787`, sees every run,
reading, finding and letter, and can answer "why did it say that?" by clicking
from a finding to the raw reading it came from.

**Depends on:** S1 (the schema). Independent of S2/S3/S4.

---

## 1. Read-only, and why that is the whole design

The site **never writes to the database and never triggers a run.** It is a window.

This is not a limitation to be lifted later. The ghost's audit trail is only
trustworthy if there is exactly one writer; a web UI that can insert findings or
fire runs means the trail no longer records what the ghost observed. If the
operator wants a run, they run `ghost run --once`.

Open SQLite with `mode=ro` in the URI (`file:ghost.db?mode=ro`), not merely by
convention. Let the database enforce it. S1 sets WAL, so reads never block the
ghost's writes.

---

## 2. Backend

`admin/api/` — Python 3.12, FastAPI + uvicorn, `sqlite3` from stdlib.

**Bind `127.0.0.1` explicitly** (constraint #3). `uvicorn --host 127.0.0.1`.
Never `0.0.0.0`; the operator uses hotel Wi-Fi and the laptop must not serve this
to the room.

No authentication, deliberately — adding a password to a loopback-only service on
a single-user machine adds a credential to manage and protects nothing a local
attacker could not already read from the SQLite file. **Document that reasoning in
the code**, so it reads as a decision rather than an oversight. If the service ever
binds anything but loopback, this decision is void and auth becomes mandatory.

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
```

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

`/runs/:id` is the page that justifies the sprint. It must put **the model's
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
- [ ] the database is opened `mode=ro`; a write attempt fails at the driver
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

Authentication. Remote access. Writes of any kind. Triggering runs. Editing
findings. Multi-machine views — this is one laptop's ghost.
