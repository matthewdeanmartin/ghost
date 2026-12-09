package web

// pages holds every template. One string, so the binary is self-contained and
// there is no asset path to get wrong at 3am.
//
// THE CLASSIC PAGES, served under /classic/ and retiring one by one as the
// Angular UI (ui/, S16) reaches parity; this file is deleted when the last one
// goes. They have no JavaScript: every action is a form POST to one of the
// three write endpoints. Since S16 the CSP admits the site's own scripts
// (see CSP in server.go); these pages simply don't use any.
const pages = `
{{define "head"}}<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<title>ghost - {{.Nav}}</title>
<meta name="viewport" content="width=device-width,initial-scale=1">
<style>
 :root{--ink:#1a1a18;--dim:#6b6b66;--line:#e2e0db;--bg:#fbfbfa;--accent:#3b6ea5;--panel:#f3f2ef}
 *{box-sizing:border-box}
 body{margin:0;background:var(--bg);color:var(--ink);
      font:15px/1.5 ui-sans-serif,system-ui,-apple-system,Segoe UI,sans-serif}
 header{border-bottom:1px solid var(--line);background:#fff}
 nav{max-width:1100px;margin:0 auto;padding:12px 20px;display:flex;gap:18px;align-items:baseline}
 nav a{color:var(--dim);text-decoration:none;font-size:14px}
 nav a.on{color:var(--ink);font-weight:600;box-shadow:inset 0 -2px 0 var(--accent)}
 .md{font-size:14px;line-height:1.5;overflow-wrap:anywhere}
 .md pre{white-space:pre;overflow-x:auto;background:var(--panel);padding:6px 10px;border-radius:4px;font-size:12px;margin:6px 0}
 .md h3,.md h4,.md h5,.md h6{margin:14px 0 4px;font-size:15px}
 .md blockquote{border-left:3px solid var(--line);margin:6px 0;padding-left:10px;color:var(--dim)}
 table.kv{border:0;margin:4px 0} table.kv th{text-align:left;font-weight:normal;color:var(--dim);padding:3px 14px 3px 0;vertical-align:top;white-space:nowrap;border:0} table.kv td{padding:3px 0;border:0}
 .mapwrap{overflow-x:auto;border:1px solid var(--line);border-radius:6px;background:#fff;padding:6px;margin:8px 0 6px}
 .convmap text{font:12px system-ui,sans-serif;fill:var(--ink)} .convmap .nh{font-weight:600} .convmap .el{fill:var(--dim);font-size:11px}
 .convmap rect{stroke-width:1.2} .convmap .n-go{fill:#e6eef7;stroke:#7d9cc4} .convmap .n-ok{fill:#e4f2e3;stroke:#6aa463}
 .convmap .n-bad{fill:#fbefdc;stroke:#c99a4b} .convmap .n-void{fill:#f1f1ef;stroke:#9a9a95;stroke-dasharray:4 3} .convmap .n-out{fill:#fff;stroke:#1a1a18}
 .convmap a:hover rect{stroke-width:2.4}
 .legend{font-size:12px;color:var(--dim)} .legend i{display:inline-block;width:11px;height:11px;border-radius:3px;vertical-align:-1px;margin:0 4px 0 10px;border:1px solid}
 details.raw{float:right;font-size:12px;margin-left:10px}
 details.raw>summary{cursor:pointer;color:var(--dim);list-style:none;user-select:none}
 details.raw>summary::-webkit-details-marker{display:none}
 details.raw[open]>summary{position:fixed;top:calc(6vh - 14px);right:5vw;z-index:31;background:var(--ink);color:#fff;padding:4px 12px;border-radius:4px}
 details.raw[open]>summary::after{content:" \2014  close"}
 details.raw .rawbox{display:none}
 details.raw[open] .rawbox{display:block;position:fixed;top:6vh;bottom:6vh;left:5vw;right:5vw;z-index:30;background:#fff;border:1px solid var(--line);box-shadow:0 10px 50px rgba(0,0,0,.35);overflow:auto;padding:22px 18px 18px}
 .rawbox pre{white-space:pre-wrap;margin:0;font-size:12px}
 .rawbox .rawnote{color:var(--dim);font-size:12px;margin:0 0 8px}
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
 .canary{background:#7a4b00;color:#fff;padding:8px 20px;font-size:14px;text-align:center}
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
 .shell{max-width:1100px;margin:0 auto;padding:6px 20px 8px;font-size:12px;color:var(--dim);
        display:flex;gap:16px;flex-wrap:wrap;align-items:baseline}
 .shell b{color:var(--ink);font-weight:600}
 .shell .bad{color:#8c2f26;font-weight:600}
 .by{font-size:11px;color:var(--dim);white-space:nowrap}
 .by a{color:var(--dim)}
 .go{display:inline-block;padding:0 6px;border-radius:8px;font-size:10px;background:#eef3ea;color:#3d5a2e}
 .llm{display:inline-block;padding:0 6px;border-radius:8px;font-size:10px;background:#efe6fa;color:#5b3d8a}
</style></head><body>
<header><nav>
 <span class="brand">ghost <span class="dim" style="font-weight:normal">classic</span></span>
 <a href="/">&larr; new UI</a> <span class="navsep">|</span>
 <a href="/classic/" {{if eq .Nav "home"}}class="on"{{end}}>overview</a>
 <a href="/classic/approvals" {{if eq .Nav "approvals"}}class="on"{{end}}>approvals</a>
 <a href="/classic/findings" {{if eq .Nav "findings"}}class="on"{{end}}>findings</a>
 <a href="/classic/runs" {{if eq .Nav "runs"}}class="on"{{end}}>runs</a>
 <a href="/classic/sensors" {{if eq .Nav "sensors"}}class="on"{{end}}>sensors</a>
 <a href="/classic/wakings" {{if eq .Nav "wakings"}}class="on"{{end}}>wakings</a>
 <a href="/classic/tasks" {{if eq .Nav "tasks"}}class="on"{{end}}>tasks</a>
 <span class="navsep">|</span>
 <a href="/classic/buddha" {{if eq .Nav "buddha"}}class="on"{{end}}>self</a>
 <a href="/classic/diary" {{if eq .Nav "diary"}}class="on"{{end}}>diary</a>
 <a href="/classic/memory" {{if eq .Nav "memory"}}class="on"{{end}}>memory</a>
 <a href="/classic/mail" {{if eq .Nav "mail"}}class="on"{{end}}>mail</a>
</nav>
{{if .Canary}}<div class="canary">CANARY &mdash; a test avatar. Its record, diary and mail are
disposable and never reach production. The production ghost is at <b>https://ghost.local/</b>.</div>{{end}}
{{with .Shell}}<div class="shell" title="asked of the model server live, not read from config">
 <span>in the shell now:
 {{if .Up}}<b>{{.Loaded}}</b>{{if .Ctx}} &middot; ctx {{.Ctx}}{{end}}
 {{else}}<span class="bad">model server not answering</span>{{end}}</span>
 {{if .Mismatch}}<span class="bad">config expects {{.Configured}}: findings are labelled with what is actually loaded</span>{{end}}
 <span>voice <b>{{.Voice}}</b>{{if not .VoiceOK}} <span class="bad">(unknown: runs will refuse to start)</span>{{end}}</span>
 <span>temperature by attempt <b>{{.Ladder}}</b></span>
 <span>max out {{.MaxTokens}} tok</span>
 <span>reflection {{if .Reflection}}<b>on</b>{{else}}off{{end}}</span>
 {{if .LastRunModel}}{{if or (ne .LastRunModel .Loaded) (ne .LastRunVoice .Voice)}}<span class="bad">last run used {{.LastRunModel}} / {{.LastRunVoice}}</span>{{end}}{{end}}
</div>{{end}}
</header><main>
{{end}}

{{define "by"}}{{if .Model}}<span class="by"><span class="llm">model</span>
 {{if .WakingID}}<a href="/classic/waking/{{.WakingID}}">{{.Model}}</a>{{else}}{{.Model}}{{end}}
 <br>t={{printf "%.2f" .Temp}}{{if gt .Attempt 1}}, try {{.Attempt}}{{end}}{{if .Voice}} &middot; {{.Voice}}{{end}}
 <br><span class="go">go</span> severity</span>{{else}}<span class="go">go</span>{{end}}{{end}}

{{define "foot"}}</main></body></html>{{end}}

{{define "index"}}{{template "head" .}}
<h1>What the ghost is up to</h1>
<p class="sub">Last delivered run {{.LastRun}}. Database <span class="mono">{{.DB}}</span>.</p>
{{if .Stale}}<div class="warn"><b>No recent run.</b> The last delivered run is older than twice
the schedule interval. Is the scheduled task still registered?
<code>ghost schedule status</code></div>{{end}}
{{if .Pending}}<div class="warn"><b>{{len .Pending}} proposal(s) waiting on you.</b>
<a href="/classic/approvals">Review them</a>.</div>{{end}}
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
{{if .Findings}}<table><tr><th>when</th><th>sensor</th><th>severity</th><th>finding</th><th>written by</th></tr>
{{range .Findings}}<tr>
 <td class="dim">{{shortTime .CreatedAt}}</td>
 <td class="mono">{{.Sensor}}</td>
 <td><span class="tag {{sevClass .Severity}}">{{.Severity}}</span>
     {{if eq .Trigger "sim"}}<span class="tag sim">sim</span>{{end}}
     {{if .Voided}}<span class="tag void">void</span>{{end}}</td>
 <td>{{.Body}}{{if .Because}}<div class="because">{{.Because}}</div>{{end}}</td>
 <td>{{template "by" .}}</td>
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
<p class="sub">{{if .All}}<a href="/classic/approvals">show pending only</a>{{else}}<a href="/classic/approvals?state=all">show all, including decided</a>{{end}}</p>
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
<p class="sub"><span class="llm">model</span> marks words a model wrote, with the
temperature it was sampled at; open it to read the whole conversation.
<span class="go">go</span> marks what code decided: <b>every severity</b>, stance and count
is Go's, even on a row whose words are the model's.</p>
{{if .Findings}}<table>
<tr><th>when</th><th>sensor</th><th>sev</th><th>stance</th><th>response</th>
    <th>finding</th><th>written by</th><th>worth it?</th></tr>
{{range .Findings}}<tr>
 <td class="dim">{{shortTime .CreatedAt}}</td>
 <td class="mono">{{.Sensor}}</td>
 <td><span class="tag {{sevClass .Severity}}">{{.Severity}}</span>
     {{if eq .Trigger "sim"}}<span class="tag sim">sim</span>{{end}}
     {{if .Voided}}<span class="tag void">void</span>{{end}}</td>
 <td class="mono dim">{{.Stance}}</td>
 <td class="mono dim">{{.Response}}</td>
 <td>{{.Body}}{{if .Because}}<div class="because">{{.Because}}</div>{{end}}</td>
 <td>{{template "by" .}}</td>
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
<th>findings</th><th>letters</th><th>void</th><th>model / voice</th><th>started</th><th>note</th></tr>
{{range .Runs}}<tr>
 <td class="mono"><a href="/classic/run/{{.RunID}}">{{short 24 .RunID}}</a></td>
 <td>{{if eq .Trigger "sim"}}<span class="tag sim">sim</span>{{else}}{{.Trigger}}{{end}}</td>
 <td>{{.Outcome}}</td><td>{{.Readings}}</td><td>{{.Findings}}</td>
 <td>{{.Letters}}</td><td>{{if .Voids}}<span class="tag void">{{.Voids}}</span>{{end}}</td>
 <td class="by">{{if .Model}}{{.Model}}<br>{{.Voice}}{{else}}&mdash;{{end}}</td>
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

{{define "legend"}}<p class="legend">who wrote each box:
<i style="background:#e6eef7;border-color:#7d9cc4"></i>Go
<i style="background:#e4f2e3;border-color:#6aa463"></i>the model, accepted
<i style="background:#fbefdc;border-color:#c99a4b"></i>the model, refused
<i style="background:#f1f1ef;border-color:#9a9a95"></i>nothing returned
<i style="background:#fff;border-color:#1a1a18"></i>what came of it.
Labels are Go's; no model text is drawn here.</p>{{end}}

{{define "run"}}{{template "head" .}}
<h1>run {{.M.Run.RunID}}</h1>
<p class="note">{{.M.Run.Trigger}} &middot; {{.M.Run.Outcome}} &middot; started {{shortTime .M.Run.StartedAt}}
{{if .M.Run.Model}}&middot; model <code>{{.M.Run.Model}}</code>{{end}}{{if .M.Run.Voice}} &middot; voice <code>{{.M.Run.Voice}}</code>{{end}}</p>
<div class="mapwrap">{{.Map}}</div>
{{template "legend"}}
<p class="note">Click a box to read that conversation in full.</p>
<h2>wakings</h2>
<table><tr><th>waking</th><th>sensor</th><th>attempts</th></tr>
{{range .M.Wakings}}<tr><td><a href="/classic/waking/{{.ID}}">{{.ID}}</a></td><td>{{.Sensor}}</td><td>{{len .Attempts}}</td></tr>{{end}}
</table>
{{if not .M.Wakings}}<p class="note">No conversations in this run: every sensor read clean, or the model was not needed.</p>{{end}}
{{template "foot" .}}{{end}}

{{define "raw"}}<details class="raw"><summary>raw text</summary><div class="rawbox"><p class="rawnote">Exactly as stored, before any rendering. This is the diagnostic view.</p><pre>{{.}}</pre></div></details>{{end}}

{{define "tasks"}}{{template "head" .}}
<h1>tasks</h1>
<p class="sub">The ghost's own service. Every value here was read by Go
{{if .Reading.Sensor}}at {{.Reading.TakenAt.Local.Format "Jan 2 15:04"}}, and is re-read every 5 minutes{{end}}.
Nothing on this page was written by a model.</p>
{{if not .Reading.Sensor}}<div class="empty">Not read yet: the first check runs a few seconds after the site starts.</div>
{{else if not .Reading.OK}}<div class="empty">The harness check failed: {{.Reading.Err}}</div>
{{else}}
{{if or .Crit .Warn}}<h2>Needs attention</h2><ul>
{{range .Crit}}<li><span class="tag sev-crit">critical</span> {{.}}</li>{{end}}
{{range .Warn}}<li><span class="tag sev-warn">warning</span> {{.}}</li>{{end}}
</ul>{{else}}<p>All healthy.</p>{{end}}

<h2>Scheduled and logon tasks</h2>
<table><tr><th>task</th><th>state</th><th>last run</th><th>last result</th><th>next run</th></tr>
{{range .P.Tasks}}<tr>
 <td class="mono">{{.Name}}</td>
 <td>{{if .Registered}}{{.Status}}{{else}}<span class="tag sev-warn">not registered</span>{{end}}</td>
 <td class="dim">{{.LastRun}}</td>
 <td>{{if or (eq .Verdict "ok") (eq .Verdict "running") (eq .Verdict "ok (partial run)")}}{{.Verdict}}{{else}}<span class="tag sev-warn">{{.Verdict}}</span>{{end}}</td>
 <td class="dim">{{.NextRun}}</td>
</tr>{{end}}</table>
<p class="note"><b>Ghost</b> wakes the production ghost every {{.P.EveryHours}} hours
(<code>ghost run --prod</code>). <b>Ghost admin site</b> starts this site at logon and
re-checks every 5 minutes, starting it again if it has died. <b>Ghost model server</b>
starts llama-server on the NVIDIA card at logon. All three run as you, unelevated,
only while you are logged on. Install, inspect or remove them with
<code>ghost schedule install|status|remove</code>; read the exact XML first with
<code>ghost schedule xml</code>.</p>

<h2>Record and logs</h2>
<table><tr><th>what</th><th>size</th><th></th></tr>
<tr><td>database</td><td>{{printf "%.1f" .P.DBMB}} MB</td><td>{{if eq .P.DBCheck "ok"}}integrity ok{{else}}<span class="tag sev-crit">{{.P.DBCheck}}</span>{{end}}</td></tr>
<tr><td>write-ahead log</td><td>{{printf "%.1f" .P.WALMB}} MB</td><td class="dim">warns above 256 MB</td></tr>
{{range .P.Logs}}<tr><td class="mono">{{.Name}}</td><td>{{if .Exists}}{{printf "%.1f" .MB}} MB{{else}}<span class="dim">absent</span>{{end}}</td><td class="dim">warns above 512 MB</td></tr>{{end}}
<tr><td>last scheduled run</td><td>{{if lt .P.LastScheduledAgeH 0.0}}<span class="dim">none yet</span>{{else}}{{printf "%.1f" .P.LastScheduledAgeH}} h ago{{end}}</td><td class="dim">{{.P.LastScheduledStatus}}</td></tr>
</table>
{{end}}

<h2>This site</h2>
<table>
<tr><td>address</td><td class="mono">{{.Serve.URL}}</td></tr>
<tr><td>bound to</td><td>127.0.0.1 only: unreachable from any network, hotel Wi-Fi included</td></tr>
<tr><td>encryption</td><td>{{if .Serve.TLS}}HTTPS, certificate for {{.Serve.CertNames}}, {{.CertDays}} days left{{else}}<span class="tag sev-warn">plain HTTP</span> &mdash; run <code>ghost tls</code> for the steps{{end}}</td></tr>
<tr><td>who it answers</td><td>{{if .Serve.SameUser}}only programs running as the Windows user who runs the ghost. No prompt:
Windows says which process opened each connection. Other accounts, containers, WSL and services are refused.
It cannot tell your browser from other code running as you.{{else}}<span class="tag sev-warn">any local program</span>{{end}}</td></tr>
</table>
{{template "foot"}}{{end}}

{{define "wakings"}}{{template "head" .}}
<h1>wakings</h1>
<p class="note">
Each waking records a conversation. Open a <b>reflection</b> to read what Ghost
knew and what it wrote. A quiet run can have a diary entry and send no mail.
<br>Showing {{len .Wakings}} recent wakings across a history of {{.RunCount}} recent runs.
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
<tr><th>when</th><th>sensor</th><th>model</th><th>voice</th><th>run</th><th>prompt</th><th>attempts</th><th>took</th></tr>
{{range .Wakings}}
<tr>
 <td><a href="/classic/waking/{{.ID}}">{{.Started.Format "01-02 15:04:05"}}</a></td>
 <td>{{.Sensor}}</td>
 <td class="by">{{if .Model}}{{.Model}}{{else}}&mdash;{{end}}{{if and .Configured (ne .Configured .Model)}} <span class="tag sev-warn">config: {{.Configured}}</span>{{end}}</td>
 <td class="by">{{if .Voice}}{{.Voice}}{{else}}&mdash;{{end}}</td>
 <td class="dim"><a href="/classic/run/{{.RunID}}">{{.RunID}}</a></td>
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
run <code>{{.W.RunID}}</code> &middot; model <code>{{.W.Model}}</code>
{{if and .W.Configured (ne .W.Configured .W.Model)}}<span class="tag sev-warn">config expected {{.W.Configured}}</span>{{end}}
&middot; voice <code>{{if .W.Voice}}{{.W.Voice}}{{else}}unrecorded{{end}}</code> &middot;
{{.W.Started.Format "2006-01-02 15:04:05"}} UTC &middot;
{{.W.Attempts}} attempt(s)
</p>

<h2>map</h2>
<div class="mapwrap">{{.Map}}</div>
{{template "legend"}}
<p class="note">Part of <a href="/classic/run/{{.W.RunID}}">run {{.W.RunID}}</a>: the whole run's map is there.</p>

<h2>what the bot was told</h2>
<p class="note">
This is the prompt <b>as sent</b> &mdash; {{.PromptKB}} KB, already scrubbed and
already summarised. It is stored rather than the upstream sensor output,
because what matters is what the bot was given, not what a tool returned.
Shown in full: a truncated prompt cannot answer &ldquo;what did it
know?&rdquo;, which is the only question this page exists to answer.
</p>
<div class="md">{{template "raw" .W.Prompt}}{{md .W.Prompt}}</div>

<h2>what the bot said</h2>
<p class="note">
Every attempt, <b>including the refused ones</b>, verbatim and before
validation. A cleaned-up transcript cannot show why something was refused.
</p>
{{range .Utterances}}
<div class="utt {{if .Accepted}}ok{{else}}bad{{end}}">
 <div class="utt-h">attempt {{.Attempt}} &middot; t={{printf "%.2f" .Temp}} &middot; {{.Label}}
  <span class="dim">&middot; {{.PromptTok}} tok in &middot; {{.OutTok}} tok out{{if .GenTokS}} &middot; {{printf "%.1f" .GenTokS}} tok/s{{end}}</span>
 </div>
 <div class="md" style="padding:6px 10px">{{if .Raw}}{{template "raw" .Raw}}{{pretty .Raw}}{{else}}<span class="dim">(nothing returned)</span>{{end}}</div>
</div>
{{end}}

{{if .W.Grammar}}<h2>the grammar in force</h2>
<p class="note">
The grammar is half of what constrains the answer, so a transcript without it
cannot explain why the answer looks as it does.
</p>
<details class="raw" style="float:none"><summary>show the grammar</summary><div class="rawbox"><p class="rawnote">GBNF, as sent to the model server.</p><pre>{{.W.Grammar}}</pre></div></details>{{end}}
{{template "foot" .}}{{end}}

{{define "buddha"}}{{template "head" .}}
<h1>self</h1>
{{if .Missing}}
<p class="note">
No <code>buddha_nature.md</code> yet at <code>{{.Path}}</code>.
<br><br>
Copy the repository's BUDDHA_NATURE.template.md here to give reflection a charter.
</p>
{{else}}
<p class="note">Ghost reads this charter when it reflects on a run.
<code>{{.Path}}</code> &middot; {{.Bytes}} bytes.</p>
<div class="md">{{template "raw" .Text}}{{md .Text}}</div>
{{end}}
{{template "foot" .}}{{end}}

{{define "diary"}}{{template "head" .}}
<h1>diary</h1>
<p class="note">
<code>{{.Path}}</code> &middot; append-only, never trimmed.
<br>
Ghost writes for its next waking, including on quiet days. An entry starting
<b>Ghost (model, t=&hellip;)</b> was written by that model in reflection; one starting
<b>Go record</b> was written by code, when reflection was unavailable or disabled.
Entries starting just <b>Ghost:</b> predate bylines.
Read the context and reply in <a href="/classic/wakings">wakings</a>.
</p>
{{if not .Entries}}<p class="note">Nothing recorded yet.</p>{{end}}
{{range .Entries}}
<div class="entry">
 <div class="entry-h">{{if .At.IsZero}}(undated){{else}}{{.At.Format "2006-01-02 15:04"}} UTC{{end}}</div>
 <div class="md">{{template "raw" .Body}}{{md .Body}}</div>
</div>
{{end}}
{{template "foot" .}}{{end}}

{{define "memory"}}{{template "head" .}}
<h1>memory</h1>
<p class="note">
A memory here is something that <b>changes future behaviour</b> &mdash; not the
machine's past, which is on <a href="/classic/runs">runs</a>, and not the ghost's own
narration, which is on <a href="/classic/diary">diary</a>.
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
 <div class="md">{{template "raw" .Body}}{{md .Body}}</div>
</div>
{{end}}
{{if not .Letters}}<p class="note">No letters. Either nothing has needed saying,
or the Maildir is elsewhere.</p>{{end}}
{{template "foot" .}}{{end}}
`
