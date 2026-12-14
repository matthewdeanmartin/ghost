# S73 · Password archives with two recovery paths

[S71](S71-backup-destinations.md) · [S72](S72-backup-priority.md) · [S73](S73-password-archives.md) · [S74](S74-offline-restore.md)

Use one archive format for both readers. Ghost writes self-contained [7z archives](https://www.7-zip.org/7z.html) with AES-256 and encrypted headers. Each changed continuity generation is complete. Household archives hold bounded batches of changed files with an internal versioned index of safe relative paths, dates, sizes and SHA-256 digests. Use opaque outer names. Include instructions for finding the latest version across batches. Account for full archive cost in S72.

The in-process Go implementation in `internal/vault/archive.go` supports a narrow subset of 7z. It stores uncompressed data, uses the format’s SHA-256 password derivation with a fresh salt, and encrypts both the solid data stream and filenames. A bounded index comes first. Restore reconstructs the expected headers and refuses other layouts. The clear outer filename records UTC time and a random ID. Archive sizes and timing remain visible.

Stock 7-Zip 24.08 verified a fictional archive with a non-ASCII passphrase and Unicode filenames. This custom implementation has no independent security audit. Keep a separately verified backup. Ghost never invokes an external archiver or passes passwords on a command line.

Set and confirm a distinct long passphrase locally per destination. Keep it in an independently accessible password manager. A stolen archive permits offline guesses. Use the format's native password derivation for interoperability. The remember option stores a user-bound Windows DPAPI-protected secret locally. Manual runs can use it independently of the schedule. Forgetting it also stops scheduled backups. Without a saved copy, prompt once per manual run. Keep secrets out of JSON config, logs, telemetry, browser storage, model context and media. Password changes affect future archives only. Preserve old passwords. Existing readable copies stay readable.

Read back and decrypt every new archive before publication. Record its digest locally. Internal checksums detect damage but cannot establish origin on a replacement computer. Treat all removable content as untrusted. Test wrong passwords, truncation, tampered entries, no plaintext filenames on the medium and no readable fallback when the local secret is unavailable.
