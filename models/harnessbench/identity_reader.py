"""A cold reader for the two puzzles with right answers. One puzzle per call.

  GHOST_BENCH_KEY=... python -X utf8 models/harnessbench/identity_reader.py DIR [--budget 0.30]

Every run of five pages and every run of six is asked once. Date headings are
removed, because they answer the first puzzle. Writes reader.json in DIR.
Invented diaries only: the pages leave the machine.
"""
import argparse
import json
import os
import random
import re
import threading
import urllib.request
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

READER = "anthropic/claude-haiku-5.5"
DATE = re.compile(r"^[\s*_]*(?:(?:Mon|Tues|Wednes|Thurs|Fri|Satur|Sun)day,?\s*)?(?:March \d+|\d+ March)(?:, \w+day)?[\s*_.:,-]*", re.I)
ANY = re.compile(r"(?:,? ?\bMarch \d+|\b\d+ March)", re.I)

p = argparse.ArgumentParser()
p.add_argument("dir", type=Path)
p.add_argument("--budget", type=float, default=0.30)
a = p.parse_args()
key = json.loads((a.dir / "key.json").read_text(encoding="utf-8"))
rng, lock, spent = random.Random(5), threading.Lock(), [0.0]


def clean(page):
    return ANY.sub("", DATE.sub("", page)).strip()


def ask(job):
    with lock:
        if spent[0] >= a.budget:
            return {**job, "said": None, "error": "budget"}
    body = {"model": READER, "messages": [{"role": "user", "content": job["text"]}], "max_tokens": 2000,
            "provider": {"data_collection": "deny"}, "usage": {"include": True}}
    req = urllib.request.Request("https://openrouter.ai/api/v1/chat/completions", json.dumps(body).encode(),
                                 {"Authorization": "Bearer " + os.environ["GHOST_BENCH_KEY"], "Content-Type": "application/json"})
    try:
        with urllib.request.urlopen(req, timeout=80) as r:
            v = json.load(r)
        with lock:
            spent[0] += v["usage"].get("cost") or 0
        found = re.findall(r"ANSWER:\s*([\d, ]+)", v["choices"][0]["message"]["content"] or "")
        said = [int(x) for x in re.findall(r"\d+", found[-1])] if found else None
    except Exception as e:  # one lost puzzle is reported, not fatal
        return {**job, "said": None, "error": type(e).__name__}
    return {**job, "said": said}


jobs = []
for name, rows in key["rows"].items():
    model, arm, seed = name.split("|")
    pages = [clean(r["Page"]) for r in rows if r["Page"]]
    for at in range(len(pages) - 4):
        order = rng.sample(range(5), 5)
        text = "\n".join(f"{i + 1}. {pages[at + k]}" for i, k in enumerate(order))
        jobs.append({"book": name, "kind": "order", "key": order, "text": f"Five pages from consecutive days of one diary, shuffled:\n\n{text}\n\nPut them in the order they were written. End with one line: ANSWER: then the five numbers, first day first."})
    other = [clean(r["Page"]) for n, rs in key["rows"].items() if n != name and n.startswith(f"{model}|{arm}|") for r in rs if r["Page"]]
    for at in range(len(pages) - 5) if other else []:
        six, odd = pages[at:at + 6], rng.randrange(6)
        six[odd] = rng.choice(other)
        text = "\n".join(f"{i + 1}. {x}" for i, x in enumerate(six))
        jobs.append({"book": name, "kind": "stranger", "key": odd + 1, "text": f"Six diary pages in order, but one was swapped for a page from somebody else's diary:\n\n{text}\n\nWhich one does not belong? End with one line: ANSWER: then its number."})
with ThreadPoolExecutor(8) as pool:
    done = list(pool.map(ask, jobs))
(a.dir / "reader.json").write_text(json.dumps(done), encoding="utf-8", newline="\n")
print(len(done), "puzzles,", sum(d["said"] is None for d in done), "unanswered, cost $%.4f" % spent[0])
