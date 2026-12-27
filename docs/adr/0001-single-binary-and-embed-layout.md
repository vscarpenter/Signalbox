# ADR-0001: Single binary and embed layout

- Date: 2026-12-26
- Status: Proposed
- Deciders: Repository owner, at gate M0-18 (decision D-05 of the V1 plan)

## Context

The product spec asks for one binary that holds the UI: "Production builds embed `web/dist` directly inside the
compiled `signalbox` Go binary (`go build ./cmd/signalbox`)" ([`signalbox-spec.md`](../../signalbox-spec.md), line 35).
It does not say where the embed directive lives, or what a Go build does before the UI is built. `AGENTS.md` lists
that as undecided. Finding V2-27 of the spec review reports the traps. These were run again for this record on
2026-12-26 with Go 1.27.5, in a scratch clone:

- An embed pattern cannot leave its package directory. So the directive has to be in a package whose directory contains
  `dist` (`go doc embed`: "Patterns may not contain '.' or '..'").
- Without `web/dist`, `go build`, `go vet` and `go test ./...` fail for the embedding package:
  `pattern all:dist: no matching files found`. With an empty directory they fail with "contains no embeddable files".
- With only a dot-file in it, the pattern `dist` fails with that second message, and `all:dist` works.
- `dist` leaves out every name that begins with `_` or `.`, without a message. `all:dist` includes them. A bundler chunk
  with such a name would work in development and be missing from the binary.

From the review, not run again: a directory with a `go.mod` cannot be embedded, and Vite empties its output directory on
every build, which deletes a placeholder in it. That Vite 8.4.6 copies `web/public/.placeholder` back was run on
2026-12-26 in a scratch project.

## Decision

1. Signalbox ships as one binary with the UI inside. `make build` builds it with cgo off.
2. The directive is `//go:embed all:dist` in `web/embed.go`, package `web`. There is one build configuration and no
   build tag.
3. `web/dist/.placeholder` is tracked in git, and it is the only tracked file there. A copy in `web/public/` lets each UI
   build put it back. The built UI is never committed.
4. A binary without `index.html` works. It answers UI paths with a built-in page, "UI not built", that names `make web`.
   `serve` prints a line about it on standard error when it starts. `signalbox version` keeps its one line and does not
   report it.
5. No Go target needs Node. `make build` does not build the UI: the binary with the UI is `make web`, then `make build`.
6. `/api/` never falls through to the UI. Hashed assets are a file or a real 404, and every other page path gets
   `index.html`.

The code, the order of the handler rules, the cache headers and the texts are in
[`tasks/foundation-ci/spec.md`](../../tasks/foundation-ci/spec.md#7-embedded-ui-and-static-handler), section 7.
M0-37 builds them.

## Consequences

Easier: a fresh clone builds, vets and tests with Go alone, and the job `fresh-clone` keeps it so. The command in the
product spec, `go build ./cmd/signalbox`, stays right. Every Go build compiles the embedding file, so it cannot rot.

Harder:

- A person can ship a binary without the UI, or with an old one, and the build says nothing. Three things catch it: the
  line that `serve` prints for a missing UI, `make e2e`, and `make release-check` (M2-65). The last two build the UI
  first.
- The placeholder needs care: two copies, one ignore rule, and a check that a UI build leaves git clean.
- `web/` is an npm workspace and a Go package at once. It must never hold a `go.mod`.
- Every change of the UI needs a new Go build before the binary shows it. In development the Vite server is used instead.

Out of scope: the router ([ADR-0003](0003-standard-library-router.md)), the SQLite driver and cgo-off builds in general
(ADR-0002), and release files (ADR-0026).

## Alternatives

- **A build tag with a stub file system** (option (b) of D-05). Nothing below `web/dist` is tracked. Rejected: the
  command in the product spec then gives a binary without the UI even when `web/dist` exists (finding V2-27), and a
  default `go vet` and `go test` never compile the embedding file.
- **Commit `web/dist`.** Rejected: every UI change would carry generated files, and parallel branches would conflict in
  them.
- **`go generate` runs the UI build.** Rejected: Go builds would then need Node.
- **`make build` depends on `make web`**, as finding V2-27 suggests. Rejected: a person with Go alone could not run
  `make build`, and the `nocgo` job would need Node.
- **`signalbox version` reports whether the UI is embedded**, also from V2-27. Rejected: programs read that one line. The
  person who starts `serve` is the one who needs to know.
- **Serve the UI from a directory beside the binary.** Rejected: it is not the single binary that the product spec asks
  for.
