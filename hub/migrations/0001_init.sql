-- A machine is one ghost's computer. Its key is stored as a hash.
CREATE TABLE machines (
 id TEXT PRIMARY KEY, name TEXT NOT NULL, key_hash TEXT NOT NULL UNIQUE,
 created_at TEXT NOT NULL, last_seen TEXT, version TEXT NOT NULL DEFAULT '', about TEXT NOT NULL DEFAULT ''
);
-- A case is a help desk ticket. The machine it came from holds the original and
-- this is the copy the agent reads.
CREATE TABLE cases (
 machine TEXT NOT NULL REFERENCES machines(id) ON DELETE CASCADE, number INTEGER NOT NULL,
 key TEXT NOT NULL, title TEXT NOT NULL, severity TEXT NOT NULL, status TEXT NOT NULL,
 waiting_on TEXT NOT NULL, opened_by TEXT NOT NULL, summary TEXT NOT NULL, evidence TEXT NOT NULL,
 next_step TEXT NOT NULL, fixed_when TEXT NOT NULL, opened_at TEXT NOT NULL, updated_at TEXT NOT NULL,
 snooze_until TEXT NOT NULL DEFAULT '', reason TEXT NOT NULL DEFAULT '',
 PRIMARY KEY(machine, number)
);
-- What anybody said on a case. A line by the agent can carry a change of status,
-- and waits here until the machine says it has it.
CREATE TABLE comments (
 machine TEXT NOT NULL REFERENCES machines(id) ON DELETE CASCADE, id TEXT NOT NULL,
 number INTEGER NOT NULL, author TEXT NOT NULL, body TEXT NOT NULL, at TEXT NOT NULL,
 status TEXT NOT NULL DEFAULT '', waiting_on TEXT NOT NULL DEFAULT '', snooze_until TEXT NOT NULL DEFAULT '',
 taken_at TEXT, PRIMARY KEY(machine, id)
);
CREATE INDEX comments_case ON comments(machine, number, at);
-- Pen pal mail between a ghost and the agent. Never a case.
CREATE TABLE letters (
 machine TEXT NOT NULL REFERENCES machines(id) ON DELETE CASCADE, id TEXT NOT NULL,
 author TEXT NOT NULL, body TEXT NOT NULL, at TEXT NOT NULL, taken_at TEXT, PRIMARY KEY(machine, id)
);
CREATE TABLE grants (
 id TEXT PRIMARY KEY, client TEXT NOT NULL, redirect_uri TEXT NOT NULL, resource TEXT NOT NULL,
 code_hash TEXT UNIQUE, challenge TEXT NOT NULL, access_hash TEXT UNIQUE, access_until INTEGER NOT NULL DEFAULT 0,
 refresh_hash TEXT UNIQUE, expires_at INTEGER NOT NULL, created_at INTEGER NOT NULL
);
-- When the agent last read or answered cases, so a computer knows if anybody is there.
CREATE TABLE agent (id INTEGER PRIMARY KEY CHECK(id=1), seen_at TEXT NOT NULL);
