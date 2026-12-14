# Code Scan and mixed work

Code Scan repairs require a separate handoff. Preserve the original fingerprint,
rule, source span, revision, affected callers, analyzer coverage and reproduction.
Plan focused behavior tests with a failing control. Obtain source-edit permission
and independent design review. An authorized verifier must rescan the exact
integrated revision, confirm coverage and check regressions. Missing analyzers or
excluded files keep the finding open.

## Select work from Scan evidence

For the initial baseline, [build the tools and reconcile the full report](scan-run.md)
before selecting a route or resolver. Keep all original callers in scope.

Keep the validated native report, independent job record and unmodified
`scan-inspect` output together. Pin their hashes before evaluation. For a
repair, require a bound item with `action` set to `repair` and permission
for the change. Check holds before editing. Keep investigation items open
until fresh Scan evidence supports a repair. Preserve excluded callers and
protected controls. A project standard guides implementation once the
finding exists. It cannot add work to the scan.

Give the implementer only the original `work_id`, status, relevant source
span and operation, caller contracts, applicable project rules, strategy
and ordinary behavior tests. Keep answer keys, expected findings, prior
solutions and evaluator hints out of planning, design and implementation.
If an evaluation is requested, a separate evaluator may check the frozen
run for missed findings. Route misses to scanner review. After a scanner
change, rebuild it, repeat reporting on the original inputs and recheck
the new inventory. Keep the old evidence. If an implementer sees evaluation
material, set the attempt aside and restart in a fresh context.

## Choose the repair

In the private plan, map the affected operation and each caller to an
expected result, a control and a rollback. Keep unrelated changes separate.
For shared code or contract changes, follow the [refactor design](migration.md)
and return here for source verification. Use the [regression checklist](behavior.md)
before editing.

- **Logging**. Follow `.zazzles/standards/sensitive-data-logging.md` via the
  project index and [settings guide](project-settings.md). Keep the event useful with a fixed message or approved fields.
  Use benign fixtures to check every argument and the event count on success
  and rejection. Keep sensitive values out of evidence. Check the downstream
  call and response against the contract.
- **Validation**. Establish the requirement first. Follow the target's
  indexed rule for the boundary and error behavior. The starter is
  `input-validation.md`. For a new framework, use `zazzles-spec-builder`
  and record the choice in the project standard. In `source_only`, hold
  work requiring a new dependency until authorized and verified.
- **Query parameters**. Follow the indexed database rule (starter
  `query-binding.md`). Check the same query, user boundaries, intended results
  and rendered form. Record whether the original finding remains.
- **Text output**. Follow the indexed renderer rule (starter `text-output.md`).
  Check literal text, normal interaction and every variant sharing the renderer.

Keep independent proof for other operations. A test for one route cannot
establish the behavior of a sibling.

## Follow a caller through an edit

Use the installed `remediate` command for the following read-only steps. Check
`--help` for the available operations. Before editing, arrange a full
independent baseline job and a comparable candidate job. Record the job ID,
repository, revision, tree, executable, applied scope, policy and objective
digest independently of the reports. Keep job records and original reports
outside the target. Check every recorded input against its pinned revision.
If a capture is missing or stale, preserve it as history and obtain a fresh
job under the existing grant. Never backfill pins. If unavailable, name
the missing evidence and continue unaffected work.

1. Check the pinned objective. Keep each clean, self-contained Git checkout
   at its recorded HEAD and tree through verification. The reader rechecks
   every revision. A linked worktree or an archive cannot establish binding.
   Keep generated files and test output outside these checkouts.
   For combined work use the verified integrated dependency revision.
   For explicit source-only work use the requested base. Preserve all
   prior work and histories even after a queue clears.
2. Use `scan-inspect` to bind the baseline. Look up one finding, then read
   the exact invocation, operation and claim for each caller. Include folded
   members, linked work, checks, exclusions and prior decisions. Look for
   `coverage_incomplete` with the exact `work_id` (`sc-…`) as its subject.
   A subject beginning with `row:` identifies an inventory coverage row.
   `confirmed_vulnerability` and `poor_practice` enter repair.
   `needs_review`, `needs_evidence` and `supported_potential` enter
   investigation. Preserve protected claims as controls. A focused assessment
   on unchanged baseline source adds investigation evidence. Keep the
   original classification and use full independently bound captures for
   comparison and verification. Plan a failing regression check, normal
   behavior and an unaffected control.
3. Once authorized, make one small change. Repeat the tests and rescan the
   affected caller. [Check the operation and judgment](#recheck-the-same-operation).
   If its ID changed, retrieve a fresh full inventory.
   Run `scan-locate` with a private JSON request containing `schema` set to
   `zazzles.agent.scan-location/v1` and the original and current complete
   bind requests in `before` and `after`. Look up each retained origin
   separately. Omit `carry_forward` even when empty. Retain those references
   for comparison and verification. Use `current_entry_id` only to read
   current evidence. A null destination requires investigation.
4. Read `holds` on exit 2. Each reason applies to its original entry or to
   the whole inventory. For `entry_ambiguous`, retain every competing registration for review.
   For incomplete scope, recover the full run. For a missing entry, examine
   moves, removal and coverage. Never select the first candidate or close
   work because a finding disappeared. Check the equivalent method, path,
   registration, caller and claim before repeating a focused rescan.
5. Use `scan-compare` on the original and trial evidence. Preserve remaining
   callers and new observations. For each disappearance retain the original
   work ID and missing relation. Check the [original action](#review-a-missing-claim)
   before requesting a disposition.
6. Run `scan-verify REQUEST.json` in `batch` mode before integration. Set
   `work_ids` to a nonempty list of distinct original IDs sorted bytewise.
   Keep the full objective, caller inventory and history. Use independent
   job records and caller proof.
   Reserve the `final` purpose for integrated verification. For explicit
   `source_only` work, combined readiness remains unavailable.
7. Read `source.state`, `source.reasons` and `holds`. Exit 0 can mean zero
   accepted repairs. The `repairs_accepted` count covers the entire history,
   including work outside the selection. For each original `work_id`, find
   its row in `history` and count it only when its `state` is `accepted`.
   A missing row or receipt leaves the decision open. Check the same fields
   again after integration.
8. Run `scan-verify` in `final` mode on the integrated revision. Omit `work_ids`.
   Require a fresh full capture of the original objective with independently recorded
   `purpose` set to `final`, plus independent behavior and review evidence.
   For combined work require a fresh, independently accepted Audit execution
   covering both scopes (`all_dependencies` and `production`) on that exact
   commit and tree. Never reuse the integrated baseline execution.
   A recurrence requires prior acceptance and behavior
   proof under the original identity. An unaccepted repair stays open.

## Recheck the same operation

Compare the same entry, invocation, family, policy and operation on both
revisions. Preserve the original full runs. Run `scan-inspect --evidence REQUEST.json`
on each and match the item's `use_id` in `judgments`. Follow `reused_from` within
that capture. Missing rows and false `execution_complete` leave judgment
inconclusive. Check splits, follow-ups, stop reasons and `judgment.counts`
in `scan-run.json`. Join the exact use in `judgment.uses`. Read the actual
assessment in `findings.json`. Reconcile provider attempts separately.

- **Skipped.** Read the gate. Resolve `family_filter`, `request_cap` or
  `request_preflight` within the grant. For `evidence_gate`, obtain the
  missing evidence first. An `observation_only` use requires separate proof.
  For failed or unrun cases resolve the recorded failure or stop. Rerun
  the same eligible use when authorized and retain both attempts. Keep
  policy changes separate and refresh the comparable pair. Never broaden
  scope, switch providers or repeatedly retry an unchanged gate.
- **No candidate.** Zero requests give no new verdict. Check the original
  claim's `coverage_row_ids`, corresponding current rows, exclusions and
  independent behavior. For a declared logging check, read
  `check_matches[].logging_privacy.outcome` in `findings.json`.
  An `approved_event` supports that event only. Retain generic coverage
  holds and follow the missing-claim review below.
- **Completed or reused.** Read the answer and its limits. Trace reuse to
  the completed origin. If the finding remains, distinguish a failed fix
  from missing evidence. Correct the affected layer, repeat the regression
  and recheck the same caller before reporting progress.

## Review a missing claim

Check coverage and lineage first. A scoped absence, ambiguous move or
unbound report leaves work open. Keep independent application test results
separate from verification credit. Follow the original intake action.

### `investigate`

A Review item needs an independent `investigation` disposition for the
exact comparison that raised it. Retain every earlier unresolved review.
If the observation simply disappears, `claim_missing` remains held even
after that disposition. A passing test and a removal record earn no repair
credit for this transition. Preserve the original classification.

If the work later becomes actionable, retain that capture. Use it as the
before side for discriminating caller tests against observed protection.
Resolve earlier investigations, prove coverage and require independent
acceptance for every affected caller before counting a repair.

### `repair`

For an eligible removal with measured coverage, require behavior proof for
each caller and an independent `remove` disposition bound to the original
finding, exact comparison, capture pair and behavior references. Verify
any claimed replacements are protected. List continuing callers and require
a separate `retire` disposition for each discontinued caller.

A removal ready for review still needs independent `accept_repair` decisions
for each caller on that evidence. Count one accepted original work item once
every affected caller meets the evidence and acceptance requirements. Report
the verifier's accepted count and remaining holds separately. A returning
caller after an unaccepted trial cannot establish recurrence.
