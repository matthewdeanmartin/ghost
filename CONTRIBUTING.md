# Contributing

The rules for changing this repo, for people and agents alike. The reasoning
behind the design is in [DESIGN.md](DESIGN.md); orientation for agents is in
[AGENTS.md](AGENTS.md).

## Windows Go builds

Before building or testing on this laptop, create the Go work directory and
set the persistent Go environment from PowerShell.

```powershell
New-Item -ItemType Directory -Force 'E:\github\.gotmp' | Out-Null
go env -w GOTMPDIR=E:\github\.gotmp
go env GOTMPDIR
```

The last command should print `E:\github\.gotmp`. Add that exact folder to
Microsoft Defender Antivirus's folder exclusions in Windows Security under
**Virus & threat protection → Manage settings → Exclusions**. Administrator
access is required. Go creates many short-lived compiler and linker files
there, and real-time scanning of those files can saturate this laptop during
the build.

## Commits

**Never add co-authorship or attribution trailers.** No `Co-Authored-By`, no
`Generated with`, no tool advertising, no emoji sign-off. The operator asked for
this explicitly and permanently:

> "no cosign. No cosign ever"

That applies to commit messages, pull request bodies, issue comments and
anything else that lands in version control, and it overrides any default or
harness-supplied attribution guidance.

Write the message as the author of the change, in plain imperative English. Say
what changed and why. If a claim in the repo is being retracted, say so in the
message; see `d689162` for the form.

## This repository is public

Hardware facts belong here. The harnesses are tuned per machine, and the
measured constants are the whole point of `models/FINDINGS.md`.

The operator's traces do not belong here:

| never commit | where it goes instead |
| --- | --- |
| hostnames, SSIDs, MAC addresses | `$GHOST_STATE`, gitignored |
| user paths (`C:\Users\<name>\...`) | write `%USERPROFILE%\...` |
| mail addresses | `config.local.json`, gitignored |
| live `buddha_nature.md` / `days.md` | `$GHOST_STATE`; only templates are public |
| browsing history | never; `TestHistoryNeverReachesACommit` enforces it |
| recorded fixtures before scrubbing | `ghost fixtures scrub` first |
| model weights (`*.gguf`) | never in git, any repo |

Before any commit that touches docs or fixtures:

```bash
git diff --cached | grep -iE "C:\\Users|AppData|@[a-z0-9.-]+\.(com|net|org)"
```

## Safety rules that are not negotiable

These are load-bearing. Changing one is a design decision, not a refactor. Code
comments cite them as "safety rule #N", so **keep the numbering**.

1. **No model output ever reaches a shell.** This is *the* security boundary, and
   it is auditable: `grep -rn "exec.Command" .` must only show calls whose every
   argument is a compile-time literal. `TestNoShellExecutionOfDynamicArguments`
   has an allowlist that requires a written justification per entry. A GBNF
   grammar is **not** a substitute: `models/FINDINGS.md` §7 documents the
   published retraction, with a counterexample where a constrained model emitted
   a full PowerShell pipeline inside a text field.
2. **No elevation.** If a sensor needs admin, it reports `OK=false` honestly.
3. **Local HTTP binds `127.0.0.1` only.** Never `0.0.0.0`, and there is no
   `--host` flag. The operator uses hotel Wi-Fi. HTTPS on 443 and the same-user
   check (`internal/winauth`) are added on top of the loopback bind, never in
   place of it. No mDNS: it would announce the laptop on every network.
   A headless computer that never leaves the house may be read from the home
   network. Ghost still binds loopback there. A reverse proxy under its own
   account holds the LAN socket, private addresses only, with HTTPS, and Ghost
   checks the password itself (`web.Proxy`), so a proxy set up without one
   serves nobody. See [the Pi guide](deploy/linux/pi/README.md).
4. **The operator performs all uninstalls.** The ghost recommends; it never
   removes, even when an approval says it may.
5. **No internet access for the local model.** No telemetry. A hosted model is
   called only by `internal/advisor`, only in production, only after the operator
   turns it on, and only inside the yearly limit (`store.StartCloud`). Its reply
   is text for Go to check: it gets no tools, no shell and no way to act without
   an approval. See [docs/caretaker.md](docs/caretaker.md).
   Cases, pen pal letters and a short profile of the computer (`hub.Profile`: health,
   backups, services and open ports) may also go to a hub the operator runs
   (`internal/hub`), only when `hub.json` is in the state folder. Go calls out and
   nothing calls in. Text is scrubbed of keys first, and an answer is text to read:
   it can change a case's state and nothing else. See [the hub](hub/README.md).
6. **Never probe the deliberately-vulnerable lab stacks** (`security-lab.yml`,
   `aws-sandbox.yml`) beyond counting whether they run. Never run
   `setup-lan.bat`: it needs admin, opens an inbound firewall hole and sends a
   password unencrypted.
7. **Do not disable `SynTPEnh`** (the operator uses gestures), and do not
   recommend removing Xbox/Gaming Appx packages (unknown OS coupling). Both are
   encoded as named exceptions in code, with the reason in a comment. Do not
   "fix" them.

Also enforced in code: **quiet-time jobs may never delete**
(`TestNothingInThisPackageCanDelete`), and automatic model recovery may only request the fixed Windows task after confirmed connection refusals. See DESIGN.md, “One model, resident”.

## Tests

- Select gates by changed area and risk. Run light checks between sprints
  and heavy checks after epics. Commands, timings and hosted checks are in
  [Choosing quality gates](AGENTS.md#choosing-quality-gates).
- **Verify a guard test in both directions.** Plant the violation, see it
  caught, remove the plant. Three tests in this repo once passed on their first
  run while catching nothing.
- **A text-scanning test will flag its own documentation and its own needle.**
  Strip comments before scanning, assemble needles by concatenation, or parse
  the AST.
- `GHOST_TEST_RESIDENT=1` runs the reflection test against the live model
  instead of a fake.

## Benchmarks and measurement

The lessons in `models/FINDINGS.md` §5 were expensive. Apply them:

- **A void measurement is not a failure.** Empty output with tokens spent means
  the model never answered. Detect it; never score it as wrong.
- **Two runs that agree are the minimum.** One run is an anecdote. Publish the
  median of three for anything throughput-dependent.
- **A grader change silently re-scores your whole history.** Re-grade the
  entire archive on every grader change, not just the run in front of you.
- **Read the answers, not just the score.** A score of 3/10 next to a
  sibling's 9/10 is a bug report about your harness.
- **Normalise before claiming an improvement.** A 29-run window against a
  3-run one is not a comparison.
- **A number is only comparable to one produced by the same weights and the
  same voice.** Both are recorded per run; check them.

## Prompts and checks

**Fairness first, then autonomy, then capability.** Give a model what it needs to
decide, then let it be wrong. A new check on a model's answer needs a comment that
says who is harmed without it. [The table](DESIGN.md#fairness-autonomy-capability)
says what to do instead.

Any change to a prompt, a voice or the charter template is scored against
[spec/PROMPT-RUBRIC.md](spec/PROMPT-RUBRIC.md): the model has a real choice, the
prompt isn't bossy, and there are no sentience tropes either way. A voice is
never edited; a change is a new voice.

## Style

- **Go:** stdlib first, no cgo. **Python:** stdlib only in `models/ghostbench/`.
- Comments explain *why*, and record what was tried and rejected. Several files
  carry "REVERTED, and here is why" notes, and those are the most useful thing in
  them.
- **Prompts are versioned, not edited.** A change of register is a new voice in
  `internal/voice`. The old ones stay byte for byte, so the harness bench can
  re-run them.
- Database columns added after a table shipped go in `store/migrate.go`, not
  only in `schema.sql`. Run `make types` to refresh the Help database diagram (`ui/src/app/pages/schema.json`; group a new table in `database.ts`)
  and API types, then `make types-check` to verify both artifacts.

## The admin site: themes

The site has a design system with six themes (`ui/src/app/design/`):
Workspace (the default), Postbox, Timeline, Taipei Metro, Big Blue (dark)
and Explorer. A page that looks right in one theme can be unreadable in
another. These rules keep every page working in all six:

- **Colour comes only from tokens.** Use the roles in `design/tokens.css`:
  `--ink`, `--dim`, `--surface`, `--panel`, `--line` and `--accent`; the
  status colours `--good`, `--warn`, `--danger` and `--info`, with their
  `-bg` and `-edge` variants; and `--model` and `--tools`. **No hex, rgb()
  or hsl() outside `ui/src/app/design/`.** That covers inline SVG
  `fill`/`stroke` and `style=""` attributes. `make ui-colours` enforces it
  and is part of `make heavy-ui`. Spec files may use literal colours as test
  data.
- **Go-drawn markup carries classes, not colours.** The run map
  (`convmap.go`) marks its nodes and edges with classes, and
  `ui/src/styles.css` colours them from tokens. `TestRunMap` fails on a
  `fill="#…"` or `stroke="#…"`.
- **A new colour is a new token.** Add it to `tokens.css` with a default
  that works on light surfaces. Then check it against Big Blue's dark
  surface, and override it in `appearances.css` if it fails. Text needs
  4.5:1 against the surface it sits on.
- **Status is never colour alone.** A severity or state carries its word
  (`warning`, `waiting for you`) as well as its colour. Some themes recolour
  status, and Taipei Metro inverts it.
- **Layout per theme lives in `appearances.css`, keyed by `[data-theme=…]`.**
  Pages don't branch on the theme. The one exception is the frame
  (`design/frame.html`), which owns navigation.
- **Pages are registered, not hand-linked.** Add a page to `modules.ts`
  and its component to `app.routes.ts`. Every theme's navigation reads that
  registry; a link written into one theme's nav misses the other five.
- **The canary banner shows in every theme.** A theme may restyle
  `.canary` through `--canary-bg` and `--canary-ink`, but never hide it.
- **Look at it in more than one theme.** Before calling a page done, see it
  in Workspace and Big Blue at least, either with the Theme selector in the
  site's header or in Storybook (`npm run storybook` in `ui/`, which serves
  on 127.0.0.1 only, telemetry off). New shared components get a story in
  `ui/stories/`.
- **Storybook is a dev dependency**, recorded in `ui/package.json`
  `allowScripts` like every other dependency. It is never built into
  `ghost.exe`.

## Changing a prompt

Identify the choice Ghost or the worker makes, the fields Go has already
settled, and the consumer of each reply field. New prompt comparisons use
the complete ten-phrasing tone panel on identical evidence and response
constraints. Keep older prompt versions available for replay. Record task
quality and envelope failures separately. See the [prompt
rubric](spec/PROMPT-RUBRIC.md) and [benchmark](spec/HARNESSBENCH.md).
