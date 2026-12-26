# Java password storage

## Goal

Recognize a request value that supplies a single digest to the password
slot of a verified account update. Keep a checksum without a password
use out of this family. This contract also owns the common reading,
delivery and verification rules for [account enumeration](java-account-enumeration.md)
and [recovery delivery](java-recovery-delivery.md).

## Reading and delivery rules

Follow the [Java rollout](../../project/scan-language-foundation.md#java-analyzer-rollout),
[HTTP contract](java-http-context.md), [general rule](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[language checklist](../../standards/analyzers.md#bind-another-language),
[decision requests](../../standards/decision-model-requests.md) and
[saved results](../../architecture/saved-results.md#the-two-readers).
The [field write](java-mass-assignment.md) and [record operation](java-authorization.md)
contracts are pending in [#729](https://github.com/zazzcode/zazzles/pull/729).
Reuse the deferred visit and the single per-class field index. No account
claim requires the other families to produce a record.

1. First prove the visit with a local declaration or a branch before
   producing a candidate. The [ordinary call walk](../../../scan/internal/langjava/invocation.go)
   cannot see every operation in those bodies. Queue the new visits
   after earlier operations. Test the general flow with three renamed
   providers, including one invented namespace, before verifying a
   library contract. Retain a located gap on a plausible unverified
   shape. A fixed or unrelated operation supplies no account evidence.
2. Stay in one public, concrete, unambiguous HTTP handler. Require a
   literal POST mapping. Resolve named query and header String inputs
   from the invocation. Preserve the external key and formal separately,
   including when spelled alike. Annotations, imports and fully qualified
   names must agree. Require each service receiver to be a single
   non-static private final field of the declared interface. Accept the
   field name or its `this` qualification. Reject competing fields,
   shadowing, overloads, inheritance, generics, ambiguous declarations,
   wildcard imports, Unicode escapes, aliases and reassignments. No
   helper, application search or inference from the name of a field.
3. Charge each handler walk and any extra declaration visits to the
   existing per-file expansion budget. Bound the work per controller
   by indexing its fields once. Preserve earlier operations,
   registrations and `parse.HoldsUse`. Keep the source, argument and
   depth limits and the 256-byte limit on every required excerpt. Stop
   incomplete proofs at a located `work_limit` gap. Never admit partial
   evidence. Record exact positions and digests for the signature, body,
   controller, prefix if present, mapping, inputs, fields, required
   imports, operations and individual arguments. Keep citations in
   source order in `Context`, operands in semantic order in dependencies,
   and their exact roles in completeness. Finalization adds the existing
   registration, dispatch and invocation roles.
4. Use the [account family](../../../scan/internal/analysispacks/account.go),
   `account-components-v2`, the [three separate facts](../../../scan/internal/analysis/account.go)
   and [policy dispatch](../../../scan/internal/judge/account.go).
   Each implementation enables only its own Java kind. In particular,
   the family also permits PHP settings with no HTTP caller. Check a
   resolved Java HTTP invocation explicitly. Reject browser, function,
   GraphQL, gRPC and missing callers, a different contract or a contract
   from another language, before request assembly. Verify the converse
   for Java contracts on foreign sources. Preserve other kinds, component
   digests, questions and request bytes. Use a separate language
   component per Java kind so later additions leave earlier bytes intact.
5. Match the source and outcome again in both readers, sharing the
   operation proof through `internal/scanreceipt`. Compare full citations,
   offsets, ownership, field roles, order, dependencies, operation
   contract when present, mandatory lists, gaps and the complete set
   of permitted answers on completed assessments. Keep the existing
   rule for unknown report keys. No schema or baseline change. Keep
   language lists specific to the kinds already enabled, including the
   generated tables. Display only the selected Java operation. Preserve
   earlier coverage and advice in mixed projects.
6. Deliver one implementation PR per contract. A dedicated implementer
   owns each producer and its source tests. The lead serializes shared
   changes and runs the checks below on each tip. The first PR supplies
   the bounded visit and common selection checks. A later PR can reuse
   them without relying on an earlier finding or decision.

## Password decision

1. First follow two distinct formals through a lookup and a conversion
   into separate arguments of one update. Cover three service types,
   three converter names and direct and single-local forms. A generic
   conversion cannot establish password storage. Keep a located
   `java_password_update_unresolved` on an apparent but uncertain
   update. Exclude a conversion without a write, request-only output,
   logging, account creation and configuration files.
2. Require a void handler with exactly two named inputs. A single
   [user lookup](https://docs.spring.io/spring-security/site/docs/current/api/org/springframework/security/core/userdetails/UserDetailsService.html)
   on `UserDetailsService` takes the first semantic input. The other
   input goes directly to the String overload of Apache Commons Codec
   [DigestUtils.sha256Hex](https://commons.apache.org/proper/commons-codec/apidocs/org/apache/commons/codec/digest/DigestUtils.html#sha256Hex(java.lang.String)).
   This identifies the digest operation. The
   [UserDetailsPasswordService](https://docs.spring.io/spring-security/reference/7.0/api/java/org/springframework/security/core/userdetails/UserDetailsPasswordService.html)
   contract places the selected account first and the new encoded
   password second in `updatePassword`. That independent use supplies
   the credential basis. A call requests an update. It cannot establish
   that a repository accepted the value.
3. The entire body consists of the update, optionally preceded by a
   single String local initialized with the same conversion. Permit
   `final`. Require the exact lookup as argument one and the exact
   conversion or unchanged local as argument two. Both formal orders
   are valid. Reject another overload, receiver or subject, wrappers,
   prefixes, additional data, a reused or modified local, a second
   conversion, extra statements or an unverified algorithm. No digest,
   password operation or sample code runs in these tests.
4. Emit `password_hash_candidate` at the conversion. Use
   `PasswordHashFacts` with `Algorithm` equal to `sha256`, `Basis` equal
   to `credential_field` and `Salted` and `Iterated` equal to `no` for
   this exact single conversion of one unmodified input. Cite the
   resolved update field, the update call and its second argument as
   ordered `BasisEvidence`. No physical storage member or hasher class
   is known. Keep `HasherClass` empty and `SecurityFields` an empty array.
   Record the password dependency first, including its actual argument,
   optional declaration and consumed value. Record the lookup input
   separately. Do not infer a sensitive role from either name.
5. Bind `java-account-digest-v1` to `org.apache.commons.codec.digest.DigestUtils`.
   Use `language.account.java.password` and `ClaimKind` equal to
   `password_hash`. Cite the conversion and input as `digest_operation`,
   the basis as `password_basis` and receiver declarations, imports and
   actual receivers as `sink_binding`. Require the two questions in
   order, `password_input` and `hash_strength`. Preserve the current
   Review outcome on contradictory or unknown answers. Only `password`
   with `fast_digest` supports a confirmed finding. Protected is invalid.
6. Compare the [JS/TS operation](../../../scan/internal/langjs/account.go)
   and [PHP basis](../../../scan/internal/langphp/password_hash.go).
   The selected update supplies an independent basis like the existing
   credential write. Neither the PHP configuration anchor nor a fallback
   to another entry identifies a Java caller. Python has no binding.

## Implementation files

| Change | Files | Purpose |
|---|---|---|
| Add | `scan/internal/langjava/password_hash.go` and `password_hash_test.go` | Prove the operation and exclusions before activation. |
| Add or edit | `scan/internal/langjava/source.go`, `fields.go` and `account.go` | Supply the deferred visit and indexed receiver check. |
| Edit or add | `scan/internal/analysispacks/account.go`, `descriptors.go`, `families.go`, `families_test.go`, `select.go`, `scan/internal/guidelines/families.go` and `password_hash_java.md` | Bind the kind, guidance, evidence and questions. |
| Edit as needed | `scan/internal/judge/account.go`, `bundle.go` and `client.go` | Keep the existing question and policy split. |
| Add or edit | `internal/scanreceipt/java_password_hash.go`, `scan/internal/analysis/saved_java_account.go`, `saved_evidence.go`, `saved.go`, `agent/internal/codescan/wire_evidence.go`, `wire_scan.go`, `wire_report.go` and `wire_java_account.go` | Validate the same account facts and result in both readers. |
| Add | `java_password_hash_test.go` in `scan/internal/analysispacks`, `judge`, `pipeline` and `report`, plus `agent/cli/scan_java_password_hash_test.go` | Exercise selection, previews, filters, reporting and mutations. |
| Edit | `scan/internal/report/account_findings.go`, `finding_types.go`, `docs_lists_test.go`, `docs/scan/detection-capabilities/weak-password-hashing.md`, `analysis/account-security.md`, `running-scans.md` and `detection-capabilities.md` | Explain the precise operation, regenerate lists and preserve earlier advice. |
| Edit | `.zazz/architecture/analysis-packs.md`, this contract, `.zazz/specifications/spec-index.md` and `.zazz/learnings/scan-adding-new-language/README.md` | Record costs, boundary changes and lessons before Go. |

The two consumers use this same file map with the substitutions in
their contracts. Reuse existing shared files. Record any additional
file and the reason before review.

## Checks for each account kind

Run the named tests of each delivered kind three times. From the repository root, set `stem`
to the test stem in that contract and run
`go test -count=3 -run "^Test${stem}" ./scan/internal/... ./agent/cli`.
Also run the [shared gates](../../project/scan-language-foundation.md#entry-and-analyzer-checks).
Use inert source strings, local fixture answers and compatible saved
evidence only. Do not execute applications or make live requests.

1. Begin with a failing source test. Verify byte ranges, UTF-8, comments,
   fixed inputs, both transports, renamed receivers and the exclusions.
   Check the work limit on both sides, 256 and 257 bytes, an earlier
   operation, reversed callers and same-named methods on different owners.
2. Select the real component set and inspect local preview bytes.
   Remove each required role. Substitute another operation, protocol,
   caller and contract. Confirm rejection before judgment. Compare
   earlier PHP and JS/TS requests and a Python HTTP control byte for byte.
   Check the two sibling account kinds independently. Change a key and
   an answer independently, including a plausible answer from a sibling.
3. Verify mixed projects, one, two and default workers and whole, file,
   route, entry, family and browser selection. Test the glossary and
   advice with Java first, last and filtered out. Compare counts and
   identities through both readers in standalone and paired reports.
   Change each fact, span, source digest, role, input, dependency, blocker,
   finding and coverage association separately. Refresh pair digests.
   Require both readers to reject contradictions. For each outcome
   verify the export and installed routing, the visible reason for
   Review, and that only confirmed problems enter repair.
4. Measure charged visits, time, allocations and preview bytes with
   1, 32 and 128 handlers. Stop on a lost caller, changed earlier request,
   wrong kind, unexpected outcome, uncontrolled growth or disagreement
   between readers. Roll back that producer, ownership, selection, docs
   and validation together. Keep shared helpers only when a verified
   consumer still requires them.

## Acceptance and rollback

Use the test stem `JavaPasswordHash` and the checks above.

1. `TestJavaPasswordHashSource` proves the generic transfer, strict
   conversion and independent password basis. Distinguish the same
   operation feeding another argument and a mere checksum.
2. `TestJavaPasswordHashSelection` and `TestJavaPasswordHashRequest`
   verify both input orders, call ownership, preview and outcomes.
   Reject sibling account kinds on a password record.
3. `TestJavaPasswordHashEntries` and `TestJavaPasswordHashGlossary`
   verify the filtered language lists and the individual caller.
   `TestJavaPasswordHashReceipts` changes the algorithm, salt,
   iteration, target, basis, protocol and each operand. Replace the
   password claim kind with enumeration and inject sibling enumeration
   facts separately. Both readers must reject each change.
   Reject a fabricated Protected result. Check Review and confirmed
   repair separately through export and installed routing.
4. Record the shared measurements and stop conditions. Roll back this
   kind if a checksum acquires a password basis or a caller changes.

- [ ] The conversion and password use have independent evidence.
- [ ] All gates, measurements, independent review and CI passed.

## Implementation and review change log

Initial password storage and shared account delivery contract.

Pass 1 specified separate claim and sibling fact mutations.
