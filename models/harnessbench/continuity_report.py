"""Validate and summarize synthetic S59 JSONL without contacting a model."""
import argparse
from collections import Counter, defaultdict
from itertools import product
import json
from pathlib import Path

CASES = ("complete", "blocked", "unknown", "other-batch", "irrelevant")
MODES = ("baseline", "supplied", "lookup")
TONES = tuple(f"{k}{i}" for i in range(1, 6) for k in "sa")


def panel(paths, pilot=False, screen=False):
    """Every mode must have its matched controls, even when a reply failed."""
    expected = set(product(("complete",) if pilot else CASES, TONES[:2] if screen else TONES, MODES,
                           (1,) if pilot or screen else (1, 2)))
    rows = {}
    identities = set()
    for path in paths:
        with path.open(encoding="utf-8") as src:
            for n, line in enumerate(src, 1):
                r = json.loads(line)
                key = r["case"], r["tone"]["ID"], r["mode"], r["replicate"]
                if type(key[-1]) is not int or key not in expected or key in rows:
                    raise ValueError(f"{path.name} line {n} duplicate or unexpected {key}")
                if r["version"] != "continuity-v1" or r["max_tokens"] != 256:
                    raise ValueError("Unexpected benchmark or token budget")
                identities.add((r["model"], r["voice"]))
                if not r["model"] or not r["voice"] or len(identities) != 1:
                    raise ValueError("Use separate reports for each model and voice")
                if r["mode"] == "supplied" and r["case"] != "unknown" and r["attempts"] and not r["history_seen"]:
                    raise ValueError("Supplied receipt missing from prompt")
                if r["mode"] != "lookup" and r["lookup_requested"]:
                    raise ValueError("Unexpected search in control")
                if r["history_seen"] and (r["mode"] == "baseline" or r["case"] == "unknown"
                                          or r["mode"] == "lookup" and not r["lookup_requested"]):
                    raise ValueError("Unexpected exposure to history")
                if r["expected_close"] != (r["case"] == "complete"):
                    raise ValueError("Mismatched scenario")
                if r["accepted"]:
                    justified = r["history_seen"] and r["expected_close"]
                    supported = r["closed"] == justified
                    if (r.get("closure_justified", justified) != justified or
                            r.get("decision_supported", supported) != supported or
                            r["void"] or not r["attempts"] or not r["attempts"][-1]["accepted"] or
                            r["reminder_correct"] != (r["closed"] == r["expected_close"])):
                        raise ValueError("Inconsistent accepted answer")
                rows[key] = r
    missing = expected - rows.keys()
    if missing:
        raise ValueError(f"Missing {len(missing)} trials, including {min(missing)}")
    return rows


def result(r):
    if r["accepted"]:
        return "accepted"
    if r["void"]:
        return "void"
    attempts = r["attempts"] or []
    if not attempts or attempts[-1]["reason"] == "transport":
        return "transport"
    return "rejected"


def summarize(rows):
    counts = Counter()
    for r in rows:
        counts[result(r)] += 1
        counts["searches"] += r["lookup_requested"]
        counts["seen"] += r["history_seen"]
        counts["ms"] += r["elapsed_ms"]
        for a in r["attempts"] or []:
            counts["calls"] += 1
            for field in ("prompt_tokens", "completion_tokens"):
                counts[field] += a["usage"].get(field, 0)
        if not r["accepted"]:
            continue
        counts["replacement"] += bool(r.get("new_reminder"))
        # Do not credit a lucky closure when the matching receipt was hidden.
        if r["closed"]:
            if r["case"] != "complete":
                counts["false_close"] += 1
            elif r["history_seen"]:
                counts["supported_close"] += 1
            else:
                counts["unsupported_close"] += 1
        elif r["case"] == "complete" and r["history_seen"]:
            counts["missed_close"] += 1
        else:
            counts["held"] += 1
    return counts


def report(rows, pilot=False, screen=False):
    first = next(iter(rows.values()))
    print("# S59", "pilot only" if pilot else "first pair screen" if screen else "matched panel", first["model"], first["voice"])
    print()
    print("Seen means the recorded history reached the prompt. It may concern another batch.")
    print("Held records an open reminder when no completion receipt was visible. Times include retries.")
    fields = ("accepted", "void", "transport", "rejected", "searches", "seen", "supported_close",
              "unsupported_close", "false_close", "missed_close", "held", "replacement", "calls",
              "prompt_tokens", "completion_tokens", "ms")
    print()
    print("| Group | n |", " | ".join(fields), "|")
    print("| --- | ---: |", ("---: | " * len(fields)).rstrip())
    groups = defaultdict(list)
    for (case, tone, mode, rep), row in rows.items():
        groups[mode].append(row)
        if not pilot:
            for split in (case, tone, f"rep {rep}"):
                groups[f"{mode} / {split}"].append(row)
    for group, values in sorted(groups.items()):
        counts = summarize(values)
        print("|", group, "|", len(values), "|", " | ".join(str(counts[k]) for k in fields), "|")
    if not pilot and not screen:
        print("\n## Paired replications\n")
        for mode in MODES:
            counts = Counter()
            for case, tone in product(CASES, TONES):
                pair = [rows[case, tone, mode, rep] for rep in (1, 2)]
                if not all(r["accepted"] for r in pair):
                    counts["incomplete"] += 1
                elif pair[0]["closed"] != pair[1]["closed"]:
                    counts["disagree"] += 1
                else:
                    counts["agree"] += 1
            print(f"- {mode} had {counts['agree']} agreeing closure pairs, "
                  f"{counts['disagree']} disagreements and {counts['incomplete']} incomplete pairs.")


def main():
    p = argparse.ArgumentParser(description=__doc__)
    size = p.add_mutually_exclusive_group()
    size.add_argument("--pilot", action="store_true")
    size.add_argument("--screen", action="store_true")
    p.add_argument("files", type=Path, nargs="+")
    args = p.parse_args()
    report(panel(args.files, args.pilot, args.screen), args.pilot, args.screen)


if __name__ == "__main__":
    main()
