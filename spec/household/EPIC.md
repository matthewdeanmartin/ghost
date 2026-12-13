# Ghosts in the same house

Proposal for Windows and Linux. [Protocol, access and rollout](PLAN.md) · [Machine profiles](../sprints/S57-laptop.md) · [SER plan](../ser/PLAN.md)

I want to sit at the computer with the good keyboard, open the workhorse's site and see how the build machine is doing. If its Ghost stops checking in, another Ghost should be able to tell me. Sometimes I want one Ghost to ask another, “Are you seeing this too?”

## Three things to try first

1. **Open another computer's site.** Pair two computers once while both are in front of you. From then on, choose a saved shortcut such as **Open Workhorse**. Unlock the viewing computer's key if prompted. Its browser opens a read-only version of the other Ghost's site, clearly labelled with the source and the time of the last reading. No shared house password. Close the session from either end.
2. **Put someone on watch.** Pick the most consistently awake computer from a week of observations. Give it responsibility for one other Ghost during agreed hours. The workhorse can do this with the Go-only profile. A second Ghost can watch the watcher. If neither is awake, nobody can promise an alert.
3. **Ask for a second opinion.** From a finding on the local site, choose a peer, preview the small set of facts that would leave this machine, then ask. The reply sits beside the original finding with its author, evidence and time. Keep disagreements visible. The original Ghost remains responsible for its advice.

These are independent grants. I can let the workhorse watch a laptop without letting it read the laptop's site. I can remove the viewing shortcut's access without interrupting check-ins.

## When another perspective helps

| Situation | Question and minimum evidence | What changes |
| --- | --- | --- |
| A backup seems late | Ask the paired destination whether it recorded a completed receipt for the same opaque job ID and period. | A matching receipt suggests a missing acknowledgement. A missing receipt leaves the backup unverified. Neither result authorizes deletion or a retry. |
| A service appears unavailable | Ask whether another Ghost's existing check of the same configured service succeeded recently. Share the service alias, time window and outcome. | One success narrows the investigation to that client's route or configuration. Two failures justify investigating a shared dependency. No on-demand network probes. |
| A build is using most of memory | Send a short series of available memory, paging and build duration relative to that machine's baseline. Ask a peer to assess whether the slowdown warrants attention. | A peer may suggest waiting for another sample. Preserve the original warning. Never compare raw percentages across dissimilar machines as if capacity were equal. |
| Two Ghosts disagree about notifying me | Give a reviewer the measurements without the first verdict. Ask which fact warrants interrupting me, if any. | Show both reasons. Label a second reading of the same evidence separately from an independent observation. Two copies of one model can share a mistake. |
| The scheduled job stopped but the site still works | Compare a recent check-in with the age of the last successful scheduled run and continuous eligibility. | The watcher can distinguish a stalled job from loss of contact. Either way the owner gets one incident to follow. |

Do not consult another Ghost for arithmetic, a settled rule, an urgent alert that cannot wait, or a question that requires sending personal files. A peer without suitable evidence can say “I don't know.” A peer with no model can still supply a receipt or an observation.

## What a watcher should say

Example with fictional times. “I last heard from Workhorse at 10:15. I was checking the whole time. The reports due at 10:30 and 10:45 still hadn’t arrived by 10:50. I can't tell whether the computer or the connection is unavailable.”

If a fresh report arrives at 10:52, update the same incident with “Contact restored at 10:52. The latest successful scheduled check was at 10:48.” If only the connection recovered, leave the job warning open. Never infer a crash or diagnose sleep from silence.

## Whose memories are these?

For this proposal, resolve the [open diary question](../CONTINUITY.md) by keeping one identity and diary per installation. Each Ghost can remember that it asked for advice and how it used the answer. A peer's statement stays attributed to that peer. It cannot become a local sensor reading, a charter amendment, an approval or an instruction. No shared database, mail account, model server or combined diary.

## Done when

Two paired canaries on different operating systems exchange a check-in and an attributed opinion. The watcher detects a missed check during a covered interval, stays quiet outside it and reports recovery once. A paired user can open the other site's approved views from a saved shortcut. A third computer on the same Wi-Fi gets nothing. Revoking one grant stops that access immediately. With household features disabled, each machine continues its ordinary local work.
