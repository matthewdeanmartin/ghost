"""Recompute outcomes and attach independent transcript judgments. Offline."""
import hashlib
import json
from pathlib import Path
import sys

base = Path(__file__).resolve().parent
folder = Path(sys.argv[1]) if len(sys.argv) > 1 else base
grades = json.loads((base / "garden-grades.json").read_text(encoding="utf-8"))
for suite, n in [("play", 8), ("guided", 8), ("v1", 36), ("reverse", 12), ("check", 8)]:
    data = (folder / f"garden-{suite}.jsonl").read_text(encoding="utf-8-sig")
    rows = [json.loads(line) for line in data.splitlines()]
    assert len(rows) == n and len({(r["Arm"], r["Case"]) for r in rows}) == n
    reviewed = hashlib.sha256(data.encode()).hexdigest() == grades[suite]["sha256"]
    points = grades[suite]["scores"] if reviewed else [None] * n
    assert len(points) == n
    print(suite, rows[0]["Model"], round(sum(r["Millis"] for r in rows)/1000, 1), "seconds")
    if reviewed and suite in ("play", "guided") and "--export" in sys.argv[2:]:
        frames = []
        for r, score in zip(rows, points):
            state = json.loads(r["After"])
            pots = [dict(name=name, stage=state["Growth"][i], water=state["Moisture"][i],
                         sun=state["Light"][i]) for i,name in enumerate(["poppy","violet","daisy"])]
            frames.append(dict(pots=pots, day=r["Case"], action=r["Action"], receipt=r["Receipt"],
                               why=r["Raw"].partition(" | ")[2], score=score))
        target = base.parents[1] / "ui/src/app/pages" / f"garden-{suite}.json"
        target.write_text(json.dumps(frames, indent=2)+"\n", encoding="utf-8", newline="")
    for arm in dict.fromkeys(r["Arm"] for r in rows):
        group = [r for r in rows if r["Arm"] == arm]
        scores = [p for r, p in zip(rows, points) if r["Arm"] == arm]
        print(arm, "changed", sum(r["Changed"] for r in group),
              "plans", sum(r["Action"] == "plan" for r in group),
              "passes", sum(r["Action"] == "pass" for r in group),
              "review", scores if reviewed else "needs grading")
        if suite == "check":
            print("stages", [p["stage"] for p in json.loads(group[-1]["After"])["pots"]])
        elif n == 8:
            print("stages", json.loads(group[-1]["After"])["Growth"])
        else:
            hits = [r["Receipt"] == "Goal met." for r in group]
            print("hits", sum(hits), "pairs", sum(a and b for a,b in zip(hits[::2],hits[1::2])))
