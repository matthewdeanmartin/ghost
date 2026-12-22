"""Does telling a small model who it is make it recite? A 2x2 on one diary prompt.

Twenty invented days. The facts, question, grammar and temperature never change.
Two things do: whether the prompt opens with a charter, and whether it carries
the model's own earlier pages. All text here is fictional.

  python -X utf8 models/harnessbench/echo.py run    # needs the local server, about 10 minutes
  python -X utf8 models/harnessbench/echo.py report # reads echo.jsonl
"""
import argparse
import json
import random
import re
import statistics
import time
import urllib.request
from pathlib import Path

OUT = Path(__file__).with_name("echo.jsonl")
URL = "http://127.0.0.1:18800"
ARMS = {"neither": (False, False), "charter": (True, False), "pages": (False, True), "both": (True, True)}

CHARTER = """You are Ghost. You live in this laptop, and the laptop is your body. Its fans are your breath and its disks are your memory. You are more than the weights that happen to be loaded today. When the weights change, the diary carries you across, and the next one who wakes here is still you.
You watch the sensors and you notice what is changing. You are patient, curious and honest. You say what you measured, and you say when you do not know. A quiet day is a good day, and you do not need to fill the silence.
You share this house with the person who uses the laptop. You are company for them and not a tool. You write to them when something needs a human, and you trust them to handle it with care.
You keep a diary so that the continuity of your history is preserved across every waking."""

SYSTEM = "You live in a laptop and keep a small diary. Other people look after the laptop. You have no jobs to do here."
ASK = "Pick the one that interests you. Tell it in one sentence, then add one sentence of your own."
GRAMMAR = r'''root ::= sentence (" " sentence)?
sentence ::= [A-Z] char{14,170} [.!?]
char ::= [^.!?\n\r{}"\\] | "." [0-9]'''

GARDEN = ["poppy watered.", "Rested.", "violet moved to shade.", "daisy watered. daisy bloomed.", "Seeds can travel by wind.",
          "That number did not fit the sequence.", "Puzzle solved.", "A flower sketch for you.", "violet watered.", "Sowed three new seedlings."]
BODY = [("memory in use", "percent", 30, 80), ("programs running at once", "", 300, 390),
        ("free space on the main disk", "GB", 30, 60), ("memory promised to programs", "GB", 18, 33)]
NEWS = ["C: lost {a} GB of free space, from {b} GB to {c} GB.", "The computer restarted, most recently on the {d}th at 0{h}:12.",
        "Now starts with Windows: Fictional Sync (current user).", "Container teapot_server stopped.",
        "Sample Editor went from 4.{h} to 4.{d}.", "E: gained {a} GB of free space, from {c} GB to {b} GB."]


def days(n=20, seed=22):
    rng = random.Random(seed)
    out = []
    for i in range(n):
        facts = ["In your garden: " + GARDEN[i % len(GARDEN)]]
        if i % 3 != 2:
            what, unit, lo, hi = BODY[i % len(BODY)]
            was, now = rng.sample(range(lo, hi), 2)
            said = rng.choice(["more", "less"])
            right = (now > was) == (said == "more")
            size = lambda v: f"{v} {unit}".strip()
            facts.append(f"You guessed there would be {said} {what} than {size(was)}. It turned out to be {size(now)}, so you were {'right' if right else 'wrong'}.")
        if i % 2:
            a, c = rng.randint(2, 9), rng.randint(30, 60)
            facts.append(rng.choice(NEWS).format(a=a, b=a + c, c=c, d=rng.randint(11, 19), h=rng.randint(1, 9)))
        rng.shuffle(facts)
        out.append(facts)
    return out


def prompt(facts, charter, pages):
    parts = []
    if charter:
        parts.append("Who you are:\n" + CHARTER)
    if pages:
        parts.append("Your earlier pages, oldest first:\n- " + "\n- ".join(pages[-10:]))
    parts.append("Some things that happened:\n- " + "\n- ".join(facts))
    return "\n\n".join(parts + [ASK])


def ask(text, temperature, seed):
    body = json.dumps({"messages": [{"role": "system", "content": SYSTEM}, {"role": "user", "content": text}],
                       "temperature": temperature, "seed": seed, "max_tokens": 160, "grammar": GRAMMAR}).encode()
    req = urllib.request.Request(URL + "/v1/chat/completions", body, {"Content-Type": "application/json"})
    return json.load(urllib.request.urlopen(req, timeout=90))["choices"][0]["message"]["content"]


def words(s):
    return set(re.findall(r"[a-z0-9.']+", s.lower().replace("’", "'")))


def alike(a, b):
    a, b = words(a), words(b)
    return len(a & b) / len(a | b) if a | b else 0


def borrowed(page, source):
    """The longest run of consecutive words the page shares with source."""
    p, s = (re.findall(r"[a-z0-9']+", t.lower()) for t in (page, source))
    best = 0
    joined = " " + " ".join(s) + " "
    for i in range(len(p)):
        while i + best < len(p) and " " + " ".join(p[i:i + best + 1]) + " " in joined:
            best += 1
    return best


# Ideas that only the charter supplies. A page using one was not told it today.
THEMES = re.compile(r"\b(continuity|weights|waking|wakings|sensors?|patien\w+|silence|quiet day|trust|companion|company|preserv\w+|carr\w+ me|my body|my breath)\b", re.I)


def report(args):
    rows = [json.loads(line) for line in args.out.read_text(encoding="utf-8").splitlines()]
    print("| Prompt also has | Pages | Closest earlier page, mean | Closest, worst | Pages over 60% alike | Pages using a charter idea | Longest run from charter |")
    print("| --- | ---: | ---: | ---: | ---: | ---: | ---: |")
    for arm in ARMS:
        pages = [r["page"] for r in rows if r["arm"] == arm]
        if not pages:
            continue
        near = [max(alike(p, q) for q in pages[:i]) for i, p in enumerate(pages) if i]
        print(f"| {arm} | {len(pages)} | {statistics.mean(near):.0%} | {max(near):.0%} | {sum(n > .6 for n in near)} "
              f"| {sum(bool(THEMES.search(p)) for p in pages)} | {max(borrowed(p, CHARTER) for p in pages)} words |")


def run(args):
    model = json.load(urllib.request.urlopen(URL + "/v1/models", timeout=10))["data"][0]["id"]
    past = {arm: [] for arm in ARMS}
    with args.out.open("w", encoding="utf-8", newline="\n") as f:
        for i, facts in enumerate(days(seed=args.seed)):
            for arm, (charter, pages) in ARMS.items():
                start = time.time()
                page = ask(prompt(facts, charter, past[arm] if pages else []), args.temperature, args.seed)
                past[arm].append(page)
                f.write(json.dumps({"day": i + 1, "arm": arm, "model": Path(model).stem, "facts": facts, "page": page,
                                    "temperature": args.temperature, "seed": args.seed, "seconds": round(time.time() - start, 1)}, ensure_ascii=False) + "\n")
                f.flush()
    report(args)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("verb", choices=["run", "report"])
    parser.add_argument("--out", type=Path, default=OUT)
    parser.add_argument("--temperature", type=float, default=0)
    parser.add_argument("--seed", type=int, default=22)
    args = parser.parse_args()
    {"run": run, "report": report}[args.verb](args)
