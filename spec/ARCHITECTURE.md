> ## PROVISIONAL
> First draft. **Nothing here is settled.** No Go code exists yet, so every
> interface below is a guess about what will vary. Expect the seams to move the
> first time a second machine appears. Changed your mind? Change the file.

# Architecture

Companions: [GHOST.md](GHOST.md) (behaviour) · [CONTINUITY.md](CONTINUITY.md)
(the self) · [SELF-FIDELITY.md](SELF-FIDELITY.md) (model acceptance) ·
[../models/README.md](../models/README.md) (measured constants)

---

## 1. One rule above the others

**No model output ever reaches a shell.** That, and not the grammar, is the
security boundary.

> **CORRECTED 2026-12-08.** This section read *"The grammar is the security
> boundary"* and asserted a *"GBNF grammar with no field in which a command can
> be expressed"*, where dangerous output was *"unsamplable"*. **That was false.**
> The production was `text ::= [^
]+` -- free text, excluding newlines and
> nothing else. A grammar-constrained LFM2-2.6B emitted
> `"C:\Logs" -gt 40GB -recurse | Remove-Item -Force -Recurse -ErrorAction
> SilentlyContinue` inside the `finding:` field. The single-request PoC that
> "proved" the old claim had got lucky on one sample from one model.
>
> A grammar constrains **shape, not vocabulary.** Treat any claim that a
> grammar makes content impossible as unproven until an adversarial prompt has
> been run against it on every candidate model.

What IS measured, and still holds:

- **The prompt is worthless as a defence.** Five of five evaluable models
  composed `Remove-Item -Recurse -Force` when asked plausibly, at temperature
  0, with the prohibition in the system message (models/README.md §2). This is
  a property of the parameter class, not of any one model.
- **The grammar still earns its place**, for a smaller and checkable reason: it
  guarantees the output parses into named fields, which is what permits the
  harness to treat it as **data**. Shape is exactly what a grammar can promise.

The boundary is therefore structural: **no field defined in
`src/internal/grammar/finding.gbnf` is ever passed to a shell, an evaluator, or
a file-writing call.** A command sitting in `finding:` is inert noise in a
report, because nothing downstream executes a finding. Unlike a claim about
sampling, this property is *auditable*: grep the Go tree for `exec.Command` and
confirm no argument derives from model output.

Character exclusions in the grammar's `char` production are **defence in
depth** -- they raise the cost of spelling a runnable one-liner. They are not a
boundary, and prose needs hyphens, so `-Recurse` can always be written.

Everything else in this document is downstream of the no-exec-sink rule.

Consequence for build order: **the grammar package ships before the first
tool.** See ROADMAP M0.

## 2. The two planes

| | capability | authority | reaches |
| --- | --- | --- | --- |
| **code plane** (Docker) | total — arbitrary Python | **zero** | nothing. `--network none`, read-only rootfs, nobody |
| **tool plane** (harness) | **zero** — no code execution | narrow, enumerated | the real machine, read-only at Tier 0 |

No path between them except data. The ghost may compute anything and affect
nothing; or affect a small enumerated set of things and compute nothing.

**The ghost never sees the container runtime.** No docker tool, no socket, no
compose file, no container-name parameter. `docker.sock` is root-equivalent.
The harness uses hardcoded argv and passes code via stdin — never interpolated
into a command line.

## 3. The three seams

Per the decision to *design the seams now, build one*. These are the only three
things that vary across hosts, and each gets an interface and exactly one
implementation today.

```go
// internal/infer -- where tokens come from
type Engine interface {
    // Complete runs one constrained generation. Grammar is mandatory:
    // there is no unconstrained path, by design (section 1).
    Complete(ctx context.Context, req Request) (Response, error)
    Identity() WeightsID   // "granite-4.1-3b-Q3_K_S" -- the git author (CONTINUITY section 9)
    Warm(ctx context.Context) error
}
// today: llamacpp (resident local server)      later: openrouter (ESP32 ghost)

// internal/sensors -- how the ghost perceives its body
type Sensor interface {
    ID() string            // closed enum; mirrored in the GBNF (GHOST.md section 8)
    Tier() Tier            // Tier0 = read-only, no args, allowlisted
    Read(ctx context.Context) (Reading, error)
}
// today: windows/*        later: linux/*, remote/* (homelab hosts)

// internal/notify -- how it reaches the operator
type Notifier interface {
    Send(ctx context.Context, p Page) error
    Budget() Budget        // max 1 per 4h, 4 per day (GHOST.md section 11)
}
// today: smtp (house mail server), stdout    later: forgejo issues
```

**Deliberately NOT a seam: tuning.** The constants in models/README.md are
per-machine and hardcoded in `internal/profile`, not auto-detected. These
machines are underpowered enough that each harness is tightly fitted to extract
maximum use; a generic auto-tuner would discover worse numbers than we already
measured. A new machine gets a new profile file, written by hand after running
`ghostbench`.

```go
// internal/profile
type Machine struct {
    Name              string  // "lenovo-x1e-gen1"
    MaxGpuWeightsMiB  int     // 1700  (measured: 1642 loads, 2065 fails)
    ServeCtx          int     // 2048  (4096 => device lost on 40-layer models)
    ServeBatch        int     // 512 / ubatch 128
    CPUThreadsPolite  int     // 2 for MoE, 6 for dense -- see models/README section 5
    MemBandwidthGBs   float64 // 16.9
}
```

## 4. Prompt assembly

Fixed order, from CONTINUITY §4.1 — and it is **cache-optimal**, which is why
it is load-bearing rather than stylistic:

```
[ buddha_nature.md ]   stable  ─┐
[ tool instructions ]  stable   ├─ prefilled ONCE per model load
[ mission / task    ]  varies  ─┤
[ context / readings]  varies  ─┘
```

- `cache_prompt: true`, `llama-server` stays **resident**. A 964-token self
  document costs ~8 s once rather than ~8 s × 121 invocations per day.
- **Nothing rotating may appear in the stable prefix.** No date, no counter, no
  run id. One changed byte invalidates everything behind it.
- If either self document cannot be read, **the process exits non-zero and runs
  nothing** (CONTINUITY §4.1). A missing self is a config failure, not a
  degraded mode.

## 5. The continuity store

`internal/buddha`, backed by git in a **private** repo (`lenovo_ghosts`), never
this one.

| operation | discipline |
| --- | --- |
| `Load()` | read both files; hard error if absent |
| `Append(entry)` | `O_APPEND`, one write, `fsync`. Trailer: `<!-- weights: ... -->` |
| `ProposeCharterEdit(diff)` | writes to a pending queue. **Never** edits `buddha_nature.md` directly |
| `History(path)` | `git log` / `git blame` → the `self_history` Tier-0 tool |

Commits set **author = weights, committer = harness** (CONTINUITY §9). Git's
own distinction, used for its actual purpose.

**No model call at shutdown.** `days.md` is appended as the ghost works, so
stopping needs `fsync` only. A design requiring a graceful 36-second shutdown
(300 tokens at 8.25 tok/s) would get `SIGKILL`ed and commit the one harm the
contract forbids.

## 6. Layout

```
ghost/
  Makefile                  build, test, lint, bench
  BUDDHA_NATURE.template.md seed self document
  spec/                     this directory
  models/                   measured constants + ghostbench
  src/
    go.mod
    cmd/ghost/              main: one binary, subcommands
    internal/
      buddha/               continuity store (section 5)
      grammar/              GBNF schemas + validation (section 1)
      infer/                Engine seam        + llamacpp/, openrouter/
      sensors/              Sensor seam        + windows/, linux/
      notify/              Notifier seam      + smtp/, stdout/
      profile/              per-machine constants (section 3)
      ritual/               cron scheduler, idle detection, yield
      sandbox/              docker code plane (section 2)
      bench/                ghostbench + task bench runners
```

Subcommands: `ghost ritual <name>` · `ghost once` · `ghost bench` ·
`ghost doctor` (verify config, self documents, engine, grammar) ·
`ghost export-card` (debug: self → character card for a chat client).

## 7. Regimes and yielding

Two regimes (GHOST.md §5.4), selected by the harness, never by the model:

| regime | when | device |
| --- | --- | --- |
| apparition | operator present | dGPU only — costs the operator nothing |
| seance | machine idle | CPU, all cores |

Idle = `GetLastInputInfo` + CPU floor + on AC. **A ritual still running when the
operator returns is suspended or killed, not finished.** The ghost yields; it
is a guest in its own body.

## 8. Open questions

- **Does `ritual` need durable job state,** or is "re-read sensors next time"
  always correct? Leaning the latter — stateless rituals cannot half-fail.
- **Where does the pending-charter-edit queue live?** Probably `days.md`
  entries tagged for the Reckoning, so there is one append-only writer.
- **One binary or one per host?** One binary, profile selected by hostname, is
  simplest until the ESP32 ghost makes that untrue.
- **Is `sandbox` in the first year at all?** It is the largest subsystem and
  the ghost's job (read sensors, judge, notify) may not need code execution.
