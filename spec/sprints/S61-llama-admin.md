# S61 · Which llama.cpp am I running?

Implemented in [Harness → Model](../../ui/src/app/pages/harness.ts).
Keep its existing loaded/configured comparison, slot, warm start, cache,
GPU, recovery steps and report links. Llama Chat is optional and may be disabled.

## Using the page

The local admin and demo use `/harness/model`. The running build comes from
the server's `/props` response. The last successful model-list probe lives
in the admin process and resets on restart. Refresh after the ten-second
cache window. Windows reports RAM and the working set of the endpoint
listener. Other platforms show unknown when counters are unavailable.

To record a side-by-side installation, put an optional UTF-8 file named
`llama-runtime.json` in the current realm's state directory. The operator
maintains this inventory. The site never contacts GitHub to refresh it.
An example for an unmanaged CPU benchmark machine follows.

```json
{
  "installed": "b12977-1579b0254",
  "configured": "",
  "benchmark": "b12774-171527522",
  "release": "v1.1.1",
  "releaseBuild": "b12977",
  "published": "2026-12-04",
  "prerelease": false,
  "graphics": "shared",
  "budgetPercent": 33
}
```

Use `dedicated` for discrete video memory. Leave unknown fields out.
Budget is an advisory percentage of physical RAM. Publication date refers
to the recorded release. The installed entry identifies the build being
evaluated. A blank configured build means the launcher target is unknown.
The [stable release](https://github.com/ggml-org/llama.cpp/releases/tag/v1.1.1)
points to [build b12977](https://github.com/ggml-org/llama.cpp/releases/tag/b12977).

On the managed laptop, the next manual launch through `start-model.sh`
writes a dated header. The site reads up to 256 KiB of startup output and
extracts only recognized values. These describe the last managed launch
and can be stale. Older logs and independent servers can leave fields
unknown. The site does not start or stop inference.

## Operator questions

1. Which runtime served Ghost? Show running build, commit, backend, model,
   context, cache type, CPU threads, requested and observed GPU offload.
   Keep configured, running and last benchmark versions separate. Identify
   the machine profile and timestamp each observation. Indicate stale data.
2. Should I update? Compare with an operator-supplied release record, link
   to the matching upstream release and distinguish stable from prerelease.
   Use publication date for age. Show unknown if unavailable. Explain a
   known compatibility issue such as MiniCPM5 MoE on b12774. Give manual
   side-by-side upgrade, control run and rollback instructions.
3. What is it costing? Show system available RAM, server working set and peak,
   profile budget and dedicated versus shared graphics memory. Avoid counting
   shared RAM twice. Distinguish an idle GPU from an unavailable reading.
4. What broke? Show health, last successful probe, slot state and a bounded,
   sanitized error with the applicable recovery runbook. A stopped server
   must leave the configured and last observed information usable.

## Delivery and acceptance

- Extend the typed Go API and regenerate Angular types. Use bounded local
  probes and launcher metadata. Label each source. No automatic upstream
  checks, server lifecycle operations, arbitrary proxy, downloads or shell input.
  Never expose full command lines, paths, tokens or prompts in diagnostics.
- Provide synthetic demo examples and offline fixtures for CPU only, integrated
  graphics, dedicated Vulkan, missing fields, mismatched versions, busy,
  timeout and offline. A failed probe must not block the rest of the page.
- Test the Go handler, generated types and Angular states. Run the Pages
  smoke test and verify local admin navigation, refresh and historical reports.
  Confirm the page works with the built-in chat UI disabled.
