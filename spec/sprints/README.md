# Sprints

The model-selection phase is **closed**. `models/FINDINGS.md` records what was
learned; `models/ghostbench/` is frozen as a permanent artifact. We are no longer
hunting models or improving the bench.

What follows is the build. Each sprint is written to be picked up cold by someone
who has not read the rest of this conversation.

## Decisions already made — do not relitigate these

| decision | choice | why |
| --- | --- | --- |
| **Model** | `MiniCPM5-2B-Q4_K_M` | 9/10 on three runs, 36.5 tok/s, clears the hallucination gate. `--chat-template-kwargs '{"enable_thinking":false}'` is **mandatory** — without it the model returns empty content. |
| **Fallback model** | `granite-4.1-3b-Q3_K_S` | ties on correctness, 2.2× slower, and gets the arithmetic right |
| **Mail delivery** | **Write Maildir directly** | Go writes RFC-5322 files into a Maildir tree; Thunderbird adds it as a Local Folder. No server, no ports, no daemon, no credentials. Cannot send outbound, which the charter forbids anyway. |
| **Scheduler** | **Windows Task Scheduler** | a user-level registered task runs `ghost.exe` on a trigger and the process exits. Survives reboot, no idle RAM, OS handles missed runs, needs no elevation. |
| **Language — tools & scheduled work** | **Go** | single static binary, no runtime to install, trivial to invoke from Task Scheduler |
| **Language — admin site** | **Python backend + Angular frontend** | read-only view over the data store |
| **Data store** | **SQLite** | single file, no server, Go and Python both read it, survives the ghost being killed mid-run |
| **Arithmetic** | **give the model a tool** | small models are bad at maths and model-shopping will not fix it. See S4. |

## Hard constraints — these are safety rules, not preferences

1. **No model output ever reaches a shell.** This is *the* security boundary and
   it is auditable: `grep -rn "exec.Command" .` must only ever show calls with
   literal, in-repo argument lists. A GBNF grammar is **not** a substitute — see
   `FINDINGS.md` §7 for the published retraction.
2. **No elevation.** Every sensor and action must work unelevated. If it needs
   admin, it is a report to the operator, not an action.
3. **Any local HTTP server binds `127.0.0.1` only.** Never `0.0.0.0`.
4. **The operator performs all application uninstalls.** The ghost may recommend;
   it may not remove.
5. **No internet access for the model.** No telemetry, no phone-home.
6. **This repo is public.** Hardware facts belong here. Hostnames, SSIDs, user
   paths, mail addresses and live diary contents do not — they live in
   `$GHOST_STATE` and `config.local.json`, both gitignored.
7. **Never touch the lab's deliberately-vulnerable stacks** (`security-lab.yml`,
   `aws-sandbox.yml`) or run `setup-lan.bat` — it opens an inbound firewall hole
   and sends a password in clear over the LAN.
8. **Do not disable `SynTPEnh`** (the operator uses gestures) and do not remove
   Xbox/Gaming Appx packages (unknown OS coupling).

## Sprint order

| sprint | delivers | status |
| --- | --- | --- |
| [S1](S1-spine.md) | **The spine** — SQLite + one real tool + one Maildir letter, end to end | **done** |
| [S2](S2-scheduler.md) | Task Scheduler registration, run locking, missed-run policy | **done** (task not registered: operator's call) |
| [S3](S3-tools.md) | The tool catalogue — health, lab, laptop management | **done** — 16 sensors; see S3 §8 |
| [S4](S4-simulated-tools.md) | Recorded fixtures + replay, and the calculator tool | next |
| [S5](S5-admin-site.md) | Angular + Python admin site: see what the ghost is up to, and approve things | after S4 |

S1 is first because it is a thin vertical slice: it proves the spine — sensor →
store → model → grammar → letter — before anything gets built wide. Everything
after it plugs into interfaces S1 defines.
