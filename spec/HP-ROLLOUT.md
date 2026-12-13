# B-G9 · HP Pro Mini production record

13 December 2026. Promote after the full Go and Angular gates pass and
review shows that each Windows machine retains its own hardware policy.
The first live waking is an observation after promotion. No additional
waiting period or trial week is required.

## One application, separate avatars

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

## Installed configuration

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

## First scheduled opportunity

Windows started the first wake on registration. It finished in 106 seconds
with a partial result. Eighteen sensors succeeded. The package inventory
check timed out at 25 seconds. A later standalone listing returned success
in 3.9 seconds. Keep the failed reading and check recurrence next time.
Both reflection and weekly reckoning were accepted on their first attempt,
with reported rates of 8.3 and 5.4 tok/s. The server ran below normal priority.
These individual calls differ from the eight-thread benchmark in workload,
runtime, scheduling and context. Keep the comparison separate.

## Rollback

Disable the Ghost wake task first if it becomes intrusive. Let any current
run finish. Preserve both realms. Check for other clients before stopping
or disabling the dedicated CPU task. Keep the canary for diagnosis. Never
remove the local configuration while scheduled tasks still point here.
That would restore the default laptop profile.
