# S70 · Restoring continuity

[Enrollment and incremental copies](S63-removable-backups.md) still use the existing removable repository. Keep the earlier prototype archive and its own secret separately.

## What returns

A single read transaction exports the garden, visits, original card IDs, topics, dates and saved wording, diary presence dates and open notes to self including job-specific questions and read counts. The memory object is versioned and compared again before publication. It has the same 32 MiB limit as a document. A missing database after capture fails the next copy. A document-only snapshot remains readable. The Backups page distinguishes these generations.

Recovery creates a fresh SQLite database and compares its exported memory with the verified payload. It leaves out old run and waking links, retired notes, mail, chat, credentials, requests, approvals, task history, sensor readings and feature flags. It never launches a model, scheduler, repair or delivery. Restored files are plaintext. Use a new private local folder outside any active state or sync root. If recovery fails, treat the output as incomplete.

## Readable recovery

New enrollments default to readable storage. Keep all generations together. No key or installation state is needed to assemble the latest identity. File checksums detect accidental damage. A person with access to the drive can read or alter it.

```text
ghost recover-self --repository DIR --snapshot latest --out NEW_DIR
```

For photos and documents, [open the dated folders directly](../BACKUPS.md#household-files-on-windows).

## Encrypted recovery when the original PC is gone

1. At enrollment, store the **entire** `identity-recovery.key` file in a password manager you can unlock on another device. Give each repository its own entry. Check access to the manager, including its second factor, without relying on the protected PC.
2. Keep a second complete copy in separate secure physical custody, for example a sealed printout of the small JSON file. Test transcription. Preserve the braces, quotes, serial, repository ID and key. Keep keys away from backup media. Anyone with both can read the history. There is no password reset.
3. Keep the whole encrypted repository, including old objects reused by new generations, on independent media. Rotate a disconnected copy. A peer holding ciphertext needs no key.
4. On a clean machine use the directory containing `identity.v1` and the separately held key. The original installation, drive letter, local receipt and admin site are unnecessary.

```text
ghost recover-self --repository DIR --key FILE --snapshot latest --out NEW_DIR
```

`latest` checks the chain available on that copy. It cannot establish that a newer generation was never lost. Keep the last verified snapshot ID separately if that matters. An explicit ID (filename without `.snapshot`) can select a known older generation even with a damaged newer one.

5. Compare a known diary passage, an open question, pots and dated card text. Rehearse with each spare key after enrollment or a change of custody. Keep the original writer offline before any separate manual activation.

## Evidence

`go test -count=1 ./internal/vault` uses fictional data and temporary directories. A physical removable-media drill also restored two generations after removing the fixture's original database, diary and key. The offline CLI restored the latest from the stick with a separately saved test key. Missing and wrong keys failed. The restored store contained no approvals. This was a same-machine rehearsal. Production key custody and a restore on a different PC remain operator checks.
