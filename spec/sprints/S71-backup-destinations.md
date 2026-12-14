# S71 · Register and address several destinations

[S71](S71-backup-destinations.md) · [S72](S72-backup-priority.md) · [S73](S73-password-archives.md) · [S74](S74-offline-restore.md)

For Windows. [Current backups](../BACKUPS.md) and [existing recovery procedures](S70-continuity-restore.md) stay available. These sprints cover Ghost and selected personal files. A system image and boot recovery are outside their scope.

## What the owner sees

In **Harness → Backups**, each destination has a name, protection choice, priority limit, reserve, schedule and independent history. Show the estimated next write and omissions before enabling copies. A readable drive exposes its contents to anyone who takes it. Choose protection independently of priority or how often the drive is attached.

| Example destination | Protection | Scope | When |
| --- | --- | --- | --- |
| Desk | Readable | Continuity and all selected files | Scheduled |
| Travel | Password | Continuity and selected high priority files that fit | On demand |
| Rotation | Password | Continuity and all selected files | When connected on an eligible wake |

Show when each destination was last seen, verified and successfully restored in a drill. For each selected file count distinct destinations holding its current version. Show offline copies with their last check date. Separate older versions, missing copies, exclusions and unknown coverage. A good desk copy cannot clear a travel warning. Two partitions on one device share a failure risk.

Replace the single binding in `internal/vault` with a versioned local registry keyed by random repository ID. Scope keys, receipts, manifests, selection overrides, copy progress and due times by repository. Import a valid legacy binding once, preserving its ID, format, key, selections and history. Leave original files intact. Stop on ambiguous or corrupt state. Test restart during migration and repeat import.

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

After enrollment check the serial and repository marker together before writing and again before publication. Refuse duplicate matches, reformatting, unexpected capacity changes and redirected paths. Never rely on a letter or label. Retiring a destination stops future writes and preserves history and recovery material.

Require an explicit repository ID for manual operations when several exist. Update the Go API, generated types and Angular controls together. Schedule connected, due destinations in rotation within the existing wake budget. Serialize writers and persist the next turn. Test simultaneous connections, swapped letters, an absent drive and removal mid-copy. Failure on one must leave the others eligible.
