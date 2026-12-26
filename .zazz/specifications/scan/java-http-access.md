# Java HTTP access declarations

## Goal

Keep a registered method visible when its controller or the method
itself carries a literal role declaration. In the [checked example](https://github.com/zazzcode/zazzles/issues/731),
adding one annotation lost the entire registration. Preserve the caller,
locate the declaration and make the missing enforcement evidence explicit.

Follow the [HTTP contract](java-http-context.md#acceptance-and-verification),
[registration rules](java-registration.md#decisions), [entry model](../../architecture/common-entry-dispatch.md#the-records),
[general rule](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[request rules](../../standards/decision-model-requests.md) and
[saved results](../../architecture/saved-results.md#the-two-readers).
This is an extension of entry evidence. It adds no analyzer, runtime
guard, question or decision. Keep the [shared access specification](645-shared-access-check.md#what-the-shared-access-check-is)
within its approved languages. The Java [record operation](java-authorization.md)
and [account response](java-account-enumeration.md) are pending in
[#729](https://github.com/zazzcode/zazzles/pull/729) and
[#730](https://github.com/zazzcode/zazzles/pull/730) respectively.

## Decisions

1. Read the controller, optional prefix, public method, verb, literal
   path and formal bindings with the existing structural rule. Test
   Spring-style, Micronaut-style and invented imports with the same
   companion declaration before interpreting any namespace. Recognize
   one separately resolved `RolesAllowed` annotation per scope. Keep
   the mapping and prefix nodes separate from that annotation. Neither
   the spelling of a web package nor the presence of a role supplies a
   mapping. Do not relax the checks on other annotations, parameters,
   overloads, route ambiguity or provider consistency.
2. Accept an explicit non-static import or a fully qualified name.
   Require the same resolved role type when both scopes have a marker.
   Accept one positional string or `value` with that string, including
   a one-dimensional array of one to eight distinct strings in either
   form. Each literal's contents must match `[A-Za-z0-9_.-]{1,64}`.
   Skip comment children, retain order and exact UTF-8 byte ranges.
   Reject escaped or computed values, empty or duplicate roles, trailing
   array commas, unresolved or shadowed types, wildcard imports used for
   resolution, duplicate markers and competing types. An unsupported
   controller excludes its methods. An unsupported method excludes only
   that method. Keep unrelated controllers and siblings. Do not skip
   unknown annotations. Never emit a partially proved entry.
   Stop at the ninth role or the first literal over 64 bytes. In either
   case keep the callable inventory and all unaffected registrations.
   Omit only the affected method or, for a controller declaration, its
   routes. Emit one report-level `work_limit` gap at the offending
   annotation, even if no handler survives or no use is traced. Apply
   the same fallback when a proof exceeds the excerpt or visit budget.
3. A resolved declaration in an invented package preserves the entry
   with an unknown rule. Only a proven [Jakarta declaration](https://jakarta.ee/specifications/annotations/3.0/apidocs/jakarta.annotation/jakarta/annotation/security/RolesAllowed.html)
   supplies method-over-controller precedence. Record both sites. For
   Jakarta locate the unresolved rule at the method marker when present,
   otherwise at the controller marker. For a different package report
   one unresolved rule per declared scope in controller then method
   order. Do not infer precedence there. Neither case proves runtime
   authentication, effective roles or reachability. Even a nearby
   `@EnableMethodSecurity(jsr250Enabled = true)` cannot connect that
   configuration to this invocation. Check [activation](https://docs.spring.io/spring-security/reference/servlet/authorization/method-security.html)
   and [the option's default](https://docs.spring.io/spring-security/reference/api/java/org/springframework/security/config/annotation/method/configuration/EnableMethodSecurity.html).
   Deployment, proxying, inherited rules, middleware ordering and
   executing the application are outside this contract.
4. Build one bounded proof per marked registration. In source order
   cite each required import once for the companion annotation,
   controller, prefix and method mapping. Then cite the controller
   header and method signature in declaration order, each followed by
   its own annotations in source order. Use `java_access_controller`
   and `java_access_method` for the two role sites, `java_http_mapping`
   for the exact location and distinct controller and prefix kinds.
   A controller that also supplies the prefix needs one site. Start
   each header at the declaration's first modifier or annotation and
   end before the opening brace, trimming trailing whitespace. Require
   every complete proof excerpt to fit 256 bytes. Reuse the syntax walk,
   source masks and per-file limits. Charge each extra annotation visit
   once, index the controller once and keep only bounded data per
   method. Keep route listing and analysis in agreement. Omit an
   oversized proof with the fallback in decision 2.
   Preserve earlier completed registrations and `parse.HoldsUse`.
5. Set [`EntryPoint.Access`](../../../scan/internal/analysis/entries.go)
   only for a marked HTTP invocation. In the existing
   [`EntryAccess`](../../../scan/internal/analysis/authorization.go)
   set `Authentication` to `unresolved`, omit `Roles`, leave `RejectsAll`
   false, set `Sources` to the proof and add `access_rule_unresolved`
   gaps at the sites in decision 3. Keep role names in source only.
   Mirror the proof in `EntryRegistration.DerivedFrom`. Keep the
   mapping as origin. Preserve identity, offsets, registration fields,
   dispatch, bindings and input order for that source. A handoff to
   middleware alone creates no invocation. Unmarked HTTP entries retain
   absent access and their original bytes. Browser, function, GraphQL
   and gRPC behavior is unchanged.
6. Validate this closed shape at catalog construction and when reading
   both native and Agent reports. Match the complete proof, origin,
   source file and digest, class start in the instance ID, method start
   and containment in the resolved callable, controller and method
   annotation positions, import bindings, literal prefix, verb and path.
   Enforce the selected gap count, order, spans and detail. Require
   copies on each use to agree with its catalog entry. Reject a missing
   copy, extra site, foreign owner, invented role, authentication change
   or unreachable assertion. Enforce the same rule for entries without
   uses. Check consistency of saved facts. Both copies rewritten in
   concert cannot generally be authenticated without the source.
7. Select the original analyses. For authorization and enumeration
   keep the `entry_access` role and `access_rule_unresolved` blocker
   at the mapping, independently of declaration gaps. Require the same
   unresolved outcome and installed Review route as for the unmarked
   caller. No evidence transfers between two callers of one helper.
   In affected previews send only unresolved authentication and
   references to masked declaration evidence through the existing
   evidence table. Do not serialize raw comments, paths from the local
   machine, duplicate source bodies or asserted permissions. Make this
   projection depend on the evidence shape. No language branch in a
   policy. Preserve earlier wires and all question and answer sets.

## Implementation and review

Deliver one implementation PR on the integrated Java HTTP and account
work. Estimate 22–36 files. Use the following ownership boundaries.
The lead serializes edits to shared files. Record changes here before
review.

| Action | Repository files | Owner and purpose |
|---|---|---|
| Add | `scan/internal/langjava/http_access.go` and `http_access_test.go` | Dedicated Java implementer owns the marker, proof and source tests. |
| Edit | `scan/internal/langjava/http.go`, `source.go`, `account.go`, `account_enumeration.go`, `authorization.go`, `mass_assignment.go` and `configuration.go` | Lead keeps mappings and access separate and attaches entry and registration evidence. |
| Add or edit | `internal/scanreceipt/java_http_access.go` and `java_http.go`, `scan/internal/analysis/entries.go`, `authorization.go`, `entry_validation.go`, `saved_java_objects.go` and `saved_java_account.go` | Lead checks the source associations and native facts. |
| Edit | `agent/internal/codescan/wire_scan.go`, `wire_evidence.go`, `wire_indices.go` and `wire_java_account.go` | Lead verifies the same records in the second reader. |
| Edit | `scan/internal/judge/authorization.go`, `account.go` and `bundle.go` | Lead projects unresolved evidence once. |
| Add | `java_http_access_test.go` in `scan/internal/pipeline`, `analysispacks` and `judge`, plus `agent/cli/scan_java_http_access_test.go` | Independent tests cover selection, requests and both readers. |
| Edit | `docs/scan/running-scans.md`, `.zazz/architecture/common-entry-dispatch.md`, this spec, its index and the [Go notes](../../learnings/scan-adding-new-language/README.md) | Lead records scope and measurements. |

## Acceptance and rollback

Use inert strings and local answers. Start with the failing paired
example. Run `go test -count=3 -run '^TestJavaHTTPAccess' ./scan/internal/... ./agent/cli`
at the root and the [common checks](../../project/scan-language-foundation.md#entry-and-analyzer-checks).
No application runs or live assessment.

1. `TestJavaHTTPAccessSource` checks three web providers, absence,
   controller only, method only, both orders around the mapping,
   both scopes, prefixed and plain paths, import and qualification,
   another namespace, comments and multibyte offsets. Test the
   exclusions in decisions 1–2, the last admitted and first rejected
   role count, literal, excerpt and visit budget. With method security
   visibly enabled, disabled, absent and in a sibling configuration,
   expect the same unresolved evidence for an admitted handler.
2. `TestJavaHTTPAccessEntries` exercises route listing and full
   analysis, same-named methods, a shared helper with two callers,
   an earlier operation and a registration without a traced call.
   Compare whole, file, route, entry, family and browser filters with
   one, two and default workers in a mixed project. Check identities,
   counts and shared cards. Confirm unmarked and earlier protocol
   outputs byte for byte. With short headers and no traced use, try
   a ninth role and a 65-byte role at each scope. Check the located
   report gap, retained callable, missing affected route and surviving
   sibling route on an unaffected method or another controller. Repeat
   without a sibling. Check the same result on budget exhaustion.
3. `TestJavaHTTPAccessSelection` and `TestJavaHTTPAccessRequest`
   compare marked and unmarked authorization and enumeration inputs.
   Drop the mapping role and reject the request. With the full proof,
   check masking, evidence references, exact questions and the located
   blockers for every answer combination and the unjudged case.
4. `TestJavaHTTPAccessReceipts` changes each assertion in decisions
   5–7 separately, including omissions, substitutions between siblings
   and a registration with no use. Refresh paired digests. Require
   agreement on acceptance and rejection across both readers, paired
   and standalone. Verify export and installed routing, the visible
   reason for Review and zero repairs for either unresolved claim.
5. Record charged visits, preview bytes, time and allocations for 1,
   32 and 128 handlers. Stop on unbounded growth, a lost earlier call,
   leaked authority, reader disagreement or an altered control.
   Roll back marker recognition, evidence, projections and docs together.

- [ ] The checked route survives with precise unresolved evidence.
- [ ] Earlier behavior, reader checks, cost, review and CI verified.

## Implementation and review change log

Initial declaration and registration contract.

Pass 1 made count, literal and proof limits visible without a traced use.
