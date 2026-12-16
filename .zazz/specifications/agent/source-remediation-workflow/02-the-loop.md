# 02 — The loop

Parent: [Source remediation workflow](README.md). This is the content of the installed `references/workflow.md` (at most
150 lines, agent voice). [04](04-flow-page.md) explains the same loop to owners. Per-item rules stay in
`references/sources.md`, the cards and `references/shared-code.md`. This file says in which order, where and by whom.

## 1. Roles

| Role | Who | Does | Never |
| --- | --- | --- | --- |
| Owner | A person on the application team | Sets team settings and scope, answers questions with `review answer`, reviews drafts, merges | Is replaced by an agent's answer |
| Operator | The owner or a person they name | Holds the decision-model key and starts judged scans, unless the settings let the lead start them | Gives the key to an agent session |
| Lead agent | One agent per run | Plans from the report, assigns batches, owns the run plan and the review log, checks every diff against the log, rescans, writes the run report | Repairs an item it later verifies |
| Repair agent | One per batch | Reproduces, repairs or records `no_change` or `needs_owner`, writes tests, calls `review check`, `start`, `finish`, `record`, opens the draft | Edits a file another batch owns; reads answer keys |
| Reviewer | An independent agent or person | Reviews the draft's diff and tests, posts comments | Wrote the draft |
| Verifier | An independent agent or person | Checks each item by behavior (attack input, ordinary input, reach question, unaffected control) and records the result in the log | Wrote or reviewed the repair |

## 2. Steps

| Step | Who | Inputs | Outputs |
| --- | --- | --- | --- |
| 1 Prepare | Lead | Installed tools; `remediation-workflow.md`, `project-preferences.md`, `index.yaml`; the target's own agent rules; the review log and plans restored from the place the settings name (§4) | Run plan; the base commit. With Audit evidence, the [dependency loop](../../../../agent/assets/remediate/references/dependencies.md) runs first and the source loop starts on its integrated commit |
| 2 Full scan | Operator or lead | Base commit in a full clone (§3); provider and model from the settings | Saved pair with run manifest, a job record, a bound `scan-inspect` intake |
| 3 Map | Lead | Intake; packets for every work item; `shared_code` and `shared_places` ([06](../../scan/remediation-strategies/06-shared-code.md)); strategies; the triage list in `sources.md` | Run plan: shared places with their decision (06 §8), batches (one per shared place, then one per entry), order, file ownership. `review check` for every item |
| 4 Shared places | One repair agent per place | The place, every caller in the code (06 §8.1), the cards of its items | One draft per place with a check per caller; log entries for its items |
| 4r Review shared | Reviewer, then the repair agent | The shared draft | Review, fixes and a passing re-review on its final head. Nothing is rescanned on it or stacked on it before |
| 5 Rescan shared | Operator or lead | The shared draft's reviewed head in a full clone; the entries of the place | Judged scan of those entries only; packets for the next step |
| 6 Entry batches | One repair agent per batch | Packets of the batch; cards; standards; the reviewed shared draft as parent where the entry calls a shared place | One draft per batch; log entries |
| 6r Review and fix | Reviewer, then the repair agent | The draft | Comments; fixes; re-review of the final head before anything is stacked on it |
| 6l Lead oversight | Lead | Diff, log, tests | Every changed application file has a logged attempt; every item has an outcome; no item closed for lack of a finding |
| 7 Small rescan and verify | Lead, then verifier | Draft head in a full clone; entries of the batch | Judged rescan of those entries (evidence only); a verifier result for every item |
| 8 Report and save | Lead | Log | `review report` writes `REPORT.md`; the drafts list with their stack order; log and plan saved to their named place. Each draft repeats its own questions without private content |
| 9 Merge | Owner | Drafts, `REPORT.md` | Merges branch by branch in stack order; answers questions |
| 10 Full rescan | Operator or lead | The merged commit in a full clone | A new full scan, compared with the last under the conditions of [05 §13](05-automation.md#13-comparing-scans-over-time); the next cycle starts at step 3 |

Step 6 also covers triage: an eligible Review item in the batch ends with a disposition like any other item.

### 2.1 A batch

One entry: an HTTP method and path, a GraphQL resolver, a gRPC method, or a browser entry. All its items go to one repair
agent, who plans the linked items together (`sources.md`, "Read the packet"). A batch above the settings' item count is
split by item, never by file of one item. A shared-place draft is exempt from the item count and stays under the
review-unit limits of `docs/agent/planning-review-units.md`.

### 2.2 Parallel work

Repair agents own disjoint files. The lead assigns a shared file to one batch at a time. An entry whose file another batch
owns waits. Agents may work in linked worktrees or clones the target's rules allow; the review log is one absolute path
for all of them.

## 3. Clones and binding

`remediate` binds a capture only in a self-contained Git checkout at the recorded commit and tree. It refuses a shallow
clone, a linked worktree, grafts and object alternates (`agent/internal/codescan/git.go`). Binding also needs an
independent job record (`sources.md`, "Follow a caller through an edit"), and no installed command writes one.

- Every scan whose result is bound, compared or verified runs in a self-contained full clone at the exact commit, with
  `--run-manifest`, and the operator or lead writes its job record. A job-record writer is missing work ([05 §12](05-automation.md#12-missing-abilities-separate-work)).
- Repair agents may work in worktrees; their drafts are scanned from a full clone of the draft head.
- A scheduled CI scan is a report for people. The lead binds it only when it was taken in a full clone with a job
  record; otherwise the lead runs the full scan itself.

## 4. Where the state lives

The run's state never lives in a chat or a disposable machine.

- The review log and the run plans live in one durable private place that `remediation-workflow.md` names, outside Git.
- An unattended run on a fresh machine copies them from that place before work and back after. One run per application
  at a time. Before copying back, compare the stored log's `head` with the one restored at the start; when they differ,
  stop and ask the owner.
- A lead that finds no log where the settings say one exists stops and asks the owner. It never runs `review init` again
  for an application that had a log.

## 5. Stacking and changed parents

- A draft is reviewed, fixed and passes re-review on its final head before a rescan runs on it or another draft is stacked
  on it.
- A pushed branch is never force-pushed. Carry a change upward by merging the parent into the child, not by rebasing.
- Merging a parent or resolving a conflict by taking both sides unchanged is not an attempt. Any other edit of an item's
  code needs `start`.

| Parent | What the lead does |
| --- | --- |
| Changed by review fixes | Merge the new parent head into each child; rerun the child's tests; rescan the child's entries in a full clone and bind again; `review check` gives `possible` for moved items, confirmed with `continues`; review the child again on its new head; the verifier checks the child's items again on the new head |
| Merged with a merge commit | Retarget the next child's base to the integration branch; nothing else changes |
| Squash-merged | Merge the integration branch into the child; resolve; then as for changed parents. The final verification after the merges uses the baseline and the full rescan on the merged commit only. Draft captures stay as evidence for their drafts and are not put in that chain |
| Rejected or closed | Hold every child. Record the owner's words with `review answer` for the shared items (`change` gives three new attempts; `leave`). Start a new branch from the base and re-apply each child's own commits, or add a revert of the parent's commits on the child as a new commit; never force-push. Close the old draft with a link to the new one. Items whose proof relied on the parent get `recheck`. Start a new capture chain from the baseline. The lead decides again with 06 §8.3; review and verification run again on the new head |

## 6. Shared attempts

A failed shared attempt counts for every item its `start` request names (04). After one failed shared attempt the lead
decides again with 06 §8.3 before another shared attempt. After the third, the owner is asked whether to repair per caller.

## 7. Supported entry kinds

The scanner enters HTTP, browser, GraphQL and gRPC entries (`--entry-kind` in `scan/cli/main.go`). The language and
framework pages under `docs/scan/` say which frameworks within each. A queue consumer, scheduled job, command-line script
or other entry the scanner does not register produces no finding of its own.

- The team lists such code in `remediation-workflow.md` under "Entries the scanner does not enter".
- When it calls a shared place, it is a caller like any other and needs its own check (06 §8.1).
- Otherwise it is outside this loop. The flow page says that a clean report says nothing about it.

## 8. Rules a team cannot change

The installed guide states them and a test fails when one is removed:

1. Independent review of every draft on its final head before anything is rescanned on it or stacked on it.
2. Independent verification of every item by behavior. A rescan is evidence, not the judge.
3. Proof by tests: a failing test before a repair; for `no_change`, a pinning test and a negative control.
4. The reach question for every caller.
5. At most three failed attempts for an item over all runs. Only the owner's answer adds attempts.
6. No item is closed, hidden, skipped or downgraded to finish a run. Confidence informs and never decides.
7. Drafts only. The owner marks ready and merges. A pushed branch is never force-pushed.

A team setting or standard that contradicts one of these rules is recorded by the lead as a conflict in the run report and
not followed.

## 9. When to stop

| Level | Stops when | What remains |
| --- | --- | --- |
| Item | 04 §4.1: `no_change` with proof, `repaired` and verified, `needs_owner`, or three failed attempts | The item stays reported until the scanner and verification agree; the log keeps it |
| Batch | Every item has an outcome, or its shared parent was rejected | Open items go to `REPORT.md` |
| Run | All batches have outcomes; or the settings' item limit is reached; or a judged scan stopped for an account failure or outage (exit 1); or the owner stops it | Unstarted batches are listed as not started |

## 10. Resume after a reset

1. Restore the log and plans from their named place; read the plan and the settings.
2. For each agent that was working: confirm it has stopped (its host shows no running session) before touching its items.
   Then end its open attempts with `finish` and `failed` (04 §4.2), which uses one attempt each.
3. Run `review check` for every item of the plan and read the drafts' state with the host's tools.
4. Continue at the first batch without an outcome. A batch whose parent changed follows §5 first.

## 11. What the loop uses

| Part | Used in | For |
| --- | --- | --- |
| `scan-packet` | Steps 3, 4, 6 | Every repair agent gets the packets of its batch, never the whole report |
| `shared_code` and `shared_places` ([06](../../scan/remediation-strategies/06-shared-code.md)) | Step 3 | Which batches are shared places, and the callers each must prove. An item can meet several places. Middleware is listed only after 06c; until then the lead searches for it (06 §8.1) |
| `finding.strategy` and the cards ([02](../../scan/remediation-strategies/02-strategy-cards.md)) | Steps 4, 6 | The repair of the pattern; the reproduction table first |
| `model_answers` ([00](../../scan/remediation-strategies/00-model-confidence.md)) | Steps 4, 6 | What to check first. Never an order of work and never a reason to skip |
| `review check`, `start`, `finish`, `record` ([04](../../scan/remediation-strategies/04-attempt-limit-and-review-log.md)) | Steps 3 to 7 | Whether to work on an item now; attempts; outcomes; verifier results |
| `review report` | Step 8 | The owner's one page after the run |
| `scan-compare`, `scan-verify` | Steps 7, 10 | Evidence for verification, under the conditions of [05 §13](05-automation.md#13-comparing-scans-over-time) |
