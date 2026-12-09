# S16 — the admin site moves to Angular

PI1. Planned 2026-12-09.

## Why

S5 specified "Angular frontend, standalone components, no SSR". The S5 build
(b58e344) shipped Go `html/template` with no JavaScript instead, and the change
was never written down; its reasoning survives only in a `templates.go`
comment. The operator wants Angular back, for two reasons:

> I need to be getting continued experience with angular, if only as the
> manager of an LLM doing the angular.

> it is too easy to create a ball of mud with a server side UI where the
> controllers have html, javascript, go, sql all mixed together.

The mud was real by S14. `templates.go` was one 524-line Go string of CSS, HTML
and template logic, and handlers built untyped `map[string]any`. The work is
being done now, before the endpoints multiply.

## Decisions (operator, 2026-12-09)

| Question | Decision |
|---|---|
| Migration | **Strangler.** Angular serves `/`; the Go pages move to `/classic/` and are deleted page by page as each Angular page reaches parity. All are gone by the end of the sprint. |
| Markdown and conversation map | **Stay in Go.** The API returns rendered fields (`*Html` for Markdown, `mapSvg` for the map) next to the raw text. *Amended after step 5:* the run's map is still Go's SVG, but a waking's map is now drawn by Angular from the parts Go splits and labels (`convo.go`), because it has to be clickable. Go still decides every label, and no model text is drawn. |
| Build output | **Not committed.** `make build` builds the UI into `src/internal/web/webui/dist`, then embeds it in `ghost.exe`. A Go-only build serves a placeholder page saying `make build`. |
| Timing | **Next**, before S7. |

## What the no-JS design protected, and how it stays protected

| Property | Before (no JS) | After (Angular) |
|---|---|---|
| Nothing runs that we didn't ship | CSP `default-src 'none'` | CSP `script-src 'self'`; no inline script, no `eval` (AOT build). Critical-CSS inlining off, because it needs inline handlers. Trusted Types where Angular supports them. |
| Write surface is three endpoints | visible in the HTML forms | a Go test over the routes; Angular has one `ApiService`, and it is the only place a write is made |
| Cross-site writes | **not handled** (bug, fixed 2026-12-09) | `crossSite()` checks Sec-Fetch-Site and Origin; JSON writes also need a custom header, which a cross-site form cannot send |
| Model text can't run | `html/template` escaping | Go escapes as before, and Angular's sanitizer cleans every `*Html` field again. Only `mapSvg` uses the bypass (one pipe), and the map never contains model text (`TestWakingPageHasMapMarkdownAndRaw`). |
| Loopback only | 127.0.0.1 bind | unchanged; `ng serve` is pinned to `--host 127.0.0.1` |
| No telemetry (rule 5) | n/a | Angular CLI analytics disabled in `angular.json` and the environment |

## Shape

- **`ui/`** at the repo root: Angular 22, standalone components, signals,
  routing and no SSR. Tests use Vitest, the Angular default.
- **`src/internal/web`** becomes a typed JSON API, `/api/v1/...`, with one Go
  struct per response and no `map[string]any`.
- **`cmd/tsgen`** is a small stdlib generator that writes the TypeScript
  interfaces (`ui/src/app/api/types.ts`) from those structs.
  `make check` fails if the generated file is stale, so the contract can't
  drift silently.
- **The embedded build** is served from `/` with an SPA fallback to
  `index.html`; `/api/` and `/classic/` are excluded.
- **Make targets:** `make ui` (npm ci + ng build), `make ui-dev` (ng serve on
  127.0.0.1, proxying `/api` to the Go site), `make build` (ui, then Go).

## Order

1. **Typed API** for every page, with generated TS types. The classic pages keep
   working.
2. **Angular shell:** nav, shell strip, realm banner, the raw-text dialog, the
   SVG-trust pipe.
3. **Pages in order of use:** overview, wakings, waking, run, diary, mail,
   tasks, findings, runs, sensors, approvals (the write paths last), memory,
   self.
4. **Delete** each `/classic/` page as its Angular page passes the same test
   assertions. Finally delete `templates.go`.

## Progress

- [x] **1. Typed API** (d298bd4): fourteen `/api/v1/` reads, JSON writes behind
  `X-Ghost-Write`, `cmd/tsgen`, `make types-check`.
- [x] **2. Scaffold** (62f9e39): Angular 22.3.2, exact pins, analytics off,
  install scripts denied.
- [x] **3. Shell**: the app at `/`, embedded; classic pages at `/classic/`;
  unported routes fall through to their classic page; the CSP admits our own
  scripts only, under Trusted Types; nav, shell strip, canary banner,
  raw popup, the `goMap` pipe; **the overview is ported**. The UI's safety rules
  are Go tests (`src/ui_rules_test.go`): only `goMap` may bypass the sanitizer,
  and only `api.ts` may make requests.
- [x] **4. Pages**: all twelve ported. Every page loaded in headless Edge on
  production data with no CSP or Trusted Types violation; the Go-drawn maps
  and Go-rendered Markdown display, and Angular sanitises the Markdown a
  second time (`waking.spec.ts` feeds it a script and an `onerror`). The
  writes send the displayed rationale hash and show the server's refusal
  (`approvals.spec.ts`). The disk chart gained a hover value per point and a
  "show the numbers" table.
- [x] **5. Delete**: `templates.go`, `pages.go`, `self.go` and every
  `/classic/` route are gone, with the unversioned `/api/health|runs|findings|
  sensors|proposals|series` reads nobody called. The three writes now take
  JSON only (415 for a form; `TestFormWritesAreRefused`), since a form is what
  a hostile page can submit. An unknown route is a "no such page" page.
  Porting the tests found one that had never tested anything: the waking
  page's `<table class="kv">` assertion matched the page's own stylesheet.

- [x] **6. The conversation map** (operator, after step 4: "We are still missing
  a conversation map. The DAG is the DAG, it is a collection of several
  conversations"). Go splits each stored prompt into the parts it was built
  from: system prompt, charter, memory, record, task, tools
  (`internal/web/convo.go`, on the headings the builders export, so the split
  cannot drift from the prompt). A waking page opens with a strip of those
  parts, sized by bytes, then each attempt, then what came of it; every block
  jumps to its text, and the parts that repeat every waking start folded.
  **Zombies**, bots given a task and no charter or diary, are flagged on the
  waking, the wakings list and the run map. On 2026-12-09 every perception
  waking is one: only reflection gets a self.

## Done when

- Every page is served by Angular, and `templates.go` is gone.
- `go vet`, `go test`, `ng test` and `ng build` pass, and the TS types are
  current.
- The CSP has no `unsafe-eval` and no inline script; the write-route test
  passes.
- `make build` from a clean clone produces a working `ghost.exe`.

## Costs, honestly

- About 300 MB of `node_modules` on E:, and 1–2 minutes and about 1.5 GB of RAM
  per production build on this laptop. LLM iterations are slower than with Go
  templates, because of the TypeScript compile.
- **A supply chain.** `package-lock.json` is committed, `npm ci` only, and
  versions are pinned.
