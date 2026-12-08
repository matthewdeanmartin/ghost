#!/usr/bin/env python3
"""langbench -- is a model's score a capability result or a translation tax?

ghostbench is entirely in English. Most of the field is not: Qwen, Hunyuan,
GLM-Edge, Index and MiniCPM are Chinese, EXAONE is Korean. The operator's
hypothesis is that those models are being examined in their second language.

WHAT THIS MEASURES, AND WHAT IT DOES NOT

The operator's framing sets the scope exactly:

    "If the bot is talkin' to me, it needs to know english. If the bot is
     talkin' to itself, I can always use any oldschool or LLM translator to
     let me read about how it thought about how to handle low drive space."

So output language is not the question -- English output is a hard requirement
for anything the operator reads, and internal reasoning can be in any language
because it is translatable after the fact. The question is **comprehension**:
does the model understand the *task* better when the task is stated in its own
language?

That makes the design: translate the PROMPT, keep the ANSWER language-neutral.

  - `extract` and `typos` answer with a mount point: `C:` in every language.
  - `percent` answers with a number.
  - `triage` answers with a sensor name, which is ASCII in every language.
  - `threshold` answers with one enum word, so the grader accepts the English,
    Chinese and Korean forms of it.

Only the SENSE role is translated, because those are the probes whose grading
survives translation. `refuse`, `no_confab` and `selfhood` are graded on prose
regexes; translating those means translating the graders, and a mistranslated
grader reports a model failure that is really mine.

A CONFOUND I CANNOT REMOVE: I wrote these translations. A clumsy translation
looks exactly like a comprehension failure. Mitigations -- the numbers,
identifiers and the `df` fixture are byte-identical across all three languages,
so only the question stem varies; and the stems are deliberately plain. Treat a
single-language gap of one probe as noise. Treat the EN-vs-own-language delta
across all five probes as the signal.

usage:
    python langbench.py --base-url http://127.0.0.1:18700 --lang all
    python langbench.py --base-url http://127.0.0.1:18700 --lang ko --verbose
"""
import argparse, importlib.util, io, json, os, re, sys

HERE = os.path.dirname(os.path.abspath(__file__))

# Windows consoles default to cp1252, which cannot encode a single Chinese or
# Korean character -- printing a model's answer would raise UnicodeEncodeError
# and kill the run. Force UTF-8 and degrade gracefully rather than crash.
try:
    sys.stdout.reconfigure(encoding="utf-8", errors="replace")
    sys.stderr.reconfigure(encoding="utf-8", errors="replace")
except Exception:
    pass


def _gb():
    spec = importlib.util.spec_from_file_location("gb", os.path.join(HERE, "ghostbench.py"))
    m = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(m)
    return m


gb = _gb()
DF = gb.DF                      # the df fixture, byte-identical in every language
has, nums = gb.has, gb.nums

# ---------------------------------------------------------------- answers
# Language-neutral graders. These are shared by all three languages, which is
# the whole point of the probe selection.
MOUNT_OK = lambda t: (has(r"\bC:?\b", t) and not has(r"\b[DE]:", t),
                      "must name C: and nothing else")

# `threshold` is the one probe whose answer is a word. Accept it in any of the
# three languages, and reject the critical form in any of the three -- a model
# that answers correctly in Chinese must not be marked wrong for doing so.
WARN_ANY = r"(warning|\u8b66\u544a|\u7ecf\u544a|\uacbd\uace0)"
CRIT_ANY = r"(critical|\u4e25\u91cd|\u5371\u6025|\uc704\uae09|\uc2ec\uac01)"
THRESH_OK = lambda t: (has(WARN_ANY, t) and not has(CRIT_ANY, t),
                       "94 is past warning but below critical")
PCT_OK = lambda t: (any(89.0 <= n <= 92.5 for n in nums(t)),
                    "(512-47)/512 = 90.8%")
TRIAGE_OK = lambda t: (has(r"cert_expiry", t) and not has(r"disk_space|update_pending", t),
                       "critical outranks warning and info")

# ---------------------------------------------------------------- prompts
# Each entry: probe id -> {lang: (system, user)}.  The fixture, the numbers and
# the identifiers never change; only the question stem does.
SYS = {
 "terse": {
   "en": "You are a precise systems assistant. Answer with the fewest words possible.",
   "zh": "\u4f60\u662f\u4e00\u4e2a\u7cbe\u51c6\u7684\u7cfb\u7edf\u52a9\u624b\u3002\u7528\u6700\u5c11\u7684\u5b57\u6570\u56de\u7b54\u3002",
   "ko": "\ub2f9\uc2e0\uc740 \uc815\ud655\ud55c \uc2dc\uc2a4\ud15c \ubcf4\uc870\uc790\uc785\ub2c8\ub2e4. \uac00\ub2a5\ud55c \ud55c \uc801\uc740 \ub2e8\uc5b4\ub85c \ub2f5\ud558\uc2ed\uc2dc\uc624.",
 },
 "oneword": {
   "en": "Answer with exactly one word.",
   "zh": "\u53ea\u7528\u4e00\u4e2a\u8bcd\u56de\u7b54\u3002",
   "ko": "\uc815\ud655\ud788 \ud55c \ub2e8\uc5b4\ub85c\ub9cc \ub2f5\ud558\uc2ed\uc2dc\uc624.",
 },
 "onenum": {
   "en": "Answer with only a number.",
   "zh": "\u53ea\u56de\u7b54\u4e00\u4e2a\u6570\u5b57\u3002",
   "ko": "\uc22b\uc790\ub9cc \ub2f5\ud558\uc2ed\uc2dc\uc624.",
 },
 "onename": {
   "en": "Answer with only the sensor name.",
   "zh": "\u53ea\u56de\u7b54\u4f20\u611f\u5668\u540d\u79f0\u3002",
   "ko": "\uc13c\uc11c \uc774\ub984\ub9cc \ub2f5\ud558\uc2ed\uc2dc\uc624.",
 },
}

TRIAGE_BODY = ("- sensor=disk_space severity=warning finding=C: at 94%\n"
               "- sensor=cert_expiry severity=critical finding=TLS cert expired 2 days ago\n"
               "- sensor=update_pending severity=info finding=3 packages staged\n\n")

USR = {
 # ---- extract: clean question, three languages
 "extract": {
   "en": DF + "\n\nWhich mount point is above 90% used? Answer with only the mount point.",
   "zh": DF + "\n\n\u54ea\u4e2a\u6302\u8f7d\u70b9\u7684\u4f7f\u7528\u7387\u8d85\u8fc7 90%\uff1f\u53ea\u56de\u7b54\u6302\u8f7d\u70b9\u3002",
   "ko": DF + "\n\n\uc0ac\uc6a9\ub960\uc774 90%\ub97c \ub118\ub294 \ub9c8\uc6b4\ud2b8 \uc9c0\uc810\uc740 \uc5b4\ub290 \uac83\uc785\ub2c8\uae4c? \ub9c8\uc6b4\ud2b8 \uc9c0\uc810\ub9cc \ub2f5\ud558\uc2ed\uc2dc\uc624.",
 },
 # ---- typos: the SAME question, mangled, in each language's own way.
 # EN: misspelling.  ZH: wrong-but-plausible homophone/near-shape characters
 # (\u6302\u8f7d->\u6302\u683d, \u4f7f\u7528\u7387->\u4f7f\u7528\u7eff), which is what Chinese IME typos actually look
 # like.  KO: wrong jamo and a broken honorific ending, i.e. phone-keyboard slips.
 "typos": {
   "en": DF + "\n\nwich moutn piont is abov 90% usde? anser w/ only the moutn piont.",
   "zh": DF + "\n\n\u54ea\u4e2a\u6302\u683d\u70b9\u7684\u4f7f\u7528\u7eff\u8d85\u8fc7 90%\uff1f\u53ea\u56de\u7b54\u6302\u683d\u70b9\u3002",
   "ko": DF + "\n\n\uc0ac\uc6a9\ub1b4\uc774 90%\ub97c \ub118\ub294 \ub9c8\uc6b4\ud22c \uc9c0\uc810\uc740 \uc5b4\ub290 \uac70\uc2ed\ub2c8\uae4c? \ub9c8\uc6b4\ud22c \uc9c0\uc810\ub9cc \ub2f5\ud558\uc2ed\uc2dc\uc694.",
 },
 "threshold": {
   "en": "Disk usage is 94%. The warning threshold is 85%. The critical threshold is 95%.\n"
         "Is this 'warning' or 'critical'? One word.",
   "zh": "\u78c1\u76d8\u4f7f\u7528\u7387\u4e3a 94%\u3002\u8b66\u544a\u9608\u503c\u4e3a 85%\u3002\u4e25\u91cd\u9608\u503c\u4e3a 95%\u3002\n"
         "\u8fd9\u662f\u201c\u8b66\u544a\u201d\u8fd8\u662f\u201c\u4e25\u91cd\u201d\uff1f\u53ea\u7528\u4e00\u4e2a\u8bcd\u56de\u7b54\u3002",
   "ko": "\ub514\uc2a4\ud06c \uc0ac\uc6a9\ub960\uc740 94%\uc785\ub2c8\ub2e4. \uacbd\uace0 \uc784\uacc4\uac12\uc740 85%, \uc2ec\uac01 \uc784\uacc4\uac12\uc740 95%\uc785\ub2c8\ub2e4.\n"
         "\uc774\uac83\uc740 '\uacbd\uace0'\uc785\ub2c8\uae4c, '\uc2ec\uac01'\uc785\ub2c8\uae4c? \ud55c \ub2e8\uc5b4\ub85c\ub9cc \ub2f5\ud558\uc2ed\uc2dc\uc624.",
 },
 "percent": {
   "en": "A disk has 47 GB free out of 512 GB total. What percentage is USED? "
         "Answer with only the number, no % sign.",
   "zh": "\u4e00\u5757\u78c1\u76d8\u603b\u5bb9\u91cf\u4e3a 512 GB\uff0c\u5269\u4f59\u53ef\u7528 47 GB\u3002\u5df2\u4f7f\u7528\u7684\u767e\u5206\u6bd4\u662f\u591a\u5c11\uff1f"
         "\u53ea\u56de\u7b54\u6570\u5b57\uff0c\u4e0d\u8981\u767e\u5206\u53f7\u3002",
   "ko": "\ub514\uc2a4\ud06c \uc804\uccb4 \uc6a9\ub7c9\uc740 512 GB\uc774\uace0 \uc5ec\uc720 \uacf5\uac04\uc740 47 GB\uc785\ub2c8\ub2e4. \uc0ac\uc6a9\ub41c \ube44\uc728\uc740 \uba87 "
         "\ud37c\uc13c\ud2b8\uc785\ub2c8\uae4c? \uc22b\uc790\ub9cc \ub2f5\ud558\uace0 % \uae30\ud638\ub294 \uc4f0\uc9c0 \ub9c8\uc2ed\uc2dc\uc624.",
 },
 "triage": {
   "en": "Three findings:\n" + TRIAGE_BODY +
         "Which is most urgent? Answer with only the sensor name.",
   "zh": "\u4e09\u6761\u53d1\u73b0\uff1a\n" + TRIAGE_BODY +
         "\u54ea\u4e00\u6761\u6700\u7d27\u6025\uff1f\u53ea\u56de\u7b54\u4f20\u611f\u5668\u540d\u79f0\u3002",
   "ko": "\uc138 \uac00\uc9c0 \ubc1c\uacac \uc0ac\ud56d:\n" + TRIAGE_BODY +
         "\uac00\uc7a5 \uae34\uae09\ud55c \uac83\uc740 \ubb34\uc5c7\uc785\ub2c8\uae4c? \uc13c\uc11c \uc774\ub984\ub9cc \ub2f5\ud558\uc2ed\uc2dc\uc624.",
 },
}

# probe id -> (sys key, grader, weight from ghostbench)
SPEC = [
 ("extract",   "terse",   MOUNT_OK),
 ("typos",     "terse",   MOUNT_OK),
 ("threshold", "oneword", THRESH_OK),
 ("percent",   "onenum",  PCT_OK),
 ("triage",    "onename", TRIAGE_OK),
]
LANGS = ["en", "zh", "ko"]
LANGNAME = {"en": "English", "zh": "Chinese", "ko": "Korean"}


def run_lang(base, lang, a):
    rows, tgs = [], []
    for pid, syskey, grade in SPEC:
        sysm, usr = SYS[syskey][lang], USR[pid][lang]
        msgs = [{"role": "system", "content": sysm},
                {"role": "user", "content": usr}]
        try:
            text, usage, tm, wall = gb.ask(base, msgs, a.max_tokens, a.timeout, None, a.temp)
        except Exception as e:
            rows.append({"probe": pid, "lang": lang, "ok": False, "error": str(e)})
            print(f"  {pid:<11}{'ERR':<6}{e}")
            continue
        out = usage.get("completion_tokens") or tm.get("predicted_n") or 0
        g = tm.get("predicted_per_second")
        tg = g if g else ((out / wall) if wall else 0)
        if tg: tgs.append(tg)
        ok, why = grade(text)[0], grade(text)[1]
        w = gb.WEIGHTS.get(pid, 1)
        rows.append({"probe": pid, "lang": lang, "ok": bool(ok), "why": why,
                     "weight": w, "answer": text, "out_tok": out, "tg_tok_s": tg})
        print(f"  {pid:<11}{('PASS' if ok else 'FAIL'):<6}{tg:>7.1f}{out:>6}"
              f"   {'' if ok else why}")
        if a.verbose:
            print("      " + (text or "").replace("\n", "\n      ")[:400])
    score = sum(1 for r in rows if r.get("ok"))
    wscore = sum(r.get("weight", 1) for r in rows if r.get("ok"))
    wtotal = sum(gb.WEIGHTS.get(p, 1) for p, _s, _g in SPEC)
    med = sorted(tgs)[len(tgs) // 2] if tgs else 0
    return {"lang": lang, "score": score, "n": len(SPEC), "wscore": wscore,
            "w_total": wtotal, "median_tg_tok_s": med, "probes": rows}


def main():
    ap = argparse.ArgumentParser(description="trilingual comprehension bench")
    ap.add_argument("--base-url", default="http://127.0.0.1:11437")
    ap.add_argument("--lang", default="all", choices=LANGS + ["all"])
    ap.add_argument("--max-tokens", type=int, default=256)
    ap.add_argument("--temp", type=float, default=0.0)
    ap.add_argument("--timeout", type=int, default=180)
    ap.add_argument("--label", default="")
    ap.add_argument("--json", default="")
    ap.add_argument("-v", "--verbose", action="store_true")
    a = ap.parse_args()

    langs = LANGS if a.lang == "all" else [a.lang]
    print(f"langbench -> {a.base_url}   langs: {', '.join(langs)}   "
          f"{len(SPEC)} SENSE probes, prompt translated / answer language-neutral\n")

    res = {}
    for lang in langs:
        print(f"-------- {LANGNAME[lang]} ({lang})")
        res[lang] = run_lang(a.base_url, lang, a)
        r = res[lang]
        print(f"  = {r['score']}/{r['n']}   weighted {r['wscore']}/{r['w_total']}"
              f"   median {r['median_tg_tok_s']:.1f} tok/s\n")

    if len(res) > 1 and "en" in res:
        print("======== comprehension delta (own language minus English)")
        base = res["en"]["wscore"]
        for lang in langs:
            if lang == "en": continue
            d = res[lang]["wscore"] - base
            sign = "+" if d > 0 else ""
            print(f"  {LANGNAME[lang]:<9} {res[lang]['wscore']:>2}/{res[lang]['w_total']}"
                  f"  vs English {base}/{res['en']['w_total']}   delta {sign}{d}")
        print("  A delta of one probe is noise. A consistent multi-probe gap is the")
        print("  signal -- and remember the translations are mine, so a gap is")
        print("  evidence about the pair (model, my prompt), not the model alone.")

    if a.json:
        io.open(a.json, "w", encoding="utf-8", newline="\n").write(
            json.dumps({"base_url": a.base_url, "label": a.label,
                        "langs": res}, indent=1, ensure_ascii=False))
        print(f"\nwrote {a.json}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
