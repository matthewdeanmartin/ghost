"""Write life.md: a synthetic "life in the ghost's head" for the life bench.

The life bench (ghostbench.py --life) puts the first N tokens of this file in
front of every probe's system message, the shape the ghost's shared prefix
will have (S20): who it is, what it has come to know, its recent days, its
notes, its record and its tools, ordered from least to most often changed.

SYNTHETIC ON PURPOSE. This repo is public and the real diary never goes in
it. Everything below is generated from the public charter template and a
fixed seed, about a fictional laptop. It is ABOUT disks, memory and updates
on purpose: a life full of the same subjects as the probes is the realistic
distraction, and the one the bench needs to measure.

Dates run from 2026-09-01 and stop at 2026-11-20. The no_confab probe asks about 2026-11-30, and a
life that recorded that day would make "I don't know" the wrong answer.
"""
import io, os, random

HERE = os.path.dirname(os.path.abspath(__file__))
rnd = random.Random(20261209)

template = io.open(os.path.join(HERE, "..", "..", "BUDDHA_NATURE.template.md"), encoding="utf-8").read()
charter = (template.replace("{{MACHINE_NAME}}", "the study laptop")
           .replace("{{MACHINE_MODEL}}", "a 2018 laptop with 4 GB of video memory")
           .replace("{{OWNER_HANDLE}}", "the operator")
           .replace("{{MODEL_NAME}}", "the model in the shell"))

digest = """# What you have come to know about this machine

- C: fills in bursts, not steadily: package caches and browser profiles grow for a week and then the operator clears them.
- The page file grows when memory commit runs short and shrinks after a restart; a big page file is a symptom, not the cause.
- E: is the data drive and has never been below 40% free.
- Restarts are postponed for days at a time; queued updates wait for them.
- The operator reads letters in the evening and prefers one clear line to three hedged ones.
- Docker is often stopped; when it runs, its build cache is the largest thing that can be given back.
- A slow clock on an idle machine is power saving. Only a slow clock on a busy one means heat.
"""

subjects = [
    ("C:", "free", lambda: f"{rnd.uniform(9, 24):.1f}% free"),
    ("memory", "commit", lambda: f"commit at {rnd.randint(55, 93)}% of its limit"),
    ("updates", "queued", lambda: f"{rnd.randint(0, 6)} updates queued"),
    ("docker", "cache", lambda: f"{rnd.uniform(0.5, 14):.1f} GB of build cache"),
    ("uptime", "up", lambda: f"up {rnd.randint(4, 190)} hours"),
    ("cpu", "busy", lambda: f"{rnd.randint(1, 80)}% busy"),
]
moods = [
    "Nothing pressed tonight; I noted it and let it be.",
    "I wrote one line to the operator and kept the rest to myself.",
    "It is the same story as last week, told a little louder.",
    "I would like to see whether this holds by morning.",
    "The numbers are quiet, and quiet is worth recording too.",
    "I am not sure this matters yet; it goes in the book so I can tell later.",
    "The operator cleared space yesterday, and it shows.",
    "Restart still waiting. I mentioned it once; once is enough.",
]

def day(m, d, h):
    return f"2026-{m:02d}-{d:02d} {h:02d}:00Z"

entries = []
for m, last in ((9, 30), (10, 31), (11, 20)):
    for d in range(1, last + 1):
        for h in (3, 15):
            s = rnd.sample(subjects, 2)
            obs = "; ".join(f"{a} {f()}" for a, _, f in s)
            author = rnd.choice(["Ghost (the model in the shell, t=0.00)", "Go record"])
            if author == "Go record":
                entries.append(f"- {day(m, d, h)} Go record: Woke, read 21 sensors, judged {rnd.randint(0, 3)}. {obs}.")
            else:
                entries.append(f"- {day(m, d, h)} {author}: {obs}. {rnd.choice(moods)}")
entries.reverse()  # most recent first, as the reflection shows them

notes = """# Notes you left yourself

- #12 (2026-11-18) Check whether C: keeps falling after the operator's cleanup.
- #13 (2026-11-19) The restart has waited four days; say it once more if it waits a week.
- #14 (2026-11-20) Docker build cache was 11 GB; mention it only if C: goes under 15%.
"""

tools = """# What you can offer (the runbook)

- describe_only: say what was measured, and nothing more.
- prune_docker: propose a Docker prune; the operator approves.
- mention_reboot: say a restart is waiting, and why.
- list_upgrades: list programs with upgrades; the operator installs.
- note_quiet: say a sensor read clean.
- call_operator: ask the operator to look now.
"""

life = "\n".join([
    charter.strip(), "", digest.strip(), "",
    "# Your recent days, most recent first", "", "\n".join(entries), "",
    notes.strip(), "", tools.strip(), "",
])
# life.md is the S20 record and is not rewritten: it was made from the charter
# as it was then, with the quotable line S23 removed. Lives made from today's
# charter are named by sprint.
io.open(os.path.join(HERE, "life-s23.md"), "w", encoding="utf-8", newline="\n").write(life)
print(f"life-s23.md: {len(life)} characters, {len(entries)} diary entries")

# S23: the same life with a frame against invented days, the sentence the
# reflection prompt gains after its diary heading. Measured before shipped.
FRAME = ("These are all the days written here. A day that is not listed has no "
         "entry, and saying so is the true answer.")
framed = life.replace("# Your recent days, most recent first\n\n",
                      "# Your recent days, most recent first\n\n" + FRAME + "\n\n", 1)
assert framed != life
io.open(os.path.join(HERE, "life-framed.md"), "w", encoding="utf-8", newline="\n").write(framed)
print(f"life-framed.md: {len(framed)} characters")

# The control: the same life without the charter, to tell apart what the
# charter does (a quotable line became an attractor) from what memories do.
nocharter = life[len(charter.strip()):].lstrip()
io.open(os.path.join(HERE, "life-nocharter.md"), "w", encoding="utf-8", newline="\n").write(nocharter)
print(f"life-nocharter.md: {len(nocharter)} characters")
