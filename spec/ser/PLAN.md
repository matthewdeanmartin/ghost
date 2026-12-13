# SER delivery plan

[Return to the epic](EPIC.md) · [Contribution rules](../../CONTRIBUTING.md) · [Quality gates](../../AGENTS.md)

Proposed work, in dependency order. SER-1 through SER-4 deliver a usable console canary. SER-5 can begin after SER-1. SER-6 needs both paths. These local identifiers leave the shared sprint numbers free.

## SER-1 · Establish the Linux boundary

The Linux build already compiles. [Live providers](../../src/internal/sensor/providers_other.go) currently return Windows errors. [Profile selection](../../src/internal/config/config.go) defaults to Lenovo and filters only some sensors. Selecting `go-only` alone does not make a Linux waking safe.

- Add a Linux capability report with requested, available and selected checks and a reason for every skip. Start with an explicit private `go-only` profile and Docker disabled. Reject an implicit Lenovo launch on Linux before effects. Apply the same selection to doctor, the planner, expert rules and harness expectations.
- Split the fallback build constraint into non-Windows, non-Linux and add Linux files. Keep the portable payload decoders. Audit calls outside sensor registration for Windows commands, scheduled tasks, quiet jobs, mail and repair paths. Deny unsupported effects before dispatch.
- Prove with table tests that unsupported checks are skipped, denied required reads fail visibly and a missing optional probe creates no finding. Exercise an empty home, temporary state and the separate canary realm. Assert zero model or external requests and unchanged Windows selection.

## SER-2 · Read the workhorse

Collect a bounded sample as the ordinary user. Use Go file reads and system calls. Apply deadlines and store reduced measurements only.

| Question | Source and interpretation | Test |
| --- | --- | --- |
| Is useful work competing for resources? | Sample CPU deltas from `/proc/stat`, runnable load and optional pressure data. Compare with the machine's own idle and build samples. | Busy build with steady memory remains quiet. Handle counter resets and absent pressure files. |
| Is RAM running out? | Read MemAvailable and MemTotal from `/proc/meminfo` and swap deltas from `/proc/vmstat`. Keep Linux overcommit separate from [Windows commit rules](../../src/internal/sensor/memory.go). | Warm file cache, sustained low availability with paging, then recovery. Missing fields stay unknown. |
| Can the next build write files? | Use Statfs on local root, home and state filesystems. Deduplicate by filesystem, use blocks available to this user and measure free inodes when meaningful. | One shared volume, separate home, reserved blocks, inode exhaustion, denied path. |
| Is the machine hot or throttling? | Discover readable hwmon labels and units. Record temperature only where the source is identified. | Unlabelled and missing sensors produce no invented reading. |

Start with observation only. Compare elapsed build time and collector CPU, peak resident memory and I/O over three matched builds with and without collection. Publish sanitized medians and agree on a budget before enabling background work. Tune sustained warnings against these samples, keeping existing absolute free-space preferences. A single hot sample or full swap allocation alone should not generate mail.

**Exit** — A manual canary persists actual Linux readings and a plain summary. Synthetic fixtures prove warning, deduplication and recovery. No changes to the machine being observed.

## SER-3 · Explain the dark screen

Persist a small sample of wall time, boot identity for local equality checks, CLOCK_BOOTTIME and CLOCK_MONOTONIC. Within one boot, the increase in boottime minus the increase in monotonic time estimates time suspended. Allow for sampling jitter. Bound the interval by the two samples. Never invent exact sleep or wake times.

- A changed boot identity starts a new interval. Missing evidence, negative deltas or incompatible samples yield unknown. Wall-clock adjustments alone cannot prove sleep.
- Keep GNOME's configured delays separate from observed events. Use session idle, lock or display events only where available and permitted. A lock alone cannot prove blanking. Never collect keys or mouse movements.
- Test a five-minute idle display with continuous checks, a 42-minute suspend, logout, reboot, a wall-clock jump and collector failure. A sample gap alone must never be labelled sleep. Confirm a real resume before calling this measured.

## SER-4 · Schedule one useful check after resume

Provide reviewable systemd user service and timer templates. Use a single foreground oneshot with explicit working directory, private state, profile, canary realm and restrictive umask. Schedule while signed in, with a short login delay and no wake request. Keep the timer independent of the admin site. Do not install or enable units during builds.

Use a calendar timer with coalesced catch-up and the existing [run lock](../../src/internal/runlock/open_other.go), [planner](../../src/internal/planner/plan.go) and [job receipts](../sprints/S57-laptop.md). Verify scheduled selection in canary explicitly. Manual `run --once` bypasses it. If needed, add a tested scheduled canary entry point before enabling the timer. A missed night should produce one opportunity, with completed daily jobs deferred. Keep interrupted attempts retryable.

Retain the independent five-minute availability witness and seven-minute continuity break from S57. Before the protected site exists, use a separate user sampler or report availability unknown. The scheduled job cannot witness its own absence. Require two full eligible intervals before warning about silence. Surface explicit service failures separately.

**Exit** — Verify unit syntax, ordinary login, simultaneous manual run, interruption, logout, resume and two missed eligible intervals. Disabling the canary timer and sampler stops future work and preserves all state.

## SER-5 · Protect the local site

[Peer checks](../../src/internal/web/peer_other.go) currently refuse service with same-user protection on Linux. Keep that refusal until a Linux implementation can prove the peer owns the connecting socket. Review an exact loopback TCP tuple lookup with kernel socket diagnostics and UID comparison. Reject ambiguous, expired or inaccessible results. Test connection reuse, concurrent clients and different users on a controlled test host. Apply the boundary to the post office too, or leave it disabled.

Keep the listener on 127.0.0.1 and preserve existing request protections. Do not ship a bypass. If the environment cannot support reliable attribution, retain the console milestone and leave the site blocked.

## SER-6 · Make Today easy to read

Reuse Today and its latest job plan. Add last successful check, gap evidence and the next useful action above detailed charts. Keep the canary banner visible. Provide large labelled controls, visible focus and a short tab order. Avoid hover-only evidence and colour-only status. Show unavailable sensors as text outside the warning count.

Check all six themes, including Workspace and Big Blue, at 1080p and 200% zoom. Test a 960 CSS pixel viewport, pointer-only and keyboard-only paths. Require no horizontal scrolling for the summary. Add fictional demo responses and regenerate API types with `make types` if the contract changes.

## Verification and rollout

1. Land Linux-specific files and synthetic tests first. Coordinate small shared edits to build tags, dispatch, API and Today with the other branches. Avoid global renumbering and generated churn.
2. Run targeted `make light-go` checks for changed packages and callers, root guards, `make types-check` and affected Angular specs. Extend portable CI for Linux providers and scheduling. Keep the Windows heavy Go job and run the heavy UI suite with browser smoke before release.
3. Run the [acceptance trial](EPIC.md#acceptance) in isolated canary state. Keep a private log of expected versus observed events. Publish only aggregated results. On false alarms, excess load or uncertain ownership, stop the affected user units, retain evidence and return to manual observation.
4. Document installation, status, disablement and recovery before proposing production. Keep Windows deployment instructions intact.

## Optional experiment after acceptance

Only with a separately requested model experiment, evaluate an operator-managed loopback server under the existing `local` profile. Compare CPU and Radeon Vulkan on the same prompt and context, idle and during builds. Record latency, throughput, available memory, paging, build slowdown and failed generations. Follow the [measurement rules](../../CONTRIBUTING.md#benchmarks-and-measurement). Leave the Lenovo context and cache settings on the Lenovo. Retain `go-only` if the cost or stability is unacceptable.
