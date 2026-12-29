# Look up a variable without copying the file's mentions

[Specification history](../index.md#december-2026) · Code Scan · 2026-12-29

## Capability and scope

Michael owns the project and this deliverable. No milestone applies. One change on
`scan-many-functions-performance` against `stage` covers the shared lookup and its proof.
Review it separately from [Declared facts](../initiatives/scan-declared-facts/index.md).

The scan in [TestManyFunctions](../../../scan/internal/langjs/route_reading_test.go)
exceeded its limit [with](https://github.com/zazzcode/zazzles/actions/runs/52524288578/job/162502646899)
and [without](https://github.com/zazzcode/zazzles/actions/runs/52547515374/job/162582616642)
the generated project tests. At `8a5a2a61b` a local allocation profile attributed 94% of
allocated bytes to cloning lists of mentions. When sibling functions use the same name,
copying the file's list at each use makes the total work grow quadratically.

Change only `scan/internal/parse/page_maps.go` for the lookup, add
`scan/internal/parse/page_maps_test.go` for regression coverage and measurement, and
add this contract and its entry in `.zazz/specifications/index.md`.

## Required reading and invariants

Read [design principles](../../standards/design-principles.md),
[compute once](../../standards/code-structure.md#5-compute-once),
[reader boundaries](../../architecture/README.md#language-adapters-and-the-shared-core),
[test protection](../../standards/testing.md#protect-existing-tests-during-a-repair)
and the [contributor checks](../../../docs/contributing.md#verification).

The adapters supply the same `MapCode` and `Mention` facts. The shared `parse.PageMaps`
lookup must preserve node identity, order, owner and all mentions inside that owner,
including nested functions. The last enclosing declaration in walk order wins, even
when it follows the use. With no declaration, return every mention of the name in the
file and the original unbounded owner. An unknown node has no owner or mentions.
Keep reader logic, rules, results, existing tests, fixtures and CI selection unchanged.
Introduce no language conditional or package name.

## Decisions

Use the existing walk to index enclosing functions and the last declaration of each
name they declare. A function's descendants occupy a contiguous interval in walk order.
Return a read-only slice of the name's list within that interval. All callers read it.
Restrict its capacity so an append cannot overwrite another scope. Keeping a copy per
use would retain the same growth. Raising the clock limit would leave the cost in place.

## Acceptance criteria and test strategy

1. `TestPageVariable` compares the owner and ordered node identities with the original
   full-list rule on sibling scopes, nested functions, later declarations, undeclared names
   and a missing node. Repeated queries leave earlier results intact.
2. `TestPageVariableAllocations` must fail on the original copy and pass with zero
   allocations per warmed lookup using precomputed mention facts. Measure small and
   large sets of siblings with `BenchmarkPageVariable` and report allocations.
3. Compare the unchanged `TestManyFunctions` on the base and change on the same machine.
   Its median must improve, its existing limit must hold and the full-list copy must
   disappear from the allocation profile. No new test asserts wall time.
4. Run the contributor checks, the ordinary suite and all tests selected without
   the race detector. Existing report and shape comparisons must pass unchanged.

## Execution, review and completion

The lead works from the assigned worktree root under the
[execution standard](../../standards/agent-execution.md#scope-and-concurrent-work).
Append commands, results and deviations to the ignored
`.zazz/ephemeral/scan-many-functions-performance-run-log.md`. Stop on a change to
semantics, an unexplained failure or a needed change in test coverage. No product
decision is open for this optimization.

**Implementation prompt.** Read this contract and the local log. Prove the allocation
failure first. Index function intervals in `PageMaps.mentions`, then use them in
`PageMaps.variable`. Repeat the same comparison, inspect the diff against the base
and report each criterion. Completion requires passing checks and independent review
of the scope and order guarantees. Only the owner merges.

## Implementation and review change log

Initial contract from the owner's request to address the timing regression separately.

The implementation indexes each scope on the file walk. Finding a mention and the
boundaries of its owner's list uses binary search. Tied byte offsets are resolved by
node identity. Choosing the owner visits the enclosing functions only. The index
retains one entry per name declared in each scope. No query caches its result.

Compared with the base above on darwin/arm64, the median of three local runs of
the unchanged test fell from 6.70 to 2.53 seconds. With two Go processors and
other tests running, alternating the two binaries gave 11.99 and 4.08 seconds.
These are local measurements. The saved CI limit remains the acceptance check.
The allocation profile no longer contains the list copy. The report comparisons
for the JavaScript, PHP and Python fixture directories were byte-identical.
