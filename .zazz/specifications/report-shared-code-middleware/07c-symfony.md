# 07c · Symfony request and controller listeners

Shared code in Code Scan results · A and B · 2026-12-16. The project owner is the deliverable
owner. One tracked contract, one future draft from `report-symfony-listeners` to `stage`, human merge
only. Lead with bounded contributors, local series log, no tracker.

## 0. Capability

### Why we need this

A Symfony controller can have no local hook and still share a listener with every
controller in its project. A listener for the request event and one for the controller
event can have unrelated priorities. Comparing those numbers across events would put
the callbacks in the wrong order.

### What changes

Read the two supported event registrations for existing routes. For example, `GET /catalog`
shows “Request phase · LocaleListener” followed by “Controller phase · ViewSubscriber”.
Each name links to the recorded method, and the Agent sees the same two occurrences.
A second project with similar service names remains separate.

### Review model

This sibling targets `stage` after 06 has merged. Symfony service registration and event ordering can be reviewed in isolation.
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
Read [Symfony support](../../../docs/scan/symfony-support.md), the
[event dispatcher](https://symfony.com/doc/6.4/event_dispatcher.html) and
[request lifecycle](https://symfony.com/doc/6.4/components/http_kernel.html).
Follow `loadSymfonyProjects` and `symfonyProjectOf`, `symfonyYAMLOrigin`,
`symfonyProject.routes`, `routeController` and `analyzeSymfonyEntry`. Inspect
`symfony_services.go` for class lookup limits.
Use section 3 for the source entry points and section 7 for existing examples.

## 2. Invariants and cross-branch contract

Preserve each entry, use, invocation and finding ID, raw status, judgment, evidence, fold,
strategy and exact model request. Preserve verification per item. No paid calls, new detection,
manifest keys or changes to comparison identity. Work IDs are stable on identical input bytes.
Reuse rule 3 and packet v2 with no schema or protocol change. The scanner and Agent
must accept this producer under the 06 validators. Keep the v1 packet vocabulary,
legacy notices, SARIF projections, wrapper facts and request bytes. No new route.
Keep controller access and firewall evidence, service argument analysis, entry selection
and YAML acquisition unchanged. Only explicit supported registrations produce occurrences.

## 3. Scope

**Approved shape** · Only this step's row of the [slice table](README.md#pull-requests).
No other branch's implementation belongs here. Paths below are relative to the repository
root. `A` means `scan/internal/analysis`, `R` means `scan/internal/report`, `C` means
`agent/internal/codescan`. Braces enumerate files. Change only listed paths and their
explicitly scoped fixtures. M means modify and N means new.

| Change | Files | Purpose |
| --- | --- | --- |
| M | `scan/internal/langphp/{symfony_project,symfony_entry,symfony_yaml}.go` | Attach per-project listener references and index source lines in already acquired YAML. |
| N | `scan/internal/langphp/{symfony_listeners,symfony_listeners_test}.go` | Service identity, callback spans, ordering and fixture checks. |
| M | `docs/scan/{symfony-support,interpreting-results}.md` | Supported event vocabulary and limitations. |
| N | `scan/cli/symfony_middleware_test.go`, `agent/cli/scan_packet_symfony_test.go` | Round trips, paired and unpaired reader cases, outputs and parity. |
| N | `scan/cli/testdata/shared-code/symfony-middleware/` | Small neutral source and capture fixtures. |
| M | `scan/cli/testdata/architecture-baseline.json` | Only affected report and shared-code hashes after the adapter parity check. |
| M | `agent/assets/remediate/references/shared-code.md`, `agent/install/shared_code_guide_test.go` | Record supported forms, limits and installed guidance. |

**Excluded** · No container build, implicit autoconfiguration, broader config discovery, controller attributes as middleware, firewall interpretation, subrequest or response phase support. No unrelated cleanup or refresh of published samples.

## 4. Decisions

- Use the unique owning Symfony project and its already parsed service configuration.
  Require an unambiguous unconditional service declaration in the project's standard
  service file. Resolve a literal service class or class-name service ID to one local
  declaration in that project. No broad search by method name. Exclude unused YAML
  fragments, imports without established loading, environment overrides and competing
  definitions from positive attribution. Missing service evidence leaves the chain absent.
- Require the default application dispatcher. Exclude a tag targeting a different
  dispatcher even when the event and method names agree. Withhold a chain when an
  applicable tag's dispatcher cannot be resolved. Apply this to subscribers as well.
- Accept an explicit `kernel.event_listener` tag with literal event and method. Also accept
  an explicit `kernel.event_subscriber` service implementing the event subscriber contract
  whose `getSubscribedEvents` returns a single literal map of event to method or
  [method, integer priority]. Require one directly declared public callback. For listeners
  use the tag's event scalar as the site. For subscribers use the map's event key.
  Reference the actual callback method, never the service constructor or subscription
  method. Use original source coordinates and a cached line index with Unicode columns.
- A known site with unresolved class or method uses `binding_unknown`. For uncertain
  conditions use `conditional`. If an unsupported registration prevents identifying even
  the phase or site, withhold the affected chain. Do not silently drop a relevant listener
  and present the remaining order as complete. An explicit empty supported service set
  can yield an empty array. An unread or ambiguous configuration cannot.
- Use `project_registration` for both phases. `kernel.request` maps to `request`, then
  `kernel.controller` maps to `controller` on existing resolved controller entries.
  Never assign a controller event to an unresolved target. Leave the chain absent there.
  Keep distinct occurrences for repeated method participation. Registration does not
  prove every phase ran. Skip unrelated lifecycle events and ordinary PHP file entries.
- Within an event sort higher literal integer priority first, default zero. Preserve source
  order only if registration order is independently proven. Otherwise ties or uncertain
  priorities give null orders throughout. For fully determined registrations assign
  contiguous order across the two phases. Example fragment ·
  `{"phase":"controller","resolution":"resolved","middleware_id":"mw:v1:…","order":1}`.
  Priority is input to order only. Never infer a claim from a listener or access rule.

## 5. Agent implementation rules

Work from the verified repository root. Read `AGENTS.md` and apply `spec-driven`. Use the
[series gates](README.md#implementation-gates) for checks, scope, tracking and base pinning.
Check the account before a scoped green commit. Only publish a draft with owner permission.
Never merge into integration or force-push. Only the owner accepts contract or review changes.

| Assignment | Ownership and return |
| --- | --- |
| Lead | Contract, shared files, ordered integration, local log and final commands |
| Contributor, if used | Service and event fixture matrix with exact byte-coordinate expectations. Return paths, results and risks before integration. |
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
| 07c.1 | Two resolved controller entries share an explicit listener and subscriber. Equal class names in a second project stay separate. No-work routes retain registration facts. | `TestSymfonyListenerOwnership` |
| 07c.2 | Request precedes controller even with lower priority. Descending priorities, missing priority, ties, uncertain order and one method in both phases preserve exact tuples. | `TestSymfonyListenerOrder` |
| 07c.3 | Missing configuration, overrides, dynamic subscribers, ambiguous classes, unrelated events, ordinary PHP, unresolved controllers and access-only attributes never manufacture positive registrations. | `TestSymfonyListenerLimits` |
| 07c.4 | Original YAML and PHP coordinates resolve on Unicode and CRLF input. File reads, registered routes, access records and protected claim evidence stay stable. | `TestSymfonyListenerSites` and existing `TestSymfonyRoutes` and `TestSymfonyAccess` |
| 07c.5 | Both readers accept a complete case and reject the common corruptions. Old versions retain their behavior. v2 matches HTML and text for selected, no-work and omitted callers. | `TestSymfonyMiddlewareReaders` and `TestPacketSymfonyMiddleware` |
| 07c.6 | No original ID, evidence, request, verdict, gap, SARIF or home drift. No extra file reads. Explain any changed capture or baseline hash. | [Parity checks](07-other-frameworks.md#acceptance-shared-by-07a-07b-and-07c) and `TestSymfonyMiddlewareParity` |
| 07c.7 | Real registration sample, controls, script-off navigation, print and installed instructions agree with saved facts and limitations. | [Sample and reader audit](07-other-frameworks.md#acceptance-shared-by-07a-07b-and-07c) and `TestInstallSharedCodeGuidance` |
| 07c.D | The Symfony guide explains the request and controller phases and unavailable order. | [User guide walkthrough](README.md#user-guide-walkthrough) 07c |
| 07c.P | Paired costs and improvement review for section 7 recorded. | [00 checks P1–P6](00-performance.md#6-acceptance-criteria) |
| 07c.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) and `git diff --stat "$BASE" HEAD` |

## 7. Test strategy

**User guide walkthrough 07c.** Link the results guide to Symfony support. Use 07c.2 to locate
a listener in both phases. Show how phase and priority affect the displayed order and why
missing service evidence can leave a chain unrecorded.
Record the [public guide check](README.md#user-guide-walkthrough) before sign-off.

Start with two routes and explicit service tags. Include the same class in two projects,
two listeners on one line, one with a multibyte prefix, a repeated callback in two phases,
one subscriber with computed events and a conditional alias. In `TestSymfonyListenerLimits`
exercise the default, an alternative dispatcher and an unresolved dispatcher separately. Verify method containment and
source digest. Preserve `TestSymfonyConfig` and `TestSymfonyAccessChecks`. Use the pinned
Symfony example as an absence-of-explicit-tags control and reserve a positive project
with explicit event registrations. Check that a selected controller retains its phase
without exposing another project's service list.

Apply [every shared acceptance row](07-other-frameworks.md#acceptance-shared-by-07a-07b-and-07c)
including the sample and cost audits. Reuse `scanSharedCodeFixture` and the local stub
pattern in `scan/cli/shared_code_test.go` and the selection approach in
`agent/cli/scan_packet_shared_test.go`. Compare status and request bodies on the same
source with and without this producer. Run native and old controls under the installed
guidance. Capture sample pins, measured form counts and a per-case verdict before sign-off.

**Use and cost** · Index event declarations and service identities per project. Avoid
rescanning YAML prefixes per tag or re-reading class files per route. Measure many routes
with one listener, then many listeners and tied priorities at constant route count. Run [00](00-performance.md#7-test-strategy) before and after.
Record elapsed time, peak RSS and affected output sizes, compare an unchanged control and
investigate improvements. Use `go test ./scan/internal/langphp ./scan/cli ./agent/cli ./agent/install -count=1` for the focused run.
Names in section 6 are proposed tests unless identified as existing or manual.

## 8. TDD entry point and prescriptive execution sequence

1. Pin available inputs. Using a neutral fixture, fail `TestSymfonyListenerOrder` on opposing priorities across phases.
2. Index explicitly loaded sites, class bindings and callback definitions per project.
3. Bind only existing controller entries, order proven phases and verify unknown cases.
4. Exercise reader parity, packet and route returns, installed guide, sample and cost audits.

**Starting shapes** · A per-project event table references a registration site and a method
span. The entry adapter emits ordered occurrences through the neutral 06 path. Internal names are adaptable. Section 2 is binding.

## 9. Definition of done

- [ ] Public guidance ships with this change. The walkthrough in 07c.D matches actual output.
- [ ] Required reading and freshly matched standards recorded. No open scope question.
- [ ] Every section 6 row has passing evidence, including the focused command and manual checks.
- [ ] Lower-layer tests and combined contract pass. Diff, size report and all series gates reviewed.
- [ ] Comparative measurements and deviations logged. A fresh verifier reports no unresolved defect.
- [ ] Draft review text links this contract and names evidence by criterion. Human acceptance stays with the owner.

## 10. Open questions

None for this bounded step. Report any contradiction with an owner decision before proceeding.

## 11. Run log protocol

Read the entire ignored [series log convention](README.md#implementation-gates) and latest
commits before resuming. Append under 07c after each phase. Include standards verification,
dated decisions, phase commits and commands, deviations, evidence locations, QA and rework,
issues and recoveries, contributor results and the verifier report. No tracking service.

## 12. Agent implementation prompt

```text
Lead only 07c in the assigned sibling checkout at its root on report-symfony-listeners.
Read AGENTS.md, .zazz/specifications/report-shared-code-middleware/07c-symfony.md,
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

2026-12-16 · Owner guidance · Require a public guide walkthrough in 07c.D.

2026-12-16 · Correctness recheck · Scope affected writer pins to the verified adapter delta.

2026-12-16 · Bundle review · Clarify when the real registration sample is required.

2026-12-16 · Owner expanded step 07 into full framework contracts. Implementation pending.
