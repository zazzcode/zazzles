# Code Structure

Use this standard for authored code, tests and scripts. [Imports](#8-imports-and-library-dependencies)
apply across languages. Sections 1, 5 and 6 cover Code Scan. For document organization,
use [Markdown structure](markdown-structure.md).

## Shared decisions and readers

Across Zazzles, start with [the shared rule](design-principles.md#2-one-rule-for-every-programming-language).
Name the question each function answers. If the same mapping or interpretation has
to change in two places, give it one owner, even across packages. Callers may add
information to its answer without working out the mapping again. Keep three
responsibilities distinct.

- **Selecting a reader.** When a capability needs language selection, give that choice
  one owner. Reuse its existing function or registration point from every caller.
  Recognizing a file and selecting a runner answer different questions. If a consumer
  works entirely from common facts, it needs no language dispatch.
- **Reading the source.** Share a reader across consumers of the same format and
  meaning. For example, a `.tool-versions` reader can take a tool name as input.
  Keep interpretation of a tool's version syntax local. A common CI provider and
  schema may allow one file walk. Two providers using YAML can mean different things
  by the same key. Preserve the kind and precision of the source. In Dependency Audit,
  distinguish a floor, range, line and exact release. A minimum version cannot
  establish which release is installed.
- **Applying policy.** Let shared logic decide status, confidence, limits and advice
  from the facts. Supply changing reference values as data with a source and date.
  A view can explain an observation without recalculating the outcome.

A language name in a label is harmless by itself. Check who makes the choice and
whether another caller repeats it. Follow the [contract rule](spec-hygiene.md#justifying-a-language-specific-conditional-in-zazzles)
even when selection is indirect. Introduce a new abstraction only when it simplifies
a demonstrated use while preserving results. If a coverage view is needed, derive
it from registrations or tests. Distinguish a registered reader from behavior a test
actually exercises.

Apply [review sizing](pr-process.md#review-passes-run-in-series) by
[impact](https://github.com/zazzcode/zazzles/issues/816#issuecomment-8127425932). A
different shared verdict for equivalent evidence normally warrants `[rock]`. Sound
routing with only a missing rationale may warrant `[pebble]`. Both block approval.
Keep stricter product checks, including those for [tracing repairs](bug-fixes.md#compare-tracing-defects-across-readers).

### Desired ✅

Two consumers need a version line. One also needs to know whether the declaration
identifies an exact release. Both can use the same mapping and keep the additional
detail where needed. See the [Audit example](../learnings/audit-java/shared-decisions.md#one-mapping-with-two-callers).

See the [Code Scan package map](../architecture/README.md#language-adapters-and-the-shared-core)
and [Dependency Audit lifecycle](../architecture/sca-design.md#runtime-lifecycle-reporting).

## 1. Package layout

The [architecture package map](../architecture/README.md#11-implemented-package-boundaries) owns package
responsibilities; new boundaries are finalized in greenlit specs. The map is not an instruction to
scaffold packages. Keep the canonical CLI entrypoint under `scan/cmd/scan` (with the thin root
compatibility wrapper at `cmd/scan`), shared CLI orchestration in `scan/cli`, and Scan
implementation under `scan/internal/`.

Rules:

- Everything lives under `scan/internal/` (or a future module's `internal/`) until there is a
  demonstrated external consumer. Do not create `pkg/` speculatively.
- `scan/cmd/` and `cmd/` packages contain only thin `main` wrappers calling `scan/cli.Run`.
  `scan/cli/` owns argument handling, dependency wiring, and exit codes; analysis logic belongs
  in `scan/internal/`.
- A package owns one concern. If describing a package needs the word "and", split it.
- Shared analysis records and provenance MUST live in `scan/internal/analysis`, independent of
  Tree-sitter and HTTP. `parse` is the language core shared by the `scan/internal/lang*` adapters
  (code at least two adapters, `Assemble` or `pipeline` use; code one language uses lives in
  that language's package). Adapters follow values and produce evidence within their bounds.
  `parse.Inventory.Runners` selects languages, `pipeline` schedules the runners and orders their errors,
  and `parse.Assemble` combines their reports. See the [change guide](../architecture/README.md#changing-a-language-reader-or-analyzer).
  `judge` owns model transport and claim gates. `walk` MUST remain independent of those stages. Future
  IR/graph/flow packages require actual consumers and a scoped contract.
- The Code Scan specification for a reader change MUST name the package that owns the syntax, the shared
  consumer and the types crossing that boundary. Keep each syntax adapter small and test it beside
  the reader. Explain each dependency on another reader with a concrete use. For example,
  `langpy` delegates literal inline scripts to `langjs` in `scan/internal/langpy/browser.go`.
  For argument containment, the JS/TS, Python and PHP collectors call `parse.HoldsUse` with
  `[]analysis.Span` and `analysis.Span` (`scan/internal/parse/value_uses.go`).
- Import cycles are a design error. Fix the boundary rather than hiding it behind an interface.
- Interfaces are declared by the consumer, not the producer, and stay small — one or two methods.
  Define an interface when there is a second real implementation (for example, a stubbed semantic adapter in
  tests), not in anticipation of one.

## 2. File size thresholds

Use [package responsibilities](#1-package-layout) to decide where Go code belongs.
A file that mixes independent responsibilities should split even when it is short.

- **Go source files.** Use 600–750 lines as a review range (owner direction, 2026-12-27).
  Around 600 lines, check which parts change together, what they depend on and how they
  are tested. By 750 lines, explain in review why the file belongs together or identify
  a boundary that simplifies the design. Keep a cohesive implementation together when
  splitting it would scatter a single responsibility or expose package internals.
- **Single function:** 60 lines is comfortable. At 100 lines, extract a function.
- **`SKILL.md`:** keep the always-loaded body under 200 lines; push detail into `references/`.

Explain justified exceptions such as generated tables or golden fixtures in a comment
so the next reader knows why they stay together. For documentation, follow
[Markdown structure](markdown-structure.md#document-length).

## 3. Contextual splitting

Split by concern. A reader should be able to understand each file on its own. For example,
keep one pipeline stage per file group inside `scan/internal/langjs` or `scan/internal/judge`.

Do not create `part1.go` / `part2.go`. Do not split a cohesive type across files just to hit a number.
Prefer moving a function to the package that actually owns its concern over splitting within a file.

## 4. Anti-slop rules

- No dead code, no commented-out blocks, no unused exported symbols "for later".
- No speculative abstraction: no interface, option struct, or generic type without a present caller.
- No duplicated logic. If two rules or two stages need the same walk, extract it once.
- No placeholder files. A file that exists but does nothing is worse than no file.
- Every exported identifier in `scan/internal/` is exported only because another package in the same
  module needs it. `scan/internal/` is not a public API.

## 5. Compute once

Parsing and graph construction dominate runtime; do not redo either.

- Parse each file exactly once per run. Cache the syntax tree for the lifetime of the file's job, and
  the extracted nodes/edges after that.
- Build relation indexes once for an analysis snapshot and reuse them across source queries.
- Retain a shared source snapshot or bounded source store for snippet extraction; do not duplicate
  full snippets on every graph node or re-read changed files against stale spans.
- Treat the compiled query set per language as process-wide state, compiled at registration.
- Reuse derived facts under complete dependency/context keys. Keep context-dependent guard and flow
  state per analysis; do not store a global safe/reachable bit on a shared node.

## 6. Determinism

Graph output must be reproducible for identical input, independent of goroutine scheduling:

- never iterate a Go map when producing ordered output — sort keys explicitly first
- never let worker completion order determine slice order; sort or index by a stable key
- no wall-clock time, random seed, or host-specific value in graph or findings output
- when parallelism is added to a stage, assert the same output as the sequential version in a test

Determinism is a correctness requirement here, not a nicety: semantic evidence bundles and the JSON report both
depend on a stable graph.

## 7. Comment and naming discipline

- Exported identifiers get doc comments starting with the identifier name.
- Comments explain *why*, not *what*. A comment restating the code is noise.
- Do not cite specifications, task IDs, or PR numbers in source comments — those live in the
  specification and the PR, not in code that outlives them.

## 8. Imports and library dependencies

Keep dependencies visible where readers expect to find them. Declare library imports
at the top of the file or module, after any required header, module documentation or
package declaration. Follow the language's syntax and use ordinary, unconditional
imports by default (owner direction, 2026-12-27).

- When a language permits conditional imports, use one only for a concrete constraint.
  If the condition is known at load time, keep the conditional with the other imports.
- Defer an import to first use only when early loading would break a requirement,
  such as making an optional feature's dependency mandatory for everyone.
- Explain the reason for an exception beside the import. Never hide a dependency
  cycle with a local import. Correct the boundary between modules.

### Go example

Imports MUST follow the `package` clause and precede other declarations.
Go does not allow conditional, function-local or deferred imports
([Go source file organization](https://go.dev/ref/spec#Source_file_organization)).
For platform-specific dependencies use a file selected by its name or by a
[build constraint](https://pkg.go.dev/cmd/go#hdr-Build_constraints).
Keep imports at the top of that file, immediately after `package`.

### Desired ✅

The [PR size tool](../../tools/prsize/main.go) puts imports directly after its package
declaration. For platform-specific Go code, keep the import with the implementation
selected by the build. The [Linux installer file](../../agent/install/publish_linux.go)
imports `runtime` at file scope. The [Darwin file](../../agent/install/publish_darwin.go)
needs no such import.
