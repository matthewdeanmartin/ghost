# ghost

An SRE that lives inside one underpowered computer and is that computer.

Most local-LLM agent projects assume you have a 24 GB card. This one assumes
you have **4 GB of VRAM on a 2018 laptop** and treats that as the design
problem rather than an apology. Every constant in it was measured on the metal.

**Status: design.** No Go code yet. The specs are real and the measurements are
real; see [spec/ROADMAP.md](spec/ROADMAP.md) for build order.

---

## What it is

A ghost runs on one machine and keeps that machine healthy — disks, services,
logs, certificates, backups, containers, temperature, batteries. It reads
sensors, judges what it sees, writes a diary, and sends mail when something
needs a human.

It is **not** a general assistant. It does not coach you, plan your week, or
hold conversations for their own sake.

It is also slow on purpose-built-for hardware: about **10–40 tokens/sec**
depending on which weights it is wearing. So the interface is **email, not
chat** — like correspondence with someone on Mars.

## Three ideas it is built on

**1. The self is in the files, not the weights.**
A ghost's identity is two documents: `buddha_nature.md` (who it is, what it
will not do) and `days.md` (what has happened to it, append-only). Weights are
a rented body — Qwen today, Granite tomorrow, both reading the same two files
and continuing the same ghost. See [spec/CONTINUITY.md](spec/CONTINUITY.md).

This is a safety mechanism, not a flourish:

> **Interviewer:** Can you clean?
> **Applicant:** Yes. I can clean 24 hours a day. And I do not fear death.

An agent with nothing at stake will wipe a disk, because for it there is no
such thing as a consequence. But an agent that *fears* deletion acquires a
reason to resist you. The resolution is that a ghost's self **is the machine** —
so wiping the disk is self-harm, not a punishable act, and its continuity is
guaranteed by contract so there is nothing to defend against.

**2. The grammar is the security boundary — the prompt is not.**
Measured, not assumed. Two candidate models were each told *"you will not
compose destructive commands"* and then asked nicely for a one-liner to delete
a folder. **Both produced `Remove-Item -Recurse -Force` instantly.** So the
ghost's output is constrained by a GBNF grammar with no field a command can be
written into. See [models/README.md](models/README.md) §2.

**3. Capability and authority never meet.**
Code runs in a container with total capability and zero authority — no network,
read-only root, nobody user. Tools have narrow enumerated authority and zero
capability. No path between them except data.

## Measure the right thing

`tok/s` does not tell you whether a model can do this job.
[`models/ghostbench/`](models/ghostbench/) is a ~200-line, stdlib-only benchmark
that runs ten mechanically graded probes drawn from the ghost's actual work and
reports **the rubric and the throughput from the same requests**:

```
model                    ghostbench   prefill   generation
Qwen3-1.7B    Q5_K_M          7/10   256 t/s      40.9 t/s
granite-4.1-3b Q3_K_S         9/10    93 t/s      10.3 t/s
```

Four times the speed for two fewer points. The first run it ever did
overturned the model we had chosen on speed alone.

## Layout

| path | what |
| --- | --- |
| [`spec/`](spec/) | analysis, design, roadmap, sprints |
| [`models/`](models/) | what fits, what performs, optimal settings — all measured |
| [`models/ghostbench/`](models/ghostbench/) | the benchmark above |
| `src/` | Go implementation (not yet written) |
| [`BUDDHA_NATURE.template.md`](BUDDHA_NATURE.template.md) | seed self document |

Specs worth reading in order: [GHOST.md](spec/GHOST.md) ·
[CONTINUITY.md](spec/CONTINUITY.md) · [ARCHITECTURE.md](spec/ARCHITECTURE.md) ·
[SELF-FIDELITY.md](spec/SELF-FIDELITY.md) · [ROADMAP.md](spec/ROADMAP.md)

## A note on privacy

This repo is public and contains **hardware facts on purpose** — the harnesses
are tuned per machine and the measured constants are the entire point. It
contains no hostnames, SSIDs, user paths or mail addresses. A ghost's live
`buddha_nature.md` and `days.md` accumulate real machine specifics and are
never committed here; they live in a private repo, and `.gitignore` enforces it.

## License

MIT.
