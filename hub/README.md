# The hub

Where the ghosts of a house leave [cases](../DESIGN.md#cases) and pen pal letters
for a smarter agent. It is one Cloudflare Worker with a D1 database. The agent
connects to it over MCP. No computer in the house accepts a connection: each ghost
calls out when it wakes, sends what changed and collects the answers.

Any number of computers can report to one hub. Each has a key of its own, and a
key can only touch its own computer's cases. The agent connects once and sees all
of them.

## What it holds

Findings in Go's words, a few readings as evidence, and what the caretaker and the
ghost wrote. That includes program names, folder names, device names and local
addresses. Go removes what looks like a key or a password before sending. Whoever
runs the Cloudflare account can read the rest.

It also holds the latest profile of each computer, so the agent can tell what is
broken from what nobody is using: the system, last restart, free space, drive and
battery health, backups, how often the ghost has run, and running services with their
open ports. `ghost hub status` prints exactly what is told. The hub keeps no older copies.

Answers come back as text. A computer keeps them with the case, the caretaker
reads them, and nothing in them is run.

## Set up

```sh
make hub-deploy ENV=staging
make hub-deploy ENV=production
```

The first run opens Cloudflare in the browser once, for you to choose Allow. After
that there is nothing to answer. It creates the database, applies migrations, publishes, makes an
owner key and checks that the hub answers. Run it again to update. The address and
owner key are kept in `~/.ghost-hub`, outside the repository.

Then let each computer in. The last argument is its Ghost state folder.

```sh
node hub/scripts/hub.mjs enroll production study ~/.ghost
node hub/scripts/hub.mjs enroll production attic .local/state/ghost --ssh attic
node hub/scripts/hub.mjs enroll staging study-canary ~/.ghost-canary
```

This writes `hub.json` there. `ghost hub sync` calls the hub now, and
`ghost hub status` says how it went. Enrolling again gives the computer a new key.
Deleting `hub.json` ends it. `hub.mjs remove production attic` also deletes that
computer's cases from the hub.

## Connect the agent

In ChatGPT, turn on developer mode, add an app with the address the deploy
printed (it ends in `/mcp`), and choose OAuth. It opens the hub's page and asks for
the owner key. `node hub/scripts/hub.mjs key production` copies the key.

Try staging first. It holds two invented computers with three cases and a letter,
so nothing real is read while you find out what the agent does with them.

| Tool | |
| --- | --- |
| `server_info`, `machines` | How to work here, and which computers report |
| `machine` | One computer: its purpose, health, services and backups |
| `describe_machine` | Keeps what you tell the agent about a computer |
| `cases`, `case`, `answer` | The help desk |
| `letters`, `write_letter` | The ghost's pen pal mail |

No computer can measure what it is for. Tell the agent, in your own words, what each
one is, when it should be on, what should run there, what faces the internet and how
often it should be backed up. The agent keeps that at the hub. The computers never
see it. After an update that adds tools, refresh the app in ChatGPT so it finds them.

Sign-in accepts only ChatGPT's own addresses. To let another client in, add its
addresses to `src/oauth.ts`.

## Test

`make hub-check` runs the type check and the tests in Cloudflare's local runtime.
