# Household backups and identity recovery

Windows identity backups are the first release. See [S63](sprints/S63-removable-backups.md) and the [S70 source-loss recovery guide](sprints/S70-continuity-restore.md). The goal is to restore a lost computer's useful files and bring back the same named Ghost with its own history. A second Ghost may keep a copy without adopting the first one's memories.

## Household files on Windows

Open **Harness → Backups**. Select a destination by name or choose a connected removable volume. Check the label, free space and protection before confirming. Each drive keeps its own choices, history and schedule. [S71](sprints/S71-backup-destinations.md) describes local suggestions and enrollment. Keep the original recovery material for earlier backups.

| Protection | What it stores | Recovery |
| --- | --- | --- |
| Readable (default) | Ghost and selected household files | Browse files directly, use [S70](sprints/S70-continuity-restore.md) for continuity |
| Identity with recovery key | Ghost only | Save the key at the relative path on the page, follow S70 |
| [Password](sprints/S73-password-archives.md) | Complete changed identity generations and incremental household batches | [Ghost Restore or 7-Zip](sprints/S74-offline-restore.md) |

Readable storage exposes all selected content to anyone holding the drive. Enrollment never converts older data. A suggested password drive refuses readable enrollment. Enter a long unique passphrase twice and keep an independent copy. **Remember for backups** lets Ghost use a Windows user-protected copy on this PC for manual runs. A process running as that account may also have access. Clear the checkbox to enter the passphrase on each manual run. Scheduling requires a remembered passphrase. Turning scheduling off leaves the saved copy available. **Manage passphrase → Forget passphrase and disable scheduled backups** removes it from current settings. Changing the passphrase starts a new generation, invalidates previous coverage for future copies and turns scheduling off. Earlier archives still need their old password.

Choose **Check coverage** on the intended destination. **Approve all suggested** selects the displayed number of suggested names at high priority. Search and status filters affect only the file list. The local model can advise on groups and has no authority to change selections.

Use **Categories** to set one rule across folders for this destination. **Include** covers eligible current and future names, preserving individual exceptions. **Include high** gives those files high priority on a high-only destination. Downloads and likely personal archives still require individual approval. **Exclude** blocks the entire category, even previously approved files. **Use file rules** restores earlier choices. No rule deletes earlier copies.

Scroll to **Files** or search by name, folder or category. Select a filename to include it, exclude it or clear its exception. A replacement at a selected relative name also qualifies.

Choose **High only** to keep normal items off a small drive. **Back up now** verifies Ghost’s identity, then copies new and changed selected files until the scan is complete or the remaining items cannot be copied. A matching identity snapshot is reused. The separate household count tells you how many files were copied and verified during this run. Review deferred files and partial scans before relying on coverage.

You can close the page while the admin site runs the job. Keep the drive attached and the site running. Reload the page to see progress. After an interruption, choose **Back up now** again. Previously committed copies are retained. The live progress message lasts until the next manual run or site restart. Scheduled wake-ups rotate connected eligible drives. Each has a daily identity check and at most hourly household passes.

The inventory scans the Windows known folders, including local redirected folders. Desktop and Documents have a limit of 32,768 entries each and seven directory levels. Pictures has 2,048 entries and two levels. Downloads covers loose files only. The page flags partial scans. Git working trees, bare repositories, recognized software folders, hidden items, links, offline files, installers and unsupported formats are excluded. No filename rule can establish whether an item is unique. **Exclude archives and exports** hides those candidates before selection. Existing copies stay on the drive.

Go compares size and modification time. A same-size edit with a preserved timestamp can escape detection. It streams changed files, checks the source again and verifies the new copy with SHA-256 before publication. It checks the recorded destination size on subsequent connected passes. This does not periodically check for same-size corruption. Each pass attempts up to 24 files and 32 MiB, or one larger file up to 256 MiB, reserving at least 16 MiB of free space. Interrupted transfers can leave incomplete `.pending` files. No previous version is removed.

**Readable family recovery** — open `GhostBackup/<repository>/Files/` and browse the dated folders (UTC). Each contains only files changed in that batch with their ordinary names and folder structure. Look for the newest completed copy of the file you need. Ignore `.pending` files. No Ghost installation or key is required. Identity documents live under `Identity/<generation>/`. To assemble a complete identity use the [restore guide](sprints/S70-continuity-restore.md).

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
