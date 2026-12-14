# S72 · Fit the most important files first

[S71](S71-backup-destinations.md) · [S72](S72-backup-priority.md) · [S73](S73-password-archives.md) · [S74](S74-offline-restore.md)

1. Apply existing exclusions and explicit selection rules first. A priority never grants permission to copy. Give selected groups a normal default and allow high priority at group or individual level. An excluded category blocks even explicit file inclusions. Clearing the exclusion restores file overrides. Allow a destination to narrow the selection. Show exactly which files qualify locally.
2. Reserve at least 16 MiB plus conservative bounds for metadata, allocation rounding and temporary space. Reuse verified unchanged data within that repository. Assume no compression savings. Capture the complete [S70 continuity set](S70-continuity-restore.md) first. If it cannot fit or verify, stop that destination and preserve the previous generation.
3. For household files process high before normal, oldest outstanding change first with a stable relative path tie break. A high-only drive never fills spare space with normal files. Skip an oversized item and continue within its tier. Hold lower tiers while high items remain outstanding. Preserve existing workload limits and distinguish a batch limit from insufficient space.
4. Recheck free space before each write. Flush, read back and verify before publishing. Never prune history. Report skipped counts, bytes and reasons even when some copies succeed. A partial pass cannot advance a complete coverage receipt.

Exercise a fictional drive with 10 MiB available after continuity, reserve and overhead. Queue high files of 12, 6 and 3 MiB followed by a normal file of 1 MiB. Expect 6 and 3 copied, 12 reported short and 1 outside policy. Repeat with a large readable drive, unchanged files, a shrinking free-space budget and an interrupted publication.
