# Household backups and identity recovery

Windows identity backups are the first release. See [S63](sprints/S63-removable-backups.md) and the [S70 source-loss recovery guide](sprints/S70-continuity-restore.md). The goal is to restore a lost computer's useful files and bring back the same named Ghost with its own history. A second Ghost may keep a copy without adopting the first one's memories.

## Household files on Windows

New enrollment defaults to readable files. Anyone with the drive can read them. An encrypted identity repository remains encrypted and cannot receive plaintext household copies. Existing media is never converted. Select the format once, before enrollment. The earlier private prototype still requires its own secret.

In **Harness → Backups**, choose **Check coverage** for a local inventory without copying. Enroll a removable drive to select individual files or future members of a group. Individual choices override group defaults. Downloads and likely personal archives always need individual selection. The selector follows a relative filename, so a replacement at that name also qualifies. **Copy next batch** runs one bounded pass. Enabling scheduled backups permits both daily identity capture and household passes on eligible production wakes, at most hourly. No new background service runs.

**Exclude archives and exports** applies on this machine before grouping, recommendations or earlier selections. It skips all supported archive formats and names suggesting exports, takeouts or unpacked archives. Existing copies stay on the drive. Restoring the previous policy also restores earlier selections.

The inventory checks Windows known folders, including redirected folders. It looks at loose Downloads and descends two levels under Desktop, Documents and Pictures. Each root has a 2,048-entry limit. The page reports incomplete scans. Hidden, offline and linked items, web asset folders, unsupported extensions, installers, disk images, generic archives and obvious software bundles stay outside the candidate list. Names suggesting personal archives can enter review. A name alone cannot prove uniqueness or identify all sensitive material. Review the list locally. Selections and coverage stay in the machine's state directory.

Go compares size and modification time. A same-size edit with a preserved timestamp can escape detection. It streams changed files, checks the source again and verifies the new copy with SHA-256 before publication. It checks the recorded destination size on subsequent connected passes. This does not periodically check for same-size corruption. Each pass attempts up to 24 files and 32 MiB, or one larger file up to 256 MiB, reserving 16 MiB of free space. Interrupted transfers can leave incomplete `.pending` files. No previous version is removed.

**Family recovery** — open `GhostBackup/<repository>/Files/` and browse the dated folders (UTC). Each contains only files changed in that batch with their ordinary names and folder structure. Look for the newest completed copy of the file you need. Ignore `.pending` files. No Ghost installation or key is required. Identity documents live under `Identity/<generation>/`. To assemble a complete identity use the [restore guide](sprints/S70-continuity-restore.md).

## What deserves a copy

1. Each avatar's continuity set includes `buddha_nature.md`, `days.md`, `digest.md` and `digests.md` when present. Keep the source avatar and a stable installation ID with every generation. Surface a missing charter or diary before accepting a backup. This complements the existing optional [private Git history](sprints/S32-backup-the-self.md).
2. Add a separate, versioned export of outstanding reminders, workflow memory and operator preferences after the file restore works. The existing text files alone cannot recover these. Exclude credentials, approvals, outbound mail queues and executable instructions. Do not copy a live SQLite file or silently expand S32's scope.
3. Offer selected personal folders as independent opt-in sets. Show their estimated sizes and daily change volume before recommending a drive. Skip model weights, rebuildable caches, repositories and unselected folders by default. Preserve manual selections per machine.

## Delivery order

- **S63 · Removable copies.** One machine, one enrolled volume, encrypted incremental snapshots, verified receipts and a scratch restore. Windows first with a portable manifest for AlmaLinux.
- **Memory recovery.** Export a consistent, reviewed subset of Ghost state. Restore to a canary with delivery, model access, scheduling and repairs disabled. Compare the charter, last diary entry, digests and open questions with a synthetic source. A restored reminder can be reconsidered. It cannot revive an approval.
- **Second custody.** Use the [household pairing design](household/PLAN.md) with separate grants to deposit and recover encrypted snapshots. Each direction requires explicit enrollment. Assign separate quotas and namespaces per sender. Stop accepting new copies when full and keep all existing versions. Peers store opaque bytes and authenticated manifests. Only the owner holds the decryption secret and an independently recoverable copy of it. Peers cannot browse another Ghost's memory or instruct it. Verify a received generation by reading it back. Distinguish remote possession from successful decryption and restore. Reject stale, corrupt and replayed receipts.
- **Disaster rehearsal.** Simulate loss of the source and its local secrets. Recover from USB and separately from a peer on a clean machine. Preserve installation identity, require an operator to select the active writer, and keep the previous instance offline until reconciled. Never merge diaries or start two writers automatically.

## Failure model

A permanently attached thumb drive is convenient for changing text files. It shares risks with the host. Keep a rotated, disconnected or independently protected copy as well. A peer on the same premises does not cover loss of the household. Ghost never deletes a backup. A sender cannot remove peer copies. Recovery and activation are separate operator decisions. A missed opportunity while machines sleep creates no backlog of duplicate copies. The next opportunity tries the latest state.

Use local records for capacity and receipts. Public demos and tests use fictional data. Never publish filenames, private contents, repository credentials, volume identifiers or recovery material.

## Backup candidate review

Go presents one uncovered group to the idle local model per eligible pass, prioritizing personal records, exports and editable work. The model sees only the known folder label, category, file count, size and coverage total. It can suggest protect, ask or replaceable. It receives no filenames, file contents or write privileges. A saved verdict is reused while group metadata and coverage are unchanged. Future work can broaden discovery beyond these folders.

| Question | Suggested outcome |
| --- | --- |
| Is the exact version available again from an installer, package manager, repository or model registry? | Record how to fetch it. Check separately for local settings, licenses and unpushed work. |
| Would rebuilding lose personal edits, originals, history or costly work? | Recommend a separate opt-in set and estimate growth. |
| Is it disposable cache, a temporary export or other ephemeral noise? | Skip if there is a known source for rebuilding it. |
| Is it sensitive, mixed, or difficult to classify? | Ask the operator with a short rationale. Use a separate recovery plan for secrets. |

Keep the suggestion on the coverage page until evidence changes. A human selects new sources. Exclusion from future copies never deletes existing generations. No two-way sync.
