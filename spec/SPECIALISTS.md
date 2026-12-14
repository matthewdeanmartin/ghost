# Resident specialists on B-G9

Experiment ideas for [M7](ROADMAP.md#m7--a-second-ghost). No additional resident service is required yet. The first question for each candidate is whether it improves a real job enough to justify its CPU time, memory and interference with the foreground application.

## Which experiments deserve time?

| Job | Smallest useful output | Test against | Failure to watch for |
| --- | --- | --- | --- |
| Retrieve a memory by meaning | Local text embedding or reranker returns three existing record IDs | Current word search with paraphrases, typos and a misleading near match | “Did the pictures make it?” retrieves a different batch. Go still checks the exact receipt ID. |
| Find visually related images | Image embeddings rank a contact sheet of similar pictures | Exact hashes and perceptual hashes on resized, cropped and captioned copies | Different jokes using the same template appear identical. A person selects what to keep. |
| Read small print | OCR returns text and bounding boxes for Qwen to use when a screenshot is hard to read | Qwen alone at the same thumbnail size | A wrong digit changes a date or error code. Preserve the crop for review and keep text local. |
| Triage log excerpts | A routing Bee selects one existing category or abstains | Event IDs and Go rules on unseen logs with similar wording and different causes | A new cause gets buried. Keep all original events visible. |
| Speak a local alert | On-device speech reads a short approved sentence | Windows built-in voice and a notification sound | False alarms, private details heard by visitors and repeated interruptions. The normal notification remains available. |
| Dictate a reminder | Push-to-talk transcription drafts a note | Typing time and correction count | Wrong drive, number or negation. Confirm the draft. No always-listening microphone or spoken approvals. |

Start with retrieval. S59 can measure whether a relevant receipt reaches the prompt independently of whether Ghost acts on it. For a second text experiment, ask a Bee to select existing evidence lines for Granite rather than write a summary. Go checks line IDs and preserves mandatory facts. [GLM-Edge's route scores](../models/beebench/FLEET.md) warrant a holdout test. The [summary trial](../models/beebench/SUMMARY.md) produced just one ready draft in 60.

## Admission test

Compare Go alone, resident Granite, one specialist on demand and the same specialist kept warm. Include startup, queue wait and restoration if a model is displaced. Stagger CPU-heavy requests. Replay identical tasks while typing, loading a local page and playing media. Measure peak combined memory, foreground latency, time to a usable answer, CPU seconds and correct results per minute. Stop a configuration that exceeds the configured one-third memory budget or makes the desktop intrusive. Keep the Lenovo policy independent.

Voice alerts would be opt-in, rate-limited and quiet-hours aware. Only a preselected urgent condition with fresh evidence can trigger a local phrase. Use a neutral message such as “Please check Ghost when you can.” Avoid speaking filenames, diary entries or model-generated instructions. An offline PC cannot report its own emergency. A paired peer would need a separate monitoring grant.
