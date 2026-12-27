# Java document operations

## Outcome and dependencies

Show how one named Java HTTP string becomes a document argument on a declared
MongoDB collection. Keep the value, its conversion and the receiving call separate.
Use the [Java invocation](java-http-context.md). The [field binding](java-code.md)
is pending in [#708](https://github.com/zazzcode/zazzles/pull/708).
Integrate after the [fixed observations](java-outbound.md) and
[request destinations](java-ssrf.md), both pending in [#714](https://github.com/zazzcode/zazzles/pull/714).
This contract covers HTTP only.

Read [general detection](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[the binding checklist](../../standards/analyzers.md#bind-another-language),
[the earlier package rule](detection-generalization/19-database-package-operations.md),
[document operations](../../../docs/scan/analysis/database-injection.md#native-mongodb-driver-operations),
[the current questions](../../../scan/internal/analysispacks/nosql.go),
[the decision path](../../../scan/internal/judge/document_operation.go),
[common checks](../../project/scan-language-foundation.md#entry-and-analyzer-checks)
and [both readers](../../architecture/saved-results.md#the-two-readers).

## Decisions

The native JS/TS driver path proves a link to the imported package, then asks about
the operation and the request value. Its separate Mongoose, Prisma and MarsDB
contracts use other evidence. There is no Python or PHP document family here.
Java can reuse the two questions and policy of `document-operation-v3`. It needs
its own receiver proof, entry facts and explanation of how a string becomes a
document. A Java string alone cannot establish a parsed document.

1. Start with the syntax of an outer instance field call containing one static
   conversion with one argument. Before identifying packages, record the receiver
   declaration and import, receiver and two call spans, converter type and import,
   argument position, expression, source, actual and formal when forwarded, and
   invocation. Preserve these associations for a renamed field or method, a second
   library with the same syntax and an invented builder. Unknown calls need no
   report record. Check the intermediate evidence directly before type selection.
2. Require an unambiguous final instance field of type
   [MongoCollection](https://mongodb.github.io/mongo-java-driver/5.5/apidocs/driver-sync/com/mongodb/client/MongoCollection.html)
   parameterized by `org.bson.Document`. Require
   [Document.parse(String)](https://mongodb.github.io/mongo-java-driver/5.5/apidocs/bson/org/bson/Document.html)
   at the single argument, converting a bound query or header string from the
   handler or one non-overridable same-class helper. Use explicit imports or full
   names. Exclude raw types, aliases, wildcards, conflicting definitions, shadows,
   static callers, inherited classes, literals, other conversions and overloads.
   A conflicting or unreadable apparent binding leaves a located gap. A valid
   converter on another client supplies no MongoDB operation.
3. The converter identity establishes document parsing. Method spelling, syntax
   and package membership alone cannot distinguish a selection, a stored document
   and an unrelated call. Use the same receiver rule for `countDocuments`,
   `insertOne` and a previously unseen method. Never enumerate outer operations.
   All three produce a question when the evidence above holds. The questions decide
   what the operation means. An unknown operation must allow Review.
4. Emit one additive `nosql_query_candidate` per invocation and call using
   `java-mongodb-document-v1`. Keep the source, transfers including the inner
   argument and conversion, terminal operand, call, handler and helper source
   ranges. The receiver path goes from the relevant import or qualified
   declaration through the bound field to the call. Keep the call last in
   `sink_binding` because the request encodes it separately. Include complete
   bounded handler and helper excerpts. Preserve the file digest and UTF-8 byte
   offsets. An earlier use of the same HTTP field leaves a blocker. Spend only
   remaining expansion work, preserve the earlier statement order and stop at
   an unreadable prefix or excerpt limit.
5. Add Java entry notes about string parameters and the conversion. Keep Node
   framework notes and JS operand facts out of the Java request. Preserve both
   earlier document versions on input. Bind the new contract only to Java HTTP,
   the matching collection, an actual conversion, the two ordered questions and
   this invocation. Use the existing outcome policy, including the evidence and
   probability requirements for protection. Preserve the JS/TS request bytes.
   Never infer an installed version, actual execution or runtime behavior from
   a declaration or registration.

## Ownership

One implementation PR after this contract, estimated at 22–34 counted files.
The assigned reader implementer owns the first row. The lead integrates the
shared behavior, tests, guidance and saved checks.

| Action | Repository files | Responsibility |
|---|---|---|
| Add | `scan/internal/langjava/document.go` and `document_test.go` | Collect the operand and receiver first, then bind the verified types. |
| Edit | `scan/internal/langjava/fields.go`, `invocation.go`, `source.go` | Retain type arguments, scheduling, caller identity and earlier uses. |
| Edit | `scan/internal/analysispacks/nosql.go`, `families.go`, `descriptors.go`, `select.go`, `families_test.go`, `scan/internal/guidelines/families.go` | Add isolated Java guidance, contract and selection. |
| Edit | `scan/internal/judge/document_operation.go`, `validation.go`, `scan/internal/report/answer_guidance.go`, `finding_types.go`, `findings.go` | Choose the document request and describe its evidence only in reports that retain it. |
| Add or edit | `internal/scanreceipt/java_document.go`, `scan/internal/analysis/saved_evidence.go`, `saved_protection.go`, `agent/internal/codescan/wire_indices.go`, `wire_protection.go` | Enforce the same language, source, operation and protection requirements. |
| Add | `java_document_test.go` in `scan/internal/analysispacks`, `judge`, `pipeline` and `report`, plus `agent/cli/scan_java_document_test.go` | Exercise selection, requests, mixed entries, local glossary and both readers. |
| Edit | `docs/scan/analysis/database-injection.md`, `running-scans.md`, `detection-capabilities.md`, `detection-capabilities/nosql-injection.md`, `.zazz/architecture/analysis-packs.md` | Document scope and refresh generated tables. |
| Update | `.zazz/specifications/scan/java-document.md`, `.zazz/specifications/spec-index.md` and `.zazz/learnings/scan-adding-new-language/README.md` | Record verification after the contract lands. |

## Acceptance and rollout

1. First fail `TestJavaDocumentSource` on inert text. Check exact spans and
   identity for direct, helper, reversed callers, swapped query and header,
   earlier use, static conversion and generic field. Compare all three general
   shapes before selection. Exercise every exclusion and each outer operation
   above. A fixed caller sharing the helper has no request dependency.
2. `TestJavaDocumentSelection` rejects wrong language, entry, owner, contract,
   missing conversion, source or receiver and a JS API with Java facts.
   `TestJavaDocumentRequest` checks actual preview bytes, both ordered questions
   and choices, excerpts, receiver path, entry notes and the absence of JS facts.
   Supply answers for a query, pure storage, unrelated and unknown operations,
   a blocker and both sides of the protection threshold.
3. `TestJavaDocumentEntries` checks full, file, route, family and browser
   filters, both UI layouts, JS/TS, worker counts and shared helpers.
   `TestJavaDocumentReceipts` accepts original pairs and standalone reports,
   then rejects independent changes to the caller, digest, conversion, operand,
   API, protection and grouping through both readers. Refresh pair digests.
   Swap two valid spans at equal totals. Check Java-only, mixed-order and
   filtered glossary output, including exclusion after a mixed run.
4. Run `go test -count=3 -run '^TestJavaDocument' ./scan/internal/... ./agent/cli`
   and the common gates. Compare pre-existing document and SQL previews,
   reports and work limits. At 1, 32 and 128 calls record charged nodes, time,
   allocations and request bytes. Preserve `parse.HoldsUse`.

Stay offline. Never run an application, contact a database or submit a decision.
Stop for a lost caller, changed earlier record, unsupported protection or reader
disagreement. Preserve the failed case. Revert producer, contract selection,
validation and documentation together. Require independent reviews and green CI.

- [ ] The operation and parsed argument belong to the verified HTTP invocation.
- [ ] Earlier records, both readers, cost, independent reviews and CI passed.

## Change log

Initial contract. Stored-document behavior stays with the shared document policy.
