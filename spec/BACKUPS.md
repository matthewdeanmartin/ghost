# Household backups and identity recovery

Windows identity backups are the first release. See [S63](sprints/S63-removable-backups.md). The goal is to restore a lost computer's useful files and bring back the same named Ghost with its own history. A second Ghost may keep a copy without adopting the first one's memories.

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

## Future backup candidate review

When a new application, folder or dataset appears, Go should gather a small local inventory of origin, existing backup coverage, size, churn and regeneration cost. Ghost can use the following rubric to propose a decision and explain uncertainty.

| Question | Suggested outcome |
| --- | --- |
| Is the exact version available again from an installer, package manager, repository or model registry? | Record how to fetch it. Check separately for local settings, licenses and unpushed work. |
| Would rebuilding lose personal edits, originals, history or costly work? | Recommend a separate opt-in set and estimate growth. |
| Is it disposable cache, a temporary export or other ephemeral noise? | Skip if there is a known source for rebuilding it. |
| Is it sensitive, mixed, or difficult to classify? | Ask the operator with a short rationale. Use a separate recovery plan for secrets. |

Show each suggestion once until evidence changes. A human selects new sources. Exclusion from future copies never deletes existing generations. No two-way sync.
