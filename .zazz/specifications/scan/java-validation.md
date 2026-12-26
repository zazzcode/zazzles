# Java declared field validation

## Goal and boundaries

Show which declared constraint applies to a named request field and what
the handler actually does with it. Keep the declaration, the tested local,
the rejection and the later use together. A declared requirement alone cannot establish enforcement. The first binding covers a nonempty String
and a terminal return in a supported HTTP controller.

Read the [Java rollout](../../project/scan-language-foundation.md#java-analyzer-rollout),
[HTTP bindings](java-http-context.md), [general detection](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[analyzer checklist](../../standards/analyzers.md#bind-another-language),
[request standard](../../standards/decision-model-requests.md),
[shared entry model](../../architecture/common-entry-dispatch.md#the-records)
and [saved readers](../../architecture/saved-results.md#the-two-readers).
The [response contracts](https://github.com/zazzcode/zazzles/pull/724)
are pending. The separate [protocol work](https://github.com/zazzcode/zazzles/pull/726)
is also pending and supplies no prerequisite for this HTTP change.

## Decisions

1. Find the pattern before interpreting any library. Start from the existing
   [annotation reader](../../../scan/internal/langjava/http.go). Recognize
   a named query or header String with a separate, fully resolved, no-option
   `NotEmpty` mark on that same parameter. Neither mark supplies the other.
   Allow either annotation order. Require distinct, unambiguous imports or
   fully qualified names. Keep the original mapping and parameter identity.
   Reject unknown parameter roles, inferred field names, extra policy marks,
   ambiguous names, type shadows, wildcard imports and unsupported signatures.
   Match the HTTP namespace with the existing rule. The constraint namespace
   is independent. First test three constraint namespaces, including one
   invented package. All three must expose the HTTP entry, input and exact
   location of the apparent policy. Outside the verified contract, leave
   `java_field_policy_unresolved` at the mark without an enforcement claim.
   Do not suppress any other already supported operation.
2. [Jakarta NotEmpty](https://jakarta.ee/specifications/bean-validation/3.0/apidocs/jakarta/validation/constraints/NotEmpty.html)
   adds exactly one requirement on this String. Null and zero length fail.
   Do not require trimming, syntax, complexity or uniqueness. Do not infer
   a deployed validator from an import. [Spring method validation](https://docs.spring.io/spring-framework/reference/web/webmvc/mvc-controller/ann-validation.html)
   depends on framework support and configuration. `Valid` alone, a name
   like `password` or the lack of a guard on an unconstrained parameter
   cannot create this policy. Python's [form policy](../../../scan/internal/langpy/validation.go)
   supplies a precedent for a source-declared requirement. JS/TS field reads
   and PHP request handling cannot establish this Java parameter constraint.
3. Read the handler body once for all eligible inputs, separately from the
   other operation walks. For a complete local guard require a public
   concrete String-returning method with two executable statements. First,
   `if (v == null || v.isEmpty()) return "missing";` rejects the same local.
   Allow any unescaped String literal on the rejecting return and optionally
   one braced block around it. Then `return v;` is the first normal use.
   Resolve the receiver and both reads to the bound parameter. Require the
   exact short-circuit order, empty argument list and no other branches,
   aliases or intervening statements. Preserve the condition, early return
   and normal use as separate citations. A terminal return here describes a
   value boundary. It supplies no SQL, HTML or authorization claim.
4. Produce one `input_validation_candidate` per verified annotation in the
   invocation, including a blocked record when the guard or use is unknown.
   Anchor the sink at the annotation and the dependency at the annotated
   parameter. Preserve the request role, external projection, local identifier,
   annotation and any short-name import, plus the actual guard and both returns
   when proven. Count repeated inspection against the existing work budget.
   Keep the HTTP reader's sixteen-formal and 256-byte excerpt limits. When
   a required source cannot be represented, record a located work-limit gap,
   never a truncated proof. No policy can affect a sibling invocation.
5. Follow the [source-backed check model](../../../scan/internal/analysis/analysis.go).
   Use `Check.ID` equal to `source-field-policy`, kind `validation`, the
   entry's HTTP method and path, exactly the external name in `Fields` and
   the `Validation` text
   `The field must be non-null and nonempty before use.`
   The external name in `Fields` must agree with the policy evidence. Leave
   `Protection`, `LoggingPrivacy` and `Selector` unset. This internal check
   adds no user check kind, selector match or new CLI option. Preserve
   `RecordCheckMatches` for supplied checks, even on a route with both
   logging and validation. Do not combine fields with the same external
   spelling in different transports. An ID alone cannot identify an
   internal check. Identify the Java source policy by its Java validation
   use, annotation site and the complete check above. Exclude it from
   supplied check counts in the producer and both readers. Associate its
   coverage with the invocation and component, without a check ID or a
   redaction reason. Preserve existing Python coverage. Reject inconsistent
   policy identities before accepting a saved count.
6. Use `Completeness.ClaimKind` equal to `validation` with roles
   `input_source`, `field_policy`, `invoked_callable` and `control_flow`.
   Finalization supplies registration, dispatch and invocation evidence.
   Incomplete guards, missing returns, ignored tests, earlier reads,
   reassignment and opaque calls require a located `java_validation_unresolved`
   blocker and can never establish protection or a confirmed failure.
   Missing code cannot rule out framework enforcement. Preserve other Java
   claims under the same invocation, `parse.HoldsUse` and earlier-call checks.
7. Extend only the existing public `input-validation` family, internally
   `validation`. Select `language.validation.java` with one Java guideline.
   Keep `validation-components-v2` and its three ordered questions
   `field_requirement`, `validation` and `enforcement_coverage`. Preserve
   [the policy gate](../../../scan/internal/judge/validation.go) for attached
   checks and family selection. The guideline separates declared policy,
   explicit guard and unknown framework coverage. Reject non-HTTP Java
   entries and conflicting source, policy or invocation facts. In both
   saved readers compare the exact declaration, role, quoted field, method,
   transfer order, check text, control flow, blockers and answer eligibility.
   No generic record can inherit the Java binding by changing a label.

## Delivery and ownership

Implement one reviewable PR. The Java implementer owns the first row. The
lead serializes the remaining changes. Separate agents supply the tests.
The [cookie binding](java-configuration.md) can proceed independently.
Recheck both input readers together before merging the second change.

| Change | Files | Purpose |
|---|---|---|
| Add | `scan/internal/langjava/validation.go` and `validation_test.go` | Recognize a policy and its bounded guard. |
| Edit | `scan/internal/langjava/http.go`, `source.go` and `invocation.go` | Admit the second mark and preserve each handler's input and operation order. |
| Add or edit | `scan/internal/analysispacks/families.go`, `descriptors.go`, `select.go`, `validation.go`, `scan/internal/guidelines/families.go` and new `validation_java.md` | Select the Java guidance and validate policy evidence. |
| Edit | `scan/internal/analysis/selectors.go`, `coverage.go`, `coverage_validation.go` and `agent/internal/codescan/wire_coverage.go` | Keep internal uses out of supplied check counts and rows in both saved forms. |
| Add or edit | New `internal/scanreceipt/java_validation.go`, `scan/internal/analysis/saved_evidence.go`, `agent/internal/codescan/wire_scan.go`, `wire_indices.go` and `wire_report.go` | Project and compare both records including validation text. |
| Add | `java_validation_test.go` in `scan/internal/analysispacks`, `scan/internal/judge` and `scan/internal/pipeline`, plus `agent/cli/scan_java_validation_test.go` | Check selection, questions, policy outcomes, filters and saved reports. |
| Edit | `docs/scan/running-scans.md`, `detection-capabilities.md`, `detection-capabilities/input-validation.md`, `analysis/input-validation.md` and `.zazz/architecture/analysis-packs.md` | Document the policy source and limits. |
| Edit | This contract, `.zazz/specifications/spec-index.md` and `.zazz/learnings/scan-adding-new-language/README.md` | Record measurements and preparation for Go. |

## Acceptance and rollback

1. Fail `TestJavaValidationSource` first. Check all three providers, both
   annotation orders, UTF-8, comments, named header and query inputs, two
   fields on one route and two routes using the same local. Verify exact
   offsets and the guard order. Check all exclusions and incomplete cases
   above. Include a prior supported call and the budget boundary.
2. `TestJavaValidationSelection` and `TestJavaValidationRequest` compare the
   three questions, role citations and actual offline requests. Reject
   another caller, altered check and unrelated roles. Exercise a complete
   rejection path with sufficient answers (`protected_for_claim`), an
   insufficient answer with complete coverage (`poor_practice`), and
   a blocker with otherwise sufficient answers (`needs_evidence`). Preserve the
   existing Python policy and Java HTTP request bytes.
3. `TestJavaValidationEntries` compares whole inventory, selected file,
   route, entry, browser and family filters at one, two and default workers.
   Verify explicit check counts separately from the internal source check.
   Supply a `sql_query` check named `source-field-policy` on the same route
   as one annotated parameter and no SQL use. Require one supplied match
   with zero uses and one validation use on its own component row. Require
   both readers to reject a count of one and a substituted check row.
   `TestJavaValidationReceipts` accepts standalone and paired reports. Refresh
   pair digests after changing a field, role, guard, order, check ID or text,
   source pin, coverage, result and caller. Both readers reject each change.
4. Run `go test -count=3 -run '^TestJavaValidation' ./scan/internal/... ./agent/cli`
   and the [common checks](../../project/scan-language-foundation.md#entry-and-analyzer-checks).
   Measure time, allocations, node charges and preview bytes at 1, 32 and
   128 routes. Use inert text, offline previews and compatible saved runs.

Stop on a reader disagreement, lost earlier call, policy guessed from a
name or changed unrelated request. Revert the producer, input admission,
selection and both consumers together while retaining independent bindings.

- [ ] The supported guard and every incomplete case have the expected evidence.
- [ ] Both readers, prior comparisons, costs, independent review and CI passed.

## Implementation and review change log

Initial contract for a source-declared nonempty field policy.

Pass 1 separated internal coverage from a supplied check with the same ID.
