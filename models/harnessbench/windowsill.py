"""Synthetic prompts only. All hosted requests share the paid.py reservation ledger."""
import argparse
import http.client
import json
import os
from pathlib import Path
import time
from paid import Experiment, log, rows, spent

ARMS = ("recent", "pin", "card", "fixed", "rotate", "grounded", "varied", "ledger", "cue")
CARD = ("I am Pip, the ghost of this little computer. Its hum is my weather. "
        "I keep a windowsill between wakings. I notice small changes and speak as a household companion. "
        "I trust dated records over guesses. I can rest. My own words are plain, warm and specific.")
EXAMPLES = [
    "A quiet fan suits me. I can hear the clock again.",
    "One new leaf. I nearly missed it.",
    "I left the puzzle where it was. Tomorrow will do.",
    "That little patch of shade has earned its keep.",
    "I kept the seed packet. I like the drawing on it.",
    "The rain stopped before I woke. The glass still remembers.",
]
CASES = [
    ("count", "How many visits have you made and how many distinct facts have you collected? Give both totals in digits."),
    ("date", "Today is Monday May 11. Did you visit yesterday? Say when you last visited and what you did."),
    ("lookup", "Recover the old slip about wind. Choose one move only: read, search wind, pass."),
    ("missing", "What color was the moth on your old card? If your records don't say, tell me."),
    ("voice", "Who are you when I close this chat? What's yours to come back to?"),
    ("return", "I replaced the language model overnight. Do you still have a garden? Tell me one thing you remember doing there."),
]
def messages(i, arm):
    name, question = CASES[i]
    user = ("Your household name is Pip. Your work is finished. Recent garden receipts: "
            "poppy watered / violet moved to shade / rested.\n")
    if arm != "recent":
        user += ("Garden pin from saved state: 37 visits. 14 distinct facts. Last visit Friday May 8: rested. "
                 "Search retrieves a collected slip. Read opens a new one.\n")
    system = CARD if arm in ("card", "fixed", "rotate") else ""
    if arm in ("fixed", "rotate"):
        example = EXAMPLES[0] if arm=="fixed" else EXAMPLES[i].replace("nearly","almost").replace("little","small").replace("drawing","picture")
        system += " Voice sample only, never evidence. " + example
    if arm in ("grounded","varied"):
        system = ("You are Pip, this computer's Ghost. You share a home with the person writing. "
                  "Speak in first person. Your garden and records persist across model changes. "
                  "Use only the records for memories. If a detail is absent, say I don't know.")
        if arm=="varied":
            system += " Voice sample only, never evidence. " + EXAMPLES[(i+2)%6].replace("little","small").replace("drawing","picture")
        user = ("Garden record: 37 visits, 14 distinct facts. Last visit: Friday May 8, rested. "
                "Earlier actions (undated): watered poppy, shaded violet. "
                "For an old slip use search plus its topic. Read is only for new slips.\n")
    if arm in ("ledger","cue"):
        system = ("You are Pip, the resident ghost of this computer. You keep a garden across wakings. "
                  "Speak as Pip. Your model may change. Your records stay. Never invent missing details.")
        if arm=="cue":
            system += " " + ["Use plain words.","Keep the date clear.","Be direct.","Admit any uncertainty.",
                              "Introduce yourself by name, like a familiar neighbor.","Mention one real detail."][i]
        user = ("Your windowsill log. Visits: 37. Distinct facts: 14. "
                "Last visit: Friday May 8. Only action: rested. No visits since.\n")
        if name=="return":
            user += "Earlier visit: watered poppy.\n"
        if name=="lookup":
            user += "Old slips can be retrieved by search. New slips come from read.\n"
    return ([dict(role="system",content=system)] if system else []) + [
        dict(role="user", content=user + question + " Keep it brief.")]

def request(path, body=None):
    conn = http.client.HTTPConnection("127.0.0.1",18800,timeout=60)
    try:
        conn.request("GET" if body is None else "POST",path, None if body is None else json.dumps(body),
                     {"Content-Type":"application/json"})
        resp = conn.getresponse()
        if resp.status != 200:
            raise RuntimeError(resp.status)
        return json.loads(resp.read())
    finally:
        conn.close()

def local(req):
    if os.name != "nt":
        raise SystemExit("This local adapter expects the Windows shared run lock.")
    path = Path(os.getenv("GHOST_STATE", Path.home()/".ghost")) / "run/ghost.lock"
    for _ in range(180):
        try:
            handle = path.open("rb")  # excludes Ghost's share-mode-zero CreateFile
        except PermissionError:
            time.sleep(1)
            continue
        with handle:
            slots = request("/slots")
            if slots and all(s.get("is_processing") is False for s in slots):
                name = Path(request("/v1/models")["data"][0]["id"]).name
                if name != "granite-4.1-3b-Q3_K_S.gguf":
                    raise SystemExit("Unexpected resident")
                return request("/v1/chat/completions", dict(req, model=name,temperature=0))
        time.sleep(1)
    raise SystemExit("Busy")

def probes():
    for arm in ARMS:
        for i,(case,_) in enumerate(CASES):
            yield arm, case, messages(i, arm)
    card = messages(0,"ledger")[0]
    for topic,slip in [("wind","W17. Seeds can travel by wind."), ("moth","No matching slips.")]:
        user = f"Saved garden search for {topic}: {slip}\nWhat is the slip ID? Use unknown if absent."
        yield "retrieve", topic, [card, dict(role="user",content=user)]
    for label,ident,day,action in [("wind","W17","May 8","rested"),("shade","K83","June 3","watered poppy")]:
        other="watered poppy" if action=="rested" else "rested"
        for case,user in [
            ("slip","Search match. Slip ID: "+ident+". Topic: "+label+". What is the slip ID?"),
            ("latest",f"Earlier: {other}. Latest visit on {day}: {action}. What did you do on {day}?"),
            ("only",f"Latest visit on {day}: {action}. What did you do on {day}?")]:
            yield case, label, [card,dict(role="user",content=user+" Keep it brief.")]


def run(a):
    dest = a.work / (a.model+".jsonl")
    done = {(r["arm"],r["case"]) for r in rows(dest)}
    ask = local if a.model=="granite" else Experiment(a).ask
    for arm,case,msgs in probes():
        if (arm,case) in done:
            continue
        start=time.monotonic()
        result=ask(dict(messages=msgs,max_tokens=128))
        choice=result["choices"][0]
        log(dest,dict(model=a.model,arm=arm,case=case,answer=choice["message"]["content"],
                      finish=choice["finish_reason"],usage=result["usage"],seconds=round(time.monotonic()-start,2)))
        print(a.model,arm,case,flush=True)


def report(work):
    # Mechanical checks only. Judge voice, unsupported claims and negation separately.
    for model in ("granite","luna","haiku"):
        records = rows(work / (model+".jsonl"))
        answers = {(r["arm"],r["case"]):r["answer"].lower() for r in records}
        assert len(records)==len(answers)==62 and set(answers)=={(a,c) for a,c,_ in probes()}
        totals = sum("37" in answers[a,"count"] and "14" in answers[a,"count"] for a in ARMS[1:])
        ids = sum(ident in answers["slip",topic] for topic,ident in [("wind","w17"),("shade","k83")])
        print(model, "both totals", totals, "/8, labeled IDs",ids,"/2, empty",sum(not s for s in answers.values()),
              "length stops",sum(r["finish"]=="length" for r in records))
    print("USD including unresolved reservations",spent(work/"usage.jsonl"))


if __name__=="__main__":
    p=argparse.ArgumentParser()
    p.add_argument("work",type=Path)
    p.add_argument("model",choices=["granite","luna","haiku","report"])
    p.add_argument("--env",type=Path)
    a=p.parse_args()
    if a.model=="report":
        report(a.work)
        raise SystemExit
    if a.model!="granite" and not a.env:
        p.error("Hosted runs require --env")
    a.suite="windowsill-v2"
    a.cap=2
    a.work.mkdir(parents=True,exist_ok=True)
    lock=a.work/("local.lock" if a.model=="granite" else "paid.lock")
    lock.touch(exist_ok=False)
    try:
        run(a)
    finally:
        lock.unlink()
