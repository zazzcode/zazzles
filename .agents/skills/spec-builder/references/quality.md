# Check the contract before handoff

## Specification quality bar

A deliverable specification is complete when:

- Bounded **scope** + explicit **non-goals** + strict scope constraint naming the
  allowed directory.
- Numbered, TDD-grade **ACs** with reference-data sources named.
- **Test Strategy** is high-signal and proportional: every test maps to an AC, invariant,
  public contract, realistic edge case, regression, or named risk, and duplicate/low-value
  tests are explicitly avoided.
- **Decisions** with "why this over the alternative" rationale.
- **Prescriptive Execution Sequence** with phase order and code skeletons.
- **ACs before execution** — acceptance criteria and test strategy are defined before the
  execution sequence.
- **Review shape before execution** — the specification records the approved
  decomposition/review shape and rationale before implementation starts.
- **Agent Implementation Rules** centralized in one section and referenced by the
  implementation prompt.
- **Execution tracking** captured in the implementation rules and prompt, including
  local run log, Zazz Board, Jira, or another tracker plus companion skill guidance.
- **Lead Agent / Contributor Agent coordination model** captured in the implementation rules and prompt,
  including delegation boundaries when Contributor Agents are allowed.
- **Single-worktree conflict discipline** captured in the implementation rules and
  prompt, including ordered work for overlapping file ownership.
- **Fresh-context QA/verifier guidance** captured when independent quality checks are
  expected.
- **Halt Conditions** explicit and non-negotiable.
- **Definition of Done** binary checklist.
- **Agent Implementation Prompt** paste-ready, includes verifier dispatch.
- **Required reading** cited by section number, not whole documents.
- **Applicable standards** from `<DOCS_ROOT>/standards/` cited (prescribed + verify pattern).
- For stacked: **integration seam** (locked public symbols, types, contracts) concrete
  enough that an upper branch can build on a lower branch through the branch stack.
- **Deliverable and branch responsibility** identified (per-specification deliverable for
  regular/milestone; per-branch for stacked).
- Sequence diagram included where appropriate.
