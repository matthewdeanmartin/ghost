# Ghost on the SER workhorse

Proposed for AlmaLinux 10.1 on x86-64. [Delivery plan](PLAN.md) · [Existing machine profiles and receipts](../sprints/S57-laptop.md)

When I return to a dark monitor after leaving a build running, I want to know whether the computer slept, whether Ghost kept checking it, and whether anything needs my attention. I should be able to read the answer from my chair and open the evidence without typing.

## What we know

Local observations on 2026-12-13. These describe one machine. Discover capabilities at runtime so a firmware change or another Linux host can change the answers.

| Observation | Consequence |
| --- | --- |
| AZW SER, Ryzen 7 6800H, 8 cores and 16 threads | Measure Ghost alongside a build. Busy cores alone are weak grounds for a warning. |
| Linux reports 28 GiB online and 26.9 GiB in MemTotal, with 13 GiB of swap | Use the current MemAvailable and swap activity. Installed DIMM capacity and comparisons with the other PCs remain unverified. |
| Integrated Radeon 680M. The driver reports 4 GiB of VRAM backed by system memory. A Radeon Vulkan driver manifest is present. | Count shared memory once. The reported size establishes neither a safe model budget nor working inference. |
| GNOME idle delay of five minutes. AC idle action is suspend after two hours. Deep sleep is selected. No successful kernel suspends recorded so far this boot. | A dark screen, a suspended system and a stopped collector can look identical from across the room. Measure each separately. |
| HDMI advertises 1920 × 1080. The operator finds the monitor and keyboard uncomfortable. | Test large text, a narrow viewport, pointer-only navigation and short keyboard paths. Advertised modes tell us little about readability. |
| User systemd timers are available. No battery is exposed. The pressure stall files under `/proc/pressure` are absent. | Start in the signed-in session. Missing optional telemetry should stay quiet. |

## What ships first

A private, read-only observer using the existing `go-only` profile. It keeps local records, explains gaps and reports persistent resource trouble even with no model, GPU tools, browser or network. The first milestone is a manual canary. The next is an unattended canary with a readable local summary. The full epic adds a protected Today page.

The first screen should answer three questions in order.

1. **When was I last checked?** Show the last successful observation, its age and the newest attempt. A stale reading retains its timestamp.
2. **What happened while I was away?** Distinguish confirmed suspend, reboot, continuous observation and a gap of unknown cause. Show the evidence and its limits. A successful check after a gap cannot establish that a build finished.
3. **Do I need to act?** Lead with one concrete issue and the measurement behind it. Show recovery once. Leave quiet days quiet.

Example using invented times. “Last checked at 14:05. The computer spent about 42 minutes suspended between checks. The first check after resume succeeded. No action needed.” With only missing samples, say “No observations between 13:20 and 14:05. Cause unknown.”

## Boundaries

- Keep the [existing identity and canary design](../../DESIGN.md). Each installation owns its private charter, diary, database, approvals and Maildir. Never import another machine's live history. Attribute measurements and summaries to Go. A missing model cannot write a diary entry.
- Preserve Windows defaults, tasks, sensors and ownership checks. Linux gets no Windows repairs, drive letters, NVIDIA expectations, managed model, Docker jobs or desktop automation by default.
- Observe power policy. Leave blanking, locking, suspend, wake alarms, inhibitors and login persistence under operator control. No root access, changes to SELinux or probes of lab workloads.
- Keep all evidence local. No raw journal, process arguments, window titles, monitor identifiers, input capture or personal paths in fixtures or letters. No remote dashboard.
- Treat inference as an optional follow-up. A useful machine with no model meets the goal.

## Acceptance

Across a seven-day canary trial, include an ordinary build, an idle display, a real suspend and resume, a reboot and a missed check. Record any unobserved case as outstanding. Require zero false missed-run letters attributable to sleep, zero duplicate daily receipts for the same successful job and period, and zero model requests. A deliberately missed schedule during proven availability must still be visible. Verify a resource warning and recovery with synthetic readings.

The operator can reach the underlying reading from Today in at most two activations at 200% zoom, with no typing. A different local user cannot read the site. The existing Windows checks still pass. Promotion to production is a separate operator decision.
