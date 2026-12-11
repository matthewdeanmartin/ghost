# S56 · Memory during a job

Design discussion, 2026-12-11. The production harness currently gives daily
reflection a recent diary window, the weekly digest, open reminders and incoming
correspondence. Ghost can write and retire a reminder. It cannot look up a
memory midway through deciding whether to send a letter.

## What belongs in the next prompt?

| Source | Why bring it up? | When does it leave? |
|---|---|---|
| Laptop user | A message like “I'm importing my photos this afternoon” can explain current activity. Show its sender and arrival time. | The pin expires 24 hours after arrival, even if the laptop slept for most of that time. Reading it does not restart the clock. |
| Go | A recent event such as “the import finished” can help a workflow interpret what it observes. Identify the component, time and supporting record. | Expire the message automatically. A shorter event-specific lifetime may make sense. The underlying measurement keeps its own history. |
| Ghost | A workflow can keep something it learned for another occasion. Show when Ghost wrote it, which job it came from and the evidence it referred to. | Ghost can look it up later or forget it. Frequency of display alone says little about its future usefulness. |

These are the three sources identified so far. The existing diary and digest
already serve reflection. Whether the diary is a fourth source a job should
be able to consult is open. The charter supplies identity. A human approval,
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

The first workflow and the possible fourth source are still open. No general
memory prompt or new expiry rule has shipped with this brief.
