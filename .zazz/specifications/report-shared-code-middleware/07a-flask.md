# 07a · Flask application and blueprint hooks

Shared code in Code Scan results · A and B · 2026-12-16. The project owner is the deliverable
owner. One tracked contract, one future draft from `report-flask-hooks` to `stage`, human merge
only. Lead with bounded contributors, local series log, no tracker.

## 0. Capability

### Why we need this

A reader looking at a Flask view can miss a request hook declared on its blueprint.
Moving the same hook to the application changes which routes share it. A route prefix
or a familiar function name cannot tell the reader which object registered it.

### What changes

Show the registration and definition for supported request hooks. For example,
`GET /catalog` and `GET /catalog/item` list `choose_locale` from their blueprint.
`GET /checkout` lists only the application hook `start_request`. The shared registration summary
links to its two recorded callers. The Agent sees the same lists and phases.

### Review model

This sibling targets `stage` after 06 has merged. Flask ownership can be tested without Django settings or PHP dependencies.
Use the assigned sibling worktree for the whole lane. See [branch ownership](README.md#pull-requests)
for estimates and propagation. Reconcile shared adapter and guide edits with landed siblings.
Run their journeys too. Revert this producer independently without removing reader support.

## 1. Required reading

Read this file through section 13. Use [delivery order](README.md#delivery-order),
[implementation gates](README.md#implementation-gates) for the linked orientation, standards
and repository checks, [performance](00-performance.md#7-test-strategy), [saved results](../../architecture/saved-results.md#the-two-readers)
and [research](research-scan-data.md#1-where-does-each-fact-go).
Check [the index](../../standards/index.yaml) again against section 3 before editing.
Prior contracts · [06-middleware](06-middleware.md#2-invariants-and-cross-branch-contract)
Read [adapter tenets](../../standards/analyzers.md#tenets). Read [guidance structure](../../standards/agent-skills.md#progressive-disclosure).
Read [step 07](07-other-frameworks.md), [occurrence fields and phases](design.md#24-middleware-registrations),
[reader rules](design.md#25-identity-validation-and-compatibility) and the [packet contract](design.md#agent-packet).
Read [Python entry support](../../../docs/scan/python-support.md#entries-and-request-values)
and the [Flask request hook API](https://flask.palletsprojects.com/en/stable/api/#flask.Blueprint.before_request).
Start at `pythonSet.routeEntries`, `receiver`, `mountPrefix` and `routeFromRegistration`
in `routes.go`. Check `pythonSet.analyze` in `flow.go` and `pythonSet.report` in `modules.go`.
Use section 3 for the source entry points and section 7 for existing examples.

## 2. Invariants and cross-branch contract

Preserve each entry, use, invocation and finding ID, raw status, judgment, evidence, fold,
strategy and exact model request. Preserve verification per item. No paid calls, new detection,
manifest keys or changes to comparison identity. Work IDs are stable on identical input bytes.
Reuse rule 3 and packet v2 with no schema or protocol change. The scanner and Agent
must accept this producer under the 06 validators. Keep the v1 packet vocabulary,
legacy notices, SARIF projections, wrapper facts and request bytes. No new route.
Never change the meaning of an existing decorator gap, Flask-RESTX entry, generated
registration, template binding or entry selection to supply a hook.

## 3. Scope

**Approved shape** · Only this step's row of the [slice table](README.md#pull-requests).
No other branch's implementation belongs here. Paths below are relative to the repository
root. `A` means `scan/internal/analysis`, `R` means `scan/internal/report`, `C` means
`agent/internal/codescan`. Braces enumerate files. Change only listed paths and their
explicitly scoped fixtures. M means modify and N means new.

| Change | Files | Purpose |
| --- | --- | --- |
| M | `scan/internal/langpy/{modules,routes,flow}.go` | Bind a verified Flask receiver to registered entries while the existing syntax is alive. |
| N | `scan/internal/langpy/{flask_hooks,flask_hooks_test}.go` | Request hook index, source positions, order and ownership tests. |
| M | `docs/scan/python-support.md`, `docs/scan/interpreting-results.md` | Explain reach, incomplete chains and examples. |
| N | `scan/cli/flask_middleware_test.go`, `agent/cli/scan_packet_flask_test.go` | Round trips, paired and unpaired reader cases, outputs and parity. |
| N | `scan/cli/testdata/shared-code/flask-middleware/` | Small neutral source and capture fixtures. |
| M | `scan/cli/testdata/architecture-baseline.json` | Only affected report and shared-code hashes after the adapter parity check. |
| M | `scan/cli/testdata/{shared-code-capture/py,strategy-capture/python}/findings.json`, `scan/internal/judge/outbound_components_test.go` | Only affected Flask writer captures and the Python outbound report digest. Keep the old captures as reader controls. |
| M | `agent/assets/remediate/references/shared-code.md`, `agent/install/shared_code_guide_test.go` | Record supported forms, limits and installed guidance. |

**Excluded** · No runtime import, new route form, factory execution, response hooks, teardown handlers, request value analysis or reclassification of view decorators. No unrelated cleanup or refresh of published samples.

## 4. Decisions

- Limit the first binding to an unambiguous module-level Flask instance and statically
  registered blueprints. Verify the constructor and receiver identity, including resolved
  local imports. A local module alias, reassigned receiver, another framework's object
  or coincident path is insufficient. Use the defining application module's directory
  for an application root only when ownership is unique. Keep distinct instances separate.
- Recognize `before_request` as a direct decorator or a direct registration with a named
  callable. On the app it belongs to every recorded app route. On a blueprint it belongs
  to the routes using that specific mount. For `before_app_request` on a blueprint require
  a proven mount, then treat it as application-wide, including other blueprints.
  Reuse `pythonModule.mountCalls` and the existing route ownership facts. Multiple mounts,
  nested factories or generated routes without a unique binding leave the chain absent.
- Use `application_registration` for application-wide reach and `router_registration`
  for blueprint-local reach, both with `phase:"request"`. The site is the decorator or
  direct registration call, the definition is the named function span as in 02. Example
  fragment · `{"phase":"request","order":1,"resolution":"resolved","middleware_id":"mw:v1:…" }`.
  Preserve repeated registrations. Treat a condition as conditional and an unresolved
  named callback at a proven site as unresolved with `binding_unknown`.
- In a straight-line setup apply application hooks in registration order, inserting
  blueprint-wide application callbacks at blueprint registration. Follow with that
  blueprint's local hooks in registration order. A route declared before an app hook
  may still be served after setup. Do not apply the Express earlier-call test here.
  If the order across modules or mounts cannot be proved, keep all orders null.
- Leave a custom view decorator in the current wrapper or gap presentation. Do not turn
  a decorator on the view into a before-request hook. A hook returning early can stop
  the chain. Label the evidence as registrations throughout.

## 5. Agent implementation rules

Work from the verified repository root. Read `AGENTS.md` and apply `spec-driven`. Use the
[series gates](README.md#implementation-gates) for checks, scope, tracking and base pinning.
Check the account before a scoped green commit. Only publish a draft with owner permission.
Never merge into integration or force-push. Only the owner accepts contract or review changes.

| Assignment | Ownership and return |
| --- | --- |
| Lead | Contract, shared files, ordered integration, local log and final commands |
| Contributor, if used | Flask fixture and binding tests after the lead defines the tuple expectations. Return paths, results and risks before integration. |
| Independent verifier | Read-only check of section 6 against the integrated tip and its parent |

Use explicit model labels and report the agent table. Serialize overlapping work in this checkout.
A missing positive real project blocks the sample audit and final acceptance only.
Record that gap and continue independent fixture work. Adapt helper names and test mechanics
within scope. Stop for an unresolved decision, other missing reference input,
unmatched standard, out-of-scope need or diff, three consecutive failures of
the same test, two failed formatting fixes, changed invariant, lost or duplicate home or
contract drift. Record the issue. Obtain owner direction and update the affected section and
change log before a material change. A cost signal alone calls for investigation.

## 6. Acceptance criteria

| ID | Observable result | Verifier |
| --- | --- | --- |
| 07a.1 | Two catalog routes share the blueprint hook. Checkout has only application hooks. A mounted before-app hook appears across that app, including a route declared earlier. | `TestFlaskHookReach` |
| 07a.2 | One app with two blueprints, a second app with the same path, shadowed names, ambiguous mounts and generated registrations yield exactly the proven memberships. | `TestFlaskHookOwners` |
| 07a.3 | Decorator and direct call sites, imported callback, repeats, condition and unknown order produce exact phase, site, definition and nullable orders. | `TestFlaskHookOrder` |
| 07a.4 | View decorator and after-request hooks add no occurrence. Existing RESTX, Quart and FastAPI entries, local problems and wrapper roles stay unchanged. | `TestFlaskHookBoundaries` and existing `TestPythonRoutes` |
| 07a.5 | Both readers accept a complete case and reject the common corruptions. Old versions retain their behavior. v2 matches HTML and text for selected, no-work and omitted callers. | `TestFlaskMiddlewareReaders` and `TestPacketFlaskMiddleware` |
| 07a.6 | No original ID, evidence, request, verdict, gap, SARIF or home drift. No extra file reads. Explain any changed capture or baseline hash. | [Parity checks](07-other-frameworks.md#acceptance-shared-by-07a-07b-and-07c) and `TestFlaskMiddlewareParity` |
| 07a.7 | Real registration sample, controls, script-off navigation, print and installed instructions agree with saved facts and limitations. | [Sample and reader audit](07-other-frameworks.md#acceptance-shared-by-07a-07b-and-07c) and `TestInstallSharedCodeGuidance` |
| 07a.D | The Flask guide explains application and blueprint reach and a case where scope is uncertain. | [User guide walkthrough](README.md#user-guide-walkthrough) 07a |
| 07a.P | Paired costs and improvement review for section 7 recorded. | [00 checks P1–P6](00-performance.md#6-acceptance-criteria) |
| 07a.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) and `git diff --stat "$BASE" HEAD` |

## 7. Test strategy

**User guide walkthrough 07a.** Link the results guide to Python support. Follow one
application hook and one blueprint hook in 07a.1, then use an ambiguous mount in 07a.2 to
explain why some links may be unavailable.
Record the [public guide check](README.md#user-guide-walkthrough) before sign-off.

Exercise a single module first, then the same names across two packages. Include a hook
returning early, an empty app, a reused blueprint, two mounts with colliding labels and
a selected-only catalog route. Compare tuples by entry ID. Check `TestDynamicHTTPContextIsolationPython`.
Use the ThreatByte and VulnPy inventories as controls and a separate real Flask application
with a named request hook as the positive case.

Apply [every shared acceptance row](07-other-frameworks.md#acceptance-shared-by-07a-07b-and-07c)
including the sample and cost audits. Reuse `scanSharedCodeFixture` and the local stub
pattern in `scan/cli/shared_code_test.go` and the selection approach in
`agent/cli/scan_packet_shared_test.go`. Compare status and request bodies on the same
source with and without this producer. Run native and old controls under the installed
guidance. Capture sample pins, measured form counts and a per-case verdict before sign-off.

**Use and cost** · Build one receiver and mount index per module set. Count lookups,
retained registrations and emitted edges. Double blueprint count separately from routes
per blueprint. Confirm that selecting one route never retains unused definitions. Run [00](00-performance.md#7-test-strategy) before and after.
Record elapsed time, peak RSS and affected output sizes, compare an unchanged control and
investigate improvements. Use `go test ./scan/internal/langpy ./scan/cli ./agent/cli ./agent/install -count=1` for the focused run.
Names in section 6 are proposed tests unless identified as existing or manual.

## 8. TDD entry point and prescriptive execution sequence

1. Pin available inputs. Using a neutral fixture, fail `TestFlaskHookReach` on two blueprint routes and checkout.
2. Bind applications, mount identities and hook sites from existing trees. Test ambiguity.
3. Join to existing entries and reuse 06 interning and selection. Check order and parity.
4. Run both readers, report journeys and guide installation. Complete sample and cost audits.

**Starting shapes** · A per-scan index maps verified receiver identity to ordered sites and
blueprint ownership. A lookup returns occurrence references for an existing entry. Internal names are adaptable. Section 2 is binding.

## 9. Definition of done

- [ ] Public guidance ships with this change. The walkthrough in 07a.D matches actual output.
- [ ] Required reading and freshly matched standards recorded. No open scope question.
- [ ] Every section 6 row has passing evidence, including the focused command and manual checks.
- [ ] Lower-layer tests and combined contract pass. Diff, size report and all series gates reviewed.
- [ ] Comparative measurements and deviations logged. A fresh verifier reports no unresolved defect.
- [ ] Draft review text links this contract and names evidence by criterion. Human acceptance stays with the owner.

## 10. Open questions

None for this bounded step. Report any contradiction with an owner decision before proceeding.

## 11. Run log protocol

Read the entire ignored [series log convention](README.md#implementation-gates) and latest
commits before resuming. Append under 07a after each phase. Include standards verification,
dated decisions, phase commits and commands, deviations, evidence locations, QA and rework,
issues and recoveries, contributor results and the verifier report. No tracking service.

## 12. Agent implementation prompt

```text
Lead only 07a in the assigned sibling checkout at its root on report-flask-hooks.
Read AGENTS.md, .zazz/specifications/report-shared-code-middleware/07a-flask.md,
the linked prerequisites in section 1 and the full local report-shared-code-middleware
series log. Confirm path, branch, parent, standards, scope and answers before editing.
Use section 5 for halts and assignments. Give explicitly labelled helpers disjoint files
in this same checkout. Serialize overlaps, integrate their evidence and record each phase.
Run 00 before and after. Start with section 8's failing case. Verify every criterion on
the combined tip. Dispatch a fresh, explicitly modelled verifier with this prompt.
“Read this step, its prerequisites and private evidence. Inspect the parent-to-tip diff,
repeat the focused checks and assess each acceptance row, compatibility, costs and scope.
Return PASS or FAIL with evidence, effects and corrections per row. Change nothing.”
Resolve findings. Return scoped work, test evidence, log updates and draft PR text.
No paid calls, push, PR creation, merge or following step without owner instruction.
```

## 13. Implementation and review change log

2026-12-16 · Owner guidance · Require a public guide walkthrough in 07a.D.

2026-12-16 · Correctness recheck · Scope affected writer pins to the verified adapter delta.

2026-12-16 · Bundle review · Clarify when the real registration sample is required.

2026-12-16 · Owner expanded step 07 into full framework contracts. Implementation pending.
