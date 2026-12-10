# S36 — navigation by module

UI side quest ([index](UI-SIDE-QUEST.md)). **For Astra.** Read the index's
"For the builder" section first.

## What to build

### 1. Two-level navigation

Replace the single row in `ui/src/app/app.html` / `app.ts` with:

- **Top row: the modules**, in this order, with these labels verbatim:
  `overview` · `ghost` · `workflows` · `observability` · `files` ·
  `docker` · `harness`. The brand `ghost` stays at the left as now.
- **Second row: the current module's pages**, shown only when the module
  has more than one page. A module link is active when the URL is under
  its path.
- Keep the canary banner and the shell strip exactly as they are (S38 moves
  the shell's detail to the Harness module; the strip stays).
- Define modules and pages as **data** in one file,
  `ui/src/app/modules.ts`, exported and used by both the nav and the
  routes, so a page cannot be in the nav without a route or the reverse:

```ts
export interface PageDef { path: string; label: string; }
export interface ModuleDef { path: string; label: string; pages: PageDef[]; }
```

### 2. Routes

| Module | Path | Page (component today) | Sub-nav label |
|---|---|---|---|
| overview | `/` | OverviewPage | — |
| ghost | `/ghost/diary` | DiaryPage | `diary` |
| | `/ghost/self` | SelfPage | `self` |
| | `/ghost/memory` | MemoryPage | `memory` |
| | `/ghost/mail` | MailPage | `mail` |
| workflows | `/work/approvals` | ApprovalsPage | `approvals` |
| | `/work/suggestions` | SuggestionsPage | `suggestions` |
| | `/work/runs` | RunsPage | `runs` |
| | `/work/runs/:id` | RunPage | (not in sub-nav) |
| | `/work/wakings` | WakingsPage | `wakings` |
| | `/work/wakings/:id` | WakingPage | (not in sub-nav) |
| observability | `/observe/findings` | FindingsPage | `findings` |
| | `/observe/sensors` | SensorsPage | `sensors` |
| files | `/files` | FilesPage (placeholder until S39) | — |
| docker | `/docker` | DockerPage (placeholder until S40) | — |
| harness | `/harness/tasks` | TasksPage | `tasks` |

A module's own path (`/ghost`, `/work`, `/observe`, `/harness`) redirects
to its first page.

**Placeholders** for `/files` and `/docker`: a heading and one line,
verbatim:
- `/files`: heading `files`, text `Drive space and what the ghost has moved. Coming in S39.`
- `/docker`: heading `docker`, text `Docker Desktop, containers and what the ghost has done to them. Coming in S40.`

### 3. Old URLs keep working

Every old path redirects to its new one, so bookmarks and links in old
letters still land: `/approvals`, `/suggestions`, `/findings`, `/runs`,
`/run/:id` → `/work/runs/:id`, `/sensors`, `/wakings`, `/tasks`, `/buddha`,
`/diary`, `/memory`, `/mail`.

**`/waking/:id` is a contract** with the Go-drawn run map
(`src/internal/web/convmap.go` links to it). Keep it as a redirect to
`/work/wakings/:id` **and** change `convmap.go` to emit the new path; a Go
test asserts the new link.

Search the UI and the Go code (letters link to the site:
`grep -rn '"/run/\|/waking/\|/approvals' src ui/src`) and change every
internal link to the new paths.

### 4. Titles

Route titles become `ghost - <module> - <page>`, e.g.
`ghost - workflows - approvals`; the overview stays `ghost - overview`.

## Tests

- `modules.spec.ts`: every page in `modules.ts` has a route; every old path
  redirects to the path in the table (use the router in a test bed).
- The nav: the module row shows seven labels in order; under `/work/runs`
  the sub-row shows `approvals`, `suggestions`, `runs`, `wakings` with
  `runs` active; under `/` there is no sub-row.
- Go: the run map's link is `/work/wakings/<id>`.

## Done when

`make check` passes; every page reachable from the nav; every old URL
redirects; checked by hand in a browser. This file gains "What was built";
`spec/PROGRAM.md` marks S36 built.

## What was built

Built by Claude, 2026-12-10, as specified.

- `ui/src/app/modules.ts` holds `MODULES` and `OLD_PATHS`. `app.routes.ts`
  builds every route from them, with a `COMPONENTS` map from path to page.
  `modules.spec.ts` fails if a nav page has no component, and checks every
  old URL and every module root against the table.
- The nav has two rows: the module row, and `nav.sub` when the module has
  more than one page. The active module is worked out from the URL, so the
  detail pages (`/work/runs/:id`) keep `workflows` lit.
- `convmap.go` now emits `/work/wakings/<id>`, and its test asserts that.
  `/waking/:id` still redirects.
- **The canary site is always up** (operator, same day). A fourth
  scheduled task, `Ghost canary site`, runs `ghost serve --canary` with the
  same 5-minute watchdog as production's site. The harness sensor queries
  it. `make build` stops and starts both sites. `Shell.otherUrl` names the
  other realm's site: the canary's banner links to production, and
  production's overview links to the canary.
