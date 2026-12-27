# ADR-0013: Package manager, Node policy and frontend stack

- Date: 2026-12-26
- Status: Proposed
- Deciders: Repository owner. Gate M0-17 of the V1 plan records the owner's answers. The status changes in the commit that
  records the answers to questions 3, 4 and 7 of the dependency sheet and to the row of `@axe-core/playwright`.

## Context

The product spec names the frontend in one line: "React 19, TypeScript, Vite, Tailwind CSS, lightweight
state store (Zustand or React Query + SSE subscriber). Avoid heavy UI component frameworks that obscure
dense information layouts." ([`signalbox-spec.md`](../../signalbox-spec.md), line 37). It names no package
manager, Node version, linter, formatter, unit-test runner or router (spec review, finding V4-08).

`AGENTS.md` requires explicit approval and vetting for every added dependency, and an unattended agent
stops at the first one that is not approved (finding V2-30). So the choices have to be made once, before
`web/` exists. The exact rows, with every fact below and how it was read, are in the dependency sheet,
[`tasks/deps-baseline/spec.md`](../../tasks/deps-baseline/spec.md). Facts read on 2026-12-26:

- npm 11.21.3 ships with Node 26.15.1 and with Node 24.24.0. It has `ignore-scripts`, `min-release-age`
  (since 11.10.0) and `npm audit signatures`.
- Vitest 5.1.2 declares `engines.node` as `^22.12.0 || ^24.0.0 || >=26.0.0`. That is the narrowest range
  in the set; Vite 8.4.6 declares `^20.19.0 || >=22.12.0`.
- The 14 proposed packages resolve to 147 lockfile entries. Three reach the shipped bundle: `react`,
  `react-dom` and `scheduler`.
- `typescript-eslint` 8.77.0 declares a peer of `typescript` `>=4.8.4 <6.1.0`. It does not accept
  TypeScript 7.
- "Vite only performs transpilation on .ts files and does NOT perform type checking"
  (`https://vite.dev/guide/features`).
- Tailwind CSS 4 depends on Chrome 111, Safari 16.4 and Firefox 128. Its `dark` variant follows the
  operating system unless it is overridden (`https://tailwindcss.com/docs/compatibility` and
  `/docs/dark-mode`). The product spec asks for "Dark mode default with clean light mode support" (line 376).

## Decision

1. **Package manager.** npm, the one bundled with Node. `web/package-lock.json` is committed. Every direct
   dependency is an exact version. An install that does not change the manifest is `npm ci`; one that does
   first writes the lockfile alone, and its diff is read before anything is installed (sheet, section 7.4).
   `web/.npmrc` disables install scripts, enforces the Node range, sets a seven-day release-age window and
   sets the audit threshold to high. `web/` is written by hand; no remote scaffolder is run.
2. **Node.** `engines.node` is `^22.12.0 || ^24.0.0 || >=26.0.0`, the range of Vitest. CI runs Node 26.
   Only an npm of 11.10.0 or newer creates or changes the lockfile.
3. **Stack.** React 19.3.1 with `react-dom`. TypeScript 7.1.2, checked by `tsc --noEmit` as a step of its
   own, with `skipLibCheck: true`. Vite 8.4.6 with `@vitejs/plugin-react`. Tailwind CSS 4.3.5 through
   `@tailwindcss/vite` and `@import "tailwindcss";`, with the dark variant bound to a class by
   `@custom-variant dark (&:where(.dark, .dark *));`. Biome 2.6.12 for lint and format, with
   `css.parser.tailwindDirectives` enabled. Vitest 5.1.2 in a Node environment, with
   `@vitest/coverage-v8`. Playwright 1.66.1 on its Chromium headless shell, with `@axe-core/playwright`.
4. **Written by hand, not installed.** No client router, no state library, no UI component framework, no
   syntax highlighter, no virtual list package, no command-palette or icon package. The store and its
   stream subscriber are hand-written. That departs from the two options the product spec names and is
   part of what the owner approves.
5. **Browser floor.** Chrome 111, Edge 111, Safari 16.4 and Firefox 128.

The values, the commands and the list of what is not adopted are in sections
[11](../../tasks/deps-baseline/spec.md#11-node-and-npm-policy),
[12](../../tasks/deps-baseline/spec.md#12-browser-floor) and
[13](../../tasks/deps-baseline/spec.md#13-deliberately-not-adopted) of the sheet.

## Consequences

Easier: one tool that arrives with Node; installs that are reproducible and run no package script; a
shipped bundle with three third-party packages; one lint and format tool in place of a plugin set.

Harder:

- More code to own. Each hand-written primitive (store, stream client, router, keyboard manager, dialog,
  diff renderer, list windowing) is its own small pull request with tests first.
- The TypeScript 7 line is young: 7.0.2 was published on 2026-07-08 and 7.1.2 on 2026-12-17. Tools that
  need the older compiler interface, `typescript-eslint` among them, are closed to the project.
- There is no DOM test environment. Component behaviour is tested only through Playwright.
- `@types/node` is not in the set. The type files of Vite and Playwright name Node types, so the type check
  needs `skipLibCheck: true` and does not report mistakes in any package's type files. The Playwright setup
  uses Node APIs, which TypeScript 7.1.2 rejects with `TS2591`, so `web/e2e/` runs but is not type-checked
  (sheet, section 13.1). Question 8 of the sheet asks the owner whether to add the package.
- The release-age window delays the first lockfile until 2026-12-31, when Vite 8.4.6 is seven days old.
- Node 23 and Node 25 are rejected at install time.
- Only Chromium is tested. The floor for Safari and Firefox is what the build tools target, not what has
  been observed.

Out of scope: the Go side (ADR-0002, ADR-0003), the test architecture (ADR-0012), the accessibility
baseline (ADR-0025) and the CI jobs (`tasks/foundation-ci/spec.md`).

## Alternatives

- **pnpm, yarn or bun.** A second tool to install and pin. npm ships with Node. Rejected.
- **A shorter release-age window, or none.** Three days would free the first lockfile on 2026-12-27 instead
  of 2026-12-31. They can fall on a weekend or a holiday, when fewer people look at a new release. Without a
  window a release can be installed minutes after it appears. Rejected by default; question 3 of the sheet
  asks the owner.
- **`engines.node` of `>=22.12`.** It admits Node 23 and 25, which Vitest 5.1.2 rejects. Rejected.
- **Zustand 5.1.1 or `@tanstack/react-query` 5.108.10**, the options of the product spec. One more package
  in the shipped bundle for a store the plan can write and test. Rejected by default; option (c) of
  decision D-03 adds Zustand.
- **`react-router` 8.5.5.** A runtime package for a handful of routes. Rejected.
- **ESLint 10.17.0 with `typescript-eslint` and Prettier 3.10.3.** `eslint` alone has 30 direct
  dependencies, and `typescript-eslint` does not accept TypeScript 7. Rejected.
- **TypeScript 6.0.3.** Kept as the fallback if `tsc --noEmit` on 7.1.2 meets a blocking incompatibility
  in M0-36. None is known.
- **jsdom 31.3.0 with Testing Library.** Four more packages, and jsdom needs Node `^22.22.2`, `^24.15.0`
  or `>=26.0.0`, which would raise the floor. Rejected by default; option (d) of decision D-03 adds them.
- **Tailwind's default dark variant.** It follows the operating system, which contradicts a dark default
  with a light switch. Rejected.
- **A remote scaffolder such as `npm create vite`.** It downloads and runs code that nobody here has
  reviewed, and its output would still have to be checked line by line against the sheet. Rejected.
