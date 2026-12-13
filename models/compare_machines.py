"""Join the frozen Lenovo/SER trials and optional HP results without inference.

Run from the repository root with python -X utf8 -B models/compare_machines.py
and optionally a directory of private HP runs as described in THREE-WAY.md.
Only aggregate measurements and probe names are printed.
"""
import argparse
import json
import statistics
from pathlib import Path

from ser import import_frontier as ser

SCREEN = ("granite-4.1-3b.grammar", "granite-4.1-3b.free", "minicpm5-2b.free")


def archive():
    text = ser.PAGE.read_text(encoding="utf-8")
    rows = json.loads(text.split("/* DATA START */")[1].split("/* DATA END */")[0])
    tags = {name: tag for tag, name in ser.MODELS.items()}
    result = {}
    for row in rows:
        key = tags[row["name"]] + "." + row["mode"]
        old = ser.read(ser.OLD / (key + ".json"), row["mode"] == "grammar")
        if key in result or row["old"] != old or len(row["runs"]) != 3:
            raise ValueError(f"Duplicate or mismatched baseline for {key}")
        result[key] = row
    if len(result) != 17:
        raise ValueError("Expected the frozen 17-row SER comparison")
    return result


def describe(runs):
    if not runs:
        return "pending"
    if any(r["points"] is None for r in runs):
        return "void · inspect"
    scores = [r["points"] for r in runs]
    points = str(min(scores)) if min(scores) == max(scores) else f"{min(scores)}–{max(scores)}"
    rate = f"{statistics.median(r['rate'] for r in runs):.1f}" if len(runs) in (1, 3) else "pending"
    return f"{points} · {rate} (n={len(runs)})"


def compare(root=None):
    rows = archive()
    saved = {}
    if root is None:
        path = Path(__file__).parent / "hp-mini" / "trials.json"
        saved = json.loads(path.read_text(encoding="utf-8"))
        if set(saved) != set(SCREEN) or [len(saved[k]) for k in SCREEN] != [3, 1, 1]:
            raise ValueError("Incomplete published HP screen")
    print("| Ghost Bench | Lenovo | Ser Horse | HP Mini | Probes that differ or need review |")
    print("| --- | --- | --- | --- | --- |")
    for key in SCREEN:
        row = rows[key]
        hp = saved.get(key, [])
        if root is not None:
            for i in range(1, 4):
                path = root / f"{key}.{i}.json"
                if path.exists():
                    if i != len(hp) + 1:
                        raise ValueError(f"Missing earlier trial for {key}")
                    hp.append(ser.read(path, row["mode"] == "grammar"))
        old, runs = [row["old"]], row["runs"]
        marks = [r["marks"] for r in old + runs + hp]
        if any(len(m) != len(ser.PROBES) for m in marks):
            raise ValueError(f"Wrong probe count for {key}")
        review = [probe for probe, outcomes in zip(ser.PROBES, zip(*marks))
                  if set(outcomes) != {"+"}]
        print(f"| {key} | {describe(old)} | {describe(runs)} | {describe(hp)} | "
              f"{', '.join(review) or 'none'} |")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("hp", type=Path, nargs="?")
    args = parser.parse_args()
    if args.hp is not None and not args.hp.is_dir():
        parser.error("Expected a directory of HP results")
    compare(args.hp)
