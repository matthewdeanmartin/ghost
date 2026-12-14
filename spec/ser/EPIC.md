# Ser Horse on AlmaLinux

[Machine profile and benchmark results](../../models/ser/README.md)

[Development and installation](../../deploy/linux/README.md) · Canary and production for AlmaLinux 10.1 on x86-64. [Delivery plan](PLAN.md) · [Existing machine profiles and receipts](../sprints/S57-laptop.md)

Ser Horse starts with general machine monitoring. Sample CPU, memory, storage and available temperatures every six hours while awake. Leave specialized jobs for later. Do not track builds or poll between observations.

## What we know

Local observations on 2026-12-13. These describe one machine. Discover capabilities at runtime so a firmware change or another Linux host can change the answers.

| Observation | Consequence |
| --- | --- |
| AZW SER, Ryzen 7 6800H, 8 cores and 16 threads | Busy cores alone are weak grounds for a warning. |
| Linux reports 28 GiB online and 26.9 GiB in MemTotal, with 13 GiB of swap | Use the current MemAvailable and swap activity. Installed DIMM capacity and comparisons with the other PCs remain unverified. |
| Integrated Radeon 680M. The driver reports 4 GiB of VRAM backed by system memory. llama.cpp used Vulkan0 for the frontier trials. | Count shared memory once. Measure the model budget alongside normal work. |
| User systemd timers are available. No battery is exposed. The pressure stall files under `/proc/pressure` are absent. | Start in the signed-in session. Missing optional telemetry should stay quiet. |

## What ships first

The native canary proved the Linux sensors first. [Ser Horse now runs Granite](../../deploy/linux/local/README.md) for a diary and a note to the operator. Production runs every six hours and a separate daily canary exercises the same path. The signed-in user can read both sites.

## Boundaries

- Keep the [existing identity and canary design](../../DESIGN.md). Each installation owns its private charter, diary, database, approvals and Maildir. Never import another machine's live history. Attribute readings to Go and reflections to the loaded model. Mark fallback records explicitly.
- Preserve Windows defaults, tasks, sensors and ownership checks. Linux gets no Windows repairs, drive letters, NVIDIA expectations, managed model, Docker jobs or desktop automation by default.
- Observe power policy. Leave blanking, locking, suspend, wake alarms, inhibitors and login persistence under operator control. No root access, changes to SELinux or probes of lab workloads.
- Keep all evidence local. No raw journal, process arguments, window titles, monitor identifiers, input capture or personal paths in fixtures or letters. No remote dashboard.
- Require a real model-written entry and a second waking with the previous entry in context. Keep the Go-only canary for sensor diagnostics.

## Acceptance

Across a seven-day canary trial, include ordinary idle time, a real suspend and resume, a reboot and a missed check. Record any unobserved case as outstanding. Require zero false missed-run warnings attributable to sleep, zero duplicate observations for the same opportunity, and zero external model requests. Without an independent availability pulse, treat a gap as unknown and keep the last successful timestamp visible. Verify a resource warning and recovery with synthetic readings.

A different local user cannot read the site. The existing Windows checks still pass. The operator requested production during the trial. Reboot, physical resume and the week-long trial remain open.
