# The caretaker

The caretaker is a hosted model that looks after the ghost, the computer it lives in, the bees and the zombies. It decides whether you need a letter and writes it. The job is empty until you hire someone.

The local model keeps the parts of life that were never work: a garden, a guessing game about its own body, and a diary. [What was tried before this](../spec/HISTORY.md)

## Hiring

1. Read what would be sent: `ghost caretaker case`. It prints the whole case file and sends nothing.
2. Open **Caretaker → The job**, set a yearly limit and choose **Hire**. Or run `ghost caretaker hire --yearly 5`.
3. Save an OpenRouter key in **Settings** on the production site. The first visit is the next scheduled wake-up.

Steps 2 and 3 can happen in either order. `ghost caretaker` shows who is on duty, what has been spent and the last page of the notebook. `ghost caretaker dismiss` ends the arrangement. The local model goes back to reviewing readings on the next wake-up.

Only production can call a hosted model, on Windows or Linux. Canary and simulations cannot. On Linux a hosted model can write the diary, [once it is turned on](../deploy/linux/pi/README.md). The caretaker does not visit there yet: the Linux wake-up has no letters or notebook.

## What it is told

Everything the house has recorded, as numbered facts:

- the newest reading of every gauge, and what changed in the last week
- what Go's rules conclude now, and findings already on record
- the ghost's charter, diary, garden and guesses
- what the bees and zombies were asked, and how often their answers were refused
- recent runs and jobs, letters sent and received, approvals and their outcomes
- its own last pages, and its memories

**This is personal.** It includes names of apps, folders, networks and devices, your letters, and web hosts if the browsing sensor is on. It goes to OpenRouter and OpenAI. Requests ask for providers that do not collect data, with no fallback to others. The [outbound filter](cloud.md#whole-ghost-cloud) removes keys and passwords it can recognize. It cannot recognize them all.

## When it visits

About once a day, and sooner when a letter from you arrives or Go finds a new warning. A finding it has already seen does not call it back.

## What it can do

It can write a letter, ask for one of the repairs in the [runbook](../src/internal/runbook/runbook.json), write in its notebook, keep or put away a memory, and leave one line for the ghost. You approve repairs. Nothing it writes is run.

Go keeps every part of a reply it can use:

- A letter is sent as written. A number that appears in none of the cited facts gets a note under it, and so does a letter that cites nothing.
- A repair that is not on the list is never asked for.
- A memory, watch line or notebook page over its length limit is cut. The limits are in the form the caretaker fills in.

What was cut or left out is on the notebook page, and the caretaker reads it on the next visit. A reply that can't be read at all is reported to it the same way.

**Critical findings are always mailed by Go**, whatever the caretaker says. If the caretaker is unreachable, over budget or incoherent, Go sends its own findings that day.

## Money

The yearly limit covers **every** hosted call from this installation, including [whole-Ghost cloud](cloud.md#whole-ghost-cloud) and [Ask for help](cloud.md). Before each request Go reserves the most it could cost. If that would pass the limit over the last 365 days, the request is not made. The default is $5.

The first visit, on December 22, 2026, read 13,271 tokens, wrote 780 and cost $0.0020. At one a day that is about $0.74 a year with GPT-6 Luna. Books and filing cost extra and have not been measured. The local ledger can be lost with the database, so set a limit on the key at OpenRouter too.

## The charter

[charter.md](../src/internal/caretaker/charter.md) tells the caretaker what the job is. The first visit or preview copies it to `caretaker.md` in the state folder. Edit that copy. Identity backups include it.

The job comes with a name. The first model to hold it was GPT-6 Luna, so whoever holds it is called Luna. The name, charter, notebook and memories stay when the model changes.

The ghost never reads it. [What it did with a charter and its own diary](echo.md)

## Memories

The notebook is about one visit, and only the last pages are read again. A memory is read at the start of every visit until someone puts it away. Each is about the caretaker itself, you, the house or the ghost.

The caretaker can keep new ones and put old ones away in any reply. So can you, in **Caretaker → Memory**. Putting one away keeps the record. There is room for 60, of up to 400 bytes each. When it is full, the caretaker has to put one away before it can keep another. Identity backups include the live ones.

## Work it takes from the bees

A local model with fewer than 8 billion parameters is not good enough at some errands. Granite 4.1 3B, the default here, is one of those. While a caretaker is hired and the local model is that small, the caretaker does them instead:

| Job | What is sent | Needs your permission |
| --- | --- | --- |
| Recommending books | The list of new books and the request the bee used to get | No, hiring is enough |
| Filing Downloads and the Desktop | Names, dates, sizes and short excerpts | Yes |

**Settings → Hosted sorting** gives that permission. It is off by default, because what has been sent cannot be called back. While it is off, nobody files Downloads or the Desktop.

**Pictures are never sent.** The local vision model sorts them, and it is often wrong.

The calls use the same key and yearly limit. If one fails, that job waits for its next turn. Go still owns every folder and makes every move. **Caretaker → The job** shows who does each job now.

With a larger local model, or with nobody hired, the bees keep both. Go reads the model's size from the server.

## A job, not a model

The code asks a [`Mind`](../src/internal/caretaker/caretaker.go) for an answer and does not know who it is. Today the only candidate is GPT-6 Luna through OpenRouter. A direct OpenAI connection, or a local model on a better machine, can fill the same seat and inherit the notebook and the memories.

## The interview

Every visit keeps the case file it was given, up to 40 of them. Other models can answer the same days, and you pick the reply you would rather have had without being told who wrote it. It is a bench. Nobody has to pass it to be hired.

```
ghost caretaker interview run --candidates luna,haiku --cases 5
ghost caretaker interview run --candidates local --local http://127.0.0.1:18800
ghost caretaker interview judge
ghost caretaker interview score
```

Replies go through the checks a visit's reply does. One that can't be read is counted and never shown to you. The score also counts letters written, figures the cited facts do not contain, and parts that were dropped.

A hosted candidate is sent the whole case file, so running `haiku` shares it with Anthropic as well. It spends from the same yearly limit. A local candidate must be served on this computer, with a context large enough for the case. Ghost's own model has room for 5,120 tokens and a case needs about 14,000, so Granite is turned away at the door.

Case files, replies and votes stay in the `interview` folder of the state directory. They are private and are not in identity backups.
