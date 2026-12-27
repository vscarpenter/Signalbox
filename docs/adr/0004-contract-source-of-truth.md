# ADR-0004: Contract source of truth and TypeScript generation

- Date: 2026-12-26
- Status: Proposed
- Deciders: Repository owner, at gate M0-18

## Context

The product spec writes the wire types as TypeScript and asks for a Go copy that never drifts.
[`signalbox-spec.md`](../../signalbox-spec.md), line 99: "Define canonical Go structs with strict `json:"..."`
tags in `internal/domain/types.go` and mirror them in `web/src/types/api.ts` (verified via shared JSON fixture
contract tests so Go and TypeScript never drift)". The line does not say which side leads when they differ.

Finding V2-09 of the spec review shows that shared fixtures cannot do this alone:

- TypeScript types do not exist at run time, so a test that parses a fixture says nothing about `api.ts`.
- A compile-time check fails as well. With TypeScript 6.0.3 the reviewer assigned an imported JSON fixture to
  an interface with a union-typed field and got error TS2322, because the import types its strings as
  `string`; `satisfies` failed with TS1360. The review did not test TypeScript 7, and the plan uses 7.1.2
  (M0-36). Whether 7.1.2 behaves the same is unverified; decision 7 does not depend on the answer.
- Decoding the fixtures strictly in Go proves that they are a subset of the structs, not that every member
  and every enum value is covered.

The review asks for one recorded mechanism: Go as the single source with a generator kept in the repository,
or hand-written types with run-time guards. A third-party generator needs the approval that `AGENTS.md`
requires for every dependency. The area spec,
[`tasks/wire-contract-v1/spec.md`](../../tasks/wire-contract-v1/spec.md), defines the types. This record
decides where their one definition lives in code.

## Decision

1. The Go types of `internal/domain` are the single source of the wire contract in code. They implement the
   type tables of the area spec, and product spec section 3 stops being a definition (amendment A-01 there).
2. A registry in `internal/domain` lists every wire type and every enum with its values (M0-21). A Go test
   fails when an exported wire type is missing from it.
3. `internal/tools/gents`, a program on the standard library only, walks the registry and writes
   `web/src/types/api.ts` (M0-22). The file is committed and never edited by hand. `make gen` writes it.
   `make gen-check` generates to a temporary file and fails on any difference; CI runs it.
4. The generator emits one interface per struct, members in Go field order under their JSON names, and an
   exported list of those names. An enum becomes an exported array of its values and a string-literal union. A
   nullable field is `T | null`; a slice is `T[]` and never nullable. An id and a `Timestamp` are `string`;
   `MicroUSD` and a count are `number`. No member is optional and none is `any`.
5. Generation stops with an error for a kind the contract does not allow: a map, an interface value, a
   float, `time.Time`, a channel, a function, and a struct or an enum that is not registered.
6. Go tests write the golden fixtures into `internal/domain/testdata/golden/`, and only with the `-update`
   flag. Every registered type has one. Those of the read model cover every enum member, and every nullable
   field as null and as a value (M0-21, M1-01, M1-02). Go tests decode each fixture back to an equal value
   and assert that no array encodes as `null`.
7. The TypeScript tests read the same fixtures as text and compare the keys of every object with the
   generated member list (M0-38). They use no typed JSON import.
8. Every enum has a complete label map in the UI, so a new member fails to compile until it has a label
   (M1-05). A value the UI does not know is kept and shown with a fallback (area spec, section 3.8).

## Consequences

Easier: a wire type is written once. A Go member added without regeneration fails CI, so the UI cannot
compile against types the daemon does not send. The fixtures are real encoder output. Neither `make gen`
nor `make gen-check` needs Node.

Harder: the project owns a generator, about 290 lines with its tests by the estimate of the M0-22 card. The
contract is limited to the kinds the generator knows, which is why `EscalationRequest.input` is JSON text
and not a JSON value. A contract change is three edits in one commit: the Go type, the fixtures and
`api.ts`. After the freeze it also needs a changelog entry (M1-05).

Unverified: that TypeScript 7.1.2 compiles the generated file. M0-36 is the first task that compiles it; a
failure there is fixed in the generator, never by editing `api.ts`. Out of scope: the route document that
`make gen` also writes (M1-03), and run-time guards in the browser.

## Alternatives

- **Hand-written TypeScript types with run-time guards.** The review's fallback. Rejected: every type is
  then written three times (Go, TypeScript, guard), and what keeps them equal is a reviewer.
- **`tygo`, a third-party generator.** Its README says: "Tygo is a tool for generating Typescript typings
  from Golang source files" (review V2-09). Rejected: a dependency that needs approval, a pin and an audit,
  for a file the in-repository program writes in about 140 lines.
- **An OpenAPI or JSON Schema toolchain.** Rejected: more dependencies and a second schema language. The
  review found `openapi-typescript` 7.13.0 with the peer dependency `typescript` "^5.x"; the plan uses 7.1.2.
- **Shared fixtures only, as line 99 has it.** Rejected for the reasons under Context.
- **TypeScript as the source, with Go generated from it.** Rejected: the daemon is the only producer of
  every value, and its encoder rules for null, arrays and integers are Go rules.
