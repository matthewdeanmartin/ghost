# S51 — A public, read-only Ghost on GitHub Pages

The [public tour](https://matthewdeanmartin.github.io/ghost/) lets someone with a browser follow a day in the life of a fictional Lenovo. A visitor can answer “Why did Ghost write that letter?” by following the same links the laptop user uses at home.

## The tour

Open Today on a fixed sample day. Immich has been importing pictures and one container has used more CPU than usual for several samples. Follow the finding to its history, then to the waking where Ghost weighed the other readings and decided to write. Read the resulting letter and diary entry. In a separate example, an earlier approved restart has a recorded outcome, while a new proposal still awaits its user. A visitor can inspect the evidence for both.

Put **“Demo · simulated data”** in the common frame. Next to decision controls show **“Decisions are read-only in this demo.”** Navigation, filtering, history tables and graphs, themes, and the raw-text view should work. Display approve, reject, defer, undo decision, feedback, and decline in their normal context as disabled controls. Preserve the original sample on every visit.

## Reuse the Angular app

1. Add a `demo` build configuration to [angular.json](../../ui/angular.json) and a demo-only provider configuration alongside [app.config.ts](../../ui/src/app/app.config.ts). Keep the production bootstrap as the default. Pages gets the same components and generated [API types](../../ui/src/app/api/types.ts) as the embedded admin site.
2. Supply a demo-only Angular HTTP interceptor via `provideHttpClient(withInterceptors(...))`. Both the exported `read` functions (`httpResource`) and injectable `Writes` in [api.ts](../../ui/src/app/api/api.ts) use that client. Resolve reads from typed, immutable fixtures in memory. Apply the same query semantics for run trigger, finding severity/sensor, pending/all approvals, history windows and detail IDs. Return an explicit missing result for an unknown ID. An unmapped API read should fail its coverage test.
3. Give the pages one injectable read-only capability for enabling controls. Independently short-circuit every mutation inside the interceptor, including `/api/decide`, `/api/undecide`, `/api/label`, and `/api/v1/suggestions/decline`. A direct service call must send zero requests and cause zero data changes. Never acknowledge a decision as successful. Keep theme and navigation preferences separate from fixture records.
4. Build for base href `/ghost/` with demo-only hash routing. A bookmark such as `/ghost/#/work/approvals` must survive refresh on a static server. Check favicon and asset URLs, the skip link, legacy route redirects, the shell’s other-instance link and Today’s canary link. Omit local instance links in the fixtures. The run map arrives as SVG with embedded links: author reviewed static SVG pointing at the demo waking route, and keep the existing trust boundary on `GoMapPipe`.

## Author the simulated data

Use a single fictional timeline with fixed IDs, timestamps and bylines. Populate every read exposed by [api.ts](../../ui/src/app/api/api.ts), including shell, Today, self, diary, memory, mail, tasks, runs, wakings, findings, approvals, suggestions, sensor detail and series, Docker, drives, Downloads and both Harness views. Supply enough history for a meaningful graph, one quiet run, one Go rule, one model judgment, one pending proposal and one completed action. Link the same runs, readings, decisions and letters throughout. Exercise filters that return an empty list.

Author the fixtures from the generated schemas. Production and canary databases, screenshots, letters, prompts, logs, local configs, private photos and backups are all outside the demo build inputs. Include only fictional prose, paths, measurements and addresses in the simulated records. Use generated types or TypeScript `satisfies` so API drift fails the build.

## Publish with the Examexam workflow pattern

Ghost already publishes a hardware benchmark at the project root via [pages.yml](../../.github/workflows/pages.yml). Stage **one** artifact in a fresh directory. Put the new Angular build at its root, copy the benchmark landing page and its relative report links under `bench/`, and retain the existing `frontier.html` and `report.html` URLs. Link the benchmark from the demo. Point the README’s Demo line directly at the tour once the deployed smoke test passes.

- **Pages.** Adapt Examexam’s separate build and deploy jobs to Node 26 and the UI’s locked npm version. Run `npm ci`, build and test the demo on relevant PRs, pushes to main and manual dispatch. Cover changes to the UI, generated API contract, benchmark pages, workflows and lockfile in trigger paths. Use `contents: read` and checkout with `persist-credentials: false`. Upload only the staged public files. Gate deployment on main and exclude pull requests. Grant only the deploy job `pages: write` and `id-token: write`, use the `github-pages` environment, and report the action’s deployment URL. [Examexam Pages workflow](https://github.com/matthewdeanmartin/examexam/blob/main/.github/workflows/pages.yml)
- **zizmor.** Scan the workflows on workflow PRs and main pushes. Preserve audit failures as check failures and upload SARIF under the `zizmor` category where the token can write code-scanning results. Fork PRs must still run the audit with a read-only token. Keep SARIF upload permissions scoped to the job that needs them. [Examexam zizmor workflow](https://github.com/matthewdeanmartin/examexam/blob/main/.github/workflows/zizmor.yml)
- **Actions lockfile.** Follow the reference’s explicit version tags and commit a freshly generated `.github/workflows/actions.lock` for Ghost’s entire workflow set. Install the verifier as the reference does with `gh extension install github/gh-actions-lock --pin v0.4.1`. Run `gh actions-lock` when a workflow dependency changes and `gh actions-lock --verify` on PRs, main and manual dispatch. The sibling lockfile records that repository’s dependency graph; generate Ghost’s from its own workflows. [Reference verifier](https://github.com/matthewdeanmartin/examexam/blob/main/.github/workflows/verify-lockfile.yml) · [Reference lockfile](https://github.com/matthewdeanmartin/examexam/blob/main/.github/workflows/actions.lock)

## Acceptance

- Serve the staged artifact under `/ghost/` with an ordinary static server. Open every module, drill into the sample run, waking and sensor, exercise filters and browser back, then refresh a deep link. The tour and both historical benchmark URLs load.
- Capture browser requests while running the tour and attempting every write. Only public static assets are fetched. Assert zero API or loopback requests, zero changed records after reload, and zero success messages for actions. Test the production configuration separately against the existing HTTP tests.
- Run `make check`, build both UI configurations, validate the generated Actions lockfile and scan the workflows. Inspect the **staged artifact** for operator data, secrets, machine paths, state files and accidentally bundled fixtures from live runs.
- Verify a PR builds without deploying. After a main deployment, open the Pages environment URL in a fresh browser, follow Today through to the letter, try the approval view, refresh a detail route, and verify the README link. Mark S51 built after these checks.
