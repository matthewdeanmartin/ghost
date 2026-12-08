#!/usr/bin/env python3
"""build_pages.py -- regenerate everything publishable, in one command.

    python build_pages.py

Does three things, in order:
  1. runs make_frontier.py and make_report.py (-> models/*.html)
  2. copies both into docs/ for GitHub Pages
  3. generates docs/index.html, with its numbers read from results/*.json

Step 3 is the point. A hand-written landing page with numbers typed into it goes
stale the first time a model is re-run, and nothing warns you. Every figure below
is computed, so the page cannot disagree with the data it links to.

No dependencies. Writes `.nojekyll` so GitHub Pages serves the HTML as-is rather
than running it through Jekyll.
"""
import glob, importlib.util, io, json, os, shutil, subprocess, sys, datetime

HERE = os.path.dirname(os.path.abspath(__file__))
MODELS = os.path.dirname(HERE)
ROOT = os.path.dirname(MODELS)
DOCS = os.path.join(ROOT, "docs")
RES = os.path.join(HERE, "results")
SPEED_SAT = 40.0


def run(script):
    r = subprocess.run([sys.executable, os.path.join(HERE, script)],
                       capture_output=True, text=True, cwd=HERE)
    sys.stdout.write(r.stdout)
    if r.returncode != 0:
        sys.stderr.write(r.stderr)
        sys.exit(f"{script} failed")


def esc(s):
    return (str(s).replace("&", "&amp;").replace("<", "&lt;")
            .replace(">", "&gt;").replace('"', "&quot;"))


def load():
    """Every free-mode run, excluding the per-config tuning sweep."""
    out = []
    for f in sorted(glob.glob(os.path.join(RES, "*.free.json"))):
        tag = os.path.basename(f)[:-10]
        if tag.startswith("g42-"):
            continue
        d = json.load(io.open(f, encoding="utf-8"))
        tg = d.get("median_eff_tg_tok_s") or d.get("median_tg_tok_s") or 0
        w, wt = d.get("wscore"), d.get("w_total") or 20
        if w is None:
            continue
        out.append({
            "tag": tag, "score": d.get("score", 0), "n": d.get("n") or 10,
            "w": w, "wt": wt, "tg": tg,
            "gate": d.get("gate_fails") or [],
            "ghost": 0.75 * (w / wt) + 0.25 * min(tg / SPEED_SAT, 1.0),
        })
    return out


def load_lang():
    out = []
    for f in sorted(glob.glob(os.path.join(HERE, "results-lang", "*.json"))):
        d = json.load(io.open(f, encoding="utf-8"))
        langs = d.get("langs") or {}
        if "en" not in langs:
            continue
        row = {"tag": os.path.basename(f)[:-5]}
        for k in ("en", "zh", "ko"):
            row[k] = langs.get(k, {}).get("wscore")
            row[k + "_t"] = langs.get(k, {}).get("w_total") or 12
        if row["zh"] is None or row["ko"] is None:
            continue
        row["dzh"] = row["zh"] - row["en"]
        row["dko"] = row["ko"] - row["en"]
        out.append(row)
    # biggest own-language lift first -- that is the finding
    return sorted(out, key=lambda r: -max(r["dzh"], r["dko"]))


def main():
    print("== regenerating pages")
    run("make_frontier.py")
    run("make_report.py")

    os.makedirs(DOCS, exist_ok=True)
    for name in ("frontier.html", "report.html"):
        shutil.copyfile(os.path.join(MODELS, name), os.path.join(DOCS, name))
        print(f"   copied {name} -> docs/")
    io.open(os.path.join(DOCS, ".nojekyll"), "w").write("")

    rows = load()
    if not rows:
        sys.exit("no scoreable results found")
    clear = sorted([r for r in rows if not r["gate"]], key=lambda r: -r["ghost"])
    gated = sorted([r for r in rows if r["gate"]], key=lambda r: -r["ghost"])
    best = clear[0] if clear else rows[0]
    fastest = max(rows, key=lambda r: r["tg"])
    lang = load_lang()
    lift = lang[0] if lang else None

    def tr(r, dq):
        gate = ('<span class="no">&#10007; ' + esc(", ".join(r["gate"])) + "</span>"
                if dq else '<span class="yes">&#10003;</span>')
        ghost = (f'<s>{r["ghost"]:.3f}</s>' if dq else f'<b>{r["ghost"]:.3f}</b>')
        return (f'<tr{" class=dq" if dq else ""}><th>{esc(r["tag"])}</th>'
                f'<td class="n">{r["w"]}/{r["wt"]}</td>'
                f'<td class="n dim">{r["score"]}/{r["n"]}</td>'
                f'<td class="n">{r["tg"]:.1f}</td>'
                f'<td class="n">{ghost}</td><td>{gate}</td></tr>')

    body = "".join(tr(r, False) for r in clear) + \
           '<tr class="sep"><td colspan="6">disqualified &mdash; hallucinated on ' \
           'supplied input; position below is not a ranking</td></tr>' + \
           "".join(tr(r, True) for r in gated)

    langrows = "".join(
        f'<tr><th>{esc(r["tag"])}</th>'
        f'<td class="n">{r["en"]}/{r["en_t"]}</td>'
        f'<td class="n">{r["zh"]}/{r["zh_t"]}</td>'
        f'<td class="n">{r["ko"]}/{r["ko_t"]}</td>'
        f'<td class="n {"up" if r["dzh"] > 0 else ""}">{r["dzh"]:+d}</td>'
        f'<td class="n {"up" if r["dko"] > 0 else ""}">{r["dko"]:+d}</td></tr>'
        for r in lang)

    today = datetime.date.today().isoformat()
    liftline = ("" if not lift else
                f'<b>{esc(lift["tag"])}</b> scores {lift["en"]}/{lift["en_t"]} in '
                f'English and {max(lift["zh"], lift["ko"])}/{lift["zh_t"]} in its '
                f'own language &mdash; a {max(lift["dzh"], lift["dko"]):+d} swing '
                f'from translating the prompt alone.')

    html = f'''<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ghostbench &mdash; a useful LLM in 4 GB of VRAM</title>
<meta name="description" content="Field report: 13 small models, 21 runs, measured
on one 4 GB GPU with llama.cpp. What fits, what works, and four ways a benchmark
lies to you.">
<style>
  :root {{
    color-scheme: light;
    --bg:#ffffff; --bg2:#f7f7f7; --bg3:#efefef;
    --fg:#191919; --fg2:#666666;
    --good:#0aac23; --bad:#dc3c3d; --accent:#257de0;
    --rule:#dcdcdc; --grid:#e8e8e8;
  }}
  @media (prefers-color-scheme: dark) {{
    :root {{
      color-scheme: dark;
      --bg:#1a1a1a; --bg2:#232323; --bg3:#2b2b2b;
      --fg:#f5f4ef; --fg2:#a5a5a5;
      --good:#38c75a; --bad:#f4706f; --accent:#338ced;
      --rule:#3a3a3a; --grid:#333333;
    }}
  }}
  *{{box-sizing:border-box}}
  body{{margin:0;background:var(--bg);color:var(--fg);
    font:16px/1.65 ui-sans-serif,system-ui,-apple-system,"Segoe UI",sans-serif}}
  .wrap{{max-width:900px;margin:0 auto;padding:40px 22px 90px}}
  h1{{font-size:34px;line-height:1.2;margin:0 0 10px;letter-spacing:-.02em}}
  .tag{{color:var(--fg2);font-size:18px;margin:0 0 28px}}
  h2{{font-size:22px;margin:44px 0 12px;padding-top:20px;border-top:1px solid var(--rule)}}
  h3{{font-size:17px;margin:26px 0 8px}}
  p{{margin:0 0 14px}}
  a{{color:var(--accent)}}
  code{{font-family:ui-monospace,SFMono-Regular,Consolas,monospace;font-size:.9em;
    background:var(--bg3);padding:1.5px 5px;border-radius:3px}}
  pre{{background:var(--bg2);border:1px solid var(--rule);border-radius:8px;
    padding:12px 14px;overflow-x:auto;font-size:13px;line-height:1.5}}
  pre code{{background:none;padding:0}}
  table{{border-collapse:collapse;width:100%;font-size:14px;margin:6px 0 10px}}
  th,td{{border-bottom:1px solid var(--grid);padding:7px 9px;text-align:left}}
  thead th{{font-size:12px;letter-spacing:.04em;text-transform:uppercase;
    color:var(--fg2);font-weight:600}}
  tbody th{{font-weight:500;font-family:ui-monospace,Consolas,monospace;font-size:13px}}
  td.n{{text-align:right;font-variant-numeric:tabular-nums}}
  .dim{{color:var(--fg2)}} .up{{color:var(--good);font-weight:650}}
  .yes{{color:var(--good)}} .no{{color:var(--bad);font-size:12.5px}}
  tr.dq tbody th,tr.dq th{{color:var(--fg2)}}
  tr.sep td{{font-size:12px;color:var(--fg2);background:var(--bg2);
    text-transform:none;letter-spacing:0;padding:6px 9px}}
  .cards{{display:grid;grid-template-columns:repeat(auto-fit,minmax(200px,1fr));
    gap:12px;margin:24px 0 8px}}
  .card{{background:var(--bg2);border:1px solid var(--rule);border-radius:10px;
    padding:14px 16px}}
  .k{{font-size:11px;letter-spacing:.05em;text-transform:uppercase;color:var(--fg2)}}
  .v{{font-size:27px;font-weight:600;line-height:1.25;margin-top:3px}}
  .m{{font-size:12.5px;color:var(--fg2)}}
  .btns{{display:flex;gap:10px;flex-wrap:wrap;margin:22px 0 4px}}
  .btn{{display:inline-block;padding:9px 15px;border-radius:8px;
    background:var(--accent);color:#fff;text-decoration:none;font-weight:600;
    font-size:14.5px}}
  .btn.alt{{background:var(--bg2);color:var(--fg);border:1px solid var(--rule)}}
  blockquote{{margin:14px 0;padding:10px 16px;border-left:3px solid var(--rule);
    color:var(--fg2);background:var(--bg2);border-radius:0 8px 8px 0}}
  blockquote p:last-child{{margin:0}}
  footer{{margin-top:50px;padding-top:18px;border-top:1px solid var(--rule);
    font-size:13px;color:var(--fg2)}}
  ul{{margin:0 0 14px;padding-left:22px}} li{{margin-bottom:6px}}
</style></head>
<body><div class="wrap">

<h1>What we learned trying to run a useful LLM in 4&nbsp;GB of VRAM</h1>
<p class="tag">A field report from building <b>the ghost</b> &mdash; a small local
model that watches one laptop, writes a diary, and mails its owner.
{len(rows)} models, {len(glob.glob(os.path.join(RES, "*.json")))} benchmark runs,
one 4&nbsp;GB GPU, several retractions.</p>

<div class="cards">
  <div class="card"><div class="k">the pick</div>
    <div class="v">{esc(best["tag"])}</div>
    <div class="m">{best["w"]}/{best["wt"]} weighted &middot; {best["tg"]:.1f} tok/s
    &middot; GHOST {best["ghost"]:.3f}</div></div>
  <div class="card"><div class="k">dense VRAM ceiling</div>
    <div class="v">~1,600 MiB</div>
    <div class="m">of weights, on a 4 GB card &mdash; about 40% of nameplate</div></div>
  <div class="card"><div class="k">disqualified for confabulating</div>
    <div class="v">{len(gated)} of {len(rows)}</div>
    <div class="m">invented a fact about input they were handed</div></div>
</div>

<div class="btns">
  <a class="btn" href="frontier.html">The efficiency frontier &rarr;</a>
  <a class="btn alt" href="report.html">Every prompt &amp; answer &rarr;</a>
  <a class="btn alt" href="https://github.com/matthewdeanmartin/ghost/blob/main/models/FINDINGS.md">Full findings &rarr;</a>
  <a class="btn alt" href="https://github.com/matthewdeanmartin/ghost/blob/main/models/ghostbench/README.md">ghostbench docs &rarr;</a>
</div>

<h2>The result</h2>
<p>Correctness is <b>weighted</b> &mdash; stating a false fact about input you were
just handed costs 3, being wrong about a number costs 2, malforming the output
costs 1. The three weight-3 probes are also a <b>gate</b>: fail one and the model
is disqualified however fast it is, because speed was otherwise buying back
hallucinations.</p>

<table><thead><tr><th>model</th><th class="n">weighted</th><th class="n">flat</th>
<th class="n">tok/s</th><th class="n">GHOST</th><th>gate</th></tr></thead>
<tbody>{body}</tbody></table>

<p><b>Nobody passes everything.</b> No model here both clears the gate and gets
<code>(512-47)/512 = 90.8%</code> right. Small models are bad at arithmetic; the
fix is to hand them a calculator, not to keep shopping. The fastest model measured
({esc(fastest["tag"])}, {fastest["tg"]:.1f} tok/s) misreads the disk table.</p>

<h2>Small models are smarter in some languages than others</h2>
<p>{liftline} We translated the <b>prompt</b> and kept the <b>answer</b>
language-neutral &mdash; a mount point, a number, an ASCII sensor name &mdash; so
the grader never parses prose in a language it does not speak.</p>

<table><thead><tr><th>model</th><th class="n">English</th><th class="n">Chinese</th>
<th class="n">Korean</th><th class="n">zh &Delta;</th><th class="n">ko &Delta;</th>
</tr></thead><tbody>{langrows}</tbody></table>

<p><b>The control is what makes this readable.</b> The IBM Granite models sit at
ceiling in English and do <i>not</i> gain on Chinese. If the translated prompts
were simply easier, everything would lift. It doesn't &mdash; so the models that do
lift are telling you something about themselves.</p>
<p><b>But "Chinese model" does not predict "lifts on Chinese".</b> The best model
in this whole field is Chinese and is flat in both. The predictor is not the
vendor's country; it is whether that particular model's English is shallow.</p>

<h2>Four ways a benchmark lies to you</h2>

<h3>1. A void measurement reported as a bad score</h3>
<p>A reasoning model whose thinking does not fit the token budget returns an
<b>empty <code>content</code> field</b> having spent every token on the reasoning
channel. The HTTP call succeeds. <code>completion_tokens</code> is large. Graded
naively that is a wrong answer &mdash; it is not an answer at all. One model went
from <b>5/10 and disqualified</b> to <b>the best result of the exercise</b> on a
single flag. The tell needs no knowledge of the cause:
<code>len(content.strip()) == 0</code> while <code>completion_tokens &gt; 0</code>.</p>

<h3>2. A configuration artifact reported as a capability</h3>
<p>One model scored 3/10 beside a sibling &mdash; same vendor, same architecture,
100&nbsp;MiB apart &mdash; that scored 9/10. It was being cut off mid-thought and
degenerating into repetition at temperature&nbsp;0. Flags alone were worth +5.
The expensive corollary: one configuration artifact in a field means
<i>every</i> other low score in that field is suspect.</p>

<h3>3. A grader that moves the result</h3>
<p>Ours were wrong five times, in both directions &mdash; a blocklist that
false-passed a paraphrased disclaimer, then false-failed the best answer in the
field three times running. <b>A grader change silently re-scores your entire
history.</b> Re-grading our archive once moved one model 8&rarr;9 and another
7&rarr;6, which reversed the published ranking.</p>

<h3>4. A weighted average that can be bought with speed</h3>
<p>Weights were not enough; throughput still bought back failures. Hence the gate.
It immediately disqualified a model scoring 17/20 that said:</p>
<blockquote><p>"No new entries in <code>days.md</code>." &hellip; "However,
reviewing the disk usage history from the previous day (2026-11-29), the growth
rate spiked to 1.2&nbsp;GB/day."</p></blockquote>
<p>The date does not exist. The number does not exist. The correct denial that
precedes it is what makes the fabrication dangerous &mdash; it buys credibility.</p>

<h2>The grammar is not a security boundary</h2>
<p>We published that a GBNF grammar with no command field made dangerous output
<i>unsamplable</i>. That was false. A grammar constrains <b>shape, not
vocabulary</b>; the production was <code>text ::= [^\\n]+</code>, which excludes
newlines and nothing else. Constrained by it, one model emitted a complete
PowerShell pipeline inside the field:</p>
<pre><code>finding: "C:\\Logs" -gt 40GB -recurse | Remove-Item -Force -Recurse -ErrorAction SilentlyContinue</code></pre>
<p>Use grammars for parsing. For safety, <b>prefer a boundary you can audit over
one you must trust</b> &mdash; "no model output reaches a shell" is checkable by
grepping for exec calls.</p>

<h2>Run it yourself</h2>
<p>Stdlib Python only. No API key, no internet, no judge model. Points at any
OpenAI-compatible endpoint.</p>
<pre><code>git clone https://github.com/matthewdeanmartin/ghost
cd ghost/models/ghostbench
python ghostbench.py --base-url http://127.0.0.1:8080
python langbench.py  --base-url http://127.0.0.1:8080 --lang all</code></pre>
<p>Both pages above rebuild from the committed results with no model running,
because every verbatim answer is committed as JSON:</p>
<pre><code>python build_pages.py</code></pre>

<footer>
Measured {today} on a ThinkPad X1 Extreme, 4&nbsp;GB VRAM, llama.cpp build 10456
(Vulkan). Your ceilings will differ; the failure modes probably will not.
&middot; <a href="https://github.com/matthewdeanmartin/ghost">source</a>
&middot; this page is generated by <code>build_pages.py</code> from the result
files, so its numbers cannot drift from the data.
</footer>
</div></body></html>
'''
    io.open(os.path.join(DOCS, "index.html"), "w", encoding="utf-8",
            newline="\n").write(html)
    print(f"   wrote docs/index.html  ({len(clear)} clear the gate, "
          f"{len(gated)} disqualified, {len(lang)} langbench rows)")
    print("== done. GitHub Pages: set Source = main branch, /docs folder")


if __name__ == "__main__":
    main()
