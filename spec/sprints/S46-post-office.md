# S46 — a post office

PI2. Claude. Planned and built 2026-12-10.

## Reading letters from Ghost (2026-12-11)

The Thunderbird account name **From Ghost** labels the reader's local inbox. Its SMTP identity sends replies to Ghost's separate mailbox. Each new letter identifies its origin in the subject and the `X-Ghost-Environment` header. Historical subjects retain their original wording.

Letters have a plain-text part and an HTML alternative with inline styles. Both finish with response guidance. A live run links to the corresponding local admin site. An open proposal points to Approvals for the decision. Email replies carry free text for Ghost to read at its next waking. Unit-test mail needs no reply and carries no links to live decisions.

## Why

Thunderbird cannot read the ghost's Maildir. Tested on 2026-12-10 with
Thunderbird 162 (Help, Thunderbird, and commit ca24dcb):
- It reads only a folder's `cur/`.
- The account's root is not a folder.
- A letter added after it indexes a folder stays hidden.

The operator, 2026-12-10: "Really local smtp & pop servers are like dime a
dozen … Plz pick a local mail server for just me, ghost and maybe someday
the zombies and bees." Thunderbird is for the ghost only, and the operator
authorised configuring its profile.

## The choice: our own, inside `ghost serve`

There is a small SMTP and POP3 server in Go, stdlib only
(`internal/postoffice`). The admin site's process runs it; that process is
already up at logon, prod and canary alike. Why not Mailpit, hMailServer or
a Python one:
- **Mailboxes per address.** You read yours; the ghost reads its own; bees
  get theirs later. A catch-all test server puts the ghost's mail in your
  POP download.
- **No relay, by construction.** The server delivers only to mailboxes on
  this machine and holds no code that dials out, so the charter line "the
  ghost cannot send mail off the machine" stays true.
- **The same gate as the site.** Every connection must come from a process
  running as the same Windows user (`internal/winauth`), on 127.0.0.1. That
  is the authentication. The POP3 password is accepted whatever it is,
  because the peer check already decided.
- No install, no service, no elevation, no new scheduled task.

## What

| | production | canary |
|---|---|---|
| SMTP (Thunderbird sends) | 127.0.0.1:2525 | 127.0.0.1:2526 |
| POP3 (Thunderbird fetches) | 127.0.0.1:1110 | 127.0.0.1:1111 |

**Mailboxes,** each a Maildir:
- **The operator** (`$GHOST_RECIPIENT`, or user name `reader`) is
  `$GHOST_STATE/mail`, the Maildir the ghost already writes letters into.
- **The ghost** (`ghost@localhost`, the From of every letter) is
  `$GHOST_STATE/inbox`, read by S33.

**SMTP:**
- Commands: EHLO/HELO, MAIL, RCPT, DATA, RSET, NOOP, QUIT.
- A recipient that is not a local mailbox gets `550 this post office
  delivers only on this machine`.
- Messages are capped at 10 MB. Delivery goes to tmp/, then a rename into
  new/.

**POP3:**
- Commands: CAPA, USER, PASS, STAT, LIST, UIDL, RETR, TOP, DELE, RSET, NOOP,
  QUIT.
- It serves the laptop user's new/ and cur/. The UIDL is the file name.
- **Never deletes:** DELE is answered `+OK` and the file stays, because the
  mail is the record the site shows. Thunderbird is set to leave messages on
  the server.

**Thunderbird,** the operator's real profile, edited while it is closed:
- A backup of `prefs.js` is taken first.
- One POP3 account (127.0.0.1:1110, user `reader`, checked every minute,
  messages left on the server), its identity (the correspondence address), and an
  SMTP server (127.0.0.1:2525).
- The first fetch asks for a password: any will do. Tick "remember".
- The existing accounts are left alone.

**The site:** Help, Thunderbird rewritten with the settings above, tested
end to end. The tasks/harness page shows whether both ports answer.

## Tests

- SMTP: delivery to the ghost and to the laptop user; a foreign recipient is
  refused; the size cap holds; a dot-stuffed body comes out intact.
- POP3: LIST/UIDL/RETR return what the ghost wrote, byte for byte; DELE
  leaves the file in place.
- Both: a connection whose peer check fails is closed before the greeting.
- End to end: a real Thunderbird (headless, throwaway profile) fetches a
  letter over POP3 and sends a reply over SMTP into the ghost's inbox.

## What was built (2026-12-10)

- `src/internal/postoffice`: `postoffice.go` (Office, mailboxes, `Start`,
  delivery), `smtp.go`, `pop3.go`, and tests. It binds `web.Loopback`;
  `TestBindAddressIsNotAssembledFromConfig` holds it to that.
- `ghost serve` starts it (`startPostOffice` in `cmd/ghost/serve.go`).
  Ports: prod 2525/1110, canary 2526/1111. Failing to bind is reported on
  the tasks page ("post office"), not fatal. The ghost's mailbox is
  `cfg.InboxPath()` (`$GHOST_STATE/inbox`).
- `ghost@ghost.local` is not an alias: only `ghost@localhost`, because the
  public-repo address guard allows only that.
- **Thunderbird, the operator's real profile:**
  - `prefs.js` was backed up to `prefs.js.before-ghost-<stamp>`, then
    `account3`/`server3` (POP3, user `reader`, leave on server, check every
    minute), `id3` (the correspondence address, plain text) and `smtp1`
    (127.0.0.1:2525, no auth) were appended. `account3` is the default.
  - The POP password ("ghost"; any works) is stored in its login manager,
    so it never asks.
  - Verified headless over Marionette (`MOZ_REMOTE_ALLOW_SYSTEM_ACCESS=1`,
    `--marionette`): Thunderbird fetched 13 letters.
  - With `login_at_startup` on and no stored password, a headless start
    blocks on the password prompt. That is why the password was stored.
- **Live, canary:** a reply sent the way Thunderbird sends one was
  delivered; a foreign recipient got 550.
- Help, Thunderbird has the settings for both realms.
