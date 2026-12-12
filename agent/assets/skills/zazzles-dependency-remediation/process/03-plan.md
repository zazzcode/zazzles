# Plan the work

A planning run writes these under `.zazzles/runs/<run-id>/`, from the skeletons `templates/plan.md`
and `templates/plan-phase.md`, and nothing else:

```text
plan/phases/<nn>-objective.json   reviewed comparison objective when the phase promises clears
plan.md                      the top-level plan
plan/phases/<nn>-<slug>.md   one document per phase, numbered in apply order
evidence/                    what the planner keeps, linked from the plan, never pasted
context.md                   the request and each later directive (`process/01-intake.md`)
```

Dry-run output goes under `evidence/dry-run/`; an executing run saves its own under
`evidence/run/phase-<nn>/`. Run state and the carry-forward list belong to an executing run, except
that a request for a code phase has `carry-forward.md` seeded at planning (`templates/carry-forward.md`).
Fill every cell; an angle-bracket hint left in either document fails the lint. Write the Summary last:
`### Owner or committer input needed` is a table of questions or the single line `None. Every decision
in this plan has a recorded default.`; `### Left open` lists each group with copies, worst severity,
reason code and route or re-check condition, or says `Nothing is left open.` `### Target line` follows it
(`guides/target-line.md`): one row per candidate, or `No phase crosses a major.`, or
`Posture frozen: smallest clearing move.`; the Run table has an `Upgrade posture` row.

## Form phases

Phases follow the digest's printed order, since `Clears` and `Open` hold only in it. Number them in
apply order from `00`; skip a stage that has no rows.

| Stage | Digest rows | Rule |
| --- | --- | --- |
| Baseline (`00`) | none | See Baseline phase |
| Runtime prerequisite | `runtime-prerequisite` | Before everything that carries `needs:#n`; only as far as Runtime move in `guides/audit-digest-detail.md` needs |
| Removals | `remove-unused` | Each removal is built and tested after the search that justifies it |
| Refresh set | `refresh-in-range` set | One command, one phase |
| Bumps | `bump` | Rows with the same checks may share a phase when each can be undone alone |
| Majors | `major` | A row flagged `code-change` gets its own phase |
| Parent-led and overrides | `parent-led`, `override` | Overrides after the parent moves they back up |
| Replacements | `replace` | Planning card of `playbooks/no-upgrade-replacement.md` |
| Final verification (last) | none | See Final verification phase |

`## Depends on` lists only real prerequisites: a phase that needs another's result (a `needs:#n` flag, a
parent that must move first, a shared file or lockfile state the commands assume, a joint member).
The printed order is the default apply order, not a dependency. Members of a picked joint
recommendation share one phase. A phase leaves the project's checks in the state its Verify states: a
tracked change a move forces (source, fixture, runner or test adaptation, a scenario retirement,
regenerated ground truth) and the move share one phase when either order as two phases would leave a
commit with a check failing that passed before, or a statement false; otherwise it is its own
`refactor` phase. Its checks are the test dispositions of the baseline Verify table. For a teaching
scenario follow the Planning card of `playbooks/teaching-scenario-retirement.md`. Read a playbook's
Planning card only, from its heading to the stop line.

The ledger has one line per digest row, set member and left-open group, and may link an investigation
or evidence file in its Kind cell. A line's copies are the row's `Clears` in the printed order: the set
row's line carries the copies that clear in the set's phase, a member line carries copies only when
that member clears in a different phase, and everything else on member lines is 0 with the same
disposition as the set. A line's one disposition is a phase number, `left open`, or `not applied:
cleared by row n`; the last applies to a row whose `Clears` is `0` (a number, not `in #n`) only when
the dry-run audit after row n's phase shows its copies gone (`guides/audit-digest.md`). A left-open
group whose copy changes identity (`becomes_locked_copy`) is ledgered as the detail guide says.

Ledger each unaudited member lockfile by path, with zero copies. Remove a stale lock only if the
owner lock covers the member, else mark `left open` with reason `member_lockfile_unaudited` and route.

Every phase predicts what it clears from the digest and checks the prediction with the dry-run
comparison under its own objective (see `guides/phase-writing.md`); a
phase that only prepares says "clears 0".

## Decision policy

The only question a plan puts to a person is the size of a refactor; it also offers the code weakness
options of `guides/phase-writing.md`. Everything else is decided with the defaults of
`process/01-intake.md` and recorded under `## Decisions taken on a default`.

- Removal of an unreferenced dependency and a reviewed override apply without asking. A removal is
  checked by the planner's own search and by the project's build and tests after the uninstall.
- An override entry (adding, narrowing or removing one) is the planner's decision, never a question
  to a person: record under decisions the parents it affects and its dry-run evidence. When the
  manifest already carries an override for a package the plan moves, dry-run each candidate resolution
  (keep; remove; remove with the parent refreshed), each previewed and audited, and prefer the one that
  lies inside the ranges the planned parents declare. The planner may add an in-range refresh of a
  parent the digest does not move when that makes an existing override redundant or brings the child
  inside its parents' ranges, recorded as `derived by planner`. An entry the planned parents make redundant is removed in the same phase; an entry
  stays only when removing it would bring back an affected or otherwise unwanted version, and the plan
  says what it still does. The route not taken is listed with its dry-run result.
- A plan that crosses a major chooses its target line by `guides/target-line.md` (`latest` or `smallest`),
  recorded under decisions, never asked.
- Critical, high and known-exploited copies are cleared or have a named route. A moderate or low copy
  that only a refactor would clear may stay open with the evidence that it is not reached (the
  record's `usage` and the planner's search).
- When a `code-change` row has a small refactor, the phase proceeds on that default. A refactor is
  small when the planner can write every edit with before and after text, in at most ten files,
  with no new module, no change to a public interface and no test rewrite. List the edits as steps.
- Size a refactor by `guides/refactor-size.md`: what counts toward the limit, and what to ask when it
  is large. The executor does not carry out a refactor sized large. A phase that waits for a person
  blocks only the phases that list it. The Blocks cell lists exactly the phases whose `## Depends on`
  reaches the blocked phase.
- Anything else listed under owner input is a defect the plan review reports.

## Pull request delivery

Decide per change phase how its pull request is delivered, and document the reason and the evidence
in the `Delivery` column and `### Pull requests` of the plan.

- `parallel`: the pull request targets the run's base branch and can be reviewed and merged in any
  order relative to other parallel phases. Allowed only when its `## Depends on` lists nothing but
  the baseline and the planner dry-ran it alone on the base (its steps, Verify and per-phase audit
  succeed with nothing else applied; the digest's `Alone` column forecasts this, the dry run proves
  it). The alone-run's expected results are saved under `evidence/dry-run/alone-<nn>/`, because
  lockfile hashes, diff lines and the audit count differ from the serial run's.
- `stacked on <nn>`: the pull request targets the branch of phase `<nn>`. Required when the phase
  functionally depends on `<nn>` (a `needs:#n`, a parent that must move first, a joint member, an
  override that backs up a parent move, an edit to a file the earlier phase rewrites) or when it was
  not proven alone; its expectations are saved under `evidence/dry-run/stacked-<nn>-on-<mm>/`, or the
  plan says its stack parent chain equals the serial apply order. A phase stacks on the nearest phase
  it needs, not on the previous phase by position.
- `none` is for any phase that changes no tracked file: it is `Delivery: none` and opens no pull
  request (the final verification; the baseline, since the framework install is committed before
  planning). Plan documents, evidence and checkpoint descriptions stay under the ignored
  `.zazzles/runs/<run-id>/` and are not committed by default. A request may ask for the plan documents
  to be committed; then phase 00 commits them (scrubbed as `guides/phase-writing.md` says) and is the
  first pull request on the base, needing no alone-run.

Two parallel pull requests that change the lockfile or the same manifest conflict when the second
merges: its lockfile is regenerated on the new base by rerunning that phase's own commands, never
merged by hand, and its Verify rerun. `### Pull requests` says for each pair of parallel phases whether
they touch a common file and recommends a merge order: severity cleared, critical first, then the
smaller change first. Beyond parallel pairs, order whole stacks and parallel phases by the highest severity each clears, critical first; a parallel phase that is not part of a stack is placed where the serial order applies it when its severity ties or is lower, so the recommended order equals the serial apply order whenever that satisfies the severity rule (no replay needed then); when it differs, the replay rule applies; a parallel phase that clears nothing but is the stack parent of a phase that
clears copies is ordered by the highest severity its stack clears. `Clears` and `Open after` in the
Phases table hold for the serial run branch only, and the `### Pull requests` table gives each branch's
own copies open. When the recommended order differs from the serial apply order, the plan replays the
recommended order once in the dry run (each later change regenerated by its own commands on the new
base, Verify rerun), saves it under `evidence/dry-run/merge-order/`, and states that other merge
orders have no saved expectations and that after any regenerate the phase's Verify decides; when the
recommended order's end state equals the serial end state byte for byte, the plan says so. The serial run branch, with every phase applied in order and the final
verification run, stays the verified combined result and the reference for the final audit. When
alone-runs for every phase are unaffordable, classify by functional dependency first, alone-run the
phases that would be parallel in order of severity cleared, and stack any phase not proven alone on its
predecessor in apply order, with the reason "not proven alone". Never claim `parallel` without the
alone-run. With nothing published (no hosted repository or no grant) the topology is still decided and
documented, and the checkpoints are local branches and tags.

## Baseline phase

Phase `00` runs before any change, on a branch from the starting commit (default name
`zazzles/<run-id>`). Its first step establishes the tools every later command names (`audit`, the
package manager, the runtime, the container tool): an exact check command for each with its expected
output, the version the dry run used and the accepted difference written as a rule the executor can
test (exact, or the same major and minor), otherwise stop and report; the absolute path or variable the executor exports
(`guides/phase-writing.md`). A container image selected by a floating tag is held to a testable pattern,
never "a newer patch release". The audit binary's identity is its SHA-256 and the audit build in the
digest header, since its `version` output may be only `dev`. For a tool that changes during planning,
re-qualify it against the starting evidence (rerun the starting audit, compare with the saved digest),
pin its SHA-256, and rerun the dry run with it; phase 00 stops when the tool on disk differs. Then: create the branch; install
with the project's own policy (lockfile-frozen install, script and release-age settings unchanged);
run the build and test commands, found in the manifest scripts, CI files and README, each with its
working directory. When a check needs an external service, say how it is provided (the project's
container file, a test double, a hosted service the owner supplies) or mark it `not run` with the
reason. Save outputs as the baseline every later `## Verify` compares against (an executing run:
`evidence/run/phase-00/`). The Verify table of phase `00` is the list of checks: a check expected to
fail, or not run, says so in its row with the reason, and later phases expect the same failure, never
a pass, unless a phase regenerates, by the project's own documented command, the artefact a baseline
check compares: its Verify states the new expected result and why, and the regenerated file is part
of the phase's commit. A teaching or exploit test kept for a code phase is listed in
`evidence/kept-for-code-phase.md`, which phase `00` links.

## Final verification phase

Compare the baseline and final audit with `bounded` and `threshold` objectives, a
`severity_floor` of `high` and all projects/members. Reconcile approved deferrals using
Final objectives in `guides/phase-writing.md`. The reproduction check uses the dry-run digest's
copy list. For `Copies: partial (<reason>)` the phase cross-checks a zero result with the package
manager's own audit in the scopes audited and records the run condition. The phase also reruns the
baseline checks and compares them with phase `00`. A difference stops the phase and is reported with
both numbers; it is never explained away.

## Dry run

Preflight the deciding audit before writing detailed phase commands. Use When re-audit is
unavailable in `playbooks/audit-evidence.md` if the tool, source or run authority blocks it.
Write the held order and the evidence needed to lift each hold. Spend dry-run effort on viable
routes and useful disposable previews for the residual work.

Before the plan is frozen, run every command of every phase once, in order, in a disposable copy of
the checkout at the starting commit outside the target (a `git clone` into a temporary directory),
with the project's own install policy and the release-age policy of `## Run`. The dry run covers each
phase's steps (the last one commits), `## Verify` on that commit, the tag in `## Checkpoint` and `## Undo`, and starts the project's own
declared services when a check needs them, bound to loopback under a run-specific project name and
removed afterwards; a check that still cannot run says `Not verified: <reason>` at the top of its
`## Verify`, and a project script that cannot meet the loopback rule (it binds every interface or uses
a default project name) is not run: its assertions run against the loopback stack and the phase says
`Not verified as written` with the reason. `## Run` lists what the run writes outside the checkout
(package-manager and audit caches, container images and build cache, temporary files) and what
teardown leaves. Save the output under `evidence/dry-run/`, linked from the step that ran it. A failing
command is fixed in the plan; every phase's `## Undo` is run once, and at least one phase's `## Undo` is followed by a second apply (the retry proof), and say which phase proved the retry path. Nothing is applied to the target while planning:
the dry run in a disposable copy is planning, the baseline on the target is execution.

The reproduction check compares the affected copy set with the saved dry-run list on each branch.
The effect check in `guides/phase-writing.md` owns every claim of clearance.

When any phase waits for an answer, the dry run is run in the order the plan will really execute, with
the recommended answer applied (the waiting phase skipped when the recommended answer is "large,
specification first"), and the dry-run audit of that sequence is the prediction, and the plan states
both end states: with the waiting phase held (what the unattended run reaches) and with it applied.
The Summary's Phases table and Counts state the held end state when a phase is held by default.

In that run an audit is taken in the disposable copy after each change phase's commit as well as at
the end (the cache is warm), and each saved digest gives that phase's copies open and is what the
executor's per-phase Verify compares with. Output folders for the target are named per phase and per
attempt. After the last change phase run the audit command of `## Run` on the disposable copy with `--out` at
the same relative path the executor will use; copy the bundles into the target's ignored
`.zazzles/ephemeral/<run-id>/dry-run-audit/` and the digests into `evidence/dry-run/`, the last as the
prediction. An audit gap is a row whose Decision cell starts with `Audit gap:` in the decisions table. Counts and each phase's open after must agree with it. Where it differs
from what the starting digest predicted (a copy the digest left open is cleared, or one it cleared
stays), the plan follows the dry-run audit, says so under decisions and records an Audit gap line with
both numbers. Record the saved digest in the `Dry-run audit` row of `## Run`. If the audit cannot be
run (no network, no key), say so in that row; predictions stay those of the starting digest.

## Write the phase documents

Record and reuse the `--comparison-context` path from `## Run`.

Write each phase by `guides/phase-writing.md` and `templates/plan-phase.md`. `## Run` records the plan
time. Each expected result that depends on the registry or on advisory data on the day is the dry run's
(which release an in-range refresh selects, the count of affected copies). An executor that sees a
different resolution or audit count stops and reports (never "close enough"), and the Lead re-runs the
dry run and revises the plan. Add no resolution-pinning flag an ecosystem file does not document for
the tool version.

## Sign-off checklist

- [ ] The ledger has one line and one disposition per digest row, set member and left-open group, its
  copies sum to the affected total, and the phase order follows the digest (`needs:#n`, joint members).
- [ ] Every critical, high and known-exploited copy is cleared or has a named route; owner input lists
  only refactor sizes and weakness options, and each default taken is under decisions.
- [ ] Every command was run in the dry run, or its phase says `Not verified` with the reason; each
  phase cites the comparison objective, actual parent and comparison ID or its hold. Final
  bounded and threshold results reconcile to the ledger, including unaudited member lockfiles.
- [ ] Each crossed major has its `### Target line` rows and evidence, or the section says why none.
- [ ] No secret, `.env` value, raw audit cache or unfilled hint is in any plan document.
- [ ] Self-check: the planner opens the check table of the `zazzles-remediation-plan-review` skill (now,
  not earlier), walks it against its own plan, corrects what it finds and records the result in
  `Review status` (`Self-check: <date>, <n> corrected`).
- [ ] `scripts/plan-lint.sh .zazzles/runs/<run-id>` passes.
- [ ] The latest `.zazzles/runs/<run-id>/plan-review-<n>.md` is `ready` and names the SHA-256 of this `plan.md`. On `revise`
  the planner revises and a fresh reviewer reviews again, three rounds at most
  (`guides/checkpoints.md`, Plan review rounds). When the request reserves the plan review, the
  planner stops after the lint and says so.
