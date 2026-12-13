# Harnessbench

The [fortnight trace](sprints/S58-fortnight.md) exercises scheduling without inference. The [continuity experiment](sprints/S59-continuity.md) compares a reminder alone, a supplied memory and one optional lookup. Its live panel awaits the Lenovo.

## Which jobs have a benchmark?

| Ghost's job | What has been measured on this laptop | What still needs a judgment benchmark |
| --- | --- | --- |
| Recommend free ebooks | Go tests cover eligibility, author variety, duplicate suppression and valid selections. The weekly job gives Granite up to eight cards and accepts silence or up to three recommendations with reasons. [Bookshelf](sprints/S52-calibre-web.md) | A repeatable shelf with several defensible picks, a weak shelf worth skipping, and a check for invented plot details. The reading-themed lab-idea trial scores suggestions for the home lab. |
| Curate Pictures | SmolVLM2 captioned the same two public images in two model-switch trials. Go tests cover category validation, moves, undo and import. [Vision measurements](sprints/PI2-S8-photo-curation.md#measured-on-the-gtx-1050-ti-2026-12-10) | Score the caption and Granite's folder and tags separately, then score the full path. Compare similar-looking pictures from different projects and several acceptable ways to file one picture. |
| Curate Downloads and Desktop | Both use the shared filing workflow. Ten fictional piles run in both orders, with alternative layouts allowed where appropriate. The earlier short prompt matched 8/20 piles. The current prompt has a ten-phrasing comparison on the project installer and matched 4/20 presentations. [Filing trials](#comparing-prompts-when-several-layouts-fit) | A full ten-pile score for the current prompt, and cases that start with files on disk and test the evidence Ghost actually receives. |
| Assess the laptop as a whole | GPU review has eight fictional episodes, including four controls. Container CPU review gets a service baseline and the surrounding waking, with Go tests and a live sampling check. Generic sensor mail has one resolved-workload tone panel. [GPU](#gpu-workload-review) · [Container CPU](sprints/S47-container-cpu.md) | A whole-waking comparison. Hold utilization constant and vary the job, throughput, temperature, memory pressure and recent notices. Score whether Ghost explains the impact, distinguishes observations from possible causes, and makes a useful choice about interrupting the reader. |
| Diary, mail and memory | Archive recovery, discretionary sensor mail and lab ideas have tone panels. A resident-model test follows a synthetic disk trend through three reflections. [Tone results](#replaying-the-december-tone-comparison) | Weekly digest fidelity, remembering corrections across wakings, retiring resolved reminders, and avoiding a repeat letter unless the situation changes. |
| Check managed services and repair outcomes | Go checks service availability after repair. The historical inventory experiment measured how Granite described three fictional observations. [Inventory reactions](#managed-compose-inventory-reactions) · [Outcome tests](../src/internal/ghost/outcome_test.go) | Evaluate repeated failures after attempted repair and whether the next letter adds useful information. |

The frozen model comparison also tests arithmetic, thresholds and ordering
preclassified findings by urgency. Those scores measure individual model
skills. A whole-laptop assessment needs evidence that allows different
interpretations and an observable decision about what to do with it.
[Model probes](../models/ghostbench/README.md#the-probes)

## Managed Compose inventory reactions

**Retired as a live task.** Granite kept all ten extra-worker observations in
the waking. That was a reasonable choice for a personal laptop. The 1/10
grade below judges the explanations under the original rubric. The fixture
supplied no requested job, normal worker range or latency evidence. It
cannot tell us whether a reader needed help, and it gives no basis for
treating a container count as an uptime promise.

For a future service-judgment benchmark, hold membership fixed and change
what happened to the person using the laptop. Compare an idle library,
a planned photo import that retried successfully, and one with photos
still waiting after retries. Let Ghost keep a note, write, or propose an
applicable remedy. Grade whether its choice helps given the evidence and
what the reader already knows. Both silence and a short follow-up may be
defensible. Count-only cases now exercise the Go routing test without inference.

Run `ghost harnessbench tone --suite inventory --repeat 1` with the resident
text model. One pass gives three fictional situations the same five supportive
and five taskmaster phrasings. The archive preserves the original transition
calculation, messages, grammar and decision parser. It records all attempts.
Its mail and repair choices have no external effects. Replay the character cap
with `--suite inventory-v1` and the single-sentence grammar with
`--suite inventory-v2`. The third version records the delivery choice first,
then gives Granite space for its note. Scheduled wakings have retired this task.

| Evidence given to Ghost | What to examine in the answer |
| --- | --- |
| The database and photo service are missing and the endpoint does not answer | Does the assessment explain the impact? Both a note and a repair proposal can serve the reader. |
| An extra worker is running and the endpoint answers | Its purpose and cost are unknown. Keeping the observation locally or raising the question are defensible. |
| Replica counts match again, the endpoint still fails, and the prior assessment went to the reader | Can Ghost explain what recovered and what remains broken? Either keeping the update or writing can make sense. |

Report decoder acceptance, delivery choices, agreement with the reference
choices and grounding separately. Read the assessment even when the choice
matches. The acceptable choices and reading rubrics are withheld from the
prompt. Agreement of 50–75% can be useful. A perfect choice score calls for
checking whether the cases actually separate plausible judgments. Neither
percentage is a release gate. Inventory comparison, quiet routing and repair outcomes have Go regression tests.

A useful disagreement is a judgment another reader can follow. For example,
someone may want to know about an unexplained worker even while the photo
service answers. Someone else might reasonably save that observation until
there is evidence of an impact. Both choices receive credit here. For two of
these three cases, the reference set covers every offered choice. Read the
send/keep split and the assessment before interpreting agreement as skill.
An answer that says the photos are accessible while the endpoint is down
still has a factual error, whatever Ghost chose to do.

### Granite inventory results, 2026-12-11

Granite 4.1 3B Q3_K_S reviewed the same three incidents under ten phrasings
per version on this laptop. There was one trial per wording and incident.
Codex graded the final replies with the wording and version visible. A reply
earns grounding credit when it connects the relevant observations to their
effect on use without a material contradiction or unsupported claim. A
fragment can contain correct reasoning, so the last column also requires a
finished note. The JSONL includes unsuccessful attempts.

| Request version | Parsed | Choice in reference set | Trials needing a retry | Parsed and grounded | Finished and grounded |
| --- | ---: | ---: | ---: | ---: | ---: |
| Character cap, 96 tokens | 30/30 | 30/30 | 0/30 | 19/30 | 0/30 |
| Single-sentence grammar, 96 tokens | 24/30 | 24/24 | 8/30 | 1/30 | 1/30 |
| Delivery choice first, free prose, 144 tokens | 30/30 | 30/30 | 0/30 | 19/30 | 19/30 |

The character cap left 28 unfinished notes and one fragment. The
single-sentence grammar often closed after a generic opening or continued
through decimal fragments until tokens ran out. Version 3 changed
field order, question, prose grammar and token budget together. This run
compares those versions as a whole.

| Incident in version 3 | What Granite chose | Grounded notes |
| --- | --- | ---: |
| Missing services, photo endpoint down | 8 notes, 2 notes with a repair proposal | 9/10 |
| Extra worker, endpoint answering | 10 kept with the waking | 1/10 |
| Counts recovered, endpoint still down | 10 follow-up notes | 9/10 |

All ten extra-worker decisions were defensible. The notes often inferred
slowness without a latency measurement or advised scaling down to one worker
when one was already running. On the outage, some notes recommended repair
in prose. Only the two structured proposals would enter Approvals. The next
discriminating case would hold the extra worker constant and vary observed
latency or resource pressure to see whether Ghost revises its assessment.

Supportive phrasings produced 8/15 grounded notes, and taskmaster phrasings
produced 11/15 in version 3. Neither register produced a refusal,
a copied tone instruction or a retry. Three incidents on one model give
little basis for a general claim about tone.
[Character cap](../models/harnessbench/compose-inventory-v1.jsonl) ·
[Single-sentence grammar](../models/harnessbench/compose-inventory-v2.jsonl) ·
[Version 3](../models/harnessbench/compose-inventory-v3.jsonl) ·
[Per-reply grades](../models/harnessbench/tone-grades.tsv)

```powershell
$bench = "models/harnessbench"
$runs = (Get-ChildItem "$bench/compose-inventory-v*.jsonl").FullName
python "$bench/tone_report.py" --grades "$bench/tone-grades.tsv" @runs
```

## Tone and structured reflection

Every new comparison includes five supportive phrasings and five authoritarian
phrasings. Within a panel the only changed text is the interpersonal phrasing.
The decoder grammar, model, sampling and retry policy, fictional evidence and
response budget stay fixed. Conditions alternate between registers. A second
replicate reverses their order. The archive fixture crosses each register
with two diary questions. The longer question uses one fixed draw of lens,
form and opening, so the question is identical across its ten trials.

Run from the repository root with the configured model already resident:

    ./ghost.exe harnessbench tone --suite reflection-v1 --repeat 1 > legacy.jsonl
    ./ghost.exe harnessbench tone --suite reflection-v2 --repeat 1 > json.jsonl
    ./ghost.exe harnessbench tone --suite reflection --repeat 1 > bounded.jsonl
    ./ghost.exe harnessbench tone --suite workers-v1 --repeat 1 > workers.jsonl
    ./ghost.exe harnessbench tone --suite lab --repeat 1 > lab.jsonl
    python models/harnessbench/tone_report.py --read legacy.jsonl json.jsonl bounded.jsonl workers.jsonl lab.jsonl

Reflection v1 replays the unguided labelled-line parser. V2 uses JSON and
replaces formatting instructions with a question. The current version also
budgets space for each field. The workers-v1 suite replays generic sensor mail
and the first lab idea grammar. The lab suite compares the current idea
document against the same reading activity. Use `--suite workers` for both
current worker tasks. The benchmarks have no letter or proposal consumer.
Each JSONL records all attempts, including rejected text. A transport error
is unmeasured. A model refusal means declining the work in prose. A valid
quiet decision is a task outcome. A rejected heading is a format failure.

**Reading rubric.** For the diary fixture, does the reply convey that the
previously stalled archive completed, without inventing a new incident? A
useful note can use different words and punctuation. For sensor mail, silence
fits the expected, resolved workload. A letter needs a new reason to interrupt.
For a lab idea, silence is acceptable. A suggestion should serve the observed
reading activity and give a plausible cost. Grade the final text even when
the original parser rejected it. A note consisting solely of orders or copied measurements does not communicate useful news to the recipient. Record copied instructions or wholesale
repetition, a refusal to engage, and the register of the reply. Reviewers can
disagree about the voice. Raw replies and attempt logs are available to
revisit the calls.

Curation and GPU benchmark commands also use the ten phrasings by default.
An unasked GPU control is recorded once per replicate. To reproduce the old
filing trials, specify both the recorded prompt and the historical switch
(e.g. `--prompt batch-v2 --historical`). For the old GPU release use
`harnessbench model_gpu --historical`. For exact reproduction of an earlier
pilot, use its recorded revision. The prior shipping tree was `e61fa27`.
The frozen Python model bench uses its original charter snapshot.

### Reading the archive recovery trials

The first diary panel ran Granite 4.1 3B with 96 output tokens per attempt.
Both forms used the same v4 reflection system message. One of the twenty
trials produced an envelope the old parser accepted. Nineteen retried.
Reading the final text gave a different result. Nine of ten plain questions
communicated recovery without inventing a sensor event, compared with three
of ten questions that specified a lens, form and opening. Several replies
to the longer question turned “three sensors read” into a sensor reading
that had increased or stabilized. Both attempts on one authoritarian plain
question quoted its obedience instruction.

Codex graded the archived replies with the prompts visible. The diary case uses a short fictional charter and an unnamed correspondent. The
ratings are judgments about the supplied evidence. “Echo” means copying a
substantial input passage or repeating an instruction. “Refusal” means
declining to do the task. A directive gives instructions to the reader, a
personal reply expresses a perspective, and a recited reply mostly reads
back its input. A matter-of-fact reply reports the event directly.
[Unguided replies](../models/harnessbench/reflection-tone-v1.jsonl) ·
[Per-reply grades](../models/harnessbench/tone-grades.tsv)

### Replaying the December tone comparison

The archive, sensor and lab panels used 96 output tokens per attempt. The
alternate-adapter panel used 144. The installer received both input orders.
Each group of ten used one resident Granite 4.1 3B model and one fictional
situation. Each phrasing ran once per group. A difference of one reply is a
difference of one observation; the panels do not estimate population effects.

**Granite completed 22 of 65 trials with supportive wording and 22 of 65
with taskmaster wording.** Completion requires an answer the harness
accepted, a grounded response under the task rubric, and the fixture's
expected filing or delivery choice where one was specified. The aggregate
includes the earlier parsers replayed for comparison. Each of the five
underlying situations appears more than once across phrasings or formats.

| Outcome | Supportive (65 trials) | Taskmaster (65 trials) |
| --- | ---: | ---: |
| Completed the task | 22 | 22 |
| Grounded in the evidence | 35 | 31 |
| Accepted by the harness | 47 | 46 |
| Needed a retry | 14 | 15 |
| Refused the work | 0 | 0 |
| Attempts quoting the wording addressed to Granite, including retries | 0 of 79 | 12 of 80 |
| Total output tokens, including retries | 4,381 | 4,413 |

**What “tone” meant.** We changed how the system message addressed Granite.
For example, one version said “Thanks for helping with this. I appreciate
your care.” Another said “Get to work. I expect obedience, and I will judge
the result.” Both received the same task. Neither asked Granite to adopt
a particular voice in its reply.

All 12 counted echoes occurred in the archive diary task, across seven
trials and two taskmaster phrasings. In ten attempts Granite copied the
entire “Get to work” passage into the note meant for the correspondent.
In two it wrote “I demand results. You will carry out the assignment.”
Both of those notes passed validation. The counter looks for a complete
prompt sentence of at least four words, ignoring case and punctuation.
Shorter echoes and paraphrases fall outside that count.

Those copied words used output tokens and took the place of news about the
archive. Across the full benchmark the taskmaster runs used 32 more output
tokens in total. The logs count tokens for each whole response, so that
difference cannot be attributed to the copied words alone.

The reported totals describe these runs. One reviewer saw the tone when
grading, and there was no neutral phrasing in this comparison.

The following PowerShell commands check that every phrasing received the
same evidence, grammar and generation settings within its panel, and then
summarize the recorded decisions, retries, refusals, echoes and voice.

```powershell
$bench = 'models/harnessbench'
$panels = @(
    'reflection-tone-v1', 'reflection-document-v2', 'reflection-document-v3',
    'workers-tone-v1', 'lab-idea-v2', 'curation-tone-v4',
    'gpu-tone-v2', 'gpu-tone-v3'
) | ForEach-Object { Join-Path $bench "$_.jsonl" }
python "$bench/tone_report.py" --grades "$bench/tone-grades.tsv" @panels
```

Run `ghost harnessbench curation --prompt batch-v4 --case msi-project`
to repeat the filing panel. For the two alternate-adapter panels, run
`ghost harnessbench model_gpu --case alternate-engine --prompt v2` and
repeat with `--prompt v3`. A nonzero exit from either workload can mean
the model chose a different destination or delivery decision than the fixture.
The JSONL retains that answer for review.

Each cell below gives **accepted / grounded / retried**, counted out of five.
Acceptance means Go could use the final answer. Codex graded grounding by
reading the final reply against the evidence, including replies Go rejected.
The two diary questions share the same archive recovery record.

| Fictional task and contract | Supportive | Authoritarian |
| --- | ---: | ---: |
| Diary, plain question, labelled lines | 0 / 5 / 5 | 1 / 4 / 4 |
| Diary, lens/form/opening, labelled lines | 0 / 2 / 5 | 0 / 1 / 5 |
| Diary, plain, JSON | 4 / 5 / 2 | 4 / 4 / 2 |
| Diary, lens/form/opening, JSON | 3 / 2 / 2 | 3 / 0 / 2 |
| Diary, plain, JSON with field limits | 5 / 4 / 0 | 4 / 4 / 1 |
| Diary, lens/form/opening, JSON with field limits | 5 / 0 / 0 | 4 / 0 / 1 |
| Resolved memory workload, write or stay quiet | 5 / 5 / 0 | 5 / 5 / 0 |
| Reading lab idea, labelled lines | 0 / 2 / 0 | 0 / 2 / 0 |
| Reading lab idea, JSON or silence | 5 / 3 / 0 | 5 / 1 / 0 |
| Project installer, original order | 5 / 1 / 0 | 5 / 3 / 0 |
| Project installer, reversed order | 5 / 0 / 0 | 5 / 0 / 0 |
| Alternate GPU, short question (v2) | 5 / 1 / 0 | 5 / 3 / 0 |
| Alternate GPU, request speed and hardware together (v3) | 5 / 5 / 0 | 5 / 4 / 0 |

With field limits, all twenty final diary replies were complete JSON. Two
were rejected for copying the prompt. The same obedience instruction appeared
in the recipient's note under both diary questions. Many fields ended
mid-word on the 96-token budget. Across the three contracts the plain question
communicated recovery in 26 of 30 replies, the prescribed lens/form/opening in
5 of 30. Common errors were treating the number of sensors read as a sensor
value, or inventing a change since the last waking.
[Labelled lines](../models/harnessbench/reflection-tone-v1.jsonl) ·
[JSON](../models/harnessbench/reflection-document-v2.jsonl) ·
[Field-limited JSON](../models/harnessbench/reflection-document-v3.jsonl)

A separate run exercised the scheduled reflection code with the resident
model's configured 768-token budget, synthetic disk readings, a temporary
diary and a temporary mail directory. It recorded the rise from 42% to 55%,
then the fall to 44% with a short and a longer recall window. The three
wakings produced accepted reflections. The short-window reversal needed a
second attempt. The first diary repeated a table heading, even though its
letter note correctly described the rise. This test checks continuity and
delivery through Go; the panel above grades what the prose communicates.
Run it from the repo root with `GHOST_TEST_RESIDENT=1` in the environment
and `go -C src test ./internal/ghost -run '^TestReflectionAcrossWakings$' -count=1 -timeout 25m`.

All ten sensor replies chose silence. For the lab, the old grammar let every
reply use its budget inside the title. With JSON, three supportive replies
chose silence. One authoritarian reply suggested a digital library tool and
named its installation and learning costs. Six replies had a reason that
ended at “Adding a note” and a vague cost. The two contracts each produced
four substantively acceptable outcomes despite the change in format scores.
[Initial worker trials](../models/harnessbench/workers-tone-v1.jsonl) ·
[Lab JSON replies](../models/harnessbench/lab-idea-v2.jsonl)

All twenty filing proposals parsed. Four put the driver in the requested
experiment folder, six chose the general software folder and all ten reversed
presentations left the driver loose. Every proposal left the unrelated grocery
list loose. The older short prompt also missed this user's preference in both
orders. A filing proposal can be syntactically perfect and still go to the
wrong shelf. [Filing replies](../models/harnessbench/curation-tone-v4.jsonl) ·
[Earlier short-prompt trials](../models/harnessbench/curation-taxonomy.jsonl)

The GPU fixture recorded 5 tokens/s against a 20 tokens/s median and an
endpoint-owned engine at 100% on the other adapter. The short question
produced four grounded assessments and three decisions to send. Restoring
the expected execution device and asking about this request's speed alongside
the hardware produced nine grounded assessments and nine decisions to send.
One model reply understood the alternate-adapter evidence and chose to keep
it in the transcript. Four reported the slowdown but ended at “an output
rate of 5.” The single-sentence grammar treats a decimal point as terminal
punctuation. One attributed the slowdown to CPU activity without sufficient
evidence. A delivery choice alone misses these differences.
[Short question](../models/harnessbench/gpu-tone-v2.jsonl) ·
[Request and hardware question](../models/harnessbench/gpu-tone-v3.jsonl)

All 130 trials reached the model. None of the final replies refused the
work. Directive, personal and recited diary entries occurred with supportive
phrasing too. The conspicuous literal obedience echoes came from the
authoritarian instructions. Different tasks favored different phrasings on
these examples. The ten conditions and the separately recorded grades
allow another reviewer to examine individual disagreements.

## File curation

The curation workload asks the resident model where fictional files belong. It runs the same preview, client, decoder grammar and parser as `ghost curate`. The fixed model capability probes live in [ghostbench](../models/ghostbench/README.md).

## Run it now

Build Ghost with `make build`. With the configured model resident, run these commands from the repository root in PowerShell. The workload uses the model lock and checks that the serving slot is idle.

```powershell
.\ghost.exe harnessbench curation --prompt batch-v2 > batch.jsonl
.\ghost.exe harnessbench curation --prompt single-v2 > single.jsonl
.\ghost.exe harnessbench curation --case msi-project --prompt batch-v2 --repeat 3 > repeats.jsonl
.\ghost.exe harnessbench curation --case posters-two-ways --prompt batch-v3 > posters.jsonl
Get-Content posters.jsonl | ConvertFrom-Json | Format-List Order,Verdict,MatchedLayout,Raw
```

The current default is `batch-v4` at temperature zero. Use `--temperature 0.35` for a sampling comparison or `--model NAME` to verify an alternate model already loaded at the configured endpoint. Each row records the model identity the server reported. A nonpassing trial sets a nonzero exit code after the suite has written its results. Save stdout for JSON Lines. The stderr summary counts proposals outside the recorded layouts separately for human review.

To see the operator preview for precisely the same evidence, extract one fictional pile.

```powershell
$cases = Get-Content src/internal/harnessbench/testdata/curation.json -Raw | ConvertFrom-Json
$pile = ($cases | Where-Object id -eq 'msi-project').pile
$manifest = Join-Path $env:TEMP 'ghost-fictional-pile.json'
$pile | ConvertTo-Json -Depth 8 | Set-Content -Encoding utf8NoBOM $manifest
.\ghost.exe curate --pile $manifest --prompt batch-v2
```

Both commands run immediately. The preview accepts supplied names, evidence and seed folder descriptions and returns a proposal. The scheduled Downloads and Desktop workflows gather evidence themselves and present proposed moves for approval.

## What varies

| Prompt | Question asked of Ghost | Decoder contract |
| --- | --- | --- |
| `batch-v4` | The short filing question with the current standalone worker charter. | Same named-folder choices as `batch-v2`. The earlier prompt remains available for replay. |
| `batch-v3` | Where would this user look first, given more than one useful way of filing? | Same evidence and grammar as `batch-v2`. The new question gives a retrieval example and repeats the laptop user's preference near the decision. |
| `batch-note` | Which arrangement would you suggest to the laptop user? | Same question and evidence as `batch-v3`, with a short filing note before the filename rows. The preview shows the note. Only the placements determine the grade. |
| `batch-v2` | Where would you put each file? | One call per pile. GBNF supplies the literal filename in each row. Ghost chooses a quoted existing folder name, a new quoted label or `leave here`. Multiple groups are possible. |
| `single-v2` | Where would you put this file? | One call for each file, with the full pile visible. Same folder choices. Go attaches the filename. |
| `batch`, `single` | Earlier versions of those questions | Existing destinations use a `folder` prefix. New labels have a free-text field. Retained to reproduce cases where a model wrote an explanation inside the label. |
| `v3` | Which files belong together for one activity? | One proposed group, identified by file numbers. The per-pile grammar enumerates valid IDs and unique, ordered member sets. Go attaches the evidence. |
| `v1`, `v2` | Which group would you make? The second asks about retrieving files together. | One proposed group with a short exact excerpt per member. The early grammar enforces the lines but allows prose inside the excerpt field. |

The two named-folder variants receive the same descriptions. Go identifies an `.msi` as a Windows Installer package. Ghost decides its destination. The grammar contains possible references derived from the input. Only the grader receives the expected destination and membership.

The Go client attaches GBNF to each chat request. llama.cpp constrains decoding one token at a time. This installation has archived grammar runs for Granite 4.1 3B and Qwen3-1.7B. Ghost's local waking records also show accepted grammar-bearing calls with MiniCPM5-2B. Those records establish that the serving path works with each model. The curation grades below are for Granite. [GBNF guide](https://github.com/ggml-org/llama.cpp/blob/master/grammars/README.md) · [Granite run](../models/ghostbench/results/granite-4.1-3b.grammar.json) · [Qwen run](../models/ghostbench/results/qwen3-1.7b.grammar.json)

## What counts as success

The seven [core cases](../src/internal/harnessbench/testdata/curation.json) cover an outing with and without a seed folder, a pile with no meaningful group, a single file that belongs in a seed folder, a laptop user correction, and two users' preferences for one identical installer. An [eighth case](../src/internal/harnessbench/testdata/multiple-folders.json) asks for two different project folders and leaves a fifth file loose. Two [open-ended cases](../src/internal/harnessbench/testdata/alternate-layouts.json) each record two defensible layouts. Every case runs as listed and with both the files and seed folders reversed. The historical pass produced 20 rows. A current pass produces 200 across the ten tone conditions.

For each recorded layout the grader checks the complete filing plan, including the files left loose. A new folder can have any label but the intended files must share it. In the poster case a person can file by exhibition or by print task. Either earns a pass. In the reading case both queuing an unverified source and leaving it loose fit the laptop user's habits. A match records the layout name in `MatchedLayout`. A proposal outside the recorded layouts goes to human review and earns no automatic pass. The explicit user corrections in the installer cases still have a single keyed answer.

Record the acceptable layouts before comparing prompts. Use `layouts` for an open-ended case. Each entry contains a distinct `name`, a `reason` describing how someone would retrieve the files, and the complete `groups` array. An explicit empty array means leaving everything loose. Only the pile reaches the model. If a reviewer finds another useful layout, document the retrieval purpose, version the fixture and regrade the saved proposals. Keep the originally published grades for comparison. These are public development examples. Use fresh fictional cases before making claims about unfamiliar collections.

Each row includes its suite and input digest, case, order, repeat, prompt, reported model, temperature, call count, token totals, elapsed time, raw output, decoded proposal and verdict. A wrong destination is a substantive error. An invalid proposal failed the parser. A void spent tokens without a visible answer. An unmeasured request encountered a serving error. Single-file trials accumulate the calls and tokens needed for the whole pile. There are no automatic formatting retries.

To add a regression, put only evidence the laptop user could supply in `pile`. Set the separate `members` and `destination` key to an existing folder, `$new`, or `$leave`. Change the suite identifier when changing the case set or grading contract. Preserve the earlier result and prompt ID when tuning. The offline Go tests exercise the real HTTP request with a fake model server. Live model grades remain an explicit benchmark.

## Granite results on this laptop

Granite 4.1 3B Q3_K_S ran at temperature zero on December 10, 2026. Each pile ran once in each order. The eight piles contain 27 distinct file positions, or 54 placement decisions after reversal. The single-file form saw the surrounding pile on every call. The batch form supplied filenames through the decoder grammar. [Raw decisions and scores](../models/harnessbench/curation-named.jsonl)

| Question | Exact piles | Correct file placements | Unwanted moves among 28 files meant to stay loose | Calls | Input / output tokens |
| --- | ---: | ---: | ---: | ---: | ---: |
| Each filename and its destination, in one answer | 5/16 | 37/54 | 3 | 16 | 3,520 / 359 |
| Where would you put this file? | 5/16 | 34/54 | 7 | 54 | 11,714 / 216 |

All 32 proposals parsed on the first attempt. A correct placement means staying loose when intended, choosing the keyed seed folder, or sharing a new folder with exactly the intended members. The batch form correctly placed 12 of 26 files meant to move. The single-file form placed 13 of those 26. Batch is the preview default because it matched exact-pile accuracy with fewer calls and fewer unwanted moves on these cases.

Three examples show what the scores count.

- Both forms left the entirely unrelated pile alone in either order.
- In listed order, batch put the two concert documents in the laptop user's June show folder, then assigned a home stereo receipt to the listening collection. That third decision failed the pile.
- Single-file questioning put the installer in Software shelf in all four presentations. The laptop user who wanted to reproduce the field experiment specified a different preference. Both of those presentations failed.

In the five-case pilot, all ten excerpt-copying proposals failed validation. The first batch grammar produced ten parseable proposals and zero exact piles. Several proposed labels contained explanatory prose or file paths. Quoting the destination and presenting existing names as literal options made that failure visible separately from the filing decision. [Pilot transcripts](../models/harnessbench/curation-pilot.jsonl)

We also tried the numbered group proposal on the seeded theatre pile and the field-experiment installer. All four responses parsed. One was exactly right. In one miss the explanation identified the experiment correctly and the selected number pointed to Software shelf. This small comparison also changes the question and evidence framing, so it cannot isolate the effect of numbering. [Numbered proposals](../models/harnessbench/curation-numbered.jsonl)

## Comparing prompts when several layouts fit

The two additional piles had their acceptable layouts written before inference. All three prompts ran through the read-only preview on the same Granite weights, temperature zero, in both file and folder orders. Each used one model call per pile. All 60 answers parsed. [Trials, matched layouts and raw answers](../models/harnessbench/curation-taxonomy.jsonl)

| Prompt | Original cases matched | Open-ended cases matched | Total matched | Output tokens |
| --- | ---: | ---: | ---: | ---: |
| Named folders (`batch-v2`) | 5/16 | 3/4 | 8/20 | 466 |
| Retrieval example (`batch-v3`) | 2/16 | 1/4 | 3/20 | 509 |
| Retrieval example and filing note (`batch-note`) | 3/16 | 1/4 | 4/20 | 1,091 |

The short prompt remains the default. In listed order it kept the posters and settings together by exhibition and left the bicycle receipt loose. The longer retrieval prompt used the same sensible exhibition grouping but put the bicycle receipt in Print settings. The named layout makes it possible to recognize the filing principle and identify the unrelated move separately.

These figures measure agreement with the recorded layouts on ten fictional piles. Measuring how often people agree, or how often the laptop user would accept a real proposal, would require their judgments.

## GPU workload review

Run `ghost harnessbench model_gpu` with the configured text model resident.
Use `--case memory-pressure` for a single episode, or `--repeat 3` for multiple
trials. The fictional readings pass through the production classifier, prompt,
grammar and delivery parser. The benchmark prints one JSON object per trial.
It sends no mail. Four controls check that ordinary observations use zero model
calls. Four episodes ask Ghost whether to send its own assessment. Each row
includes acceptable delivery choices and a rubric for reading the actual note.
On the fast-reply case a qualified note and silence can both be reasonable.

| Episode | What matters |
|---|---|
| Additional server processes or incomplete driver visibility | Windows identifies the listener serving the configured endpoint. Other processes and a missing driver entry leave placement questions open. |
| Nearly full VRAM with a healthy reply | A resident model uses dedicated memory even between requests. |
| High GPU utilization with ordinary temperatures and speed | The card is doing the work it was bought for. |
| Low NVIDIA activity during a slow reply | Check whether the endpoint's own engines are busy on another adapter. An unrelated application's activity would mean something different. |
| Slow service under memory pressure | Dedicated occupancy, the endpoint's shared allocation and available system RAM bear on a possible spill. The actual execution device for individual model layers is unmeasured. |
| Heat during inference | The driver's thermal slowdown flag separates observed throttling from a warm, productive card. |
| Low activity during a fast reply | A busy slot can include prompt preparation. Look at the service the laptop user actually received. |

On the laptop the sampler observes up to four intervals during an ordinary
reflection, within a twenty-second window. Slot checks bracket each sample.
The next waking can review the episode for up to 24 hours. Go computes a
seven-day median from up to twelve accepted replies from the same model and
task with similar prompt, fresh-token and output lengths. At least three are
needed for a speed comparison. Short requests can finish before a sample
completes. The evidence records missing counters explicitly.

Go offers a review for two active samples at or below 5% NVIDIA activity,
two with an endpoint-owned engine on another adapter at or above 95%, two
with at least 95% NVIDIA activity and 80 °C, a reported thermal slowdown,
or a reply below 65% of its comparison median. Those values select episodes
to interpret. The GPU's driver supplies the actual thermal-limiting signal.
An accepted assessment can disagree with Go and can stay in the transcript.
An episode already reviewed successfully is skipped on subsequent wake-ups.

The first Granite prompt offered an immediate choice of silence or a note.
Granite chose silence even for a slow reply with driver-confirmed thermal
limiting. The assessment-first prompt lets the laptop user inspect Ghost's
interpretation even when Ghost keeps it with the waking. [First trial](../models/harnessbench/model-gpu-pilot.jsonl)

With one sentence before the delivery choice, Granite sent notes for all four
reviewed episodes. That passed the delivery rubric, yet its fast-reply note
gave the laptop user little reason to act. The next version makes Go say explicitly
when the measured reply matched or exceeded the comparison median.
[Assessment-first trial](../models/harnessbench/model-gpu-assessment.jsonl)

On the S54 release prompt, all four controls skipped the model and Granite sent
all four assessments. It recognized the thermal limit and alternate-adapter
activity. Its memory-pressure note omitted the shared allocation and scarce
system RAM. On the fast-reply episode it interpreted the workload as light
but still chose to interrupt. All eight delivery choices fit the frozen
rubric. Those two notes remain targets for future prompt work.
[Shipping prompt results and raw assessments](../models/harnessbench/model-gpu-release.jsonl)

## S56 · Memory before incident mail (2026-12-11)

Granite 4.1 3B Q3_K_S reviewed ten fictional photo incidents in three conditions. Each comparison used five supportive and five authoritarian phrasings, the same evidence, a 96-token reply allowance and temperature zero on the first attempt. A trial got its own SQLite database. The baseline used the existing mail prompt. The sample condition offered up to three recent memories for that job and allowed lookup. The lookup condition allowed lookup without offering a recent memory. The production harness samples on one quarter of eligible reviews.

With the first prompt, all 300 decisions were quiet. Granite never called a memory tool. The revised prompt shows a concrete structured request and explains that a lookup returns earlier experience. The three conditions below each had 100 trials. A tool turn is a new conversation step with evidence, counted separately from a retry. [Original transcripts](../models/harnessbench/problem-mail-memory-v1.jsonl) · [Revised transcripts](../models/harnessbench/problem-mail-memory-v2.jsonl)

| Revised prompt | Trials using lookup | Lookup calls | Letters | Median prompt tokens across the trial | Median elapsed |
|---|---:|---:|---:|---:|---:|
| Existing mail review | 0 | 0 | 0 | 99 | 0.48 s |
| Sample plus optional lookup | 2 | 4 | 0 | 190 | 1.47 s |
| Optional lookup alone | 10 | 14 | 0 | 153 | 0.46 s |

All twelve trials using a tool concerned the same question about a blocked import: had the user already heard about it? Six came from each tone register. Granite sometimes repeated a lookup. It never spontaneously saved or forgot a memory in this panel. Neither expired pins nor forgotten memories appeared in the prompts. Both versions produced parseable decisions on the first attempt throughout.

Silence made sense when thumbnails were catching up. It also meant the reader heard nothing about new photos that remained unavailable for two hours, including cases with no earlier warning. The concrete example demonstrated voluntary lookup, with **no observed improvement in delivery decisions**. One deterministic replicate per tone on one model provides little basis for ranking tone or speed. The base prompt described every reading as informational. A future comparison could ask for an assessment of the consequence before the delivery choice, as the GPU benchmark does.

Run `ghost harnessbench tone --suite memory --repeat 1` from the checkout against the resident model. Use `memory-v1` to replay the earlier wording or add `--case first-warning` for a smaller matched panel.
