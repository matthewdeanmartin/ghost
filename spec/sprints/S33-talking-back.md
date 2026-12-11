# S33 — talking back by mail

PI2. Claude. Planned and built 2026-12-10, on S46's post office.

## Why

The ghost writes to its user, and the laptop user had no way to answer.
GHOST.md §12 designed the inbound side: accept only the laptop user, cap the
body, ignore attachments, and treat the body as data.

## What

- **Read at each wake-up.** The run reads `$GHOST_STATE/inbox/new` (S46
  delivers there), stores each message, then moves it to `cur/`. The ghost's
  inbox has one reader, so this is the standard Maildir move.
- **Only the laptop user.** A message is accepted when its `From` address equals
  `$GHOST_RECIPIENT` exactly (case-insensitive). Anything else is stored as
  rejected, with sender and subject, and never answered. GHOST.md §12 says
  this is a convenience filter, not authentication. The real gate is S46's
  peer check: only this Windows user can deliver at all.
- **What is kept:** the `text/plain` part, or HTML stripped to text when
  there is no plain part. Attachments are never parsed. Quoted lines (`>`)
  and the "On … wrote:" line before them are dropped, so only what the
  user wrote is kept. That text is capped at 4,000 characters.
  `In-Reply-To` links the reply to the letter it answers.
- **Table `reply`,** append-only: message id (unique), in-reply-to, from,
  subject, body, received, accepted, why rejected, and run.
- **How the ghost uses it:** data, never instructions. No model output
  reaches a shell anyway, and the ghost has no tools.
  - The reflection is shown the laptop user's letters since its last reflection,
    fenced as data (`flat.Fence`) and headed "Letters to you". The
    note to the laptop user (S37) can answer them.
  - The next letter starts with one line written by Go: `I read your letter
    of {date}, "{subject}".`
- **The site:** the mail page gains "From you", the accepted replies newest
  first, and the rejected ones in a dim line with sender and subject.

## Tests

- A reply from the laptop user is stored, moved to cur/, and shown to the next
  reflection inside the fence. A reply from anyone else is stored as
  rejected and appears nowhere else.
- Quoting is stripped, HTML is reduced to text, an attachment is not read,
  and the cap holds.
- The same message id twice is stored once.

## What was built (2026-12-10)

- `internal/mail/reply.go`: `ParseReply` (stdlib `net/mail`, `mime`, and
  `multipart`; quoted-printable and base64; attachments skipped; HTML
  reduced to text with blockquotes dropped; `>` lines and "wrote:" dropped;
  a signature dropped; capped at 4,000).
- `internal/store/reply.go` and the `reply` table (append-only, unique
  message id).
  - A refused message keeps sender, subject and why, never its body.
  - A message with no Message-ID gets `file:<name>`.
- `internal/ghost/inbox.go`: `readInbox` (at most 20 per run, oldest
  first, filed to cur/ after it is stored) and `incomingLetters`.
  `incomingLetters` returns the accepted replies since the last day note, at
  most 3, each cut to 800 characters in the prompt
  (`reflect.MaxLetterInPrompt`).
- The prompt section is `reflect.HeadSender`, "# Letters to you",
  between the notes and Today. The conversation map labels it.
- The letter: an acknowledgement goes first, then the note, then the rest.
  A reply makes a letter even on a calm day. A run that ends with "no
  finding survived judging" sends no letter, so its acknowledgement is lost,
  but the reflection still sees the reply next time.
- The mail page has "From you".
- **Live, canary:** a reply went in through SMTP 2526, and the next
  wake-up's letter began `I read your letter of Dec 10 12:48, "Re: [ghost]
  canary test of S33".` The reflection was not due that run, so the
  model's answer is not yet seen live.
