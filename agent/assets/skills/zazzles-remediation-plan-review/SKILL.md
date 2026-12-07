---
name: zazzles-remediation-plan-review
description: "Independently review a frozen dependency, Code Scan, or phased remediation plan before plan approval. Verify evidence, feasible gates, and scope, then give a ready or revise verdict."
---

# Independent review before plan approval

Review in a fresh context, separate from the planner and investigators. The Lead supplies the
objective and authority, reviewed bundle and freeze manifest, pinned target and framework
revisions, original reports and any companion, and linked preview evidence. Verify the freeze
digests and identify the exact inputs in the report. Read only the evidence needed for the
plan's routes. Keep the target, plan and evidence read-only. Use static inspection and
retained evidence. The review does not require running the application.

## Review the plan

- Reconcile the in-scope records and paths with their routes and owners. Check the baseline
  and candidate bindings, audit scope, input digests and coverage. Keep lockfile findings and
  unresolved artifact coverage distinct. Start at the root plan. Check each item’s installed and proposed versions or disposition,
  holds and expected result against the ledger and previews. Follow its assignment links as each role
  to the applicable runbook, phase, track or integration instructions. Distinguish future item
  specifications from available documents and verify links to the owning facts. Treat duplication as material if it changes or obscures a gate.
- Derive the critical path, permitted parallel work and resource limits from the plan.
  Trace each applicable item from its actual start through its prerequisites, gate and
  expected result. Check expected held residuals separately from final clearance. Trace
  alternate sequences and overrides when the plan proposes or relies on them.
- Check that a blocked gate holds its dependent items and that any independent item retains
  its required checks. Verify each stacked layer uses an actual unmerged prerequisite and each
  independent draft has evidence on its intended base.
- Check that retained previews identify their commands, inputs and bases, including any cache
  or tool needed for replay. A planned future measurement can satisfy plan approval when its producer
  is feasible, comes before the consuming gate and has a recorded source, expected result,
  evidence destination and hold route. Check release-line support on this basis as needed.
- Check invocation chains, including optional setup, for excluded actions. Check that tests
  reach the affected behavior and fail on a plausible fallback. For fixture
  or environment changes, trace the bindings and checks that establish the claimed setup.
  Check the effective nested executable and platform when the wrapper can change either.
  Review the scope, decisions and publication authority against the recorded grant.
- For a seed or reset gate, trace the effective hook to the actual producer, including wrappers.
  Require fresh expected fixture state and a control that propagates real producer failure through
  that hook even with valid-looking state. Check sanitized receipts and hold conditions. Treat
  masked producer failure on a runnable path as a material defect. Verify required tracked target
  changes have a refactor item with explicit test dispositions and prerequisites for its specification.
- Read each item a lower-cost implementer will carry out (see the lead skill's roles guide)
  as that implementer would. Its runbook or specification names the exact versions or
  disposition, files, commands, expected results and stop conditions. Treat any analysis,
  version choice, research or interpretation left to the implementer as material.
- For routine Tier 1 in-range work, focus on the frozen base, scoped lockfile delta, targeted
  behavior and final gates. Follow deeper fixture, alternate-sequence or override evidence
  only when the plan depends on it.

If code remediation is in scope, verify the Code Scan report, pinned scan revision, provenance,
scan configuration, scope and coverage. Map findings and affected paths to their dispositions
and reconcile known scenarios with the carry-forward list. Check that each repair has a
test disposition and distinct evidence for repaired protection and preserved ordinary behavior.
For phased plans, verify phase-specific inputs, handoffs, exit criteria and independent review
gates, including the re-scan and any required re-audit on the final candidate.

## Give the verdict

Return `ready` only when every applicable criterion has evidence and no material defect
remains. An execution measurement can stay pending with a feasible, bound producer and an
explicit pass or hold result. Return `revise` for material gaps. Cite the verified plan digest
and the affected file, item or criterion and exact evidence for each finding. Mark findings material when they can change
scope, safety, sequencing or a gate result, and minor when they leave those intact. Identify
a missing input, a drafting error, or an owning framework gap with its source. For `revise`,
name the necessary correction or decision. Record relevant limits and any checks legitimately
scheduled after plan approval.
