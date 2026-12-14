# S64 · Ask for help

The operator can let Ghost consult one external model about the urgency of an already triggered review. The provider receives a small set of observations selected by Go. The model cannot supply a question, an address, a file or a tool argument. See [policy](../../models/README.md#hosted-comparison-policy), [routing](../../src/internal/ghost/advisor.go) and [privacy preflight](../../src/internal/advisor/brief.go).

## Delivery path

1. Scheduled production runs apply expert rules first. The existing discretionary review uses the resident model and its normal validation attempts. A valid local answer, including silence, wins.
2. When enabled on Windows, eligible reviews add the literal `ask_help` to the local llama.cpp grammar. A request can replace a local judgment. Exhausting local validation or losing the local endpoint after attempting the review can also qualify. A skipped review, canceled deadline, disabled model, simulation, canary or manual wake cannot call out.
3. Before offering the tool, Go checks the reading's type, sensor, severity, interesting flag, available credential file and daily allowance. Before sending, Go atomically reserves one call per local calendar day in the installation's job ledger. Any attempted use consumes that opportunity through a crash, timeout or abstention. No provider retry.
4. The provider must return a structured priority of `prompt`, `routine` or `uncertain`. For a harness warning, Go always includes the observations with the appropriate priority. A routine GPU episode can stay quiet. Critical issues never enter this path. On abstention, malformed reply, outage or budget race, an explicit help request gets a final local review without the tool. An exhausted local failure remains visible if the second opinion fails.
5. The `ask_for_help` job records model, sensor, trigger, decision and returned usage on success. It records unavailability without raw network errors. The normal local transcript remains local. Only Go writes the resulting assessment. No external text goes into mail, memory, approvals, configuration or a shell.

## What leaves the machine

| Eligible review | Allowed evidence |
| --- | --- |
| Harness health | Presence of a late schedule, unresponsive site, large log or write-ahead log, missing or failed background task, idle model task |
| Model GPU | Repeated low activity, heavy usage on another adapter, thermal throttling, repeated heat under load, slower reply or near-full memory during a slower reply |

Each fact is a fixed sentence. No free text, raw readings, exact metrics, machine or process names, paths, usernames, diary, charter, messages, documents, photos, backup details or local model replies. Unknown inputs fail closed. OpenRouter still receives network metadata, account information, timing, model selection and the selected health categories. Treat the timing and the fact of escalation as disclosures. This design cannot hide the event from the supplier.

Only the fixed OpenRouter HTTPS endpoint is allowed. No redirects. Require [structured outputs](https://openrouter.ai/docs/guides/features/structured-outputs), [zero data retention routing and denial of collection](https://openrouter.ai/docs/guides/routing/provider-selection), no provider fallback, 20 seconds and 512 output tokens including reasoning. Price ceilings are $0.10 and $0.50 per million input and output tokens. A provider that cannot meet these requirements may refuse the request. This is separate from the synthetic paid benchmark, which did not test this production route.

## Windows setup

Default is off. No shared config file, existing benchmark key or environment variable enables the feature. Create a dedicated low-limit OpenRouter key per installation. A separate key makes revocation and cost attribution independent of the other machines. Set an account-side cap as the final spending boundary. The daily ledger is local and can be reset by loss or replacement of the database.

1. Run `.\scripts\set-advisor-key.ps1` interactively as the Windows user that runs Ghost. Paste the key into the masked prompt. Running it again replaces this installation's credential. Revoke the old key at the provider.
2. The script stores a [current-user DPAPI](https://learn.microsoft.com/en-us/windows/win32/api/dpapi/nf-dpapi-cryptprotectdata) blob in `%LOCALAPPDATA%\Ghost\secrets\advisor.dpapi`, outside Ghost state and identity backups. Processes running as that account can also decrypt it. Never transfer it to a peer. Provision a fresh key on recovery. The developer benchmark's dotenv input remains separate.
3. Merge the following into **config.local.json**. The next scheduled process loads it. Use `haiku` instead of `luna` for Claude Haiku 5.5. Luna selects GPT-6 Luna. Sol is reserved for testing hard questions.

```json
{
  "ask_for_help": {
    "enabled": true,
    "model": "luna"
  }
}
```

To disable, set `enabled` to false or remove this section. Linux stays local until a per-user secret service or systemd credential provider exists. Never silently fall back to dotenv. No live configuration, key or schedule changes are required for offline testing.

## Next DAG candidates

- **Reminder ambiguity.** Go should resolve exact trusted receipts. For a harder case, construct a new closed vocabulary of facts such as subject match, verification state, evidence age and conflicting reports. Require the local task ID and receipt before any state change. Never export the reminder text. Start with the [15-case benchmark](../../models/harnessbench/PAID.md).
- **Unusual container CPU.** Compare anonymous bands against the workload's own history, with a separate signal for actual impact. Container names, images, logs and commands stay local.
- **Privacy boundary.** Photos, correspondence, diary reflection and browsing remain local. A model's wish for help cannot authorize a new category. Test every new projection with adversarial private strings, missing fields, cancellation and negative examples before opt-in.

## Measuring verbosity

Keep the historical scores. For future decision tasks, constrain the decision field with a grammar or schema. A natural sentence can be judged for meaning separately. Record format compliance, decision quality, truncation, wall time, tokens, retries and cost per useful outcome separately. A budget consumed by reasoning with no visible answer is a delivery failure. A correct sentence with extra words is a different outcome. Use a targeted incumbent and finalist panel when needed.
