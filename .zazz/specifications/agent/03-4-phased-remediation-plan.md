# Phased remediation plan and test dispositions

## Scope

Extend the installed planning process, its plan and handoff templates, and the user workflow
and program guides. This layer uses the [known-lab authority policy](03-3-known-lab-remediation.md).
Keep the current track and item specifications. Scanner, audit and target runtime changes stay
outside this framework deliverable.

## Acceptance criteria

- The overview MUST identify goal and current status, pin findings provenance and link one
  brief per requested phase. The ledger MUST assign every record and affected path to an
  owned phase, track and item or named blocker or approved exception.
- Each phase brief MUST name prerequisites, owner, ordered work, checkpoints, verification
  commands and expected evidence, exit, blockers and handoff.
- At C2 the plan MUST assign test dispositions. The item links the relevant phase rows,
  retains ordinary and unrelated assertions and specifies any repair-specific retirement.
- Code briefs MUST use Code Scan findings and reconcile known scenarios independently.
  Implementers load the overview, assigned phase and track, and reviewed specification.

## Verification

Run `go test ./agent/...`, Markdown lint on the local branch and shipped assets, and
verify both user and agent navigation to the phase and test disposition contract.
