# S74 · Restore after loss of the laptop

[S71](S71-backup-destinations.md) · [S72](S72-backup-priority.md) · [S73](S73-password-archives.md) · [S74](S74-offline-restore.md)

Build with `make restore-tool` or `make build`. Keep a trusted copy of `ghost-restore.exe` separately. This standalone tool handles Ghost password archives. For readable and key-based repositories follow [S70](S70-continuity-restore.md).

1. Start `ghost-restore.exe` from a trusted local folder. Enter the repository folder containing `identity.v1` and the dated archives.
2. Press Enter for the latest available versions or enter a UTC day as `YYYY-MM-DD`. Enter the passphrase at the hidden prompt.
3. Review the list. Choose `all`, `identity` or one relative path with forward slashes. Choose a new private local folder. Type `yes` to extract and verify.
4. Check the contents before activation. Treat any failed output as incomplete. On the original PC, use **Record a restore drill** only after independently checking the restore.

A missing intermediate batch or a different passphrase produces a warning. A removed final batch cannot be detected without an independent receipt. Old versions may require another run with an earlier password and a different output folder. A household restore assembles the newest available version of each name through the selected day, including files since removed from the source.

## Acceptance

 Pick the drive, unlock with a masked prompt, choose a date or latest available version, preview missing batches and select files or a complete identity. Extract into a new private directory. Verify hashes, rebuild continuity using S70 and show a summary. Reject traversal, links, collisions and excessive expansion. Never activate automatically.

For independent recovery, open a dated batch in stock 7-Zip, enter the password and extract to a fresh folder. Include a readable recovery guide beside the archives explaining batch order, incomplete sets and which continuity export to keep. Standard extraction recovers the documents and exported memory. Ghost rebuilds the working database.

Rehearse both paths with fictional data on a clean machine without the source, saved keys or network. Recover an older revision and the latest available copy, compare bytes and check continuity in a canary. Repeat with a missing batch and an unplugged destination. Show what remains recoverable without claiming a complete restore. Record time, peak memory, space used and verified coverage. Run both heavy gates at epic completion.
