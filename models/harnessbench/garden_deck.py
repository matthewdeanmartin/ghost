"""Regenerate the offline park deck from the pinned National Park Service archive."""
import csv
import hashlib
import io
import json
from pathlib import Path
import re
import sys
import zipfile

archive = Path(sys.argv[1])
if hashlib.sha256(archive.read_bytes()).hexdigest() != "19537d3229511b8471801b2a0525958b05bcd2231ed033418c63834ef114f8ec":
    raise SystemExit("Unexpected snapshot. Review the source before updating the deck.")
with zipfile.ZipFile(archive) as z:
    records = list(csv.DictReader(io.TextIOWrapper(z.open("species.csv"), encoding="utf-8")))
topics = {"Bird":"birds","Vascular Plant":"plants","Mammal":"mammals","Insect":"insects",
          "Fish":"fish","Reptile":"reptiles","Amphibian":"amphibians"}
seen = set()
buckets = {k:[] for k in topics}
for r in sorted(records,key=lambda x:hashlib.sha256(x["Species ID"].encode()).digest()):
    cat = r["Category"]
    name = r["Common Names"].split(",")[0].strip()
    if name.lower() in {"none", "unknown", "unidentified", "no common name"}:
        continue
    taxon = r["Scientific Name"]
    if cat not in topics or r["Record Status"]!="Approved" or r["Occurrence"]!="Present":
        continue
    if r["Nativeness"]!="Native" or r["Abundance"] not in ("Common","Abundant","Uncommon"):
        continue
    if r["Conservation Status"] or not re.fullmatch("[A-Za-z][A-Za-z '-]{2,34}",name):
        continue
    if not re.fullmatch("[A-Z][a-z]+ [a-z]+",taxon) or taxon in seen or name.lower() in seen:
        continue
    seen.update([taxon,name.lower()])
    buckets[cat].append(dict(id=r["Species ID"],topic=topics[cat],
        text=f'{r["Park Name"]} lists {name} ({taxon}) as native in the park inventory.'))
deck = [v[i] for i in range(100) for v in buckets.values() if i<len(v)]
assert len(deck)>=400
print(len(deck))
target = Path(__file__).resolve().parents[2] / "src/internal/garden/parks.json"
target.write_text("[\n"+",\n".join(json.dumps(c) for c in deck)+"\n]\n",encoding="utf-8",newline="")
