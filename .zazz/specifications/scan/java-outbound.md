# Java outbound HTTP observations

## Outcome and dependencies

Record a verified HTTP client call with a fixed destination in a supported
[Java HTTP handler](java-http-context.md). Show the original literal separately from
the receiver and from unrelated request data. The observation has no decision questions.
[Request-derived destinations](java-ssrf.md) require their own implementation.

Use the [field binding](java-code.md#decisions) and earlier-call tracking from
[the pending script change](https://github.com/zazzcode/zazzles/pull/713).
Integrate after [object deserialization](java-deserialization.md) to preserve the order and
budget of existing operations. The three preceding contracts are in
[#708](https://github.com/zazzcode/zazzles/pull/708). No coverage follows from a contract alone.

Read [destination origin](../../../docs/scan/analysis/ssrf.md#destination-origin),
[the common facts](../../../scan/internal/analysis/outbound.go),
[the general rule](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[the binding checklist](../../standards/analyzers.md#bind-another-language),
[entry and analyzer checks](../../project/scan-language-foundation.md#entry-and-analyzer-checks)
and [both readers](../../architecture/saved-results.md#the-two-readers).

## Decisions

JS/TS keeps the Node destination distinct from the payload, environment and response.
Python can identify a destination by position or keyword on a bound client. PHP uses
its own URL and client contracts, including external-data observations. None of those
contracts establishes a Java receiver. Java can use the same constant origin and the same
separation of destination, body and response. A fixed string alone says nothing about
whether a client actually ran or which host received a request.

1. Before checking the type or method name, collect a call on an instance field with
   one or more string arguments. Retain its invocation ID, call span, receiver, declaration,
   import when used and ordered arguments. For each argument preserve its exact expression,
   origin and any helper actual and formal. Reuse the invocation walk. Test this intermediate
   evidence directly for all three cases below. Skipping an unfamiliar call fails the test.
   Changing the receiver name, method name or library must preserve these associations at
   their new spans. Only the verified operation may assign the destination role.
2. Bind a final instance field declared as `org.springframework.web.client.RestOperations`
   by full name or unambiguous explicit import. Spring documents
   [`headForHeaders(String, Object...)`](https://docs.spring.io/spring-framework/docs/6.2.x/javadoc-api/org/springframework/web/client/RestOperations.html#headForHeaders(java.lang.String,java.lang.Object...)).
   With a single string argument and no substitution arguments, position zero supplies the
   URI template. The return value contains response headers. It supplies no destination.
   Exclude URI objects, maps, explicit expansion arguments, aliases, static callers,
   shadowing, inherited receivers and ambiguous types. Resolve a local helper first.
3. Accept one ordinary string literal at the call or as an actual for a single string
   formal in one supported same-class helper. Exclude text blocks, escapes, substitutions,
   concatenations and constructed values. Retain the exact call, receiver, field, import
   when used, literal, destination expression, helper call and formal, and the owning HTTP
   invocation. The actual literal and the destination formal may be different spans.
   Unsupported or request-derived arguments leave a located gap in this first change.
   Preserve the existing prefix limits, prior effects and `parse.HoldsUse`.
4. Emit one `outbound_http_candidate` with a Java API contract, `OutboundFacts` and
   `constant` destination origin. Cite the binding and the operand in destination provenance.
   Keep the literal as origin. No request path, destination dependency, shell transport,
   protection claim or model call. Require the Java contract, HTTP invocation and
   observation shape together in selection and both readers. Preserve the existing
   `pack.outbound` semantics, including `not_run`. Do not infer URL validity, redirects,
   DNS, host reachability, credential handling or deployment policy.

### Argument evidence before assigning HTTP roles

| Inert client shape | Required evidence before API checks | Result after API checks |
|---|---|---|
| URL first on the declared Spring client | Position zero holds the supplied string and the exact origin in this invocation. | The verified one-string operation identifies the position. A renamed method keeps the evidence but loses the observation. |
| Method first on a second client | Position zero holds the method literal. Position one holds the candidate address. Swap the two and verify the ordered arguments swap. | Neither position can be labelled a destination without its operation contract. No observation or claim. |
| Builder only in an invented package | Retain the field call and the supplied string at position zero. No send is present. | No observation or claim. Changing the method name to the supported spelling must still leave a receiver gap at the call. |

Use the same three checks with the string passed through a helper. The intermediate call
is local to the Java reader. Discard unrelated calls without adding a report gap. A call
with the supported spelling but an unresolved receiver or argument keeps a located gap.
[Syntax and local tracing](../../standards/general-detection.md#when-something-is-not-detected)
give positions and origins. They cannot tell whether the external method sends a request,
prepares a builder or treats a string as a method. Package origin alone has the same
ambiguity. A closed question needs the exact overload and slot before it can assess
destination control. The API contract supplies those facts without a model call.

## Scope and ownership

One implementation PR, estimated at 18–28 files. The dedicated implementer owns the
reader and local tests. The lead integrates the rest.

| Action | Repository files | Responsibility |
|---|---|---|
| Add | `scan/internal/langjava/outbound.go`, `scan/internal/langjava/helper.go`, `scan/internal/langjava/outbound_test.go`, `scan/internal/langjava/outbound_growth_test.go` | Verify the client, literal and exact destination position. |
| Edit | `scan/internal/langjava/invocation.go`, `scan/internal/langjava/fields.go`, `scan/internal/langjava/source.go` | Reuse the field index and per-call binding. Preserve earlier uses. |
| Edit | `scan/internal/analysispacks/outbound.go`, `scan/internal/analysispacks/families.go`, `scan/internal/analysispacks/families_test.go` | Bind HTTP observations separately from judged families. |
| Add | `scan/internal/analysispacks/java_outbound_test.go`, `scan/internal/pipeline/java_outbound_test.go`, `scan/internal/judge/java_outbound_test.go`, `agent/cli/scan_java_outbound_test.go` | Check identities, filtering, grouping and absence of questions. |
| Add or edit | `internal/scanreceipt/java_outbound.go`, `internal/scanreceipt/java_code.go`, `internal/scanreceipt/java_http.go`, `scan/internal/analysis/saved_evidence.go`, `scan/internal/analysis/saved_operations.go`, `agent/internal/codescan/wire_indices.go`, `agent/internal/codescan/wire_operations.go`, `agent/internal/codescan/wire_report.go` | Require the same binding and destination association at intake. |
| Edit | `docs/scan/analysis/ssrf.md`, `docs/scan/running-scans.md`, `docs/scan/detection-capabilities.md`, `docs/scan/interpreting-results.md`, `.zazz/architecture/analysis-packs.md`, `.zazz/proposals/saved-binding-validation.md`, `.zazz/proposals/proposals.imdex.md` | Describe observation limits and regenerate the family table. |
| Update | `.zazz/specifications/scan/java-outbound.md`, `.zazz/learnings/scan-adding-new-language/README.md`, `.zazz/learnings/tried-and-dropped.md`, `.zazz/architecture/saved-results.md`, `.zazz/project/scan-language-foundation.md` | Record results and lessons after the specification lands. |

## Acceptance and implementation

1. First fail `TestJavaOutboundArguments` and `TestJavaOutboundDestination`. Use reserved, inert strings. Exercise the
   three call shapes and exclusions above. Pass two literals through one helper, reverse
   the callers and swap the actuals at equal totals. Check the exact UTF-8 spans, digest,
   import, declaration, receiver, operand, origin, invocation, actual and formal. Include
   an unrelated request field in the same handler and a fixed call after a logged input.
2. `TestJavaOutboundSelection` rejects wrong entry, origin, API, dependency and language
   in both directions. `TestJavaOutboundObservation` checks zero questions and zero
   submissions to a counting stub alongside a previously judged family. Run a fixed and
   a dynamic caller through the same helper. Only the fixed caller has an observation.
3. `TestJavaOutboundEntries` checks file, full, route, family and browser selection,
   JS and TS, and one, two and default workers. Verify grouping retains both callers.
   In `TestJavaOutboundReceipts` pass original standalone and paired results through both
   readers. Both accept every original, including multiline calls, comments beside the
   receiver and declarations, two operations in one helper and shuffled rows. Change one
   field of one record at a time: the owner, entry, origin, source digest, receiver, field,
   operand, literal, transfers, helper call, helper signature, handler, API, library,
   operation, contract, status, decision and grouping, and the length of the range or of the
   text of the call, operand and handler by one byte. Refresh pair digests. Both readers
   reject each of these changes. This list is closed. The readers compare roles, files,
   digests, ranges and order. They do not parse excerpt text, and a report in which
   several records were changed together so that they still agree is
   [outside this check](../../architecture/saved-results.md#what-the-readers-check).
4. Run `go test -count=3 -run '^TestJavaOutbound' ./scan/internal/... ./agent/cli` and
   the common gates. Measure charged work, time, allocations and report bytes at 1, 32
   and 128 calls. Verify no decision request bytes. Compare prior records, previews
   and work limits with observation support absent. Keep old digests and baselines.

Stay offline. Never execute a fixture or resolve a destination. Stop on any decision for
an observation, changed earlier use or reader disagreement. Keep the failed comparison.
Roll back selection, producer, readers and coverage together. Require independent reviews
and green CI before the owner merges.

- [ ] Fixed and unresolved destinations have distinct, invocation-owned evidence.
- [ ] Both readers, earlier languages, budgets, independent reviews and CI passed.

## Change log

Initial contract. The request-derived case has a separate contract.

2026-12-26, owner decision after eleven review passes on
[#722](https://github.com/zazzcode/zazzles/pull/722): acceptance step 3 names a closed list of
single-field changes in place of "each mismatch". The check of both readers is structural.
The Java tokenizer and the declaration matcher for saved excerpts are removed.
