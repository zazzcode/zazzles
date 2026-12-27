# Remediating Sensitive Data Exposure from a saved scan

## 0. Capability

An operator can install or refresh Zazzles and use the shipped remediation skill to plan, repair, verify
and report a confirmed exposure without the Zazzles checkout. The owner can distinguish a source fix
from unresolved questions about historical data. Preserve the other five outcomes and existing safeguards.

## 1. Required reading

Read the [delivery boundaries](README.md#delivery-boundaries), [outcomes](../../report-shared-code-middleware/350-result-columns.md#what-the-six-columns-mean),
[priority and counting](../../report-shared-code-middleware/350-result-columns.md#priority-ordering-and-units),
[installation rule](../../../standards/scan-design.md#reaching-a-target-application),
[Remediation skill body guidance](../../../standards/remediation-skill-authoring.md#cross-runtime-body-guidance),
[workflow](../source-remediation-workflow/README.md#the-loop-in-brief) and
[shared repair planning](../../../../docs/agent/code-scan-evidence.md#plan-by-card).

## 2. Invariants

Read the validated final status, action, specific claim and strategy from the bound report and packet.
Preserve the original binding and work IDs within each run, caller membership, confidence and assessment
state. Across regenerated reports validate each new binding and match the corresponding records using
[the comparison rules](../../report-shared-code-middleware/350-result-columns.md#comparison-with-the-parent).
Keep baseline work IDs for the original plan and use the supported comparison mapping on a later revision. A check answer never assigns a work
action. Never infer live access or copy sensitive content into prompts, review logs, examples or reports.
Preserve approval, independent verification, attempt limits, target preferences and prior history.

## 3. Scope and review shape

One later draft `remediation-outcomes` on `stage` containing 350, after the checkpoint and owner assignment.
If its reviewed prerequisite is still open, use the approved immediate parent. The prerequisite rows below
belong to 350. Include them in that layer's estimate and verification, without a second implementation.

| Owner | Existing paths to inspect and modify where needed | Purpose |
| --- | --- | --- |
| A and B | `agent/internal/review/{commands,report,report_render}.go`, `report_test.go`, `store_test.go`, `agent/internal/codescan/`, `internal/scanmeaning/` | Consume shared priority and labels for review summaries, rechecks, selection and status transitions. Preserve unknown historical strings in the review log. |
| E | `agent/assets/remediate/references/sources.md` and `strategies/keep-secrets-out-of-output.md` under those references, `agent/install/{source_navigation,strategy_install,review_log}_test.go` | Remove the two-status repair list. Route exposures with no model answer. Require the proof below from first emission. |
| P | `agent/internal/codescan/`, packet v2 and index schemas, `references/{sources,shared-code}.md` in the installed skill, installer and CLI tests in [350 P](../../report-shared-code-middleware/350-result-columns.md#pr-p--show-the-order-of-repair) | Teach the installed planner to read the whole-report rank and impact, retain all pending repairs and check the broader caller roster. |
| Later workflow | `agent/assets/remediate/SKILL.md`, `references/{sources,shared-code,review-log,behavior}.md`, `references/strategies/index.md` and affected strategy cards under that skill | Audit every entry point, prompt, example and common disposition table. Keep one source handoff and link to it. Include the workflow guide if already shipped. |
| Later workflow | `agent/install/` guidance and lifecycle tests, `agent/cli/` tests, `agent/internal/review/` tests, `docs/agent/{code-scan-evidence,running-a-remediation}.md`, `.zazz/docs/scan-remediation-iterative-improvement-guide.md` | Prove identical behavior for installed copies and for resume, user documentation and comparison. Add `agent/install/result_outcomes_test.go` for the integrated fixture. |

Limit the later PR to the listed workflow, guidance, tests and their owned fixtures. No new detection,
scan prompts, Audit policy, strategy IDs, production access, incident response, credential operations,
or changes to customer-owned standards. No live scan is required for these tests.

## 4. Decisions

- **Select from the packet.** Use the existing action and `repair_order`. The three repair outcomes include
  Exposed. Review remains investigation, Protected a control and Not applicable context. Never batch by
  severity alone. A mixed card is one shared repair plan with each existing work ID and caller checked.
- **Sequence every fix.** Follow [350 P](../../report-shared-code-middleware/350-repair-impact.md#sequence-repairs-by-impact).
  Start with the bound intake and [discover every item](../../report-shared-code-middleware/350-repair-impact.md#discover-every-repair-from-the-package)
  even on a route-only report. Page the full index, including local items. Reconcile all work IDs with
  the v2 projections. A selection never defines the backlog. Explain `repair_rank`, `worst`, `impact_entries` and
  `entries_total` to the owner. Use one plan entry per home with every associated work ID. Work in
  rank order within the authorized scope, keeping blocked or omitted work visible. If the first item
  needs an owner decision, record that hold and continue eligible independent work. Preserve original
  ranks on resume within a run. Rebind on a new run. Never mark a lower-ranked item resolved by default.
- **Keep the specific strategy.** Use `finding.strategy.cards`. For an existing disclosure assigned
  `keep-secrets-out-of-output`, follow that card. Retain independent access-control work and intentional
  response fields. A missing or unfamiliar strategy follows the existing fallback and owner path.
- **Prove the correction.** Require safe, synthetic before-and-after behavior evidence for a confirmed
  disclosure, including the affected output, normal behavior and each caller. Preserve useful events and
  permitted fields. The structural-only allowance for a weak construction cannot settle Exposed. Lack of
  reproduction alone cannot justify `no_change`. Keep proof of an existing protection, independent review,
  `needs_owner` for unresolved scope and the existing three-attempt limit.
- **Keep history honest.** For a matched settled item moving from a lower priority to either highest
  outcome, recheck as an escalation. Between Vulnerable and Exposed, recheck the changed claim without
  describing an increase in priority. Unchanged Exposed alone does not reopen a decision. Preserve other
  recheck reasons, owner dispositions, evidence requirements and independent verifier rejection.
- **Close only the verified work.** A changed label, absent row, narrower scan, partial judgment or shift
  to Review cannot alone prove repair. Report source verification separately from any owner assessment
  of historical logs, retention, access and credential rotation. Never claim those actions happened.

## 5. Agent implementation rules

Follow the assigned worktree and [PR rules](../../../standards/pr-process.md#review-before-stacking).
Pin the parent, inspect both installed copies, record the guide and test inventory, and keep edits in their
owning layer. Stop for missing caller evidence, changed IDs, weakened proof or drift between installed copies.
Use redacted fixtures. Do not modify a target application or call a paid model in this contract.

## 6. Acceptance criteria

| ID | Slice | Test and required observation |
| --- | --- | --- |
| R1 | A | `TestExposureReviewRecheck` covers both lower-to-top transitions, both lateral changes and unchanged Exposed. Established history and unrelated recheck reasons survive. |
| R2 | A, B | A: `TestExposureReviewReport` holds the order, today's words of each status, an exposure in the totals, the status an outcome was recorded under and a retained unfamiliar historical word. `TestExposureReviewHistory` holds the same on a log with one mixed card of all six outcomes, each record in its own row with its work ID. B: the same tests pin the final labels of [350 section 0](../../report-shared-code-middleware/350-result-columns.md) (the status word and the column word of each outcome) wherever the owner's report names a status. |
| R3 | E | `TestInstalledExposureRouting` exercises rule-proven and judged exposure plus Review and Protected controls. Both installed copies use repair for exposure and the same proof standard. |
| R4 | Later | `TestInstalledOutcomeWorkflow` binds a sanitized fixture, selects through index and packet, plans one shared correction, and accounts for every caller including a protected caller and an independent authorization item. Verify the original binding, current mapping and action through comparison and disposition. Replay 350.26 and 350.30 without preselected IDs on both installed copies, confirming the ten-route fix comes first and both local repairs remain open until independently verified. |
| R5 | Later | `TestExposureVerificationGuidance` checks changed-label-only, incomplete evidence, owner escalation, independent proof, unchanged control and redacted owner report. Run the installed walkthrough below to test comprehension. |
| R6 | Later | `TestStrategyCardsRefresh`, `TestStrategyCardsLifecycle`, `TestInstalledPacketCards` and `TestReviewLogSurvivesInstaller` cover clean install, refresh, both copies, managed files, project preferences and history. Inspect every affected strategy table for obsolete two-outcome rules. |

## 7. Test strategy

Use the same sanitized records as [350 section 6](../../report-shared-code-middleware/350-result-columns.md#6-acceptance-criteria)
in a disposable install fixture. Use the real installed CLI for binding and review. Exercise documented
decisions separately in a fresh-context walkthrough using only installed files. Give the reviewer one
unjudged Exposed item with a `not_judged` check, one ambiguous Review item, and the shared caller roster.
Require the intended action and proof for each, and an explicit unresolved owner question when evidence is
incomplete. Record expected and observed outcomes separately. Repeat with the existing shared-function
control from the handoff. No actual customer data or live incident investigation.

## 8. Execution sequence

1. Run R1–R3 on their owning layers. In the later PR, first make R4 and R5 expose the missing guidance.
2. Follow `scan-index → scan-packet → action → strategy → caller checks → review log → independent verification`.
   Align the installed entry point, source handoff, affected cards and user guides. Keep selection in Go.
3. Exercise R4–R6 after installation and refresh. Run `go test ./agent/install ./agent/internal/review ./agent/internal/codescan ./agent/cli`,
   the [series gates](../../report-shared-code-middleware/README.md#implementation-gates) applicable to the changed paths
   and the independent walkthrough. Request independent review of the pinned draft.

## 9. Definition of done

- [ ] R1–R6 pass on their assigned layers. Both installed copies work without a source checkout.
- [ ] All six outcomes route correctly and the same record keeps its identity through verification.
- [ ] A reviewer reproduced the expected decisions without sensitive output or an inferred breach.

## 10. Open questions

None for the outcome contract. The owner assigns the later workflow session at the checkpoint.

## 11. Run log protocol

Keep install evidence, guide inventory, commands, test outcomes and redacted walkthrough notes in the
local remediation session log. Link earlier 350 evidence by commit. Keep logs out of the skill bundle.

## 12. Agent implementation prompt

Start with the [Agent plan](README.md). Verify A, B, E and P evidence first. Implement only the assigned
workflow boundary with R4–R6 and verify R1–R3 again. Have a fresh reviewer use only the installed guidance.
Report differences, unresolved decisions and the draft PR. Leave production actions to the owner.

## 13. Implementation and review change log

2026-12-19 · Owner requested the six-outcome standard through installation, planning and verification.
Sections 3 and 6 assign the prerequisites to 350 and end-to-end acceptance to the later session.

2026-12-19 · Review pass 1 · Sections 2 and 6 distinguish baseline bindings from a regenerated report.

2026-12-19 · Owner direction · Sections 3, 4 and R4 carry global impact rank through the installed workflow and preserve every repair.
