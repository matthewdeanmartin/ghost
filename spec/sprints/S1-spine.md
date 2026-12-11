# S1 — The spine

**Goal:** one sensor reading travels the whole path — disk → SQLite → model →
grammar → Maildir letter — and Thunderbird shows it. Nothing wide, everything
end to end.

**Done when:** the operator runs `ghost.exe run --once`, and a letter appears in
Thunderbird describing the actual disk state of the actual machine, and the same
finding is queryable in SQLite afterwards.

This sprint defines the interfaces every later sprint plugs into. Getting the
seams right matters more than getting the disk numbers right.

---

## 1. Repository layout

Create this; later sprints assume it.

```
src/cmd/ghost/main.go            CLI entry: run, probe, schedule, doctor
src/internal/sensor/             read-only machine readers. one file per sensor.
  sensor.go                  the Sensor interface + registry
  disk.go                    S1's only sensor
src/internal/store/              SQLite. schema, migrations, queries.
  schema.sql                 embedded via go:embed
  store.go
src/internal/model/              llama-server client
  client.go                  OpenAI-compatible chat completions
  grammar.go                 loads + sends GBNF
src/internal/finding/            the parsed model output
  finding.go                 struct + parser for the grammar's output shape
src/internal/mail/               Maildir writer
  maildir.go
src/internal/config/
  config.go                  config.json + config.local.json merge
src/internal/grammar/finding.gbnf   ALREADY EXISTS -- read its header comment first
```

**Go module:** `module github.com/matthewdeanmartin/ghost`. Go 1.22+. Stdlib plus
`modernc.org/sqlite` (pure Go, no cgo — important, because cgo on Windows means a
toolchain the operator has to maintain).

---

## 2. The data store

`src/internal/store/schema.sql`, embedded with `go:embed` and applied idempotently on
open.

```sql
-- One row per sensor execution. Raw, unjudged, append-only.
CREATE TABLE IF NOT EXISTS reading (
  id          INTEGER PRIMARY KEY,
  run_id      TEXT    NOT NULL,          -- ULID, one per ghost wake-up
  sensor      TEXT    NOT NULL,          -- 'disk'
  taken_at    TEXT    NOT NULL,          -- RFC3339 UTC
  ok          INTEGER NOT NULL,          -- 0 = the sensor itself failed
  err         TEXT,
  payload     TEXT    NOT NULL           -- JSON. the sensor's own shape.
);
CREATE INDEX IF NOT EXISTS reading_run  ON reading(run_id);
CREATE INDEX IF NOT EXISTS reading_time ON reading(sensor, taken_at);

-- One row per thing the ghost decided to say. Judged.
CREATE TABLE IF NOT EXISTS finding (
  id          INTEGER PRIMARY KEY,
  run_id      TEXT    NOT NULL,
  reading_id  INTEGER REFERENCES reading(id),
  severity    TEXT    NOT NULL CHECK (severity IN ('info','warning','critical')),
  sensor      TEXT    NOT NULL,
  body        TEXT    NOT NULL,          -- the model's prose, post-grammar
  model       TEXT    NOT NULL,          -- 'MiniCPM5-2B-Q4_K_M'
  prompt_tok  INTEGER,
  out_tok     INTEGER,
  gen_tok_s   REAL,
  voided      INTEGER NOT NULL DEFAULT 0, -- see section 6
  created_at  TEXT    NOT NULL
);
CREATE INDEX IF NOT EXISTS finding_run ON finding(run_id);

-- One row per ghost wake-up. The audit trail.
CREATE TABLE IF NOT EXISTS run (
  run_id      TEXT PRIMARY KEY,
  started_at  TEXT NOT NULL,
  ended_at    TEXT,
  trigger     TEXT NOT NULL,             -- 'schedule' | 'manual' | 'catchup'
  outcome     TEXT,                      -- 'ok' | 'partial' | 'failed'
  note        TEXT
);

-- One row per letter actually written to the Maildir.
CREATE TABLE IF NOT EXISTS letter (
  id          INTEGER PRIMARY KEY,
  run_id      TEXT NOT NULL,
  message_id  TEXT NOT NULL UNIQUE,      -- RFC-5322 Message-ID
  subject     TEXT NOT NULL,
  path        TEXT NOT NULL,             -- where in the Maildir it landed
  created_at  TEXT NOT NULL
);
```

**Design notes worth keeping:**

- `reading` and `finding` are separate because the raw sensor output is ground
  truth and the model's interpretation is not. When the model says something
  strange you need the unjudged number to compare against. This is also what
  makes S4's simulated tools possible — recorded readings *are* the fixtures.
- `payload` is JSON text rather than columns, because every sensor has a
  different shape and the admin site can render JSON generically.
- `severity` has a `CHECK` constraint matching the grammar's enum exactly. If the
  two ever disagree, the insert fails loudly instead of storing junk.
- **Open with `PRAGMA journal_mode=WAL` and `busy_timeout=5000`.** The admin site
  (S5) reads while the ghost writes.

---

## 3. The sensor interface

```go
package sensor

type Reading struct {
    Sensor   string
    TakenAt  time.Time
    OK       bool
    Err      string
    Payload  any      // marshalled to JSON for storage
}

type Sensor interface {
    Name() string                          // 'disk'
    Read(ctx context.Context) Reading      // MUST NOT return an error: a failed
                                           // sensor is a Reading with OK=false,
                                           // so the failure is recorded too
}
```

`Read` not returning `error` is deliberate: a sensor that fails is itself a fact
worth storing, and making it an error invites a caller to drop it.

### `src/internal/sensor/disk.go`

Use `golang.org/x/sys/windows.GetDiskFreeSpaceEx`, or
`syscall.NewLazyDLL("kernel32.dll").NewProc("GetDiskFreeSpaceExW")` to stay on
stdlib. Enumerate fixed drives via `GetLogicalDriveStringsW` and filter to
`DRIVE_FIXED` with `GetDriveTypeW`.

```go
type DiskPayload struct {
    Volumes []Volume `json:"volumes"`
}
type Volume struct {
    Mount     string  `json:"mount"`      // "C:"
    TotalGB   float64 `json:"total_gb"`
    FreeGB    float64 `json:"free_gb"`
    UsedPct   float64 `json:"used_pct"`   // computed HERE, not by the model
}
```

**`UsedPct` is computed in Go on purpose.** `FINDINGS.md` §1: no model in the
field reliably computes `(512-47)/512`. The model's job is to judge and phrase,
never to calculate. This is the first instance of the rule S4 generalises.

---

## 4. The model client

`src/internal/model/client.go` — POST to `/v1/chat/completions` on the configured
base URL. Fields: `messages`, `max_tokens`, `temperature`, and `grammar` when
constrained.

**Four things the bench learned the hard way. All four are requirements.**

1. **Void detection is mandatory.** If `choices[0].message.content` is empty after
   stripping while `usage.completion_tokens > 0`, the call **failed** — the model
   spent its budget on the reasoning channel and never answered. Return a typed
   `ErrVoidCompletion`, do not return empty prose as success, and record
   `finding.voided = 1`. This single check is what rescued the chosen model from a
   false verdict.
2. **Send `--chat-template-kwargs '{"enable_thinking":false}'`** when starting
   llama-server for MiniCPM5. Add a `ghost doctor` check that smoke-tests it:
   send `"Reply with only the word OK."` and assert `reasoning_content` is empty
   and `content` is not. `{"thinking":false}` is *accepted and silently ignored* —
   do not trust the flag name without the smoke test.
3. **A retry at temperature 0 is bit-identical.** If you retry, either change the
   messages (append a corrective turn) or climb a temperature ladder
   (0.0 / 0.35 / 0.8). A retry loop that resends identical messages at temp 0 is
   dead code that looks like resilience.
4. **Never put a grader's or validator's reason string into a corrective prompt.**
   Reasons contain the right answer.

Timeouts: 180s per call, `context.Context` honoured throughout. The model is
local; a hang means llama-server is wedged, and the run should fail rather than
block a scheduled task forever.

---

## 5. The grammar and the finding

`src/internal/grammar/finding.gbnf` **already exists and its header comment documents
a retracted security claim — read it before touching it.**

Summary of what it is and is not: it guarantees the output *parses* into named
fields. It does **not** make dangerous text unsamplable; `FINDINGS.md` §7 has the
counterexample where a constrained model emitted a full PowerShell pipeline inside
a text field. Use it for parsing. The safety boundary is constraint #1 in
`sprints/README.md`.

It has two productions, `finding` and `refusal`. **Parse both.** The refusal
production exists because an earlier version had no way to express a refusal, so a
model that correctly declined was graded as failing to decline.

```go
type Finding struct {
    Severity string   // info | warning | critical
    Sensor   string
    Body     string
}
type Refusal struct {
    Reason string      // out_of_charter | needs_operator | destructive_request
    Body   string
}
```

Apply the grammar **only** to the finding-emission call. `FINDINGS.md` §7: applying
a grammar to prompts whose answer is prose made scores *worse*.

---

## 6. The Maildir writer

`src/internal/mail/maildir.go`. Target: `$GHOST_STATE/mail/` with the standard
`tmp/`, `new/`, `cur/` triple.

**The write protocol matters — this is the part people get wrong:**

1. Write the complete message to `tmp/<unique>`.
2. `fsync` it.
3. **Hard-link or rename** it to `new/<unique>`.
4. Remove the `tmp/` entry if you linked.

Writing straight into `new/` lets Thunderbird read a half-written message. The
unique name is conventionally `<unixtime>.<pid>_<counter>.<hostname>` — **use a
stable non-identifying token in place of the hostname** (constraint #6; `ghost`
is fine).

Message requirements:

- `From:` a fixed local identity, e.g. `ghost@localhost`.
- `To:` `$GHOST_RECIPIENT`, read from gitignored `config.local.json`. **Never commit
  it and never log it.**
- `Subject:` `[ghost] <severity> — <sensor>`, e.g. `[ghost] warning — disk`.
- `Message-ID:` `<ULID@ghost.localhost>`, stored in `letter.message_id` so a
  retry cannot double-send.
- `Date:` RFC-5322 with the real local offset.
- Body: plain text, UTF-8, `Content-Type: text/plain; charset=utf-8`. The
  model's prose, then a machine-readable footer block with the raw numbers so the
  operator can check the model's claim against ground truth without opening
  SQLite.

**Operator setup, one time, document it in the sprint's closing notes:** in
Thunderbird, *File → New → Local Folder*, or add the Maildir path directly.
Thunderbird's Maildir support must be enabled —
`mail.serverDefaultStoreContractID` set to
`@mozilla.org/msgstore/maildirstore;1` *before* creating the local account. If it
was created with mbox, the folder will not pick up new files. Verify this early;
it is the most likely source of "the ghost does not work" when the ghost is fine.

---

## 7. The CLI

```
ghost run --once            one wake-up, trigger='manual'
ghost run                   one wake-up, trigger='schedule'  (S2 calls this)
ghost probe disk            run one sensor, print the Reading JSON, store nothing
ghost doctor                check llama-server reachable, thinking-off smoke test,
                            SQLite writable, Maildir present, config.local.json
                            found, GHOST_RECIPIENT set
ghost letters --last 5      list recent letters from the store
```

`ghost doctor` is not a nicety — it is the first thing to run when something is
wrong, and every failure mode in §4 and §6 should have a check in it.

Exit codes: `0` ok, `1` partial (something stored, something failed), `2` failed
before anything was stored, `3` misconfiguration (doctor would have caught it).
S2 depends on these.

---

## 8. Definition of done

- [ ] `go build ./...` produces `ghost.exe` with no cgo
- [ ] `ghost doctor` passes on the operator's machine, including the
      thinking-off smoke test
- [ ] `ghost probe disk` prints real volumes with `used_pct` computed in Go
- [ ] `ghost run --once` writes: 1 `run`, ≥1 `reading`, ≥1 `finding`, 1 `letter`
- [ ] the letter is visible in Thunderbird, correctly threaded, with the raw
      numbers in the footer
- [ ] a second `ghost run --once` does **not** re-send the first letter
- [ ] killing the process mid-run leaves the DB readable and the `run` row marked
      incomplete
- [ ] `grep -rn "exec.Command" .` shows no call whose arguments derive from model
      output
- [ ] `go test ./...` covers: the grammar parser against both productions, the
      void-completion detector, the Maildir atomic-write sequence, and `used_pct`
      arithmetic
- [ ] no hostname, SSID, user path or mail address appears in any committed file

## 9. Explicitly out of scope

Scheduling (S2). More sensors (S3). Simulated fixtures (S4). The admin site (S5).
Any action that changes machine state — S1 only ever reads and reports.
