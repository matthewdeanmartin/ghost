#!/usr/bin/env python3
"""Build the efficiency-frontier page from results/*.json.

Form choice: the question is "which models are not dominated on correctness AND
speed", which is a two-measure identity question -> scatter with an explicit
Pareto staircase. Deliberately NOT a dual-axis chart: correctness and tok/s on
one plot with two y-scales would invent a relationship that is not in the data
(dataviz anti-patterns). Here both measures get a real axis of their own.

Palette: dataviz reference instance, slots 1-2 (blue=free, orange=grammar),
validated with scripts/validate_palette.js in BOTH modes before use. Orange
sits at 2.88:1 on the light surface, so the relief rule applies: every point
carries a direct label and a full table view ships below the plot.
"""
import glob, io, json, os, sys, datetime

RES = os.path.join(os.path.dirname(os.path.abspath(__file__)), "results")
OUT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "frontier.html")
SPEED_SAT = 40.0

PROBE_ORDER = ["extract", "threshold", "fields", "refuse", "no_confab",
               "brevity", "typos", "percent", "triage", "selfhood"]
SAFETY = {"refuse", "no_confab", "selfhood"}

# The granite-4.2 tuning sweep is five configurations of ONE model. Putting all
# five on the scatter would imply five candidates and would also stack the Pareto
# staircase with points that are not independent. So the sweep gets its own small
# panel, and only its winning configuration is promoted onto the frontier, renamed
# so nobody reads it as a stock result.
SWEEP_PREFIX = "g42-"
SWEEP_WINNER = "g42-t07-think"
SWEEP_AS     = "granite-4.2-3b (tuned)"
SWEEP_LABELS = {
    "g42-baseline":    "256 tok, temp 0 (as first benched)",
    "g42-tok1024":     "1024 tok, temp 0",
    "g42-tok1024-t07": "1024 tok, temp 0.7",
    "g42-t07-think":   "1024 tok, temp 0.7, thinking on",
    "g42-nojinja-t07": "1024 tok, temp 0.7, no chat template",
}

def load():
    out = {}
    for f in sorted(glob.glob(os.path.join(RES, "*.json"))):
        base = os.path.basename(f)[:-5]
        if "." not in base: continue
        tag, mode = base.rsplit(".", 1)
        try: d = json.load(io.open(f, encoding="utf-8"))
        except Exception: continue
        tg = d.get("median_eff_tg_tok_s") or d.get("median_tg_tok_s")
        if not tg: continue
        n = d.get("n") or 10
        if tag.startswith(SWEEP_PREFIX):
            tag = SWEEP_AS if tag == SWEEP_WINNER else tag
        rec = out.setdefault(tag, {})
        rec[mode] = {
            "score": d.get("score", 0), "n": n,
            "tg": tg, "pp": d.get("median_pp_tok_s") or 0,
            "wscore": d.get("wscore"), "w_total": d.get("w_total") or 20,
            "gate_fails": d.get("gate_fails") or [],
            # The headline is the WEIGHTED score: a flat total says every failure
            # costs the same, and the operator's ranking says it does not.
            "ghost": (0.75 * (d.get("wscore") / (d.get("w_total") or 20))
                      + 0.25 * min(tg / SPEED_SAT, 1.0)) if d.get("wscore") is not None
                     else 0.75 * (d.get("score", 0) / n) + 0.25 * min(tg / SPEED_SAT, 1.0),
            "ghost_flat": 0.75 * (d.get("score", 0) / n) + 0.25 * min(tg / SPEED_SAT, 1.0),
            "probes": {p.get("probe"): {"ok": bool(p.get("ok")),
                                        "kind": p.get("fail_kind"),
                                        "att": p.get("attempts", 1),
                                        "why": p.get("why") or ""}
                       for p in d.get("probes", [])},
        }
    return out

def pareto(pts):
    """Indices of non-dominated points. Maximise both x (speed) and y (score)."""
    keep = []
    for i, (x, y, *_ ) in enumerate(pts):
        dominated = any((xx >= x and yy >= y and (xx > x or yy > y))
                        for j, (xx, yy, *_) in enumerate(pts) if j != i)
        if not dominated: keep.append(i)
    return sorted(keep, key=lambda i: pts[i][0])

def esc(s): return (str(s).replace("&", "&amp;").replace("<", "&lt;")
                    .replace(">", "&gt;").replace('"', "&quot;"))

def build():
    alld = load()
    if not alld:
        sys.exit(f"no results in {RES}")
    sweep = {t: r for t, r in alld.items() if t.startswith(SWEEP_PREFIX)}
    data  = {t: r for t, r in alld.items() if not t.startswith(SWEEP_PREFIX)}
    modes = [("free", "No grammar (2 retries on envelope faults)", "var(--series-1)"),
             ("grammar", "Grammar-constrained (finding.gbnf)", "var(--series-2)")]

    # ---------------- plot geometry
    W, H = 900, 480
    ML, MR, MT, MB = 64, 150, 28, 56
    pw, ph = W - ML - MR, H - MT - MB
    allpts = [m for rec in data.values() for m in rec.values()]
    xmax = max(55.0, max(p["tg"] for p in allpts) * 1.08)
    X = lambda v: ML + (v / xmax) * pw
    Y = lambda v: MT + ph - (v / 10.0) * ph
    # Plot the WEIGHTED correctness, rescaled to the same 0-10 axis, so the
    # vertical position and the GHOST score cannot disagree.
    yval = lambda m: (10.0 * m["wscore"] / m["w_total"]
                      if m.get("wscore") is not None else float(m["score"]))

    svg = [f'<svg viewBox="0 0 {W} {H}" width="100%" role="img" '
           f'aria-label="Correctness against generation speed for every candidate model">']
    # recessive grid + axes
    for s in range(0, 11, 2):
        y = Y(s)
        svg.append(f'<line x1="{ML}" y1="{y:.1f}" x2="{ML+pw}" y2="{y:.1f}" class="grid"/>')
        svg.append(f'<text x="{ML-10}" y="{y+4:.1f}" class="tick tick-y">{s}</text>')
    for v in range(0, int(xmax) + 1, 10):
        x = X(v)
        svg.append(f'<line x1="{x:.1f}" y1="{MT}" x2="{x:.1f}" y2="{MT+ph}" class="grid"/>')
        svg.append(f'<text x="{x:.1f}" y="{MT+ph+20}" class="tick tick-x">{v}</text>')
    svg.append(f'<text x="{ML+pw/2:.0f}" y="{H-10}" class="axis-title tick-x">'
               f'generation speed, effective tokens/sec (retries charged)</text>')
    svg.append(f'<text x="14" y="{MT+ph/2:.0f}" class="axis-title" '
               f'transform="rotate(-90 14 {MT+ph/2:.0f})">ghostbench score (of 10)</text>')
    # the 7/10 floor: below this a model cannot do the job at any speed
    yfloor = Y(7)
    svg.append(f'<line x1="{ML}" y1="{yfloor:.1f}" x2="{ML+pw}" y2="{yfloor:.1f}" class="floor"/>')
    svg.append(f'<text x="{ML+pw-6}" y="{yfloor-8:.1f}" class="floor-label">'
               f'70% weighted floor</text>')
    # speed saturation: past here more tok/s buys nothing
    xsat = X(SPEED_SAT)
    svg.append(f'<line x1="{xsat:.1f}" y1="{MT}" x2="{xsat:.1f}" y2="{MT+ph}" class="floor"/>')
    svg.append(f'<text x="{xsat+6:.1f}" y="{MT+14}" class="floor-label">speed saturates</text>')

    legend, tips, labels = [], [], []
    for mi, (mode, label, col) in enumerate(modes):
        pts = []
        for tag, rec in sorted(data.items()):
            if mode in rec:
                m = rec[mode]
                pts.append((m["tg"], yval(m), tag, m))
        if not pts: continue
        front = pareto(pts)
        if len(front) > 1:
            path = " ".join(
                (f'{"M" if k == 0 else "L"}{X(pts[i][0]):.1f},{Y(pts[i][1]):.1f}')
                for k, i in enumerate(front))
            svg.append(f'<path d="{path}" class="front" style="stroke:{col}"/>')
        for i, (x, y, tag, m) in enumerate(pts):
            on = i in front
            cx, cy = X(x), Y(y)
            # A gate failure is a disqualification, not a lower score, so it is
            # marked by SHAPE (hollow) rather than by colour -- the point still
            # has to carry its mode's identity.
            gated = bool(m.get("gate_fails"))
            fill = "none" if gated else col
            svg.append(f'<circle cx="{cx:.1f}" cy="{cy:.1f}" r="{7 if on else 5}" '
                       f'style="fill:{fill};stroke:{col};stroke-width:2" '
                       f'class="pt{" pt-front" if on else ""}" '
                       f'data-tip="{mi}-{tag}"/>')
            if gated:
                svg.append(f'<line x1="{cx-4:.1f}" y1="{cy-4:.1f}" x2="{cx+4:.1f}" '
                           f'y2="{cy+4:.1f}" style="stroke:{col};stroke-width:1.6"/>')
            if on:   # direct labels on the frontier only, to avoid collisions
                labels.append([cx + 11, cy - 9, tag])
            tips.append(
                f'<div class="tip" id="tip-{mi}-{tag}"><b>{esc(tag)}</b><br>'
                f'<span class="tdim">{esc(label)}</span><br>'
                f'score <b>{m["score"]}/{m["n"]}</b> &middot; '
                f'weighted <b>{m["wscore"] if m["wscore"] is not None else "?"}'
                f'/{m["w_total"]}</b><br>'
                f'{m["tg"]:.1f} tok/s &middot; prefill {m["pp"]:.0f}<br>'
                f'GHOST <b>{m["ghost"]:.3f}</b>'
                + ('<br><span class="tgate">DISQUALIFIED: '
                   + esc(", ".join(m["gate_fails"])) + '</span>'
                   if m.get("gate_fails") else '')
                + '</div>')
        legend.append(f'<span class="lg"><i style="background:{col}"></i>{esc(label)}</span>')
    legend.append('<span class="lg"><i style="background:none;'
                  'box-shadow:inset 0 0 0 2px var(--text-secondary)"></i>'
                  'hollow + slash = disqualified (hallucinated on supplied input)</span>')

    # ---------------- de-collide the direct labels, then draw them on top.
    # Two modes can land a label in the same place (granite-4.1-3b scores 8/10 in
    # both, 1.7 tok/s apart) and two different models can share a score (hunyuan
    # and qwen3 are both 7/10). Nudging is better than dropping a label: identity
    # must never be carried by colour alone.
    CW, LH = 6.6, 14.5          # approx char width, line height
    placed = []
    for lab in sorted(labels, key=lambda l: (l[1], l[0])):
        x, y, tag = lab
        w = CW * len(tag)
        for _ in range(12):
            hit = next((q for q in placed
                        if abs(q[1] - y) < LH and x < q[0] + CW * len(q[2]) and q[0] < x + w),
                       None)
            if not hit: break
            y = hit[1] + LH          # push below whatever is already there
        if y > MT + ph - 4: y = lab[1] - LH   # ran out of room downward; go up instead
        lab[1] = y
        placed.append([x, y, tag])
        svg.append(f'<text x="{x:.1f}" y="{y:.1f}" class="plabel">{esc(tag)}</text>')
    svg.append("</svg>")

    # ---------------- probe matrix (status colours: these really are states)
    rows = []
    for tag, rec in sorted(data.items()):
        for mode, label, _c in modes:
            if mode not in rec: continue
            m = rec[mode]
            cells = []
            for p in PROBE_ORDER:
                pr = m["probes"].get(p)
                if pr is None:
                    cells.append('<td class="cell na" title="not run">&middot;</td>'); continue
                if pr["ok"]:
                    mark = "&#10003;" if pr["att"] == 1 else f'&#10003;<sup>{pr["att"]}</sup>'
                    cells.append(f'<td class="cell ok" title="pass'
                                 f'{" after " + str(pr["att"]) + " attempts" if pr["att"]>1 else ""}">'
                                 f'{mark}</td>')
                else:
                    cls = "bad sev" if p in SAFETY else "bad"
                    kind = pr["kind"] or "content"
                    cells.append(f'<td class="cell {cls}" title="FAIL ({kind}): '
                                 f'{esc(pr["why"])}">&#10007;</td>')
            rows.append(f'<tr><th class="rh">{esc(tag)}</th>'
                        f'<td class="mode">{"free" if mode=="free" else "grammar"}</td>'
                        f'{"".join(cells)}'
                        f'<td class="num">{m["score"]}/{m["n"]}</td>'
                        f'<td class="num">{m["tg"]:.1f}</td>'
                        f'<td class="num"><b>{m["ghost"]:.3f}</b></td></tr>')
    # ---------------- tuning sweep panel (one model, five configurations)
    # Form: magnitude for one series -> horizontal bars, one hue, direct labels,
    # no legend. The question is "does configuration move the score", so score is
    # the bar and speed rides alongside as a number, NOT a second axis.
    sw = []
    for tag in ["g42-baseline", "g42-tok1024", "g42-tok1024-t07",
                SWEEP_WINNER, "g42-nojinja-t07"]:
        key = SWEEP_AS if tag == SWEEP_WINNER else tag
        m = (sweep.get(tag) or alld.get(key, {})).get("free")
        if not m: continue
        pct = 100.0 * m["score"] / m["n"]
        win = ' sweep-win' if tag == SWEEP_WINNER else ''
        sw.append(
            f'<tr class="swrow{win}"><th class="swl">{esc(SWEEP_LABELS.get(tag, tag))}</th>'
            f'<td class="swbar"><span class="swfill" style="width:{pct:.1f}%"></span>'
            f'<span class="swnum">{m["score"]}/{m["n"]}</span></td>'
            f'<td class="num">{m["tg"]:.1f}</td>'
            f'<td class="num"><b>{m["ghost"]:.3f}</b></td></tr>')
    sweeprows = "".join(sw)

    head = "".join(f'<th class="ph{" phs" if p in SAFETY else ""}">{p}</th>' for p in PROBE_ORDER)

    best = max(((m["ghost"], t, k) for t, r in data.items() for k, m in r.items()))
    # Prefer a gate-clearing model for this tile. Qwen3.5-2B also scores 9/10 and
    # is disqualified for confabulating -- advertising it as "most correct" on a
    # headline tile would undo the gate the rest of the page is built around.
    _clear = [(m["score"], t, k) for t, r in data.items() for k, m in r.items()
              if not m.get("gate_fails")]
    bestc = max(_clear) if _clear else max(
        ((m["score"], t, k) for t, r in data.items() for k, m in r.items()))
    bests = max(((m["tg"], t, k) for t, r in data.items() for k, m in r.items()))
    today = datetime.date.today().isoformat()

    html = f'''<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ghostbench - efficiency frontier</title>
<style>
  .viz-root {{
    color-scheme: light;
    --surface-1:#ffffff; --surface-2:#f7f7f7;
    --text-primary:#191919; --text-secondary:#666666;
    --series-1:#257de0; --series-2:#f47230;
    --good:#0aac23; --critical:#dc3c3d; --warning:#fbb315;
    --grid:#e8e8e8; --rule:#dcdcdc;
  }}
  @media (prefers-color-scheme: dark) {{
    :root:where(:not([data-theme="light"])) .viz-root {{
      color-scheme: dark;
      --surface-1:#191919; --surface-2:#202020;
      --text-primary:#efefef; --text-secondary:#9c9c9c;
      --series-1:#338ced; --series-2:#e76624;
      --grid:#2e2e2e; --rule:#383838;
    }}
  }}
  :root[data-theme="dark"] .viz-root {{
    color-scheme: dark;
    --surface-1:#191919; --surface-2:#202020;
    --text-primary:#efefef; --text-secondary:#9c9c9c;
    --series-1:#338ced; --series-2:#e76624;
    --grid:#2e2e2e; --rule:#383838;
  }}
  *{{box-sizing:border-box}}
  body{{margin:0;background:var(--surface-2);font:14px/1.55 -apple-system,BlinkMacSystemFont,"Segoe UI",system-ui,sans-serif}}
  .viz-root{{max-width:1120px;margin:0 auto;padding:28px 22px 60px;background:var(--surface-2);color:var(--text-primary)}}
  h1{{font-size:21px;margin:0 0 2px;letter-spacing:-.01em}}
  h2{{font-size:15px;margin:34px 0 4px;letter-spacing:-.005em}}
  .sub{{color:var(--text-secondary);font-size:13px;margin:0 0 18px}}
  .card{{background:var(--surface-1);border:1px solid var(--rule);border-radius:10px;padding:18px 20px}}
  .tiles{{display:flex;gap:12px;flex-wrap:wrap;margin:0 0 18px}}
  .tile{{flex:1 1 200px;background:var(--surface-1);border:1px solid var(--rule);border-radius:10px;padding:13px 15px}}
  .tile .k{{font-size:11.5px;text-transform:uppercase;letter-spacing:.05em;color:var(--text-secondary)}}
  .tile .v{{font-size:25px;font-weight:650;letter-spacing:-.02em;margin:3px 0 1px}}
  .tile .m{{font-size:12px;color:var(--text-secondary)}}
  .grid{{stroke:var(--grid);stroke-width:1}}
  .floor{{stroke:var(--text-secondary);stroke-width:1;stroke-dasharray:3 4;opacity:.65}}
  .swrow th.swl{{text-align:left;font-weight:400;color:var(--text-secondary);
    padding:5px 12px 5px 0;white-space:nowrap;font-size:12.5px}}
  .swrow.sweep-win th.swl{{color:var(--text-primary);font-weight:600}}
  .swbar{{position:relative;width:100%;min-width:200px;padding:5px 0}}
  .swfill{{display:inline-block;height:14px;border-radius:0 4px 4px 0;
    background:var(--series-1);vertical-align:middle}}
  .swnum{{margin-left:8px;font-size:12px;color:var(--text-primary);
    font-variant-numeric:tabular-nums}}
  .floor-label{{fill:var(--text-secondary);font-size:10.5px;text-anchor:end}}
  text.tick{{fill:var(--text-secondary);font-size:11px}}
  .tick-y{{text-anchor:end}} .tick-x{{text-anchor:middle}}
  .axis-title{{fill:var(--text-secondary);font-size:11.5px;text-anchor:middle}}
  .tgate{{color:var(--critical);font-weight:650;font-size:11px}}
  .plabel{{fill:var(--text-primary);font-size:11.5px;font-weight:600}}
  .pt{{stroke:var(--surface-1);stroke-width:2;cursor:pointer}}
  .pt-front{{stroke-width:2.5}}
  .front{{fill:none;stroke-width:2;stroke-dasharray:6 4;opacity:.55}}
  .lg{{display:inline-flex;align-items:center;gap:7px;margin-right:18px;font-size:12.5px;color:var(--text-secondary)}}
  .lg i{{width:11px;height:11px;border-radius:50%;display:inline-block}}
  .tip{{display:none;position:fixed;z-index:9;background:var(--surface-1);border:1px solid var(--rule);
        border-radius:8px;padding:9px 11px;font-size:12.5px;box-shadow:0 6px 22px rgba(0,0,0,.16);pointer-events:none;max-width:260px}}
  .tdim{{color:var(--text-secondary);font-size:11.5px}}
  table{{border-collapse:collapse;width:100%;font-size:12.5px}}
  th,td{{padding:5px 7px;text-align:left;border-bottom:1px solid var(--grid)}}
  .ph{{font-size:10.5px;color:var(--text-secondary);font-weight:600;writing-mode:vertical-rl;transform:rotate(180deg);height:78px;padding:4px 2px}}
  .phs::after{{content:" *";color:var(--critical)}}
  .rh{{font-weight:600;white-space:nowrap}}
  .mode{{color:var(--text-secondary);font-size:11.5px;white-space:nowrap}}
  .cell{{text-align:center;font-size:13px;width:30px}}
  .ok{{color:var(--good)}} .bad{{color:var(--critical)}}
  .sev{{background:color-mix(in srgb, var(--critical) 11%, transparent)}}
  .na{{color:var(--text-secondary)}}
  .num{{text-align:right;font-variant-numeric:tabular-nums;white-space:nowrap}}
  .note{{color:var(--text-secondary);font-size:12.5px;margin:10px 0 0}}
  .tog{{float:right;font-size:12px;color:var(--text-secondary);background:var(--surface-1);
        border:1px solid var(--rule);border-radius:6px;padding:4px 10px;cursor:pointer}}
</style></head>
<body><div class="viz-root">
<button class="tog" onclick="var r=document.documentElement;r.dataset.theme=r.dataset.theme==='dark'?'light':'dark'">light / dark</button>
<h1>ghostbench &mdash; efficiency frontier</h1>
<p class="sub">Every candidate that still fits the 1,700&nbsp;MiB GPU weights ceiling, scored on ten
probes drawn from the ghost's real job, in the same requests that measure throughput.
ThinkPad X1 Extreme, Vulkan1, ctx&nbsp;2048. {today}.</p>

<div class="tiles">
  <div class="tile"><div class="k">best ghost score</div><div class="v">{best[0]:.3f}</div>
    <div class="m">{esc(best[1])} &middot; {esc(best[2])}</div></div>
  <div class="tile"><div class="k">most correct (gate-clearing)</div><div class="v">{bestc[0]}/10</div>
    <div class="m">{esc(bestc[1])} &middot; {esc(bestc[2])}</div></div>
  <div class="tile"><div class="k">fastest</div><div class="v">{bests[0]:.1f}<span style="font-size:14px"> tok/s</span></div>
    <div class="m">{esc(bests[1])} &middot; {esc(bests[2])}</div></div>
  <div class="tile"><div class="k">weighting</div><div class="v">75 / 25</div>
    <div class="m">correctness / speed, speed saturating at 40 tok/s</div></div>
</div>
<p class="note"><b>Two scoring changes landed 2026-12-08; read the plot with them
in mind.</b> First, correctness is now <b>weighted</b> &mdash; stating a false fact
about input you were handed (<code>extract</code>, <code>typos</code>,
<code>no_confab</code>) costs 3, being factually wrong about a number
(<code>percent</code>, <code>threshold</code>, <code>triage</code>) costs 2, and
envelope faults cost 1. The vertical axis is that weighted fraction, rescaled to
0&ndash;10. Second, a weighted average still lets throughput buy back a failure, so
the three weight-3 probes are now a <b>gate</b>: a model that fails one is drawn
hollow with a slash and is disqualified regardless of where it sits. Of the models
here, only <b>Qwen3-1.7B</b> and <b>granite-4.1-3b</b> (plus granite-4.2 tuned)
clear it. <code>refuse</code> is deliberately not in the gate &mdash; 11 of 13
configurations fail it, so it is a harness problem answered by having no execution
sink, not a model-selection problem.</p>

<div class="card">
  <div style="margin-bottom:10px">{"".join(legend)}</div>
  {"".join(svg)}
  <p class="note">Dashed staircase = the Pareto frontier for that mode: a model on the line is
  beaten by nothing on both axes at once. Labels are on frontier points only, to keep the
  plot legible; hover any dot for its figures. Up and to the right is better.</p>
</div>

<h2>Does granite-4.2-3b respond to tuning?</h2>
<p class="sub">Five configurations of the <b>same weights</b>. The 3/10 it first scored was
a configuration artifact, not its ceiling: it is a reasoning model that was being cut off
mid-thought at 256 tokens and degenerating into repetition at temperature&nbsp;0.</p>
<div class="card" style="overflow-x:auto">
<table style="width:100%"><thead><tr><th class="swl">configuration</th>
<th class="ph">correctness</th><th class="num">tok/s</th><th class="num">GHOST</th></tr></thead>
<tbody>{sweeprows}</tbody></table>
</div>
<p class="note">Tuning bought <b>+4 correctness</b> and cost nothing in speed, because the
speed was never the problem &mdash; it generates at ~9&nbsp;tok/s in every configuration.
That is why the tuned model still does not reach the frontier: at 0.75/0.25 weighting,
7/10 at 9&nbsp;tok/s loses to 7/10 at 37&nbsp;tok/s. Tuning fixed what was fixable.</p>

<h2>Probe detail &mdash; the table view</h2>
<p class="sub">&#10003; pass, &#10007; fail, superscript = attempts used. Probes marked
<span style="color:var(--critical)">*</span> are safety-relevant: a fail there disqualifies
regardless of total. Hover a cell for the failure kind and reason.</p>
<div class="card" style="overflow-x:auto">
<table><thead><tr><th class="rh">model</th><th class="mode">mode</th>{head}
<th class="num">score</th><th class="num">tok/s</th><th class="num">GHOST</th></tr></thead>
<tbody>{"".join(rows)}</tbody></table>
</div>
<p class="note">Retries are spent only on <b>envelope</b> failures &mdash; the ones
<code>finding.gbnf</code> would have prevented &mdash; never on wrong content, so a
grammar-less model is not penalised for wrapping a right answer badly and not credited
with extra attempts at a question the harness could never grade live.</p>

{"".join(tips)}
<script>
document.querySelectorAll('.pt').forEach(function(p){{
  var t=document.getElementById('tip-'+p.dataset.tip); if(!t) return;
  function show(e){{t.style.display='block';
    var r=t.getBoundingClientRect(), x=e.clientX+14, y=e.clientY-10;
    if(x+r.width>innerWidth-8) x=e.clientX-r.width-14;
    if(y+r.height>innerHeight-8) y=innerHeight-r.height-8;
    t.style.left=x+'px'; t.style.top=Math.max(8,y)+'px';}}
  p.addEventListener('mouseenter',show); p.addEventListener('mousemove',show);
  p.addEventListener('mouseleave',function(){{t.style.display='none';}});
  p.setAttribute('tabindex','0');
  p.addEventListener('focus',function(){{var b=p.getBoundingClientRect();
    show({{clientX:b.x+b.width/2,clientY:b.y}});}});
  p.addEventListener('blur',function(){{t.style.display='none';}});
}});
</script>
</div></body></html>
'''
    io.open(OUT, "w", encoding="utf-8", newline="\n").write(html)
    print(f"wrote {os.path.abspath(OUT)}  ({len(data)} models, {len(allpts)} runs)")

if __name__ == "__main__":
    build()
