# 77 — Express registration verbs

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Verification](#verification) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

Which registration spellings give a method in the JavaScript and
TypeScript reader? Keep the ten exact keys and their nine results.
Preserve the distinction between the text of a member, the value of
a computed index and the method reported for a route.

Michael owns this T1-10 slice. Branch `scan-declared-facts-77-express-verbs`
starts at `e78e674d5` on `scan-declared-facts-76-python-logger-methods`
after both reviews of [#1064](https://github.com/zazzcode/zazzles/pull/1064).
The [parent](76-python-logger-methods.md) supplies the cumulative
inventory and scoped explanations following
[#1062](https://github.com/zazzcode/zazzles/pull/1062) and
[#1063](https://github.com/zazzcode/zazzles/pull/1063). Check both
merge orders with `stage`. Each earlier layer works on its own.
No separate issue or milestone applies.

Follow the [orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[principles](../../../standards/design-principles.md),
[Scan guidance](../../../../scan/AGENTS.md),
[shared design](implementation-plan.md#shared-design) and
[standards](../../../standards/index.yaml).

## Design

Use the existing `entry` category. Each `JSExpressVerb` in
`JSExpressVerbs` has a `Method` string. A hit says nothing about the
receiver. A miss returns the zero row and false. A name is exact
and case sensitive. Share `JSExpressUse` with the three exceptions
in [registration](../../../../scan/internal/langjs/route_registration.go).

| Key | Method |
| --- | --- |
| `get` | `GET` |
| `post` | `POST` |
| `put` | `PUT` |
| `patch` | `PATCH` |
| `delete` | `DELETE` |
| `del` | `DELETE` |
| `head` | `HEAD` |
| `options` | `OPTIONS` |
| `all` | `ALL` |
| `use` | `USE` |

Keep the two syntax checks independent. An absent member returns
before lookup. A direct miss stops before path and receiver work.
When walking back through a receiver, test each earlier link with
its own key. A one-argument `use` can return the application.
A setting read can stop the walk. Preserve the `route(path)`
chain, its argument positions, earlier handler order and raw method
names. Compare `all` and the original spelling in that chain.
Keep the separate raw `use` check for an incomplete registration.

- [Inventory](../../../../scan/internal/langjs/routes.go) uses the
  method on a successful registration. Keep verified and unverified
  receiver rules, path and handler checks, aliases, original spans,
  identifiers, evidence, order and gaps.
- [Express expansion](../../../../scan/internal/langjs/express_routes.go)
  keeps its receiver and mount checks. A computed registration can
  follow a failed member check. Preserve the raw index lookup after
  receiver checks. In `app[get]` the index text can match even if
  `get` is bound to another verb. A quoted index can miss and still
  supply a method through `verbsOf`. A named subscript has no direct
  literal registration. Keep path, row and handler choices and the
  separate generic HTTP reader unchanged.
- [Generated endpoints](../../../../scan/internal/langjs/resources.go)
  use the same result as the earlier registration. Preserve the
  method or `ALL` comparison, exact path and receiver checks,
  source positions, order and multiplicity of the earlier handlers.
  Leave the other calls and later registrations alone.

Compare straight table substitution with passing the method beside
the successful registration to its immediate consumers. Share a
lookup for the same question and key. Avoid a stale result when a
chain replaces its verb. Keep separate traversals independent.
Prefer the simpler approach at comparable cost.

`langjs` owns the registration syntax. Keep both interfaces unchanged.

- [`pipeline.Routes`](../../../../scan/internal/pipeline/routes.go)
  passes a `parse.Inventory` to [`langjs.Routes`](../../../../scan/internal/langjs/routes.go).
  The reader returns `[]analysis.Route`, `[]analysis.Gap` and an error.
- The [pipeline](../../../../scan/internal/pipeline/pipeline.go) passes
  the reader's `*analysis.AnalysisReport` to
  [`parse.Assemble`](../../../../scan/internal/parse/assemble.go).

## Verification

1. Independently verify the parent, scope and original reader before
   production edits. Run `TestExpressVerbInventory`,
   `TestExpressVerbReceivers`, `TestExpressVerbChains`,
   `TestExpressVerbGaps`, `TestExpressVerbEntries` and
   `TestExpressVerbHandlers` twice with existing registration,
   chain, TypeScript, generated and inventory tests. Repeat unchanged.
   Check exact names, counts and results. Exercise every key, both
   aliases, a miss, case, a computed hit and a computed fallback
   after a direct miss. Check the method, handler order, evidence,
   source bytes, gaps and identities independently of the rows.
2. Check sorted keys, method values, exact misses and zero lookup
   allocations. Predict exact failures and unaffected examples on
   both readers for a same-size method exchange, a changed receiver
   rule, changed evidence and a changed earlier handler choice.
3. Reconcile the 109 whole occurrences of the lower-case keys in 108
   literals at 93 places in the reader and shared parser. Twelve
   places repeat. Inspect case, joined, embedded, assembled and
   partial uses separately. Move the ten keys and the three `use`
   checks as well as ten result occurrences at nine places. Verify
   the original five reads and account for relocated declarations.
   Only `del` disappears as a whole word from the language reader.
4. Retire three explanations at the old map. Of the 80 remaining
   lower-case places, 44 already have reasons. Explain each of the
   other 36 independently. Keep the narrower middleware decisions,
   chain wildcard, setting, client, configuration and prose uses
   separate. Verify each removal, a repeated place, an added place
   and a stale one. Expect 756 explanations, 92 tables and 831
   registered keys. JavaScript goes from 2,915 filtered words at
   18,305 places to 2,914 at 18,283. Reverse the production move.
5. Under the [offline decision](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182),
   compare all 16 JavaScript, 11 Python and 25 PHP projects in equal
   mode and byte for byte. Check project identities. Trace actual
   work separately from time, including ordering and a compensating
   error at equal totals. Measure the reader, enclosing calls and
   allocations. Use at least 24 balanced groups after warm-up,
   repeated builds as controls, elapsed and CPU time. Investigate
   increases.
6. Run [verification](../../../../docs/contributing.md#verification),
   formatting, both builds, vet, the offline suite, affected race
   tests, the six CLI architecture and name checks and three
   individual non-race JavaScript checks. Verify docs, selection,
   both size counts, the hosted comparison and checks.

## Files

| Repository path | Change | Purpose |
| --- | --- | --- |
| `.zazz/specifications/index.md` | Modified | Track delivery |
| `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Modified | List the contract |
| `.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md` | Modified | Link the role and parent |
| `.zazz/specifications/initiatives/scan-declared-facts/77-express-verbs.md` | New | Define this move |
| `scan/internal/analysispacks/declared_facts_javascript.go` | Modified | Declare Express verbs |
| `scan/internal/analysispacks/declared_facts_javascript_test.go` | Modified | Pin keys, values and cost |
| `scan/internal/analysispacks/declared_facts_test.go` | Modified | Count the new table |
| `scan/internal/langjs/routes.go` | Modified | Use the registered method |
| `scan/internal/langjs/route_registration.go` | Modified | Keep the syntax and receiver checks |
| `scan/internal/langjs/express_routes.go` | Modified | Preserve named and computed expansion |
| `scan/internal/langjs/resources.go` | Modified | Compare earlier registrations |
| `scan/internal/langjs/declared_verbs_test.go` | New | Pin inventory, receivers and chains |
| `scan/internal/langjs/declared_verb_callers_test.go` | New | Pin gaps, entries and handler selection |
| `scan/internal/langjs/declared_verb_bench_test.go` | New | Measure readers and callers |
| `scan/cli/testdata/reader-names-other-meanings.txt` | Modified | Retire three places and explain 36 |

## Delivery

Fourteen counted files and one fixture. Standard review of the
direct and computed paths, repeated lookups and raw spellings.
Keep Next.js ordering, generic verb normalization, all other reader
roles, shared standards, goldens, CI, tooling, item 27 and Track 2
unchanged. Revert the layer together.

**Implementation prompt.** Verify the design and original checks
independently first. The lead owns the draft, [reviews and
outcomes](../../../standards/pr-process.md#review-passes-run-in-series),
verification and notification. Stop for a changed answer, unresolved
cost, scope conflict or owner decision. Confirm Ready on GitHub and
notify Michael in order. Michael retains approval and merge.

## Open questions

None. Reuse the existing entry category.

## Change log

- 2026-12-31 · Pin the ten registration names and their consumers.
- 2026-12-31 · Name both reader interfaces after the first review.
