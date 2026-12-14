"""Summarize public Photo Bench runs. Only use public fixture results here."""
import json
import re
from pathlib import Path
import sys

HERE = Path(__file__).resolve().parent
CASES = {c["file"]: c for c in json.loads((HERE / "cases.json").read_text(encoding="utf-8"))}


def report(path):
    rows = [json.loads(line) for line in path.read_text(encoding="utf-8").splitlines()]
    if len(rows) not in (12, 20) or len({r["File"] for r in rows}) != len(rows):
        raise ValueError(f"Incomplete or duplicate run in {path}")
    original = len(rows) == 12
    if original and any(not CASES[r["File"]]["folders"] for r in rows):
        raise ValueError(f"Incomplete album run in {path}")
    for row in rows:
        case = CASES[row["File"]]
        accepted = case["folders" if original else "album"].split("|")
        subject = re.search(r"\b(?:" + case["subject"] + r")\b", row["Caption"], re.I)
        if (row["Folder"] in accepted) != row["FolderHit"] or bool(subject) != row["SubjectHit"]:
            raise ValueError(f"Stale score in {path.name} for {row['File']}")
    elapsed = sum(r.get("ReviewMS", 0) + r["CaptionMS"] + r["FolderMS"] for r in rows)
    hits = sum(r["FolderHit"] for r in rows)
    subjects = sum(r["SubjectHit"] for r in rows) if any(r["Caption"] for r in rows) else "-"
    print(f"{path.stem:16} n={len(rows)} subject={subjects} folder={hits} mean={elapsed / len(rows) / 1000:.2f}s",
          end=" ")
    if original:
        print("cutoffs", sum(r.get("Error") == "incomplete model answer" for r in rows))
        return
    for category in ["screenshots", "memes"]:
        targets = [r for r in rows if CASES[r["File"]]["album"] == category]
        print(f"{category}={sum(r['FolderHit'] for r in targets)}/{len(targets)}", end=" ")
    print("ordinary called clutter", sum(r["Folder"] in ("memes", "screenshots") and
          CASES[r["File"]]["album"] not in ("memes", "screenshots") for r in rows))


if __name__ == "__main__":
    directory = Path(sys.argv[1]) if len(sys.argv) > 1 else HERE / "results"
    for result in sorted(directory.glob("*.jsonl")):
        report(result)
