# HP Pro Mini 400 G9 · Windows

13 December 2026 · [Hardware capture](hardware.json) · [Machine policies](../MACHINES.md)
· [Production readiness](../../docs/machines.md#worked-example-an-hp-mini-pc-b-g9)

- Windows 11 Pro build 26300, Core i7-12700T, 12 cores and 20 logical processors.
- Two 32 GiB DDR4-3200 modules. Windows reports about 63.7 GiB usable.
  The local admin inventory sets a 33% advisory budget, about 21 GiB.
  The CPU benchmark guard stops when peak server working set exceeds
  one third of physical memory. It does not measure shared GPU allocations.
- Intel UHD Graphics 770, driver 32.0.101.7092. Vulkan0 shares system RAM.
  DxDiag's shared capacity and Vulkan's heap describe different limits.
  Neither is extra memory. One 2 TB NVMe drive.
- llama.cpp b12774 CPU for the [original fleet](../beebench/FLEET.md).
  Side-by-side b12977 CPU and Vulkan for [scaling](../beebench/SCALING.md).
  See the [B-G9 Ghost Bench trials](../THREE-WAY.md) for 2,048 and 5,120 context.

## New weights · 13 December 2026

The [manifest](../beebench/candidates.json) pins the downloads. Gemma 4
E2B IT Q4_K_M (3,106,738,272 bytes) and Qwen3.5 4B Q4_K_M (2,740,937,888
bytes) matched both the byte counts and SHA-256. Each answered `OK` in
a separate offline b12977 CPU smoke check with four threads, 512 context,
no projector and reasoning disabled. Text loading and a short answer
worked on the HP. Quality, speed, vision and Lenovo compatibility remain
untested in this check. The [eight-thread screen](../beebench/SCALING.md)
then measured text decisions on both models.

[MiniCPM5 15B A2.5B · Bee Bench v2 and frozen Ghost Bench](minicpm5-15b/README.md)

## Residency estimate

With B-G9's 5,120-context Granite server, the observed peak was 1,950 MiB.
Separate 512-context CPU screens peaked at 1.31 GiB for GLM-Edge, 1.02 GiB
for Gemma 3 1B and 2.39 GiB for MiniCPM5. The sum is about 6.6 GiB within
the 21.0 GiB advisory budget. These are separate peaks. The dashboard
measures the configured endpoint only. Measure the pool together including
the SmolVLM2 projector and image encoding before enabling concurrent
residency. The Lenovo photo workflow still assumes an exclusive switch.

For a reviewed refresh, run the repository's Windows inventory from the
root in PowerShell 7. Inspect the allowlisted fields before replacing this
machine's snapshot. Keep the laptop reference intact.

```powershell
$record = & .\ui\scripts\hardware.ps1 | ConvertFrom-Json
$record | ConvertTo-Json -Depth 6
```
