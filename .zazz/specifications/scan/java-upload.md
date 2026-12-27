# Java multipart upload writes

## Outcome and dependencies

Tie an uploaded part and its stored name to the same Java HTTP invocation.
Keep a fixed destination separate from a destination built from the original
client filename. Show the exact write without assuming a served directory.
Build after [Java document operations](java-document.md) using the existing
[HTTP context](java-http-context.md), [shared methods](java-shared-methods.md) and
[registration boundary](java-registration.md). HTTP is the only supported form.

Read [general detection](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[the binding checklist](../../standards/analyzers.md#bind-another-language),
[upload facts](../../../scan/internal/analysis/upload.go),
[shared evidence](../../../scan/internal/parse/upload_claims.go),
[outcomes](../../../docs/scan/analysis/file-upload.md#outcomes),
[common checks](../../project/scan-language-foundation.md#entry-and-analyzer-checks)
and [both readers](../../architecture/saved-results.md#the-two-readers).

## Decisions

JS and TS can bind storage registered on an Express route. A registration alone
does not establish execution in Java. Python's verified file receiver and PHP's
separate temporary path and name demonstrate the shared distinction between
content, stored name and location. None identifies a Java part. Keep the existing
`upload-components-v2` questions, policy, coverage checks and dependency indices.

1. Collect an annotated object parameter, its external key, declared type and
   imports, receiver call and distinct destination expression. Keep a nested
   filename read linked to its own receiver. Inspect this intermediate evidence
   before comparing package or operation names. Test a typed Spring shape, a
   second library with a string destination and an invented collector with the
   same syntax. Rename fields and operations. All three retain positions and
   ownership. Only a proven contract can identify an upload write. A destination
   call can prepare a value without storing content. Neither general syntax,
   package membership nor questions about restrictions can supply that fact.
2. In a supported Spring HTTP handler, bind an explicit, unique literal
   [RequestPart](https://docs.spring.io/spring-framework/docs/6.2.x/javadoc-api/org/springframework/web/bind/annotation/RequestPart.html)
   name on a
   [MultipartFile](https://docs.spring.io/spring-framework/docs/6.2.x/javadoc-api/org/springframework/web/multipart/MultipartFile.html)
   parameter. Keep the literal name separate from the local parameter and
   preserve parameter, annotation and type evidence. Use one external
   `http.upload` input with one projection and the typed parameter as origin.
   Both readers must agree on that identity. This object is never a query
   string, header, response or implicit logging input. Keep earlier input roles
   unchanged. Reject missing or duplicate keys, arrays, containers, lookalikes,
   ambiguous imports, inherited handlers and unsupported signatures.
3. Bind `MultipartFile.transferTo(File)` with one
   [File](https://docs.oracle.com/en/java/javase/21/docs/api/java.base/java/io/File.html)
   constructed directly from one ordinary literal with a fixed extension or
   from the same part's `getOriginalFilename()`. Require verified declared
   types and full names or unambiguous imports. Support a direct call and
   a single non-overridable same-class helper receiving the part. Keep the
   exact argument and formal per invocation. Exclude the Path overload, file
   aliases, reassignment, other providers, unknown filename expressions and
   a different part's name. Preserve a located gap for an apparent write
   with missing evidence. A part alone gives no write. Do not run or simulate
   a filesystem operation.
4. Emit one `file_upload_candidate` with `java-spring-part-file-v1` and
   `UploadFacts`. The receiver supplies `upload_content`. The client-name
   case has a second dependency for `stored_name` with its own terminal
   transfer, even though both start at one parameter. Both paths have distinct
   indices. Use `client` for the name and extension in that case. Use
   `server_generated` and `fixed` for a literal name with fixed extension.
   Preserve the exact destination, filename call, binding, handler and helper
   in context and cite `upload_operand`. No implicit content or type controls.
   Set `destination_served` to `unknown`. Never infer deployment, containment
   or a successful write. Do not add a path claim from upload facts alone.
   Keep earlier use uncertainty as a blocker. Process newly supported handlers
   after existing work. Retain `parse.HoldsUse` and all prior saved versions.
5. Require matching language, API, part, invocation, dependency roles and
   destination at selection and in both readers. Prevent a foreign contract
   from carrying Java part facts. Preserve earlier components and request
   bytes. Apply the existing outcomes. A served-executable answer cannot
   establish serving. A client-supplied name cannot establish a fixed
   extension. An earlier unresolved effect precludes protection.

## Ownership

One implementation PR, estimated at 24–36 files. The assigned upload
implementer owns the reader and local tests. The lead integrates shared paths.

| Action | Repository files | Responsibility |
|---|---|---|
| Add | `scan/internal/langjava/upload.go` and `upload_test.go` | Bind the named part, destination and write. |
| Edit | `scan/internal/langjava/http.go`, `source.go`, `invocation.go` | Keep part identity through supported handlers, helpers and work limits. |
| Edit | `internal/scanreceipt/java_http.go`, `scan/internal/analysis/entry_validation.go`, `agent/internal/codescan/wire_evidence.go` | Admit only a bound, named Java multipart input. |
| Edit | `scan/internal/analysispacks/upload.go`, `code_redirect.go`, `select.go`, `families.go`, `families_test.go` | Select the Java operation with its own owner, applicability and guidance. |
| Add or edit | `internal/scanreceipt/java_upload.go`, `scan/internal/analysis/saved_evidence.go`, `saved_protection.go`, `agent/internal/codescan/wire_indices.go`, `wire_protection.go` | Validate both roles, inputs, transfers, paths and outcome. |
| Add | `java_upload_test.go` under `scan/internal/analysispacks`, `judge`, `pipeline` and `report`, and `agent/cli/scan_java_upload_test.go` | Check both directions, scheduling, rendering and intake. |
| Edit | `scan/internal/report/findings.go`, `finding_types.go`, `docs/scan/analysis/file-upload.md`, `running-scans.md`, `detection-capabilities.md`, `detection-capabilities/file-upload.md`, `.zazz/architecture/analysis-packs.md` | Keep report coverage local to the selected operations. Update the user guide and tables. |
| Update | `.zazz/specifications/scan/java-upload.md`, `.zazz/specifications/spec-index.md`, `.zazz/learnings/scan-adding-new-language/README.md` | Record evidence and lessons after the specification lands. |

## Acceptance and rollout

1. First fail `TestJavaUploadSource`. Use inert strings for the three shapes
   and each exclusion. Verify exact UTF-8 spans, digest, key, parameter,
   receiver, helper, filename call, destination and caller. Reverse two callers
   and swap two same-type parts at equal counts. Include another handler
   using a query string with the same local name and a handler with no write.
2. `TestJavaUploadSelection` rejects the wrong language, entry, library,
   contract, origin, operand, role and dependency in both directions.
   `TestJavaUploadRequest` checks ordered questions, choices, both dependency
   paths and the exact invocation in the real preview. Supply answers for a
   client name, a fixed name, an unsupported serving assertion and a blocker.
   Verify practice and protection outcomes against the shared rules.
3. `TestJavaUploadEntries` checks full, route, file, family and browser
   selection across both UI layouts, worker counts and shared helpers.
   `TestJavaUploadReceipts` accepts original standalone and paired reports.
   Refresh pair digests and reject independent changes to roles, key, owner,
   digest, actual, filename, destination, path index, API, grouping and
   protection. Exchange valid parts and compare both readers. Check mixed
   and filtered report text with and without the Java write.
4. Run `go test -count=3 -run '^TestJavaUpload' ./scan/internal/... ./agent/cli`
   and common checks. Compare earlier HTTP inputs, upload records, previews
   and partial work limits. Measure charged nodes, allocations, elapsed time
   and request bytes at 1, 32 and 128 calls.

Stay offline. Stop on cross-part attribution, a claim about serving, a reader
disagreement or a changed earlier record. Retain the failure. Revert the
part extension, producer, selection, readers and coverage together. Require
independent review and green CI before owner merge.

- [ ] The content, name and location remain separately attributable.
- [ ] Earlier records, both readers, cost, independent reviews and CI passed.

## Change log

Initial contract. No multipart parsing or request execution is required.
