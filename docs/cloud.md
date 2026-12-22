# Hosted models

**Most installations want [the caretaker](caretaker.md).** This page covers the two older arrangements and the rules all hosted calls share.

The operator can let Ghost consult one external model about the urgency of an already triggered review. The provider receives a small set of observations selected by Go. The model cannot supply a question, an address, a file or a tool argument. See [policy](../models/README.md#hosted-comparison-policy), [routing](../src/internal/ghost/advisor.go) and [privacy preflight](../src/internal/advisor/brief.go).

## Delivery path

1. Scheduled production runs apply expert rules first. In `local-first` mode the discretionary review uses the resident model and its normal validation attempts. A valid local answer, including silence, wins.
2. When enabled on Windows in local-first mode, eligible reviews add the literal `ask_help` to the local llama.cpp grammar. A request can replace a local judgment. Exhausting local validation or losing the local endpoint after attempting the review can also qualify. A skipped review, canceled deadline, disabled model, simulation, canary or manual wake cannot call out.
3. Before offering the tool, Go checks the reading's type, sensor, severity, interesting flag, available credential and daily allowance. Before sending, Go atomically reserves one call per local calendar day in the installation's job ledger. Any attempted use consumes that opportunity through a crash, timeout or abstention. No provider retry.
4. The provider must return a structured priority of `prompt`, `routine` or `uncertain`. For a harness warning, Go always includes the observations with the appropriate priority. A routine GPU episode can stay quiet. Critical issues never enter this path. On abstention, malformed reply, outage or budget race, an explicit help request gets a final local review without the tool. An exhausted local failure remains visible if the second opinion fails.
5. The `ask_for_help` job records model, sensor, trigger, decision and returned usage on success. It records unavailability without raw network errors. The normal local transcript remains local. Only Go writes the resulting assessment. No text from this call goes into mail, memory, approvals, configuration or a shell.

## Hosted first

Set `mode` to `hosted-first` to send the first eligible review directly to the selected provider. The same preflight, scheduled production restriction, daily reservation and privacy policy apply. When a provider abstains or fails, the normal local review runs once with its usual validation attempts and no further offer. If the allowance has already been spent or no credential is available, the review stays local.

Both modes require the normal local installation. Chat, reflection, memory, garden and other DAG steps continue to use the local model. Neither setting replaces Ghost’s resident server.

**Harness → OpenRouter models** lists every hosted model Ghost can call, whether your settings use it, its price, and what each has been used for. It also shows the last 30 days of second opinions once there are any. Missing prices include interrupted requests and older records without a structured charge. A malformed answer can still carry a charge. Check provider billing for the actual total. Opening the page never calls OpenRouter. Restart the admin site after editing local configuration to refresh the display.

## What leaves the machine for a help request

| Eligible review | Allowed evidence |
| --- | --- |
| Harness health | Presence of a late schedule, unresponsive site, large log or write-ahead log, missing or failed background task, idle model task |
| Model GPU | Repeated low activity, heavy usage on another adapter, thermal throttling, repeated heat under load, slower reply or near-full memory during a slower reply |

Each fact is a fixed sentence. No free text, raw readings, exact metrics, machine or process names, paths, usernames, diary, charter, messages, documents, photos, backup details or local model replies. Unknown inputs fail closed. OpenRouter still receives network metadata, account information, timing, model selection and the selected health categories. Treat the timing and the fact of escalation as disclosures. This design cannot hide the event from the supplier.

Only the fixed OpenRouter HTTPS endpoint is allowed. No redirects. Require [structured outputs](https://openrouter.ai/docs/guides/features/structured-outputs), [zero data retention routing and denial of collection](https://openrouter.ai/docs/guides/routing/provider-selection), no provider fallback, 20 seconds and 512 output tokens including reasoning. Price ceilings are $0.10 and $0.50 per million input and output tokens. A provider that cannot meet these requirements may refuse the request. This is separate from the synthetic paid benchmark, which did not test this production route.

## Windows setup

Default is off. No shared config file, existing benchmark key or environment variable enables the feature. Create a dedicated low-limit OpenRouter key per installation. A separate key makes revocation and cost attribution independent of the other machines. Set an account-side cap as the final spending boundary. The daily ledger is local and can be reset by loss or replacement of the database.

In **Settings → OpenRouter key** on the same-user Windows production site, paste a key and save it. This writes a generic Windows Credential Manager entry named `Ghost/OpenRouter` under the account running Ghost. Other software running as that user can access it. Saving a key does not enable cloud calls. **What Ghost runs on** is a separate choice. **The model on this computer** with **Decide here** sends nothing. **Ask when stuck** is `local-first`, **Ask first** is `hosted-first`, and **A model on OpenRouter** is whole-Ghost cloud. The two that ask for a second opinion are not offered while a caretaker is hired, because the caretaker reads every gauge. To stop all calls, dismiss the caretaker too, or delete the key. Reload open chat pages. Revoke unwanted keys at OpenRouter.

Older installations can still read the per-user DPAPI file if the Credential Manager entry is absent. Revoke that older key when replacing it. The legacy PowerShell script only updates that fallback. The saved choice in the installation database overrides older `config.local.json` assistance settings. Credentials stay outside Ghost state and identity backups. Reprovision after recovery. Linux and canary stay local.

## Whole Ghost cloud

This separate mode routes Ghost’s regular text prompts, including Chat and production wakings, through GPT-6 Luna or Claude Haiku 5.5. Local vision, specialist processes, diagnostics and synthetic benchmarks have separate lifecycles. A running local server can stay resident. Cloud replies arrive together. Simple label choices use a strict response schema. For complex formats, grammar instructions in a prompt do not enforce llama.cpp constraints. Existing parsers and validators still apply.

The normal prompt can contain personal data including diary, memories, file information and correspondence. The outbound filter masks the OpenRouter key, configured GitHub backup token and recognizable credentials such as private keys, bearer tokens and password assignments. It cannot recognize every secret. Never paste credentials into Chat. Before sending a whole-Ghost request, the local vault checks the serialized body for saved backup passphrases and recovery keys, including for unplugged drives. A match or unreadable registry blocks transmission. Backup form fields never enter the model prompt. Ghost cannot recognize an unlabeled passphrase it never saved or has forgotten. TLS private keys stay separate from inference. Ghost needs the OpenRouter key for the HTTPS authorization header only.

Only the scheduled health tool above can escalate, from Luna to GPT-6.2 Sol or from Haiku to Claude Sonnet 5.5. Its fixed evidence and one-attempt daily limit still apply. Premium ceilings are $2 input and $10 output per million tokens. **A yearly limit covers every hosted request**, set in [Caretaker → The job](caretaker.md#money). Go reserves the worst-case price before each one and refuses it when the last 365 days could pass the limit. Whole-Ghost cloud can use up a small limit quickly. Each generation or validation retry may incur a charge. Settings shows monthly and lifetime estimates from the local database including help attempts, even after disabling cloud use. Missing prices are unknown. Provider billing is authoritative. Benchmark expenses use a separate ledger.
