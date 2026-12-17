# 06 · Recorded middleware for Express and Next.js

Shared code in Code Scan results · A and B · 2026-12-16. The project owner is the deliverable
owner. One tracked contract, one future draft from `report-middleware` to `report-packet`, human merge
only. Lead with bounded contributors, local series log, no tracker.

## 0. Capability

### Why we need this

A route may name a handler without showing what is registered before it. Two order
routes can share a login function while a checkout route has a different chain.
Readers need to see the recorded difference without inferring what any function checks.

### What changes

Show which middleware was recorded for a route and where it was registered and defined.
For example, “Registered · requireLogin · Handler chain · 2 recorded routes · What it checks is not established.”
List other entries in the folder with precise uncertainty. Keep actual problems inside a
middleware function on ordinary cards. Carry the saved facts to the repair Agent.

### Review model

One upper layer. Target the immediate parent while open and `stage` after it lands. A single rule upgrade keeps the two readers and the human and Agent explanations aligned.
Use the assigned sibling worktree for the whole lane. See [branch ownership](README.md#pull-requests)
for the sequence diagram, bases, estimates and propagation rules. Use `gh-stack` in this lane. Rebase only unpublished layers. Merge the updated base into published feature branches.

## 1. Required reading

Read this file through section 13. Use [delivery order](README.md#delivery-order),
[implementation gates](README.md#implementation-gates) for the linked orientation, standards
and repository checks, [performance](00-performance.md#7-test-strategy), [saved results](../../architecture/saved-results.md#the-two-readers)
and [research](research-scan-data.md#1-where-does-each-fact-go).
Check [the index](../../standards/index.yaml) again against section 3 before editing.
Prior contracts · [05-agent-packet](05-agent-packet.md#2-invariants-and-cross-branch-contract)
Read [adapter tenets](../../standards/analyzers.md#tenets). Read [guidance structure](../../standards/agent-skills.md#progressive-disclosure).
Use [middleware JSON](design.md#24-middleware-registrations), [validation](design.md#25-identity-validation-and-compatibility),
[packet](design.md#agent-packet) and the [original 06c](../scan/remediation-strategies/06-shared-code.md#7-semantics-middleware-definitions-06c)
for historical context only. Read [existing access trace](research-scan-data.md#1-where-does-each-fact-go).
Use section 3 for the source entry points and section 7 for existing examples.

## 2. Invariants and cross-branch contract

Preserve each entry, use, invocation and finding ID, raw status, judgment, evidence, fold,
strategy and exact model request. Preserve verification per item. No paid calls, new detection,
manifest keys or changes to comparison identity. Work IDs are stable on identical input bytes.
This specification **supersedes section 7 of the original shared-code specification**,
including its deferred 06c references and AC-M1 through AC-M4. Keep implemented 06a and
06b. Rule 2 already carries cards. Rule 3 adds the normalized registration directory and
entry references instead of duplicating definition, argument text, uses and sibling lists.
No new problem, status, model evidence, access decision, stage or SARIF result.

## 3. Scope

**Approved shape** · Only this step's row of the [slice table](README.md#pull-requests).
No other branch's implementation belongs here. Paths below are relative to the repository
root. `A` means `scan/internal/analysis`, `R` means `scan/internal/report`, `C` means
`agent/internal/codescan`. Braces enumerate files. Change only listed paths and their
explicitly scoped fixtures. M means modify and N means new.

| Change | Files | Purpose |
| --- | --- | --- |
| M | `scan/internal/langjs/{analysis,middleware_context,express_access,router_mounts,path_chain,route_analysis,next_config,next_handlers,next_stages,next_project}.go` | Capture existing registration observations while syntax and bindings are live. |
| N | `scan/internal/langjs/{middleware_records,middleware_records_test}.go`, `scan/cli/testdata/shared-code/middleware/` | Framework cases and neutral applications. |
| M | `A/{analysis,entries,report_entries,shared_code,shared_code_check,shared_code_test}.go`, `scan/internal/parse/assemble.go` | Transport, intern, serialize and check rule 3. |
| N | `A/{middleware,middleware_test}.go`, `C/{wire_middleware,wire_middleware_test}.go` | Relational constraints and roster indexing. |
| M | `R/{review,homes,shared_code,text,shared_code_test}.go`, `R/report.html`, `R/report-sort.js` | Route rows, links and folded summaries. |
| M | `C/{shared_code,shared_code_test,packet_shared,packet_v2,packet_context,packet_v2_test,wire_shape}.go`, `agent/cli/{scan_packet_v2,scan_packet_shared}_test.go` | Native reader, nullable packet fields and limits. |
| M | `docs/agent/code-scan-evidence.md`, `agent/assets/remediate/references/shared-code.md`, `agent/install/shared_code_guide_test.go`, `docs/scan/{README,glossary,interpreting-results,running-scans,nextjs-support}.md` | Explain support, registration uncertainty and version behavior. |
| M | `A/{saved.go,saved_wire.go,saved_schema_test.go}`, `C/{wire_scan.go,wire_report.go,wire_shape_test.go}` | Native presence, reference accounting, schema and independent Agent validation. |
| M | `docs/scan/schema/zazzles.scan.findings.v4.schema.json`, `docs/scan/findings-schema.md` | Optional fields, version conditions and legacy examples. |
| M | `scan/cli/{shared_code_test.go,architecture_baseline_test.go,shared_helper_test.go,strategy_test.go}`, `scan/internal/judge/outbound_components_test.go` | Isolate additive bytes and keep old controls. Only affected captures in `scan/cli/testdata/{shared-code-capture/,strategy-capture/,architecture-baseline.json}` may change. |

**Excluded** · Do not edit the closed packet schema from 05. No other frameworks or framework logic in common packages. No new middleware inspection of what a function checks. No unrelated cleanup or refresh of published samples.

## 4. Decisions

- Replace old 7.1 with design 2.4. Rule 3 requires `shared_code.middleware`, including an
  empty array. Omit `entries[].middleware` for unsupported and unrecorded chains. Use an
  empty array only for a supported chain with no recorded registration. Preserve occurrences
  on entries with no findings. Keep metadata out of ID inputs, dispatch, `EntryAccess`,
  controls, gaps and request serialization.
- Include the [phase matrix](design.md#24-middleware-registrations) in the first rule 3
  schema and both validators. Save `handler_chain` for Express and `request` for Next.js.
  Accept the 07 pairs in fixtures now. Reject missing, invalid and incompatible phases.
  Show phase and registration site in HTML, text and v2 even when order is unknown.
  Keep phase out of identity and group registration summaries by definition variant.
  In `TestSharedCodeMiddleware` exercise a two-phase record on the same definition and
  the shared negative corpus in both readers. Keep UI labels independent of adapters.
- Translate registration facts at the adapter boundary only. Route arguments map to
  `route_argument`, router and app use sites to `router_registration` and
  `application_registration` and project middleware to `project_registration`.
  Map the existing applicability, mount and matcher uncertainties respectively to
  `binding_unknown`, `mount_unknown` and `matcher_unknown`. Preserve original gap records.
  These neutral field values replace the framework names in historical 7.1.
- Express · collect recorded sites alongside `middlewareContext`, `chainItems`, `scanMounts`
  and `analyzeHTTPHandler`. Retain route arguments, literal arrays in order, applicable
  earlier app and router registrations, parent mounts before children and repeats. Exclude
  later registrations. Require the same receiver or a proven ancestor on the exact mount
  path. A usable receiver elsewhere in the module is insufficient. For intermediate
  path-chain handlers stop before that handler's argument index. Never list the handler
  itself or later stages. Use recorded binding for local imports. A library is external with
  import name. A dynamic mount yields `mount_unknown`. Preserve a known
  registration site when the applied definition is unresolved. Never invent a span.
- Conditional branches, loops, nested non-top-level registrations, conditional expressions,
  spreads and nonliteral arrays are uncertain. Use `conditional` for conditional execution,
  `unresolved` for missing binding or applicability with the design's gap code. If a site
  cannot be represented truthfully, leave the chain unrecorded. Any uncertainty makes all
  orders null. A definite chain uses contiguous order, retaining repeated registrations.
- Next.js · use `nextMiddlewareFor` and `nextMiddlewareStages` at `analyzeNextHandler`.
  Retain a supported literal match and the exported definition. Use the recorded matcher
  site, or middleware export for the implicit case. Require full route coverage for a
  resolved match. A hit or miss on `nextPatternSample` alone cannot establish inclusion or
  exclusion. Preserve partial overlaps as uncertain and exclude them from comparisons. Computed, grouped regex and `has` cases
  lacking proof stay conditional or carry `matcher_unknown`. No new matcher semantics.
- Use exact definition span and digest, with argument digest for a known factory variant.
  Inline functions retain their registration site and never form a shared summary. Avoid
  storing argument text. No local definition for external, conditional or unresolved facts.
- Populate 01's application directory even on projects without settings. For Next.js use
  the unique `nextProject.dir` associated with the handler. For Express accept a single
  statically bound application constructor in its module directory and direct registrations
  or unambiguously mounted descendants traced to that receiver. A router alone is insufficient.
  Detect competing roots before selection. Reject root attribution for collisions, shared
  mounts or ambiguous receivers. Keep unrelated applications in separate rows.
- Replace 7.2 and 7.3 with the inverse resolved directory and folder roster in design 2.4.
  One summary at two distinct entries. Show the registration even without a problem.
  Link a real card by definition coordinate only. Distinguish variant reach from operation
  reach. Only compare within proven applications and folders among fully recorded eligible
  chains. Separate uncertain and unrecorded rows. Display ten examples, exact remainder
  and a complete roster link. No negative comparison across unknown boundaries.
- For v2 populate `entries[].middleware` with recorded occurrences and the response
  `middleware` directory with referenced definitions once, preserving order and uncertainty.
  Use 05's additional-context budget for other callers. Link to the report roster for
  comparisons. Populate `middleware_context` per the frozen 05 design with one row per
  selected non-inline definition variant. Include distinct caller IDs and folder targets,
  totals and omissions. No `sibling_of` product. Preserve null on old data. Leave v1 shape unchanged.
  In `sharedNotes` preserve existing v1 sentences on rules 1 and 2. For rule 3 omit
  `sharedMiddlewareNote` from v1 because the report now records middleware. Keep general
  and selection notes. Do not add a string to v1's closed enum. Test the v1 and v2 notes
  on the same bytes in `TestScanPacketSharedPlaces` and `TestPacketV2Middleware`.
  Use the same v2 sentence from 05 onward when rule 3 is present. “Only recorded
  registrations are shown. What they check is not established. Others may exist.”
  List supported frameworks and registration forms in the guide for the installed release. Label conditional and
  unresolved chains separately. Use a recording-unavailable note on earlier rules.

## 5. Agent implementation rules

Work from the verified repository root. Read `AGENTS.md` and apply `spec-driven`. Use the
[series gates](README.md#implementation-gates) for checks, scope, tracking and base pinning.
Check the account before a scoped green commit. Only publish a draft with owner permission.
Never merge into integration or force-push. Only the owner accepts contract or review changes.

| Assignment | Ownership and return |
| --- | --- |
| Lead | Contract, shared files, ordered integration, local log and final commands |
| Contributor, if used | Adapter fixture matrix only, returning expected occurrence tuples. Return paths, results and risks before integration. |
| Independent verifier | Read-only check of section 6 against the integrated tip and its parent |

Use explicit model labels and report the agent table. Serialize overlapping work in this checkout.
Adapt helper names and test mechanics within scope. Stop for an unresolved decision, missing
reference input, unmatched standard, out-of-scope need or diff, three consecutive failures of
the same test, two failed formatting fixes, changed invariant, lost or duplicate home or
contract drift. Record the issue. Obtain owner direction and update the affected section and
change log before a material change. A cost signal alone calls for investigation.

## 6. Acceptance criteria

| ID | Observable result | Verifier |
| --- | --- | --- |
| 06.1 · M1 | Exact sites, resolutions, order, two factory variants, external import and inline isolation for the fixture matrix. | `TestMiddlewareDefinitions` |
| 06.2 · M2 | Identical original IDs, status, request bytes, access, gaps, stages, evidence and rule 2 card links on the same inputs. | `TestMiddlewareChangesNoID` |
| 06.3 · M3 | At least two known entries share a registration. Only eligible neighbors compared. An unsupported Flask registration form and plain PHP supply no chains. Repeats, no-work entries, unknown application and distinct roots handled. | `TestSharedCodeMiddleware` |
| 06.4 · M4 | Earlier and future rules have correct notices. Compatible reader skips unsupported membership. Current readers reject corrupt rule 3. HTML, text and installed guidance distinguish every state. A resolved callback after one that can return early is labelled “Registered” with its phase. Neither view claims it ran. | `TestHTMLSharedCodeMiddleware`, `TestMiddlewareText`, existing `TestReadSharedCode` and `TestInstallSharedCodeGuidance` |
| 06.5 | Example 5 · `requireApiToken` lines 26 and 27 stay one ordinary card for three routes. Separately `GET /orders` and `GET /orders/:id` name `requireLogin` and its definition. Where proven comparable, both checkout entries show “requireLogin is not recorded for these routes”. No inferred protection. | `TestMiddlewareTwoViews` and Folder audit |
| 06.6 | Selected item and no-work route retain registration, variant, definition and correct uncertainty in v2. Valid under the frozen 05 schema. No raw arguments, invented finding or change to SARIF entry properties or counts. | `TestPacketV2Middleware` and `TestMiddlewareOutputs` |
| 06.7 | Integrated costs and held-out application recorded. No rule tied to example names. | Folder audit and [00 growth check](00-performance.md#7-test-strategy) |
| 06.D | A reader can tell a registration from a finding and explain why an unrecorded chain is inconclusive. | [User guide walkthrough](README.md#user-guide-walkthrough) 06 |
| 06.P | Paired costs and improvement review for section 7 recorded. | [00 checks P1–P6](00-performance.md#6-acceptance-criteria) |
| 06.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) and `git diff --stat "$BASE" HEAD` |

## 7. Test strategy

**User guide walkthrough 06.** From the scan index follow Middleware to a route and its
registered callback. Compare 06.4 and 06.5 with an older report. Show how a callback can be
registered without an associated finding or proof of execution. Explain order, unknown scope
and the distinction between an empty and unavailable chain. Replace the obsolete blanket
statement and CLI sample. Check the glossary, Next.js support and Agent guides against the
same wording.
Record the [public guide check](README.md#user-guide-walkthrough) before sign-off.

**Replacement for 7.4.** Use neutral fixtures for Express route arguments, mounted router,
app before and after, dynamic mount, two argument variants, repeated registrations, imported
local and external functions, conditional app use, nested and loop sites, literal array,
spread and inline. Include Next.js literal, grouped regular expression and conditional matcher,
Flask factory with ambiguous ownership and plain PHP controls. Keep these controls
unchanged after 07a. A supported Flask entry with no registered hooks is a separate
empty-array case in 07a. In `TestMiddlewareDefinitions` require two routers in one module,
an intermediate handler and a dynamic `/items/:id` against literal `/items/x`. Check that
the latter remains uncertain without changing any existing stage or access result. Mutate ID, digest, stray field, gap, nullability, reference, duplicate
definition, order and unsupported role separately. Pin v1 and v2 predecessors. Run a prior
reader on rule 3 and describe what it actually preserves. Compare v1 and v2 packets.

In `TestPacketV2Middleware` span multiple folders with 129 unselected callers and a
selected caller past the cutoff. Validate every retained reference and fragment against
the matching report, assert both omitted counts and check the frozen 05 schema.
In `TestMiddlewareOutputs` vary chain length with many results on a single entry.
Assert both SARIF entry projections exclude registration fields and unresolved directory
references and stay byte-stable as the chain grows. Use the explicit projection from 04.

**Folder audit.** Use paired real reports and one never-used application reserved in 00.
Count comparable, uncertain and unassigned entries, roster lengths, maximum, median and
share over ten. Check each example and full-list return by keyboard, print and script off.
Record usefulness, unknown ownership and display cost. Repeat on a synthetic large directory.
Require positive cases without settings for both frameworks. For Express include two entries
with one registration, a definite third neighbor in the same folder and an excluded entry
owned by another application. Assert exact comparison IDs in `TestSharedCodeMiddleware`.
Use neutral reconstructed cases when historical split evidence is unavailable and label them.

Start with a small synthetic application and the local stub pattern in `scan/cli/shared_code_test.go`. Pin a new capture alongside the legacy control. Feed identical bytes to `analysis.ReadSaved` and the Agent via `scan-inspect` and `scan-packet`, following `agent/cli/scan_packet_shared_test.go`. Mutate one relation at a time in an unpaired copy so a manifest digest failure cannot mask a reader bug. Also validate an intact pair. Reuse `TestSavedReportSchema`, `TestManifestClosedShapeAndAppliedScope` and the parity gates. Verify redacted diagnostics and no partial success.

**Use and cost** · Count actual registration edges, definitions and emitted comparisons.
Use subtraction and bounded examples against one folder roster. Measure chain length and
handler size independently. Compare cumulative RSS, elapsed time and bytes with the original. Run [00](00-performance.md#7-test-strategy) before and after.
Record elapsed time, peak RSS and affected output sizes, compare an unchanged control and
investigate improvements. Use `go test ./scan/internal/langjs ./scan/internal/analysis ./scan/internal/report ./scan/cli ./agent/internal/codescan ./agent/cli ./agent/install -count=1` for the focused run.
Names in section 6 are proposed tests unless identified as existing or manual.

## 8. TDD entry point and prescriptive execution sequence

1. Fail tuple and no-drift tests on the neutral matrix. Pin prior binary and reports.
2. Collect registrations alongside existing visits. Intern reachable definitions after selection.
3. Add rule 3, schema and two independent readers together. Replay mutation and old cases.
4. Project entry facts, summaries, roster and packet. Update guidance and check installation.
5. Run the folder audit, parity and 06 performance checkpoint. The last 07 sibling repeats the cumulative check.

**Starting shapes** · An adapter returns occurrence facts. Shared analysis indexes immutable
references by definition and folder. The packet joins selected entries to that directory. Internal names are adaptable. Section 2 is binding.

## 9. Definition of done

- [ ] Public guidance ships with this change. The walkthrough in 06.D matches actual output.
- [ ] Required reading and freshly matched standards recorded. No open scope question.
- [ ] Every section 6 row has passing evidence, including the focused command and manual checks.
- [ ] Lower-layer tests and combined contract pass. Diff, size report and all series gates reviewed.
- [ ] Comparative measurements and deviations logged. A fresh verifier reports no unresolved defect.
- [ ] Draft review text links this contract and names evidence by criterion. Human acceptance stays with the owner.

## 10. Open questions

None for this bounded step. Report any contradiction with an owner decision before proceeding.

## 11. Run log protocol

Read the entire ignored [series log convention](README.md#implementation-gates) and latest
commits before resuming. Append under 06 after each phase. Include standards verification,
dated decisions, phase commits and commands, deviations, evidence locations, QA and rework,
issues and recoveries, contributor results and the verifier report. No tracking service.

## 12. Agent implementation prompt

```text
Lead only 06 in the assigned sibling checkout at its root on report-middleware.
Read AGENTS.md, .zazz/specifications/report-shared-code-middleware/06-middleware.md,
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

2026-12-16 · Owner guidance · Require a public guide walkthrough in 06.D.

2026-12-16 · Bundle review · Test the difference between registration and execution in 06.4.

2026-12-16 · Independent design review · Sections 2–7 specify neutral registration facts, whole-pattern and receiver checks, positive application membership and old packet notices.
