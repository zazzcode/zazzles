---
name: zazzles-remediation-plan-review
description: "Independently review a frozen dependency remediation plan before C2. Verify evidence, feasible gates, and scope, then give a ready or revise verdict."
---

# Independent C2 plan review

Review in a fresh context, separate from the planner and investigators. The Lead supplies the
objective and authority, reviewed bundle and freeze manifest, pinned target and framework
revisions, original audit and companion, and linked preview evidence. Verify the freeze
digests and identify the exact inputs in the report. Read only the evidence needed for the
plan's routes. Keep the target, plan and evidence read-only. Use static inspection and
retained evidence. The review does not require running the application.

## Review the plan

- Reconcile the in-scope records and paths with their routes and owners. Check the baseline
  and candidate bindings, audit scope, input digests and coverage. Keep lockfile findings and
  unresolved artifact coverage distinct. Follow the overview into role handoffs and verify
  links to the owning facts. Treat duplication as material if it changes or obscures a gate.
- Derive the critical path, permitted parallel work and resource limits from the plan.
  Trace each applicable item from its actual start through its prerequisites, gate and
  expected result. Check expected held residuals separately from final clearance. Trace
  alternate sequences and overrides when the plan proposes or relies on them.
- Check that retained previews identify their commands, inputs and bases, including any cache
  or tool needed for replay. A planned future measurement can satisfy C2 when its producer
  is feasible, comes before the consuming gate and has a recorded source, expected result,
  evidence destination and hold route. Check release-line support on this basis as needed.
- Check that tests reach the affected behavior and fail on a plausible fallback. For fixture
  or environment changes, trace the bindings and checks that establish the claimed setup.
  Review the scope, decisions and publication authority against the recorded grant.
- For routine Tier 1 in-range work, focus on the frozen base, scoped lockfile delta, targeted
  behavior and final gates. Follow deeper fixture, alternate-sequence or override evidence
  only when the plan depends on it.

## Give the verdict

Return `ready` only when every applicable criterion has evidence and no material defect
remains. An execution measurement can stay pending with a feasible, bound producer and an
explicit pass or hold result. Return `revise` for material gaps. Cite the verified plan digest
and the affected file, item or criterion and exact evidence for each finding. Mark findings material when they can change
scope, safety, sequencing or a gate result, and minor when they leave those intact. Identify
a missing input, a drafting error, or an owning framework gap with its source. For `revise`,
name the necessary correction or decision. Record relevant limits and any checks legitimately
scheduled after C2.
