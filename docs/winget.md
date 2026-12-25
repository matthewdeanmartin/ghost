# Reviewing WinGet updates

In **Work → Runbooks → WinGet**, follow the link to the last recorded package list. The daily sensor counts upgrades where both versions are known. At 15 or more, the expert rule can issue an informational reminder. No deadline or vulnerability rating follows from that threshold.

## Maintenance session

1. In a normal PowerShell window, run `winget upgrade` without arguments to refresh the candidate list. Check `winget pin list` for intentional holds. Where the installed version is unknown, use the app’s About page or updater. A failed check or an empty parsed table does not prove that every application is current.
2. Pick an app you use. Check the publisher’s notes, especially for applications that open files, mail and webpages. Save your work and close the app. Use its own updater if it manages its updates.
3. Otherwise substitute the exact package ID and source from the fresh list into the command below. Read the prompts. For ambiguous names, missing sources or unexpected publishers, stop and check the package details. Do not override a hold or accept a blanket upgrade to clear a count.
4. Reopen the application, try a familiar task, check the installed version and rerun the inventory. If verification fails, keep the error and stop the batch. A disappearing row alone does not establish that the app still works.

```powershell
winget upgrade --id PACKAGE_ID --exact --source SOURCE
winget list --id PACKAGE_ID --exact
winget upgrade
```

## Rules for any future automated upgrades

Automated installation is disabled. If introduced, enforce both limits in Go, including after a restart or sleep.

- A particular release must be at least 60 full days old before automatic installation. Use the publication date for the exact version and installer. A replacement artifact restarts the clock. Defer when the date or artifact identity is uncertain. An older release still needs integrity and publisher checks.
- Only consider explicitly allowed upgrades verified to run unattended as the current user. An administrator prompt, uncertain privilege requirement, active installer or pending user decision means manual review. Never elevate Ghost, approve UAC, weaken prompts or race another updater.
- Space automated maintenance sessions on each machine at least 14 days apart. A missed window never queues catch-up sessions.
- Persist the start of an attempt before launching an installer. A failure or interruption must not trigger an immediate retry. If history is missing or unreliable, defer to the operator.
- Read-only inventories, recommendations and verification can continue during either interval. These limits do not authorize installation.

## What Ghost can do

Go inventories packages, saves the reading and supplies the full recorded list to the local admin site. The UI groups familiar IDs by likely interruption to work. Older readings can have truncated identifiers and missing sources. The displayed commands are static templates. No package name, ID, model output or approval becomes an installer command.

Review network access and authentication tools while another route back in is available. Update container hosts, WSL and databases when workloads can stop and data has a tested recovery path. Update shared runtimes and development tools individually, then run affected builds and tests. Ghost's household file backup does not cover live databases or entire development environments.

Microsoft documents [upgrade options](https://learn.microsoft.com/en-us/windows/package-manager/winget/upgrade), [checking installed versions](https://learn.microsoft.com/en-us/windows/package-manager/winget/list) and [package pins](https://learn.microsoft.com/en-us/windows/package-manager/winget/pinning).
