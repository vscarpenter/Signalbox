# Foundation and CI

| Field | Value |
|---|---|
| Status | Proposed. The owner approves it at gate M0-18; the record of that gate is the approval, not this file. |
| Written | 2026-12-26, by task M0-09 |
| Decisions assumed | D-01 option (c), D-03 option (a), D-05 option (a): the defaults of the V1 plan ([section 18](#18-decisions-and-what-changes-otherwise)) |
| Decision records | [ADR-0001](../../docs/adr/0001-single-binary-and-embed-layout.md), [ADR-0012](../../docs/adr/0012-test-architecture.md), [ADR-0025](../../docs/adr/0025-accessibility-baseline.md) |
| Tasks covered | M0-19, M0-35, M0-36, M0-37, M0-40, M0-41, M1-44, M1-45, M2-65 |

## 1. Goal and scope

This spec fixes the parts of Signalbox that every later task builds on: the repository layout, the Makefile, the CI
jobs, how the UI gets into the binary, the commands of M0 and M1, and how coverage and acceptance are measured.

In this document "exists" means on the branch `develop` on 2026-12-26. Everything else is planned, and the task that
builds it is named.

Out of scope, with the place that covers it:

| Subject | Covered by |
|---|---|
| Versions, licences and commit SHAs of packages, tools and GitHub Actions | [`tasks/deps-baseline/spec.md`](../deps-baseline/spec.md), called "the dependency sheet" below |
| Routes, error codes, wire types | `tasks/wire-contract-v1/` (M0-10 to M0-12) |
| File names in the data directory, lock, runtime file, database, its recovery plan | `tasks/store-schema-v1/spec.md` (M0-13) |
| Host and Origin checks, response headers | `tasks/security-baseline/spec.md` (M0-14) |
| `signalbox hook`, `init-claude`, `doctor`, `freeze`, `resume` | The hook, installer and control-plane specs (M2-39, M2-40, M2-01) |
| Tiers, time and red-then-green in tests | [`docs/testing.md`](../../docs/testing.md), which exists |
| Release packaging, platform matrix | ADR-0026 (M2-65) |
| Editing `AGENTS.md` | M0-41 proposes the text, the owner decides at gate M0-43 |

## 2. Tasks this spec covers

Each task writes its own short `tasks/<task-id>/spec.md`, which links the sections below.

| Task | Contract |
|---|---|
| M0-19 | [5](#5-makefile) (`ci`, `mod-check`, `adr-check`), [6](#6-ci-jobs) (jobs `go`, `nocgo`, `fresh-clone`) |
| M0-35 | [8.1](#81-rules-for-every-command) to [8.5](#85-the-development-origin) |
| M0-36 | [5](#5-makefile) (web targets), [7.2](#72-the-placeholder) (`web/public/`, asset inlining), [8.5](#85-the-development-origin) |
| M0-37 | [7](#7-embedded-ui-and-static-handler) |
| M0-40 | [5](#5-makefile) (`e2e`, `e2e-browser`), [8.3](#83-what-serve-prints) (the listening line), [8.4](#84-simulate-mode-and-the-data-directory) |
| M0-41 | [5.2](#52-make-ci), [6](#6-ci-jobs) (jobs `web`, `gen-check`, `e2e`), [9](#9-coverage), [10](#10-acceptance-table) |
| M1-44 | [8.1](#81-rules-for-every-command), [8.6](#86-repo-and-status) |
| M1-45 | [12](#12-accessibility-checks), [10](#10-acceptance-table) |
| M2-65 | [5](#5-makefile) (`release-check`), [6](#6-ci-jobs) (jobs `cross`, `macos`), [6.4](#64-what-a-local-run-proves) |

## 3. Constraints

1. A workflow file is created or changed only on an explicit request by the owner. Gate M0-18 records the request for
   M0-19 and M0-41, and gate M2-02 the one for M2-65. This spec is not that request.
2. A person sets branch protection and the required checks on `main`, at gate M0-43. No agent does it, and no agent
   calls the GitHub settings API.
3. A hosted run needs a push. No push is authorised on 2026-12-26 ([6.4](#64-what-a-local-run-proves)).
4. Nothing in CI, in a Makefile target or in a test starts the `claude` CLI, uses `gh` with real credentials, or
   reads or writes a real `~/.signalbox`, `~/.claude` or settings file.
5. No package, tool or action is used that has no approved row in the dependency sheet.
6. The limit of 400 changed lines per task counts production code. Tests, fixtures and Markdown are measured and
   reported in the task notes, and do not count.
7. No check is weakened, skipped or repeated until it passes. No switch turns a step of `make ci` off.

## 4. Repository layout

| Path | Purpose | State |
|---|---|---|
| `cmd/signalbox/` | The entry point: `main.go`, with the only `os.Exit`, and the tests of the built binary | exists |
| `internal/` | All product packages. Nothing outside the module can import them. | exists |
| `internal/tools/` | Checkers and generators that the Makefile and CI run. Counted by the coverage gate. | M0-19 |
| `tools/` | Development programs that a person runs, such as `tools/hookrecorder` (M0-06) and `tools/fixturesan` (M2-42). Not counted by the coverage gate. | M0-06 |
| `web/` | The web workspace, and `embed.go`, the Go package `web` | M0-36, M0-37 |
| `web/src/`, `web/e2e/` | UI code with its Vitest tests; the Playwright suite | M0-36, M0-40 |
| `web/dist/` | Build output of Vite. Ignored by git except `.placeholder`. | M0-37 |
| `docs/` | `docs/testing.md`, `docs/adr/`; later `docs/acceptance.md` (M0-41), `docs/api/` (M1-03), `docs/manual/` (M1-45) | exists |
| `tasks/` | One directory for each task or area spec | exists |
| `assets/` | The logo | exists |
| `.github/workflows/` | `ci.yml` (M0-19) and `macos.yml` (M2-65) | M0-19 |
| `bin/`, `coverage/`, `web/coverage/`, `web/node_modules/` | Build output, reports and installed packages. Ignored by git (`.gitignore`, exists). | on use |

Rules:

- A program under `internal/tools/` or `tools/` is never linked into the product. The check is
  `go list -deps ./cmd/signalbox`, which names none of them.
- `web/` holds no `go.mod`: a directory with one cannot be embedded (finding V2-27).
- Go code in a new top-level directory is added to `GOFMT_PATHS` in the Makefile. `cmd`, `internal`, `tools` and
  `web/*.go` are covered already.

The product packages below `internal/` follow the product spec (`signalbox-spec.md`, lines 43 to 56). Packages that
exist: `buildinfo`, `cli`, `clock`, `gitparse`, `glob`.

## 5. Makefile

Every target runs from the repository root. GNU Make is the only supported make. 4.4.1 is what was tested; the
3.81 that macOS brings is unverified until the `macos` job runs.

### 5.1 Targets

"Needs" lists what a target needs beside Go and make. A command that begins with `cd web` runs in `web/`.

| Target | Command | Needs | Added by |
|---|---|---|---|
| `build` | `CGO_ENABLED=0 go build` of `./cmd/signalbox` with the version linked in; writes `./signalbox` | - | M0-45, exists |
| `fmt-check` | `gofmt -l` on the Go source directories; fails if it lists a file | - | M0-45, exists |
| `vet` | `go vet ./...`, then `go vet -tags=integration ./...`. M2-65 adds `go vet -tags=release ./...`. | - | M0-45 and M0-03, exists |
| `test-unit` | `go test -race ./...` | C compiler | M0-03, exists |
| `test-integration` | `go test -race -tags=integration ./...` | C compiler, git | M0-03, exists |
| `test` | `make vet`, `make test-unit`, `make test-integration` | C compiler, git | M0-45, exists |
| `test-nocgo` | `CGO_ENABLED=0 go test -tags=integration ./...` | git | M0-45 and M0-03, exists |
| `recorder` | `CGO_ENABLED=0 go build -o bin/hookrecorder ./tools/hookrecorder` | - | M0-06 |
| `mod-check` | `GOFLAGS=-mod=readonly go mod verify`, then `GOFLAGS=-mod=readonly go mod tidy -diff` | - | M0-19 |
| `adr-check` | The four `sh` blocks under "Checks" in [`docs/adr/README.md`](../../docs/adr/README.md), read from that file; fails if they print anything (recipe below) | - | M0-19 |
| `gen` | `go run ./internal/tools/gents -out web/src/types/api.ts`. From M1-03 the same command also writes `docs/api/routes.md`; the recipe does not change. | - | M0-22 |
| `gen-check` | `go run ./internal/tools/gents -check web/src/types/api.ts`. From M1-03 the same command also checks `docs/api/routes.md`; the recipe does not change. | - | M0-22 |
| `web-install` | `cd web && npm ci --ignore-scripts`, only when the lockfile is newer than the last install (recipe below) | Node | M0-36 |
| `web` | `cd web && npm run build` (Vite; writes `web/dist/`) | Node | M0-36 |
| `lint` | `cd web && npm run lint` (Biome, all of `web/`, `web/e2e/` included) | Node | M0-36 |
| `typecheck` | `cd web && npm run typecheck` (`tsc --noEmit` for `web/src/` and the configuration file; not `web/e2e/`) | Node | M0-36 |
| `web-test` | `cd web && npm run test` (Vitest, one run, `src/**/*.test.ts`) | Node | M0-36 |
| `e2e-browser` | `cd web && PLAYWRIGHT_SKIP_BROWSER_GC=1 npx playwright install --only-shell chromium` | Node, network | M0-40 |
| `e2e` | `make web`, `make build`, then `cd web && npm run e2e` with `SIGNALBOX_E2E_BIN` set to the absolute path of `./signalbox` | Node, Chromium | M0-40 |
| `web-audit` | `cd web && npm audit --audit-level=high`, then `cd web && npm audit signatures` | Node, network | M0-41 |
| `cover` | The Go coverage gate ([9.1](#91-go)) | git | M0-41 |
| `web-cover` | The web coverage gate ([9.2](#92-web)) | Node | M0-41 |
| `release-check` | `make web`, then `go test -count=1 -v -tags=release ./internal/tools/releasecheck` ([5.3](#53-release-check)) | Node | M2-65 |
| `ci` | One `$(MAKE) <target>` line for each step of [5.2](#52-make-ci), in that order | all of the above | M0-19; extended by M0-41 and M2-65 |

This spec added `mod-check`, `adr-check`, `web-install`, `e2e-browser`, `web-audit`, `cover` and `web-cover`, so that a CI
job and `make ci` run the same command. The plan's list (its section 5) has had them since 2026-12-26.

Rules:

1. `build` and the Go test targets never need Node and never depend on a web target. `make build` embeds whatever
   `web/dist/` holds. A binary with the UI is `make web`, then `make build`.
2. `web`, `lint`, `typecheck`, `web-test`, `web-audit`, `web-cover` and `e2e-browser` depend on the install rule
   below. npm writes `web/node_modules/.package-lock.json` at the end of an install. So a fresh clone installs once, a
   changed lockfile installs again, and nothing else does. Tried on 2026-12-26 with npm 11.21.3 and a local package.
3. `typecheck` leaves `web/e2e/` out because `@types/node` is not in the dependency baseline
   ([sheet, section 13.1](../deps-baseline/spec.md#131-typesnode)). A type error there is found only when the suite
   runs. If the owner approves the package (question 8 of the sheet), a follow-up task adds it with its two lockfile
   entries and `web/e2e/tsconfig.json`, and the npm script `typecheck` becomes
   `tsc --noEmit && tsc --noEmit -p e2e/tsconfig.json`. No other target changes.
4. `e2e-browser` is for a developer machine. The variable keeps Playwright from deleting browsers that other projects
   of the user share. No other target calls it: a missing browser makes `make e2e` fail. The hosted `e2e` job runs the
   CI form of the command ([sheet, section 8.1](../deps-baseline/spec.md#81-the-browser-in-make-ci-and-in-ci)).
5. There is no `dev` target. Development is two commands in two terminals: `./signalbox serve --simulate --dev`, and
   `npm run dev` in `web/`.
6. `adr-check` (recipe below) fails when the four checks print a line, because they do not report by exit status.
   It also fails when it finds no check to run, so a missing index or a renamed heading cannot pass.
   Tried on 2026-12-26: exit 0 on `develop`; exit 2 with the file named when a record has a wrong status or a
   wrong first line; exit 2 with "no checks found" without the index and without the heading "Checks".
7. Every target of the table is listed in `.PHONY`. For `web` this is not a matter of style: the directory `web/` exists,
   and without the entry `make web` prints "'web' is up to date" and builds nothing (run on 2026-12-26). `make e2e` and
   `make release-check` would then embed an old UI. The install rule is a real file and is not listed.

The install rule and the recipe of `adr-check`:

```make
WEB_INSTALLED := web/node_modules/.package-lock.json

$(WEB_INSTALLED): web/package-lock.json
	cd web && npm ci --ignore-scripts

.PHONY: web-install adr-check

web-install: $(WEB_INSTALLED)

adr-check:
	@script=$$(awk '/^## /{checks = ($$0 == "## Checks")} /^```/{code = (checks && $$0 == "```sh"); next} code' \
		docs/adr/README.md); \
	if [ -z "$$script" ]; then echo 'adr-check: no checks found in docs/adr/README.md' >&2; exit 1; fi; \
	problems=$$(printf '%s\n' "$$script" | sh 2>&1); \
	if [ -n "$$problems" ]; then printf '%s\n' "$$problems" >&2; exit 1; fi
```

### 5.2 `make ci`

`ci` is a recipe with one `$(MAKE) <target>` line for each step. The lines run in order, also under `make -j`, and the
first failure stops the run with a non-zero status.

| Step | Target | CI job that runs it | In `ci` from |
|---|---|---|---|
| 1 | `fmt-check` | `go` | M0-19 |
| 2 | `mod-check` | `go` | M0-19 |
| 3 | `adr-check` | `go` | M0-19 |
| 4 | `vet` | `go` | M0-19 |
| 5 | `test` | `go` | M0-19 |
| 6 | `build` | `nocgo` | M0-19 |
| 7 | `test-nocgo` | `nocgo` | M0-19 |
| 8 | `gen-check` | `gen-check` | M0-41 |
| 9 | `web-audit` | `web` | M0-41 |
| 10 | `lint` | `web` | M0-41 |
| 11 | `typecheck` | `web` | M0-41 |
| 12 | `web` | `web` | M0-41 |
| 13 | `cover` | `go` | M0-41 |
| 14 | `web-cover` | `web` | M0-41 |
| 15 | `release-check` | `cross` | M2-65 |
| 16 | `e2e` | `e2e` | M0-41 |

- Within one job the steps have the same order as here. The jobs themselves run side by side.
- `fresh-clone` has no step here, because it needs a clean checkout ([6.3](#63-the-fresh-clone-job)). `macos` has none,
  because it needs a Mac.
- **Chromium does not start.** Then `make ci` fails at `e2e`. That step is the last one, also after M2-65 has added
  `release-check`, so every other step has run by then. There is no switch that skips it. The person or agent
  records the exact error and the result of the steps before it in the task notes, and the step is an open gap there until
  the hosted `e2e` job has passed. M0-40 writes the Needs decision note with the two options of finding V2-31: run the
  suite in a container, or mark it CI-only.
- **No network.** Then `make ci` fails at step 9: both audit commands ask the npm registry. That is intended.
- **A new advisory** can fail step 9 on a change that did not cause it. The task stops with a Needs decision note
  ([sheet, section 7.4](../deps-baseline/spec.md#74-install-verify-and-audit)).

### 5.3 Release check

M2-65 writes `internal/tools/releasecheck`: Go tests with the build tag `release`, standard library only.

- It builds `./cmd/signalbox` with `CGO_ENABLED=0` for `darwin/amd64`, `darwin/arm64`, `linux/amd64` and
  `linux/arm64` into `bin/release/<os>-<arch>/signalbox`, with the linker flag of `make build`. The stamp is the value
  of `SIGNALBOX_BUILD_VERSION`, which the Makefile exports; if that is `dev` or unset, it is `0.0.0-check`, so that a
  missing stamp shows.
- `go version -m` on each file shows `CGO_ENABLED=0` and Go **1.27.5** or a later 1.27 patch release. 1.27.5 is the
  lowest patch release for a release build: 1.27.0 lacks the fixes up to 1.27.5. The number is one constant in this
  package. `go.mod` keeps `go 1.27.0`.
- Each linux file has no interpreter segment and no needed library (`debug/elf`).
- The file for the machine it runs on prints the stamp, and serves the real UI and not the page of
  [7.4](#74-the-page-ui-not-built). The other three are built and inspected, not run.
- `make ci` calls it from M2-65 on, because M2 exit criterion 7 includes the cross-builds.

### 5.4 What waits for the web workspace

M0-36 creates `web/`. Its first lockfile cannot be created before 2026-12-31T05:16Z, because of the seven-day release-age
window ([sheet, section 11](../deps-baseline/spec.md#11-node-and-npm-policy)), unless the owner answers question 3 of
the sheet otherwise.

| Does not exist until | Targets | CI jobs |
|---|---|---|
| M0-36 | `web-install`, `web`, `lint`, `typecheck`, `web-test` | - |
| M0-40 | `e2e-browser`, `e2e` | - |
| M0-41 | `web-audit`, `cover`, `web-cover` | `web`, `gen-check`, `e2e` |
| M2-65 | `release-check` | `cross`, `macos` |

The Go targets, `mod-check`, `adr-check`, `gen`, `gen-check` and the jobs `go`, `nocgo` and `fresh-clone` do not wait.

## 6. CI jobs

### 6.1 The jobs

"Every change" is `pull_request` for any target branch, and `push` to `main` or `develop`. `web/` in front of a command
means that the step has `working-directory: web`.

| Job | Trigger | Commands, in order | Blocks a merge | Added by |
|---|---|---|---|---|
| go | Every change: `pull_request`, `push` | `make fmt-check`, `make mod-check`, `make adr-check`, `make vet`, `make test`; from M0-41 also `make cover` | Yes | M0-19 |
| nocgo | Every change: `pull_request`, `push` | `make build`, `make test-nocgo` | Yes | M0-19 |
| fresh-clone | Every change: `pull_request`, `push` | The script of [6.3](#63-the-fresh-clone-job): `go build ./...`, `go vet ./...`, `go test ./...` without Node | Yes | M0-19 |
| web | Every change: `pull_request`, `push` | `web/`: `npm ci --ignore-scripts`; then `make web-audit`, `make lint`, `make typecheck`, `make web`, `make web-cover` | Yes | M0-41 |
| gen-check | Every change: `pull_request`, `push` | `make gen-check` (the TypeScript types; from M1-03 also `docs/api/routes.md`) | Yes | M0-41 |
| e2e | Every change: `pull_request`, `push` | `web/`: `npm ci --ignore-scripts`; `web/`: `npx playwright install --only-shell chromium`; `make e2e` | Yes | M0-41 |
| cross | Every change: `pull_request`, `push` | `web/`: `npm ci --ignore-scripts`; `make release-check` | No, unless the owner adds it to the required checks | M2-65 |
| macos | `schedule`: `cron: '17 4 * * *'`, every night at 04:17 UTC | `make test` | No: it does not run on a pull request | M2-65 |

"Yes" becomes true at gate M0-43, when a person makes the six jobs `go`, `nocgo`, `fresh-clone`, `web`, `gen-check` and
`e2e` required checks on `main`. Until then a red job blocks nothing by itself, and the rule is the one of the plan: no
merge into `develop` unless `make ci` passes.

`go mod verify` and `go mod tidy -diff` are the step `make mod-check` of the `go` job; M0-19 owns it.
`npm audit --audit-level=high` and `npm audit signatures` are the step `make web-audit` of the `web` job; M0-41 owns it,
and M0-36 runs both commands by hand first. This settles rule 4 of section 6.4 and rule 7 of section 7.4 of the dependency sheet.

### 6.2 Rules for every job

| Subject | Rule |
|---|---|
| Files | `.github/workflows/ci.yml` holds every job but `macos`. `macos` has its own file, `.github/workflows/macos.yml`, because a `schedule` in `ci.yml` would start all jobs. |
| Runner | `ubuntu-24.04`; for `macos` the label `macos-26` (Apple silicon). No `-latest` label: it moves to a new system by itself. |
| Job names | The key of the job is the name in 6.1, and the job has no `name:`, no `strategy.matrix`, no `if:` and no `needs:`. The names are the required checks. A matrix changes them, and a job that `if:` skips reports success. |
| Filters | No `paths` or `paths-ignore`: a required check that a filter skips stays pending and blocks the merge. |
| Triggers | Only those in 6.1. Never `pull_request_target`. |
| Permissions | One top-level `permissions` block with the single entry `contents: read`. No job raises it. No `secrets.` reference. |
| Actions | Only `actions/checkout`, `actions/setup-go` and `actions/setup-node`, each at the commit SHA of its row ([sheet, section 9](../deps-baseline/spec.md#9-github-actions)). On the day a workflow file is written, the task runs the `git ls-remote` commands of that section again and compares. A tag that moved stops the task. |
| `actions/checkout` | `persist-credentials: false`. No job pushes. |
| `actions/setup-go` | `go-version: '1.27'`, `check-latest: true`, `cache: false` |
| `actions/setup-node` | `node-version: '26'`, `check-latest: true`, `package-manager-cache: false`. Only in `web`, `e2e` and `cross`. |
| Go in web jobs | `web`, `e2e` and `cross` also set up Go. |
| Time limit | `timeout-minutes: 20`; 30 for `cross` and `macos`. |
| Traces | No trace, report or binary is uploaded: no upload action has a row in the sheet. A failure is read from the job log. An upload needs an approved row first. |

Why the Go version is not read from `go.mod`: with `go 1.27.0` and no `toolchain` line, `actions/setup-go` installs
exactly 1.27.0 ("If a patch version is specified, that specific patch version will be used", `docs/advanced-usage.md` of
the action at the pinned commit). That release lacks the fixes up to 1.27.5. `'1.27'` with `check-latest: true` gives
the newest 1.27 release, also when the image caches an older one (its readme lists 1.27.4). `go.mod` does not
change.

Why the caches are off: the cache of `actions/setup-go` can hold the Go build cache, and that is where `go test` keeps
its results. A restored result prints `(cached)` and the test does not run.

`internal/tools/repocheck` (M0-19) reads the workflow files line by line and fails when:

- a `uses:` line has no 40-hex SHA, or has one that differs from its row in the dependency sheet;
- a file lacks the top-level read-only `permissions`, or has a `write` permission or a `secrets.` reference;
- `go-version` differs from the major and minor version of the `go` line in `go.mod`, or `check-latest: true` is missing;
- the job `fresh-clone` lacks the lines with `command -v node` and `command -v npm`;
- it finds no `uses:` line at all.

### 6.3 The fresh-clone job

The hosted image carries Node 22 (image readme), so a job without a Node step proves nothing. Where the image keeps
`node` is unverified. The script therefore handles both cases. A `node` or `npm` in a system directory is shadowed by
a stub that exits 1, and the script fails if either still runs:

```sh
go_bin=$(dirname "$(command -v go)")
PATH="$go_bin:/usr/bin:/bin"
if command -v node || command -v npm; then
  stubs=$(mktemp -d)
  trap 'rm -f "$stubs/node" "$stubs/npm"; rmdir "$stubs"' EXIT
  printf '#!/bin/sh\necho "fresh-clone: $0 was called" >&2\nexit 1\n' | tee "$stubs/node" > "$stubs/npm"
  chmod +x "$stubs/node" "$stubs/npm"
  PATH="$stubs:$PATH"
fi
export PATH
if node --version || npm --version; then
  echo 'fresh-clone: node or npm still runs' >&2
  exit 1
fi
go build ./...
go vet ./...
go test ./...
```

It is one step, so that all three Go commands see that `PATH`. The runner starts it with `bash -e`, so the first failure
ends it. The job has no Node step and no UI build. Run on 2026-12-26 in a clone of `develop` with `bash -e`, on a machine
with `/usr/bin/node`: exit 0, through the stub branch. The other branch has not run yet. The script removes the
stub directory when it ends; without the `trap` line one directory stayed behind after each run.

The three commands are the bare ones on purpose: this job proves what a person with only Go sees. They run the unit tier.
The integration tier runs in `go` and `nocgo`, through `make vet`, `make test` and `make test-nocgo`. No other job calls a
bare `go vet` or `go test`, because without `-tags=integration` both skip that tier and say nothing.

### 6.4 What a local run proves

| Task | Proved by `make ci` on a developer machine | Needs a hosted run |
|---|---|---|
| M0-19 | Steps 1 to 7. The scan of the workflow file by `repocheck`. The fresh-clone script, run by hand in a new clone. | That GitHub accepts the file, that the three jobs are green, which Go patch release they get, and where the image keeps Node |
| M0-41 | Steps 8 to 14, and step 16 if Chromium starts | That `web`, `gen-check` and `e2e` are green, and whether the image needs more than the browser install command |
| M2-65 | Step 15, with the binary of the local platform run | That `cross` is green, and everything about `macos` |

A hosted run needs a push, which only the owner authorises. When the local part passes, the plan marks the task `[~]`,
and tasks that depend on it may start. The task becomes `[x]` when the owner confirms the green run. Green runs of the
six required jobs are a precondition of gate M0-43.

**The oldest git.** The hosted image carries git 2.56.1 (its readme), so no job runs git 2.45.1, the oldest version that
the dependency sheet accepts ([section 10.3](../deps-baseline/spec.md#103-accepted-versions)). M0-19 therefore runs the
integration tier once by hand, `go test -race -count=1 -tags=integration ./...`, with that version first on the `PATH`.
It did so on 2.45.0, the oldest version until 2026-12-27, and the tier ran again when the owner raised it to 2.45.1.
M1-16 repeats the run for the code of the collectors; that is the session's choice and settles open point 43 of
`tasks/cross-review-2/todo.md`. `tasks/M0-19/todo.md` says how the versions were supplied, and keeps the answer of
`git version` and the result of each run. This is no CI job and no step of `make ci`. Each run covers the tests that exist
then: the git fixtures, and the parsers on real git output (M1-13). M1-15 tries the git commands of the collectors on
the same version (item U-1 in section 12 of the collectors spec). If the version can only be supplied by something that
has no row in the sheet, M0-19 records a Needs decision note, and row 9 of [section 17](#17-unverified) stays open.

`macos` runs only from the default branch: GitHub starts a scheduled workflow only when its file is there. So its first
run comes after a merge into `main`.

## 7. Embedded UI and static handler

The decision and its alternatives are in [ADR-0001](../../docs/adr/0001-single-binary-and-embed-layout.md). Here are the
values that M0-37 implements.

### 7.1 The embed file

`web/embed.go`, package `web`, import path `github.com/vscarpenter/Signalbox/web`:

```go
// Package web embeds the built UI.
package web

import (
	"embed"
	"io/fs"
)

// The prefix all: is needed: without it a name that starts with "." or "_" is left out.
//
//go:embed all:dist
var embedded embed.FS

// Dist returns the built UI: the files below web/dist.
func Dist() fs.FS {
	dist, err := fs.Sub(embedded, "dist")
	if err != nil {
		panic(err) // "dist" is a valid path, so this cannot happen.
	}
	return dist
}

// HasIndex reports whether dist holds the page of the UI.
func HasIndex(dist fs.FS) bool {
	info, err := fs.Stat(dist, "index.html")
	return err == nil && info.Mode().IsRegular()
}
```

Tried on 2026-12-26 with Go 1.27.5: with only the placeholder in `web/dist/`, `go build ./...`, `go vet ./...` and
`go test ./...` pass and `HasIndex(Dist())` is false; with an `index.html` it is true, and a file `assets/_h.js` is
embedded.

### 7.2 The placeholder

- `web/dist/.placeholder` is tracked and empty. It is the only file in `web/dist/` that git tracks; the ignore rule
  exists.
- Vite empties `web/dist/` on every build. `web/public/.placeholder`, a tracked copy, brings the file back: Vite 8.4.6
  copies `web/public/` into its output, dot-files included (run on 2026-12-26 in a scratch project). Check:
  `make web && git status --porcelain` prints nothing.
- `web/public/` holds nothing else. A file put there gets no hash in its name, and at the root of `web/dist/` it is never
  served. An icon or a font is imported from `web/src/` or named in `web/index.html`.
- `web/vite.config.ts` (M0-36) sets `build: { assetsInlineLimit: 0 }`. By default Vite turns an imported asset below 4096
  bytes into a `data:` URI and writes no file. The logo has 1.4 kB, and `default-src 'self'` (M0-29) blocks a `data:` image
  or font. With the limit 0, each asset becomes a file with a hash in its name below `web/dist/assets/`. Built on
  2026-12-26 in a scratch project with Vite 8.4.2, once with the default and once with 0; the code of 8.4.6 has the same
  limit and the same comparison. An import with `?inline` is not used.

### 7.3 The static handler

`internal/api` serves the UI from an `fs.FS`, so that a test can pass `testing/fstest.MapFS`. It is registered as `/`
without a method, beside `/api/` ([ADR-0003](../../docs/adr/0003-standard-library-router.md), decision 4). The first rule
that matches answers:

| # | Request | Answer | `Cache-Control` |
|---|---|---|---|
| 1 | `/api` or a path below `/api/` | Never reaches this handler. An unknown path is the JSON 404 of the wire contract. | not set here |
| 2 | A method other than `GET` and `HEAD` | 405 with `Allow: GET, HEAD` | `no-store` |
| 3 | A path in which any segment starts with `.` | 404 | `no-store` |
| 4 | A path below `/assets/`, and that regular file exists in `dist` | 200 and the file | `public, max-age=31536000, immutable` |
| 5 | Any other path below `/assets/`, and `/assets` itself | 404. No fallback to the page, and no directory listing. | `no-store` |
| 6 | Any other path, and `dist` has an `index.html` | 200 and `index.html` | `no-cache` |
| 7 | Any other path, and `dist` has no `index.html` | 503 and the page of [7.4](#74-the-page-ui-not-built) | `no-store` |

- **The request floor.** The middleware of M0-29 wraps the whole server. It runs before the router and before these
  rules, on a UI path as on any other (`tasks/security-baseline/spec.md` section 4.1). So a `POST`, `PUT`, `PATCH` or
  `DELETE` without the media type `application/json` gets the 415 of the floor and never reaches rule 2. Rule 2 answers
  a request that passed the floor: one of these methods with the JSON media type, or a method that the floor does not
  check, such as `OPTIONS`. A refusal of the floor is the JSON error envelope on every path, not a line of `text/plain`.
- **Unclean paths.** `http.ServeMux` answers a path with `//`, or with a plain `.` or `..` segment, before these rules:
  307 to the clean path on the same host ([ADR-0003](../../docs/adr/0003-standard-library-router.md)). So `/assets/../x`
  goes to `/x`, and `/tasks//abc` to `/tasks/abc`. Outside `/api` this is accepted and no layer turns it into a 404: the
  clean path gets its own answer from the table, and no file outside `dist` is reached. A path that is `/api`, or starts
  with `/api/` and is not clean, never gets a redirect: M0-28 answers it with the JSON 404 in front of the router
  (`tasks/wire-contract-v1/routes.md` section 2.1). `/api/../x` and `/api/v1//meta` are examples.
- The rules look at `r.URL.Path`, which is already percent-decoded. The mux does not redirect an encoded `..`, such as
  `/assets/%2e%2e/x` or `/assets/..%2fx`; rule 3 answers it with 404. Run on 2026-12-26 with Go 1.27.5.
- Nothing else in `dist` is served. `/favicon.ico` gets the page (rule 6).
- `Content-Type` comes from a table in the handler, for `index.html` (rule 6) as well: `.html` is `text/html; charset=utf-8`,
  `.js` is `text/javascript; charset=utf-8`, `.css` is `text/css; charset=utf-8`, `.svg` is `image/svg+xml`, `.png` is
  `image/png`, `.woff2` is `font/woff2`, `.json` is `application/json`, and any other extension is
  `application/octet-stream`. `mime.TypeByExtension` is not used: on Unix it also reads the MIME files of the machine
  (`go doc mime.TypeByExtension`), so its answer can differ from one machine to the next, and the answers carry
  `X-Content-Type-Options: nosniff` (M0-29).
- The bodies of rules 2, 3 and 5 are one line of `text/plain`.
- No `ETag`, no `Last-Modified` and no compression in V1.
- A page that sees another build id after a reconnect asks for a reload: M1-35.

### 7.4 The page "UI not built"

- It is built into the Go code, `text/html; charset=utf-8`, with no script and no style, so that it passes the content
  security policy of M0-29. It holds the words `UI not built` and `make web`, and says to run `make web`, then
  `make build`, and to start `signalbox` again.
- The status is 503, so that a program can tell this page from the UI by the status alone.
- `serve` also says it once on standard error ([8.3](#83-what-serve-prints)). `signalbox version` does not report it and
  keeps its one line. `serve` asks `web.HasIndex(web.Dist())`. M0-35 and M0-37 run side by side: the one that merges
  second adds the call and its test, `should_say_that_the_ui_is_not_built_when_index_is_absent` (FC-25). It is not done
  before that test passes.

## 8. Command surface

### 8.1 Rules for every command

`internal/cli` exists with the commands `version` and `help`. New commands keep its rules:

- **Exit codes.** 0 is success and 1 is every failure, usage errors included. No command returns 2, because Claude Code
  reads 2 from a hook as a block. A fatal error of the Go runtime can still end the process with 2
  ([`tasks/M0-01/todo.md`](../M0-01/todo.md), "Limits of the exit-status rule").
- **Output.** Results go to standard output. Errors and notices go to standard error and begin with
  `signalbox <command>: `. Text that came from outside is printed through the `escape` function of `internal/cli/cli.go`.
- **Help.** `-h` and `--help` print the usage on standard output and exit 0.
- **Flags** are parsed by the `flag` package. They come before a positional argument: `signalbox repo add --data-dir
  /tmp/d ~/src/app`. After the first positional argument, everything is positional, and an extra one is a usage error.
- **A flag that is given with an empty value is a usage error.** `--data-dir "$UNSET"` must not fall back to the default
  directory.
- A usage error is found before anything is created, opened or dialled.

| Command | Flags | Daemon | Added by |
|---|---|---|---|
| `signalbox version` | none | not needed | M0-01, exists |
| `signalbox help` | none | not needed | M0-01, exists |
| `signalbox serve` | [8.2](#82-serve) | is the daemon | M0-35 |
| `signalbox repo add <path>` | `--data-dir` | must run | M1-17 |
| `signalbox repo list` | `--data-dir` | must run | M1-17 |
| `signalbox status` | `--data-dir`, `--json` | must run | M1-44 |

### 8.2 `serve`

`signalbox serve` runs in the foreground. The start-up function lives in `internal/cli`; there is no separate assembly
package.

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `--port` | Decimal integer from 0 to 65535 | 4310 | The TCP port on `127.0.0.1`. 0 lets the system pick a free port. |
| `--data-dir` | Path | `SIGNALBOX_HOME`, else `~/.signalbox` | The data directory. In simulate mode the default is a new temporary directory ([8.4](#84-simulate-mode-and-the-data-directory)). |
| `--simulate` | Switch | off | Runs the simulator on a throwaway database. |
| `--seed` | Decimal integer from 0 to 18446744073709551615 (`uint64`) | The value in ADR-0015 (M0-34) | The seed of the simulator. Without `--simulate` it is a usage error. |
| `--dev` | Switch | off | Trusts the development origin ([8.5](#85-the-development-origin)). Changes nothing else. |
| `--lan`, `--bind` | any | - | Refused whenever they are given, `--lan=false` included. Access from another machine is M3-05. |

Both numbers are read in base 10 with `strconv.ParseUint(value, 10, bits)`, 16 bits for the port and 64 for the seed, through
`flag.Func`. Only digits are accepted, and leading zeros change nothing. `flag.Int` and `flag.Uint64` are not used: they
take `010` as 8, `0x10` as 16 and `1_000` as 1000 (run on 2026-12-26 with Go 1.27.5).

Start-up order: data directory, lock, store and migrations, services, listener on `127.0.0.1`, runtime file, listening
line. Shutdown on SIGINT or SIGTERM ends with exit 0; a second signal during shutdown exits 1 at once.

A start that fails ends what its earlier steps began, in reverse order, and exits 1: the runtime file is removed, the
listener closed, the services stopped, the store closed and the lock released. The data stays: the data directory, the
lock file, the database and every migration that was applied (`tasks/store-schema-v1/spec.md`, sections 2.2 and 3.4).
Only the temporary directory of simulate mode is removed ([8.4](#84-simulate-mode-and-the-data-directory)).

### 8.3 What `serve` prints

When the listener accepts connections and the runtime file is written, `serve` prints exactly one line of this form on
standard output:

```text
listening on http://127.0.0.1:4310
```

- The line matches `^listening on (http://127\.0\.0\.1:[0-9]+)$`. The port is the bound one, also with `--port 0`. The
  address has no trailing slash.
- It is a public interface: the harness of M0-40 reads it. A reader looks for the line that matches and ignores other
  lines, because M2-03 prints a second one after it. No other line on standard output begins with `listening on`.

| Situation | Standard error | Exit |
|---|---|---|
| No `index.html` is embedded | `signalbox serve: UI not built; run make web`. The daemon runs on. | - |
| `--lan` or `--bind` is given | `signalbox serve: --lan is not available in V1; the daemon listens on 127.0.0.1 only` (or `--bind`) | 1 |
| The port is not a decimal number from 0 to 65535 | A message that names `--port` and the value | 1 |
| `--seed` without `--simulate` | A message that names both flags | 1 |
| The port is in use | A message that names the port. No other port is tried, the lock is released, and no runtime file is left. | 1 |
| Another daemon holds the lock | A message that names the data directory | 1 |

Of these texts only the first two are fixed word for word.

### 8.4 Simulate mode and the data directory

| Case | What happens |
|---|---|
| `--simulate` without `--data-dir` | A new directory from `os.MkdirTemp` with the prefix `signalbox-simulate-`. A clean shutdown removes it, and so does a start that fails. After a crash or a second signal it stays in the temporary directory of the system. |
| `--simulate --data-dir <dir>` | The database, lock and runtime file go into `<dir>`, which is created with mode 0700 if it is missing. It is never removed. |
| `<dir>` resolves to the default directory `~/.signalbox`, symlinks followed | Exit 1. Nothing is changed. |
| `<dir>` already holds a database | Exit 1. Nothing is changed. So each run with `--data-dir` needs an empty or a new directory. |
| `SIGNALBOX_HOME` is set | It is not read in simulate mode, and the directory it names is not created or opened. |

`repo` and `status` find a simulator only through `--data-dir`. A person who wants to use them starts the simulator with
that flag.

### 8.5 The development origin

`serve --dev` trusts exactly one origin beside its own: **`http://127.0.0.1:5173`**.
The value is copied by M0-14, M0-29, M0-35 and M0-36, and is changed here first.

| Part | Value |
|---|---|
| Scheme | `http` |
| Host spelling | `127.0.0.1`, not `localhost` |
| Port | 5173, with `strictPort: true`: Vite stops when the port is taken and never moves to another one |

The matching part of `web/vite.config.ts` (M0-36):

```ts
server: {
  host: '127.0.0.1',
  port: 5173,
  strictPort: true,
  proxy: { '/api': 'http://127.0.0.1:4310' },
},
```

- The proxy is written in this string form, or as an object with `changeOrigin: true`. The daemon then sees its own
  address in `Host` (run on Vite 8.4.6 during the review of the plan). So `--dev` widens the Origin check only. The
  Host allow-list never changes.
- The browser sends `Origin: http://127.0.0.1:5173` with a write, which differs from `Host`. That is why the exception is
  needed.
- Open `http://127.0.0.1:5173`, not `http://localhost:5173`: the daemon refuses a write from the second.
- The proxy target is fixed, so `serve --dev` has to run on port 4310. With another port the daemon runs, and the
  development page does not reach it.

### 8.6 `repo` and `status`

- Both find the daemon through the data directory: `--data-dir`, else `SIGNALBOX_HOME`, else `~/.signalbox`. The address
  comes from the runtime file in it. There is no address flag, and no environment variable or default port is tried: an
  address means nothing to the socket that M2-04 brings (`tasks/store-schema-v1/spec.md`, section 2.5).
- No runtime file, or no connection at its address, is the failure "daemon not running": exit 1, nothing on standard output,
  and a message that names the data directory and `signalbox serve`. The commands create nothing.
- `repo` without `add` or `list`, and `repo add` without a path, are usage errors. The line of `repo list` is fixed in
  `tasks/M1-17/spec.md`.

`signalbox status` makes these requests, in this order:

| # | Request | Used for |
|---|---|---|
| 1 | `GET /api/v1/meta` | Proof that a Signalbox daemon answers, the contract version, the server time |
| 2 | `GET /api/v1/tasks` (M1-27) | The lines, or the output of `--json` |
| 3 | `GET /api/v1/repos` (M1-27) | The display name for each `repoId`, because a task carries only the id. Not sent with `--json`. |

The repositories come last, so that the repository of every task of request 2 is in answer 3, unless it was removed in
between. Each of these failures exits 1 with one message on standard error. Nothing is on standard output, because
`status` prints only after its last request has succeeded:

| Failure | The message after `signalbox status: ` |
|---|---|
| No runtime file, or no connection | "daemon not running", as above |
| No complete answer within 5 seconds, counted for each request | Names the address and the 5 seconds |
| An error envelope from the daemon, on any request | Its code and its message, escaped |
| Answer 1 is not a meta document: no JSON, no integer `contractVersion`, or no `serverTime` | Says that the program at the address is not a Signalbox daemon |
| Answer 2 or 3 has another status than 200 without an envelope, or cannot be decoded | Names the route |

The deadline of the `repo` commands is fixed in `tasks/M1-17/spec.md`, because the daemon runs git for `repo add`.

`signalbox status` prints one line for each task, in the order of `GET /api/v1/tasks`. **The format is fixed here**, and
`tasks/M1-44/spec.md` links it. There is no header, no padding and no color. The seven fields are separated by one tab
(U+0009). A tab or a line break inside a text is escaped, so a line always has six tabs.

| # | Field | Source | Form |
|---|---|---|---|
| 1 | Repository | `displayName` of the repo whose `id` is `repoId` | text, escaped; the id itself when answer 3 has no such repo |
| 2 | Title | `title` | text, escaped |
| 3 | Stage | `stage` | the wire value, such as `in_review` |
| 4 | Control | `control.desired`, `enforcement.mode`, `control.observed` | the wire value of `control.desired`; when it is `paused` or `stopped`, followed by ` advisory` if `enforcement.mode` is `advisory_only`, whatever `control.observed` holds, else by ` requested` if `control.observed` is null or another value |
| 5 | Health | `healthState` | the wire value |
| 6 | Heartbeat age | Server time of the meta route minus `lastHeartbeatAt` | `45s` below a minute, `12m` below an hour, `3h` below a day, else `2d`; rounded down; a negative age is `0s`; `unknown` when null |
| 7 | Spend | `cost` | US dollars with two decimals and the source: `$1.24 estimated`, `$1.24 reported`, `$1.24 simulated`; `unknown` when the source is `none` or the amount is null |

Example, with tabs shown as `<TAB>`:

```text
payments-api<TAB>Fix the retry loop<TAB>working<TAB>running<TAB>healthy<TAB>45s<TAB>$1.24 estimated
web-shop<TAB>feat/cart<TAB>needs_you<TAB>paused requested<TAB>stale<TAB>7m<TAB>unknown
web-shop<TAB>docs/readme<TAB>working<TAB>paused advisory<TAB>healthy<TAB>2m<TAB>$0.37 reported
web-shop<TAB>feat/search<TAB>working<TAB>running<TAB>healthy<TAB>3s<TAB><$0.01 estimated
```

- **Control.** A held task prints one of three forms, the ones that the table of section 7.4 of the wire contract gives
  the UI. With the mode `advisory_only` it prints `paused advisory` or `stopped advisory`, whatever a runner
  acknowledged: the daemon cannot enforce that hold, so the line never shows the state alone. With any other mode the
  word ` requested` marks a pause or a kill that is not confirmed: it stays until `observed` equals `desired`, and then
  the state stands alone. A released task prints `running` alone, whether or not anything has confirmed the release, and
  so does a task that was never held.
- **Amounts** are integer micro-USD on the wire. A known zero prints `$0.00 estimated`. More than zero and less than a cent
  (1 to 9999) prints `<$0.01 estimated`. Every other amount is rounded half up to cents. A known amount always carries the
  word for its source; `unknown` never does.
- `estimated` stands for the source `transcript_estimate`, `reported` for `runner_reported`, `simulated` for `simulator`.
  Those names and the field names in the tables are from the wire contract,
  [`tasks/wire-contract-v1/spec.md`](../wire-contract-v1/spec.md) (M0-10), sections 6 and 7.1 to 7.4. If gate M0-18
  changes the contract, its names win and the output words stay.
- `--json` prints the body of `GET /api/v1/tasks`, byte for byte. Scripts use this form.
- No tasks: nothing on standard output, exit 0.
- Another contract version than the one of the binary: one warning line on standard error, and the command goes on.

## 9. Coverage

The threshold is 80 percent for each of two figures. A figure is compared before rounding: 79.96 fails.
`internal/tools/covercheck` (M0-41) computes both, prints the total, the threshold, what was left out and one line for
each package or directory, and exits 1 below the threshold. A report that is missing, empty or malformed is a failure.

### 9.1 Go

```sh
mkdir -p coverage
go test -tags=integration -coverprofile=coverage/go.out ./...
go run ./internal/tools/covercheck -go coverage/go.out
```

- The figure is covered statements divided by all statements. One run with the tag covers the unit and the integration
  tier, because the tag adds files and removes none.
- Left out: files below `cmd/`, files below `tools/`, and generated files. A file is generated when it has the line that
  `go help generate` defines, `^// Code generated .* DO NOT EDIT\.$`.
- **Everything else counts, `internal/tools/` and `internal/testutil/` included.** A package without tests counts with
  zero covered statements (checked with Go 1.27.5).
- `-coverpkg` is not used: a package is covered by its own tests. Adding it would raise the figure, so it needs a change
  of this spec.
- Behavior that only runs in the built binary is not in the profile. If the figure falls short for that reason alone,
  M0-41 adds a binary built with `go build -cover`, run with `GOCOVERDIR` set to a directory under `coverage/`, and turned
  into a profile with `go tool covdata textfmt`. The three commands work on today's binary (run on 2026-12-26). How the
  two profiles are merged in `covercheck` is unverified until M0-41. Most of that code is in `cmd/`, which is left out
  anyway.
- On `develop` at `6d27daf` the figure is 100 percent (283 of 283 statements).

### 9.2 Web

```sh
cd web && npm run test -- --coverage
cd .. && go run ./internal/tools/covercheck -web web/coverage/coverage-summary.json
```

- The figure is covered lines divided by all lines of the logic files: `web/src/**/*.ts`. The Vitest configuration names them
  with `coverage.include: ['src/**/*.ts']`.
- **A logic file that no test loads counts with zero covered lines**, as in Go. That is why `coverage.include` is required:
  "By default only files covered by tests are included" (type file of Vitest 5.1.2), and its code looks for untested files
  only when the option is set. Without it such a file is missing from the figure and the gate passes.
- The configuration adds the reporter `json-summary`, which writes the summary file. It is not one of the defaults (`text`,
  `html`, `clover`, `json`).
- Left out: React component files (`*.tsx`), test files (`*.test.ts`) and the generated `web/src/types/api.ts`. The list
  is written once, in the Vitest configuration. Rendered behavior is tested in Playwright
  ([ADR-0012](../../docs/adr/0012-test-architecture.md)).
- So logic does not belong in a `.tsx` file. A reviewer looks for that, because the gate cannot see it.
- The report of `@vitest/coverage-v8` is unverified: the file name above, and that an untested file is in it. M0-41 settles
  both with one real report of a copy that has a logic file without a test.

A first figure below 80 percent blocks M0-41. Neither the threshold nor the list of exclusions is changed to pass.

## 10. Acceptance table

`docs/acceptance.md` (M0-41) has one table that maps each acceptance criterion of a milestone to its proof. A test in
`internal/tools/repocheck` parses it and runs in the unit tier.

```text
| Id | Criterion | Test | File |
|---|---|---|---|
| EX-M0-2 | The fresh-clone job passes with no Node installed | hosted: fresh-clone | `.github/workflows/ci.yml` |
| EX-M0-5 | `make gen-check` reports no drift | `should_fail_gen_check_when_a_go_field_is_added_without_regenerating` | `internal/tools/gents/gents_test.go` |
| EX-M0-6 | The gates of M0 are done | person: M0-43 | `tasks/v1-plan/todo.md` |
```

| Cell | Rule |
|---|---|
| Id | `AC-M<n>-<k>` when the plan gives the criterion such an id, else `EX-M<n>-<k>` for exit criterion `<k>` of milestone `<n>`. An id occurs once. |
| Criterion | One sentence, not empty, without a vertical bar |
| Test | One of three forms: one or more test names, each in backticks, separated by `, `; `hosted: ` and one or more job names, separated by `, `; `person: ` and the gate or task |
| File | One path in backticks from the repository root, or as many paths as there are test names, in the same order, separated by `, ` |

The check fails when:

- a row has another number of cells, an empty cell, an id of another form, or an id that occurs twice;
- a test name does not occur as a whole word in its file, or the file is not a `*_test.go` file, a test file below
  `web/src/` or a file below `web/e2e/`;
- a `hosted:` row names a job that its workflow file does not define;
- a `person:` row names a file that does not exist;
- the table has no row.

`hosted:` and `person:` are the markers for a criterion that no test on a developer machine can prove. In M0 these are exit
criteria 1 (`hosted:`, with the six required jobs), 2 (`hosted: fresh-clone`) and 6 (`person: M0-43`). A task that adds a
row with a marker says in its notes why no test can prove the criterion.

The names are those the tests were delivered with, not those on a task card. The check cannot see a criterion that nobody
added. The task that adds the rows of a milestone (M0-41, M1-45, M1-46, M2-38, M2-60) compares them with the exit criteria
of the plan and says so in its notes.

## 11. Tests on a shared runner

A test that measures time against a budget fails on a developer machine and only reports on a shared runner. The one switch
is the environment variable `CI`: GitHub sets it to `true` in every run (Actions variables reference). Such a test reports
when `CI` is `true` and fails otherwise. It prints the measured value in both cases. No other variable is used for this,
and `CI` changes nothing else in a test of this repository. Planned users: M1-46 (the 3-second start) and M2-61 (the hook
latency). `make ci` does not set `CI`.

The 3-second criterion (product spec, line 477) is measured from the start of a built binary to the first visible card.
`go run ./cmd/signalbox serve --simulate` includes compile time and is not measured. It shows the UI only after
`make web`.

## 12. Accessibility checks

The baseline is [ADR-0025](../../docs/adr/0025-accessibility-baseline.md). For M1-45 this spec adds:

- The scans and keyboard runs are Playwright files below `web/e2e/`. `make e2e`, and so the `e2e` job, picks them up. The
  Makefile and the workflow do not change, so no workflow request is needed.
- The scan uses the axe tags that ADR-0025 lists and fails on impact serious or critical. A lower impact is reported.
- No rule is turned off and no element is excluded without a reason beside it in the code.
- Task M1-50 builds the control "Pause live updates" that ADR-0025 requires (WCAG 2.2.2, Level A). The plan got that task
  on 2026-12-26, after this spec was drafted. M1-45 checks each route while updates are paused.
- `docs/acceptance.md` gets the row `EX-M1-6`. `docs/manual/accessibility-checklist.md` is the checklist for the person at
  gate M1-47.

## 13. Licence position

The README (M0-44) uses these words: "Signalbox is unlicensed: this repository holds no licence file. It is built from
source, and no binary is published." That is option (a) of D-03. ADR-0026 (M2-65) records it with the platform matrix.
Until the owner decides otherwise, no task adds a licence file, a release, a tag or a signed binary.

## 14. Edge cases

| Case | Expected |
|---|---|
| A clone without Node and without a UI build | The three Go commands pass, and the binary serves the page "UI not built" |
| `web/node_modules/` exists | `go build ./...`, `go vet ./...` and `make fmt-check` do not look into it (`ignore` line in `go.mod`, named directories in the Makefile) |
| `web/dist/` holds an old UI | `make build` embeds it. `make e2e` and `make release-check` build the UI first. |
| `web/dist/.placeholder` is deleted and nothing else is there | `go build` fails and names the pattern `all:dist`. `git status` shows the deletion; `git restore web/dist/.placeholder` repairs it. |
| Two daemons on one data directory | The second exits 1 on the lock |
| Two daemons on two directories and one port | The second exits 1 on the port |
| Port 5173 is taken | `npm run dev` stops. It does not move to 5174, whose origin the daemon would refuse. |
| A `node` in a system directory of the runner | [6.3](#63-the-fresh-clone-job) |
| A tag of an action has moved | The task that writes the workflow stops; the sheet changes first |

## 15. Recovery

The tasks under this spec store no user data, with one exception: `serve` (M0-35) opens and migrates the database of the
user. Affected records, failure detection and restore steps are in the recovery plan of `tasks/store-schema-v1/spec.md`,
which a person confirms at gate M0-18. `serve --simulate` never opens that database ([8.4](#84-simulate-mode-and-the-data-directory)),
and the only directory a command removes is a temporary one that it made itself.

A wrong Makefile target, workflow or embed file is undone by reverting its commit. `web/node_modules/`, `web/dist/`,
`bin/` and `coverage/` can be rebuilt at any time.

## 16. Acceptance criteria and verification

Each criterion is checked by the task in the last column, with the test or the command in the third.

| Id | Criterion | Test or command | Task |
|---|---|---|---|
| FC-01 | `make ci` runs the steps of 5.2 in order and exits non-zero when one fails | `make ci`; once with an unformatted Go file planted below `internal/` | M0-19, M0-41, M2-65 |
| FC-02 | Every action is pinned to the SHA of its row, the permissions are read-only, no secret is named, and the Go version matches `go.mod` | `go test -race ./internal/tools/repocheck/` | M0-19 |
| FC-03 | On a clone without Node and without a UI build, `go build ./...`, `go vet ./...` and `go test ./...` pass with a `PATH` on which neither `node` nor `npm` runs | The job `fresh-clone`; locally the script of 6.3 with `bash -e` in a new clone | M0-19, kept by M0-37 |
| FC-04 | In that state the binary serves the page "UI not built" with status 503 | `should_serve_ui_not_built_page_when_dist_holds_only_the_placeholder` | M0-37 |
| FC-05 | The module checks run in the `go` job and in `make ci` | `make mod-check`; once with an unused requirement added to `go.mod` in a copy, where it fails | M0-19 |
| FC-06 | A UI build leaves git clean and the placeholder in place | `make web && test -z "$(git status --porcelain)" && test -e web/dist/.placeholder` | M0-37 |
| FC-07 | A missing asset is a 404 without the page, and an existing one is immutable | `should_return_404_when_asset_is_missing_and_immutable_cache_header_when_it_exists` | M0-37 |
| FC-08 | An unknown path below `/api/` is a JSON 404 and never the page | `should_return_json_404_when_unknown_api_path_is_requested` | M0-37 |
| FC-09 | A dot-file is never served | `should_refuse_dot_file_when_requested` | M0-37 |
| FC-10 | `serve --port 0` prints the listening line of 8.3 with the bound port | `should_print_chosen_port_when_port_zero_is_given` | M0-35 |
| FC-11 | `--lan`, `--bind`, an unknown flag and every malformed value (`0x10` and `1_000` included) exit 1, never 2 | `should_exit_1_with_message_when_lan_or_bind_flag_is_given`, `should_exit_1_and_never_2_when_flags_are_unknown_or_malformed` | M0-35 |
| FC-12 | Simulate mode never creates, opens or changes the default data directory | `should_not_create_default_data_directory_when_simulate_runs`, `should_leave_existing_database_untouched_when_simulate_runs` | M0-35 |
| FC-13 | `--dev` trusts `http://127.0.0.1:5173` and no other origin | `should_trust_exactly_the_fixed_vite_origin_when_dev_flag_is_set` | M0-35 |
| FC-14 | The Vite server uses the fixed port or does not start | `npm run dev` in `web/` while another program holds port 5173 | M0-36 |
| FC-15 | The web workspace installs from the lockfile with scripts disabled and passes both audits | `npm ci --ignore-scripts && npm audit --audit-level=high && npm audit signatures` in `web/` | M0-36, M0-40, M0-41, M1-45 |
| FC-16 | The browser suite starts its own binary, reads the listening line and never uses port 4310 | `make e2e`; `should_fail_setup_with_the_binary_output_when_no_address_line_arrives` | M0-40 |
| FC-17 | Go coverage below 80 percent fails, with `internal/tools/` counted and `cmd/`, `tools/` and generated files left out | `should_fail_when_go_coverage_is_below_80_percent`, `should_leave_out_cmd_tools_and_generated_files_when_computing_go_coverage` | M0-41 |
| FC-18 | Web logic coverage below 80 percent fails, and a logic file that no test loads counts with zero covered lines | `should_fail_when_web_logic_coverage_is_below_80_percent`; `make web-cover` in a copy with one added logic file that no test loads, whose report lists it with zero covered lines | M0-41 |
| FC-19 | The acceptance table names only tests that exist, and marks what only a hosted job or a person can prove | `should_fail_when_acceptance_table_names_a_test_that_does_not_exist`, `should_fail_when_acceptance_table_row_is_malformed_or_an_id_repeats` | M0-41 |
| FC-20 | `status` prints one line of seven fields for each task, and never `$0.00` or `0s` for an unknown value | `should_print_one_line_per_task_when_daemon_has_tasks`, `should_print_unknown_when_heartbeat_is_null_or_cost_source_is_none` | M1-44 |
| FC-21 | `status` without a daemon exits 1, names the data directory and creates nothing | `should_exit_1_with_message_when_no_daemon_is_running`, `should_not_create_data_directory_when_status_runs_without_a_daemon` | M1-44 |
| FC-22 | No view of M1 has a serious or critical accessibility violation | `should_report_no_serious_or_critical_violation_when_each_route_and_overlay_is_scanned` | M1-45 |
| FC-23 | Four cgo-off binaries build, the linux ones are static, and a Go patch release below 1.27.5 is refused | `make release-check` | M2-65 |
| FC-24 | The six required jobs are green on GitHub, and a person has made them required | `gh run list --workflow ci.yml`, run by the owner after an authorised push | M0-43 |
| FC-25 | Without an embedded `index.html`, `serve` prints the fixed line of 8.3 on standard error and runs on | `should_say_that_the_ui_is_not_built_when_index_is_absent` | M0-35 or M0-37, whichever merges second |
| FC-26 | A busy port and a held lock each exit 1, and no other port is tried. After a busy port the lock is free and no runtime file is left. With a held lock the runtime file of the running daemon stays as it was. | `should_fail_with_address_in_use_when_port_is_busy`, `should_exit_1_with_lock_held_message_when_a_second_instance_starts` | M0-35 |
| FC-27 | SIGTERM ends with exit 0 and no runtime file; a second signal during shutdown exits 1 at once | `should_remove_runtime_file_and_exit_zero_when_sigterm_arrives`, `should_exit_1_at_once_when_a_second_signal_arrives_during_shutdown` | M0-35 |
| FC-28 | Simulate mode refuses a `--data-dir` that holds a database or resolves to the default directory, and changes nothing in it | `should_leave_existing_database_untouched_when_simulate_runs`, with one case for each refusal | M0-35 |
| FC-29 | A method other than `GET` and `HEAD` on a UI path is a 405 with `Allow: GET, HEAD`, once the request has passed the request floor (7.3) | `should_return_405_when_method_is_not_get_or_head_on_a_ui_path` | M0-37 |
| FC-30 | A client route gets `index.html` as `text/html` with `no-cache`, and each asset gets the type of 7.3 | `should_serve_index_with_no_cache_when_path_is_a_client_route`, `should_send_security_headers_and_content_type_when_index_or_asset_is_served` | M0-37 |
| FC-31 | No path leaves `dist`: outside `/api` a plain `..` is a 307 to the clean path, an encoded one a 404 | `should_not_serve_outside_dist_when_path_has_dot_dot_segments` | M0-37 |
| FC-32 | `status` exits 1 with nothing on standard output on an error envelope, on an answer that is not from a Signalbox daemon, and when 5 seconds pass | `should_exit_1_with_code_and_message_when_daemon_returns_an_error_envelope`, `should_exit_1_when_answer_is_not_a_signalbox_meta_document`, `should_exit_1_when_daemon_does_not_answer_in_time` | M1-44 |
| FC-33 | `status` prints the forms of 8.6 for a repo without a match, an unconfirmed pause, an advisory hold that a runner acknowledged, an unconfirmed release, a known zero and less than a cent | `should_print_repo_id_when_no_repo_matches`, `should_print_requested_when_control_is_not_confirmed`, `should_print_advisory_when_the_mode_is_advisory_only`, `should_print_running_alone_when_release_is_not_confirmed`, `should_print_the_source_when_cost_is_zero_or_below_a_cent` | M1-44 |

## 17. Unverified

| # | Unverified | Settled by |
|---|---|---|
| 1 | Where the `ubuntu-24.04` image keeps `node` and `npm`; 6.3 works in both cases | The first hosted run of M0-19 |
| 2 | That Playwright starts Chromium on the Arch-based developer machine | M0-40 |
| 3 | Whether the hosted image needs system packages for Chromium. If so, the sheet changes first (`--with-deps`). | The first hosted run of M0-41 |
| 4 | The report format and file name of `@vitest/coverage-v8`, and that a file which no test loads is in the report | M0-41 |
| 5 | Merging the profile of a covered binary into the Go figure | M0-41, if it is needed |
| 6 | That the label `macos-26` works for this repository. The readme of the runner images lists it (read on 2026-12-26). | M2-65 |
| 7 | `make test` on macOS, with its make and its C compiler | M2-65 |
| 8 | `npm ci --ignore-scripts` and `npm audit signatures` on the real packages | M0-36 |
| 9 | That the integration tier passes on git 2.45.1, the oldest version the sheet accepts. Verified on 2026-12-27 for the tests that existed then, as before on 2.45.0 | M0-19, with the runs of [6.4](#64-what-a-local-run-proves) |

## 18. Decisions and what changes otherwise

| Decision | Default used here | If the owner chooses otherwise |
|---|---|---|
| D-01, delivery | (c): one area spec for several tasks, approved in a batch at M0-18; only production code counts toward 400 lines | (a): test code counts too, and M0-46 splits tasks. A spec for each task: each `tasks/<task-id>/spec.md` gets its own approval. This document stays. |
| D-03, toolchain | (a): `gofmt` and `go vet` only, Vitest in a Node environment, Playwright on Chromium, unlicensed, built from source | (b) a Go linter: one more target, one more step in `go`. (d) jsdom: `*.tsx` files enter the web figure. A licence: section 13 and ADR-0026 change. |
| D-05, build shape, simulator isolation and accessibility | (a): `web/embed.go` with a tracked placeholder; the simulator runs in the daemon on its own throwaway database and never touches the default data directory; WCAG 2.2 AA | (b) a build tag: sections 5, 6.3 and 7 change, and `go build ./cmd/signalbox` gives a binary without the UI. (c) the simulator shares the real database: sections 8.4 and 15, FC-12 and FC-28 change, and `serve --simulate` can then alter a person's data. |

Choices of this spec that no decision names. The owner can object to each at M0-18:

| Choice | Why |
|---|---|
| Both caches of the setup actions are off | Section 6.2. The price is slower jobs. |
| The macOS job runs every night | Finding V2-31 asks for "at least nightly". Weekly is one line in `macos.yml`. |
| `push` to `develop` starts CI | The first hosted run then needs no pull request |
| 503 for the page "UI not built" | A program can tell it from the UI |
| The `status` line is fixed here and not in M1-44 | It is a public interface, and only an area spec is approved at a gate |
| `status` prints ` advisory` after the state of a held task whose mode is `advisory_only`, also when a runner acknowledged the hold | Section 7.4 of the wire contract never shows the confirmed state for that mode. The other form is the label of the card, "held (advisory)", in place of both words. |
| `127.0.0.1:5173` as the development origin | The daemon uses the same host spelling, and `localhost` can also mean `::1` |
| The oldest git, 2.45.1, is tried in recorded runs by hand and in no CI job (6.4) | The card of M0-19 asks for one run, and M1-16 repeats it for the collectors. A job would try every later change on the oldest git, the collectors included. It needs a source for that version on the runner, and the sheet has none. |

## 19. Traceability

| Item | Addressed in |
|---|---|
| V2-27, embedding | 7, ADR-0001, FC-03 to FC-09. Dev-mode check: M0-39. Reload on a new build: M1-35. Release check: 5.3. Build time: M0-26. The 3-second criterion: 11. |
| V2-31, scaffolding | 4, 5, 6, 13. The ignore file and the first targets exist (M0-45). README: M0-44. Traces: not uploaded, 6.2. Proposed `AGENTS.md` edit: M0-41. |
| V4-06, test architecture | ADR-0012, 9, 10, 11. The clock and the tiers exist (M0-03). Git and `gh` fixtures: M1-13. |
| V4-03, web tests | ADR-0012, 9.2, 5.1. The browser harness: M0-40. The Milestone 1 browser tests: M1-45, M1-46. |
| V3-28, accessibility | ADR-0025, 12. Contrast test: M1-32. Scans: M1-45. Manual pass: M1-47. The control that pauses live updates: M1-50 (ADR-0025). |
| V4-10, specs before code | This document, one spec for nine tasks; 3, 18 |
| D-01, D-03, D-05 | 18 |

## 20. Sources

- The V1 plan (`tasks/v1-plan/plan.md`, which gate M0-16 adds): sections 1 to 6. The spec review
  (`tasks/v1-plan/spec-review.md`): the findings of section 19.
- [`signalbox-spec.md`](../../signalbox-spec.md): lines 28 to 56, 458, 470, 477 and 508 to 516.
- What exists: the [`Makefile`](../../Makefile), [`docs/testing.md`](../../docs/testing.md),
  [`tasks/M0-45/todo.md`](../M0-45/todo.md), [`tasks/M0-03/todo.md`](../M0-03/todo.md).
- Read on 2026-12-26: `action.yml` of the three actions and `docs/advanced-usage.md` of `actions/setup-go` at the pinned
  commits; the readmes of `actions/runner-images` for the labels and for Ubuntu 24.04; in the GitHub documentation the
  variables reference, the events reference (`schedule`), and the page on required status checks (skipped workflows and
  skipped jobs).
- Runs on this machine: listed in [`tasks/M0-09/todo.md`](../M0-09/todo.md).
