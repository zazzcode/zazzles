# 07b · Django middleware and the settings profile

Shared code in Code Scan results · A and B · 2026-12-16. The project owner is the deliverable
owner. One tracked contract, one future draft from `report-django-middleware` to `stage`, human merge
only. Lead with bounded contributors, local series log, no tracker.

## 0. Capability

### Why we need this

The same URL configuration can serve two projects with different middleware lists.
If a reader sees only a view, there is no way to tell which list applies. Picking the
first settings module would give the repair Agent a plausible but potentially wrong chain.

### What changes

For an existing Django route, show the inbound middleware registered by one supported
settings profile, in list order when known. For instance, a configured `TraceRequest`
class is followed by an external component on both recorded methods of `/catalog/`.
The class's request callable has a definition link. A different project remains separate.

### Review model

This sibling targets `stage` after 06 has merged. Profile binding and the real-sample requirement are independent of other adapters.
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
Read [Python entry support](../../../docs/scan/python-support.md#entries-and-request-values),
[Django middleware](https://docs.djangoproject.com/en/5.2/topics/http/middleware/) and
[URL dispatch](https://docs.djangoproject.com/en/5.2/topics/http/urls/).
Inspect `adapterCall`, `adapterEntries` and `registerAdapter` in `entry_adapters.go`,
`dynamicRouteEntries` in `dynamic_registrations.go` and `analyze` in `flow.go`.
Use section 3 for the source entry points and section 7 for existing examples.

## 2. Invariants and cross-branch contract

Preserve each entry, use, invocation and finding ID, raw status, judgment, evidence, fold,
strategy and exact model request. Preserve verification per item. No paid calls, new detection,
manifest keys or changes to comparison identity. Work IDs are stable on identical input bytes.
Reuse rule 3 and packet v2 with no schema or protocol change. The scanner and Agent
must accept this producer under the 06 validators. Keep the v1 packet vocabulary,
legacy notices, SARIF projections, wrapper facts and request bytes. No new route.
Keep current URL pattern and same-file view support. An unsupported imported view or
pattern never acquires an entry because a settings profile mentions its URL module.

## 3. Scope

**Approved shape** · Only this step's row of the [slice table](README.md#pull-requests).
No other branch's implementation belongs here. Paths below are relative to the repository
root. `A` means `scan/internal/analysis`, `R` means `scan/internal/report`, `C` means
`agent/internal/codescan`. Braces enumerate files. Change only listed paths and their
explicitly scoped fixtures. M means modify and N means new.

| Change | Files | Purpose |
| --- | --- | --- |
| M | `scan/internal/langpy/{modules,entry_adapters,flow}.go` | Retain existing URL registration ownership and attach settings evidence. |
| N | `scan/internal/langpy/{django_middleware,django_middleware_test}.go` | Profile, URL and callable binding with ordered source tuples. |
| M | `docs/scan/python-support.md`, `docs/scan/interpreting-results.md` | Supported profiles, configured order and limits. |
| N | `scan/cli/django_middleware_test.go`, `agent/cli/scan_packet_django_test.go` | Round trips, paired and unpaired reader cases, outputs and parity. |
| N | `scan/cli/testdata/shared-code/django-middleware/` | Small neutral source and capture fixtures. |
| M | `scan/cli/testdata/architecture-baseline.json` | Only affected report and shared-code hashes after the adapter parity check. |
| M | `agent/assets/remediate/references/shared-code.md`, `agent/install/shared_code_guide_test.go` | Record supported forms, limits and installed guidance. |

**Excluded** · No executing settings, environment reads, URL expansion, imported-view support, legacy middleware classes or request control decisions. No unrelated cleanup or refresh of published samples.

## 4. Decisions

- Require one statically identified settings profile with a literal `ROOT_URLCONF`
  resolving to the module of the existing registration. Accept a direct literal
  `DJANGO_SETTINGS_MODULE` assignment in an unambiguous project launcher or one direct
  `settings.configure` call with literal keyword values. A default environment choice
  alone cannot prove the active profile. A settings filename or a variable named
  `MIDDLEWARE` in another framework proves nothing. Resolve module names only within
  the already selected project inventory. Record configured scope, never live state.
- Require a unique module root for the launcher, configuration and URL binding.
  For competing settings, a conditional launcher, a possible override, unresolved imports
  or two projects using the same URL module without a unique owner, leave the chain absent.
  File and route selection can remove evidence but cannot break a tie in favor of a profile.
- Match the exact `route_consumer` evidence from `adapterEntries` to the effective
  top-level `urlpatterns` assignment. The current reader registers each assignment
  separately. If there are replacements, mutations or competing consumers and the
  effective assignment is uncertain, omit the chains for that module. Never remove
  the earlier route or attach middleware to a superseded registration.
- Use the final, unconditional literal list or tuple of dotted component names with no
  later mutation or unproved imports. The occurrence site is the individual string span
  in the settings expression. An explicit empty list is recorded empty. An absent list,
  dynamic concatenation, expansion or unbounded mutation is unrecorded. Preserve duplicates.
  Never substitute another framework's list or the order of Python imports.
- Use `project_registration` with `phase:"request"`. The configured inbound order is
  top to bottom starting at zero, even when a component can end processing. Do not
  claim response order. For an unambiguous local class reference the directly declared
  `__call__` body including signature. For a function factory require one statically
  returned named inner callable. Use that callable's definition. Never use the factory's
  construction site or the view as the middleware definition. No factory argument text
  is present in this settings form, so `arguments_sha256` is null.
- A known external component keeps only its bounded import label and registration.
  Restrict this case to a documented built-in Django middleware path with no local
  package shadowing, such as [CommonMiddleware](https://docs.djangoproject.com/en/5.2/ref/middleware/#django.middleware.common.CommonMiddleware).
  `importModule` returning nil cannot prove external ownership. An unrecognized dotted
  path, missing local module, shadowed package or ambiguous callable is unresolved with `binding_unknown`,
  clearing all orders. Example fragment · `{"phase":"request","resolution":"external","import_name":"django.middleware.common.CommonMiddleware","order":1}`.
  Do not invent a second occurrence for `process_view` or decorators on the view.

## 5. Agent implementation rules

Work from the verified repository root. Read `AGENTS.md` and apply `spec-driven`. Use the
[series gates](README.md#implementation-gates) for checks, scope, tracking and base pinning.
Check the account before a scoped green commit. Only publish a draft with owner permission.
Never merge into integration or force-push. Only the owner accepts contract or review changes.

| Assignment | Ownership and return |
| --- | --- |
| Lead | Contract, shared files, ordered integration, local log and final commands |
| Contributor, if used | Profile ambiguity and duplicate-registration fixture matrix. Return paths, results and risks before integration. |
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
| 07b.1 | A statically linked profile attaches its configured list to every existing method of the bound URL module. One local class, a factory and an external item have distinct expected sites and definitions. | `TestDjangoMiddlewareProfile` |
| 07b.2 | Competing deployment defaults, repeated module names across projects, unrelated settings, a computed root and a narrowed selection never cause cross-profile assignment. | `TestDjangoMiddlewareOwnership` |
| 07b.3 | Literal empty, omitted, repeated, mutated and partly unresolved lists retain the specified nullability, order and counts. The view and class hook never masquerade as the request callable. | `TestDjangoMiddlewareOrder` |
| 07b.4 | URL patterns outside existing support, imported views, view decorators and legacy settings create no extra route, occurrence or decision. | `TestDjangoMiddlewareRouteParity` |
| 07b.5 | Both readers accept a complete case and reject the common corruptions. Old versions retain their behavior. v2 matches HTML and text for selected, no-work and omitted callers. | `TestDjangoMiddlewareReaders` and `TestPacketDjangoMiddleware` |
| 07b.6 | No original ID, evidence, request, verdict, gap, SARIF or home drift. No extra file reads. Explain any changed capture or baseline hash. | [Parity checks](07-other-frameworks.md#acceptance-shared-by-07a-07b-and-07c) and `TestDjangoMiddlewareParity` |
| 07b.7 | Real registration sample, controls, script-off navigation, print and installed instructions agree with saved facts and limitations. | [Sample and reader audit](07-other-frameworks.md#acceptance-shared-by-07a-07b-and-07c) and `TestInstallSharedCodeGuidance` |
| 07b.D | The Django guide explains the selected settings profile, recorded order and a missing profile. | [User guide walkthrough](README.md#user-guide-walkthrough) 07b |
| 07b.P | Paired costs and improvement review for section 7 recorded. | [00 checks P1–P6](00-performance.md#6-acceptance-criteria) |
| 07b.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) and `git diff --stat "$BASE" HEAD` |

## 7. Test strategy

**User guide walkthrough 07b.** Link the results guide to Python support. Trace one configured
request chain to its routes. Compare an explicit empty list with an unknown profile and
explain why a registration does not establish runtime execution.
Record the [public guide check](README.md#user-guide-walkthrough) before sign-off.

Use same-file views and simple patterns accepted by the current Python adapter. Include
one settings module linked from a launcher, one direct configuration, two ambiguous
launchers, an unrelated module containing a literal list, and a method without work.
Add separate negative cases for a local class lacking a direct callable and a factory with
multiple return targets. In `TestDjangoMiddlewareOwnership` use successive assignments
to the same URL list. Assert all prior entries remain and no superseded one gains a link.
In `TestDjangoMiddlewareOrder` compare a documented external class, a missing local
module and a shadowed package on separate profiles. Verify `TestDynamicPythonVulnPyTraces` on its normal prerequisites.

The mixed-framework VulnPy launchers are an uncertainty control. Before real-sample
acceptance pin the owner-provided Django project, count existing entries, active profile
evidence and supported list forms, then compare with its documented registrations.
If no supported positive case exists, report the missing evidence and obtain a suitable
sample before claiming 07b complete. Never broaden route support to hit a number.

Apply [every shared acceptance row](07-other-frameworks.md#acceptance-shared-by-07a-07b-and-07c)
including the sample and cost audits. Reuse `scanSharedCodeFixture` and the local stub
pattern in `scan/cli/shared_code_test.go` and the selection approach in
`agent/cli/scan_packet_shared_test.go`. Compare status and request bodies on the same
source with and without this producer. Run native and old controls under the installed
guidance. Capture sample pins, measured form counts and a per-case verdict before sign-off.

**Use and cost** · Build one bounded module index and resolve each distinct profile and
component once. Vary list length independently of method count. Compare unresolved profiles
and long repeated chains. Preserve per-entry order without re-reading settings per route. Run [00](00-performance.md#7-test-strategy) before and after.
Record elapsed time, peak RSS and affected output sizes, compare an unchanged control and
investigate improvements. Use `go test ./scan/internal/langpy ./scan/cli ./agent/cli ./agent/install -count=1` for the focused run.
Names in section 6 are proposed tests unless identified as existing or manual.

## 8. TDD entry point and prescriptive execution sequence

1. Pin available inputs. Using a neutral fixture, fail `TestDjangoMiddlewareProfile` for an existing two-method route.
2. Establish unique profile and URL ownership. Fail closed to unrecorded on ambiguity.
3. Bind ordered registrations without importing modules. Check both readers and packet joins.
4. Compare route inventories and original evidence. Run installed-guide, sample and cost checks.

**Starting shapes** · Map a proven URL module to one project profile. Cache immutable
component tuples per profile and attach their references only to existing registrations. Internal names are adaptable. Section 2 is binding.

## 9. Definition of done

- [ ] Public guidance ships with this change. The walkthrough in 07b.D matches actual output.
- [ ] Required reading and freshly matched standards recorded. No open scope question.
- [ ] Every section 6 row has passing evidence, including the focused command and manual checks.
- [ ] Lower-layer tests and combined contract pass. Diff, size report and all series gates reviewed.
- [ ] Comparative measurements and deviations logged. A fresh verifier reports no unresolved defect.
- [ ] Draft review text links this contract and names evidence by criterion. Human acceptance stays with the owner.

## 10. Open questions

None for this bounded step. Report any contradiction with an owner decision before proceeding.

## 11. Run log protocol

Read the entire ignored [series log convention](README.md#implementation-gates) and latest
commits before resuming. Append under 07b after each phase. Include standards verification,
dated decisions, phase commits and commands, deviations, evidence locations, QA and rework,
issues and recoveries, contributor results and the verifier report. No tracking service.

## 12. Agent implementation prompt

```text
Lead only 07b in the assigned sibling checkout at its root on report-django-middleware.
Read AGENTS.md, .zazz/specifications/report-shared-code-middleware/07b-django.md,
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

2026-12-16 · Owner guidance · Require a public guide walkthrough in 07b.D.

2026-12-16 · Correctness recheck · Scope affected writer pins to the verified adapter delta.

2026-12-16 · Bundle review · Clarify when the real registration sample is required.

2026-12-16 · Owner expanded step 07 into full framework contracts. Implementation pending.
