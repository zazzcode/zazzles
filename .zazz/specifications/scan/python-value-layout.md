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

1. Compare every original Python production declaration, including its body, to its new location.
   Only the private test wrapper may disappear. Verify all three files stay below the split threshold.
   Check the test helper still records the same definition keys and questions before close. Retain all assertions.
2. Run the Python package, its race tests and vet. Exercise registration, local receiver, scoped walk,
   caller and argument identity, import bounds, lookup guards and the shared containment and return controls.
   Run a negative comparison that changes a moved declaration to check the comparison itself.
3. Use [the offline comparison](../../../docs/contributing.md) with the same inert PHP, Python, JavaScript
   and TypeScript folders on parent and child. Require equal records and report digests. Verify the three
   existing readers still call the shared containment predicate. No application runs or paid calls.
4. Check formatting, diff, documentation, size with and without the body, two independent review passes
   and CI. Publish the draft and record the results. To back out the layout, revert this change alone.
