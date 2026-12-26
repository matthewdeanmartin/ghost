# Household inference settings · 13 December 2026

These are operating recommendations and measured configurations. The
private machine profile controls Ghost. This record does not change it.

| Machine | Resident policy | Best current evidence | Reconsider when |
| --- | --- | --- | --- |
| [ThinkPad X1 Extreme](../ui/src/app/reference-hardware.json) | Windows `lenovo`, Granite 4.1 3B Q3_K_S, Vulkan on the GTX 1050 Ti, one slot, 5,120 context, Q8_0 K/V with flash attention. Keep the launcher’s device-name check. | [Launcher](../start-model.sh) and [Lenovo experiments](README.md). The 4 GiB card limits context. Keep the 1 GiB host prompt-cache cap. | Recheck the actual device after driver changes. Historical Ghost Bench used 2,048 context and a different build. |
| [HP Pro Mini 400 G9](hp-mini/README.md) | Windows `local`, B-G9. Production Granite 4.1 3B Q3_K_S on CPU, four threads while in use. Eight for separate interactive trials. [Deployment](../docs/machines.md#worked-example-an-hp-mini-pc-b-g9) uses 5,120 context. Set generation and batch counts together. One server at a time. | [b12977 scaling](beebench/SCALING.md). Granite took 54.16 vs 44.03 s in a short screen. Twelve brought no further benefit on GLM or LFM. Aim for 33% of RAM or less. | Validate the actual Ghost context and normal desktop use. Adaptive switching is a proposal. Do not use the Lenovo launcher or assume shared GPU RAM is free. |
| [Ser Horse](ser/README.md) | AlmaLinux 10.1, Ryzen 7 6800H, 26.9 GiB usable. Planned `go-only` canary first. Keep inference off during the Linux acceptance trial. | For a later model experiment, b12774 Radeon 680M Vulkan at four threads. Granite control 26.70 vs 26.72 tok/s at eight. CPU-only fallback 18.94 vs 21.96. [SER setup](ser/setup-2026-12-13.md). | Test pressure and build slowdown before allowing residency. A 2,048-token benchmark does not validate a 5,120-token deployment. |
| [Raspberry Pi 3B+](../deploy/linux/pi/README.md) | Linux arm64 `local`, 1 GB of memory, no resident model. GPT-6 Luna writes the diary through OpenRouter, within the yearly limit. | No local benchmark. The operator puts local inference at about 1 tok/s. | A smaller model earns a trial. Do not start `llama-server` beside the site on 1 GB. |

## Before and after a local benchmark

**Pause Ghost’s resident model before benchmarking.** An idle server on
port 18800 still holds memory. A separate benchmark port alone does not
isolate the run. The admin sites can stay up, but model requests will be
unavailable during the test.

1. Finish copying and verifying the weights. Record the resident model,
   launcher, task states and next Ghost wake. Choose a window clear of
   scheduled runs or temporarily disable the wake task and record its
   previous state. Let any active run finish.
2. Check the owner of port 18800 against the expected launcher and confirm
   every slot at `http://127.0.0.1:18800/slots` is idle. If another client
   is using the model, wait. On the HP with the default Granite task,
   run `Stop-ScheduledTask -TaskName 'B-G9 local model'` in PowerShell.
   On other hosts use the recorded resident service. Verify the original
   process exited and the port is clear. Never kill processes by name.
3. Run one offline benchmark server at a time on loopback port 18931.
   Check the loaded model before scoring. Record runtime, threads, context,
   offloaded layers and any speed stops. If the resident returns during a
   trial, mark that trial separately and repeat it after pausing again.
4. Use a `finally` block or shell trap to stop the benchmark server and
   restore the previous resident even on failure. On the HP use
   `Start-ScheduledTask -TaskName 'B-G9 local model'` if that task was
   running. Verify `/health` and the original model at `/v1/models` on
   port 18800, then restore any changed wake schedule.

## What to keep distinct

- **Resident Ghost.** Granite is the incumbent. Its suitability on the HP
  depends on realistic reflections, safe mail, wake latency and memory.
  Neither the worker benchmark nor Ser Horse's score proves HP parity.
- **Short workers.** GLM-Edge is an HP routing candidate. Compare CPU four
  versus Vulkan if CPU contention matters. Vulkan had a better median
  browsing time but worse p95. Retain the historical fabrication warning.
  A worker's labels do not authorize mail or file operations.
- **Scale tests.** The two integrated GPUs behaved differently. Full
  offload helped Granite on Ser Horse and triggered the HP speed stop.
  Keep per-machine settings, build, weights and task context together.

Update this record after a matched test changes a recommendation. Record
the prior result beside its replacement. See the [three-way plan](THREE-WAY.md)
and [HP rollout](../docs/machines.md#worked-example-an-hp-mini-pc-b-g9).

## Maintaining the model picker

**Harness → Model picker** reads the embedded [catalog](../src/internal/chat/catalog.json). It shows the reviewed launch policy separately from historical measurements. A recommendation balances context, latency, failure modes and machine load. A higher ten-question score alone cannot promote a model.

- Preserve raw runs. For the HP, update `hp-mini/trials.json` or add scored `free*.json` files under `hp-mini/minicpm5-15b/`. Set `beeSource` to a completed Bee v2 result for the same weight file. Run `python -X utf8 models/update_picker.py` from the repository root and review the medians and peak working set. Use `--check` to detect stale generated values. The older Lenovo scores are curated from the [published table](../README.md).
- Review tuning, notes and recommendation manually. Keep the catalog consistent with `start-model.sh` on Lenovo, the HP Granite logon task and `scripts/chat-model.ps1`. New launch choices need a reviewed profile and launcher support. Bench files cannot add executable commands. Rebuild the admin binary to publish changes.
- Production switches require an installed target, recognized resident, idle single slot and shared lock. The launcher checks the process and attempts to restore the prior model after a failed load. Switching affects all users of the endpoint until another switch or launcher restart. It leaves the sign-in default intact. Short contexts can interrupt scheduled work. Return to Granite before long diary runs.
- Future work could let Ghost request a trial and record subjective notes alongside measured costs and task outcomes. Today only the operator can initiate a switch.
