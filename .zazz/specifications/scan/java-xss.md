# Java reflected HTML output

## Outcome and dependencies

Identify where a named query or header string is written into HTML by the
servlet response for this [Java HTTP invocation](java-http-context.md).
Record the actual position in the markup. Keep browser actions separate.
Follow the [multipart work](java-upload.md), specified in pending
[#721](https://github.com/zazzcode/zazzles/pull/721), to serialize changes to
the reader and both report consumers. This contract applies to HTTP only.

Read [general detection](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[the binding checklist](../../standards/analyzers.md#bind-another-language),
[reflected output](../../../docs/scan/analysis/xss.md#implemented-reflected-server-output),
[context](../../../scan/internal/parse/html_context.go),
[the five questions](../../../scan/internal/analysispacks/xss.go),
[decision policy](../../../scan/internal/judge/xss.go),
[common gates](../../project/scan-language-foundation.md#entry-and-analyzer-checks)
and [both readers](../../architecture/saved-results.md#the-two-readers).

## Decisions

Express writes need the response receiver and HTML type. PHP output and Python
page returns use their own execution contracts. A Java method return can be a
view name or serialized data. Only a verified response writer establishes a
body write here. Keep browser, named page, template, stored and cross-tier
claims under their existing contracts. They require different evidence, including
a specific producer or storage origin. A matching URL or database call cannot
supply that evidence.

1. Collect the receiver declaration, both call sites of a chained invocation,
   argument position, expression, prefix, suffix, source and earlier response
   operations before choosing a library. Preserve these facts for a renamed
   method. Compare three distinct libraries before selection. Use the servlet
   writer, a second library with an equivalent chain and an invented builder
   library. Assert the same intermediate receiver and operand facts at their
   own spans even where no supported output follows. Reuse the invocation and
   response identities in [Java redirects](java-redirect.md),
   specified in pending [#694](https://github.com/zazzcode/zazzles/pull/694)
   and implemented in pending [#709](https://github.com/zazzcode/zazzles/pull/709).
2. Require an unambiguous `jakarta.servlet.http.HttpServletResponse` formal.
   Follow a direct handler or one non-overridable same-class helper that
   receives both the response and string. Keep each actual paired with its
   formal. In the writing method require
   [setContentType](https://jakarta.ee/specifications/servlet/6.0/apidocs/jakarta.servlet/jakarta/servlet/ServletResponse.html#setContentType%28java.lang.String%29)
   with the literal `"text/html"` on that receiver before
   [getWriter()](https://jakarta.ee/specifications/servlet/6.0/apidocs/jakarta.servlet/jakarta/servlet/ServletResponse.html#getWriter%28%29)
   and [write(String)](https://docs.oracle.com/en/java/javase/21/docs/api/java.base/java/io/PrintWriter.html#write%28java.lang.String%29)
   as one chained statement. A redirect, different receiver, earlier writer
   use or ambiguous declaration cannot establish this sequence. An explicit
   JSON or plain text response supplies no HTML claim.
3. Accept the bound string by itself or one occurrence surrounded by optional
   ordinary string literals joined with `+`. Classify the decoded fixed prefix
   with `parse.HTMLOutputContext` only within the simple contexts tested
   below. Reject ambiguous syntax, including a tag delimiter inside a quoted
   value, before using that classifier. Retain the original UTF-8 source ranges of
   the expression and its parts. Do not guess at escaping, dynamic prefixes,
   text blocks, multiple substitutions, aliases or transformations. Refuse
   shadowed declarations, ambiguous helpers and unsupported overloads. Leave a
   located gap for an uncertain apparent write, including missing, late,
   dynamic or conflicting content type. Stop at an unknown branch, reassignment
   or incomplete prefix. Preserve earlier calls and spend only remaining work.
4. The Java reader emits one `analysis.CandidateUse` with `analysis.XSSFacts`
   per proven call and invocation. `analysispacks.Select` checks the
   `xss_candidate` binding. Require
   `java-servlet-html-v1`, `reflected`, HTTP, the exact content type, actual
   context, raw protection and resolved request origin. Include `render_source`,
   `render_binding` and `render_context` with handler, call, type, response and
   helper evidence. An earlier unresolved use of the input blocks a positive
   protection decision. No encoding or sanitization is established here.
   Require the Java contract and Java file in both directions, including when
   the general XSS selector has no entry list.
5. Keep `xss-components-v4` and all five ordered questions. Supply servlet
   semantics to Java records alone. Keep request and glossary content for
   browser and earlier server adapters unchanged. Never infer an installed
   version, runtime delivery or deployment settings from source.

## Ownership

One implementation PR, estimated at 24–36 counted files. The dedicated
implementer owns the first row. The lead integrates the remaining rows.

| Action | Repository files | Responsibility |
|---|---|---|
| Add | `scan/internal/langjava/writer.go`, `writer_test.go`, `xss.go` and `xss_test.go` | Collect the writer and input facts, then verify the output and context. |
| Edit | `scan/internal/langjava/invocation.go`, `source.go` and `redirect.go` | Reuse response binding, ordering, caller identity and budgets. |
| Edit | `scan/internal/analysispacks/xss.go`, `xss_selection.go`, `families.go`, `families_test.go`, `select.go`, `descriptors.go` and `scan/internal/guidelines/families.go` | Select Java rendering and guidance only for a proven invocation. |
| Add or edit | `internal/scanreceipt/java_writer.go`, `java_xss.go`, `scan/internal/analysis/saved_evidence.go`, `saved_protection.go`, `agent/internal/codescan/wire_indices.go` and `wire_protection.go` | Bind both saved forms to the same invocation, expression, content type and context. |
| Add or edit | `java_xss_test.go` in `scan/internal/analysispacks`, `judge`, `pipeline` and `report`, `scan/internal/report/findings.go` and `agent/cli/scan_java_xss_test.go` | Verify selection, questions, decisions, filtering and saved evidence. |
| Edit | `docs/scan/analysis/xss.md`, `running-scans.md`, `detection-capabilities.md`, `detection-capabilities/cross-site-scripting.md` and `.zazz/architecture/analysis-packs.md` | Refresh guidance and generated coverage. |
| Update | `.zazz/specifications/scan/java-xss.md`, `.zazz/specifications/spec-index.md` and `.zazz/learnings/scan-adding-new-language/README.md` | Record verification and lessons after this contract lands. |

## Acceptance and rollout

1. Fail `TestJavaXSSSource` first on inert Java text. Check direct and shared
   helper calls with renamed formals, reversed callers, comments, non-ASCII
   literals and exact ranges. Assert the following expected labels independently
   of the classifier. For decoded prefixes `<p>`, `<span title="`,
   `<span title=`, `<button onclick="`, `<a href="`, `<script>` and `<style>`
   expect `html_text`, `html_attribute`, `unquoted_attribute`,
   `active_attribute`, `url`, `script` and `style` respectively.
   For `<span title="a > b` require a located gap and no HTML claim.
   Exercise each exclusion above and fixed output. Verify distinct same-named
   methods and a redirect-only control.
2. `TestJavaXSSSelection` rejects wrong entry, language, API, response, origin,
   claim type and missing context. `TestJavaXSSRequest` checks actual preview
   bytes, ordered questions and choices, evidence and absence of foreign server
   assumptions. Exercise consistent raw answers, unsupported protection,
   inconsistent answers, missing evidence and blockers offline.
3. `TestJavaXSSEntries` covers full, explicit family, file, route and browser
   filters, both UI layouts and worker counts. Preserve independent browser
   claims. `TestJavaXSSReceipts` accepts valid standalone and paired reports.
   Refresh pair digests and change caller, owner, source digest, response, type
   position, operand, context, protection and grouping separately. Swap two
   valid calls at equal totals. Require both consumers to reject each change.
   Compare Java-only, mixed orders and filtered glossaries.
4. Run `go test -count=3 -run '^TestJavaXSS' ./scan/internal/... ./agent/cli`
   and the common gates. Verify earlier XSS and redirect results and preview
   bytes. Measure charged nodes, allocations, elapsed time and request bytes
   at 1, 32 and 128 calls. Retain `parse.HoldsUse`.

Use inert inputs and saved evidence only. Stop and keep the case on reader
disagreement, lost caller, changed earlier output or unsupported protection.
Revert the writer, selection, both readers and guidance together. If another
binding consumes the writer, revert that dependent binding first.

- [ ] The source, type and actual output position belong to one invocation.
- [ ] Both readers, earlier results, cost, independent reviews and CI passed.

## Change log

Initial contract for reflected servlet output.
