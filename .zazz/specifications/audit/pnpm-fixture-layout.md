# pnpm command test fixtures

The owner requested smaller handwritten files. The 1,983-line `audit/cli/pnpm_commands_shapes_test.go`
includes a single list of project fixtures spanning over 1,600 lines. Separate this catalog by scenario.
One independent PR on `audit-pnpm-files` against `stage`, estimated 6–12 counted files. Follow
[code structure](../../standards/code-structure.md#3-contextual-splitting), [testing](../../standards/testing.md)
and [the standards index](../../standards/index.yaml).

## Scope

One implementer updates the `audit/cli/pnpm_commands_shapes_test.go` entry point and adds seven
`audit/cli/pnpm_commands_shapes_*_test.go` files for related scenarios and input builders. The lead adds
this contract at `audit/pnpm-fixture-layout.md` under the specifications directory and updates the
[specification index](../spec-index.md) so reviewers can find the acceptance checks.
Keep the integration build constraint, package, original entry point, example names, case order, literal values,
expected commands and reasons. Group related cases under named test helpers. Keep seeded generation and
external trial loading separate from static cases. Leave production code and third-party sources untouched.

## Acceptance

1. Compare every ordered static case using Go's parser and formatter without comments. Compare actual constructed
   values from the base and head in a temporary in-package test using `reflect.DeepEqual`. Confirm that a changed
   expectation or swapped pair fails the check. Do not change the fixture inputs or expected outcomes.
2. Each resulting file stays under 1,000 lines. Aim below 700 by grouping cases by purpose.
   Run `go test -count=1 ./audit/cli`, `go test -tags pmintegration -run '^$' ./audit/cli` and
   `go vet -tags pmintegration ./audit/cli`. The tagged compile and local equality test require no installs,
   package registry or actual package manager run. Keep the evaluation offline.
3. Check `gofmt`, whitespace, links, `docguard`, `mdlint` and `prsize` with and without the body. Require
   independent review and passing CI before human review. Revert this PR to restore the original test layout.
