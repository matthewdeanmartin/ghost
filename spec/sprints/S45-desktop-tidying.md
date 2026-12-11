# S45 — desktop tidying

**Retired.** The extension sorter has been removed. The instructions below describe the historical implementation. Existing moves can still be undone from the Files pages.


PI2. Implemented.

## What

S28's method, applied to the Desktop:

- Moves only. Inside the Desktop only, at most 3 folders deep. It never
  overwrites and never deletes. Every move goes in the undo log, and
  `ghost tidy undo --run` puts it back.
- **Different from Downloads:** what sits on a Desktop is often there on
  purpose. Leave shortcuts (`.lnk`, `.url`) and anything changed in the
  last 14 days. Leave anything the operator has moved back after a tidy:
  an undo is a "no" that lasts.
- Before it acts on its own, the first runs only propose, so the operator
  sees what would move.
- The site's Files module gains a Desktop page, built like Downloads.

## Operation

Open **File system → Desktop** for the current proposed moves, the last scheduled preview, folder counts, recent moves and undo commands. The preview uses the same Go planner and eligibility checks as a scheduled wake. Opening the page leaves the filesystem and daily review counter untouched.

The private `config.local.json` accepts a `desktop` object with `mode` and `dir`. The default is `off`. Set `dir` to the absolute Windows Desktop directory. In PowerShell, `[Environment]::GetFolderPath('DesktopDirectory')` gives its location, including OneDrive redirection. Moves in a synced Desktop propagate to the other devices on that account.

- `preview` shows candidates and reviews them at most once every 24 hours. Files stay in place.
- `auto` allows production to move files after two daily reviews containing eligible files. Pointing it at a different Desktop starts another preview period. Canary always previews. Fixture replays skip the job.
- Go groups loose files by topic and proposes up to 40 per day. Each group needs two eligible files. A successful move reserves that original path permanently, so bringing the file back in Explorer or through Ghost's undo keeps it there. A future file with the same name at that location also stays put.

Moves and reversals use the same no-overwrite operation and journal as Downloads. The history records the area for each move. For a production run, `ghost tidy undo --run RUN_ID --area Desktop --prod` restores only Desktop files. Omit `--area` to restore both areas. Undo continues to work in `off` mode when the original Desktop directory is configured.
