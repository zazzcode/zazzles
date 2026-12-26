# Java server-side request destinations

## Outcome and dependencies

Keep one record per client call and invocation. When an HTTP request field supplies the
destination of the [supported client](java-outbound.md#decisions), select the existing
server-side request questions. A fixed destination stays an observation with no questions.
The implementation follows [Java outbound observations](java-outbound.md) and requires
its verified receiver, literal comparison, invocation evidence and regression checks.

Read [assessment and outcomes](../../../docs/scan/analysis/ssrf.md#assessment-and-outcomes),
[shared completeness](../../../scan/internal/parse/ssrf_completeness.go),
[the general rule](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[the binding checklist](../../standards/analyzers.md#bind-another-language),
[the common checks](../../project/scan-language-foundation.md#entry-and-analyzer-checks)
and [both readers](../../architecture/saved-results.md#the-two-readers).

## Decisions

JS/TS separates the URL or host of a verified server request from headers and body values.
Python can bind positional or keyword destinations. PHP can distinguish a URL from other
arguments to a client or shell tool. Java's supported call takes one string. Its receiver
and HTTP invocation establish a server operation. A browser event, a response header,
a client name or a method reference alone cannot supply that evidence.

1. Compare a request used as the destination with one supplied only to headers, a body
   or a resource path at a fixed host. Use three client shapes, including a request
   builder and an invented client, before applying any library rule. Rename the receiver,
   helper and input independently. Preserve the source of each operand. Never infer
   destination control from an unrelated request value or an unexecuted builder.
   Inspect the [argument evidence](java-outbound.md#argument-evidence-before-assigning-http-roles)
   before deciding any role. The first client keeps the request at position zero through
   a renamed method, but only the verified call can yield a claim. In the second client
   the request at position one must remain separate from the method at zero. The builder only
   retains its argument at zero. The latter two produce no claim. An unresolved
   receiver with the supported spelling keeps its gap. Keep the import, declaration,
   invocation, helper actual, formal and expression spans in all three comparisons.
2. Extend the [bound Spring call](https://docs.spring.io/spring-framework/docs/6.2.x/javadoc-api/org/springframework/web/client/RestOperations.html#headForHeaders(java.lang.String,java.lang.Object...))
   only for a named query or header supplying its whole string. Reuse the fixed call's
   receiver checks and single-argument rule. Follow a direct call or one non-overridable
   same-class helper. Exclude substitutions, options, constructed URLs, partial expressions,
   ambiguous bindings, other overloads and unknown origins. Keep a located gap when an
   apparent operation cannot be bound. Preserve earlier-call uncertainty on this field.
3. Use `ssrf_candidate` with `OutboundFacts`, `request` origin, one `destination`
   dependency and one corresponding path. Cite the exact terminal transfer and operand in
   provenance, and the declaration, receiver, actuals, formals and handler separately.
   [Shared completeness](../../../scan/internal/parse/ssrf_completeness.go) already adds
   the sink as `destination_operand`. Retain that citation and include the exact argument
   without duplicating the call. A prior unresolved use adds a blocker and an unknown path.
   Do not infer a guard from a helper name, URL syntax, a response or a registration.
4. Share the receiver and argument proof with the observation. Give the request case
   its own API component compatible with `ssrf-components-v2`. The observation component
   keeps its identity and digest. Require the HTTP entry, caller, kind, contract, origin
   and path together. Never select both families for one operation in one invocation.
   Filtering out a claim must not recreate it as an observation. Keep the ordinary three
   questions. Do not select the separate name-only protocol. Never infer runtime redirects,
   DNS answers, proxy behavior, deployment policy or successful transmission.

## Scope and ownership

One implementation PR, estimated at 20–30 files. The dedicated reader implementer owns
the first row. The lead owns integration, including any assigned tests.

| Action | Repository files | Responsibility |
|---|---|---|
| Add or edit | `scan/internal/langjava/ssrf.go`, `scan/internal/langjava/ssrf_test.go`, `scan/internal/langjava/outbound.go` | Decide the origin once. Preserve fixed calls and earlier effects. |
| Edit | `scan/internal/analysispacks/ssrf.go`, `scan/internal/analysispacks/families.go`, `scan/internal/analysispacks/families_test.go`, `scan/internal/analysispacks/select.go` | Select the existing protocol with the Java operation only. |
| Add or edit | `scan/internal/guidelines/ssrf_java.md`, `scan/internal/guidelines/ssrf.go`, `scan/internal/guidelines/ssrf_test.go` | Supply Java-specific operand limits. Exercise language isolation. |
| Add | `scan/internal/analysispacks/java_ssrf_test.go`, `scan/internal/pipeline/java_ssrf_test.go`, `scan/internal/judge/java_ssrf_test.go`, `agent/cli/scan_java_ssrf_test.go` | Check claims, question material, mixed callers and saved exchanges. |
| Edit | `internal/scanreceipt/java_outbound.go`, `scan/internal/analysis/saved_evidence.go`, `agent/internal/codescan/wire_indices.go`, `agent/internal/codescan/wire_scan.go` | Check request, invocation, data position and origin in both readers. |
| Add or edit | `scan/internal/report/findings.go`, `scan/internal/report/finding_types.go`, `scan/internal/report/java_ssrf_test.go` | Extend the report coverage only for a selected Java request claim. |
| Edit | `docs/scan/analysis/ssrf.md`, `docs/scan/detection-capabilities/server-side-request-forgery.md`, `docs/scan/running-scans.md`, `docs/scan/detection-capabilities.md`, `.zazz/architecture/analysis-packs.md` | State the verified subset and regenerate the two tables. |
| Update | `.zazz/specifications/scan/java-ssrf.md`, `.zazz/specifications/spec-index.md` | Add the results and evidence after the specification lands. |

## Acceptance and implementation

1. First fail `TestJavaSSRFSource`. Use inert strings only. Cover the three call shapes
   and each exclusion. Reverse callers sharing a helper. Swap the query and header at
   equal totals. Verify UTF-8 ranges, digest, exact invocation, operation, receiver,
   transfer and operand. A literal sibling keeps all its earlier observation bytes.
   An unrelated earlier field leaves the request path unchanged.
2. `TestJavaSSRFSelection` rejects the wrong entry, API, language, origin, kind and slot
   in both directions. In `TestJavaSSRFRequest` inspect the real preview, ordered questions,
   choices, invocation, operand and blocker evidence. Supply answers for a raw destination,
   path-only control, an unsupported restriction and incomplete earlier reachability.
   Check the [documented outcomes](../../../docs/scan/analysis/ssrf.md#assessment-and-outcomes).
   A claimed allow-list without a cited guard cannot produce protection.
3. `TestJavaSSRFEntries` checks full, file, family, route and browser filters with JS and
   TS under one, two and default workers. Verify fixed and request callers retain their
   own results and grouping. `TestJavaSSRFReceipts` checks both readers, original pair
   and standalone, then refreshed digests with independent mutations of the owner, source,
   API, origin, dependency, destination citation, transfer, grouping and protection status.
   Exchange valid observation and request records at equal totals. Reject each mismatch.
   Check the saved glossary in Java-only and mixed reports, in both entry orders.
   Include the one-string Java operation only when its claim is selected. An observation
   alone or a selection excluding Java must preserve the previous coverage byte for byte,
   including in a later run in the same process.
4. Run `go test -count=3 -run '^TestJava(SSRF|Outbound)' ./scan/internal/... ./agent/cli`
   and the common gates. For 1, 32 and 128 repeated calls measure charged steps,
   allocations, time and request bytes. Compare earlier records, work limits and previews,
   including the unchanged observation component. The previous request-only gap may be
   replaced solely by its bound claim.

Preserve `parse.HoldsUse`, saved versions and protected baselines. Stay offline.
Stop on a duplicate classification, changed earlier operation, lost blocker or reader
disagreement. Retain failed attempts. Roll back the claim, its readers, selection and
coverage while keeping the fixed observation. Require independent reviews and green CI
before the owner merges.

- [ ] Fixed and request callers retain distinct records, evidence and outcomes.
- [ ] Both readers, earlier observations, cost, independent reviews and CI passed.

## Change log

Initial contract. No protocol changes are planned.
