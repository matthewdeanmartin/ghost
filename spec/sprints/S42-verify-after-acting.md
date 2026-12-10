# S42 — checking the result after acting

PI2. Claude. Planned and built 2026-12-10.

## Why

The ghost now acts on its own. It restarts a hung Docker Desktop (S35) and
tidies Downloads (S28), and on approval it starts Docker or brings Immich
back (S26, S27). Its letter says "the next wake-up will say whether the
engine came back", but until now no code did that. An action whose result
nobody checks is a guess. And a restart that does not work, repeated every
12 hours, is the loop the operator warned about: "at worst, the bot always
reboots."

## The rule

**The wake-up after an action reads the sensor the action was meant to
change, and says whether it worked.** Go decides; no model is asked.

| Action | Sensor | Worked when | Failed when |
|---|---|---|---|
| `restart_docker_desktop` | `docker_desktop` | the engine answers | the app is down, or up with no engine |
| `start_docker` | `docker_state` | Docker is available and its daemon is up | it is not |
| `restart_immich` | `immich` | all three containers run and the server answers | otherwise |
| `docker_prune_build_cache` | `docker_disk` | under 0.1 GB of build cache is reclaimable | more is |

- **Which actions:** those whose done note says they were carried out (not
  `refused…` or `not needed…`), done **before this wake-up began** and
  within the last 24 hours, with no verdict yet.
- **Wait for the reading.** Some sensors don't run every wake-up. An action
  with no reading of its sensor waits for the next one. After 24 hours with
  none, the verdict is `unknown`: "no reading came in the day after".
- **Recorded once,** append-only, in table `action_check(proposal_id
  UNIQUE, run_id, verdict CHECK IN ('worked','failed','unknown'), evidence,
  checked_at)`.
- **Said as a finding.** A verdict becomes a finding of rule
  `outcome.<action>` on the action's sensor. `worked` is info and `failed`
  is a warning, and the finding's text names the action, when it was done
  and the evidence. So it reaches the letter, News on the overview, the
  sensor's page, and the reflection's facts, which feed the diary.
- **A failed restart stops the next one.** If the latest
  `restart_docker_desktop` failed and the engine has not answered since, the
  ghost does not restart Docker Desktop again. The letter says: `. I
  restarted Docker Desktop at {time} and the engine did not come back, so I
  won't restart it again; this one is yours`. The engine answering once
  clears it.

## The site

- Overview, "Done by the ghost": each item shows its result after the
  action, `worked`, `did not work` or `can't tell`, with the evidence. Until
  then it shows `checked at the next wake-up`.
- Docker, "What the ghost did": the same words on each action.

## Tests

- Each action's verdict from synthetic readings: worked, failed, and no
  reading (waits, then `unknown` after 24 hours).
- An action done during this run is not checked in this run.
- A verdict is recorded once; the table refuses update and delete.
- A failed restart blocks the next autonomous restart; an engine reading of
  `ok` after the check clears the block.
- The API carries the outcome on `did` and on Docker actions.
