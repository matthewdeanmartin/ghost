# S2 — The scheduler

**Goal:** the ghost wakes on its own, reliably, without holding RAM all day, and
cannot trample itself.

**Done when:** the operator closes the laptop lid at night, opens it the next
morning, and finds exactly one new letter — not zero, and not four.

**Depends on:** S1 (needs `ghost run` and its exit codes).

---

## 1. Why Task Scheduler and not a resident service

A registered task runs `ghost.exe run` on a trigger and the process exits. The OS
owns the timing, survives reboot, and costs nothing when idle. A resident Go
service would hold a model-sized working set all day to do five minutes of work.

The ghost's cadence is "a few times a day", which is squarely Task Scheduler
territory. Revisit only if sub-minute cadence is ever needed, which the charter
does not want.

---

## 2. Registration

`ghost schedule install` emits and registers the task. Use `schtasks.exe` with a
literal, in-repo XML definition — **not** a string built from anything dynamic
(constraint #1).

Required settings, each for a reason:

| setting | value | why |
| --- | --- | --- |
| run level | **least privilege** | constraint #2, no elevation ever |
| trigger | daily, repeat every N hours | N from `config.json`, default 6 |
| `StartWhenAvailable` | **true** | laptop sleeps; this is what runs a missed task on wake |
| `DisallowStartIfOnBatteries` | **true** by default | do not burn the operator's battery in a cafe; overridable in config |
| `StopIfGoingOnBatteries` | true | same |
| `ExecutionTimeLimit` | 30 minutes | a wedged llama-server must not leave a task running forever |
| `MultipleInstances` | `IgnoreNew` | belt to the lockfile's braces |
| `WakeToRun` | **false** | the ghost does not wake a sleeping laptop; it waits |
| user context | the operator's own account, **interactive, no stored password** | avoids storing a credential; task runs only when logged on, which is correct for a personal machine |

`ghost schedule status` prints the registered trigger, last run time, last result.
`ghost schedule remove` unregisters. Both read through `schtasks /query /xml`.

**Do not** use `/RU SYSTEM` or store a password. If the operator is not logged on,
the ghost should not run — it has nothing useful to say about a machine nobody is
using, and running as SYSTEM violates constraint #2 in spirit.

---

## 3. Run locking

Two ghosts running at once would double-send letters and interleave writes.

Take an exclusive lock on `$GHOST_STATE/run/ghost.lock` using
`CreateFileW` with `dwShareMode = 0`, or `syscall.Flock` equivalent via
`LockFileEx`. **Do not** implement the lock as "a file exists" — a crashed ghost
leaves that file behind forever and the ghost never runs again. An OS-held handle
is released on process death, including a kill.

On failing to acquire: exit `0` with a log line saying a run is in progress. Not
an error — the OS retried, that is normal.

---

## 4. Missed runs and catch-up

A laptop that was closed for three days should not produce three days of letters
on wake. `StartWhenAvailable` fires **one** catch-up run; that is the desired
behaviour and the trigger is recorded as `trigger='catchup'`.

The catch-up run should mention the gap, because a gap is itself a fact about the
machine — "nothing observed for 62 hours" is useful context for a disk that grew.
Pull the last `run.started_at` from SQLite and put the interval in the prompt.

**Do not** attempt to reconstruct the missed intervals. There is no data for them;
inventing coverage is exactly the confabulation the model is gated against, and
the harness should not model that behaviour either.

---

## 5. Observability

The ghost runs unattended, so failures must be visible without a debugger.

- Append a line per run to `$GHOST_STATE/run/ghost.log`, rotated at 5 MB,
  keeping 3 files. Plain text, one line per event, RFC3339 timestamps.
- Every run writes its `run` row **before** doing work and updates `outcome` at
  the end, so a crashed run is visible as `outcome IS NULL`.
- `ghost doctor` gains a check: "last successful run was N hours ago", warning
  past 2× the configured interval. This is how a silently broken scheduler gets
  noticed.
- Task Scheduler's own `LastTaskResult` surfaces S1's exit codes, which is why
  those codes are specified rather than always-zero.

---

## 6. Definition of done

- [ ] `ghost schedule install` registers an unelevated task from literal XML
- [ ] `ghost schedule status` shows trigger, last run, last result
- [ ] sleeping through a scheduled slot produces exactly **one** catch-up run on
      wake, recorded as `trigger='catchup'`
- [ ] the catch-up letter mentions the observation gap
- [ ] two concurrent `ghost run` invocations: one works, one exits 0 quietly
- [ ] `taskkill /F` mid-run releases the lock; the next run proceeds
- [ ] a run with llama-server stopped exits non-zero, logs clearly, writes a
      `run` row with `outcome='failed'`, and sends no letter
- [ ] on battery, the task does not start (with the default config)
- [ ] `ghost schedule remove` leaves no trace in Task Scheduler

## 7. Out of scope

Sub-hourly cadence. Waking a sleeping machine. Running when logged off. Any
reaction to the *content* of a finding — escalation policy is a later concern.
