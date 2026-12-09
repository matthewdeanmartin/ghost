package web

// pages holds every template. One string, so the binary is self-contained and
// there is no asset path to get wrong at 3am.
//
// NO JAVASCRIPT ANYWHERE. Every action is a form POST. That is not austerity
// for its own sake: it means the write surface is exactly the three endpoints
// in routes(), visible in the HTML, with no fetch() call able to hit anything
// else. The CSP forbids scripts outright, so an accidentally-added one fails
// loudly rather than working.
const pages = `
{{define "head"}}<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<title>ghost - {{.Nav}}</title>
<meta name="viewport" content="width=device-width,initial-scale=1">
<style>
 :root{--ink:#1a1a18;--dim:#6b6b66;--line:#e2e0db;--bg:#fbfbfa;--accent:#3b6ea5}
 *{box-sizing:border-box}
 body{margin:0;background:var(--bg);color:var(--ink);
      font:15px/1.5 ui-sans-serif,system-ui,-apple-system,Segoe UI,sans-serif}
 header{border-bottom:1px solid var(--line);background:#fff}
 nav{max-width:1100px;margin:0 auto;padding:12px 20px;display:flex;gap:18px;align-items:baseline}
 nav a{color:var(--dim);text-decoration:none;font-size:14px}
 nav a.on{color:var(--ink);font-weight:600;box-shadow:inset 0 -2px 0 var(--accent)}
 pre.prompt{white-space:pre-wrap;background:var(--panel);border:1px solid var(--line);padding:12px;border-radius:6px;font-size:12px;max-height:420px;overflow:auto}
 .utt{border:1px solid var(--line);border-radius:6px;margin:10px 0;overflow:hidden}
 .utt-h{padding:6px 10px;font-size:13px;background:var(--panel);border-bottom:1px solid var(--line)}
 .utt.ok .utt-h{border-left:3px solid var(--accent)}
 .utt.bad .utt-h{border-left:3px solid var(--dim)}
 .utt pre{margin:0;padding:10px;white-space:pre-wrap;font-size:12px}
 .navsep{color:var(--line)}
 .entry{border:1px solid var(--line);border-radius:6px;margin:10px 0;overflow:hidden}
 .entry-h{padding:6px 10px;font-size:13px;background:var(--panel);border-bottom:1px solid var(--line)}
 .entry pre{margin:0;padding:10px;white-space:pre-wrap;font-size:12px}
 .note.warn{border-left:3px solid var(--accent);padding-left:10px}
 nav .brand{font-weight:600;margin-right:8px}
 main{max-width:1100px;margin:0 auto;padding:22px 20px 60px}
 h1{font-size:20px;margin:0 0 4px} h2{font-size:15px;margin:26px 0 8px}
 .sub{color:var(--dim);font-size:13px;margin:0 0 18px}
 table{width:100%;border-collapse:collapse;background:#fff;
       border:1px solid var(--line);border-radius:6px;overflow:hidden}
 th,td{text-align:left;padding:8px 10px;border-bottom:1px solid var(--line);
       font-size:13px;vertical-align:top}
 th{background:#f6f5f2;font-weight:600;color:var(--dim);font-size:12px;
    text-transform:uppercase;letter-spacing:.04em}
 tr:last-child td{border-bottom:none}
 .cards{display:flex;gap:12px;flex-wrap:wrap;margin:0 0 8px}
 .card{background:#fff;border:1px solid var(--line);border-radius:6px;
       padding:12px 14px;min-width:120px}
 .card b{display:block;font-size:22px;font-weight:600}
 .card span{color:var(--dim);font-size:12px}
 .tag{display:inline-block;padding:1px 7px;border-radius:10px;font-size:11px;
      font-weight:600;letter-spacing:.02em}
 .sev-crit{background:#fde8e6;color:#8c2f26} .sev-warn{background:#fdf1dc;color:#8a5a12}
 .sev-info{background:#eaeef3;color:#3f5670}
 .sim{background:#efe6fa;color:#5b3d8a} .void{background:#eee;color:#666}
 .mono{font-family:ui-monospace,SFMono-Regular,Menlo,monospace;font-size:12px}
 .dim{color:var(--dim)} .because{color:var(--dim);font-size:12px;font-style:italic}
 button{font:inherit;font-size:12px;padding:4px 10px;border:1px solid var(--line);
        background:#fff;border-radius:4px;cursor:pointer}
 button.yes{border-color:#2f7a4f;color:#2f7a4f} button.no{border-color:#8c2f26;color:#8c2f26}
 form.inline{display:inline}
 .warn{background:#fdf1dc;border:1px solid #e8cf9a;padding:10px 12px;
       border-radius:6px;margin:0 0 16px;font-size:13px}
 .empty{color:var(--dim);padding:14px;background:#fff;border:1px solid var(--line);
        border-radius:6px;font-size:13px}
 code{background:#f2f1ee;padding:1px 4px;border-radius:3px;font-size:12px}
</style></head><body>
<header><nav>
 <span class="brand">ghost</span>
 <a href="/" {{if eq .Nav "home"}}class="on"{{end}}>overview</a>
 <a href="/approvals" {{if eq .Nav "approvals"}}class="on"{{end}}>approvals</a>
 <a href="/findings" {{if eq .Nav "findings"}}class="on"{{end}}>findings</a>
 <a href="/runs" {{if eq .Nav "runs"}}class="on"{{end}}>runs</a>
 <a href="/sensors" {{if eq .Nav "sensors"}}class="on"{{end}}>sensors</a>
 <a href="/wakings" {{if eq .Nav "wakings"}}class="on"{{end}}>wakings</a>
 <span class="navsep">|</span>
 <a href="/buddha" {{if eq .Nav "buddha"}}class="on"{{end}}>self</a>
 <a href="/diary" {{if eq .Nav "diary"}}class="on"{{end}}>diary</a>
 <a href="/memory" {{if eq .Nav "memory"}}class="on"{{end}}>memory</a>
 <a href="/mail" {{if eq .Nav "mail"}}class="on"{{end}}>mail</a>
</nav></header><main>
{{end}}

{{define "foot"}}</main></body></html>{{end}}

{{define "index"}}{{template "head" .}}
<h1>What the ghost is up to</h1>
<p class="sub">Last delivered run {{.LastRun}}. Database <span class="mono">{{.DB}}</span>.</p>
{{if .Stale}}<div class="warn"><b>No recent run.</b> The last delivered run is older than twice
the schedule interval. Is the scheduled task still registered?
<code>ghost schedule status</code></div>{{end}}
{{if .Pending}}<div class="warn"><b>{{len .Pending}} proposal(s) waiting on you.</b>
<a href="/approvals">Review them</a>.</div>{{end}}
<div class="cards">
 <div class="card"><b>{{.Stats.Runs}}</b><span>runs</span></div>
 <div class="card"><b>{{.Stats.Readings}}</b><span>readings</span></div>
 <div class="card"><b>{{.Stats.Findings}}</b><span>findings</span></div>
 <div class="card"><b>{{.Stats.Letters}}</b><span>letters</span></div>
 <div class="card"><b>{{len .Pending}}</b><span>awaiting approval</span></div>
</div>
{{if .Failing}}<h2>Sensors failing right now</h2>
<table><tr><th>sensor</th><th>readings</th><th>failures</th><th>last seen</th></tr>
{{range .Failing}}<tr><td class="mono">{{.Sensor}}</td><td>{{.Readings}}</td>
<td>{{.Failures}}</td><td class="dim">{{shortTime .LastSeen}}</td></tr>{{end}}</table>
<p class="sub">A failing sensor is not necessarily a failing machine -- Docker being
switched off is an environment fact, and the ghost still delivers.</p>{{end}}
<h2>Recent findings</h2>
{{if .Findings}}<table><tr><th>when</th><th>sensor</th><th>severity</th><th>finding</th></tr>
{{range .Findings}}<tr>
 <td class="dim">{{shortTime .CreatedAt}}</td>
 <td class="mono">{{.Sensor}}</td>
 <td><span class="tag {{sevClass .Severity}}">{{.Severity}}</span>
     {{if eq .Trigger "sim"}}<span class="tag sim">sim</span>{{end}}
     {{if .Voided}}<span class="tag void">void</span>{{end}}</td>
 <td>{{.Body}}{{if .Because}}<div class="because">{{.Because}}</div>{{end}}</td>
</tr>{{end}}</table>{{else}}<div class="empty">No findings yet. Run <code>ghost run --once</code>.</div>{{end}}
<h2>Recent runs</h2>
<table><tr><th>run</th><th>trigger</th><th>outcome</th><th>readings</th><th>findings</th><th>started</th></tr>
{{range .Runs}}<tr>
 <td class="mono">{{short 22 .RunID}}</td>
 <td>{{if eq .Trigger "sim"}}<span class="tag sim">sim</span>{{else}}{{.Trigger}}{{end}}</td>
 <td>{{.Outcome}}</td><td>{{.Readings}}</td><td>{{.Findings}}</td>
 <td class="dim">{{shortTime .StartedAt}}</td>
</tr>{{end}}</table>
{{template "foot"}}{{end}}

{{define "approvals"}}{{template "head" .}}
<h1>Approvals</h1>
<p class="sub">Approving records a decision. It does <b>not</b> run anything: the ghost
re-checks its compiled-in allowlist at execution time, so an action that is
permanently yours stays yours even when approved here.</p>
<p class="sub">{{if .All}}<a href="/approvals">show pending only</a>{{else}}<a href="/approvals?state=all">show all, including decided</a>{{end}}</p>
{{if .Rows}}
{{range .Rows}}
<table style="margin-bottom:14px">
 <tr><th style="width:130px">proposal {{.ID}}</th>
     <td><code>{{.Action}}</code> <span class="dim">({{.Kind}})</span>
         {{if .Decision}}<span class="tag sev-info">{{.Decision}}</span>{{end}}</td></tr>
 {{if .Sensor}}<tr><th>finding</th><td><span class="tag {{sevClass .Severity}}">{{.Severity}}</span>
     <span class="mono">{{.Sensor}}</span> &mdash; {{.FindingTxt}}</td></tr>{{end}}
 <tr><th>rationale</th><td>{{.Rationale}}</td></tr>
 {{if ne .Params "{}"}}<tr><th>params</th><td class="mono">{{.Params}}</td></tr>{{end}}
 <tr><th>created</th><td class="dim">{{shortTime .CreatedAt}}{{if .ExpiresAt}} &middot; expires {{shortTime .ExpiresAt}}{{end}}</td></tr>
 <tr><th>decide</th><td>
  <form class="inline" method="post" action="/api/decide">
   <input type="hidden" name="id" value="{{.ID}}">
   <input type="hidden" name="rationale_hash" value="{{.Hash}}">
   <input type="hidden" name="back" value="{{$.Back}}">
   <button class="yes" name="decision" value="approved">approve</button>
   <button class="no" name="decision" value="rejected">reject</button>
   <button name="decision" value="deferred">defer</button>
  </form>
  {{if .Decision}}<form class="inline" method="post" action="/api/undecide">
   <input type="hidden" name="id" value="{{.ID}}">
   <input type="hidden" name="back" value="{{$.Back}}">
   <button>undecide</button></form>{{end}}
  <div class="dim" style="margin-top:6px;font-size:11px">
   decision carries hash <span class="mono">{{short 12 .Hash}}</span> &mdash;
   if the rationale changes before you click, the approval is refused rather than
   attached to text you did not read</div>
 </td></tr>
</table>
{{end}}
{{else}}<div class="empty">Nothing waiting. The ghost proposes things when a sensor
crosses a threshold and the runbook offers an action.</div>{{end}}
{{template "foot"}}{{end}}

{{define "findings"}}{{template "head" .}}
<h1>Findings</h1>
<p class="sub">Was it worth telling you? Your answer is the ground truth
<code>ghost signal report</code> uses &mdash; the ghost cannot grade itself.</p>
{{if .Findings}}<table>
<tr><th>when</th><th>sensor</th><th>sev</th><th>stance</th><th>response</th>
    <th>finding</th><th>worth it?</th></tr>
{{range .Findings}}<tr>
 <td class="dim">{{shortTime .CreatedAt}}</td>
 <td class="mono">{{.Sensor}}</td>
 <td><span class="tag {{sevClass .Severity}}">{{.Severity}}</span>
     {{if eq .Trigger "sim"}}<span class="tag sim">sim</span>{{end}}
     {{if .Voided}}<span class="tag void">void</span>{{end}}</td>
 <td class="mono dim">{{.Stance}}</td>
 <td class="mono dim">{{.Response}}</td>
 <td>{{.Body}}{{if .Because}}<div class="because">{{.Because}}</div>{{end}}</td>
 <td>{{if .Label}}<span class="tag sev-info">{{.Label}}</span>{{else}}
  <form class="inline" method="post" action="/api/label">
   <input type="hidden" name="id" value="{{.ID}}">
   <input type="hidden" name="back" value="{{$.Back}}">
   <button class="yes" name="mattered" value="yes">worth it</button>
   <button class="no" name="mattered" value="no">noise</button>
  </form>{{end}}</td>
</tr>{{end}}</table>{{else}}<div class="empty">No findings yet.</div>{{end}}
{{template "foot"}}{{end}}

{{define "runs"}}{{template "head" .}}
<h1>Runs</h1>
<p class="sub"><b>sim</b> marks a replayed fixture, not an observation.
<b>partial</b> means the letter went out but some sensor could not read.</p>
<table><tr><th>run</th><th>trigger</th><th>outcome</th><th>readings</th>
<th>findings</th><th>letters</th><th>void</th><th>started</th><th>note</th></tr>
{{range .Runs}}<tr>
 <td class="mono">{{short 24 .RunID}}</td>
 <td>{{if eq .Trigger "sim"}}<span class="tag sim">sim</span>{{else}}{{.Trigger}}{{end}}</td>
 <td>{{.Outcome}}</td><td>{{.Readings}}</td><td>{{.Findings}}</td>
 <td>{{.Letters}}</td><td>{{if .Voids}}<span class="tag void">{{.Voids}}</span>{{end}}</td>
 <td class="dim">{{shortTime .StartedAt}}</td>
 <td class="dim">{{short 60 .Note}}</td>
</tr>{{end}}</table>
{{template "foot"}}{{end}}

{{define "sensors"}}{{template "head" .}}
<h1>Sensors</h1>
<p class="sub">{{.ChartN}} disk samples over 30 days. Not smoothed: there are no
measurements between the points, and a smooth line would imply some.</p>
{{if .Chart}}{{.Chart}}{{else}}<div class="empty">Not enough disk history to chart yet.</div>{{end}}
<h2>Health</h2>
<table><tr><th>sensor</th><th>readings</th><th>failures</th><th>last read</th><th>last seen</th></tr>
{{range .Sensors}}<tr>
 <td class="mono">{{.Sensor}}</td><td>{{.Readings}}</td>
 <td>{{if .Failures}}<span class="tag sev-warn">{{.Failures}}</span>{{else}}0{{end}}</td>
 <td>{{if .LastOK}}ok{{else}}<span class="tag sev-warn">failed</span>{{end}}</td>
 <td class="dim">{{shortTime .LastSeen}}</td>
</tr>{{end}}</table>
{{template "foot"}}{{end}}

{{define "wakings"}}{{template "head" .}}
<h1>wakings</h1>
<p class="note">
A <b>waking</b> is a moment the bot was actually awake. A <b>run</b> is a
wake-up of the scheduler, and most runs are not wakings: a calm run reads
every sensor, consults the model <b>zero</b> times and sends nothing.
<br>
<b>{{len .Wakings}}</b> wakings against <b>{{.RunCount}}</b> runs. The gap is
the ghost choosing to stay quiet.
</p>
{{if .Stats}}
<p class="note">last 7 days, by outcome:
{{range $k, $v := .Stats}}<code>{{$k}}&times;{{$v}}</code> {{end}}
<br>
A refusal costs roughly 10 s, which is about what prompt caching saves over a
whole run &mdash; so retries, not tokens, are where the time goes.
</p>
{{end}}
<table>
<tr><th>when</th><th>sensor</th><th>run</th><th>prompt</th><th>attempts</th><th>took</th></tr>
{{range .Wakings}}
<tr>
 <td><a href="/waking/{{.ID}}">{{.Started.Format "01-02 15:04:05"}}</a></td>
 <td>{{.Sensor}}</td>
 <td class="dim">{{.RunID}}</td>
 <td class="dim">{{.Waking.Prompt | len}} B</td>
 <td>{{if .Retries}}<b>{{.Chain}}</b>{{else}}{{.Chain}}{{end}}</td>
 <td class="dim">{{.Duration}}</td>
</tr>
{{end}}
</table>
{{if not .Wakings}}<p class="note">No wakings recorded. Either nothing has
needed judging, or this is a fresh database.</p>{{end}}
{{template "foot" .}}{{end}}

{{define "waking"}}{{template "head" .}}
<h1>waking {{.W.ID}} &middot; {{.W.Sensor}}</h1>
<p class="note">
run <code>{{.W.RunID}}</code> &middot; model <code>{{.W.Model}}</code> &middot;
{{.W.Started.Format "2006-01-02 15:04:05"}} UTC &middot;
{{.W.Attempts}} attempt(s)
</p>

<h2>what the bot was told</h2>
<p class="note">
This is the prompt <b>as sent</b> &mdash; {{.PromptKB}} KB, already scrubbed and
already summarised. It is stored rather than the upstream sensor output,
because what matters is what the bot was given, not what a tool returned.
Shown in full: a truncated prompt cannot answer &ldquo;what did it
know?&rdquo;, which is the only question this page exists to answer.
</p>
<pre class="prompt">{{.W.Prompt}}</pre>

<h2>what the bot said</h2>
<p class="note">
Every attempt, <b>including the refused ones</b>, verbatim and before
validation. A cleaned-up transcript cannot show why something was refused.
</p>
{{range .Utterances}}
<div class="utt {{if .Accepted}}ok{{else}}bad{{end}}">
 <div class="utt-h">attempt {{.Attempt}} &middot; {{.Label}}
  <span class="dim">&middot; {{.OutTok}} tok out{{if .GenTokS}} &middot; {{printf "%.1f" .GenTokS}} tok/s{{end}}</span>
 </div>
 <pre>{{if .Raw}}{{.Raw}}{{else}}(nothing returned){{end}}</pre>
</div>
{{end}}

<h2>the grammar in force</h2>
<p class="note">
The grammar is half of what constrains the answer, so a transcript without it
cannot explain why the answer looks as it does.
</p>
<pre class="dim">{{.W.Grammar}}</pre>
{{template "foot" .}}{{end}}

{{define "buddha"}}{{template "head" .}}
<h1>self</h1>
{{if .Missing}}
<p class="note">
No <code>buddha_nature.md</code> yet at <code>{{.Path}}</code>.
<br><br>
<b>Note that nothing reads it yet in any case</b> &mdash; the judging prompt is
compiled in. Creating the file is safe and changes no behaviour; see the
pending decision in <code>TODO.md</code>.
<br><br>
The repository carries <code>BUDDHA_NATURE.template.md</code> with
placeholders. The live copy is deliberately NOT in the repository: it
accumulates specifics about a real machine and a real household, and the
repository is public. Copy the template there and edit it.
</p>
{{else}}
<p class="note warn">
<b>This file is not currently read by the judging prompt.</b> The system prompt
is compiled in, so what you see below affects nothing yet.
<br><br>
That is a pending decision rather than an oversight. Wiring it in would add
roughly 700 tokens to a 2048-token context, where the sensor prompts already
run 470&ndash;570 &mdash; which fits. The real objection is different: the echo
and repetition problems were fixed by taking text <i>out</i> of prompts, on the
finding that every token in a prompt is a candidate for the output. Adding 700
tokens of identity prose runs directly against that, and the first sign of
trouble would be letters that quote the ghost's self-description back at the
operator.
</p>
<p class="note">
<code>{{.Path}}</code> &middot; {{.Bytes}} bytes, roughly {{.AboutTok}} tokens.
The spec budgets 600&ndash;800: a self elaborate enough to crowd out the task is
a design failure, not a richer identity.
</p>
<pre class="prompt">{{.Text}}</pre>
{{end}}
{{template "foot" .}}{{end}}

{{define "diary"}}{{template "head" .}}
<h1>diary</h1>
<p class="note">
<code>{{.Path}}</code> &middot; append-only, never trimmed.
<br>
Written <b>as the day happens</b>, never at exit: an entry owed at shutdown is
an entry lost to a power cut, and it would give the ghost a reason to want to
finish before being stopped. A calm day writes nothing &mdash; &ldquo;19 sensors
were fine&rdquo; is not something that happened to the machine.
</p>
{{if not .Entries}}<p class="note">Nothing recorded yet.</p>{{end}}
{{range .Entries}}
<div class="entry">
 <div class="entry-h">{{if .At.IsZero}}(undated){{else}}{{.At.Format "2006-01-02 15:04"}} UTC{{end}}</div>
 <pre>{{.Body}}</pre>
</div>
{{end}}
{{template "foot" .}}{{end}}

{{define "memory"}}{{template "head" .}}
<h1>memory</h1>
<p class="note">
A memory here is something that <b>changes future behaviour</b> &mdash; not the
machine's past, which is on <a href="/runs">runs</a>, and not the ghost's own
narration, which is on <a href="/diary">diary</a>.
<br><br>
<b>labels</b> are the operator saying a finding mattered or did not, which moves
the thresholds and the priors.
<b>decisions</b> are proposals approved, declined or deferred &mdash; standing
instruction about what may happen again.
<b>suggestions</b> are things already offered, which must not be offered again
until the cooldown expires.
<br><br>
All three come from the existing append-only tables. There is no separate
memory file, deliberately: &ldquo;what does it remember&rdquo; should be
answerable from what actually constrains it, not from a second store that could
disagree.
{{range $k, $v := .Counts}} <code>{{$k}}&times;{{$v}}</code>{{end}}
</p>
<table>
<tr><th>when</th><th>kind</th><th>what</th><th>who</th></tr>
{{range .Memories}}
<tr>
 <td class="dim">{{.When.Format "01-02 15:04"}}</td>
 <td>{{.Kind}}</td>
 <td>{{.What}}</td>
 <td class="dim">{{.Who}}</td>
</tr>
{{end}}
</table>
{{if not .Memories}}<p class="note">Nothing remembered yet. Label a finding or
decide a proposal and it appears here.</p>{{end}}
{{template "foot" .}}{{end}}

{{define "mail"}}{{template "head" .}}
<h1>mail</h1>
<p class="note">
<code>{{.Dir}}</code> &middot; read-only, newest first, no threading and no
search. Thunderbird reads the same Maildir and does all of that better; a
second writer to one spool is how a Maildir gets corrupted.
</p>
{{range .Letters}}
<div class="entry">
 <div class="entry-h">{{.Date.Format "2006-01-02 15:04"}} &middot;
  <b>{{.Subject}}</b> <span class="dim">&middot; {{.Folder}}</span></div>
 <pre>{{.Body}}</pre>
</div>
{{end}}
{{if not .Letters}}<p class="note">No letters. Either nothing has needed saying,
or the Maildir is elsewhere.</p>{{end}}
{{template "foot" .}}{{end}}
`
