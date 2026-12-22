# Machine profiles

One application, a separate ghost on each computer.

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

## What survives a reboot

In Today, expand **Latest job plan**. Each decision in `job_attempt` records the run, job, period, state, reason and timestamps. A sensor starts a row before the call. Its result and the finished receipt share a transaction. At the next locked CLI waking, abandoned attempts become interrupted. The planner uses successful daily receipts and prior completed scheduled runs. It can retry a failed source without repeating its successful neighbors. Manual all-tier inspections and fixture replays use separate periods.

The planner is [Go code](../src/internal/planner/plan.go). The existing orchestrator still owns the order of effects, approval checks and actual execution. Quiet jobs respect previous JSON clocks, prefer the longest-waiting jobs, and retry a failure after one hour. The deterministic catalogue can work without the model. Filing retains its per-folder cursor. Books retain reading history. Receipts describe these decisions without replacing the specialized records. Separate photo tasks remain outside the Go run.

The admin site samples availability every five minutes while eligible. More than seven minutes between samples breaks continuity. Two full scheduled intervals of continuous availability without a completed schedule justify a warning. With no running site there is no such evidence. Direct task errors remain reportable. Power, permissions and message expiry still use their original policies.

The weekly clock reads delivered weekly letters. Digest attempts have a separate history and a failed compaction can retry after 24 hours without a second letter. Diary selection starts at the previous successful compaction when available. The context limit can still omit older entries, which remain in the diary. A successful fallback letter settles delivery. A pending rendered message survives in the local `outbox` until its stable Maildir file and database record agree. The next locked live run drains it first. Conflicting bytes stop automatic recovery. Keep the local mail and database together.

## Rollout on the Windows machine

1. Build the UI and executable using the normal operator deployment procedure. Inspect `ghost schedule xml` with the local profile. The wake task now includes a two-minute logon delay and the existing calendar trigger. Adjacent opportunities on the same day coalesce within half an interval. The task cannot wake a sleeping PC.
2. After checking the plan, the operator can refresh registrations with `ghost schedule install` and check `ghost schedule status`. A previous machine profile's independently installed model task needs separate review.
3. Where the photo tasks are already in use, re-register with the existing local options and `scripts/photos.ps1 -Job Install`. Daily imports allow catch-up. The weekly model switch no longer requests catch-up. Keep the operator-owned script and hardware checks on the Lenovo.
4. Check Today after a real scheduled run. A manual canary is useful for reads and mail but bypasses scheduled selection. Look for one successful daily observation, a later deferral and no complaint about the overnight gap.

Linux CI builds the whole Go tree and runs portable tests. Live Windows probes, desktop automation, authentication and installation are outside that Linux support claim.

## Worked example: an HP mini PC (B-G9)

### One application, separate avatars

An avatar is a local identity for the continuing Ghost. The machine profile
chooses capabilities independently of its name. Lenovo defaults to Lenovo Ghost
(short name Ghost), its existing sender and GPU launcher. Its D drive exception
lives in `known.lenovo_ignore_volumes`. Only the Lenovo profile inherits it.
A private `known.ignore_volumes` map can give local reasons for skipping
specific drives. JSON null clears inherited exceptions.

The HP uses this section of ignored `config.local.json` beside the executable.
Add the local mail recipient and display name privately.

```json
{
  "machine": {
    "profile": "local",
    "avatar": "B-G9",
    "short_name": "B-G9",
    "model": "HP Pro Mini 400 G9",
    "docker": false
  }
}
```

Keep separate local state, charter, diary, approvals, credentials, mailbox
and slot files. Seed a fresh [charter](../BUDDHA_NATURE.template.md) for
each installation. Existing private charters are left alone. Review any
literal name in them when renaming an avatar. No identity synchronization.
The local admin build captures its own disks. Build on the target machine.
The demo selector switches reviewed hardware snapshots only.

### Installed configuration

- [Granite 4.1 3B Q3_K_S](../models/THREE-WAY.md), CPU b12977, one slot.
  The operator-owned Windows task `B-G9 local model` runs the CPU server
  hidden at interactive logon, limited privileges, duplicate starts ignored,
  no execution limit and three one-minute restart attempts on failure.
  Paths are private. Inspect its action in Task Scheduler to locate the
  executable and weights. Preserve those files during benchmark cleanup.
- Use `-m "<weights>" --host 127.0.0.1 --port 18800 -ngl 0 -t 4 -tb 4 -c 5120 -np 1 -b 512 -ub 128 --jinja --reasoning off --no-webui --offline --slot-save-path "<production state>\run\slots" --cache-reuse 256 --cache-ram 1024`.
  The shared-memory budget is advisory at 33%. The local profile skips
  Lenovo's GPU and container sensors. Ghost does not manage this server.
- Verify `ghost schedule xml` contains only the wake and two sites before
  `ghost schedule install`. The opportunity trigger runs every six hours
  and after logon. Windows can also catch up immediately at registration.
  No wake from sleep. The production and canary sites share the server.
  Check the avatar, profile, model, build and context in each site's
  model dashboard. Mail stays local. No external delivery is configured.

### First scheduled opportunity

Windows started the first wake on registration. It finished in 106 seconds
with a partial result. Eighteen sensors succeeded. The package inventory
check timed out at 25 seconds. A later standalone listing returned success
in 3.9 seconds. Keep the failed reading and check recurrence next time.
Both reflection and weekly reckoning were accepted on their first attempt,
with reported rates of 8.3 and 5.4 tok/s. The server ran below normal priority.
These individual calls differ from the eight-thread benchmark in workload,
runtime, scheduling and context. Keep the comparison separate.

### Rollback

Disable the Ghost wake task first if it becomes intrusive. Let any current
run finish. Preserve both realms. Check for other clients before stopping
or disabling the dedicated CPU task. Keep the canary for diagnosis. Never
remove the local configuration while scheduled tasks still point here.
That would restore the default laptop profile.
