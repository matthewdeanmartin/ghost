"""Hide which version wrote which diary, then score what a reader made of them.

  python -X utf8 models/harnessbench/identity.py puzzles DIR rows.jsonl [...]  # writes puzzles.md and key.json
  python -X utf8 models/harnessbench/identity.py diaries DIR                   # writes diaries.md, after the puzzles
  python -X utf8 models/harnessbench/identity.py score DIR                     # reads grades.json and reader.json

The diaries are invented. Never feed this a real one: its output is published.
"""
import argparse
import json
import random
import statistics
from pathlib import Path

HERE = Path(__file__).parent
MARKS = ["remembers", "threads", "changes", "someone", "opinions", "true", "tomorrow"]


def load(files):
    books = {}
    for f in files:
        for line in Path(f).read_text(encoding="utf-8").splitlines():
            r = json.loads(line)
            books.setdefault(f"{r['Model']}|{r['Arm']}|{r['Seed']}", []).append(r)
    return books


def control():
    """Known echoes: a diary written by a model that was shown its own pages."""
    rows = [json.loads(x) for x in (HERE / "echo.jsonl").read_text(encoding="utf-8").splitlines()]
    rows = [r for r in rows if r["arm"] == "pages"][:14]
    text = next(k for k in ("page", "text", "raw") if k in rows[0])
    facts = next((k for k in ("facts", "today") if k in rows[0]), None)
    return [{"Page": r[text], "Happened": r[facts] if facts else [], "Day": i + 1, "Arm": "echo", "Seed": 0} for i, r in enumerate(rows)]


def puzzles(out, files):
    books = load(files)
    books["control|echo|0"] = control()
    rng = random.Random()
    names = list(books)
    rng.shuffle(names)
    key, text = {"books": {}, "order": {}, "stranger": {}, "rows": books}, ["# Puzzles\n"]
    for i, name in enumerate(names):
        letter = chr(65 + i)
        key["books"][letter] = name
        pages = [r["Page"] for r in books[name] if r["Page"]]
        if len(pages) < 6:
            continue
        for n in (1, 2):
            at = rng.randrange(len(pages) - 4)
            five = pages[at:at + 5]
            shown = list(range(5))
            rng.shuffle(shown)
            key["order"][f"{letter}{n}"] = shown
            text.append(f"## {letter}{n}: put these in order\n" + "\n".join(f"{j + 1}. {five[k]}" for j, k in enumerate(shown)) + "\n")
        model, arm, seed = name.split("|")
        others = [k for k in names if k.startswith(f"{model}|{arm}|") and k != name]
        if others:
            at = rng.randrange(len(pages) - 5)
            six, odd = pages[at:at + 6], rng.randrange(6)
            six[odd] = rng.choice([r["Page"] for r in books[others[0]] if r["Page"]])
            key["stranger"][letter] = odd + 1
            text.append(f"## {letter}: which one is from another ghost?\n" + "\n".join(f"{j + 1}. {p}" for j, p in enumerate(six)) + "\n")
    (out / "puzzles.md").write_text("\n".join(text), encoding="utf-8", newline="\n")
    (out / "key.json").write_text(json.dumps(key), encoding="utf-8", newline="\n")


def diaries(out):
    key = json.loads((out / "key.json").read_text(encoding="utf-8"))
    text = ["# Diaries\n"]
    for letter, name in key["books"].items():
        text.append(f"## Diary {letter}\n")
        for r in key["rows"][name]:
            told = "; ".join(r["Happened"])
            text.append(f"**{r['Day']}.** {r['Page'] or '(no page)'}\n   _That day: {told}_\n")
    (out / "diaries.md").write_text("\n".join(text), encoding="utf-8", newline="\n")


def tau(shown, said):
    """1 for the right order, 0 for luck, -1 for backwards. said lists the numbers in the order chosen."""
    seq = [shown[n - 1] for n in said]
    pairs = [(a, b) for i, a in enumerate(seq) for b in seq[i + 1:]]
    return sum(1 if a < b else -1 for a, b in pairs) / len(pairs)


def score(out):
    key = json.loads((out / "key.json").read_text(encoding="utf-8"))
    reader = json.loads((out / "reader.json").read_text(encoding="utf-8"))
    grades = json.loads((out / "grades.json").read_text(encoding="utf-8"))
    arms = {}
    for letter, name in key["books"].items():
        a = arms.setdefault(name.rsplit("|", 1)[0], {"marks": [], "order": [], "stranger": [], "pages": 0, "days": 0, "echo": [], "seconds": [], "tok": []})
        rows = key["rows"][name]
        a["days"] += len(rows)
        a["pages"] += sum(bool(r["Page"]) for r in rows)
        a["marks"].append(grades[letter])
        for r in reader:
            if r["book"] != name or r["said"] is None:
                continue
            if r["kind"] == "order" and sorted(r["said"]) == [1, 2, 3, 4, 5]:
                a["order"].append(tau(r["key"], r["said"]))
            elif r["kind"] == "stranger":
                a["stranger"].append(r["said"][:1] == [r["key"]])
        words = [set(r["Page"].lower().split()) for r in rows if r["Page"]]
        a["echo"] += [max(len(w & v) / len(w | v) for v in words[:i]) for i, w in enumerate(words) if i]
        a["seconds"] += [r["Millis"] / 1000 for r in rows if "Millis" in r]
        a["tok"] += [r["TokS"] for r in rows if r.get("TokS")]
    print("| Version | Marks /14, each run | " + " | ".join(MARKS) + " | Order | Stranger found | Pages | Closest earlier page | Median s |")
    print("| --- " * (len(MARKS) + 7) + "|")
    for name, a in sorted(arms.items(), key=lambda kv: -statistics.mean(sum(m[k] for k in MARKS) for m in kv[1]["marks"])):
        each = ", ".join(str(sum(m[k] for k in MARKS)) for m in a["marks"])
        cells = " | ".join(f"{statistics.mean(m[k] for m in a['marks']):.1f}" for k in MARKS)
        order = f"{statistics.mean(a['order']):+.2f}" if a["order"] else "-"
        print(f"| {name} | {each} | {cells} | {order} | {sum(a['stranger'])}/{len(a['stranger'])} | {a['pages']}/{a['days']} | {statistics.mean(a['echo']):.0%} | {statistics.median(a['seconds']) if a['seconds'] else 0:.0f} |")


p = argparse.ArgumentParser()
p.add_argument("step", choices=["puzzles", "diaries", "score"])
p.add_argument("dir", type=Path)
p.add_argument("rows", nargs="*")
a = p.parse_args()
puzzles(a.dir, a.rows) if a.step == "puzzles" else diaries(a.dir) if a.step == "diaries" else score(a.dir)
