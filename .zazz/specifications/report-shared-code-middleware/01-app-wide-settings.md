# 01 · Show where settings in the scanned application apply

Shared code in Code Scan results · A and B · 2026-12-16. The project owner is the deliverable
owner. One tracked contract, one future draft from `report-settings` to `stage`, human merge
only. Lead with bounded contributors, local series log, no tracker.

## 0. Capability

### Why we need this

Code Scan already reads settings in the application being scanned. In a saved Symfony
report, four settings appear under `ANY /admin` because the scanner needed a route to
attach them to. A reader could easily assume that changing the admin page would fix them.
The repair Agent gets a location but loses the scope. The missing fact is which part of
the application each setting applies to.

For example, a project option in `config/packages/framework.yaml` belongs with application
settings. A directory listing enabled only at `USE /ftp` belongs with that route.
Keep the original configuration and its decision intact. This step adds no checks and
requires no new YAML file. See [how settings reach the packet](research-scan-data.md#a-setting).

### What changes

Separate settings that span a deployment, project or group from settings belonging to one entry.
A reader sees “Settings · 4” before routes in the Symfony example. The carrier
`ANY /admin` links to the section and loses no evidence. A single registered directory
listing remains at `USE /ftp`. The Agent reader accepts the scope. Packet display waits for 05.

### Review model

A sibling against `stage`. It can land before the other sibling. This change can be reviewed without introducing lexical function data or replacing shared-code navigation.
Use the assigned sibling worktree for the whole lane. See [branch ownership](README.md#pull-requests)
for the sequence diagram, bases, estimates and propagation rules. Reconcile common schema and fixture paths before the second sibling lands.

## 1. Required reading

Read this file through section 13. Use [delivery order](README.md#delivery-order),
[implementation gates](README.md#implementation-gates) for the linked orientation, standards
and repository checks, [performance](00-performance.md#7-test-strategy), [saved results](../../architecture/saved-results.md#the-two-readers)
and [research](research-scan-data.md#1-where-does-each-fact-go).
Check [the index](../../standards/index.yaml) again against section 3 before editing.
Prior contracts · No preceding implementation.
Read [adapter tenets](../../standards/analyzers.md#tenets).
Read [scope JSON](design.md#21-settings-and-applications), [validation](design.md#25-identity-validation-and-compatibility)
and [configuration evidence](../../../docs/scan/analysis/configuration.md#evidence).
Inspect `wireConfiguration` in `scan/internal/judge/configuration.go` without changing it.
Use section 3 for the source entry points and section 7 for existing examples.

## 2. Invariants and cross-branch contract

Preserve each entry, use, invocation and finding ID, raw status, judgment, evidence, fold,
strategy and exact model request. Preserve verification per item. No paid calls, new detection,
manifest keys or changes to comparison identity. Work IDs are stable on identical input bytes.
Add `uses[].setting_scope` and optional `applications` per design 2.1. The existing
`configuration.scope` and completeness scope remain byte-identical. Step 03 consumes the
setting partition. Rule 1, native v4/p7 and packet v1 remain in effect.

## 3. Scope

**Approved shape** · Only this step's row of the [slice table](README.md#pull-requests).
No other branch's implementation belongs here. Paths below are relative to the repository
root. `A` means `scan/internal/analysis`, `R` means `scan/internal/report`, `C` means
`agent/internal/codescan`. Braces enumerate files. Change the listed paths, their explicitly scoped fixtures and the
unlisted files that the [file-list rule](README.md#implementation-gates) admits, each with
one line of why. M means modify and N means new.

| Change | Files | Purpose |
| --- | --- | --- |
| M | `scan/internal/langjs/configuration.go` and `scan/internal/langphp/{configuration,configuration_deploy,configuration_symfony,configuration_cookies,configuration_schedule}.go` | Attach provenance while registration, mapping and root are known. |
| M | `scan/internal/langjs/configuration_express_test.go`, `scan/internal/langphp/{configuration,symfony_config}_test.go` | The producers get one more argument. Their tests assert the scope they pass. |
| M | `.zazz/architecture/saved-results.md` | List the two saved fields and both readers. |
| M | `A/{analysis,report_entries}.go`, `scan/internal/parse/assemble.go` | Add fields, merge and filter membership with the catalog. |
| N | `A/{setting_scope,setting_scope_test}.go`, `C/{wire_setting_scope,setting_scope_test}.go` | Validate scope and partition settings. |
| M | `C/{wire_descriptor,wire_native}.go` | Read existing raw scope without changing claim descriptors; native presence of the new field. |
| M | `A/configuration.go` | The configuration facts carry the scope their producer passes. |
| N | `A/setting_scope_readers_test.go` | Both readers agree on every saved scope. |
| M | `A/saved_registered_kinds_test.go`, `C/registered_kinds_test.go` | The new saved kinds enter the registered tables. |
| M | `R/{review.go,html.go,report.html,report-sort.js,text.go,shared_code.go}` | First section, correct links, filters and retained entry details. |
| N | `R/{settings,settings_test}.go`, `scan/cli/setting_scope_test.go`, `agent/cli/scan_setting_scope_test.go` | Projection and consumer checks. |
| M | `docs/scan/interpreting-results.md` | Explain carriers, qualifiers and uncertainty, and “Where each problem is shown” as true after 01. |
| M | `docs/scan/{README,glossary}.md` | Link “Where each problem is shown” from “Read and use the result”, the Settings section and the glossary. |
| M | `A/{saved.go,saved_wire.go,saved_schema_test.go}`, `C/{wire_scan.go,wire_report.go,wire_shape_test.go}` | Native presence, reference accounting, schema and independent Agent validation. |
| M | `docs/scan/schema/zazzles.scan.findings.v4.schema.json`, `docs/scan/findings-schema.md` | Optional fields, version conditions and legacy examples. |
| M | `scan/cli/{shared_code_test.go,architecture_baseline_test.go,shared_helper_test.go,strategy_test.go}`, `scan/internal/judge/outbound_components_test.go` | Isolate additive bytes and keep old controls. Only affected captures in `scan/cli/testdata/{shared-code-capture/,strategy-capture/,architecture-baseline.json}` may change. |

**Excluded** · Function extraction, middleware, new rules, SARIF regrouping and packet fields. No unrelated cleanup or refresh of published samples.

## 4. Decisions

- **The producer that read a setting sets its kind.** It knows what it read. Common code never
  maps a scope text to a kind: a directory named `prod` would become an environment. Example ·
  the reader of a project options file passes `application`. The reader of a directory listing
  at one mount passes `entry`. These producers exist today and this step adds no reader and no
  framework name. A setting of a framework that no reader knows is not recorded by this step
  ([09](09-security-headers.md#settings-of-frameworks-no-reader-knows)).
- Scope is a separate sibling of configuration. For example `{"kind":"application","application_id":"app:v1:…" }`
  qualifies the deployment item, while `{"kind":"entry","entry_ids":["e2"]}` names one registration.
  Changing the judged object would invalidate replay.
- Carry `setting_scope.qualifier` only for a more specific producer qualifier per design 2.1.
  Symfony `emitCookie` writes raw `project` even under `when@prod`. Use `settingScope` evidence
  for the environment. In Express require proven reach for a broad session registration.
  Preserve a scoped mount as such or show unknown. The raw cookie label alone is insufficient.
- Attach application membership only at a proven boundary. Normalize root-relative slash
  paths and reject traversal. Two known projects get two rosters. An ambiguous root has
  no ID. Never assign every entry to the first project found.
- Preserve single mounts, broad settings and unknown scope separately. A known prefix group
  may have no enumerable members. For selection, intersect a known roster with present IDs.
  Omit a group roster reduced below two and retain the group qualifier. Never narrow its kind.
  If selection drops the record's carrier, respect `SelectEntries`. Never recreate the use
  on a remaining entry. Qualify an empty settings section in a filtered scan.
- **The settings part takes the look of the owner's mock-up, kept in the lead's record** ([design](design.md#first-screen-and-order)):
  heading and muted line, white panels with a thin border, status chips as tinted pills. Use
  the report's base variables. A new color becomes a variable in `:root`. There is one palette.
  It uses the entries column header on the shared grid of eight columns: Reach, Setting,
  Where, Findings, Review, Protected, Entries behind it, Status. Only “Entries behind it” is
  new: “34 entries of the application”, the group's member count, or “not recorded”.
- Unknown settings remain in a labelled subsection so an incidental entry does not inherit
  the finding. Deduplicate by setting coordinates, primary type and effective target. Retain
  every check, status and per-use claim behind the one setting, including folded members.

## 5. Agent implementation rules

Work from the verified repository root. Read `AGENTS.md` and apply `spec-driven`. Use the
[series gates](README.md#implementation-gates) for checks, scope, tracking and base pinning.
Check the account before a scoped green commit. Only publish a draft with owner permission.
Never merge into integration or force-push. Only the owner accepts contract or review changes.

| Assignment | Ownership and return |
| --- | --- |
| Lead | Contract, shared files, ordered integration, local log and final commands |
| Contributor, if used | Settings view and its tests after the lead fixes the scope shape. Return paths, results and risks before integration. |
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
| 01.1 | Project, deployment, environment and session-cookie settings appear once before routes. A mapped directory or prefix is qualified. One explicit mount stays local. | `TestSettingScopeJourney` |
| 01.2 | Four broad settings leave the carrier route. It links back. Two projects have disjoint lists. A setting on two entries appears once with both IDs. | `TestSettingsHomes` and Example 4 check |
| 01.3 | Missing and empty legacy scope, unresolved mapping and contradictory evidence show unknown. Empty report distinguishes no settings. A partial selection cannot narrow a group. Removing its carrier drops the original use without reassignment. | `TestSettingsCompatibility` |
| 01.4 | Both readers reject invalid kinds, duplicate or cross-project members, a scope on a non-setting, wrong single owner, bad app digest and null arrays. Old and new reports produce valid v1 packets. | `TestSettingScopeReaders`, `TestScanSettingScope` |
| 01.5 | Identical IDs, requests, statuses and existing fold membership. No setting repeated in a legacy shared-place row as a second full finding. | `TestSettingScopeParity` and `TestSettingsHomes` |
| 01.6 | Every color that the settings part uses is a variable declared in `:root` of `report.html`. No rule of the settings part writes a color value itself. The part opens with a heading and one muted line, and its status chips are tinted pills. | `TestSettingsPalette` in `R/settings_test.go` |
| 01.7 | The settings part has eight columns in this order under the entries column header: Reach, Setting, Where, Findings, Review, Protected, Entries behind it, Status. “Entries behind it” shows the member count of an application, the member count of a group, and “not recorded” for a missing or empty roster. HTML and text agree. | `TestSettingsColumns` in `R/settings_test.go` |
| 01.D | A reader can explain the difference between an application setting, a qualified group and one mount, including the filtered case. | [User guide walkthrough](README.md#user-guide-walkthrough) 01 |
| 01.P | Paired costs and improvement review for section 7 recorded. | [00 checks P1–P6](00-performance.md#6-acceptance-criteria) |
| 01.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) and `git diff --stat "$BASE" HEAD` |

## 7. Test strategy

**User guide walkthrough 01.** In the results guide, explain why Code Scan reports a setting
from the application and why its carrier route can be incidental. Follow the deployment and
mount examples from 01.1 and the filtered selection in 01.3. Distinguish application files
from the scanner's own options. Add “Where each problem is shown” to the results guide with
what is true after 01: a setting for an application or a group is shown in the settings
part, a setting of one mount stays at that route, and every other record stays at its entry.
Link it from the Code Scan guide's “Read and use the result”, its Settings section and the
glossary.
Record the [public guide check](README.md#user-guide-walkthrough) before sign-off.

Reuse `TestSymfonyConfiguration` and `TestDeployConfiguration` in `scan/internal/langphp`.
Create two unrelated synthetic projects, a deployment job, directory, session option in a
registration, an entry mount and a conflicting mapping. Round-trip two differently qualified cookies, one under `when@prod`,
and a prefix-limited session in `TestSettingScopeJourney`. Assert separate headings, unchanged
judged configuration and rejection of empty, duplicate-raw or invalid qualifiers by both readers. Exercise `emitConfig` when no
carrier exists. Repeat the journey with a function entry and with a route known only by its form as
the first available carrier. The scope must not depend on the kind of the carrier. Preserve the old gap, never invent a use. Include a broad setting with a
carrier outside the known application. Assert app links by membership, keeping a generic
link for unknown ownership. Test text and HTML, including script off and hostile scope labels.

In `TestSettingsCompatibility` let a deployment setting ride A and also apply to B.
Select A alone, then B alone. With A present retain the broad scope. With only B,
compare against the parent's filtered records and requests. Expect no synthetic use,
link or replacement request. For this otherwise empty settings section, HTML and text
say “No settings recorded in this selection”. Verify the same saved subset on intake.

**Example 4 check** · Replay the published Symfony and Juice Shop captures identified in
[research](research-scan-data.md#1-where-does-each-fact-go). Expect four settings including
the scheduled job outside `ANY /admin`, and the recorded `/ftp` mount on its entry.
Check that the legacy `directory_listing` retains its `public` qualifier. Without proof of
application-wide reach, exclude it from the app-wide subtotal. No fixture named after a sample.

Start with a small synthetic application and the local stub pattern in `scan/cli/shared_code_test.go`. Pin a new capture alongside the legacy control. Feed identical bytes to `analysis.ReadSaved` and the Agent via `scan-inspect` and `scan-packet`, following `agent/cli/scan_packet_shared_test.go`. Mutate one relation at a time in an unpaired copy so a manifest digest failure cannot mask a reader bug. Also validate an intact pair. Reuse `TestSavedReportSchema`, `TestManifestClosedShapeAndAppliedScope` and the parity gates. Verify redacted diagnostics and no partial success.

**Use and cost** · Build a membership index once. Compare one large project with two small ones and many settings, counting one roster per project. Inspect a no-settings page for extra markup. Run [00](00-performance.md#7-test-strategy) before and after.
Record elapsed time, peak RSS and affected output sizes, compare an unchanged control and
investigate improvements. Use `go test ./scan/internal/analysis ./scan/internal/report ./scan/cli ./agent/internal/codescan ./agent/cli -count=1` for the focused run.
Names in section 6 are proposed tests unless identified as existing or manual.

## 8. TDD entry point and prescriptive execution sequence

1. Fail `TestSettingScopeJourney` on a broad setting carried by one invocation and an individual mount.
2. Add the producer fields and closed kinds. Handle selected and merged language reports.
3. Land both readers, schema and corruption matrix together. Verify the request stub against the parent.
4. In `BuildReview` route affected callers into the settings projection before representative
   attachment. Split mixed presentation groups without dropping claims. Use the same partition in `Text`.
5. Check links, filters, old packets, paired publication and user guidance. Review cost and run gates.

**Starting shapes** · `A/setting_scope.go` owns `SettingScope{Kind, ApplicationID, EntryIDs}`,
`Application{ID, Root, EntryIDs}` and `PartitionSettings(report)` keyed by use.
`C/wire_setting_scope.go` validates wire references against indexed entries.
`R/settings.go` turns the partition and existing review callers into ordered setting rows. Internal names are adaptable. Section 2 is binding.

## 9. Definition of done

- [ ] Public guidance ships with this change. The walkthrough in 01.D matches actual output.
- [ ] Required reading and freshly matched standards recorded. No open scope question.
- [ ] Every section 6 row has passing evidence, including the focused command and manual checks.
- [ ] Lower-layer tests and combined contract pass. Diff, size report and all series gates reviewed.
- [ ] Comparative measurements and deviations logged. A fresh verifier reports no unresolved defect.
- [ ] Draft review text links this contract and names evidence by criterion. Human acceptance stays with the owner.

## 10. Open questions

None for this bounded step. Report any contradiction with an owner decision before proceeding.

## 11. Run log protocol

Read the entire ignored [series log convention](README.md#implementation-gates) and latest
commits before resuming. Append under 01 after each phase. Include standards verification,
dated decisions, phase commits and commands, deviations, evidence locations, QA and rework,
issues and recoveries, contributor results and the verifier report. No tracking service.

## 12. Agent implementation prompt

```text
Lead only 01 in the assigned sibling checkout at its root on report-settings.
Read AGENTS.md, .zazz/specifications/report-shared-code-middleware/01-app-wide-settings.md,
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

2026-12-16 · Owner guidance · Require a public guide walkthrough in 01.D.

2026-12-16 · Correctness recheck · Exercise selection with and without the carrier.

2026-12-16 · Bundle review · Count qualified settings separately in the legacy replay.

2026-12-16 · Independent design review · Preserve an environment or mount on qualified settings, including session cookies. Sections 4 and 7 add the evidence and tests.

2026-12-17 · Design review against `fef2aa39` and owner direction on general detection · Section 3
lists the producer tests and the architecture page. Section 4 says that the producer sets the kind.
Section 7 adds a carrier that is a function entry or a route known by its form.

2026-12-17 · Owner direction on the look of the page · Section 4: the settings part takes the
mock-up's look with one palette in `:root`.

2026-12-17 · Review pass 3 · 01.6 checks the look: every color of the settings part is a
variable in `:root`. The mock-up is named as the owner's mock-up, kept in the lead's record.

2026-12-17 · Layout recommendation · The settings part uses the eight-column grid of the
entries part and adds “Entries behind it”.

2026-12-17 · Review pass 4 · 01.7 checks the eight columns and the three states of “Entries
behind it”.

2026-12-17 · Review pass 5 and owner request · 01: “Where each problem is shown” starts in the results guide.

2026-12-17 · Review pass 6 · The guide states what is true after 01, a setting of one
mount stays at that route, and the Code Scan guide and the glossary are in the file list.

2026-12-17 · File list against the step 01 build (`dc7297e0`) · Section 3 names
`C/setting_scope_test.go` in place of `C/wire_setting_scope_test.go` and adds
`C/wire_native.go`.

2026-12-17 · Review pass 7 · Section 3 adds the four other files that the build changed,
`A/configuration.go`, `A/setting_scope_readers_test.go`, `A/saved_registered_kinds_test.go`
and `C/registered_kinds_test.go`, and admits unlisted files by the file-list rule of the
implementation gates.
