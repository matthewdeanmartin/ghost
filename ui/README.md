# GhostUi

Use the Theme selector in the page header to switch themes. The browser remembers the choice for this site. Workspace is the default.

## Storybook

From `ui/`, run `npm ci` followed by `npm run storybook`. Open [the local workshop](http://127.0.0.1:6006/). Under **Ghost → Navigation**, open **Today**, **Run History** or **Canary Offline**. The toolbar's appearance menu and the site's selector control the same preview. Follow links to exercise the real router against synthetic readings. **Ghost → Components** shows the shared status, attribution and diagnostic components. Use `npm run build-storybook` for a static copy in `ui/storybook-static/`.

## Building a themed feature

- Register the route in `src/app/modules.ts` and its component in `app.routes.ts`. All six navigations read that registry. Existing links and redirects continue to work across appearances.
- Use the roles in `src/app/design/tokens.css` for page styles and charts, including `--surface`, `--ink`, `--line`, `--accent` and the status colours. Reuse the shared components in `src/app/shared/`. The global styles cover tables, tags, empty states and section panels.
- Keep variant layouts in `src/app/design/appearances.css`. Each entry in `themes.ts` supplies both appearance menus. Add examples in `stories/` and use the toolbar to review them across themes.

## Development server

To start a local development server, run:

```bash
ng serve
```

Once the server is running, open your browser and navigate to `http://localhost:4200/`. The application will automatically reload whenever you modify any of the source files.

## Code scaffolding

Angular CLI includes powerful code scaffolding tools. To generate a new component, run:

```bash
ng generate component component-name
```

For a complete list of available schematics (such as `components`, `directives`, or `pipes`), run:

```bash
ng generate --help
```

## Building

To build the project run:

```bash
npm run build
```

The Windows build captures the build machine's hardware and embeds it in the Angular bundle alongside the UTC build timestamp and Git commit. `make build` packages that bundle in Ghost.

`npm run build:pages` uses the real laptop inventory in `src/app/reference-hardware.json`, including when GitHub builds on Linux. Run `npm run hardware:refresh` on the reference laptop after a hardware change and commit the updated snapshot. Non-Windows builds and development previews also use this reference. System Info shows the capture date separately from the site's build date.

## Running unit tests

To execute unit tests with the [Vitest](https://vitest.dev/) test runner, use the following command:

```bash
ng test
```

## Running end-to-end tests

For end-to-end (e2e) testing, run:

```bash
ng e2e
```

Angular CLI does not come with an end-to-end testing framework by default. You can choose one that suits your needs.

## Additional Resources

For more information on using the Angular CLI, including detailed command references, visit the [Angular CLI Overview and Command Reference](https://angular.dev/tools/cli) page.
