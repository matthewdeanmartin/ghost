# S57 · Laptop schedules and machine profiles

The [review](../LAPTOP-REVIEW.md) describes the starting point. The old run row established that a waking began. A reading established that a sensor answered. Neither established which individual checks were still due. Some other jobs kept clocks in JSON files. The first scheduled run even counted itself, so the daily check for zero prior runs failed.

## What survives a reboot

In Today, expand **Latest job plan**. Each decision in `job_attempt` records the run, job, period, state, reason and timestamps. A sensor starts a row before the call. Its result and the finished receipt share a transaction. At the next locked CLI waking, abandoned attempts become interrupted. The planner uses successful daily receipts and prior completed scheduled runs. It can retry a failed source without repeating its successful neighbors. Manual all-tier inspections and fixture replays use separate periods.

The planner is [Go code](../../src/internal/planner/plan.go). The existing orchestrator still owns the order of effects, approval checks and actual execution. Quiet jobs respect previous JSON clocks, prefer the longest-waiting jobs, and retry a failure after one hour. The deterministic catalogue can work without the model. Filing retains its per-folder cursor. Books retain reading history. Receipts describe these decisions without replacing the specialized records. Separate photo tasks remain outside the Go run.

The admin site samples availability every five minutes while eligible. More than seven minutes between samples breaks continuity. Two full scheduled intervals of continuous availability without a completed schedule justify a warning. With no running site there is no such evidence. Direct task errors remain reportable. Power, permissions and message expiry still use their original policies.

The weekly clock reads delivered weekly letters. Digest attempts have a separate history and a failed compaction can retry after 24 hours without a second letter. Diary selection starts at the previous successful compaction when available. The context limit can still omit older entries, which remain in the diary. A successful fallback letter settles delivery. A pending rendered message survives in the local `outbox` until its stable Maildir file and database record agree. The next locked live run drains it first. Conflicting bytes stop automatic recovery. Keep the local mail and database together.

## Configure a new PC

Use a separate local state directory on each PC. The default under each user's home is sufficient unless that folder is synchronized. Keep production, canary, correspondence, backup destinations and approvals local to the installation. Share public templates and code. Never copy a live configuration into the public repository.

| Local profile | Scheduled model | GPU telemetry | Docker by default |
| --- | --- | --- | --- |
| `lenovo` | Existing Windows logon launcher | NVIDIA | On |
| `local` | Operator supplies a compatible loopback server | Off | Off |
| `go-only` | No scheduled inference | Off | Off |

Existing installations default to `lenovo`. Set the profile before installing tasks on another machine. Merge this into the private `config.local.json` beside the executable for the mini PC.

```json
{
  "machine": { "profile": "go-only", "docker": false }
}
```

`GHOST_PROFILE` overrides the file for experiments. For a permanent installation use the file so scheduled processes see the same choice. A local server uses the existing model configuration, including the intended weight name. Configure local correspondence before using mail. Explicit model experiments still require a server. The profile controls scheduled work and does not install software or disable tasks previously installed by another profile.

## Rollout on the Windows machine

1. Build the UI and executable using the normal operator deployment procedure. Inspect `ghost schedule xml` with the local profile. The wake task now includes a two-minute logon delay and the existing calendar trigger. Adjacent opportunities on the same day coalesce within half an interval. The task cannot wake a sleeping PC.
2. After checking the plan, the operator can refresh registrations with `ghost schedule install` and check `ghost schedule status`. A previous machine profile's independently installed model task needs separate review.
3. Where the photo tasks are already in use, re-register with the existing local options and `scripts/photos.ps1 -Job Install`. Daily imports allow catch-up. The weekly model switch no longer requests catch-up. Keep the operator-owned script and hardware checks on the Lenovo.
4. Check Today after a real scheduled run. A manual canary is useful for reads and mail but bypasses scheduled selection. Look for one successful daily observation, a later deferral and no complaint about the overnight gap.

Linux CI builds the whole Go tree and runs portable tests. Live Windows probes, desktop automation, authentication and installation are outside that Linux support claim.
