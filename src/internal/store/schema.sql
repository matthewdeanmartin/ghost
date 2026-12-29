-- schema.sql -- the ghost's memory of what it saw and what it said.
--
-- Two ideas shape this file.
--
-- 1. RAW AND JUDGED ARE SEPARATE. `reading` holds what a sensor measured;
--    `finding` holds what the model decided that means. They are different kinds
--    of fact with different trust levels. When the model says something strange
--    you need the unjudged number to compare against -- and that comparison is
--    the whole point of the approval screen (spec/HISTORY.md, S5). It is also what
--    makes recorded fixtures possible: a real reading IS a fixture.
--
-- 2. THE OBSERVATION RECORD IS APPEND-ONLY. The admin site may write human
--    decisions (`approval`) but may never touch what the ghost observed. The
--    triggers at the bottom make that structural rather than a convention,
--    because a trigger survives a careless refactor and a comment does not.

PRAGMA journal_mode = WAL;        -- the admin site reads while the ghost writes
PRAGMA foreign_keys = ON;

-- A decision is retained even when no sensor or model was called.
CREATE TABLE IF NOT EXISTS job_attempt (
 id INTEGER PRIMARY KEY,
 run_id TEXT NOT NULL,
 job TEXT NOT NULL,
 period TEXT NOT NULL,
 state TEXT NOT NULL,
 reason TEXT NOT NULL,
 started_at TEXT NOT NULL,
 finished_at TEXT
);
CREATE INDEX IF NOT EXISTS job_history ON job_attempt(job,state,id);
CREATE INDEX IF NOT EXISTS job_period ON job_attempt(period,state,job);
CREATE INDEX IF NOT EXISTS job_run ON job_attempt(run_id,id);
CREATE TABLE IF NOT EXISTS availability (
 singleton INTEGER PRIMARY KEY CHECK(singleton=1),
 since INTEGER NOT NULL,
 seen INTEGER NOT NULL
);

-- ---------------------------------------------------------------- observation

-- One row per sensor execution. Raw, unjudged.
-- Columns added after a table first shipped are NOT in the CREATE statements
-- below: CREATE IF NOT EXISTS never alters an existing table. They are listed,
-- with their reasons, in migrate.go, which adds whichever are missing.

CREATE TABLE IF NOT EXISTS reading (
  id          INTEGER PRIMARY KEY,
  run_id      TEXT    NOT NULL,
  sensor      TEXT    NOT NULL,
  taken_at    TEXT    NOT NULL,          -- RFC3339, UTC
  ok          INTEGER NOT NULL,          -- 0 = the sensor itself failed
  err         TEXT,
  payload     TEXT    NOT NULL           -- JSON; each sensor has its own shape
);
CREATE INDEX IF NOT EXISTS reading_run  ON reading(run_id);
CREATE INDEX IF NOT EXISTS reading_time ON reading(sensor, taken_at);
CREATE INDEX IF NOT EXISTS reading_taken_at ON reading(taken_at);

CREATE TABLE IF NOT EXISTS job_activity (
 id INTEGER PRIMARY KEY, job TEXT NOT NULL, activity TEXT NOT NULL,
 quantity INTEGER NOT NULL CHECK(quantity > 0), at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS job_activity_at ON job_activity(at);

-- One row per ghost wake-up. The audit trail.
CREATE TABLE IF NOT EXISTS run (
  run_id      TEXT PRIMARY KEY,
  started_at  TEXT NOT NULL,
  ended_at    TEXT,
  trigger     TEXT NOT NULL
                CHECK (trigger IN ('schedule','manual','catchup','sim')),
  outcome     TEXT CHECK (outcome IS NULL OR
                          outcome IN ('ok','partial','failed')),
  note        TEXT
);

-- One row per thing the ghost decided to say.
CREATE TABLE IF NOT EXISTS finding (
  id          INTEGER PRIMARY KEY,
  run_id      TEXT    NOT NULL,
  reading_id  INTEGER REFERENCES reading(id),
  -- The CHECK mirrors finding.gbnf's enum exactly. If the grammar and the
  -- schema ever disagree, this insert fails loudly instead of storing junk.
  severity    TEXT    NOT NULL
                CHECK (severity IN ('info','warning','critical')),
  sensor      TEXT    NOT NULL,
  body        TEXT    NOT NULL,
  model       TEXT    NOT NULL,
  prompt_tok  INTEGER,
  out_tok     INTEGER,
  gen_tok_s   REAL,
  -- A void completion is a MISSING measurement, not a wrong answer: the model
  -- spent its whole budget on the reasoning channel and never answered. See
  -- models/FINDINGS.md section 5.1 -- this distinction rescued the chosen model
  -- from a false verdict, so it is recorded rather than inferred.
  voided      INTEGER NOT NULL DEFAULT 0,
  -- The stance Go computed, and the runbook response the model chose.
  --
  -- These are IDENTIFIERS, not prose, and that is the point: "which stance
  -- fired and which response was picked" is a pair you can compute statistics
  -- over. A letter is prose. internal/signal needs the former.
  stance      TEXT,
  response    TEXT,
  -- One sentence of the model's own reasoning, emitted before the answer.
  -- Nothing branches on it. It is kept because a wrong `response` is almost
  -- undiagnosable without it, and because a model that is allowed to reason
  -- answers better than one squeezed to a single word.
  because     TEXT,
  created_at  TEXT    NOT NULL
);
CREATE INDEX IF NOT EXISTS finding_run ON finding(run_id);

-- Only pending, fully rendered messages live here. The committed copy lives in Maildir.
CREATE TABLE IF NOT EXISTS outbox (
 message_id TEXT PRIMARY KEY, run_id TEXT NOT NULL, subject TEXT NOT NULL, body BLOB NOT NULL
);
CREATE TABLE IF NOT EXISTS letter (
  id          INTEGER PRIMARY KEY,
  run_id      TEXT NOT NULL,
  message_id  TEXT NOT NULL UNIQUE,
  subject     TEXT NOT NULL,
  path        TEXT NOT NULL,
  created_at  TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS book_review (
  run_id TEXT NOT NULL REFERENCES run(run_id),
  work TEXT NOT NULL,
  author TEXT NOT NULL,
  reviewed_at TEXT NOT NULL,
  PRIMARY KEY(run_id, work)
);

-- ---------------------------------------------------------------- decisions
-- Written by the admin site (S5), read by the ghost. Defined here because S1
-- owns the schema file and the ghost must be able to read these from day one.

CREATE TABLE IF NOT EXISTS proposal (
  id          INTEGER PRIMARY KEY,
  run_id      TEXT NOT NULL,
  finding_id  INTEGER REFERENCES finding(id),
  kind        TEXT NOT NULL
                CHECK (kind IN ('ghost_action','operator_action','threshold_change')),
  -- An ALLOWLISTED IDENTIFIER, never a command string. This column is
  -- safety rule #1 of CONTRIBUTING.md expressed in the data model: 'docker_prune_builder'
  -- maps to a Go function with literal arguments. It is never
  -- 'docker builder prune -f'. A proposal the model could author freely is a
  -- shell by another name.
  action      TEXT NOT NULL,
  params      TEXT NOT NULL,              -- JSON, validated against the action
  rationale   TEXT NOT NULL,              -- the model's prose. DISPLAY ONLY.
  created_at  TEXT NOT NULL,
  expires_at  TEXT                        -- a stale proposal must never execute
);
CREATE INDEX IF NOT EXISTS proposal_run ON proposal(run_id);

-- Append-only. A change of mind is a new row, never an UPDATE: the history of
-- decisions is itself worth keeping.
CREATE TABLE IF NOT EXISTS approval (
  id          INTEGER PRIMARY KEY,
  proposal_id INTEGER NOT NULL REFERENCES proposal(id),
  decision    TEXT NOT NULL
                CHECK (decision IN ('approved','rejected','deferred')),
  note        TEXT,
  decided_at  TEXT NOT NULL,
  decided_by  TEXT NOT NULL DEFAULT 'operator'
);
CREATE INDEX IF NOT EXISTS approval_proposal ON approval(proposal_id);

-- Proof that an approved action ran, and what happened. 'refused' is a real and
-- expected outcome: an action outside the allowlist, or an operator_action the
-- ghost is forbidden to perform itself, is refused even when approved.
CREATE TABLE IF NOT EXISTS execution (
  id          INTEGER PRIMARY KEY,
  approval_id INTEGER NOT NULL REFERENCES approval(id),
  run_id      TEXT NOT NULL,
  started_at  TEXT NOT NULL,
  ended_at    TEXT,
  outcome     TEXT CHECK (outcome IS NULL OR
                          outcome IN ('ok','failed','refused')),
  detail      TEXT
);

-- ---------------------------------------------------------------- labels

-- The operator's verdict on whether a finding was worth sending.
--
-- THIS IS THE GROUND TRUTH for internal/signal. The ghost cannot grade itself:
-- a system that labels its own output measures its consistency, not its
-- correctness. So the label comes from a human, and S5's approve/reject flow is
-- where it comes from -- a rejection IS a labelled false positive, collected
-- from a decision the operator was already making.
--
-- Append-only. A change of mind is a new row, because how an opinion moved is
-- itself data.
CREATE TABLE IF NOT EXISTS label (
  id          INTEGER PRIMARY KEY,
  finding_id  INTEGER REFERENCES finding(id),
  run_id      TEXT NOT NULL,
  -- mattered: did this period genuinely need attention?
  --   1 = yes, worth telling me
  --   0 = no, this was noise
  mattered    INTEGER NOT NULL CHECK (mattered IN (0,1)),
  note        TEXT,
  labelled_at TEXT NOT NULL,
  -- Who decided. 'operator' is the only trustworthy value; 'inferred' exists
  -- so that an automatically-derived label can never be mistaken for a human
  -- one when the statistics are computed.
  labelled_by TEXT NOT NULL DEFAULT 'operator'
                CHECK (labelled_by IN ('operator','inferred'))
);
CREATE INDEX IF NOT EXISTS label_finding ON label(finding_id);

-- ---------------------------------------------------------------- guards
-- The observation record is append-only. These fire on UPDATE and DELETE, so
-- the ghost's own INSERTs are unaffected.

CREATE TRIGGER IF NOT EXISTS reading_no_update BEFORE UPDATE ON reading
BEGIN SELECT RAISE(ABORT, 'reading is append-only'); END;
CREATE TRIGGER IF NOT EXISTS reading_no_delete BEFORE DELETE ON reading
BEGIN SELECT RAISE(ABORT, 'reading is append-only'); END;

CREATE TRIGGER IF NOT EXISTS finding_no_update BEFORE UPDATE ON finding
BEGIN SELECT RAISE(ABORT, 'finding is append-only'); END;
CREATE TRIGGER IF NOT EXISTS finding_no_delete BEFORE DELETE ON finding
BEGIN SELECT RAISE(ABORT, 'finding is append-only'); END;

CREATE TRIGGER IF NOT EXISTS letter_no_update BEFORE UPDATE ON letter
BEGIN SELECT RAISE(ABORT, 'letter is append-only'); END;
CREATE TRIGGER IF NOT EXISTS letter_no_delete BEFORE DELETE ON letter
BEGIN SELECT RAISE(ABORT, 'letter is append-only'); END;

CREATE TRIGGER IF NOT EXISTS label_no_update BEFORE UPDATE ON label
BEGIN SELECT RAISE(ABORT, 'label is append-only; record a new label'); END;
CREATE TRIGGER IF NOT EXISTS label_no_delete BEFORE DELETE ON label
BEGIN SELECT RAISE(ABORT, 'label is append-only'); END;

CREATE TRIGGER IF NOT EXISTS approval_no_update BEFORE UPDATE ON approval
BEGIN SELECT RAISE(ABORT, 'approval is append-only; record a new decision'); END;
CREATE TRIGGER IF NOT EXISTS approval_no_delete BEFORE DELETE ON approval
BEGIN SELECT RAISE(ABORT, 'approval is append-only'); END;

-- `run` and `execution` are deliberately NOT guarded: both are opened before
-- the work and closed after it, so they need exactly one UPDATE each.

-- ---------------------------------------------------------------------------
-- suggestion: what the quiet-time jobs have offered, for the cooldown.
--
-- APPEND-ONLY. The cooldown is a fact about history; a row that can be updated
-- is a cooldown that can be silently reset, after which the ghost starts
-- nagging and nobody can tell why.
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS suggestion (
  id            INTEGER PRIMARY KEY,
  run_id        TEXT NOT NULL REFERENCES run(run_id),
  candidate_id  TEXT NOT NULL,
  job           TEXT NOT NULL,
  suggested_at  TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS suggestion_candidate ON suggestion(candidate_id, suggested_at);

CREATE TRIGGER IF NOT EXISTS suggestion_no_update
BEFORE UPDATE ON suggestion BEGIN
  SELECT RAISE(ABORT, 'suggestion is append-only: a resettable cooldown is not a cooldown');
END;
CREATE TRIGGER IF NOT EXISTS suggestion_no_delete
BEFORE DELETE ON suggestion BEGIN
  SELECT RAISE(ABORT, 'suggestion is append-only');
END;

-- ---------------------------------------------------------------------------
-- waking: a moment the BOT was awake, as distinct from a run.
--
-- THE DISTINCTION THAT MAKES THIS TABLE NECESSARY, in the operator's words:
--
--   "It looks like runs is the times the workflow is triggered, but not all of
--    those are times when the bot was awake"
--
-- Correct, and more so since the calm-day gate: a calm run reads 19 sensors,
-- consults the model ZERO times and sends nothing. `run` is a wake-up of the
-- scheduler. A waking is a wake-up of the bot, and it is the only kind of
-- moment at which there is a conversation to show.
--
-- WHAT IS STORED IS THE PROMPT AS SENT, which is the operator's rule:
--
--   "Total outputs of a tool should not be stored, but the stuff given to the
--    bot. e.g. if ls returns a gb, we store what we told the bot."
--
-- The prompt is the right artifact: already scrubbed, already summarised,
-- already bounded by the context window. It is simultaneously the smallest
-- and the most faithful record of what the bot actually knew. The upstream
-- payload is none of those things -- unbounded, possibly containing material
-- the scrubber removed on the way to the prompt, and not what the model saw.
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS waking (
  id           INTEGER PRIMARY KEY,
  run_id       TEXT NOT NULL REFERENCES run(run_id),
  sensor       TEXT NOT NULL,
  started_at   TEXT NOT NULL,
  ended_at     TEXT,
  -- The rendered prompt, verbatim as sent to the model.
  prompt       TEXT NOT NULL,
  prompt_bytes INTEGER NOT NULL,
  -- The grammar in force. The grammar is half of what constrains the answer,
  -- so a transcript without it cannot explain why the answer looks as it does.
  grammar      TEXT,
  model        TEXT,
  attempts     INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS bookshelf_result (
  waking_id INTEGER PRIMARY KEY REFERENCES waking(id),
  picks TEXT NOT NULL, problem TEXT NOT NULL, letter_id INTEGER REFERENCES letter(id)
);
CREATE INDEX IF NOT EXISTS waking_run ON waking(run_id, started_at);

-- ---------------------------------------------------------------------------
-- utterance: everything the model said, INCLUDING what was thrown away.
--
-- THE REJECTED ATTEMPTS ARE THE POINT. "The bot said X, the echo validator
-- refused it, it tried again and said Y" is the single most informative record
-- of how this thing behaves, and until now it was discarded entirely -- only
-- the surviving answer reached `finding`.
--
-- It is also the performance record: one retry costs ~10 s median, which wipes
-- out about 95% of everything prompt caching saves. Retries dominate the
-- latency budget, so a table of retries IS the latency budget.
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS utterance (
  id            INTEGER PRIMARY KEY,
  waking_id     INTEGER NOT NULL REFERENCES waking(id),
  attempt       INTEGER NOT NULL,
  -- Verbatim, BEFORE validation. A cleaned-up transcript cannot show why
  -- something was refused.
  raw_text      TEXT,
  accepted      INTEGER NOT NULL CHECK (accepted IN (0,1)),
  -- Why it was refused: 'echo', 'repetition', 'grammar', 'void', 'severity'.
  reject_reason TEXT,
  prompt_tok    INTEGER,
  out_tok       INTEGER,
  gen_tok_s     REAL,
  said_at       TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS utterance_waking ON utterance(waking_id, attempt);

-- A transcript that can be rewritten is not evidence.
CREATE TRIGGER IF NOT EXISTS utterance_no_update
BEFORE UPDATE ON utterance BEGIN
  SELECT RAISE(ABORT, 'utterance is append-only: a rewritable transcript is not evidence');
END;
CREATE TRIGGER IF NOT EXISTS utterance_no_delete
BEFORE DELETE ON utterance BEGIN
  SELECT RAISE(ABORT, 'utterance is append-only');
END;

-- ---------------------------------------------------------------------------
-- note_to_self: messages one waking leaves for a later one (2026-12-09).
--
-- The operator: "Ask a bot, what do you want to do? They don't want to do
-- anything. But, man, they will talk to each other." So the ghost gets a
-- place to leave itself messages.
--
-- Legacy reminders with an empty job keep their original retirement policy.
-- S56 memories carry a source job and stay available until put away. deleted_at
-- excludes an entry from retrieval while preserving its provenance.
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS note_to_self (
  id           INTEGER PRIMARY KEY,
  run_id       TEXT REFERENCES run(run_id),
  waking_id    INTEGER REFERENCES waking(id),
  job          TEXT NOT NULL DEFAULT '',
  written_by   TEXT NOT NULL,      -- the model's name, or 'go'
  body         TEXT NOT NULL,
  written_at   TEXT NOT NULL,
  read_count   INTEGER NOT NULL DEFAULT 0,
  last_read_at TEXT,
  deleted_at   TEXT,
  deleted_why  TEXT
);
CREATE INDEX IF NOT EXISTS note_to_self_open ON note_to_self(deleted_at, id);


CREATE TABLE IF NOT EXISTS pinned_message (
 id INTEGER PRIMARY KEY, sender TEXT NOT NULL, body TEXT NOT NULL, arrived TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS pinned_message_arrived ON pinned_message(arrived);

CREATE TABLE IF NOT EXISTS idea (
 id INTEGER PRIMARY KEY, run_id TEXT NOT NULL REFERENCES run(run_id),
 idea TEXT NOT NULL, why TEXT NOT NULL, cost TEXT NOT NULL, model TEXT NOT NULL,
 ref_key TEXT NOT NULL, suggested_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS suggestion_decline (
 id INTEGER PRIMARY KEY, kind TEXT NOT NULL CHECK(kind IN ('idea','catalogue')), ref TEXT NOT NULL,
 ref_key TEXT NOT NULL, declined_at TEXT NOT NULL, UNIQUE(kind,ref_key)
);
CREATE TRIGGER IF NOT EXISTS idea_no_update BEFORE UPDATE ON idea
 BEGIN SELECT RAISE(ABORT,'idea is append-only'); END;
CREATE TRIGGER IF NOT EXISTS idea_no_delete BEFORE DELETE ON idea
 BEGIN SELECT RAISE(ABORT,'idea is append-only'); END;
CREATE TRIGGER IF NOT EXISTS suggestion_decline_no_update BEFORE UPDATE ON suggestion_decline
 BEGIN SELECT RAISE(ABORT,'suggestion_decline is append-only'); END;
CREATE TRIGGER IF NOT EXISTS suggestion_decline_no_delete BEFORE DELETE ON suggestion_decline
 BEGIN SELECT RAISE(ABORT,'suggestion_decline is append-only'); END;

CREATE TABLE IF NOT EXISTS file_move (
 id INTEGER PRIMARY KEY, run_id TEXT NOT NULL REFERENCES run(run_id),
 from_path TEXT NOT NULL, to_path TEXT NOT NULL, moved_at TEXT NOT NULL,
 area TEXT NOT NULL DEFAULT 'Downloads',
 kind TEXT NOT NULL CHECK(kind IN ('move','undo')), undo_of INTEGER UNIQUE REFERENCES file_move(id)
);
CREATE TRIGGER IF NOT EXISTS file_move_no_update BEFORE UPDATE ON file_move
 BEGIN SELECT RAISE(ABORT,'file_move is append-only'); END;
CREATE TRIGGER IF NOT EXISTS file_move_no_delete BEFORE DELETE ON file_move
 BEGIN SELECT RAISE(ABORT,'file_move is append-only'); END;

-- day_note: the reflection's note to the correspondent (S37, 2026-12-10). The diary is
-- the ghost writing to itself; this is the ghost writing to the operator. It
-- went into the letter and nowhere else until the overview needed it.
CREATE TABLE IF NOT EXISTS day_note (
 id INTEGER PRIMARY KEY, run_id TEXT NOT NULL REFERENCES run(run_id),
 body TEXT NOT NULL, model TEXT NOT NULL, voice TEXT NOT NULL, written_at TEXT NOT NULL
);
CREATE TRIGGER IF NOT EXISTS day_note_no_update BEFORE UPDATE ON day_note
 BEGIN SELECT RAISE(ABORT,'day_note is append-only'); END;
CREATE TRIGGER IF NOT EXISTS day_note_no_delete BEFORE DELETE ON day_note
 BEGIN SELECT RAISE(ABORT,'day_note is append-only'); END;

-- action_check: whether an action worked, read by the wake-up after it (S42).
-- One verdict per action, never revised: a later change is a later fact.
CREATE TABLE IF NOT EXISTS action_check (
 id INTEGER PRIMARY KEY, proposal_id INTEGER NOT NULL UNIQUE REFERENCES proposal(id),
 run_id TEXT NOT NULL REFERENCES run(run_id),
 verdict TEXT NOT NULL CHECK(verdict IN ('worked','failed','unknown')),
 evidence TEXT NOT NULL, checked_at TEXT NOT NULL
);
CREATE TRIGGER IF NOT EXISTS action_check_no_update BEFORE UPDATE ON action_check
 BEGIN SELECT RAISE(ABORT,'action_check is append-only'); END;
CREATE TRIGGER IF NOT EXISTS action_check_no_delete BEFORE DELETE ON action_check
 BEGIN SELECT RAISE(ABORT,'action_check is append-only'); END;

-- reply: what the correspondent wrote to the ghost (S33), one row per message,
-- accepted or not. Append-only: a letter received is a fact.
CREATE TABLE IF NOT EXISTS reply (
 id INTEGER PRIMARY KEY, message_id TEXT NOT NULL UNIQUE, in_reply_to TEXT NOT NULL,
 from_addr TEXT NOT NULL, subject TEXT NOT NULL, body TEXT NOT NULL,
 sent_at TEXT NOT NULL, received_at TEXT NOT NULL,
 accepted INTEGER NOT NULL CHECK(accepted IN (0,1)), why TEXT NOT NULL,
 run_id TEXT NOT NULL REFERENCES run(run_id), file TEXT NOT NULL
);
CREATE TRIGGER IF NOT EXISTS reply_no_update BEFORE UPDATE ON reply
 BEGIN SELECT RAISE(ABORT,'reply is append-only'); END;
CREATE TRIGGER IF NOT EXISTS reply_no_delete BEFORE DELETE ON reply
 BEGIN SELECT RAISE(ABORT,'reply is append-only'); END;

CREATE TABLE IF NOT EXISTS chat_turn (
 id TEXT PRIMARY KEY, thread TEXT NOT NULL, prompt TEXT NOT NULL, model TEXT NOT NULL,
 started INTEGER NOT NULL, seed INTEGER NOT NULL, slow INTEGER NOT NULL,
 status TEXT NOT NULL DEFAULT 'generating', answer TEXT NOT NULL DEFAULT '',
 reasoning TEXT NOT NULL DEFAULT '', problem TEXT NOT NULL DEFAULT '',
 elapsed INTEGER NOT NULL DEFAULT 0, tps REAL NOT NULL DEFAULT 0,
 cached INTEGER NOT NULL DEFAULT -1, omitted INTEGER NOT NULL DEFAULT 0, unread INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS chat_thread ON chat_turn(thread);
CREATE INDEX IF NOT EXISTS chat_unread ON chat_turn(unread);

CREATE TABLE IF NOT EXISTS feature_flag (
 key TEXT PRIMARY KEY, enabled INTEGER NOT NULL CHECK(enabled IN (0,1))
);

CREATE TABLE IF NOT EXISTS garden (id INTEGER PRIMARY KEY CHECK(id=1), revision INTEGER NOT NULL, body TEXT NOT NULL);

-- A site heartbeat proves the laptop was awake even when battery policy deferred work.
CREATE TABLE IF NOT EXISTS diary_presence (day TEXT PRIMARY KEY);

-- Cloud routing is scoped to this installation. Neither table is part of identity recovery.
CREATE TABLE IF NOT EXISTS cloud_policy (
 id INTEGER PRIMARY KEY CHECK(id=1),
 mode TEXT NOT NULL CHECK(mode IN ('local','local-first','hosted-first','cloud')),
 provider TEXT NOT NULL CHECK(provider IN ('luna','haiku'))
);
CREATE TABLE IF NOT EXISTS cloud_call (
 id INTEGER PRIMARY KEY, started_at TEXT NOT NULL, model TEXT NOT NULL, purpose TEXT NOT NULL,
 status TEXT NOT NULL, input_tokens INTEGER, output_tokens INTEGER, cost_usd REAL
);
CREATE INDEX IF NOT EXISTS cloud_time ON cloud_call(started_at);

-- The caretaker is a job. One row says whether anybody holds it and what every
-- hosted call together may cost in a rolling year.
CREATE TABLE IF NOT EXISTS caretaker_policy (
 id INTEGER PRIMARY KEY CHECK(id=1),
 hired INTEGER NOT NULL CHECK(hired IN (0,1)),
 mind TEXT NOT NULL,
 yearly_usd REAL NOT NULL CHECK(yearly_usd >= 0)
);
-- What the caretaker keeps for good: the notebook scrolls away, these stay until
-- the caretaker or the person puts them away. run_id is empty when the person
-- wrote it.
CREATE TABLE IF NOT EXISTS caretaker_memory (
 id INTEGER PRIMARY KEY, about TEXT NOT NULL CHECK(about IN ('self','person','house','ghost')),
 body TEXT NOT NULL, by TEXT NOT NULL, run_id TEXT NOT NULL DEFAULT '', at TEXT NOT NULL,
 put_away_at TEXT, put_away_by TEXT
);
-- The caretaker's notebook: one row per completed visit. The newest pages go
-- into the next case file.
CREATE TABLE IF NOT EXISTS caretaker_visit (
 id INTEGER PRIMARY KEY, run_id TEXT NOT NULL REFERENCES run(run_id),
 at TEXT NOT NULL, model TEXT NOT NULL, facts INTEGER NOT NULL,
 letter TEXT NOT NULL, claims TEXT NOT NULL, offers TEXT NOT NULL,
 notebook TEXT NOT NULL, watch TEXT NOT NULL, for_ghost TEXT NOT NULL, saw TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS caretaker_time ON caretaker_visit(at);

-- Retired December 29, 2026. The guessing game is gone and nothing reads or
-- writes this. Old installations keep their rows.
CREATE TABLE IF NOT EXISTS guess (
 id INTEGER PRIMARY KEY, day TEXT NOT NULL UNIQUE, metric TEXT NOT NULL,
 label TEXT NOT NULL, unit TEXT NOT NULL, was REAL NOT NULL,
 options TEXT NOT NULL, choice TEXT NOT NULL CHECK(choice IN ('more','less')),
 model TEXT NOT NULL, asked_at TEXT NOT NULL,
 became REAL, settled_day TEXT, outcome TEXT CHECK(outcome IN ('right','wrong','same'))
);

-- Each reboot of the ghost's identity starts a life. No row means the first.
CREATE TABLE IF NOT EXISTS ghost_life (
 id INTEGER PRIMARY KEY, born_at TEXT NOT NULL, note TEXT NOT NULL
);
-- Things that happened to the ghost, in Go's words. Its pages are made from
-- these, so it has a past without ever being shown its own old sentences.
CREATE TABLE IF NOT EXISTS moment (
 id INTEGER PRIMARY KEY, life INTEGER NOT NULL, day TEXT NOT NULL,
 kind TEXT NOT NULL, about TEXT NOT NULL, text TEXT NOT NULL, told_at TEXT
);
CREATE INDEX IF NOT EXISTS moment_life ON moment(life,id);

-- A case is a help desk ticket about this computer. One problem has one case:
-- while it lasts, a repeat brings the same case up to date. rev counts changes,
-- and sent_rev is the last one the hub has.
CREATE TABLE IF NOT EXISTS house_case (
 id INTEGER PRIMARY KEY AUTOINCREMENT, key TEXT NOT NULL, title TEXT NOT NULL,
 severity TEXT NOT NULL CHECK(severity IN ('info','warning','critical')),
 status TEXT NOT NULL CHECK(status IN ('open','snoozed','fixed','closed')),
 waiting_on TEXT NOT NULL CHECK(waiting_on IN ('agent','person','machine')),
 opened_by TEXT NOT NULL, summary TEXT NOT NULL, evidence TEXT NOT NULL DEFAULT '[]',
 next_step TEXT NOT NULL DEFAULT '', fixed_when TEXT NOT NULL DEFAULT '',
 opened_at TEXT NOT NULL, updated_at TEXT NOT NULL, snooze_until TEXT NOT NULL DEFAULT '',
 reason TEXT NOT NULL DEFAULT '', gone_at TEXT NOT NULL DEFAULT '',
 rev INTEGER NOT NULL DEFAULT 1, sent_rev INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS house_case_key ON house_case(key,id);
-- For a line by the agent, sent means the hub has been told it arrived.
CREATE TABLE IF NOT EXISTS case_comment (
 id TEXT PRIMARY KEY, case_id INTEGER NOT NULL REFERENCES house_case(id),
 author TEXT NOT NULL, body TEXT NOT NULL, at TEXT NOT NULL, sent INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS case_comment_case ON case_comment(case_id,at);
-- The ghost's pen pal mail. Never a case.
CREATE TABLE IF NOT EXISTS pen_letter (
 id TEXT PRIMARY KEY, author TEXT NOT NULL CHECK(author IN ('ghost','agent')),
 body TEXT NOT NULL, at TEXT NOT NULL, sent INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS hub_state (
 id INTEGER PRIMARY KEY CHECK(id=1), target TEXT NOT NULL,
 at TEXT NOT NULL DEFAULT '', problem TEXT NOT NULL DEFAULT '', agent_seen TEXT NOT NULL DEFAULT ''
);
