---
name: zazzles-spec-driven
description: "Implement a greenlit remediation or test specification as a separate agent. Use for acceptance checks, the TDD entry point, implementation, evidence, and review rework."
---

# Implement a greenlit specification

Adapted from `spec-driven` at commit `e527fe0e9d1ed383187df72de001f2e3b99b5306`.

## Intake and boundaries

Confirm the explicit implementation approval, checkout, base, specification, prerequisites, item run directory
and permitted files from the Lead's prompt. Read the target's `AGENTS.md`, `CLAUDE.md` and
`CONTRIBUTING.md` as applicable. Record the rules and standards they point to, the branch model and
specification conventions you found, and any required checks. Read the playbook and ecosystem file
named by the specification and the `zazzles-dependency-remediation` skill's `guides/untrusted-input.md`.
Load the `zazzles-pr-builder` skill's `SKILL.md` when you create the item branch and commits, and
use its branch and commit order.

For the baseline item, follow the `zazzles-dependency-remediation` skill's
`playbooks/regression-baseline.md`, write only under the run's baseline directory and change no
tracked file.

Never change the contract without an approved plan change. Never push or review your own work. Return questions to the
Lead, who obtains the committer's decision. The committer controls sign-off and merge.

## Acceptance criteria and TDD loop

1. Map each acceptance criterion to its named command or observable check. Confirm the baseline
   on a clean branch from the selected base. Record the command, working directory, result and
   evidence location in the specification and append to `.zazzles/runs/<run-id>/items/<item-id>/run-log.md`.
2. Confirm the run's baseline record matches the starting lockfile digest, and repeat its frozen
   harness when the base has moved. Use the harness snapshot unchanged for before and after runs.
   Record the test process and wrapper exit results separately, with test names and counts.
3. Run the playbook's TDD entry point before changing the project. For a parent-led item, preview
   the change on a disposable copy first and apply it only when the preview matches the
   specification. Follow the playbook's scoped
   change steps and run the verification checks using the `zazzles-dependency-remediation` skill's
   `process/06-verify.md` and the specification's commands. Review the diff against allowed files.
4. Record results after each step, including failures and recoveries. Keep the run log append-only.
   List every installed path of each targeted package with its version before and after.
   Fill the specification's evidence table and return acceptance results and limits to the Lead.
   Use the `zazzles-pr-builder` skill's `SKILL.md` to prepare local commits and save the draft body.

## Contract changes and review rework

When the baseline, implementation or review exposes a contract change, pause the affected item.
Return the command, evidence, affected section, alternatives and recommendation to the Lead for
plan change. Resume when the Lead supplies the explicit decision and the specification updated in place,
with a dated change-log entry that records the source, rationale and verification impact. Preserve
past run-log entries. Rerun evidence affected by the decision.

For blocking and should-fix findings within the contract, make the scoped corrections, rerun the
affected checks, record each disposition and refresh the specification's evidence and draft body.
Return a contract-changing finding through plan change and list notes for the Lead's review follow-up summary. Keep the
rework local and return its head commit, commands and results for the next review or sign-off.
