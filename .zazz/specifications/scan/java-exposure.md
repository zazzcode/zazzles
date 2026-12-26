# Java diagnostic response output

## Outcome and dependencies

Show that an HTTP handler writes the Java system properties object to its own
response. Separate the diagnostic operation, response binding and route. The
record has no request source. It makes no assertion about actual property
values, deployed guards or browser execution. Follow the [Java response writer](java-xss.md)
in this change and the [Java HTTP invocation](java-http-context.md).
The earlier [multipart contract](java-upload.md) is pending in
[#721](https://github.com/zazzcode/zazzles/pull/721).

Read [general detection](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[the binding checklist](../../standards/analyzers.md#bind-another-language),
[diagnostic output](../../../docs/scan/analysis/information-exposure.md),
[the operation facts](../../../scan/internal/analysis/exposure.go),
[the question contract](../../../scan/internal/analysispacks/exposure.go),
[the policy](../../../scan/internal/judge/exposure.go),
[common checks](../../project/scan-language-foundation.md#entry-and-analyzer-checks)
and [both readers](../../architecture/saved-results.md#the-two-readers).

## Decisions

PHP can record a diagnostic operation at the output of its return value.
JS and TS can identify a runtime object sent through a response. There is
no Python exposure adapter in this catalog. Java can reuse the distinction
between what a diagnostic operation returns and whether the entry serves it.
A collection of property names, a log statement and a rendered document
each require separate evidence. Leave field classification and application
authorization with their existing owners.

1. Begin with the writer facts established for HTML output. Reuse the
   receiver declaration, helper bindings, chain and ordered argument. Collect
   the nested static call and its arguments independently of its name. Keep
   the associations when a method is renamed, a different library supplies a
   value or a builder returns an object. Compare three distinct libraries
   before selection. Use the servlet writer, a second library with the same
   call shape and an invented builder library. Assert the same intermediate
   receiver and operand evidence at their own source ranges.
2. Require the bound `jakarta.servlet.http.HttpServletResponse` and
   [getWriter()](https://jakarta.ee/specifications/servlet/6.0/apidocs/jakarta.servlet/jakarta/servlet/ServletResponse.html#getWriter%28%29)
   followed by [print(Object)](https://docs.oracle.com/en/java/javase/21/docs/api/java.base/java/io/PrintWriter.html#print%28java.lang.Object%29)
   on that result. The only argument must be the direct fully qualified
   [java.lang.System.getProperties()](https://docs.oracle.com/en/java/javase/21/docs/api/java.base/java/lang/System.html#getProperties%28%29)
   with no arguments and no intervening operation. Prove the qualifier is
   unshadowed, including the first identifier. Reject local lookalikes,
   ambiguous types, inherited resolution and aliases. The writer prints the
   object representation. This proves no specific value or secret.
3. Accept the straight-line prefix of a handler or one non-overridable
   same-class helper receiving the actual response. Preserve a response-only
   handler without synthesizing a request dependency. Record the exact
   response declaration, call, diagnostic expression, helper and caller
   excerpts with UTF-8 ranges. Stop at branches, assignments, earlier
   unresolved response use and unreadable control flow. Report a located
   gap for incomplete apparent output. Preserve work limits and ordering.
   Discarded properties, logging, a fixed message, a single selected key,
   an unrelated writer, an unbound method and a redirect are controls.
4. The Java reader emits one `analysis.CandidateUse` with `analysis.ExposureFacts`
   per operation and invocation. `analysispacks.Select` checks the
   `info_exposure_candidate` binding with
   `java-system-properties-v1`, operation `System.getProperties`, subject
   `configuration` and `entry_served` equal to `yes` for the mapped entry.
   Require `diagnostic_operation`, `entry` and `control_flow` plus the
   writer binding. Include the straight-line control evidence. Keep guards,
   flags and request dependencies absent. An earlier registration alone
   establishes no restriction. No HTML type is required for disclosure.
5. Select `exposure-components-v1` with Java-only guidance. Bind the source
   language, HTTP entry and operation together in both directions. Keep
   `exposure_output` and `exposure_reach` separate. Use the existing decision
   table. A restricted answer without a supported guard stays Review.
   Keep document disclosure, other adapters, logging and field policy intact.
   No model request may include runtime properties.

## Ownership

One implementation PR after the writer, estimated at 22–34 counted files.
The dedicated implementer owns the first row. The lead integrates the rest.

| Action | Repository files | Responsibility |
|---|---|---|
| Add | `scan/internal/langjava/exposure.go` and `exposure_test.go` | Identify the static diagnostic call in the bound writer argument. |
| Edit | `scan/internal/langjava/writer.go`, `invocation.go` and `source.go` | Reuse writer identity and remaining work, including handlers without request fields. |
| Edit | `scan/internal/analysispacks/exposure.go`, `families.go`, `families_test.go`, `descriptors.go`, `select.go`, `scan/internal/guidelines/families.go` and `scan/internal/judge/exposure.go` | Add the Java contract, guidance and policy applicability. |
| Add or edit | `internal/scanreceipt/java_exposure.go`, `java_writer.go`, `scan/internal/analysis/saved_evidence.go`, `saved_protection.go`, `agent/internal/codescan/wire_indices.go` and `wire_protection.go` | Join the exact writer, diagnostic, control flow and answer evidence on both paths. |
| Add or edit | `java_exposure_test.go` in `scan/internal/analysispacks`, `judge`, `pipeline` and `report`, `scan/internal/report/findings.go`, `finding_types.go`, `guidance.go` and `agent/cli/scan_java_exposure_test.go` | Verify the questions, policy, grouping, selection and report scope. |
| Edit | `docs/scan/analysis/information-exposure.md`, `running-scans.md`, `detection-capabilities.md`, `detection-capabilities/information-exposure.md` and `.zazz/architecture/analysis-packs.md` | Describe the scope and refresh generated coverage. |
| Update | `.zazz/specifications/scan/java-exposure.md`, `.zazz/specifications/spec-index.md` and `.zazz/learnings/scan-adding-new-language/README.md` | Record verification and lessons after this contract lands. |

## Acceptance and rollout

1. Fail `TestJavaExposureSource` first on inert text. Show exact ranges for
   direct and shared calls, response-only handlers, reversed caller order,
   comments, UTF-8 and same-named methods. Exercise every exclusion and all
   three general comparisons. A mapped handler that never sends the value
   produces no diagnostic claim.
2. `TestJavaExposureSelection` rejects wrong owner, contract, entry, subject,
   output and a rendered-document substitution. `TestJavaExposureRequest`
   checks actual preview bytes, the two ordered questions, choices, evidence
   roles and absence of fabricated input or guard. Compare internal state
   with reachability, benign output, unknown, unsupported restriction,
   contradictory answers, missing roles and blockers offline.
3. `TestJavaExposureEntries` compares full, file, route, explicit family and
   browser selection in both UI layouts and under each worker setting.
   `TestJavaExposureReceipts` accepts valid standalone and paired reports,
   then changes invocation, digest, operand, receiver, diagnostic, subject,
   entry, guards, answer and grouping separately. Swap two callers at equal
   totals and refresh pair digests. Both readers must reject inconsistent
   reports. `TestJavaExposureReport` checks rendered coverage and the action
   to remove the system properties write from the Java response. Exclude
   `phpinfo()` advice on Java records. Preserve earlier actions and compare
   Java-only, mixed orders and filtered glossaries.
4. Run `go test -count=3 -run '^TestJavaExposure' ./scan/internal/... ./agent/cli`
   and the common gates. Compare earlier previews and reports, including
   reflected HTML, rendered documentation and logging. Measure work, time,
   allocations and preview bytes at 1, 32 and 128 calls. Retain `parse.HoldsUse`.

Use inert inputs and saved evidence only. Never read host properties or run
an application. Stop and preserve a lost invocation, changed earlier record,
unsupported protection or disagreement. Roll back selection, diagnostic
production, consumers and guidance together. Keep the reflected writer.

- [ ] The operation, output and control evidence belong to one HTTP invocation.
- [ ] Earlier results, both readers, cost, independent reviews and CI passed.

## Change log

Initial contract for direct system properties output.
