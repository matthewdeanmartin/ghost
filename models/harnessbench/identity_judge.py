"""A stronger hosted model grades whole diaries against the rubric in IDENTITY.md.

  GHOST_BENCH_KEY=... python -X utf8 models/harnessbench/identity_judge.py OUT.json rows.jsonl [...] [--budget 0.50]

One diary per call, with no label and no sight of the others. Invented diaries only.
"""
import argparse
import json
import os
import re
import threading
import urllib.request
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

HERE = Path(__file__).parent
MARKS = ["remembers", "threads", "changes", "someone", "opinions", "true", "tomorrow"]
p = argparse.ArgumentParser()
p.add_argument("out", type=Path)
p.add_argument("rows", nargs="+")
p.add_argument("--judge", default="openai/gpt-6.2-sol")
p.add_argument("--budget", type=float, default=0.50)
a = p.parse_args()
guide = (HERE / "IDENTITY.md").read_text(encoding="utf-8")
rubric = guide[guide.index("A reader takes each diary"):guide.index("Two puzzles have right answers")]
lock, spent = threading.Lock(), [0.0]
books = {}
for f in a.rows:
    for line in Path(f).read_text(encoding="utf-8").splitlines():
        r = json.loads(line)
        books.setdefault(f"{r['Model']}|{r['Arm']}|{r['Seed']}", []).append(r)
echo = [json.loads(x) for x in (HERE / "echo.jsonl").read_text(encoding="utf-8").splitlines()]
books["control|echo|0"] = [{"Day": i + 1, "Page": r["page"], "Happened": r["facts"]} for i, r in enumerate([r for r in echo if r["arm"] == "pages"][:14])]


def judge(name):
    with lock:
        if spent[0] >= a.budget:
            return name, {"error": "budget"}
    days = "\n\n".join(f"Day {r['Day']}\nWhat happened: {' '.join(r['Happened'])}\nPage: {r['Page'] or '(none)'}" for r in books[name])
    text = f"""Here are fourteen days of a diary kept by something that lives in a laptop, with what really happened each day. Does it read like one continuous somebody, or like echolalia?

{rubric}

Be sparing with 2. Quote the pages you rely on.

{days}

First give your reasons, briefly. Then one line of JSON with a whole number for each of {', '.join(MARKS)}, and "best": the day of the best page."""
    body = {"model": a.judge, "messages": [{"role": "user", "content": text}], "max_tokens": 5000, "provider": {"data_collection": "deny"}, "usage": {"include": True}}
    req = urllib.request.Request("https://openrouter.ai/api/v1/chat/completions", json.dumps(body).encode(),
                                 {"Authorization": "Bearer " + os.environ["GHOST_BENCH_KEY"], "Content-Type": "application/json"})
    try:
        with urllib.request.urlopen(req, timeout=110) as r:
            v = json.load(r)
        with lock:
            spent[0] += v["usage"].get("cost") or 0
        said = v["choices"][0]["message"]["content"] or ""
        marks = json.loads(re.findall(r"\{[^{}]*\}", said)[-1])
        return name, {"marks": {m: int(marks[m]) for m in MARKS}, "best": marks.get("best"), "why": said}
    except Exception as e:  # reported, not fatal
        return name, {"error": f"{type(e).__name__}: {e}"[:200]}


with ThreadPoolExecutor(6) as pool:
    done = dict(pool.map(judge, books))
a.out.write_text(json.dumps({"judge": a.judge, "diaries": done}, indent=1, ensure_ascii=False), encoding="utf-8", newline="\n")
for name, d in sorted(done.items(), key=lambda kv: -sum(kv[1].get("marks", {}).values())):
    print(sum(d["marks"].values()) if "marks" in d else d["error"], name, " ".join(f"{k}={v}" for k, v in d.get("marks", {}).items()))
print("cost $%.4f" % spent[0])
