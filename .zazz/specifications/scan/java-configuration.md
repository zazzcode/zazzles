# Java session cookie settings

## Goal and boundaries

Record an explicitly disabled flag on a cookie that the handler fills with
the current session identifier and adds to its response. Show the assignment,
value origin and exact response together. A cookie name cannot establish
a session identifier. A source setting cannot establish deployment.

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

1. Start with a general object flow. On a supported mapped Java method,
   identify one request formal and one response formal by their resolved
   types and their distinct uses. Follow a fresh local object from its
   constructor, through one or two boolean settings, to the response
   operation that consumes the same local. Its value must come from the
   session obtained from that request. The registration namespace is
   independent from the request, response and cookie types.
   Test this structure first with Jakarta Servlet, a different package
   and an invented provider. Require the same declaration, setting site
   and response operation on all three. For an unverified provider retain
   a located `java_cookie_semantics_unresolved` gap at each apparent false
   setting and `java_cookie_delivery_unresolved` at the response operation.
   Record no proven configuration, verified request binding or claim of
   protection from those names. Existing HTTP analyzers must not inherit
   an unverified response. A setter on its own establishes no delivery.
2. The verified semantics come from `jakarta.servlet.http`. Require
   unambiguous explicit imports or fully qualified types. The
   [request](https://jakarta.ee/specifications/servlet/6.1/apidocs/jakarta.servlet/jakarta/servlet/http/HttpServletRequest.html)
   obtains a session with `getSession()`. Its
   [identifier](https://jakarta.ee/specifications/servlet/6.1/apidocs/jakarta.servlet/jakarta/servlet/http/HttpSession.html)
   is the result of the immediately chained `getId()`. The
   [cookie](https://jakarta.ee/specifications/servlet/6.1/apidocs/jakarta.servlet/jakarta/servlet/http/Cookie.html)
   holds that value. Its flags describe this cookie. The
   [response](https://jakarta.ee/specifications/servlet/6.1/apidocs/jakarta.servlet/jakarta/servlet/http/HttpServletResponse.html)
   receives it through `addCookie`. No generated deployment or application
   evidence is implied. Compare the existing [JS/TS options](../../../scan/internal/langjs/configuration.go)
   and [PHP settings](../../../scan/internal/langphp/configuration.go).
   They share the two check meanings. Their middleware and deployment
   witnesses do not establish a Java response. Python has no configuration
   binding in the family catalog. Keep it as an unaffected control.
3. Require an existing supported literal GET or POST mapping and a public,
   concrete, unambiguous instance method returning void. Restrict this
   shape to two distinct unannotated formals, `HttpServletRequest` followed
   by `HttpServletResponse`. Both are framework objects. Do not turn either
   into a scalar request field. Keep existing response-only signatures and
   query, header and multipart bindings unchanged. Record a resolved Java
   HTTP entry for the verified pair even without a setting. If only the
   structural shape is present, keep the discovery gaps from decision 1
   without promoting the pair to verified dispatch.
4. Accept exactly this straight-line body shape, allowing local renaming,
   comments, optional `final` and either order of two distinct flags.
   The first statement declares one `Cookie` local initialized with
   `new Cookie("name", req.getSession().getId())`. Require a nonempty,
   unescaped ASCII token made of letters, digits, hyphens or underscores
   for the name. Each subsequent setting is `cookie.setHttpOnly(false)` or
   `cookie.setSecure(false)`, with either boolean literal permitted.
   The last statement is `res.addCookie(cookie)`. No intervening code,
   aliases, other owners, helpers, field storage, conditionals or escapes.
   Refuse overloads, inherited resolution, shadows, wildcard imports and
   dynamic names. Duplicate flags, nonliteral values, conflicting writes
   or uncertain delivery leave a located `java_cookie_setting_unresolved`
   gap for an apparent setting, never a guessed final value. A fixed value
   unrelated to the session and an ordinary response cookie are controls.
5. Emit one `configuration_candidate` per explicit false. A true flag or
   omitted flag creates no candidate. Use `session_cookie_script_readable`
   for `setHttpOnly` and `session_cookie_insecure_transport` for `setSecure`.
   Preserve `ConfigurationFacts` with the setting citation, `Value` equal
   to `false`, raw scope `session cookie`, no mitigations and
   `Joined` set to an empty array (`[]`). No external application fact
   joins this setting. Do not add an evidence kind to the v7 protocol. Use `SettingScope.Kind` equal to `SettingEntry`
   and exactly the owning entry ID. A source file, application name, sibling
   or shared prefix cannot widen this reach. Preserve the owning invocation.
   No request-field dependency, configured-secret flow, transport finding
   or global session setting is inferred. Do not add deployment file reads.
6. Require the exact setting as `Sink` with kind `setting` and the owner
   mapping, known method, both formal declarations, cookie declaration,
   constructor, literal name, session ID expression, each setter and
   boolean, final response call and argument, and each required import.
   Keep the setting in `ConfigurationFacts.Setting` and the citations
   above in the use's `Context` in source order. Cite the mapping and
   emission again in their existing completeness roles. Preserve exact
   spans, text and digest. Use the existing Java source
   and expansion limits and charge before inspecting the body. Bound each
   citation to 256 bytes. Retain a located limit gap where the proof would
   truncate. Keep `Completeness.ClaimKind` equal to `configuration` with
   `setting` and `scope` roles, plus registration and dispatch. Supply the
   actual response emission as scope. Keep `SettingScope` out of the
   decision payload. The raw scope stays in `ConfigurationFacts`. Neither `config_installed` nor `deployed_file` can
   be manufactured from the mapping. Record `deploy_mapping_unresolved`
   as a blocking gap. The current [policy](../../../scan/internal/judge/configuration.go)
   must keep the result in Review even when an answer assumes deployment.
7. Extend only the configuration family. Require the Java source anchor
   and the matched HTTP declaration, setting, response and caller. Select
   one `language.configuration.java` guideline with the existing
   `configuration-components-v7` questions `setting_effect`, `weakness`
   and `mitigation`. Preserve the directory listing protocol. Explain the
   difference between emitting a session identifier and knowing how a
   server uses that cookie later. In both saved forms compare the check,
   flag, value, object, delivery, source, scope membership, evidence roles,
   blocker and result. Reject cross-entry substitutions even at equal totals.

## Delivery and ownership

One implementation PR. The implementer owns the first row, separate agents
supply the tests and the lead integrates all shared changes. Coordinate
`http.go` with [field validation](java-validation.md). Either can land
first after its own prerequisites. Verify existing forms in both orders.

| Change | Files | Purpose |
|---|---|---|
| Add | `scan/internal/langjava/configuration.go` and `configuration_test.go` | Detect the object flow and prove the two flags. |
| Edit | `scan/internal/langjava/http.go`, `source.go` and `invocation.go` | Bind the paired formals without changing request field roles. |
| Add or edit | `scan/internal/analysispacks/families.go`, `configuration.go`, `descriptors.go`, `select.go`, `xss_selection.go`, `scan/internal/guidelines/families.go` and new `configuration_java.md` | Resolve the Java anchor and use one guideline. |
| Add or edit | New `internal/scanreceipt/java_configuration.go`, `scan/internal/analysis/saved_evidence.go`, `agent/internal/codescan/wire_descriptor.go`, `wire_indices.go` and `wire_report.go` | Retain the setting value and compare delivery evidence in both readers. |
| Add | `java_configuration_test.go` in `scan/internal/analysispacks`, `scan/internal/judge` and `scan/internal/pipeline`, plus `agent/cli/scan_java_configuration_test.go` | Verify selection, scope, questions, policy and both consumers. |
| Edit | `docs/scan/running-scans.md`, `detection-capabilities.md`, `detection-capabilities/insecure-configuration.md`, `analysis/configuration.md` and `.zazz/architecture/analysis-packs.md` | State the exact setting and limits. |
| Edit | This contract, `.zazz/specifications/spec-index.md` and `.zazz/learnings/scan-adding-new-language/README.md` | Record costs, unresolved scope and lessons for Go. |

## Acceptance and rollback

1. Fail `TestJavaConfigurationSource` first on three namespaces. Test each
   flag alone, both orders, one true and one false, both true, no flag,
   comments, UTF-8 and all exclusions in decisions 1–4. Check exact spans
   and the expansion threshold. Preserve earlier HTTP inputs and calls.
2. `TestJavaConfigurationSelection` and `TestJavaConfigurationRequest`
   check both settings, the three ordered questions, actual preview bytes,
   one Java guideline and the mandatory Review outcome. Reject an invented
   deployment, mitigation, wrong response, alternate protocol and non-HTTP
   Java entry. Inspect the setting, ordered context and literal empty
   `configuration.joined` array. Compare JS/TS and PHP configuration
   previews and a Python HTTP control byte for byte.
3. `TestJavaConfigurationEntries` compares whole scan, file, route,
   entry, browser and family filters at one, two and default workers. Use
   identical declarations in sibling and nested directories. Require exact
   entry reach and no inferred application membership. Keep another Java
   family active beside the setting. `TestJavaConfigurationReceipts` accepts
   standalone and paired reports. Mutate each setting, policy, location,
   name, source pin, caller, response, scope, coverage, gap and outcome.
   Also omit `joined`, replace it with null and inject a joined fact.
   Refresh pair digests and require both consumers to reject each change.
4. Run `go test -count=3 -run '^TestJavaConfiguration' ./scan/internal/... ./agent/cli`
   and the [common checks](../../project/scan-language-foundation.md#entry-and-analyzer-checks).
   Measure time, allocations, charged work and preview bytes at 1, 32 and
   128 handlers. Use inert fixtures and compatible saved evidence only.

Stop if a scope can widen, a missing flag becomes a finding, the two readers
disagree or a fixture implies deployment. Roll back discovery, paired input
admission, selection and saved checks together. Preserve unrelated HTTP work.

- [ ] Both settings retain their exact cookie and response through filtering.
- [ ] Both readers, compatibility, cost checks, independent review and CI passed.

## Implementation and review change log

Initial contract for an explicitly configured session identifier cookie.

Pass 1 defined the empty join, its separate citations and the Python control.
