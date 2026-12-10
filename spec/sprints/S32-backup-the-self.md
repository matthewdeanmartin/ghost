# S32 — backing up the self

PI2. Planned 2026-12-10. **Built by Astra** from this spec. Written by Claude.

## For the builder: read this first

- Read `AGENTS.md`, `CONTRIBUTING.md`, `DESIGN.md` and `spec/CONTINUITY.md`
  before writing code. The three rules most often broken: **no co-author or
  attribution trailers on commits, ever**; **this repo is public** (no host
  names, user paths, mail addresses, repository URLs of the operator's, or
  diary contents; run the grep in CONTRIBUTING.md before each commit); **no
  model output reaches a shell** (`exec.Command` takes literal arguments;
  `src/boundary_test.go` enforces it).
- **Every string a person reads is given below, verbatim.** Use them exactly.
- Go standard library plus the SQLite driver already in `go.mod`. `make check`
  must pass. Every test listed is required; every guard gets a mutation
  check (break it, see a test fail, restore it).
- Tests use `t.TempDir()` git repositories and a fake GitHub server. **Never
  push anywhere while building.** The operator turns pushing on.

## Why

The ghost's identity is in files, not weights (CONTINUITY.md): the charter
`buddha_nature.md`, the diary `days.md`, the weekly digests, and the record
in `ghost.db`. Today they exist only on one 2018 laptop's disk. The operator
chose a private git repository, with each change authored by the model that
made it (ROADMAP M0: "git author = weights"). The repository's address is
the operator's and lives in `config.local.json`, never in this repo.

## What to build

### 1. Config (values in `config.local.json`)

```go
// Backup keeps the self in a private git repository (S32).
Backup struct {
    Enabled bool `json:"enabled"`
    // Dir is a git working copy the operator created (git init, git remote
    // add origin ...). Absolute. Must not be inside the ghost's own source
    // repository or inside the state folder.
    Dir string `json:"dir"`
    // Push allows one 'git push' a day, only to a github.com repository
    // that GitHub positively identifies as private.
    Push bool `json:"push"`
} `json:"backup"`
```

Defaults: all off/empty. `Validate` refuses `Enabled` with an empty or
relative `Dir`.

### 2. What is copied

On every **production** wake-up (never canary, never a replay: find how
`cmd/ghost/main.go` and `config.IsCanary` decide), after the diary entry is
written, into `Dir`:

| From the state folder | To `Dir` | How |
|---|---|---|
| `buddha_nature.md` | `buddha_nature.md` | copy |
| `days.md` (`cfg.DiaryPath()`) | `days.md` | copy |
| `digest.md`, `digests.md` (if present) | same names | copy |
| `ghost.db` | `ghost.db` | `VACUUM INTO` a temp file in `Dir`, then rename over; **at most once per 24 hours** |

Nothing else: not `config.local.json`, not `mail/`, not `tls/`, not `run/`,
not the `.bak` files.

Write each file to a temp file in `Dir` and rename it into place. If the
`ghost.db` snapshot would exceed 50 MB, do not copy it, and log
`backup: ghost.db is {N} MB, over 50 MB; not copied`.

### 3. The commit

Then, if anything changed (`git status --porcelain` is not empty):

- Stage only the backup filenames, including the snapshot if it is normally ignored. Use `git commit -F -` with the message on stdin. Refuse unrelated staged changes.
- **Author** by environment, not arguments: `GIT_AUTHOR_NAME` and
  `GIT_COMMITTER_NAME` = the model that wrote today's diary entry, as the
  run's byline gives it (e.g. `granite-4.1-3b-Q3_K_S`), or `go` when Go
  wrote it; `GIT_AUTHOR_EMAIL` and `GIT_COMMITTER_EMAIL` =
  `ghost@localhost.invalid`.
- Message, verbatim, with the run's values:

```
{run_id}: {N} file(s) changed

Diary by {author}.
```

- Every `git` call: `cmd.Dir = Dir`, **literal arguments only**, environment
  plus `GIT_TERMINAL_PROMPT=0` and `GCM_INTERACTIVE=never` (a scheduled run
  must never wait on a login window), 60 s timeout. The fixed Git operations check repository status and the common Git directory, stage a NUL-delimited allowlist of files, commit with the message on stdin, resolve the push destinations and push to the verified destination. Add them to the
  allowlist in `src/boundary_test.go` with this justification, verbatim:
  `// JUSTIFICATION (S32): backs up the ghost's own files to the operator's private repository. Every argument is a literal; the working folder comes from config; the commit message goes in on stdin; the author is set by environment.`

If `Dir` is not a git working copy (`git status` fails), do nothing and log
`backup: {Dir} is not a git repository; run 'git init' there first`.

### 4. The push

At most once per 24 hours, only when `Push` is true:

1. Resolve every effective push URL of `origin` with `git remote get-url --push --all origin`. Accept exactly one GitHub HTTPS or SSH destination. Otherwise log `backup: not pushed: only github.com remotes can be checked for privacy`.
2. Request `GET https://api.github.com/repos/OWNER/REPO` with a 10-second timeout, redirects disabled, `User-Agent: ghost` and `Accept: application/vnd.github+json`. The scheduled process can use a repository-scoped metadata-read credential in `GHOST_BACKUP_GITHUB_TOKEN`. The token stays out of the working copy, logs and Git environment.
3. Require HTTP 200, a matching `full_name`, `private: true` and `visibility: private`. A public answer produces the letter part below. A 404, missing or contradictory evidence, redirect, timeout or other error keeps the commit local. Log `backup: not pushed: GitHub did not say whether the repository is private` when visibility is uncertain.
4. Give Git a process-local remote for that verified destination. Resolve its effective push URLs again and require exactly the URL just verified. Disable HTTP redirects and recursive submodule pushes. A push failure is logged with up to 300 characters of stderr. Reserve the day before the privacy check so failures also respect the daily limit.

The letter part when the repository is public, verbatim:

```
The backup repository is public, so I did not push to it: my diary describes this machine. Make it private, or turn off backup.push.
```

### 5. Where it runs

A function `(g *Ghost) backup(ctx, author string)` in
`internal/ghost/backup.go`, called after the diary entry is written. All of
it is best effort: nothing in it can fail the run. Fields on `Ghost` for
tests, nil meaning the real thing: `Git func(ctx context.Context, dir string,
stdin string, env []string, args ...string) (string, error)` and the GitHub
base URL.

## Tests (all required)

- Copies: the five files land in `Dir`; `config.local.json`, `mail/`,
  `tls/`, `run/` and `.bak` files never do (create them in the temp state
  folder and assert they are absent).
- `ghost.db` snapshot: once per 24 h; a fake 60 MB file is not copied.
- Commit: author and committer come from the byline via environment, the
  message matches, nothing is committed when nothing changed.
- Canary and replay: no copy, no git call.
- Not a git repository: no copy beyond the check, the log line.
- Push only on a positive, matching private response. Exercise public, internal, 404, redirect, malformed, timeout and server-error responses, a distinct push URL, multiple push URLs and the 24-hour limit against fakes.
- Check request headers including metadata authentication when configured.
- `config`: `Enabled` with a relative `Dir` refused.
- Mutation checks: the public-repository refusal, the canary skip, the
  exclusion of `config.local.json`, the 24 h push limit.

## Done when

- `make check` passes; every test exists and was seen to fail under its
  mutation.
- This spec gains "What was built"; `spec/PROGRAM.md` marks S32 built.
- The operator then: creates the working copy, `git init`, `git remote add
  origin <their repository>`, sets `backup` in `config.local.json`.

## Not in this sprint

Restoring (a person copies the files back; the repository is plain files).
Encrypting. Backing up mail or the TLS keys.

## What was built

After a production diary append, the backup copies the charter, diary and available digests into the configured working copy. SQLite supplies a consistent daily snapshot with a 50 MB cap. Git stages those filenames explicitly and credits the diary byline, including `go` for a fallback entry. The working copy and Git directory are checked before the first copy.

For daily pushes, set `backup.push` and make `GHOST_BACKUP_GITHUB_TOKEN` available to the scheduled process. A fine-grained token with repository metadata read access can supply the visibility check. Git uses its own existing credentials for the push. The check requires the matching repository identity and private visibility, including when the fetch and push URLs differ.

Tests use temporary Git working copies and a local HTTP server. They check the committed tree, snapshot content and cadence, both diary authors, realm isolation, exclusions, private-destination verification and the daily push limit. The push subprocess is intercepted in every test.

## Changed after: no database (2026-12-10)

The operator, on seeing it built: *"I feel bad about using git for sqlite
blob backup. The sqlblob is going to have a lot of ephemeral noise, moral
equivalent of backing up the $TMP folder."* `ghost.db` is no longer copied
or committed; the snapshot code, the 50 MB limit and `store.Snapshot` are
gone. The backup is the self: charter, diary, digests. The tests now assert
that `ghost.db` never reaches the working copy.
