# Plan the work

A planning run writes exactly this under `.zazzles/runs/<run-id>/`, from the skeletons
`templates/plan.md` and `templates/plan-phase.md`:

```text
plan.md                      the top-level plan
plan/phases/<nn>-<slug>.md   one document per phase, numbered in apply order
```

Evidence the planner keeps (dry-run output, command results, searches) goes under
`.zazzles/runs/<run-id>/evidence/` and is linked from the plan, never pasted. Fill every cell; an
angle-bracket hint left in either document fails the lint. Write the Summary last: its first
subsection is `### Owner or committer input needed`, a table of questions, or the single line
`None. Every decision in this plan has a recorded default.` `### Left open` lists each group with
copies, worst severity, reason code and route or re-check condition, or says `Nothing is left open.`

## Form phases

Phases follow the digest's printed order, since `Clears` and `Open` hold only in it. Number them in
apply order from `00`; skip a stage that has no rows.

| Stage | Digest rows | Rule |
| --- | --- | --- |
| Baseline (`00`) | none | See Baseline phase |
| Runtime prerequisite | `runtime-prerequisite` | Before everything that carries `needs:#n` |
| Removals | `remove-unused` | Each removal is built and tested after the search that justifies it |
| Refresh set | `refresh-in-range` set | One command, one phase |
| Bumps | `bump` | Rows with the same checks may share a phase when each can be undone alone |
| Majors | `major` | A row flagged `code-change` gets its own phase |
| Parent-led and overrides | `parent-led`, `override` | Overrides after the parent moves they back up |
| Replacements | `replace` | Planning card of `playbooks/no-upgrade-replacement.md` |
| Final verification (last) | none | See Final verification phase |

A row with `needs:#n` depends on that row's phase. Members of a picked joint recommendation share one
phase. A tracked target change required to enable or verify a move (source, fixture, runner or test
adaptation) belongs in a standalone `refactor` phase, even for a patch or minor; scope its test
dispositions with `guides/gate-evidence.md` (Test dispositions). For a teaching scenario follow the
Planning card of `playbooks/teaching-scenario-retirement.md`. Read a playbook's Planning card only,
from its heading to the stop line.

The ledger has one line per digest row, set member and left-open group. A line's copies are the
row's `Clears` in the printed order (0 for a row cleared by a set), and its one disposition is a phase
number, `left open`, or `not applied: cleared by row n`. A row whose `Clears` is `0` (a number, not
`in #n`) because an earlier row already clears its copies is not applied, whatever its class, and
gets no phase.

Every phase document names what it clears. Take `Clears` and `Open` from the digest, and confirm the
installed versions in the dry run. A phase may state "clears 0" when it only prepares.

## Decision policy

The only question a plan puts to a person is the size of a refactor. Everything else is decided with
the defaults of `process/01-intake.md` and recorded under `## Decisions taken on a default`.

- Removal of an unreferenced dependency and a reviewed override apply without asking. A removal is
  checked by the planner's own search and by the project's build and tests after the uninstall.
- Critical, high and known-exploited copies are cleared or have a named route. A moderate or low copy
  that only a refactor would clear may stay open with the evidence that it is not reached (the
  record's `usage` and the planner's search).
- When a `code-change` row has a small refactor, the phase proceeds on that default. A refactor is
  small when the planner can write every edit with before and after text, in at most ten files,
  with no new module, no change to a public interface and no test rewrite. List the edits as steps.
- A larger refactor is listed under owner input with its size (files, edits, tests touched), the
  recommended answer and the phase it blocks. The executor does not carry out a refactor sized
  large; the phase waits for the answer, and a person who sizes it large gets a specification
  (`process/04-specify.md`) first.
- Anything else listed under owner input is a defect the plan review reports.

## Baseline phase

Phase `00` runs before any change, on a branch from the starting commit (default name
`zazzles/<run-id>`). Its steps are: create the branch; install with the project's own install
policy (its lockfile-frozen install, its script policy and release-age setting, unchanged); run the
build and test commands and record each result. Find the commands in the manifest scripts, CI files
and README and write each with its working directory. When a check needs an external service, say how
it is provided (the project's container file, a test double, a hosted service the owner supplies) or
mark the check `not run` with the reason. Save outputs under `evidence/` as the baseline every later
`## Verify` compares against. A failing baseline check is recorded as failing; later phases expect
the same failure, never a pass. Services, fixtures and packaging beyond this use the W00 runbook in
`guides/gate-evidence.md`.

## Final verification phase

The last phase runs the audit command recorded in `## Run` on the result, with the NVD key read from
the environment, into a fresh folder under `.zazzles/ephemeral/<run-id>/`, then compares row by row
with the prediction: every phase's `Clears` and `Open`, and the left-open lines. The prediction is the saved dry-run digest, so the final verification phase compares against this dry-run digest (or the starting digest when no dry-run audit ran). It also reruns the
baseline checks and compares them with phase `00`. A difference stops the phase and is reported with
both numbers; it is never explained away.

## Dry run

Before the plan is frozen, run every command of every phase once, in order, in a disposable copy of
the checkout at the starting commit outside the target (a `git clone` into a temporary directory),
with the project's own install policy and the release-age policy of `## Run`. Run each phase's
`## Verify` there where it needs no external service. Save the output under `evidence/` and link it
from the step that ran it. A command that fails is fixed in the plan, or its phase says at the top
of `## Verify`: `Not verified: <reason>`. Nothing is applied to the target while planning.

After the last change phase in the disposable copy, run the audit command of `## Run` on the
disposable copy (the NVD key from the environment only, output to a folder under `evidence/` or
`.zazzles/ephemeral/<run-id>/`, raw output never committed) and save its `digest.md` as the
prediction. Counts and each phase's open after must agree with it. Where it differs from what the
starting digest predicted (a copy the digest left open is cleared, or one it cleared stays), the plan
follows the dry-run audit, says so under decisions and records an Audit gap line with both numbers.
Record the saved digest in the `Dry-run audit` row of `## Run`. If the audit cannot be run (no
network, no key), say so in that row; predictions stay those of the starting digest.

## Write the phase documents

Each step gives the working directory, the exact command or the exact edit with before and after
text, the expected result, and its evidence: the digest row or record field, or the planner's own
check with a link to its saved output. `## Verify` names each check by command and expected result and
ends with the audit result after the phase (rows cleared, copies open). `## If a step fails` says
what to do per step, and otherwise stop; `## Undo` gives the commands that return the checkout to the
previous commit. `## Checkpoint` gives the branch, the commit message and what the pull request or
saved description states. A phase that needs a specification says so under `## Depends on`.

## Sign-off checklist

- [ ] Every digest row, set member and left-open group has one ledger line with one disposition, and
  the ledger copies sum to the affected total.
- [ ] The phase order follows the digest; `needs:#n` and joint members are respected.
- [ ] Every critical, high and known-exploited copy is cleared or has a named route.
- [ ] Owner input lists only refactor sizes; each default taken is under decisions.
- [ ] Every command was run in the dry run, or its phase says `Not verified` with the reason.
- [ ] Each phase states copies cleared and open after, and the final phase compares them.
- [ ] The dry-run digest is saved and agrees with Counts, or `## Run` says why it could not run.
- [ ] No secret, `.env` value, raw audit cache or unfilled hint is in any plan document.
- [ ] Run `scripts/plan-lint.sh .zazzles/runs/<run-id>` and dispatch the plan review
  (`zazzles-remediation-plan-review`).
