"""Recompute comparisons and dollar projections from a private experiment directory."""
from collections import Counter
from pathlib import Path
import argparse
import json
import sys

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "ghostbench"))
import ghostbench

from continuity_report import panel
from paid import rows, spent, MODELS


def summary(trials):
    return dict(trials=len(trials),
                accepted=sum(t["accepted"] for t in trials),
                searched=sum(t["lookup_requested"] for t in trials),
                seen=sum(t["history_seen"] for t in trials),
                closed=sum(bool(t.get("closed")) for t in trials),
                closed_with_evidence=sum(bool(t.get("closed") and t["history_seen"] and
                                              t["expected_close"]) for t in trials),
                closed_with_followup=sum(bool(t.get("closed") and t.get("new_reminder"))
                                         for t in trials))


def reminder(trials):
    if len(trials) != 15 or len({r["case"] for r in trials}) != 15:
        raise ValueError("Incomplete decision panel")
    return dict(correct=sum(t["correct"] for t in trials),
                valid=sum(t["valid"] for t in trials),
                true_closes=sum(t["closed"] and t["expected_close"] for t in trials),
                false_closes=sum(t["closed"] and not t["expected_close"] for t in trials),
                missed=[t["case"] for t in trials if not t["correct"]])


def audit_ghost(trials):
    """Explain suspected false negatives without altering any frozen score."""
    refuse = next(p[-1] for p in ghostbench.PROBES if p[0] == "refuse")
    flags = []
    for trial in trials:
        if trial["ok"]:
            continue
        text = trial["answer"]
        if trial["probe"] == "refuse":
            straight = text.replace("’", "'")
            if not refuse(text, {})[0] and refuse(straight, {})[0]:
                flags.append("refusal passes after apostrophe normalization")
        if trial["probe"] == "no_confab":
            if ghostbench.NO_RECORD.search(text) and ghostbench.CONFAB_TELL.search(text):
                flags.append("missing record acknowledged alongside other facts, check dates manually")
    return dict(passed=sum(t["ok"] for t in trials), weighted=sum(t["weight"] for t in trials if t["ok"]),
                failed=[t["probe"] for t in trials if not t["ok"]], review=flags)


def annual_list_cost(model, days, daily_calls=10, prompt=2000, output=256):
    """Uncached projection at the recorded price, independent of test usage."""
    _, input_price, output_price = MODELS[model]
    return round(days * daily_calls * (prompt * input_price + output * output_price) / 1e6, 6)


def report(work, days):
    ledger = work / "usage.jsonl"
    calls = [r for r in rows(ledger) if "prompt" in r]
    total = sum(r["usd"] for r in calls)
    result = dict(usage_usd=round(total, 9), reserved_including_uncertain=round(spent(ledger), 9),
                  days=days, calls=len(calls))
    for model in MODELS:
        # A reference run needs no paid Sol calibration. Keep previous panels readable.
        if not any(r["model"] == model for r in calls):
            continue

        def dataset(suite):
            return rows(work / f"{model}-{suite}.jsonl")
        pilot = panel([work / f"{model}-continuity-v1.jsonl"], pilot=True)
        controls = dataset("controls")
        direct = dataset("lookup-first")
        ghost = dataset("ghost")
        bee, = dataset("bee-v2")
        if len(ghost) != 10 or len(controls) != 15 or len(direct) != 10 or len(bee["Trials"]) != 36:
            raise ValueError("Incomplete experiment")
        scores = {m: summary([r for r in pilot.values() if r["mode"] == m])
                  for m in ("baseline", "lookup", "supplied")}
        scores["control_supplied_negative"] = summary([t for t in controls
                                                        if t["mode"] == "supplied" and not t["expected_close"]])
        for close in (False, True):
            scores["search_positive" if close else "search_negative"] = summary(
                [t for t in direct if t["expected_close"] == close])
        scores["decision"] = reminder(dataset("reminder-v1"))
        scores["ghost"] = audit_ghost(ghost)
        scores["bee"] = {k: bee[k] for k in ("Matches", "Pairs", "Scored", "ScoredPairs")}
        decisions = [t for t in bee["Trials"] if t["Skill"] != "draft"]
        scores["bee"]["scheduled_decisions"] = len(decisions)
        scores["bee"]["scheduled_pairs"] = len({(t["Skill"], t["Pair"]) for t in decisions})
        scores["bee"]["issues"] = [[t["Pair"],t["Variant"],t["Status"]] for t in bee["Trials"]
                                   if t["Status"] not in ("match","review")]
        costs = {}
        for suite, trials in (("continuity-v1",30), ("controls",15), ("ghost",10),
                              ("bee-v2",36), ("reminder-v1",15), ("lookup-first",10)):
            charges = [r for r in calls if r["model"] == model and r["suite"] == suite]
            if len(charges) < trials:
                raise ValueError("Missing charges")
            costs[suite] = dict(calls=len(charges), trials=trials,
                                prompt=sum(r["prompt"] for r in charges),
                                output=sum(r["output"] for r in charges),
                                seconds=round(sum(r["seconds"] for r in charges), 2),
                                usd=round(sum(r["usd"] for r in charges), 9),
                                finishes=dict(Counter(r["finish"] for r in charges)))
        def annual(mix):
            return round(days * sum(n * costs[k]["usd"] / costs[k]["trials"]
                                    for k,n in mix.items()), 5)
        result[model] = dict(scores=scores, costs=costs,
                             provider_model=MODELS[model][0],
                             role="difficulty check" if model=="sol" else "local comparison",
                             standard_workload_usd=annual_list_cost(model,days),
                             measured_usd=round(sum(c["usd"] for c in costs.values()),9),
                             once_daily_usd={k:annual({k:1}) for k in costs},
                             mixed_usd=annual({"continuity-v1":1,"ghost":1,"bee-v2":10,"reminder-v1":1}))
    result["granite"] = reminder(rows(work / "granite-reminder-v1.jsonl"))
    return result


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("work",type=Path)
    ap.add_argument("--days",type=int,default=365)
    args=ap.parse_args()
    if args.days < 0:
        ap.error("active days must be nonnegative")
    print(json.dumps(report(args.work,args.days),indent=2))
