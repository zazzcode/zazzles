# 55 — JavaScript and TypeScript exit calls

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts) · [Roles](../../../architecture/declared-facts.md) · 2026-12-30

[Intent](#intent) · [Inventory](#inventory) · [Other meanings](#other-meanings) · [Checks](#checks) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#implementation-and-review-change-log)

## Intent

Extend [contract 54](54-control-flow.md) to named exits in the JavaScript
and TypeScript reader. Keep the current results, binding and evaluation
order. Michael approved `control_flow` for names used to decide whether
execution continues. Node's global and an imported Next function have
different keys and callers. Neither check should recognize the other.

Michael owns the project and this T1-9 deliverable. Use
`scan-declared-facts-55-js-exits` above [#1017](https://github.com/zazzcode/zazzles/pull/1017)
after its reviews. The parent owns the new shared category.
The inventory below uses `7b34036cb`. No other feature, issue or milestone applies.
Follow the [orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[design principles](../../../standards/design-principles.md),
[Scan guidance](../../../../scan/AGENTS.md), [shared design](implementation-plan.md#shared-design)
and matching [standards](../../../standards/index.yaml).

## Inventory

Search the six top-level production Go and text directories for all eight
names, including case-insensitive substrings, dotted forms and patterns.
Under `scan/internal` these are `langjs`, `langpy`, `langphp`, `langjava`,
`parse` and `analysispacks`. At the stated base there are 842 key and line
pairs in 135 files. No table owns these names. Move 16 quoted occurrences
across 13 declaration and word pairs. Twelve places disappear. Keep the two binding strings as constants
alongside the
rows in [declared_facts_javascript.go](../../../../scan/internal/analysispacks/declared_facts_javascript.go).

| Key or binding | Quoted in JS | Move | Meaning |
| --- | ---: | ---: | --- |
| `process` | 12 | 4 | Receiver, imports, top-level variables and shadow check in `nodeProcessExit` only |
| `exit` | 1 | 1 | Method of that global |
| `next/navigation` | 4 | 4 | Module comparisons in the three files below |
| `redirect` | 20 | 2 | Named import in an exit check and destination recording |
| `permanentRedirect` | 2 | 2 | Same two roles |
| `notFound`, `forbidden`, `unauthorized` | 3 | 3 | Exit check only |

Declare three roles. Use direct membership lookups.
Prefer the simpler approach when performance is comparable.
Share key constants for the two names that occur in two tables.

| Language | Category | Row | Keys |
| --- | --- | --- | --- |
| JavaScript | `control_flow` | `NodeProcessExit` | `exit` |
| JavaScript | `control_flow` | `JSNextNavigationExit` | All five imported names |
| JavaScript | `redirect` | `JSNextNavigationRedirect` | `redirect` and `permanentRedirect` |

The last two decisions have different callers and different membership.
Keep the existing redirect family for the narrower question. Neither
the Next module name nor a redirect destination implies an exit in the
Node guard. Do not assemble a qualified key or concatenate source text.

- In [guard_lang.go](../../../../scan/internal/langjs/guard_lang.go)
  preserve the identifier receiver, exact property, module import,
  top-level binding and shadow checks in their current order. Preserve
  member syntax, complete branches, returns and throws. Other uses of
  `process` include module and environment names, a service operation
  and text inside patterns. Do not fold them into this role.
- Keep [next_pages.go](../../../../scan/internal/langjs/next_pages.go)
  unwrapping TypeScript and one await, requiring an identifier, checking
  its imported module and shadowing, then testing the original export name.
- In [code_redirect.go](../../../../scan/internal/langjs/code_redirect.go)
  keep the smaller import check at its current position between module
  and shadow checks. Preserve argument selection, evidence, destination,
  binding and contract. Leave member calls and all unrelated comparisons
  alone. In [react_flow.go](../../../../scan/internal/langjs/react_flow.go)
  share only the module constant. Keep client selection and the helper
  returning the imported name for *any* export from this module.

The production callers from `gopls references -d` include two independent
exit checks in the expression statement arm of `flow.readStatement`. The Next predicate
also reaches control edges, document operand scope and path guards. The Node
predicate also feeds `jsAlwaysExits`. Keep the shapes accepted by each
predicate. Calling either predicate on the other role's example must miss.
The client helper also supplies navigation hook names. Do not restrict it
to the five exit names. Both calls and constructor expressions can
reach `interpreterCall`. Include an imported constructor expression
as an original-reader control. Exercise each role and retain
the existing suite for these unmodified callers.

## Other meanings

Keep the current scoped names check. Add exactly the 13 remaining places
for `redirect` to [other meanings](../../../../scan/cli/testdata/reader-names-other-meanings.txt).
Review every occurrence, since one exception covers the whole declaration.

| File | Declaration | Meaning |
| --- | --- | --- |
| code_libraries.go | flow.metaNavigation | Family recorded for meta refresh |
| code_redirect.go | flow.interpreterCall | Other response methods, NextResponse and recorded family |
| code_redirect.go | flow.recordInterpreter | Family comparison |
| code_redirect.go | moduleSet.assembleInterpreterClaims | Family label |
| enumeration.go | branchResponses | Response method |
| express_access.go | responseEnders | Response method |
| express_generated_dispatch.go | generatedResponseCall | Response method |
| flow.go | flow.readStatement | Page result property and family label |
| flow_calls.go | flow.evalCall | A word in the gap explanation |
| flow_expressions.go | flow.evalNode | Family recorded on assignment |
| next_practice.go | moduleSet.practiceUse | A word in a practice title |
| path_modeled.go | responseMethods | Response method |
| xss_response.go | flow.responseCall | Response method |

The other response operations remain in the response inventory. Review
the two Next checks by exact source even after the scoped check passes.
In particular, another `redirect` literal in `flow.interpreterCall` could
otherwise escape the check. Confirm that exactly the imported-name
comparison moves. Of the six quoted `redirect` occurrences in that
declaration the same five unrelated ones must remain. Preserve all
old exceptions and checks.

## Checks

1. Exercise the old reader before editing production. Run the same tests
   twice on both builds. Prove positive and negative paths with parsed
   JavaScript and TypeScript. Include a parameter, a local, a module
   import, a top-level variable, a different receiver, method and computed
   form. Separate branch behavior from the method match. Check all five
   imports, an alias, await, a TypeScript wrapper, local shadowing, a
   namespace, an unknown export and a wrong module. Preserve each current
   result even when a language runtime could behave differently.
2. Check both redirect destinations and the three other names independently.
   Give all five imports the same single nonliteral argument with a known
   dependency. A call without arguments returns before the import check.
   A fixed literal or missing dependency can suppress the record later.
   Assert the exact two positive results and three absences. Check the
   operation, first argument slot, contract and import span. Keep a
   zero-argument example as a separate control. Check a different
   response method with the same spelling. Exercise the client module and
   helper independently, including an unrelated export. In ignored
   overlays change each binding or lookup in turn. For each require a
   failing assertion and a passing neighbor. Widen the two-name check
   to all five and require the three negative checks to fail while both
   positive cases pass. Show a count-preserving swap and an error inside the exempt declaration are both caught.
3. Independently check exact table sets, misses and zero allocation for
   membership. Match reader examples to each set. Expect 61 tables and
   568 rows, prior 58 unchanged. Require 2,942 JS words at 18,466 places,
   exact removals, 13 new precise exceptions and unchanged inventories
   elsewhere. Keep the architecture baseline and all five scoped checks.
4. Apply the [offline comparison agreement](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Build parent and head from the submitted comparison with identical
   tests. Verify binary identities, actual test selections, exact report
   identities and direct and equal comparisons for 25 PHP, 16 JS and
   11 Python projects. Use warmed isolated caller and project measurements,
   24 or more paired groups, both orders and same-build controls. Report
   allocations, CPU, elapsed time, paired changes and percentages.
   Investigate increases. Stop on unexplained cost or changed output.
5. Verify formatting, both builds, vet, documentation, both sizes, selection,
   offline full suite, affected race runs, scoped race checks and the three
   separate non-race proofs. Keep CI, goldens, thresholds and existing test
   behavior. No downloads, external applications or live models.

## Delivery

One T1-9 slice, estimated 15 counted files. Add this spec and update
the plan and both specification indexes. Modify the four reader files,
the rows and other meanings listed above. Under `scan/internal/analysispacks`
extend `declared_facts_test.go` and `declared_facts_javascript_test.go`
for the new counts and lookup checks. Under `scan/internal/langjs`
add `declared_exit_calls_test.go` and `declared_exit_coverage_test.go`.
Extract the shared module loader in `declared_independent_test.go` so the
same setup can parse TypeScript. Preserve every existing JavaScript
case and its call selection. Independently review the contract first.
Record evidence in the [initiative log](../../../standards/agent-execution.md#execution-records).
Use a draft and the existing-test warning. Require fresh independent
[review passes](../../../standards/pr-process.md#review-passes-run-in-series),
published outcomes and verified local, hosted and combined checks.
The lead confirms Ready on GitHub. Michael approves and merges.
Revert this layer alone to restore the reader names. No migration.

## Open questions

No new category proposed. Receiver reads, callbacks, other response
names, PHP named exits and the separate item 27 are outside this slice.
Track 2 and #921 remain held.

## Implementation and review change log

Independent contract review distinguished 13 touched places from 12
removed. It also required an observable argument on all five calls.
The test for a missing argument exercises a different path.
The original reader on the revised parent confirmed both distinctions.
For the three other exports, widening just the destination comparison
failed all three cases while both intended destinations still passed.
