# S63 · A removable backup Ghost can verify

Proposed first sprint of the [backup epic](../BACKUPS.md). No installation, new scheduled job or backup is enabled by this specification.

## Division of labor

An operator-owned script runs a deterministic, versioned snapshot tool. Evaluate restic with a local encrypted repository in a disposable fixture first. A Go sensor reads bounded receipts and independently checks freshness and destination presence. Ghost explains anomalies and asks for a decision when useful. The model never chooses files, keys, commands, deletion or retention.

## First media experiment

A Windows USB proof of concept passed a 460 MiB temporary write, flush and SHA-256 read-back on an approximately 505 MiB exFAT volume. The manual prototype checks a repository marker and volume identity, then writes a dated encrypted 7-Zip archive with encrypted filenames under `GhostBackup/<avatar>/identity/`. A sibling JSON receipt identifies the archive and digest. The recovery key and local verification record stay off the stick. The first scratch extraction matched all four source documents. The second run verified the existing generation without creating a duplicate.

This is a whole-set snapshot when content changes. It does not establish flash endurance, long-term retention, independent key recovery, automated monitoring or cross-machine recovery. The private prototype is outside the application. The sprint still needs the portable implementation and failure tests below.

## Operator flow

1. **Estimate.** Dry-run the identity set and any explicitly selected folders. Show source bytes, largest file, exclusion counts, destination free space and measured changes after subsequent scans. Flag filesystem constraints. Project space for an initial generation plus observed changes over the chosen retention window and headroom. Report unknown until enough observations exist. Never format a drive.
2. **Enroll.** Display the volume, filesystem and capacity for confirmation. Bind its stable identifier and a random repository marker to the installation. Never trust drive letters alone. Reject source overlap, links, junctions, wrong markers and a different disk at the previous letter. Keep keys separate from the media, with a tested recovery copy accessible after loss of this machine.
3. **Copy.** Use a single-writer lock and a bounded, low-priority session on the next eligible waking or manual run. Reuse unchanged data, preserve older versions and snapshot a stable set. Detect changes during capture and retry later. An unchanged run can verify the existing generation without writing another copy. USB removal, insufficient space, sleep and power loss leave the preceding good generation intact. No mirroring of deletions or unattended pruning in this sprint.
4. **Verify.** Restore the small identity set to a fresh scratch directory and compare content hashes. Rotate verification samples for larger sets and record the scope. Publish the receipt atomically only after the attempt finishes. Keep last attempt, last successful copy, last verified generation and last full restore separately. Record version, opaque source and destination IDs, snapshot ID, timestamps, bytes changed, totals and bounded reason codes. A failed check must never advance the verified timestamp.
5. **Monitor.** Show disabled, never verified, current, absent, stale, failed and unknown in Harness → Storage. Display copy age and eligible opportunities separately. Default to one daily opportunity, remind after two eligible days without verification and deduplicate until recovery or escalation. A sleeping host incurs no fictional failures. An unplugged enrolled disk is observable at a real waking. Recovery clears the warning once. Suppress private paths in findings.
6. **Recover.** Select a generation explicitly. Extract into a new directory, check paths, source identity, hashes and expected documents. Report differences and leave live files untouched. Activation is outside this sprint.

## Acceptance

Use fictional files and a disposable volume. Verify initial backup, unchanged pass, one-file edit, rename, deletion, restoration of the old version and a non-ASCII path. Swap a drive letter, unplug midway, fill the destination, modify a source during capture, corrupt a stored object, lose the key, replay an old receipt, overlap two runs and sleep across the scheduled window. Assert zero false successes and no loss of the last valid snapshot. Report bytes read and written, elapsed time, storage growth, verification coverage and restore time. Test a clean-machine scratch restore using only the backup and separately held recovery material. No personal files in CI.
