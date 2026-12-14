// Stage only the named, reviewed synthetic runs. New machines and prompt
// versions get separate cohorts so they cannot silently change this frontier.
import { readFile } from 'node:fs/promises';
import assert from 'node:assert/strict';

const models = new URL('../../models/', import.meta.url);
const pilot = [
  'Stentor',
  'Vertex',
  'Nejtron',
  'Nejtron-50M',
  'Nejtron-100M',
  'SmolLM2-135M',
  'SmolLM2-360M',
  'Granite-350M',
  'Granite-H-350M',
];
const transfers = ['Granite-4.1-3B', 'MiniCPM5-2B', 'Qwen3-1.7B', 'Qwen3.5-2B', 'LFM2-2.6B'];
const remaining = [
  'Granite-4.2-3B',
  'Qwen3.5-0.8B',
  'EXAONE-4.0-1.2B',
  'Hunyuan-1.8B',
  'GLM-Edge-1.5B',
  'Gemma-3-1B',
  'Qwen2.5-0.5B',
  'DS-R1-Qwen-1.5B',
  'Index-1.9B',
  'Granite-4.0-H-Tiny-Q3',
  'Granite-4.0-H-Tiny-Q4',
  'GPT-OSS-20B',
];
const historical = new Set([
  ...transfers,
  'Granite-4.2-3B',
  'EXAONE-4.0-1.2B',
  'Hunyuan-1.8B',
  'GLM-Edge-1.5B',
  'DS-R1-Qwen-1.5B',
  'Index-1.9B',
]);
const groups = {
  all: { title: 'Bee Bench · All CPU models', ids: [...pilot, ...transfers, ...remaining] },
  transfers: { title: 'Bee Bench · Lenovo models on CPU', ids: transfers },
  pilot: { title: 'Tiny Bees · CPU pilot', ids: pilot },
};
const skills = ['basic', 'evidence', 'route', 'alert', 'filing'];
const json = async (path) => JSON.parse(await readFile(new URL(path, models), 'utf8'));
const escape = (value) =>
  String(value).replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;');
const median = (a) => a.toSorted((x, y) => x - y)[1];
const sum = (a, fn) => a.reduce((acc, x) => acc + fn(x), 0);

async function readRun(id) {
  const tiny = pilot.includes(id);
  const run = await json('beebench/results/v2/' + id + '.json');
  const rounds = run.Rounds;
  assert.equal(run.Version, 'bee-v2');
  if (run.Stopped) {
    return { id, file: run.Model, reason: run.Stopped, rounds };
  }
  assert.equal(rounds.length, 3);
  for (const r of rounds) {
    assert.equal(r.Trials.length, 36);
    assert.equal(r.Scored, 32);
    assert.equal(r.ScoredPairs, 16);
  }
  // Each of these greedy archives is stable. Refuse to hide variation by
  // displaying a single transcript if a later run starts disagreeing.
  const first = rounds[0];
  const answers = new Map(first.Trials.map((t) => [t.Variant, t.Raw]));
  for (const r of rounds) for (const t of r.Trials) assert.equal(answers.get(t.Variant), t.Raw, id);
  const previous = !historical.has(id)
    ? null
    : await json('ghostbench/results/' + id.toLowerCase() + '.free.json');
  if (previous) {
    assert(Array.isArray(previous.gate_fails));
    assert(Number.isInteger(previous.wscore));
  }
  const gate = previous?.gate_fails ?? [];
  return {
    id: { Stentor: 'Stentor-12M', Vertex: 'Vertex-15M', Nejtron: 'Nejtron-25M' }[id] ?? id,
    file: run.Model,
    first,
    gate,
    previous,
    ms: median(rounds.map((r) => sum(r.Trials, (t) => t.WallMS))),
    rate: median(rounds.map((r) => r.DecodeTPS)),
    cycles: tiny ? null : median(rounds.map((r) => sum(r.Trials, (t) => t.Cost.Cycles) / 36 / 1e9)),
    mib: tiny
      ? null
      : Math.max(...rounds.flatMap((r) => r.Trials.map((t) => t.Cost.PeakWorkingSetBytes))) /
        2 ** 20,
    trials: first.Trials.map((t) => ({
      ...t,
      ms: median(rounds.map((r) => r.Trials.find((x) => x.Variant === t.Variant).WallMS)),
    })),
  };
}

function frontier(rows) {
  rows.sort((a, b) => a.ms - b.ms);
  for (const r of rows) {
    r.front = !rows.some(
      (o) =>
        o.ms <= r.ms &&
        o.first.Matches >= r.first.Matches &&
        (o.ms < r.ms || o.first.Matches > r.first.Matches),
    );
  }
  return rows;
}

function chart(rows) {
  // Mirror elapsed time itself, preserving distances and Pareto membership.
  const step = Math.ceil(Math.max(...rows.map((r) => r.ms)) / 6000);
  const max = step * 6;
  const left = 48,
    right = 934;
  const x = (ms) => right - ((right - left) * ms) / (max * 1000);
  const low = Math.min(...rows.map((r) => r.first.Matches)) - 1;
  const high = Math.max(...rows.map((r) => r.first.Matches)) + 1;
  const gap = Math.max(30, 292 / (high - low));
  const y = (score) => 24 + (high - score) * gap;
  const bottom = y(low);
  const points = rows
    .filter((r) => r.front)
    .map((r) => x(r.ms) + ',' + y(r.first.Matches))
    .join(' ');
  // Equal scores share a row. Pack the numbered links separately from the
  // measured positions so near ties remain individually selectable.
  const last = new Map();
  const marks = rows.map((r, i) => {
    const score = r.first.Matches;
    const px = x(r.ms),
      py = y(score);
    const tx = Math.min(px, (last.get(score) ?? right + 36) - 36);
    last.set(score, tx);
    return `<a href="#${r.key ?? `run-${i}`}" aria-label="${r.id}, ${score} hits, ${(r.ms / 1000).toFixed(2)} seconds">
      <title>${r.id} · ${score}/32 · ${(r.ms / 1000).toFixed(2)}s</title>
      <path d="M${px},${py} L${tx},${py - 8}" stroke="currentColor" opacity=".55"/>
      <circle cx="${px}" cy="${py}" r="4.5" fill="${r.gate.length ? 'var(--warn)' : 'var(--accent)'}"/>
      <text x="${tx}" y="${py - 10}" text-anchor="middle">${i + 1}${r.gate.length ? '*' : ''}</text></a>`;
  });
  return `<svg viewBox="0 0 970 ${bottom + 64}" aria-label="Correct decisions by seconds per round. Faster to the right, more correct toward the top. Numbers correspond to the table.">
    ${Array.from({ length: high - low + 1 }, (_, i) => low + i)
      .map(
        (v) => `<path d="M${left} ${y(v)}H${right}" stroke="currentColor" opacity=".16"/>
    <text x="32" y="${y(v) + 5}" text-anchor="end">${v}</text>`,
      )
      .join('')}
    ${Array.from({ length: 7 }, (_, i) => `<text class="tick" x="${x(i * step * 1000)}" y="${bottom + 26}" text-anchor="middle">${i * step}s</text>`).join('')}
    <text x="${left}" y="${bottom + 54}">← Slower</text>
    <text x="${right}" y="${bottom + 54}" text-anchor="end">Faster →</text>
    <polyline points="${points}" stroke="var(--accent)" stroke-width="2" stroke-dasharray="5 4" fill="none"/>
    ${marks.join('')}
  </svg>`;
}

function transcript(r, i) {
  return `<article id="run-${i}"><h3>${i + 1}. ${escape(r.file)}</h3>
    <p>${skills.map((key) => `${key} <b>${r.first.Skills[key].Matches}/${r.first.Skills[key].Scored}</b>`).join(' · ')}</p>
    ${r.trials
      .map(
        (
          t,
        ) => `<details><summary>${escape(t.Variant)} · ${escape(t.Status)} · ${t.ms} ms · ${t.OutputTokens} tokens</summary>
    <p class="prompt">${escape(t.Prompt)}</p>
    <blockquote>${escape(t.Raw)}</blockquote>
    <p>${t.Skill === 'draft' ? 'Draft for review' : `Expected <b>${escape(t.Target)}</b>`} · ${t.PromptTokens} input tokens</p></details>`,
      )
      .join('')}
    <p><a href="#scores">Back to results ↑</a></p></article>`;
}

function incomplete(rows) {
  return `<section><h2>Outside the ranking</h2>
  <p>Nomic Embed Text 1.5 creates embeddings and cannot answer these chat questions. Incomplete runs receive no full-round score.</p>
  ${rows
    .map(
      (
        r,
      ) => `<details><summary>${escape(r.id)} · ${escape(r.reason)} · ${r.rounds[0].DecodeTPS.toFixed(1)} tok/s</summary>
  <p>${escape(r.file)}</p>${r.rounds
    .flatMap((b) => b.Trials)
    .map(
      (t) =>
        `<p class="prompt">${escape(t.Prompt)}</p><blockquote>${escape(t.Raw)}</blockquote><p>${t.WallMS} ms · ${t.OutputTokens} tokens</p>`,
    )
    .join('')}</details>`,
    )
    .join('')}</section>`;
}

export async function renderBees(nav, group) {
  const { ids, title } = groups[group];
  const tiny = group === 'pilot';
  const runs = await Promise.all(ids.map(readRun));
  const rows = frontier(runs.filter((r) => !r.reason));

  return `<!doctype html><html lang="en"><head><meta charset="utf-8">
  <meta name="viewport" content="width=device-width,initial-scale=1"><title>${title}</title>
  <link rel="stylesheet" href="bees.css"></head><body>${nav}<main>
  <header><small>BEE BENCH V2 &nbsp; / &nbsp; 13 DEC 2026</small><h1>${title}</h1>
  <p>Mini PC · Core i7-12700T · 4 CPU threads · llama.cpp b12774 · 512 tokens of context</p></header>
  ${group === 'all' ? '<p><a href="scaling.html#eight">Eight-thread frontier · MiniCPM5 15B, Gemma 4, Qwen3.5 4B and Granite</a></p>' : ''}
  <section id="scores"><h2>Correct decisions vs. seconds per round</h2>
  <p><b>Upper right is better.</b> Time decreases from left to right. Each round contains 32 decisions and four drafts. A pair earns credit when the model gets both decisions right after the evidence changes. Read the drafts separately.</p>
  <div class="scroll chart">${chart(rows)}</div><aside><h3>Efficiency frontier</h3>
  <p>${rows
    .filter((r) => r.front)
    .map((r) => r.id)
    .join(' · ')}</p>
  <p>No other worker in this group scores as well in less time or scores higher in the same time.</p>
  ${tiny ? '' : `<p class="warn">* Failed the Lenovo hallucination gate. These models remain candidates for retesting.</p>`}</aside>
  <div class="scroll"><table><thead><tr><th>Worker</th><th>Hits /32</th><th>Pairs /16</th><th>Work /24</th><th>Seconds</th><th>Tok/s</th>
  ${tiny ? '' : '<th>Gcycles/task</th><th>Peak MiB</th><th>Lenovo /20 · gate</th>'}</tr></thead>
  <tbody>${rows
    .map(
      (
        r,
        i,
      ) => `<tr><th><a href="#run-${i}">${i + 1}. ${r.id}</a></th><td>${r.first.Matches}</td><td>${r.first.Pairs}</td>
  <td>${r.first.Matches - r.first.Skills.basic.Matches}</td><td>${(r.ms / 1000).toFixed(2)}</td><td>${r.rate.toFixed(1)}</td>
  ${tiny ? '' : `<td>${r.cycles?.toFixed(2) ?? '—'}</td><td>${r.mib === null ? '—' : Math.round(r.mib)}</td><td class="${r.gate.length ? 'warn' : ''}">${r.previous ? r.previous.wscore + ' · ' + escape(r.gate.join(', ') || 'passed') : '—'}</td>`}</tr>`,
    )
    .join('')}</tbody></table></div>
  <p>Work excludes the eight basic calibration questions. The chart uses all 32 decisions.
  Three rounds with identical answers. Median seconds include request processing on a warm server. Tok/s measures decoding alone.
  ${tiny ? '' : 'Gcycles/task measures billions of server CPU cycles per request. Peak is resident memory. The last column comes from the original Lenovo Ghost Bench. It uses a different rubric. A dash means no measurement is available.'}</p></section>
  ${
    group === 'all'
      ? `<section><h2>Where the answers matter</h2>
  <p>GLM-Edge got all four evidence questions and all six routing questions right. It got both sides of only eight of the 16 pairs right. Read its backup draft before trusting it to write mail.</p>
  <p>DeepSeek R1 used a direct-answer template after its default thinking prefix interfered with constrained answers. GPT-OSS used an explicit final-answer channel. Only the direct runs count here.</p></section>` +
        incomplete(runs.filter((r) => r.reason))
      : ''
  }
  ${
    group !== 'transfers'
      ? ''
      : `<section><h2>What the totals miss</h2>
  <p>Granite answered all eight basic questions correctly. MiniCPM5 did better on the remaining 24 and finished a round about 18 seconds sooner. Its filing choices changed with folder order.</p>
  <p>Every model missed at least one side of every alert pair. Four stayed quiet throughout. In the separate backup draft, Qwen3.5 and LFM2 both claimed a stopped backup had completed. Inspect <b>note-first</b> before trusting the score.</p></section>`
  }
  <h2>Prompts and answers</h2><p>Open any case to compare the evidence and response. Times are medians across rounds.</p>
  ${rows.map(transcript).join('')}</main></body></html>`;
}

// Hardware comparisons are a separate cohort. Preserve every timing and
// show the full score range if changing the backend changes an answer.
export async function renderScaling(nav) {
  const keys = [
    'glm-4-0-3-base',
    'glm-8-0-3-base',
    'glm-12-0-3-base',
    'glm-20-0-1-test',
    'glm-8-99-3-vk',
    'cpm15-8-0-3-isolated',
    'cpm15-4-0-1-isolated',
    'gran-8-0-1-isolated',
    'gemma4-8-0-1-isolated',
    'qwen35-8-0-1-isolated',
    'gemma4-8-0-1-base',
    'qwen35-8-0-1-base',
    'gran-4-0-1-base',
    'gran-8-0-1-base',
    'gran-8-99-1-vk',
    'lfm-4-0-1-stock',
    'lfm-4-0-1-brief',
    'lfm-8-0-1-brief',
    'lfm-12-0-1-brief',
    'lfm-8-99-1-brief',
  ];
  const labels = { cpm15: 'MiniCPM5 15B A2.5B', gemma4: 'Gemma 4 E2B', qwen35: 'Qwen3.5 4B', gran: 'Granite 4.1 3B', glm: 'GLM-Edge 1.5B', lfm: 'LFM2.5 8B A1B' };
  const samples = await json('beebench/scaling-browser.json');
  const mid = (values) => {
    const ordered = values.toSorted((a, b) => a - b);
    return (
      (ordered[Math.floor((ordered.length - 1) / 2)] + ordered[Math.floor(ordered.length / 2)]) / 2
    );
  };
  const timing = (values) => mid(values).toFixed(2);
  const range = (values) => [...new Set(values)].sort((a, b) => a - b).join(' / ');
  const runs = await Promise.all(
    keys.map(async (key) => {
      const [id, threads, gpu, count, variant] = key.split('-');
      const j = await json('beebench/results/v2/scale-' + key + '.json');
      const rounds = j.Rounds;
      assert.equal(j.Version, 'bee-v2');
      if (!j.Stopped) {
        assert.equal(rounds.length, +count);
        for (const r of rounds) {
          assert.equal(r.Trials.length, 36);
          assert.equal(r.Scored, 32);
        }
      }
      const times = rounds.map((r) => sum(r.Trials, (t) => t.WallMS) / 1000);
      const rate = timing(rounds.map((r) => r.DecodeTPS));
      const cost = timing(rounds.map((r) => sum(r.Trials, (t) => t.Cost.Cycles) / 1e9));
      const peak =
        Math.max(...rounds.flatMap((r) => r.Trials.map((t) => t.Cost.PeakWorkingSetBytes))) /
        2 ** 30;
      const name =
        labels[id] +
        (variant === 'isolated' ? ' · Ghost paused' : ['gemma4', 'qwen35'].includes(id) ? ' · Ghost resident' : '') +
        (id === 'lfm' ? (variant === 'stock' ? ' · stock' : ' · direct') : '');
      const mode = gpu === '0' ? 'CPU' : gpu === '99' ? 'Vulkan' : 'Vulkan · ' + gpu + ' layers';
      const label = name + ' · ' + threads + ' threads · ' + mode;
      return { key, name, label, mode, threads, times, rate, cost, peak, rounds, stop: j.Stopped };
    }),
  );
  const ranked = runs.filter((r) => !r.stop);
  const eight = frontier(ranked.filter((r) => r.threads === '8' && r.mode === 'CPU' &&
    (r.key.endsWith('isolated') || r.key.startsWith('glm-') || r.key.endsWith('brief')))
    .map((r) => ({ ...r, id: r.name, ms: mid(r.times) * 1000, first: r.rounds[0], gate: [] })));
  const fastest = Math.min(...ranked.map((r) => mid(r.times)));
  return `<!doctype html><html lang="en"><head><meta charset="utf-8">
  <meta name="viewport" content="width=device-width,initial-scale=1"><title>Bee Bench · CPU and GPU</title>
  <link rel="stylesheet" href="bees.css"></head><body>${nav}<main>
  <header><small>BEE BENCH V2 &nbsp; / &nbsp; 13 DEC 2026</small><h1>CPU threads and Intel graphics</h1>
  <p>Core i7-12700T · UHD 770 · llama.cpp b12977 · 512 tokens of context · one slot</p></header>
  <section id="eight"><h2>Eight-thread CPU frontier</h2>
  <p>Higher and farther right is better. B-G9 was paused for the matched Granite, Gemma and Qwen screen. Granite was also paused for MiniCPM5 15B. Earlier GLM and LFM runs provide context. Only complete rounds count. Select a point for its answers.</p>
  <div class="scroll chart">${chart(eight)}</div>
  <ol>${eight.map((r) => `<li><a href="#${r.key}">${r.name}</a> · ${r.first.Matches}/32 · ${timing(r.times)} s${r.front ? ' ★ frontier' : ''}</li>`).join('')}</ol></section>
  <section><h2>What changed?</h2><p>MiniCPM5 15B scored 25/32 and solved both sides of 10/16 pairs in all three eight-thread rounds. It took 58.48 seconds for one more hit than GLM-Edge at 22.65 seconds. It misread a backup warning in a separate draft.</p>
  <p>GLM-Edge took 27.94 seconds at four threads, 22.65 at eight and 22.90 at twelve. It scored 24/32 every time. Vulkan took 31.22 seconds but used 96% fewer server CPU cycles than eight CPU threads. That comparison excludes GPU work and does not measure energy.</p>
  <p>LFM2.5 used the stock template first, then a closed thinking block before generation. The direct setting leaves the questions and grading unchanged. At eight threads the separate stock-template diagnostic without grammar took 300 seconds for the same tasks. Only 10 of 32 decisions finished with a usable label. All 10 were correct. That 256-token reasoning trial is outside this ranking.</p>
  <h3>Completed rounds</h3>
  <p>Shorter bars mean less time. Select a configuration for individual rounds and answers. Scores exclude the four writing tasks. Three rounds for MiniCPM5 15B at eight threads and each GLM-Edge setting except the single 20-thread check. The four-thread MiniCPM5 15B check and Granite, Gemma, Qwen and LFM2.5 settings are single-round screens.</p>
  <div class="scroll"><table><thead><tr><th>Model</th><th>Threads</th><th>Backend</th><th>Seconds / round</th><th>Hits /32</th><th>Pairs /16</th><th>Decode tok/s</th><th>Gcycles</th><th>Peak GiB</th></tr></thead>
  <tbody>${ranked
    .map(
      (
        r,
      ) => `<tr><th><a href="#${r.key}" aria-label="${r.label}">${r.name}</a></th><td>${r.threads}</td><td>${r.mode}</td>
  <td><meter min="0" max="${Math.max(...ranked.map((v) => mid(v.times)))}" value="${mid(r.times)}"></meter> ${timing(r.times)}${mid(r.times) === fastest ? ' ★' : ''}</td>
  <td>${range(r.rounds.map((v) => v.Matches))}</td><td>${range(r.rounds.map((v) => v.Pairs))}</td>
  <td>${r.rate}</td><td>${r.cost}</td><td>${r.peak.toFixed(2)}</td></tr>`,
    )
    .join('')}</tbody></table></div>
  <p>★ Lowest median time among completed configurations. Single rounds carry more uncertainty. Gcycles measures billions of CPU cycles per round on the server. Peak shows the server working set. GPU allocations are separate from that counter and draw on shared RAM.</p>
  ${runs
    .filter((r) => r.stop)
    .map(
      (r) =>
        `<p><a href="#${r.key}">${r.label}</a> · stopped after ${r.rounds[0].Trials.length} requests at ${r.rate} tok/s. ${escape(r.stop)}</p>`,
    )
    .join('')}
  </section>
  <section><h2>Browsing while the model works</h2>
  <p>Headless Edge opened the local 26-model report, expanded an answer and waited for two animation frames. Times include navigation. Each run used 40 samples after three warm-ups. These are separate from the timing runs above.</p>
  <div class="scroll"><table><thead><tr><th>Load</th><th>Median ms</th><th>95th percentile ms</th></tr></thead><tbody>
  ${samples
    .map((s) => {
      const times = s.ms.toSorted((a, b) => a - b);
      assert.equal(times.length, 40);
      return `<tr><th>${escape(s.label)}</th><td>${timing(times)}</td><td>${times[37].toFixed(2)}</td></tr>`;
    })
    .join('')}
  </tbody></table></div><p>The same GLM-Edge round ran in the background for each active condition. Four CPU threads kept the 95th percentile lowest under load. Vulkan gave the best loaded median. At twelve threads the median was more than double idle. This local exercise does not measure streaming, internet delays or power.</p></section>
  <h2>Round details</h2>
  ${runs
    .map(
      (r) => `<article id="${r.key}"><h3>${r.label}</h3>
  ${r.rounds
    .map(
      (
        round,
        i,
      ) => `<details><summary>Round ${i + 1} · ${r.times[i].toFixed(2)} s · ${r.stop ? 'partial' : round.Matches + '/32'} · ${sum(round.Trials, (t) => t.OutputTokens)} output tokens</summary>
  ${round.Trials.map(
    (t) => `<details><summary>${escape(t.Variant)} · ${escape(t.Status)} · ${t.WallMS} ms</summary>
  <p class="prompt">${escape(t.Prompt)}</p><blockquote>${escape(t.Raw) || 'No answer returned'}</blockquote>
  ${t.Target ? '<p>Expected ' + escape(t.Target) + '</p>' : ''}</details>`,
  ).join('')}</details>`,
    )
    .join('')}
  <a href="#">Back to results ↑</a></article>`,
    )
    .join('')}</main></body></html>`;
}
