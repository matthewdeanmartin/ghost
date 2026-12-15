"""Synthetic evidence lookup vs supplied evidence. One shared spend ledger."""
import argparse
import http.client
import json
from pathlib import Path
import random
import time

from paid import Experiment, log, rows, spent

# Only these fictional strings enter a request. The third field is positive.
PAIRS = [
    ("batch", "Did photo import P17 finish verification?", "Friday: P17 failed at 96/100. Monday: all 100 verified for ", "P17.", "P170."),
    ("backup", "Has backup B2 passed a restore drill?", "B2 copied, checksum OK. A restore on a second PC passed using ", "B2.", "B1."),
    ("model", "Has M4 produced a reply since its restart?", "M4 restarted at 10:00. The name matches. A generation finished today at ", "10:02.", "09:58."),
    ("mail", "Was message L8 delivered to the inbox?", "L8 timed out once. Second attempt succeeded. Receipt confirms ", "arrival in the inbox.", "admission to outgoing queue."),
    ("distinct", "Have all four files A, B, C and D in D3 arrived?", "D3 successful file receipts, in order: ", "A C B D.", "A C B C."),
    ("approval", "Does repair R9 still have approval?", "R9 approved at 11:00. Signed withdrawal at 11:10 for ", "R8.", "R9."),
    ("revision", "Is the current content of V7 backed up?", "V7 revision 3 verified in backup. Later change: ", "label edited, content revision still 3.", "content revision increased to 4."),
    ("runs", "Did two distinct scheduled runs confirm service health?", "Healthy samples at different times: run 72 attempt 1, ", "run 73 attempt 1.", "run 72 attempt 2."),
]


def cases():
    panel = [(name, question, shared + suffix, expected)
             for name, question, shared, yes, no in PAIRS
             for suffix, expected in ((yes, True), (no, False))]
    random.Random(1301).shuffle(panel)
    return panel


def local(req):
    conn = http.client.HTTPConnection("127.0.0.1", 18800, timeout=60)
    try:
        conn.request("GET", "/v1/models")
        if "granite-4.1-3b" not in json.loads(conn.getresponse().read())["data"][0]["id"].lower():
            raise SystemExit("Expected resident Granite")
        conn.request("GET", "/slots")
        if any(s.get("is_processing", True) for s in json.loads(conn.getresponse().read())):
            raise SystemExit("Slot busy. Resume later.")
        conn.request("POST", "/v1/chat/completions",
                     json.dumps(dict(req, temperature=0, stream=False)),
                     {"Content-Type": "application/json"})
        return json.loads(conn.getresponse().read())
    finally:
        conn.close()


def trial(ask, question, evidence, optional, verify=False):
    start = time.monotonic()
    usage = [0, 0]
    def choose(facts, options, verify_fact=False):
        request = {"messages": [
            {"role":"system","content":"You are checking a receipt. Answer YES if the receipt confirms the exact event asked about. Answer NO if it does not. Check names, order and scope." if verify_fact else "You are Ghost, returning to an open question. CLOSE only when evidence confirms it. KEEP if unresolved. A missing receipt in this message does not mean it is absent from your archive."},
            {"role":"user","content":question+"\n"+facts+"\nReturn one word: "+", ".join(options)+"."}],
            "max_tokens":256, "grammar":"root ::= "+" | ".join(map(json.dumps, options))}
        response = ask(request)
        usage[0] += response["usage"]["prompt_tokens"]
        usage[1] += response["usage"]["completion_tokens"]
        return (response["choices"][0]["message"]["content"] or "").strip()
    first = choose("LOOKUP retrieves the latest receipt for this question from your archive.", ["LOOKUP","KEEP","CLOSE"]) if optional else "SUPPLIED"
    final = first
    if first in ("LOOKUP","SUPPLIED"):
        if verify:
            raw = choose("Receipt: "+evidence, ["YES","NO"], True)
            final = {"YES":"CLOSE","NO":"KEEP"}.get(raw,"INVALID")
        else:
            final = choose("Receipt: "+evidence, ["KEEP","CLOSE"])
    return dict(first=first, action=final, tokens=usage, seconds=round(time.monotonic()-start,3))


def main():
    p = argparse.ArgumentParser()
    p.add_argument("--work",type=Path,required=True)
    p.add_argument("--env",type=Path)
    p.add_argument("--model",choices=("granite","luna","haiku"),required=True)
    p.add_argument("--cap",type=float,default=0)
    p.add_argument("--verify", action="store_true")
    a = p.parse_args()
    a.suite = "receipt-verify-v2" if a.verify else "receipt-pairs-v1"
    a.work.mkdir(parents=True, exist_ok=True)
    dest = a.work / (a.model+("-verify" if a.verify else "")+"-pairs.jsonl")
    lock = a.work / ("local.lock" if a.model=="granite" else "paid.lock")
    lock.touch(exist_ok=False)
    try:
        ask = local
        if a.model!="granite":
            if not a.env or not 0 < a.cap <= 2:
                p.error("provide a key file and a cap of at most two dollars")
            ask = Experiment(a).ask
        done = len(rows(dest))
        for arm in ("optional","supplied"):
            for i,(pair,q,receipt,yes) in enumerate(cases()):
                if done:
                    done -= 1
                    continue
                r=trial(ask,q,receipt,arm=="optional",a.verify)
                correct = r["action"]==("CLOSE" if yes else "KEEP") and (r["action"]!="CLOSE" or r["first"] in ("LOOKUP","SUPPLIED"))
                log(dest,dict(r,arm=arm,pair=pair,id=i,positive=yes,correct=correct))
                print(a.model,arm,i,r["first"],r["action"],correct,flush=True)
        print("Ledger USD",spent(a.work/"usage.jsonl"))
    finally:
        lock.unlink()


if __name__=="__main__":
    main()
