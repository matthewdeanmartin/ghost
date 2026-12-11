"""Summarize matched JSONL trials. Human grades describe meaning and voice."""

import argparse
import csv
import json
import sys
from collections import Counter, defaultdict
from pathlib import Path


def key(row):
    return (row["prompt_version"], row["task"], row.get("form", ""),
            str(row["replicate"]), row["tone"]["ID"])


def main():
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("trials", type=Path, nargs="+")
    cli.add_argument("--grades", type=Path)
    cli.add_argument("--read", action="store_true",
                     help="print the final replies for human grading")
    args = cli.parse_args()
    rows = [json.loads(line) for path in args.trials
            for line in path.read_text(encoding="utf-8-sig").splitlines() if line]
    grades = {}
    if args.grades:
        with args.grades.open(encoding="utf-8-sig", newline="") as src:
            for g in csv.DictReader(src, delimiter="\t"):
                k = tuple(g[x] for x in ("version", "task", "form", "replicate", "tone"))
                if k in grades:
                    raise ValueError(f"duplicate grade: {k}")
                grades[k] = g
    panels = defaultdict(set)
    conditions = {}
    counts = defaultdict(Counter)
    voices = defaultdict(Counter)
    for r in rows:
        k = key(r)
        if k[-1] in panels[k[:-1]]:
            raise ValueError(f"duplicate trial: {k}")
        panels[k[:-1]].add(k[-1])
        tone = r["tone"]
        messages = [dict(m) for m in r["messages"]]
        suffix = "\n" + tone["Text"]
        if not messages[0]["content"].endswith(suffix):
            raise ValueError(f"tone missing in request: {k}")
        messages[0]["content"] = messages[0]["content"][:-len(suffix)]
        held = (messages, r["model"], r["grammar"], r["temperature_ladder"], r["max_tokens"])
        if held != conditions.setdefault(k[:-1], held):
            raise ValueError(f"unmatched task, evidence or model settings: {k}")
        if args.read:
            print(" / ".join(k), r["raw"].replace("\n", " | "))
        group = k[:3] + (tone["Register"],)
        c = counts[group]
        c["trials"] += 1
        c["accepted"] += r["accepted"]
        c["retried"] += r["attempts"] > 1
        c["echo-rejections"] += sum(a["reason"] == "echo" for a in r["attempt_log"])
        if args.grades:
            g = grades[k]
            for metric in ("grounded", "echo", "refusal"):
                if g[metric] not in {"0", "1"}:
                    raise ValueError(f"invalid human grade: {k} {metric}")
                c[metric] += int(g[metric])
            voices[group][g["voice"]] += 1
    expected = {f"{prefix}{i}" for prefix in "sa" for i in range(1, 6)}
    for panel, ids in panels.items():
        if ids != expected:
            sys.exit(f"incomplete panel {panel}: missing {sorted(expected - ids)}")
    for group in sorted(counts):
        print(" / ".join(x for x in group if x),
              json.dumps(dict(counts[group])), dict(voices[group]) or "")


if __name__ == "__main__":
    main()
