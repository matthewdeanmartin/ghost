# Ser Horse

Ser Horse is the household name for the Ghost on the AZW SER workhorse. The branch and file paths use `SER` and `ser`. The name is a display label. Pairing must verify a device key independently.

## Machine and plans

- **AlmaLinux 10.1 x86-64** with a Ryzen 7 6800H, 8 cores and 16 threads. Linux reports 26.9 GiB of usable RAM and 13 GiB of swap.
- **Radeon 680M** integrated graphics with shared memory. llama.cpp b12774 detected the Radeon as Vulkan0.
- [Linux epic and hardware observations](../../spec/ser/EPIC.md) · [Linux delivery plan](../../spec/ser/PLAN.md)
- [Household use cases](../../spec/household/EPIC.md) · [Pairing, check-ins, second opinions and remote viewing](../../spec/household/PLAN.md)

The benchmark used a separate local server. The subsequent [native Ghost deployment](../../deploy/linux/local/README.md) runs Granite for both realms. Household networking remains a proposal.

## Ghostbench · 13 December 2026

Open [the interactive frontier](frontier.html) in a browser from the checkout. It includes the individual trial measurements and a JSON export. The [GGUF inventory](setup-2026-12-13.md) covers all 27 files. The frontier covers 11 of them in 17 configurations, with three trials per configuration.

| Configuration | Ser Horse points / 20 | Ser Horse tok/s | Lenovo tok/s |
| --- | ---: | ---: | ---: |
| MiniCPM5 2B, free | 18 | 29.3 | 36.5 |
| Granite 4.1 3B, free | 18 | 25.2 | 16.9 |
| Granite 4.1 3B, grammar | 20 | 25.1 | 15.2 |

MiniCPM5 led free generation by Ghost score. Granite 4.1 with grammar passed all ten probes in all three trials. Across 14 fully comparable configurations, 397 of 420 probe outcomes matched Lenovo. The two installations used different llama.cpp builds, so the speed changes cannot be attributed to hardware alone.

In a separate Granite 4.1 control, increasing the CPU thread count from four to eight changed Vulkan generation from 26.70 to 26.72 tok/s. CPU-only generation rose from 18.94 to 21.96 tok/s.
