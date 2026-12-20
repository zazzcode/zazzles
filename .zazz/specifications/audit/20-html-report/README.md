# Audit 20 — Dependency Audit HTML reports

**Implementation contract · 2026-12-20.** This is the Audit delivery of
[project detail views, V6](../../report-detail-views.md#acceptance). Audit runs independently of the parallel Scan session. A separate [freshness proposal](#default-package-freshness)
changes collection for future runs.

| Branch | Base | Estimated counted files | Boundary |
| --- | --- | ---: | --- |
| `audit-view-foundation` | `stage` | 7 | Shared settings reader and offline presentation controls. Run the component tests. No product changes until adoption. |
| `audit-report-views` | `audit-view-foundation` | 26–30 | V6 plus A20.1–A20.10. Render recorded evidence, including missing freshness. Collection remains opt-in. |
| `audit-report-samples` | `audit-report-views` | 7 | Rebuild five application examples from the published JSON pairs after the Juice Shop walkthrough. |
| `audit-freshness-default` | Updated `stage` after Audit views | 12–18 | F1–F4. Default on for new assessments. Preserve offline and replay boundaries. |

Open the [interactive Juice Shop mockup](juice-shop-audit.html) beside the
[Code Scan comparison](../../report-shared-code-middleware/mockups/section-layouts.html).
The mockup demonstrates the design. This document governs generation, including requirements
that the mockup illustrates with links into the existing sample.

## 1. Decision and boundaries

A reader should be able to answer three questions from the opening screen. How many dependency
instances are affected? Which steps would address the most instances in the saved plan? What remains
open and why? Each answer must lead to its supporting records.

Use the [Zazzles HTML standard](../../../standards/html-reports.md) for **all newly rendered
Audit HTML**, including saved exports and comparison evidence. Replace the existing visual
design directly. There is no released HTML compatibility obligation. Do not build an old theme,
HTML importer, version switch, migration or fallback renderer. Archived files can stay as saved.

Preserve the contracts for [decision reporting](../13-agent-ready-output/09-decision-first-report.md),
[runtime evidence](../19f-lifecycle-reporting.md) and [comparison evidence](../18b-comparison-evidence.md).
For a given saved run, only presentation and metadata derived from the HTML may change. Keep findings, decisions, plan order,
advisory references, evidence digests, bundle verification, JSON, Markdown, Agent inputs and exit
semantics intact. Never recompute the audit or contact a provider to fill a display gap.

### Where the plan comes from

A [run with candidate evaluation](../../../../docs/audit/guides/recommendations.md#read-candidate-recommendations)
uses `--remediation-facts` to evaluate eligible releases. Audit saves its proposed changes and
evidence about installed dependencies in the same run as the HTML. The digest supplies the per-project actions
and projected counts. The plan describes what **Audit proposes**. It does not indicate that the
remediation agent or a human approved, applied or verified those changes.

A default run can include `remediation.json` with instance evidence alone. Never infer a plan from
the file's presence. [Regenerating the report](../../../../docs/audit/guides/saved-audits.md#replay-or-render-without-a-network)
uses saved records, without evaluating new candidates. Distinguish these states on the first screen.

| Saved evidence | What the reader sees |
| --- | --- |
| Candidates not evaluated | Show the current affected count and **Recommendations not evaluated**. Omit projected clears, remaining instances and plan links. Explain how to request candidate evaluation. |
| Partial evaluation with a recorded plan | Identify **Proposed remediation plan** before the projections, show the coverage limitation and make each assumption visible. Use the saved digest's counts. |
| Evaluation completed | Show the recorded proposal, including an explicit zero when the evidence establishes no additional clears. Keep any reasons for unresolved instances. |
| Expected records missing or unusable | Show the existing evidence notice and withhold unsupported projections. Preserve existing integrity and failure behavior. |

**Remaining after proposed changes** means dependency instances that would still be affected if all the proposed steps succeed.
Explain this in plain language beside the number. Label post-change observations separately and
only when verified comparison evidence exists.

## 2. Project choice and report family

Use the [shared resolver](../../report-detail-views.md#resolving-a-view) once per output.
Read the target application's `.zazzles/settings.yaml`, with a single value under `reports`.

```yaml
reports:
  default_view: rows
```

This is a fragment of the version 1 file. An absent setting selects `rows`. For a detached HTML
export with no application root, default to rows or accept explicit `--report-project DIR`.
A package subproject, saved evidence path, working directory and installer location cannot override
the application. Invalid explicit inputs fail before publication with the prior output intact.
Do not read settings for machine-only exports or write project settings from Audit.

Use the [shared view selector](../../report-detail-views.md#switching-views) across
**Proposed remediation plan**, **Needs a decision** and the three **All findings** indexes.
The mockup starts in rows for comparison. Generated reports open in the configured view
or rows by default. Expandable rows is the first control. All three views remain available. Share one set of accessible records.
Switching must retain the project, scope, phase, filtered instance or package links, active
index, pagination, selected record and return destination. Reopening restores the embedded
default. Name the group “View” for assistive technology. Show only the three button labels.
Keep the selector out of print and the script-free fallback.

| Value | Initial state | Inspection |
| --- | --- | --- |
| `cards` | Report cards open | Start with the proposed action or assessment, impact and limitations. Follow with the supporting paths, versions and sources. |
| `rows` | Expandable rows closed | Keep the identity, project, relevant status and impact visible. Open several rows independently to compare the underlying evidence. |
| `split` | Select the requested record or first match | Show a list and one full detail pane, position and Previous / Next. Stack on narrow screens with a return to selection. |

Keep aggregate facts, project summaries, coverage limits and provenance in the same place in
every view. Runtime and platform summaries use fixed grouped panels with native disclosures.
A single remaining result in split uses full width. No matches clears the selection and announces
the empty state. The comparison and lookup evidence pages have a fixed side-by-side or stacked
reading order. Reuse the same typography, mark, spacing, colors and evidence surfaces there.
Preserve their script-free, self-contained disclosure rules and exclude external links and controls
requiring scripts. Do not introduce an extra layout preference for these pages.

### Inspecting advisories in split view

Open [the split view example](juice-shop-audit.html?view=split#instance-c-4715cbcb8f).
The preview query is specific to the mockup. In generated reports the project setting supplies
the initial layout and the reader can switch it in the page.

- Use a compact selection list for **Needs a decision**, **Dependency instances**,
  **Affected packages** and **Security advisories**. Show identity, version and project
  scope where applicable. Omit severity badges from the list. Put a single overall badge
  beside the position and navigation in the selected detail header. Use the highest
  recorded severity for an instance or package and the advisory's own severity for an
  advisory. In the proposed change pane, show **Severity by instance** with four labelled
  counts, including zeros. Read the selected change's summary counts. Never assign one severity
  to the whole change or repeat its counts in the split list.
- Use the same installed location heading, package link, dark path block and plan coverage
  row for a decision and its matching instance. Keep **Why it remains**, **Next decision**
  and **Related evidence** visible in the decision pane. Place the raw evidence reference
  under **Decision evidence**. Link back to the exact instance. Preserve keyboard focus
  styling and selected state across sections.
- Open **Security advisories** by default in the selected decision, instance and package,
  including first load, a deep link, Previous or Next, a new selection and a single filtered
  result. Allow the reader to collapse it. Keep other disclosures independent. Preserve
  the existing defaults in cards and rows.
- Show each linked advisory's own severity, readable title and canonical ID, plus any recorded
  alias. Link to the full advisory record. Keep the title and severity visible there as well.
  Use the saved advisory index. Never substitute the package's highest severity for each advisory.
  Keep severity available in the single-result heading, cards, expandable rows and print.
  Include advisory severities in the underlying decision and instance records so each label
  remains available without scripts and when print suppresses the split pane.
- On narrow screens stack the detail below the list and provide **Back to list** with focus
  restored to the selected item. Preserve selection across paging and keep the selected row visible.
  With one match omit redundant list controls. With zero matches remove stale detail.

## 3. Page structure and behavior

1. **Header.** Use Scan's white header, green Z mark, embedded favicon, project and product names,
   revision when available, run time with zone and section anchors. Count the destination's unit.
   Offer [Previous report](../../report-shared-code-middleware/350-repair-impact.md#previous-report)
   only for a verified preceding Audit run of the same project and repository. Omit it for this fixture.
   The mockup's Published report link compares designs and is never a history link.
2. **Verdict.** Show affected dependency instances, projected clears, instances left open, actions likely
   to need refactoring and distinct advisory IDs. Link to the corresponding detail or filter.
   Include severity by production and development scope. Keep Audit severity names and visible text
   on badges. Reuse Scan's ink, green, muted surfaces, focus style and grid. Use the mockup's severity
   palette with contrast checked on hover and focus. Never translate severity to Scan outcomes.
3. **Coverage & limitations**. Use the [shared disclosure](../../../standards/html-reports.md#coverage-and-run-settings)
   immediately after severity and before the plan. Show which projects and scopes were assessed,
   candidate gaps, usage and test limits, archive inspection, package freshness and missing runtime
   observations. Keep the internal `run-conditions` decision section and its size and order tests.
   In the remediation overview show each project's manifest, affected count, planned effect
   and remainder. Link to its first saved step and any prerequisite. Explain incremental impact
   without ranking independent projects against each other. Keep limitations visible when collapsed.
   Keep release-age constraints visible where they affect a recommendation.
   With no plan, show affected counts and why projections are unavailable. Missing evidence is
   neither a zero nor evidence of a successful repair.
4. **Proposed remediation plan.** Preserve the digest order per project and its step numbers, identifiers, dependency,
   declared and installed versions, scope, usage, affected instances, proposal, target, standalone effect,
   additional clears, remaining instances, prerequisites and flags. Explain assumptions and code changes.
   Provide a roster of affected instances and links to the corresponding package records. Distinguish
   projected clears from all related records. Keep the complete digest accessible in Evidence.
5. **Needs a decision.** Preserve the digest's grouping and instance identities. Show reason, owning dependency
   or group, project, path and available next decision. Link to supporting package records. Multiple
   owners of one instance cannot inflate the total. Label rows and affected instances separately if they differ.
6. **All findings.** Identify the project, ecosystem, package and version. Show recorded
   paths, scope, severity, fix availability and restrictions, review decisions, related steps and
   linked advisories. Render a separate index with one destination per canonical advisory ID, source
   severity and attribution, available enrichment, affected records and a path back. Preserve conflicting
   source evidence and unknown states. Do not merge records by title or discard project-specific facts.
7. **Runtime & platform.** Show runtime family, declared constraint, resolved or inherited baseline,
   evidence location, support status, schedule date, target and conditional actions when recorded.
   Distinguish declarations from deployment observations. Keep an unsupported runtime visible even
   with no advisories. Keep service runtimes, images, base OS and stage aliases in **Services and images**.
   Neither section contributes to advisory totals.
8. **Evidence**. Start with [Run settings](juice-shop-audit.html#run-settings), linked from
   [Coverage & limitations](juice-shop-audit.html#coverage). Show recorded scope, command name,
   build and tool versions, timestamp, sources, metadata mode, cache age, timeout, candidate
   evaluation, minimum release age, freshness and archive inspection. The saved preview correctly
   shows freshness disabled even after the proposed default changes. Preserve sources, decision provenance,
   verification state and existing approved references. Render the needed evidence offline.
   Explain missing data at the affected decision. Keep technical identifiers copyable and wrapping.

### Proposed remediation plan

Give the plan a primary navigation link, a prominent link in **Remediation overview** and a
dedicated section ahead of the package inventory. Label the overview quantities **Affected dependency instances**,
**Covered by proposed plan**, **Remaining after proposed changes**, **Refactor likely** and
**Security advisories**. Identify the recorded project,
assumptions, coverage limits and proposed status. Show the number of rows separately from steps
that clear additional instances. Keep prerequisites, grouped attributions and decisions that lack
a selected target visible. Label a grouped attribution with its actual project and step number.

Use **Affected dependency instances** for the existing digest's affected installed copies.
An instance is one affected installation at a specific location in one project. Use **Instances**
in tables. Preserve the underlying copy IDs, JSON fields and digest credit rules. Explain the unit
in a keyboard-accessible disclosure. Four locations of glob 7.2.3 in the root project count as
four instances and one package-version record. **Security advisories** counts distinct canonical IDs.

In every view allow inspection of all of the following, including via stable step links.

| Detail | Display rule |
| --- | --- |
| What changes | Identify the dependency, versions or group, project and proposed action. When the plan supplies no target, say what decision is pending. |
| Why this step | Explain what the saved evaluation found and why this step is included. State missing rationale explicitly. |
| Impact | Show additional instances, related advisory IDs, remaining instances for the dependency and project total immediately after the step. Count related IDs once within the affected records of that step. They can occur elsewhere and are never a count of advisories resolved across the project. |
| Prerequisites and compatibility | Link the recorded runtime or earlier step. Distinguish declared requirements from the evaluation environment. Surface breaking changes and usage uncertainty. |
| Alternatives evaluated | Disclose available alternatives with their own assumptions and coverage. Never add alternative estimates to plan totals. |
| Still affected | Link each remaining instance by package and version to its reason. Link each instance back to every related plan step. |
| Saved assessment | Keep instance paths, the saved command or its absence, notes, flags, declarations, evidence references and IDs accessible without crowding the initial explanation. |

### Plan first, with every finding traceable

The [proposed plan](juice-shop-audit.html#actions) is the default working view. Show changes
that have a projected effect first. Place prerequisite checks above the list. Keep the saved
[dependency records](../../../../docs/audit/reference/rules/planning.md#digest-rows) intact.
In the reference run, 11 changes, two prerequisite checks, 34 attributions to grouped changes,
three replacement decisions and five no-change records reconcile to 55 rows. Preserve those
55 rows in an expandable evidence section, including the original step IDs. Do not label them
55 actions. Retain unknown or unclassified items for review.

#### Suggested remediation sequence

Place **Phase 0 — Runtime prerequisites** in a single green disclosure above phases 1–3.
Use a white circle for the zero, one **Check runtime** label and one chevron. Green identifies
the banner as part of the plan. Show the status of each relevant runtime in the collapsed
banner with a visible scope, a colored dot and a text label. Keep labels legible in print and
without color. Use the saved assessment as of the run date, including any recorded support
end date. Never recalculate lifecycle status when someone opens the report.

| Evidence for the indicated scope | Badge | Meaning |
| --- | --- | --- |
| `supported` | Green **Supported** | The recorded version was within support. Check target compatibility separately. |
| `ending` | Amber **Support ending** | Show the recorded support deadline and plan the transition. |
| `eol` | Red **End of life** | Prioritize an upgrade for a confirmed unsupported runtime before dependent work. |
| `unknown`, missing lifecycle evidence or an unverified environment | Gray **Verification required** | Identify the missing evidence and what the remediation agent must verify. |

Keep a declaration, an observed version and a plan target distinct. Show only applicable
badges. A supported declaration cannot establish deployment support. When projects or
environments differ, identify each affected scope and retain every distinct status, including
any **End of life** warning. Combine identical checks only when the scopes remain clear.
Stack the indicators on narrow screens. Preserve Phase 0 when runtime evidence exists even
with zero package changes. Checks add no findings, package changes or projected clears.

In [the Juice Shop plan](juice-shop-audit.html#actions), show **Declared Node.js 22.0.0**
with **Support ending** and **Deployed version** with **Verification required**. Summarize
the shared Node.js 24.x plan target once for Root and Frontend. Expand to show the recorded
30 April 2027 baseline support deadline, verification guidance for development, CI and
production, and both projects' step 1 records. Preserve the [Root](juice-shop-audit.html#act-0-1)
and [Frontend](juice-shop-audit.html#act-1-1) anchors, each baseline, target, declaration
source and evidence link. Root declares the baseline and Frontend inherits it. When targets
differ, summarize the number of project checks and show their distinct targets inside.
Use native keyboard disclosure with visible focus and expose both records in print.

Runtime verification is the first remediation task. Follow the [runtime workflow](../../../../agent/assets/remediate/references/runtimes.md).
Preserve the original baseline. Show an upgrade first when required by the recorded evidence.
Where a measured supported runtime satisfies the target but the declared minimum is stale,
distinguish updating the floor from upgrading the runtime. If the installed version is unknown,
ask for verification in the handoff and hold dependent work. In this sample 22.0.0 is a declaration,
24.x is the evaluation target and the deployed version is unknown. Audit makes no changes.

Label the three cards **Suggested remediation sequence**. The phase numbers indicate a suggested
order for review. The remediation agent confirms the actual order and dependencies. Keep saved
step numbers scoped to their projects and independent of these presentation numbers.

| Phase | Root application | Frontend | Instances covered | Refactor likely |
| --- | --- | --- | ---: | ---: |
| 1 · Lockfile refresh | Step 2 covers 18 | Step 2 covers 3 | 21 | 0 |
| 2 · Dependency upgrades | Steps 11–17 cover 7 | — | 7 | 6 |
| 3 · Grouped overrides | Step 18 covers 18 | Step 9 covers 4 | 22 | 2 |

Use an ordered list with green numbered circles and two subtle decorative arrows. Point right
between horizontal cards and down when stacked. Preserve order and text labels without color
or arrows. Each card filters to its own changes. Keep **Needs a decision** as a distinct,
unnumbered amber panel beside the list or below it on narrow screens. Leave a gap and divider,
without an incoming arrow. Link directly to the seven remaining instances. They may need review
before or during any phase. Keep these decisions outside the proposed sequence.

Group by recorded action type. Show prerequisites, version boundaries, related changes and
refactor signals. These are navigation aids. Preserve saved order within each project. Audit
uses no decision model for this work. It cannot infer effort, safety or acceptance from a
version number. The remediation agent assesses complexity, sequences interdependent changes
and decides on upgrades, removal, replacement and refactoring after inspecting application use.

- Each group filters the plan to its changes. Show the active filter and a reset. A lockfile
  refresh updates versions within declared ranges. Nest the 14 refresh and 20 override attributions
  under their four owning steps. Keep replacement decisions reachable from the cases they affect.
- Use the Scan-style expandable row with change, project, step, scope, Critical, High, Moderate,
  Low, Impact and Compatibility. Count the highest recorded severity per credited instance.
  A single field may describe multiple scopes. **View N instances** filters by exact instance IDs,
  including for repeated package versions. Never use all reachable dependencies as projected clears.
- **Needs a decision** lists seven distinct production instances including three critical ones.
  The remaining summary card links here. Only an explicitly recorded deferral can be called
  **Deferred**. Keep proposal coverage, agent decisions and verified outcomes separate.
- **All findings** starts with the 57 installed instances, linked to each owning action or decision.
  The other indexes group by package-version record (53) and advisory ID (145). The same advisory
  may apply to covered and remaining instances. Four IDs in this fixture have mixed coverage.
  Show numerator and denominator with links to the affected locations. Without scripts make all
  indexes reachable. If there is no proposal, lead with the findings and indicate unassessed coverage.

### Package maintenance

Surface [maintenance evidence](../../../../docs/audit/reference/rules/maintenance.md#dependency-maintenance)
next to plan groups. **No release in 365 days** uses the saved `no_recent_release` flag at audit
time, including prereleases as activity. Show last published date, version and scope when available.
Keep this separate from locked-version age, update availability, deprecation, archived status and
advisory severity. A gap in publishing does not prove that a library is unmaintained. Show an
explicit status only when the source establishes it. Never infer a replacement or increment
advisory counts. Link affected items to the appropriate project and version.

Both Juice Shop captures omitted package freshness. Show **Not assessed** for release activity.
The plan fixture has four installed-version deprecation notices across three versions, including
eslint in both projects. Keep those notices visible independently. Test the positive, negative,
boundary and missing cases with saved maintenance fixtures. No registry lookups during rendering.

### Default package freshness

**Proposed collection change.** Today [the CLI](../../../../audit/cli/freshness.go) defaults to
disabled. Change the effective default for new `audit run` and external-file `audit ingest --target`
assessments. Keep the existing flag for scripts. The report must always explain whether the check
ran, the scope, how many packages could be assessed and the reasons for gaps. Keep the
[network disclosure](../../../../docs/audit/advisory-sources.md#optional-npm-package-metadata)
and help text explicit about requests for eligible public package names.

| Context | Required behavior |
| --- | --- |
| New assessment, default or `--package-freshness=true` | Evaluate scoped direct npm and pnpm dependencies even with zero advisories or no candidate assessment. Use the existing registry client and cache. Preserve separate runtime reporting in other ecosystems. |
| `--package-freshness-include NAME` | Add named eligible transitive dependencies. Accept the flag without the old explicit enable switch. Keep transitive expansion bounded to the requested names. |
| `--package-freshness=false` | Allow restricted environments or time-sensitive jobs to skip this work independently of other enrichment. Mark disabled explicitly. Reject simultaneous include requests before writing. |
| `--offline` | Keep the assessment enabled with eligible local and cached metadata only. With `--no-cache` use only local evidence. A missing last publication means activity is unknown. Do not imply that the target's native audit tool is offline. |
| Private, local or unverified provenance | Retain public-registry checks. Never send these names for freshness. Explain unavailable evidence. Keep skipped, failed and incomplete states distinct from evidence of inactivity. |
| `report`, `ingest --raw`, comparison and replay | Honor the saved assessment, effective options, time and integrity checks. Do not look up fresh metadata, change past results or apply today's defaults to a saved bundle. Preserve the existing scope of `enrich`. |

A normal run can incur additional registry traffic and latency even without package advisories.
Keep deduplication across projects and candidate capture, bounded concurrency, shared caching
and existing timeouts. Expose incomplete coverage when metadata cannot be obtained. Keep
maintenance informational and independent of `--fail-on`, advisory counts and remediation credit.
Do not enable candidate evaluation or a decision model as a side effect.

**Implementation checks** for the second branch follow. Use fake transports and saved fixtures.

- **F1.** Update default binding, validation and help in `audit/cli/freshness.go`. Exercise run,
  external ingest, explicit on and off, named includes and conflicting flags. Revise the old
  opt-in assertion in `TestFreshnessRunReplay`. Check `run_record.go` stores the effective value
  and sorted include list and that reissued arguments preserve an explicit opt-out.
- **F2.** Verify one lookup per eligible name across projects and candidates. Test private and
  unknown provenance, offline cache hit and miss, no-cache, timeout and partial results. Record
  request counts and elapsed time for cold and warm caches without live registry calls.
- **F3.** Preserve `TestMaintenanceRuntimeRowsPythonPHP`, saved-bundle replay and zero-advisory
  reporting. Exercise saved opt-in and opt-out bundles with a transport that rejects any request.
  Verify unchanged coverage and exit behavior for the same advisory input.
- **F4.** Update help, [maintenance guidance](../../../../docs/audit/guides/maintenance.md),
  [command reference](../../../../docs/audit/reference/commands.md), network disclosure and sample
  generation instructions. Verify a newly generated fixture and both unassessed Juice Shop samples.
  Run `go test -count=1 ./audit/cli ./audit/internal/freshness ./audit/internal/report`.

### Why an instance remains

Use the digest's final per-instance disposition after grouped and individual actions. The intermediate
candidate list may still contain instances that a later step clears. Never count that list directly.
**A major upgrade does not automatically leave an instance affected.** A selected upgrade can clear one
instance while another still needs work. Treat compatibility risk and projected coverage independently.
Follow the existing [planning rules](../../../../docs/audit/reference/rules/planning.md#change-size-and-refactors).

Summarize distinct instances by the recorded primary reason and allow filtering by reason. Preserve
contributing constraints and alternatives in the disclosure. Give every row a plain-language
**Why it remains**, **Next decision**, related plan steps, affected path, scope and evidence.
A shared instance has one destination. For blocked, incomplete or unknown cases, explain the recorded
blocker or missing evidence without inventing a replacement, an upgrade or a mandatory refactor.

| Example from the saved digest | Explanation and next decision |
| --- | --- |
| Replacement needed · 4 | Audit found no eligible clearing release for marsdb, hbs, notevil or elliptic. Evaluate substitutes and the affected callers. Retain the recorded deprecation for notevil. |
| Further parent upgrade · 2 | The express-jwt 6.1.2 proposal leaves jsonwebtoken 0.1.0 and jws 0.2.6. Show the recorded 7.7.8 parent option and each separate override alternative for review. No credit for unselected options. |
| Resolution unverified · 1 | For lodash 2.4.2 under sanitize-html, npm resolution still needs verification. Review the resulting lockfile before claiming the instance clears. |

### Refactor responsibility and verification

**Audit Go code** renders saved action flags, grouped membership and the existing recommendation.
Use **Refactor likely** for the summary card, plan filter, row badges and group totals.
Count distinct owning plan rows by project and stable row ID. Include a selected action flagged
for code changes or refactoring and any selected group containing at least one member with
`refactor_required`. Match the actual selected target and installed location. Count a group once
regardless of how many members are flagged. Exclude attribution rows and unselected alternatives.
The summary resets earlier plan filters and shows all eight flagged rows together. List flagged members in each group.

The risk label is a forecast. In the handoff panel explain that the remediation agent must
review compatibility, plan the refactor and check test coverage. If the agent confirms the need,
the implementation work record can say **Refactor required**. Reserve **Refactor verified**
for recorded successful verification. Never derive either status from the Audit estimate.
Describe possible follow-up work conditionally.
Audit never creates specifications, inspects test sufficiency, authors or runs application tests,
or asserts that a change has passed. Report absent verification as unassessed. Keep application-specific test design and migration advice out of the Go renderer.

**The remediation agent** owns the [target specification](../../../../docs/agent/installing.md#keep-refactor-specifications-in-the-target)
and [verification workflow](../../../../agent/assets/remediate/references/migration.md#verify-the-refactor).
Before refactoring, document the intended migration, affected callers, behavior to preserve,
intentional changes, rollback and test plan under the target's `.zazzles/specs/`. Index and link
the independently reviewed revision. Map each caller group to tests of expected behavior, failures
and boundary cases. Establish a baseline and fill coverage gaps before changing implementation.
Repeat the relevant tests after migration, check the resolved versions, and record evidence and
any gaps. Keep the work open until verified. A projection never closes a remediation item.
This reporting change consumes existing evidence without changing the Agent or its data contract.

## 4. Navigation and output integrity

- Provide local search, project, scope and relevant type or severity controls. Combine filters on
  the same related record, including when an advisory spans projects. Preserve existing sort controls
  and use stable identity for deep links. Sorting changes presentation only. Keep the saved step visible.
- A link from a step filters instances by their saved IDs. Show the originating step, matching
  records out of the total, **Clear filter** and **Return**. Restore focus to the originating step.
  Apply the same scoped controls to the saved ledger's grouped package links. Include project
  names in instance links so identical paths in different projects remain distinguishable.
  A package link reveals the requested advisory even if an old filter hides it. Announce changes.
- Apply the [shared controls](../../report-detail-views.md#shared-presentation) to all five lists.
  Support keyboard activation, independent disclosure, open or close all for cards and rows,
  visible focus, labelled stacked values and single-result behavior. Page size is presentation only.
  Without scripts use real anchors, readable rosters and native disclosures for all records.
- Print active criteria and every matching record once, including closed rows and matches beyond
  the current page. Keep filter membership separate from pagination. Suppress duplicate split panes,
  controls and out-of-scope rows. Keep the saved ledger available on screen. Exclude its
  duplicate action bodies from print. An empty filter prints its explanation and zero records.
- Render from typed saved inputs. Escape text, validate references and respect redaction even in
  collapsed, print and script data. Embed resources with the existing script hash policy. No remote
  assets or project reads for displaying details. Use compact digest summaries before rich details
  to preserve first-screen budgets. Link to one evidence body per record and enhance in place.
  Avoid copying a dependency tree or an advisory body into every action.

## 5. Fixture and owner walkthrough

Use the [published report](../../../../docs/samples/dependency-audit/juice-shop/report.html),
[findings](../../../../docs/samples/dependency-audit/juice-shop/findings.json) and
[remediation plan](../../../../docs/samples/dependency-audit/juice-shop/remediation.json) from
11 December 2026 at 11:32 UTC, revision `bbcf269`. Preserve these relative paths when sharing
the mockup with its comparison links. The mockup itself opens offline. Do not mix in another
run, derive live support claims or use the historical HTML as a renderer input.

| Saved quantity | Expected result |
| --- | --- |
| Affected dependency instances | 57 total, 40 production and 17 development. Severity totals are 9 critical, 28 high, 19 moderate and 1 low. |
| Plan | 55 action rows, 11 steps with additional clears, 50 instances projected to clear and 7 remaining. Eight rows are labelled Refactor likely. |
| Root application | 38 actions, 49 affected instances, 43 projected clears and 6 remaining |
| Frontend | 17 actions, 8 affected instances, 7 projected clears and 1 remaining |
| Package and advisory units | 53 package-version records, 145 distinct advisory IDs, 154 advisory ID sets and 185 occurrences. These counts overlap. |
| Other evidence | Two Node.js plan baselines, one database service and 11 image declarations. The saved plan lacks a separate runtime inventory. |

In each layout follow **Lockfile refresh → Root step 2 → View 18 instances**. Verify the
18 of 57 filtered installations across 17 package records, including 2 critical, 13 high,
3 moderate and 0 low. In split view check the same breakdown in the change pane. Select
Frontend step 2 and confirm 1 critical, 0 high, 2 moderate and 0 low. Follow an advisory and return. Clear the filter to restore all 57.
Open **Refactor likely** for eight actions. Check the runtime prerequisite before interpreting
the projections. The saved Node.js 22.0.0 baseline and 24.x plan assumption describe this run only.
Use separate saved fixtures for complete lifecycle evidence, no candidates and no advisories.

Open [root step 12](juice-shop-audit.html#act-0-12) in each layout. Inspect the express-jwt
upgrade, the sample agent handoff and both remaining instances. Follow the links in both directions.
The six major upgrade rows and two grouped override rows with flagged members make eight plan
rows requiring refactor planning in this example. Open the upgrade group for seven changes. The global
**Refactor likely** card restores all eight flagged rows.
Verify the grouped links also reach the correct override sets, root #18 and frontend #9.

## 6. Implementation and verification

Implement V6 independently. The parallel [V1–V5](../../report-detail-views.md#acceptance) session owns
Scan, the logging consumer and the installer. Reconcile shared packages at integration and verify
both products and the installed settings together before recommending an owner setting change.

Write failing tests first. Use the [implementation plan](../../../project/implementation-plan.md)
and the following sequence in the Audit reporting layer.

| Step | Paths and deliverable |
| --- | --- |
| 1. Resolve | Trace `audit/cli/{main,run,ingest,manifest,enrich,report,evidence_output}.go`. Pass the shared `internal/projectsettings` value through `renderAt` to `WriteHTMLEvidence`. Keep detached replay independent of the original checkout. |
| 2. Map | In `audit/internal/report/html.go` and adjacent view helpers, map existing digest, findings and evidence records to stable anchors, related IDs and display values. Test units and missing states before markup. |
| 3. Render | In `audit/internal/report/{report.html,report-sort.js}` reuse `internal/reportview` components, with Audit-specific fields and labels. Preserve the decision-first source order and existing artifact budgets. |
| 4. Compare | Trace `audit/cli/{compare,compare_evidence}.go` and update `audit/internal/report/{comparison_evidence.go,comparison_evidence.html}` with the shared static treatment. Preserve evidence parity and disclosure limits. |
| 5. Document | Update [Audit guidance](../../../../docs/audit/README.md), [results](../../../../docs/audit/guides/results.md) and [runtime guidance](../../../../docs/audit/how-it-works.md#runtime-lifecycle). Include generated examples and test evidence in the PR. |

| Gate | Verification |
| --- | --- |
| A20.1 | Add `TestAuditReportViewParity` for the V6 target matrix, detached output, regeneration, invalid settings and an unrelated working directory. Verify the embedded default, one working selector, a single copy of the evidence and unchanged non-HTML artifacts. |
| A20.2 | Add `TestAuditReportCountingUnits` for the fixture above, shared owners, repeated IDs, multiple versions, no plan, no findings and runtime-only evidence. Run `TestReportTableMatchesRecords` and `TestLifecycleReplay`. |
| A20.3 | Keep `TestReportFirstScreenOrderAndBudget`, `TestFirstScreenBudgetRejectsRowDetail`, `TestReportFirstScreenWithoutScript`, `TestReportRendersOnce` and `TestReportSizeBudget` effective. Measure bytes for each starting view on identical inputs. Retain the first-screen limits, 1,200,000-byte size fixture cap and negative control. |
| A20.4 | Run `TestEvidenceParityAndDisclosure` and `TestComparisonEvidenceParityAndDisclosure`. Check escaping, local references, redaction and offline resources. Verify comparison output contains no scripts or external URLs. |
| A20.5 | Exercise five lists × three views and the [switching checks](../../report-detail-views.md#switching-checks) in a browser. In split view compare hbs in both sections and verify the mixed severities for handlebars. Print handlebars before and after filtering to one instance. Expect Critical, Critical and Moderate both times. Verify each proposed change’s four counts against its summary. Keep the split list free of severity badges. Verify both crypto-js advisories open after navigation and filtering to one instance. Verify manual collapse, linked records and unchanged row and card defaults. Check links, keyboard, 320 px through desktop, 200% zoom, hover contrast, print, disabled scripts, one and zero matches, filtered paging and return focus. Include screenshots and reproducible steps. |
| A20.6 | Add `TestAuditProposedPlanDetails` for full and partial major-upgrade coverage, grouped overrides, unselected alternatives, missing reasons and agent ownership. Assert 4 + 2 + 1 distinct remaining instances in the fixture, stable back-links and no application writes. |
| A20.7 | Add `TestAuditPlanPhases`. Reconcile 55 rows, 11 steps with additional coverage, 50 covered instances and eight distinct refactor rows. Check project-specific links, groups, filtering, multiple flagged members in one group, a flagged alternative only, a missing plan and totals with scripts off. |
| A20.8 | Verify four mixed advisory IDs, exact backlinks for each location, seven distinct decisions and four version deprecations. Test the 365-day boundary, prereleases, missing metadata and a recent upstream release with an old locked version. Keep maintenance outside advisory counts. |
| A20.9 | Verify one Phase 0 disclosure with both Juice Shop badges visible before expansion, Enter to open and Space to close. Test all four statuses, mixed scopes, both project anchors, shared and different targets, narrow screens, no scripts and print. Verify phases 1–3, two arrows, a separate unnumbered decision link and filters for 2, 7 and 2 changes. Confirm the total stays at 11. |
| A20.10 | Check summary placement of Coverage & limitations and Evidence → Run settings, safe saved values, unknown versus disabled states and reciprocal links. Confirm the same controls in Scan and Audit. Test runtime upgrade required, stale floor only and unverified deployment. |

Run `go test -count=1 ./audit/cli ./audit/internal/report` and the shared component tests.
Record fixture identities, commands, results and any unverified cases. A successful mockup review
does not satisfy V6. Verify the generated reports against the same evidence before claiming parity.

See the [verification record](verification.md) for the observed results and open integration checks.

## Implementation And Review Change Log

### 2026-12-20 — Layout labels and sample reports

**Source.** Owner request to simplify the selector and refresh the five application examples.

**Changed sections.** Branch table and shared view selector.

**Rationale and summary.** Keep an accessible name without repeating it on screen.
Separate the sample refresh so reviewers can compare the original evidence.

**Verification impact.** Check Juice Shop first and compare the other four reports against
their own saved inputs. Check Agent intake and avoid any change to its machine contract.

### 2026-12-20 08:00 EST — Independent Audit delivery

**Source.** Owner direction to run Audit and Scan concurrently.

**Changed sections.** The branch table and [implementation sequence](#6-implementation-and-verification).

**Rationale and summary.** Shared code is absent from the integration base. Isolate the minimum
reader and controls in a lower branch and keep Audit adoption in its own review.

**Verification impact.** Run fixture and browser checks independently. Cross-product and installer
parity require the parallel changes at integration.

### 2026-12-20 — Package recommendations and decision details

**Source.** Owner walkthrough of Symfony, Capital, ThreatByte and the Next.js plan.

**Changed sections.** Plan workflow, evidence and decisions. Use the same runtime panel,
three phase cards and independent decision panel for saved package recommendations.
Use ecosystem terminology. Keep unverified package candidates separate from installation
projections. Expose the specific question, options and recorded blockers on decision cards.

**Verification impact.** Exercise Composer actions and pinned Python recommendations,
including a controlled run with remediation enabled and byte-identical offline rendering.
Preserve saved version values for the public pairs when an exact controller action provides them.

## Owner walkthrough — investigation and decisions

Keep **Needs a decision** as the inclusive list. Label an unresolved unknown package
assessment **Needs investigation**. Preserve its specific search reason and identify the
next check. Keep a completed search with no eligible release distinct. A blocked plan
shows the recorded constraints and available options. Neither case implies a refactor.
Explain installation and runtime gaps in everyday language, including declared images,
recommendations and unverified deployments. Preserve machine fields and digest text.

The Capital fixture test initially failed on the unclear coverage labels and missing
search reason. The revised renderer uses the existing companion result and passes
with the original findings and companion. The agent guide maps these labels to JSON.

## Additional sample evidence and opening view

| Branch | Base | Estimated files | Acceptance |
| --- | --- | ---: | --- |
| audit-sample-evidence | audit-example-catalog | 30–38 | Show both verified December 12 baseline pairs with their scope. Provide readable JSON views and unchanged downloads for all seven apps. |
| audit-rows-default | audit-sample-evidence | 14–25 | Put Expandable rows first and use it without an explicit preference. Keep cards and split as overrides and regenerate all examples. |

Preserve the project-home links and label the GraphQL projection explicitly. Verify the
companion hash and round-trip each indented view. No production replay checks change.
