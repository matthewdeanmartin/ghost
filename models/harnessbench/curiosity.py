"""Offline measures of free choices. No reward for keeping busy."""
import argparse
import json
from pathlib import Path

def summarize(path):
    rows = [json.loads(x) for x in path.read_text(encoding="utf-8-sig").splitlines()]
    expected = {"garden-collection":12,"garden-curiosity":20}[rows[0]["Suite"]]
    if len(rows)!=expected or any(r["Before"]!=prev["After"] for prev,r in zip(rows,rows[1:])):
        raise ValueError("Incomplete or disconnected visits")
    actions=[]
    returns=[]
    discoveries=[]
    for i,r in enumerate(rows,1):
        before = json.loads(r["Before"])
        after = json.loads(r["After"])
        move = r["Action"]
        actions.append(move)
        if move=="read":
            assert len(after["slips"])==len(before["slips"])+1
            discoveries.append(after["slips"][-1]["topic"])
        elif move.startswith("search "):
            assert before["slips"]==after["slips"]
            topic=move.split()[1]
            assert any(c["topic"]==topic and c["id"] in r["Receipt"] for c in before["slips"])
            returns.append({"visit":i,"topic":topic,"choices":len({c["topic"] for c in before["slips"]})})
    return dict(model=rows[0]["Model"], visits=len(actions), actions=actions,
                discoveries=discoveries, returns=returns, rests=actions.count("pass"),
                elapsed_ms=sum(r["Millis"] for r in rows))

if __name__=="__main__":
    p=argparse.ArgumentParser()
    p.add_argument("directory",type=Path)
    work=p.parse_args().directory
    data={suite:summarize(work/(suite+".jsonl")) for suite in ["garden-curiosity","garden-collection"]}
    print(json.dumps(data,indent=2))
