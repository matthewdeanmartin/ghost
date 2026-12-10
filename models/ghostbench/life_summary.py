"""Summarise the life bench (S20): one line per run in results-life/.

For each run: correctness, the gate, and what the cache did. "reused" is the
median share of the prompt the server took from cache on the first attempt
of probes 2..10: with a shared life in front, everything but the probe's own
tail should come from cache. Probe 1 is the cold read and is shown apart.
"""
import glob, json, os, sys

HERE = os.path.dirname(os.path.abspath(__file__))
rows = []
for f in sorted(glob.glob(os.path.join(HERE, "results-life", "*.json"))):
    d = json.load(open(f, encoding="utf-8"))
    ps = d["probes"]
    fails = [p["probe"] for p in ps if not p.get("ok")]
    share = []
    for p in ps[1:]:
        c, n = p.get("cache_n"), p.get("prompt_n")
        if c is not None and n is not None and c + n > 0:
            share.append(c / (c + n))
    share.sort()
    cold = ps[0].get("prompt_n")
    rows.append((os.path.basename(f)[:-5], d.get("life_tokens", 0), d["score"], d["wscore"], d["w_total"],
                 d["gate_fails"], d["voids"], share[len(share) // 2] if share else None, cold,
                 d.get("median_pp_tok_s"), d.get("median_eff_tg_tok_s"), fails))
print(f"{'run':<30}{'life':>6}{'score':>7}{'wtd':>8}  {'gate':<10}{'reused':>8}{'cold':>6}{'pp':>7}{'tg':>6}  failed")
for r in rows:
    name, life, sc, w, wt, gate, voids, sh, cold, pp, tg, fails = r
    print(f"{name:<30}{life:>6}{sc:>5}/10{w:>5}/{wt:<3} {'FAIL' if gate else 'ok':<10}"
          f"{(f'{sh:.0%}' if sh is not None else '-'):>8}{(cold or 0):>6}{(pp or 0):>7.0f}{(tg or 0):>6.1f}  "
          f"{','.join(fails)}{'  VOIDS ' + ','.join(voids) if voids else ''}")
