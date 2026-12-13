# Ser Horse on AlmaLinux

[Machine profile and benchmark results](../../models/ser/README.md)

[Development and installation](../../deploy/linux/README.md) · Canary for AlmaLinux 10.1 on x86-64. [Delivery plan](PLAN.md) · [Existing machine profiles and receipts](../sprints/S57-laptop.md)

When I leave a build running, I want Ghost to catch sustained resource problems without slowing the build or sending mail about ordinary CPU load.

## What we know

Local observations on 2026-12-13. These describe one machine. Discover capabilities at runtime so a firmware change or another Linux host can change the answers.

| Observation | Consequence |
| --- | --- |
| AZW SER, Ryzen 7 6800H, 8 cores and 16 threads | Measure Ghost alongside a build. Busy cores alone are weak grounds for a warning. |
| Linux reports 28 GiB online and 26.9 GiB in MemTotal, with 13 GiB of swap | Use the current MemAvailable and swap activity. Installed DIMM capacity and comparisons with the other PCs remain unverified. |
| Integrated Radeon 680M. The driver reports 4 GiB of VRAM backed by system memory. llama.cpp used Vulkan0 for the frontier trials. | Count shared memory once. Measure the model budget alongside normal work. |
| User systemd timers are available. No battery is exposed. The pressure stall files under `/proc/pressure` are absent. | Start in the signed-in session. Missing optional telemetry should stay quiet. |

## What ships first

Start with a manual canary using the existing `go-only` profile. It records local readings and reports persistent resource problems without a model, browser or network. Then schedule checks with a systemd user timer that coalesces missed runs after resume. Enable the existing admin site once Ghost can verify the connecting user's identity.

## Boundaries

- Keep the [existing identity and canary design](../../DESIGN.md). Each installation owns its private charter, diary, database, approvals and Maildir. Never import another machine's live history. Attribute measurements and summaries to Go. A missing model cannot write a diary entry.
- Preserve Windows defaults, tasks, sensors and ownership checks. Linux gets no Windows repairs, drive letters, NVIDIA expectations, managed model, Docker jobs or desktop automation by default.
- Observe power policy. Leave blanking, locking, suspend, wake alarms, inhibitors and login persistence under operator control. No root access, changes to SELinux or probes of lab workloads.
- Keep all evidence local. No raw journal, process arguments, window titles, monitor identifiers, input capture or personal paths in fixtures or letters. No remote dashboard.
- Treat inference as an optional follow-up. A useful machine with no model meets the goal.

## Acceptance

Across a seven-day canary trial, include an ordinary build, a real suspend and resume, a reboot and a missed check. Record any unobserved case as outstanding. Require zero false missed-run letters attributable to sleep, zero duplicate daily receipts for the same successful job and period, and zero model requests. A deliberately missed schedule during proven availability must still be visible. Verify a resource warning and recovery with synthetic readings.

A different local user cannot read the site. The existing Windows checks still pass. Promotion to production is a separate operator decision.
