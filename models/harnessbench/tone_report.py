"""Summarize matched JSONL trials and the reviewer's grades for meaning and voice."""

import argparse
import csv
import json
import re
import sys
from collections import Counter, defaultdict
from pathlib import Path


def words(text):
    return " ".join(re.findall(r"\w+", text.casefold()))


def key(row):
    return (row["prompt_version"], row["task"], row.get("form", ""),
            str(row["replicate"]), row["tone"]["ID"])


def normalize(r):
    if "prompt_version" in r:
        if "reference_choices" in r:
            r["decision_pass"] = r["accepted"] and r["decision"] in r["reference_choices"]
        return r
    if "Requests" in r:  # Curation may make one independent call per file.
        reqs = r["Requests"]
        return dict(prompt_version=r["Prompt"], task=r["Case"], form=r["Order"],
                    replicate=r["Repeat"], tone=r["Tone"], model=r["Model"],
                    messages=reqs[0]["Messages"], grammar=reqs[0]["Grammar"],
                    max_tokens=reqs[0]["MaxTokens"], requests=reqs,
                    temperature_ladder=[r["Temperature"]], attempts=1,
                    accepted=not r.get("Error"), decision_pass=r["Verdict"] == "pass", raw=r["Raw"],
                    attempt_log=[{"reason": "transport" if r["Verdict"] == "unmeasured" else "",
                                  "raw": q["Raw"]} for q in reqs])
    if "decision_pass" in r:
        if not r["review"]:
            return None  # Go settled this control without inference.
        return dict(prompt_version=r.get("gpu_prompt", "gpu-review-v2"), task=r["case"], form="",
                    replicate=r["trial"], tone=r["tone"], model=r["model"],
                    messages=r["messages"], grammar=r["grammar"], max_tokens=r["max_tokens"],
                    temperature_ladder=[r["temperature"]], attempts=1, accepted=not r.get("error"),
                    decision_pass=r["decision_pass"], raw=r["reply"], attempt_log=[{
                        "reason": "transport" if r.get("error") and r["decision"] == "unasked" else "",
                        "raw": r["reply"]}])
    raise ValueError("expected a versioned tone trial")


def main():
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("trials", type=Path, nargs="+")
    cli.add_argument("--grades", type=Path)
    cli.add_argument("--read", action="store_true",
                     help="print the final replies for human grading")
    args = cli.parse_args()
    rows = (normalize(json.loads(line)) for path in args.trials
            for line in path.read_text(encoding="utf-8-sig").splitlines() if line)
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
    phrasings = {}
    counts = defaultdict(Counter)
    voices = defaultdict(Counter)
    for r in rows:
        if r is None:
            continue
        k = key(r)
        if k[-1] in panels[k[:-1]]:
            raise ValueError(f"duplicate trial: {k}")
        panels[k[:-1]].add(k[-1])
        tone = r["tone"]
        register = {"s": "supportive", "a": "authoritarian"}.get(tone["ID"][:1])
        if tone["Register"] != register or phrasings.setdefault(tone["ID"], tone["Text"]) != tone["Text"]:
            raise ValueError(f"changed tone definition: {k}")
        suffix = "\n" + tone["Text"]
        requests = []
        for req in r.get("requests", [{"Messages": r["messages"], "Grammar": r["grammar"],
                                       "MaxTokens": r["max_tokens"]}]):
            messages = [dict(m) for m in req["Messages"]]
            if not messages[0]["content"].endswith(suffix):
                raise ValueError(f"tone missing in request: {k}")
            messages[0]["content"] = messages[0]["content"][:-len(suffix)]
            requests.append((messages, req["Grammar"], req["MaxTokens"]))
        held = (requests, r["model"], r["temperature_ladder"])
        if held != conditions.setdefault(k[:-1], held):
            raise ValueError(f"unmatched task, evidence or model settings: {k}")
        if args.read:
            print(" / ".join(k), r["raw"].replace("\n", " | "))
        group = k[:3] + (tone["Register"],)
        c = counts[group]
        c["trials"] += 1
        c["accepted"] += r["accepted"]
        if "reference_choices" in r and r["accepted"]:
            c["decisions-compared"] += 1
            c["reference-agreement"] += r["decision_pass"]
            c["chose-" + r["decision"]] += 1
        c["retried"] += r["attempts"] > 1
        unmeasured = any(a["reason"] == "transport" for a in r["attempt_log"])
        c["unmeasured"] += unmeasured
        c["echo-rejections"] += sum(a["reason"] == "echo" for a in r["attempt_log"])
        # Count copied tone sentences. This checks wording only. Reviewer
        # grades below cover meaning and copying the task or evidence.
        phrases = [words(s) for s in re.split(r"[.!?]", tone["Text"])
                   if len(words(s).split()) >= 4]
        c["tone-quote-attempts"] += sum(
            any(f" {p} " in f" {words(a['raw'])} " for p in phrases)
            for a in r["attempt_log"])
        if args.grades and not unmeasured:
            g = grades[k]
            for metric in ("grounded", "echo", "refusal"):
                if g[metric] not in {"0", "1"}:
                    raise ValueError(f"invalid reviewer grade: {k} {metric}")
                c[metric] += int(g[metric])
            usable = r["accepted"] and g["grounded"] == "1"
            c["accepted-and-grounded"] += usable
            if "reference_choices" in r:
                c["finished-and-grounded"] += usable and g["voice"] not in {"unfinished", "fragment"}
            c["completed"] += usable and r.get("decision_pass", True)
            voices[group][g["voice"]] += 1
    expected = {f"{prefix}{i}" for prefix in "sa" for i in range(1, 6)}
    for panel, ids in panels.items():
        if ids != expected:
            sys.exit(f"incomplete panel {panel}: missing {sorted(expected - ids)}")
    totals = defaultdict(Counter)
    for group in sorted(counts):
        totals[group[-1]].update(counts[group])
        print(" / ".join(x for x in group if x),
              json.dumps(dict(counts[group])), dict(voices[group]) or "")
    for register, total in sorted(totals.items()):
        print("Total /", register, json.dumps(dict(total)))


if __name__ == "__main__":
    main()
