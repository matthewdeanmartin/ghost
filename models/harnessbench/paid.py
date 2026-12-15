"""Explicit paid synthetic bench. See PAID.md. No live Ghost data or config."""
import argparse
import http.client
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import time
from types import SimpleNamespace

MODELS = {"sol": ("openai/gpt-6.2-sol", 2, 10),
          "luna": ("openai/gpt-6-luna", .1, .5),
          "haiku": ("anthropic/claude-haiku-5.5", .1, .5)}
FORMAT = """
Return only a single compact JSON object. Required strings "note" (1–170 characters) and "diary" (1–256). Optional "to_self" (1–128 characters) and optional "done" (nonempty array of objects with integer "id" 1 and string "why" of 1–128 characters). Omit unused fields."""
RECALL = ' Alternatively, for a lookup return only {"recall":"search words"} (1–90 characters).'


def log(path, record):
    with path.open("a", encoding="utf-8") as f:
        print(json.dumps(record, ensure_ascii=False), file=f, flush=True)
        os.fsync(f.fileno())


def rows(path):
    if not path.exists():
        return []
    return [json.loads(line) for line in path.read_text(encoding="utf-8").splitlines()]


def spent(path):
    reservations = {}
    for r in rows(path):
        reservations[r["id"]] = r["usd"]
    return sum(reservations.values())


class Experiment:
    def __init__(self, args):
        self.args = args
        self.ledger = args.work / "usage.jsonl"
        self.name, self.pin, self.pout = MODELS[args.model]
        secret = re.search(r"""(?m)^\s*(?:export\s+)?OPENROUTER(?:_API)?_KEY\s*=\s*["']?(sk-or-[a-zA-Z0-9_-]+)""",
                           args.env.read_text(encoding="utf-8"))
        if not secret:
            raise SystemExit("OpenRouter credential missing")
        self.key = secret[1]

    def ask(self, req):
        messages = [dict(m) for m in req["messages"]]
        if self.args.suite == "lookup-first" and "recall ::=" in req.get("grammar", ""):
            messages[-1]["content"] += (
                '\nBefore composing the note, please search memory for the batch identifier from the reminder. '
                'Return only {"recall":"identifier"} with the actual identifier. You can reflect after the result.')
        elif self.args.suite in ("continuity-v1", "controls", "lookup-first"):
            messages[-1]["content"] += FORMAT
            if "recall ::=" in req.get("grammar", ""):
                messages[-1]["content"] += RECALL
        if self.args.suite == "bee-v2" and '"' in req.get("grammar", ""):
            messages[-1]["content"] += "\nReturn just the choice, without punctuation or explanation."
        n = req["max_tokens"]
        if not 1 <= n <= 256:
            raise ValueError("Invalid output bound")
        body = json.dumps({"model": self.name, "messages": messages, "max_tokens": n,
                           "reasoning": {"effort": "low" if self.args.model in ("sol", "luna") else "none"}, "stream": False,
                           "provider": {"allow_fallbacks": False, "data_collection": "deny",
                                        "max_price": {"prompt": self.pin, "completion": self.pout}}}).encode()
        if self.args.suite == "receipt-verify-v2":
            fields = json.loads(body)
            options = re.findall(r'"([A-Z]+)"', req["grammar"])
            if options not in (["YES","NO"],["LOOKUP","KEEP","CLOSE"]):
                raise ValueError("Unknown receipt protocol")
            fields["messages"][-1]["content"] += "\nThe harness executes your selection. Return it in the choice field."
            fields["response_format"] = {"type":"json_schema","json_schema":{"name":"decision","strict":True,
                "schema":{"type":"object","properties":{"choice":{"type":"string","enum":options}},
                          "required":["choice"],"additionalProperties":False}}}
            fields["provider"]["require_parameters"] = True
            body = json.dumps(fields).encode()
        # Over-reserve one input token per JSON byte plus envelope and cache margin.
        reserve = ((len(body)+2048)*self.pin*2 + n*self.pout*1.2)/1e6
        if spent(self.ledger)+reserve > self.args.cap:
            raise SystemExit("Spend guard reached")
        tag = dict(id=os.urandom(12).hex(), model=self.args.model, suite=self.args.suite)
        log(self.ledger, dict(tag, usd=reserve))
        start = time.monotonic()
        conn = http.client.HTTPSConnection("openrouter.ai", timeout=80)
        try:
            conn.request("POST", "/api/v1/chat/completions", body,
                         {"Content-Type":"application/json", "Authorization":"Bearer "+self.key})
            resp = conn.getresponse()
            data = json.loads(resp.read())
        finally:
            conn.close()
        if resp.status != 200 or "error" in data:
            raise SystemExit(f"OpenRouter status {resp.status}, code {data.get('error',{}).get('code')}")
        u = data["usage"]
        cost = float(u["cost"])
        if not 0 <= cost <= reserve or data["model"] != self.name:
            raise SystemExit("Unexpected model or charge")
        choice = data["choices"][0]
        log(self.ledger, dict(tag, usd=cost, prompt=u["prompt_tokens"], output=u["completion_tokens"],
                              seconds=round(time.monotonic()-start,3), finish=choice["finish_reason"]))
        content = choice["message"]["content"] or ""
        if self.args.suite == "receipt-verify-v2":
            try:
                value = json.loads(content)
                content = value["choice"] if value["choice"] in options and choice["finish_reason"] == "stop" else ""
            except (TypeError, KeyError, ValueError):
                content = ""
        return {"choices":[{"message":{"role":"assistant","content":content},
                            "finish_reason":choice["finish_reason"]}],
                "usage":{"prompt_tokens":u["prompt_tokens"],"completion_tokens":u["completion_tokens"]}}

    def run(self):
        a = self.args
        dest = a.work / f"{a.model}-{a.suite}.jsonl"
        done = len(rows(dest))
        if a.suite == "ghost":
            sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "ghostbench"))
            import ghostbench as ghost
            def ask(base, messages, max_tokens, timeout, grammar, temp):
                start = time.monotonic()
                d = self.ask(dict(messages=messages, max_tokens=max_tokens))
                return d["choices"][0]["message"]["content"], d["usage"], {}, time.monotonic()-start
            ghost.ask = ask
            for pid, _, system, user, grade in ghost.PROBES[done:]:
                r = ghost.run_probe(pid, "", system, user, grade,
                                    SimpleNamespace(retries=2,max_tokens=256,timeout=80), None)
                # The frozen runner normally records a llama.cpp decode rate and
                # temperature ladder. Neither is measured on hosted endpoints.
                for key in ("temps","eff_tg_tok_s","pp_tok_s","cache_n","prompt_n"):
                    r.pop(key,None)
                log(dest, dict(probe=pid, weight=ghost.WEIGHTS.get(pid,1), **r))
                if a.one:
                    return
            return
        if done >= {"bee-v2":1,"lookup-first":10,"reminder-v1":15,"controls":15,"continuity-v1":30}[a.suite]:
            return
        with subprocess.Popen([a.work/"pipe.exe","-synthetic-pipe","-suite",a.suite,
                               "-model",self.name,"-skip",str(done)],
                              stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True, encoding="utf-8") as p:
            try:
                for line in p.stdout:
                    d = json.loads(line)
                    if "request" in d:
                        print(json.dumps(self.ask(d["request"])), file=p.stdin, flush=True)
                    else:
                        d["adapter"] = "openrouter-text-v1"
                        if a.suite == "lookup-first":
                            d["version"] = a.suite
                        log(dest,d.get("result",d))
                        print(a.model,a.suite,d.get("mode"),d.get("accepted"),d.get("closed"),
                              d.get("history_seen"),round(spent(self.ledger),5),flush=True)
                        if a.one:
                            return
                if p.wait():
                    raise SystemExit("Synthetic runner failed")
            finally:
                if p.poll() is None:
                    p.kill()


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--env",type=Path,required=True)
    parser.add_argument("--work",type=Path,required=True)
    parser.add_argument("--model",choices=MODELS,required=True)
    parser.add_argument("--suite",choices=["continuity-v1","lookup-first","reminder-v1","controls","bee-v2","ghost"],required=True)
    parser.add_argument("--cap",type=float,required=True)
    parser.add_argument("--one",action="store_true")
    args = parser.parse_args()
    if not 0 < args.cap <= 2:
        parser.error("cap must be in (0, 2]")
    lock = args.work / "paid.lock"
    lock.touch(exist_ok=False)
    try:
        Experiment(args).run()
    finally:
        lock.unlink()
