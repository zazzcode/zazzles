# Python value collection by responsibility

While integrating the Python changes, the owner asked for maintainable language boundaries and cleanup.
The Python reader currently puts value collection, binding and call facts into 1,215 lines in one file.
A second open, collect and close path exists solely to let tests ask about calls before the parse trees close.
Separate those responsibilities without changing which calls the reader follows.

## Scope and ownership

One draft on `scan-python-context-tests` ([#654](https://github.com/zazzcode/zazzles/pull/654)) so the
[context controls](python-call-context.md) travel with the change. Estimate 6–7 counted files on
`scan-python-value-layout`. Read [code structure](../../standards/code-structure.md#3-contextual-splitting),
[testing](../../standards/testing.md), [the argument contract](argument-use-containment.md) and the
[standards index](../../standards/index.yaml). The architecture lead owns this specification, its index
and the shared API map. One implementer owns the four Python files. The owner decides when to merge.

- Keep the collection walk and its context in `langpy/value_uses.go`. Group binding and receiver helpers
  in `value_bindings.go` and call facts in `value_call_facts.go` in that same package. Remove the duplicate
  test-only callback wrapper. The existing test helper can query the open set directly and must close it.
- Name the existing shared argument and return helpers in `parse/core_api.go`, with their caller obligations.
  Leave `parse.HoldsUse`, the span ordering, receiver spelling, return selection and all public APIs intact.
- Leave [lookup and method work](https://github.com/zazzcode/zazzles/pull/666), the
  [earlier values change](https://github.com/zazzcode/zazzles/pull/663) and analyzer behavior with their owners.
  No additional traversal, framework rule, file discovery, import policy, adapter or cross-language dependency.
  No changes to fixtures, output formats or stored reference results.

## Acceptance

1. Parse the parent's `value_uses.go` and the three resulting files with Go's `go/parser`.
   Compare the sorted non-import declarations including function bodies, ignoring comments and the
   deleted private `runValueUses`. No other declaration may disappear or change. Negating
   `parse.HoldsUse` in memory must break this comparison. Check line counts with `wc -l`.
   In `value_uses_test.go`, inspect `registrationFactsOf` for the same definition keys and empty-span
   queries before close. Retain all assertions in `TestValueUsesForRegistrations`.
2. Run `go test ./scan/internal/langpy ./scan/internal/parse` plus `go test -race` and `go vet` on
   those packages. Include `TestValueUsesLocalReceiver`, `TestScopedWalkMatchesClimb`,
   `TestPythonCallContext`, `TestPythonStaticImportBounds`, `TestPythonLookupOfTheValueIsAControl`,
   `TestHoldsUse` and `TestReturnedFunctionReference`. Run `TestArgumentUseContainment` in
   `langjs`, `langphp` and `langpy`.
3. Run `go test -count=1 -run '^TestCompareApplications$' ./scan/cli` on both revisions with the
   [comparison settings](../../../docs/contributing.md). Point `ZAZZLES_COMPARE_APPS` at the same four
   inert PHP, Python, JavaScript and TypeScript folders. Set a separate `ZAZZLES_COMPARE_OUT` for
   each run. Set `ZAZZLES_COMPARE_WITH` to the parent's output and `ZAZZLES_COMPARE_EQUAL=1` on
   the child. Require equal records and report digests. Verify calls with
   `git grep -n parse.HoldsUse -- scan/internal/langjs scan/internal/langphp scan/internal/langpy`.
   No application runs or paid calls.
4. Check the changed Go files with `gofmt -l`, then `git diff --check`, `go test ./tools/docguard`
   and `go run ./tools/mdlint` with the parent and head. Run `go run ./tools/prsize` on those pins
   with and without the PR body. Publish the draft, record two independent reviews and check the
   final head with `gh pr checks`. To back out the layout, revert this change alone.
