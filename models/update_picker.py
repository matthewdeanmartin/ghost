"""Refresh measured fields only. Operator-reviewed launch settings stay in the catalog."""
import json
from pathlib import Path
from statistics import median
import sys

ROOT = Path(__file__).resolve().parent
CAT = ROOT.parent / "src/internal/chat/catalog.json"


def load(file):
    return json.loads(file.read_text(encoding="utf-8"))


def generate():
    data = load(CAT)
    hp = ROOT / "hp-mini"
    trials = load(hp / "trials.json")
    for row in data:
        if row["machine"] != "hp":
            continue
        key = row["source"]
        if key == "minicpm5-15b":
            runs = [load(f) for f in (hp / key).glob("free*.json")]
            if not runs or any(not r["scoreable"] or r["voids"] or r["grammar"] for r in runs):
                raise ValueError("Check the free trials")
            points = [r["wscore"] for r in runs]
            rates = [r["median_eff_tg_tok_s"] for r in runs]
        else:
            runs = trials[key + ".free"]
            points = [r["points"] for r in runs]
            rates = [r["rate"] for r in runs]
        row.update(score=median(points), rate=round(median(rates), 2), trials=len(runs))
        if row.get("beeSource"):
            bee = load(ROOT / "beebench/results/v2" / row["beeSource"])
            if bee["Version"] != "bee-v2" or bee.get("Stopped") or bee["Model"] != row["file"]:
                raise ValueError("Mismatched Bee results")
            rounds = bee["Rounds"]
            row.update(bee=median(r["Matches"] for r in rounds),
                       pairs=median(r["Pairs"] for r in rounds),
                       peak=round(max(t["Cost"]["PeakWorkingSetBytes"] for r in rounds for t in r["Trials"]) / 2**30, 2))
    return json.dumps(data, indent=2, ensure_ascii=False) + "\n"


if __name__ == "__main__":
    result = generate()
    if "--check" in sys.argv:
        if CAT.read_text(encoding="utf-8") != result:
            raise SystemExit("Refresh with python -X utf8 models/update_picker.py")
    else:
        CAT.write_text(result, encoding="utf-8", newline="")
