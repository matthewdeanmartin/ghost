# S56 · Memory during a job

Implemented for discretionary problem mail, 2026-12-11. The harness gives daily
reflection a recent diary window, the weekly digest, open reminders and incoming
correspondence. During a problem review Ghost can consult its memories before choosing whether to send a letter.

## What belongs in the next prompt?

| Source | Why bring it up? | When does it leave? |
|---|---|---|
| Laptop user | A message like “I'm importing my photos this afternoon” can explain current activity. Show its sender and arrival time. | The pin expires 24 hours after arrival, even if the laptop slept for most of that time. Reading it does not restart the clock. |
| Go | A recent event such as “the import finished” can help a workflow interpret what it observes. Identify the component, time and supporting record. | Expire the message automatically. A shorter event-specific lifetime may make sense. The underlying measurement keeps its own history. |
| Ghost | A workflow can keep something it learned for another occasion. Show when Ghost wrote it, which job it came from and the evidence it referred to. | Ghost can look it up later or forget it. Frequency of display alone says little about its future usefulness. |

These are the three sources for S56. Go may offer a memory and Ghost may
ask for it later. Both paths retrieve the same record, attributed to Ghost.
The diary and digest serve reflection. The charter supplies identity. A human approval,
a measured temperature and Ghost's recollection each have different authority.
Recalling a past approval cannot authorize another action.

## A first trial

Consider a photo worker that stays busy after an import. In one earlier
episode thumbnails finished successfully after an hour. In another, the queue
stalled and a restart helped. Today's queue and endpoint readings distinguish
those cases. Ghost might consult the earlier episode before emailing, decide
someone should hear about a difference, or leave the matter quiet.

- Go can occasionally offer a recent memory associated with this job. Select
  only from eligible memories and cap their combined tokens. Record the sample
  decision so a benchmark can replay the same waking. The inclusion rate and
  size budget are things to measure on this laptop.
- Give a participating workflow a bounded local lookup. It can request related
  memories in ordinary words and see dated matches and their sources before
  deciding what to do. An empty result is a valid answer. The existing task
  still works when the workflow skips lookup or the store is unavailable.
- Give Ghost optional ways to remember and forget during that workflow. Use
  grammar-constrained fields for the operations. Go records a write once
  across retries and limits forgetting to Ghost's own memories. A forgotten
  memory leaves future samples and lookup results.
- Budget messages, samples and lookup results together against the model's
  actual remaining context. Reserve room for current evidence and the answer.
  A year of stored history must cost the same maximum prompt space as a week.

Try one user-facing concept called **Memory** for what Ghost chose to
remember. An old Note to Self can be shown there with its original wording and
source. The transcript should show what Go offered, what Ghost asked for,
what came back, what it kept or forgot, and the eventual action. Keep decisions
and feedback legible where the proposal or finding lives. For example, distinguish
“The laptop user declined the restart” from “Go inferred feedback from that
decline.” Show the configured display name where authorship is known. The
existing automatic Docker restart path also stamps its decision as
`operator`, so historical attribution needs evidence before naming a person.

## How to tell whether it helped

Use a fictional workload with an active user message, the same message just
after expiry, an earlier recovery, an earlier failed repair, irrelevant history,
a forgotten memory and an empty store. Hold today's readings fixed while
changing the relevant past. Also hold the past fixed and change whether the
queue is progressing today.

Compare today's harness, occasional job-related memories and optional lookup.
Measure grounded decisions, unnecessary mail, missed useful mail, prompt
tokens, latency and whether Ghost actually used the evidence. Score several
reasonable decisions where appropriate. Test expiry, provenance, retrieval
after forgetting, retry safety and the token ceiling deterministically.
Exercise new prompt phrasing with the existing ten-tone harness protocol.

## Shipping behavior

After a reading qualifies for a discretionary sensor, GPU or container CPU
mail review, the current voice can recall, remember or forget and then choose
delivery. A direct mail or quiet decision takes one model call. At most two
tool calls precede the delivery choice. Recorded wakings show the request,
dated evidence, tool result and decision. Mandatory Go rule notices continue
on their own path.

A stable hash of run and job offers up to three recent memories on one quarter
of reviews. Lookup matches words across Ghost's memories and returns up to
three, including their source job and time. A forgotten entry drops out of
both paths. Go tokenizes the actual conversation, caps the added context at
480 tokens and reserves the completion budget. Each inclusion rate and limit
is a starting value for the laptop.

Memory shows active user pins, accepted replies and checked repair receipts.
Each expires 24 hours after arrival or observation. Ghost's own entries carry
a source waking. Existing feedback and decisions have a separate, collapsible
history with attribution and source runs. Legacy reminders retain their
original retirement policy; new Ghost memories stay eligible until put away.
The demo uses the same page with fictional data.

Run `ghost harnessbench tone --suite memory --repeat 1` for the matched panel.
Use `--case repeat-warning` for a single scenario. Granite voluntarily used lookup in 12 of 200 tool-enabled trials with the revised prompt. It still stayed quiet on every case, including first warnings about blocked photos. [Measured results and raw transcripts](../HARNESSBENCH.md#s56--memory-before-incident-mail-2026-12-11)
