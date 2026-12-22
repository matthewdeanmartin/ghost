# Household backups and identity recovery

Windows identity backups are the first release. See [Enroll a drive](#enroll-a-drive) and [Restore](#restore). The goal is to restore a lost computer's useful files and bring back the same named Ghost with its own history. A second Ghost may keep a copy without adopting the first one's memories.

## Household files on Windows

Open **Harness → Backups**. Select a destination by name or choose a connected removable volume. Check the label, free space and protection before confirming. Each drive keeps its own choices, history and schedule. [Suggested destinations](#suggested-destinations) describes local suggestions. Keep the original recovery material for earlier backups.

| Protection | What it stores | Recovery |
| --- | --- | --- |
| Readable (default) | Ghost and selected household files | Browse files directly, use [Restore](#restore) for continuity |
| Identity with recovery key | Ghost only | Save the key at the relative path on the page, follow [Restore](#encrypted-recovery-when-the-original-pc-is-gone) |
| [Password](#password-archives) | Complete changed identity generations and incremental household batches | [Ghost Restore or 7-Zip](#password-archives-on-a-new-computer) |

Readable storage exposes all selected content to anyone holding the drive. Enrollment never converts older data. A suggested password drive refuses readable enrollment. Enter a long unique passphrase twice and keep an independent copy. **Remember for backups** lets Ghost use a Windows user-protected copy on this PC for manual runs. A process running as that account may also have access. Clear the checkbox to enter the passphrase on each manual run. Scheduling requires a remembered passphrase. Turning scheduling off leaves the saved copy available. **Manage passphrase → Forget passphrase and disable scheduled backups** removes it from current settings. Changing the passphrase starts a new generation, invalidates previous coverage for future copies and turns scheduling off. Earlier archives still need their old password.

Choose **Check coverage** on the intended destination. **Approve all suggested** selects the displayed number of suggested names at high priority. Search and status filters affect only the file list. The local model can advise on groups and has no authority to change selections.

Use **Categories** to set one rule across folders for this destination. **Include** covers eligible current and future names, preserving individual exceptions. **Include high** gives those files high priority on a high-only destination. Downloads and likely personal archives still require individual approval. **Exclude** blocks the entire category, even previously approved files. **Use file rules** restores earlier choices. No rule deletes earlier copies.

Scroll to **Files** or search by name, folder or category. Select a filename to include it, exclude it or clear its exception. A replacement at a selected relative name also qualifies.

Choose **High only** to keep normal items off a small drive. **Back up now** verifies Ghost’s identity, then copies new and changed selected files until the scan is complete or the remaining items cannot be copied. A matching identity snapshot is reused. The separate household count tells you how many files were copied and verified during this run. Review deferred files and partial scans before relying on coverage.

You can close the page while the admin site runs the job. Keep the drive attached and the site running. Reload the page to see progress. After an interruption, choose **Back up now** again. Previously committed copies are retained. The live progress message lasts until the next manual run or site restart. Scheduled wake-ups rotate connected eligible drives. Each has a daily identity check and at most hourly household passes.

The inventory scans the Windows known folders, including local redirected folders. Desktop and Documents have a limit of 32,768 entries each and seven directory levels. Pictures has 2,048 entries and two levels. Downloads covers loose files only. The page flags partial scans. Git working trees, bare repositories, recognized software folders, hidden items, links, offline files, installers and unsupported formats are excluded. No filename rule can establish whether an item is unique. **Exclude archives and exports** hides those candidates before selection. Existing copies stay on the drive.

Go compares size and modification time. A same-size edit with a preserved timestamp can escape detection. It streams changed files, checks the source again and verifies the new copy with SHA-256 before publication. It checks the recorded destination size on subsequent connected passes. This does not periodically check for same-size corruption. Each pass attempts up to 24 files and 32 MiB, or one larger file up to 256 MiB, reserving at least 16 MiB of free space. Interrupted transfers can leave incomplete `.pending` files. No previous version is removed.

**Readable family recovery** — open `GhostBackup/<repository>/Files/` and browse the dated folders (UTC). Each contains only files changed in that batch with their ordinary names and folder structure. Look for the newest completed copy of the file you need. Ignore `.pending` files. No Ghost installation or key is required. Identity documents live under `Identity/<generation>/`. To assemble a complete identity use the [restore guide](#restore).

## What deserves a copy

1. Each avatar's continuity set includes `buddha_nature.md`, `days.md`, `digest.md` and `digests.md` when present. Keep the source avatar and a stable installation ID with every generation. Surface a missing charter or diary before accepting a backup. This complements the existing optional private Git history (`backup` in the local configuration).
2. Add a separate, versioned export of outstanding reminders, workflow memory and operator preferences after the file restore works. The existing text files alone cannot recover these. Exclude credentials, approvals, outbound mail queues and executable instructions. Do not copy a live SQLite file or silently expand S32's scope.
3. Offer selected personal folders as independent opt-in sets. Show their estimated sizes and daily change volume before recommending a drive. Skip model weights, rebuildable caches, repositories and unselected folders by default. Preserve manual selections per machine.

## Enroll a drive

1. In **Harness → Backups**, refresh and confirm a removable volume. The list uses the Windows removable drive classification. A USB disk that presents as fixed will be absent. Enrollment never formats media. It pairs the volume serial and repository marker with a random repository ID. Readable copies are the default. Encryption is optional for identity snapshots. See [household backups](#household-files-on-windows).
2. For encrypted enrollment only, save a separate, private copy of `identity-recovery.key` from the state directory shown by **Harness → Storage**. Keep that file away from this computer and its backup medium. Losing both copies makes recovery impossible. The web API never returns the key.
3. Choose **Back up Ghost and verify**. Check the result and snapshot ID. The charter and diary are required. Digests join when available. A formerly captured file going missing, an empty file, a link or a file above 32 MiB blocks publication. A snapshot also carries a versioned export of garden history, diary dates and open reminders. The raw database, credentials, mail and personal folders stay excluded.
4. Optionally enable daily checks. An eligible scheduled waking after a successful check on a previous local day tries once. An absent device defers the job, and failure allows a retry. No wake-up is added. Manual verification also counts for the day. An unchanged run reads back the latest files and only updates the local receipt.
5. For encrypted backups, bring the separately held key. Omit `--key FILE` for readable backups. Use the directory containing `identity.v1` and the snapshot ID from the page or the filename without `.snapshot`. Use `latest` to select the newest generation in an intact chain. Run the following with actual paths. A configuration and running model are unnecessary.

```text
ghost recover-self --repository DIR --key FILE --snapshot ID --out NEW_DIR
```

Recovery checks the manifest and each referenced object before writing plaintext into a new directory. Secure that directory. Check the contents before any manual activation. A restore never applies changes to live state.

Each encrypted manifest links to its predecessor and names both changed and reused objects. AES-256-GCM binds each object to the repository and filename. Keep the entire repository together. Interrupted writes can leave unused objects. **Ghost never prunes, mirrors deletions, replaces old backups or syncs changes in reverse.** On a full disk keep the old repository, preserve any recovery key and plan more capacity. Drive rotation and re-enrollment are future work.

### Suggested destinations

Accept `$GHOST_STATE/backup-destinations.pending.json` as private enrollment suggestions. A fictional example follows.

```json
{
  "version": 1,
  "destinations": [{
    "name": "Travel",
    "volumeSerial": "1234ABCD",
    "volumeBytes": 8000000000,
    "protection": "password",
    "priority": "high",
    "fit": "skip-oversize",
    "reserveMiB": 16,
    "automatic": false
  }]
}
```

Match the eight hexadecimal digits of the Windows filesystem serial and exact volume size only to suggest a candidate. Require a unique match, owner confirmation and completed protection setup before enrollment. Reject unknown versions, fields and unsupported policies. Keep pending entries disabled until every requested feature exists. Never fall back to readable storage. Deduplicate imported suggestions across restarts. Never commit local identifiers or secrets.

## Password archives

Use one archive format for both readers. Ghost writes self-contained [7z archives](https://www.7-zip.org/7z.html) with AES-256 and encrypted headers. Each changed continuity generation is complete. Household archives hold bounded batches of changed files with an internal versioned index of safe relative paths, dates, sizes and SHA-256 digests. Use opaque outer names. Include instructions for finding the latest version across batches. Account for full archive cost in S72.

The in-process Go implementation in `internal/vault/archive.go` supports a narrow subset of 7z. It stores uncompressed data, uses the format’s SHA-256 password derivation with a fresh salt, and encrypts both the solid data stream and filenames. A bounded index comes first. Restore reconstructs the expected headers and refuses other layouts. The clear outer filename records UTC time and a random ID. Archive sizes and timing remain visible.

Stock 7-Zip 24.08 verified a fictional archive with a non-ASCII passphrase and Unicode filenames. This custom implementation has no independent security audit. Keep a separately verified backup. Ghost never invokes an external archiver or passes passwords on a command line.

Set and confirm a distinct long passphrase locally per destination. Keep it in an independently accessible password manager. A stolen archive permits offline guesses. Use the format's native password derivation for interoperability. The remember option stores a user-bound Windows DPAPI-protected secret locally. Manual runs can use it independently of the schedule. Forgetting it also stops scheduled backups. Without a saved copy, prompt once per manual run. Keep secrets out of JSON config, logs, telemetry, browser storage, model context and media. Password changes affect future archives only. Preserve old passwords. Existing readable copies stay readable.

Read back and decrypt every new archive before publication. Record its digest locally. Internal checksums detect damage but cannot establish origin on a replacement computer. Treat all removable content as untrusted. Test wrong passwords, truncation, tampered entries, no plaintext filenames on the medium and no readable fallback when the local secret is unavailable.

## What fits first

1. Apply existing exclusions and explicit selection rules first. A priority never grants permission to copy. Give selected groups a normal default and allow high priority at group or individual level. An excluded category blocks even explicit file inclusions. Clearing the exclusion restores file overrides. Allow a destination to narrow the selection. Show exactly which files qualify locally.
2. Reserve at least 16 MiB plus conservative bounds for metadata, allocation rounding and temporary space. Reuse verified unchanged data within that repository. Assume no compression savings. Capture the complete [continuity set](#what-returns) first. If it cannot fit or verify, stop that destination and preserve the previous generation.
3. For household files process high before normal, oldest outstanding change first with a stable relative path tie break. A high-only drive never fills spare space with normal files. Skip an oversized item and continue within its tier. Hold lower tiers while high items remain outstanding. Preserve existing workload limits and distinguish a batch limit from insufficient space.
4. Recheck free space before each write. Flush, read back and verify before publishing. Never prune history. Report skipped counts, bytes and reasons even when some copies succeed. A partial pass cannot advance a complete coverage receipt.

## Restore

### What returns

A single read transaction exports the garden, visits, original card IDs, topics, dates and saved wording, diary presence dates and open notes to self including job-specific questions and read counts. The memory object is versioned and compared again before publication. It has the same 32 MiB limit as a document. A missing database after capture fails the next copy. A document-only snapshot remains readable. The Backups page distinguishes these generations.

Recovery creates a fresh SQLite database and compares its exported memory with the verified payload. It leaves out old run and waking links, retired notes, mail, chat, credentials, requests, approvals, task history, sensor readings and feature flags. It never launches a model, scheduler, repair or delivery. Restored files are plaintext. Use a new private local folder outside any active state or sync root. If recovery fails, treat the output as incomplete.

### Readable recovery

New enrollments default to readable storage. Keep all generations together. No key or installation state is needed to assemble the latest identity. File checksums detect accidental damage. A person with access to the drive can read or alter it.

```text
ghost recover-self --repository DIR --snapshot latest --out NEW_DIR
```

For photos and documents, [open the dated folders directly](#household-files-on-windows).

### Encrypted recovery when the original PC is gone

1. At enrollment, store the **entire** `identity-recovery.key` file in a password manager you can unlock on another device. Give each repository its own entry. Check access to the manager, including its second factor, without relying on the protected PC.
2. Keep a second complete copy in separate secure physical custody, for example a sealed printout of the small JSON file. Test transcription. Preserve the braces, quotes, serial, repository ID and key. Keep keys away from backup media. Anyone with both can read the history. There is no password reset.
3. Keep the whole encrypted repository, including old objects reused by new generations, on independent media. Rotate a disconnected copy. A peer holding ciphertext needs no key.
4. On a clean machine use the directory containing `identity.v1` and the separately held key. The original installation, drive letter, local receipt and admin site are unnecessary.

```text
ghost recover-self --repository DIR --key FILE --snapshot latest --out NEW_DIR
```

`latest` checks the chain available on that copy. It cannot establish that a newer generation was never lost. Keep the last verified snapshot ID separately if that matters. An explicit ID (filename without `.snapshot`) can select a known older generation even with a damaged newer one.

5. Compare a known diary passage, an open question, pots and dated card text. Rehearse with each spare key after enrollment or a change of custody. Keep the original writer offline before any separate manual activation.

### Password archives on a new computer

Build with `make restore-tool` or `make build`. Keep a trusted copy of `ghost-restore.exe` separately. This standalone tool handles Ghost password archives. For readable and key-based repositories follow [Restore](#restore).

1. Start `ghost-restore.exe` from a trusted local folder. Enter the repository folder containing `identity.v1` and the dated archives.
2. Press Enter for the latest available versions or enter a UTC day as `YYYY-MM-DD`. Enter the passphrase at the hidden prompt.
3. Review the list. Choose `all`, `identity` or one relative path with forward slashes. Choose a new private local folder. Type `yes` to extract and verify.
4. Check the contents before activation. Treat any failed output as incomplete. On the original PC, use **Record a restore drill** only after independently checking the restore.

A missing intermediate batch or a different passphrase produces a warning. A removed final batch cannot be detected without an independent receipt. Old versions may require another run with an earlier password and a different output folder. A household restore assembles the newest available version of each name through the selected day, including files since removed from the source.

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
