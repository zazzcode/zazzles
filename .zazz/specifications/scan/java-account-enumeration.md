# Java account enumeration

## Goal

Show how a request-selected account lookup controls the response.
Keep the actual responses and the unresolved access rule together.
A difference alone cannot show that an unauthenticated caller sees it.

Apply the [shared account rules](java-password-hash.md#reading-and-delivery-rules).
The [record authorization contract](java-authorization.md) is pending
in [#729](https://github.com/zazzcode/zazzles/pull/729). Its principle of
preserving an unresolved rule applies here. Its operation and questions
do not. Keep the [shared access work](645-shared-access-check.md#what-the-shared-access-check-is)
within its existing language scope.

## Decisions

1. Prove a one-argument predicate feeding a result branch with terminal
   literal returns. Use three receiver types and different names before
   assigning semantics. Cite the request argument, predicate, condition
   and both returns. Preserve `java_account_lookup_unresolved` at the
   call on a plausible unverified lookup. A search name alone cannot
   establish an account. Compare the [JS/TS](../../../scan/internal/langjs/enumeration.go)
   and [PHP](../../../scan/internal/langphp/account_enumeration.go) readers.
   Keep their branch polarity and response distinction. No Express
   authentication default, PHP role or Python binding applies.
2. Require the resolved Spring Security [UserDetailsManager](https://docs.spring.io/spring-security/reference/7.0/api/java/org/springframework/security/provisioning/UserDetailsManager.html)
   method `userExists` with one String actual from the handler's only
   input. The Boolean result describes the existence of a login name.
   Require Spring MVC [RestController](https://docs.spring.io/spring-framework/docs/current/javadoc-api/org/springframework/web/bind/annotation/RestController.html)
   and [PostMapping](https://docs.spring.io/spring-framework/docs/current/javadoc-api/org/springframework/web/bind/annotation/PostMapping.html)
   with the corresponding Spring input annotation. These give String
   returns response-body semantics under the MVC adapter. An unverified
   controller could resolve the same String as a view name.
3. Accept a direct condition or one boolean local initialized by that
   call. Allow `final` and a single negation at the condition. Require
   an `if` returning an unescaped String literal and either an `else`
   return or the immediate following return. Permit a single block
   around a return. No other statements. Preserve both equal and
   different bodies. Reject fixed and unrelated keys, login comparisons,
   additional conditions, nested branches, extra writes, dynamic
   responses and exception paths. Leave `response_unresolved` on the
   branch when a verified lookup lacks this response proof.
4. Emit `account_enumeration_candidate` at the predicate. Set
   `EnumerationFacts.Lookup` to the resolved interface name, method
   `userExists`, the external criterion in `CriteriaFields`, the exact
   call in `Evidence` and condition in `Branch`. Supply one `body`
   response per side. Keep literal contents without quotes and cite
   the literal span. Negation exchanges the found and absent outcomes
   without changing source order in context. Record no stored field,
   password or role. Use an empty `SecurityFields` array. Preserve the
   actual argument, optional declaration and condition as ordered
   transfers of the one input.
5. Use `language.account.java.enumeration` and `account_enumeration`
   as the claim. No API model. The [protocol](../../../scan/internal/analysispacks/account.go)
   takes `response_difference` then `existence_disclosure`. Require
   `input_source` at the formal, `account_lookup` at the predicate,
   `result_branch` at the condition and two responses in found then
   absent order, and `entry_access` at the HTTP mapping.
6. The source shows no effective login rule. Leave `EntryPoint.Access`
   absent on an unmarked entry. A [declared role](java-http-access.md#decisions)
   keeps the rule unresolved. Record `access_rule_unresolved` at the mapping in the gaps,
   coverage and blockers. Require `needs_evidence` with the same located
   blocker in the assessment and Review finding regardless of the
   answers. Never infer public access from a public Java method. A
   permitted caller and an actual response are both unproven. The
   [Java entry access follow-up](https://github.com/zazzcode/zazzles/issues/731)
   tracks the declaration and the remaining enforcement question.
   Project each `BranchResponse.Span` in the Agent. The partial
   `savedResponse` projection currently reads an evidence field. Keep
   the existing wire key and verify earlier response records.

## Delivery

Follow the [account file map](java-password-hash.md#implementation-files)
and [delivery rules](java-password-hash.md#reading-and-delivery-rules).
Use the following substitutions for this implementation PR. Keep the
other Java account adapters and their guidance unchanged.

| Change | Files | Purpose |
|---|---|---|
| Add | `scan/internal/langjava/account_enumeration.go` and `account_enumeration_test.go` | Prove lookup identity, branch polarity and response ownership. |
| Add | `scan/internal/guidelines/account_enumeration_java.md` and `internal/scanreceipt/java_account_enumeration.go` | Supply guidance and the shared operation check. |
| Add | `java_account_enumeration_test.go` in `scan/internal/analysispacks`, `judge`, `pipeline` and `report`, plus `agent/cli/scan_java_account_enumeration_test.go` | Check callers, decisions and both consumers. |
| Edit | `docs/scan/detection-capabilities/account-enumeration.md` and the shared pages in the file map | Describe only the supported kind. |

## Acceptance and rollback

Use `JavaAccountEnumeration` with the [common checks](java-password-hash.md#checks-for-each-account-kind).

1. `TestJavaAccountEnumerationSource` verifies both polarities, both
   return forms, comments, equal bodies and the direct and transferred
   forms. Exclude a view, unrelated model and credential comparison.
2. `TestJavaAccountEnumerationSelection` and `TestJavaAccountEnumerationRequest`
   verify the roles and the two questions. Even answers supporting a
   difference or protection retain the unresolved access blocker.
3. `TestJavaAccountEnumerationEntries` and `TestJavaAccountEnumerationGlossary`
   check callers, filters and coverage. `TestJavaAccountEnumerationReceipts`
   exchanges branch sides and literal locations, injects access, removes
   each blocker copy, adds a contract and forges both decisive outcomes.
   Require rejection in both readers. Check the access reason through
   export and installed Review routing with zero repairs.
4. Record cost and comparison results. Roll back this kind if a branch
   loses its polarity or a missing rule becomes an access decision.

- [ ] Both responses remain attached to the exact lookup and caller.
- [ ] Both readers, exports, routing, review and CI passed.

## Implementation and review change log

Initial lookup and literal response contract.

Pass 1 linked the checked entry access examples and follow-up.

Clarified the independent entry declaration and retained the mapping blocker.
