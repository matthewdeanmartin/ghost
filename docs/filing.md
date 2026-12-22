# Filing Downloads and Desktop

The local model proposes where loose files belong. A person approves each group.
How well it does is in the [history](../spec/HISTORY.md#giving-the-model-chores-s27-s28-s31-s45-s47-s49-s50-s52s54-s56).

## Daily review

Set `tidy.enabled` and `tidy.dir` for Downloads. Set `desktop.mode` to
`review` and `desktop.dir` for Desktop. Each area accepts a short
`preference` in the laptop user's own words. Desktop also supports a read-only
`preview`. Canary runs preview both areas. A wake reviews up to five eligible
loose files per area daily and rotates through larger piles and folder examples.
Desktop skips shortcuts and files touched in the last fortnight. Downloads
uses its configured minimum age. Both skip partial downloads.

Ghost sees bounded text or Word excerpts, filenames, and sample members of
existing folders. For other formats it sees filename and size. The short prompt
can choose an existing folder, propose a shared new folder, or leave a file
loose. Each group goes to Approvals. An approved move rechecks the source
fingerprint, preserves the filename and refuses collisions. The Files pages
show the move journal and the undo command. Interactive changes to a proposal,
learning from corrections, image captions and PDF evidence remain open.
