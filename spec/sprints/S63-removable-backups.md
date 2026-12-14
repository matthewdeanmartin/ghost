# S63 · A removable backup Ghost can verify

First implementation of the [backup epic](../BACKUPS.md). Windows production only for enrollment and writes. Daily backups start disabled.

## Division of labor

Go handles enrollment, encryption, comparison, copying and verification. A sensor reports the last verified time, check result, connection, free space and count. Ghost explains anomalies and asks for a decision when useful. The model never chooses files, keys, commands, deletion or retention.

## First media experiment

A Windows USB proof of concept passed a 460 MiB temporary write, flush and SHA-256 read-back on an approximately 505 MiB exFAT volume. The manual prototype checks a repository marker and volume identity, then writes a dated encrypted 7-Zip archive with encrypted filenames under `GhostBackup/<avatar>/identity/`. A sibling JSON receipt identifies the archive and digest. The recovery key and local verification record stay off the stick. The first scratch extraction matched all four source documents. The second run verified the existing generation without creating a duplicate.

This is a whole-set snapshot when content changes. It does not establish flash endurance, long-term retention, independent key recovery, automated monitoring or cross-machine recovery. The private prototype remains separate. Keep its original 7-Zip archive and recovery secret.

## Operator flow today

1. In **Harness → Backups**, refresh and confirm a removable volume. The list uses the Windows removable drive classification. A USB disk that presents as fixed will be absent. Enrollment never formats media. It pairs the volume serial and repository marker with a random repository ID. Readable copies are the default. Encryption is optional for identity snapshots. See [household backups](../BACKUPS.md#household-files-on-windows).
2. For encrypted enrollment only, save a separate, private copy of `identity-recovery.key` from the state directory shown by **Harness → Storage**. Keep that file away from this computer and its backup medium. Losing both copies makes recovery impossible. The web API never returns the key.
3. Choose **Back up Ghost and verify**. Check the result and snapshot ID. The charter and diary are required. Digests join when available. A formerly captured file going missing, an empty file, a link or a file above 32 MiB blocks publication. [S70](S70-continuity-restore.md) adds a versioned export of garden history, diary dates and open reminders. The raw database, credentials, mail and personal folders stay excluded.
4. Optionally enable daily checks. An eligible scheduled waking after a successful check on a previous local day tries once. An absent device defers the job, and failure allows a retry. No wake-up is added. Manual verification also counts for the day. An unchanged run reads back the latest files and only updates the local receipt.
5. For encrypted backups, bring the separately held key. Omit `--key FILE` for readable backups. Use the directory containing `identity.v1` and the snapshot ID from the page or the filename without `.snapshot`. Use `latest` to select the newest generation in an intact chain. Run the following with actual paths. A configuration and running model are unnecessary.

```text
ghost recover-self --repository DIR --key FILE --snapshot ID --out NEW_DIR
```

Recovery checks the manifest and each referenced object before writing plaintext into a new directory. Secure that directory. Check the contents before any manual activation. A restore never applies changes to live state.

Each encrypted manifest links to its predecessor and names both changed and reused objects. AES-256-GCM binds each object to the repository and filename. Keep the entire repository together. Interrupted writes can leave unused objects. **Ghost never prunes, mirrors deletions, replaces old backups or syncs changes in reverse.** On a full disk keep the old repository, preserve any recovery key and plan more capacity. Drive rotation and re-enrollment are future work.

## Additional design targets

Capacity forecasting, separate full restore receipts and reminders after two missed opportunities remain open. The following original targets describe the longer-term scope.

1. **Estimate.** Dry-run the identity set and any explicitly selected folders. Show source bytes, largest file, exclusion counts, destination free space and measured changes after subsequent scans. Flag filesystem constraints. Project space for an initial generation plus observed changes over the chosen retention window and headroom. Report unknown until enough observations exist. Never format a drive.
2. **Enroll.** Display the volume, filesystem and capacity for confirmation. Bind its stable identifier and a random repository marker to the installation. Never trust drive letters alone. Reject source overlap, links, junctions, wrong markers and a different disk at the previous letter. Keep keys separate from the media, with a tested recovery copy accessible after loss of this machine.
3. **Copy.** Use a single-writer lock and a bounded, low-priority session on the next eligible waking or manual run. Reuse unchanged data, preserve older versions and snapshot a stable set. Detect changes during capture and retry later. An unchanged run can verify the existing generation without writing another copy. USB removal, insufficient space, sleep and power loss leave the preceding good generation intact. No mirroring of deletions or pruning.
4. **Verify.** Restore the small identity set to a fresh scratch directory and compare content hashes. Rotate verification samples for larger sets and record the scope. Publish the receipt atomically only after the attempt finishes. Keep last attempt, last successful copy, last verified generation and last full restore separately. Record version, opaque source and destination IDs, snapshot ID, timestamps, bytes changed, totals and bounded reason codes. A failed check must never advance the verified timestamp.
5. **Monitor.** Show disabled, never verified, current, absent, stale, failed and unknown in Harness → Storage. Display copy age and eligible opportunities separately. Default to one daily opportunity, remind after two eligible days without verification and deduplicate until recovery or escalation. A sleeping host incurs no fictional failures. An unplugged enrolled disk is observable at a real waking. Recovery clears the warning once. Suppress private paths in findings.
6. **Recover.** Select a generation explicitly. Extract into a new directory, check paths, source identity, hashes and expected documents. Report differences and leave live files untouched. Activation is outside this sprint.

## Acceptance

Use fictional files and a disposable volume. Verify initial backup, unchanged pass, one-file edit, rename, deletion, restoration of the old version and a non-ASCII path. Swap a drive letter, unplug midway, fill the destination, modify a source during capture, corrupt a stored object, lose the key, replay an old receipt, overlap two runs and sleep across the scheduled window. Assert zero false successes and no loss of the last valid snapshot. Report bytes read and written, elapsed time, storage growth, verification coverage and restore time. Test a clean-machine scratch restore using only the backup and separately held recovery material. No personal files in CI.
