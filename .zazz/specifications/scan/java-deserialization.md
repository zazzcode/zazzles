# Java object deserialization

## Outcome and dependencies

Record an HTTP string reaching an object deserializer. Preserve uncertainty about the
permitted types and configuration. Depend on [the Java field and invocation rules](java-code.md#decisions)
and the integrated [template selection](java-template.md) for the shared component inventory.
No Java coverage follows from this document alone.

Read [unsafe deserialization](../../../docs/scan/analysis/deserialization.md#outcomes-and-limits),
[general detection](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[the analyzer checklist](../../standards/analyzers.md#bind-another-language),
[the shared facts](../../../scan/internal/analysis/deserialization.go),
[the two readers](../../architecture/saved-results.md#the-two-readers) and
[the common gates](../../project/scan-language-foundation.md#entry-and-analyzer-checks).

## Decisions

JS/TS distinguishes js-yaml schemas and exact versions. Python distinguishes PyYAML
loaders. PHP can cite an explicit class list on `unserialize`. Each separates the input
path from what the operation permits. Java's string overload has no loader argument
or inline class list. An XML string alone cannot stand in for type permissions configured
elsewhere on the receiver.

1. First trace the string representation into a decoder independently of its receiver name.
   Compare a typed object decoder, a plain-data parser and a made-up library. Exercise the
   same single-argument association on three receiver types, including an unrelated method
   also called `fromXML`. Retain a located gap when an apparent object conversion cannot
   be resolved. A parsed document or an XML spelling cannot establish object reconstruction.
2. The [XStream 1.4.21 API](https://x-stream.github.io/javadoc/com/thoughtworks/xstream/XStream.html)
   gives the input to `com.thoughtworks.xstream.XStream.fromXML(String)` the role of a
   serialized object. Require a resolved final field and one bound string. The reference
   documents the overload. It supplies no evidence of the installed version, converters,
   permissions, allowed classes, integrity checks or runtime result. Exclude files, streams,
   URLs, readers, extra arguments, fixed strings and ordinary data parsing.
3. Record `deserialization_candidate` with the verified operation, its own API contract
   and exactly one `data` path. Bind the source and destination to this invocation.
   Use the existing `unresolved` capability with `version_unknown` when no version evidence
   is available. Describe the unverified type policy in a separate visible gap. Do not invent
   a version or a control. This first binding stays in Review. Require a separate contract
   and tests for verified configuration before deciding it. An earlier operation on this
   field retains its own uncertainty even when the version is already unresolved.

## Scope and ownership

One implementation PR, estimated at 20–29 files. The reader implementer owns the first
row. The lead owns selection, integration, review and the remaining scope.

| Action | Repository files | Responsibility |
|---|---|---|
| Add | `scan/internal/langjava/deserialization.go`, `scan/internal/langjava/deserialization_test.go` | Prove the decoder signature, data position and uncertainty. |
| Edit | `scan/internal/langjava/invocation.go`, `scan/internal/langjava/fields.go` | Reuse earlier receiver, prior-call and helper evidence. |
| Edit | `scan/internal/analysispacks/deserialization.go`, `scan/internal/analysispacks/code_redirect.go`, `scan/internal/analysispacks/select.go`, `scan/internal/analysispacks/families.go`, `scan/internal/analysispacks/families_test.go` | Select the Java HTTP operation and preserve other component identities. |
| Add | `scan/internal/analysispacks/java_deserialization_test.go`, `scan/internal/judge/java_deserialization_request_test.go`, `scan/internal/pipeline/java_deserialization_test.go`, `agent/cli/scan_java_deserialization_test.go` | Exercise the closed questions, configuration gap, mixed UI and both readers. |
| Add or edit | `internal/scanreceipt/java_deserialization.go`, `scan/internal/analysis/saved_evidence.go`, `agent/internal/codescan/wire_indices.go`, `agent/internal/codescan/wire_protection.go` | Check the operation, data path and unresolved configuration on intake. |
| Edit | `scan/internal/report/findings.go`, `scan/internal/report/finding_types.go` | Describe unresolved Java capability in the saved glossary only when selected. |
| Edit | `docs/scan/analysis/deserialization.md`, `docs/scan/detection-capabilities/unsafe-deserialization.md`, `docs/scan/detection-capabilities.md`, `docs/scan/running-scans.md`, `.zazz/architecture/analysis-packs.md` | Publish the Review limit and regenerate the two tables. |
| Update | `.zazz/specifications/scan/java-deserialization.md`, `.zazz/specifications/spec-index.md` | Record results and scope after the contract lands. |

## Acceptance and implementation

1. Begin with failing `TestJavaDeserializationData`. Use inert strings in direct and one-helper
   calls. Check field declaration, import, receiver, exact operand, argument list, transfer,
   UTF-8 spans, digest and invocation owner. Swap two query and header inputs at equal totals.
   Repeat with reversed callers, a literal, a conflicting type, a shadow, a plain-data sibling
   and the excluded overloads. Never run a decoder or create a serialized object.
2. `TestJavaDeserializationSelection` must reject a foreign API or a wrong entry in either
   direction. `TestJavaDeserializationRequest` must show the real four questions and their
   choices, verified binding, invocation, input, control flow, `deserialization_operand`
   and gaps. Supply answers that would otherwise support a finding or protection.
   Both must stay in Review. Preserve earlier request bytes and existing PHP repair text.
3. In `TestJavaDeserializationEntries`, exercise file, full, route and browser selections with
   JS and TS under one, two and default workers. In `TestJavaDeserializationReceipts`,
   accept the original bundle and standalone report through both readers. Reject separate
   changes to owner, digest, API, operation, data reference, capability and configuration gap.
   Include an artifact with refreshed digests with an unsupported protection conclusion.
   Inspect the saved glossary in Java-only and mixed reports. The Java decoder's capability
   must remain unresolved. Do not imply it permits object injection or code execution.
   Keep claims about other operations tied to their evidence. When selection excludes
   the Java decoder, compare the prior glossary byte for byte, including after a mixed run.
4. Run `go test -count=3 -run '^TestJavaDeserialization' ./scan/internal/... ./agent/cli`
   and the common gates. Measure steps, allocations, time and request bytes at 1, 32 and 128
   repeated calls. Preserve earlier statements before and after exhausted work. Compare
   older bundles, reports and previews without changing protected baselines.

Preserve `parse.HoldsUse`. Keep all evidence offline. Stop for a lost association, a false
configuration claim, a changed older record or a reader mismatch. Record failed attempts.
Roll back writer, selection and reader checks together. Require fresh independent reviews
and green CI. The owner merges.

- [ ] Data operand, caller and unknown configuration remain distinguishable.
- [ ] Both readers, older languages, work limits, independent reviews and CI passed.

## Change log

Initial contract. The first binding has no open design question about configuration.
