# The remediation program

[Remediation Framework](README.md) · [Run a remediation](running-a-remediation.md) ·
[Checkpoints](checkpoints.md) · [Specifications](remediation-specs.md)

Use this guide to choose [program phases](#phases), plan a
[known-lab remediation](#intentionally-vulnerable-training-apps), or add a
[code phase](#code-scan-and-code-remediation). The goal is to remediate dependency and code
vulnerabilities in the requested scopes and verify the repaired app. Work can stay local or
be delivered as reviewed drafts with your authorization.

## Unattended mixed runs

From the target root, start at `.zazzles/docs/remediation/automation.md`. Give
the job the exact revision, authorized sources, allowed effects, policy,
private evidence directory and accepted checkpoint. The operator can request
a read-only pass first.

```text
Use the installed workflow preview. Reconcile both sources on the same candidate.
Use dependency-loop.md for the signed dependency run and code-scan-loop.md
for the separate Code Scan ledger. Keep approval waits and coverage gaps visible.
Continue independent work. Return the verified IDs, outstanding IDs, evidence
locations and retry triggers. Do not publish or merge.
```

The preview journal accepts dependency findings only. Carry incidental source
changes to the configured [Code Scan phase](#code-scan-and-code-remediation).
Use the saved code report and compare rule, location, caller coverage, behavior
and the rerun on the candidate. Preserve original IDs across moved files.

For example, if dependencies verify but the code report excludes one caller,
report the dependency result for that revision and keep the code item open.
Name the owner who can restore coverage and the report needed to resume.
If a later repair changes the tree, refresh both sources before combined closeout.
A missing helper holds the dependent step. Work with its own evidence and
authorization can continue.

The following phase table describes the default program.

## Phases

Each phase has an input, numbered deliverables, an exit criterion and the checkpoints it uses. A phase is done
only when its deliverables exist and its exit criterion is met.

| # | Phase | Key deliverables | Exit criterion | Checkpoints |
| --- | --- | --- | --- | --- |
| 0 | Dependency audit (step zero) | A committed root `.gitignore` rule for `.zazzles/ephemeral/`; `findings.json` and its remediation companion in a fresh folder there, the exact audit command, a reproducible re-run and the native audits | Fresh audit of a clean commit reproducible | — |
| 1 | Program intake | Goal, scopes, authority and teaching-app decision with the audit counts; context and directives | Decisions and any blockers recorded | Scope |
| 2 | Dependency remediation | Regression baseline, plan set, local or published drafts, combined candidate, closeout and carry-forward list | Baseline green or its failures recorded; combined candidate re-audit clean in production and development scope, all gates green, closeout reviewed | Plan approval to Review follow-up |
| 3 | Code scan | [Code Scan](../scan/README.md) findings on the Phase 2 combined candidate, triaged against the carry-forward list | Every finding marked fix, false positive or accepted | Code scope |
| 4 | Code-fix remediation | Plan set, defensive regression evidence, reviewed fix branches, combined candidate, code closeout | Re-scan shows no open in-scope findings; dependency re-audit still clean | Plan approval to Review follow-up |
| 5 | Final verification | Final re-audit and re-scan on one candidate, program closeout with merge order, metrics | Zero open findings in every scope, or each residual approved by you | Your sign-off |

Phases 2 and 4 use the same planning, specification, independent review and integration
principles. Phase 3 scans the combined dependency candidate and reconciles the carry-forward
list. The installed dependency skill executes Phases 0 through 2 and consumes Dependency Audit
findings. Use the separate Code Scan workflow and its findings for the code phase.

## Intentionally vulnerable training apps

A remediation request includes intentionally vulnerable findings in the requested phase.
A separate benchmark or reference lab retains its teaching pins and vulnerable scenarios.
On the named remediation fork, source-lab rules that document those pins describe what the
agent should retire. List any scenarios you want to preserve explicitly. If the target or an
applicable preservation instruction remains ambiguous, the agent holds the affected item
while continuing independent work.

Use a dedicated retirement item to preserve historical IDs, update active metadata and
generated expectations, and replace insecurity-only checks with defensive and ordinary
behavior checks. Preserve unrelated assertions. In the dependency phase, incidental code
improvements go on the carry-forward list for verification during Code Scan. A dependency phase
changes application code only as far as its dependency change requires. Each phase after `00` lists the
known code weaknesses in the code it rewrites and defers them to the code scan, which starts from
them as known points to confirm; the committer can choose to fix one in that phase instead.

## Code Scan and code remediation

Start this phase when code remediation is in the requested scope. Use the configured
[Code Scan workflow](../scan/README.md) on the pinned dependency candidate and preserve its
finding evidence. Reconcile known in-scope scenarios against the scan and credible
independent evidence. A missing scanner finding does not establish that a known scenario
was repaired. Triage findings and record preservation exceptions before handing the
scope to the code-fix implementer.

Apply the same retirement policy to intentionally vulnerable application code in scope. The
code-fix phase starts with a test-update item that revises the code-level exploit-positive tests
recorded in the carry-forward list, before the code-scan findings are remediated.
Choose defensive fixes and verify the repaired protection and ordinary application
behavior. Re-run the configured Code Scan and relevant dependency audits on the combined
candidate. Record remaining findings, uncovered surfaces and the status of each gate.

## The plan set

Start at `.zazzles/runs/<run-id>/plan.md`. Its summary opens with what needs your decision: the size
of a refactor, and any code weakness the plan offers to fix (unanswered, it stays with the code
scan). It then shows the counts, what stays open and a table of phases. Each
phase is one document in the adjacent `plan/phases/` directory.

| Document | What it holds |
| --- | --- |
| `plan.md` | Summary (owner input, counts, left open, phases), the run facts, the decisions taken on a default, the copy ledger that gives every affected copy one disposition, and revisions |
| `plan/phases/<nn>-<slug>.md` | One work order per phase: goal, dependencies, audit rows and copies, steps with exact commands or edits, checks with the expected audit result, what to do when a step fails, undo and checkpoint |
| Item specifications | One only for a refactor you sized large, tracked on its branch |

Phase `00` is the baseline and the last phase is the final verification, which audits the result and
compares it with the plan's predictions. The planner runs every command once in a disposable copy
before the plan is frozen and saves the output under `.zazzles/runs/<run-id>/evidence/`. Phases
follow the digest's order: runtime prerequisite, removals, the refresh set, bumps, majors,
parent-led moves and overrides, then replacements. One executor applies one phase document exactly,
commits it and writes a checkpoint description that becomes the draft pull request body when you
grant publishing. Before the review, the planner checks its own plan against the reviewer's
checklist, then a structural lint (`scripts/plan-lint.sh`) runs. A plan is approved only when an
independent reviewer returns `ready` on the plan as it stands. It is never approved with a material
finding left open. Each round uses a fresh reviewer that has not seen earlier reviews, and the reports
are saved as `.zazzles/runs/<run-id>/plan-review-<n>.md`. On `revise`, the planner revises the plan
and it is reviewed again, at most three rounds. A second revision is allowed only when the remaining
material findings are text fixes that change no predicted result. Otherwise the run stops and you get
the open findings. Pin the findings schemas, paths, audit scope, target revision, lockfile
digests and remediation companion hash or gap in the plan's `## Run` section. A code brief identifies
its own Code Scan evidence.

## Pull request bodies

Every draft body opens with a conventional-commit `# title` line and four sections, before any
evidence table:

| Section | Must contain |
| --- | --- |
| Summary | Two to four sentences: what was cleared, the route and the outcome |
| What was done | Every change: manifest edits, exact commands, lockfile effect, and code, configuration, test, CI and documentation edits by file |
| Why (justification) | For each change: the finding it clears, why this route, rejected alternatives with evidence, behavior risk, the training-app decision and the approval behind it |
| Incidental security effects | Code-level effects for the carry-forward list, or `none`; under `Left for the code scan`, the code weaknesses the pull request's phases left |

Evidence follows: audit delta, residual copies with their controllers, lockfile changes, the
sequence it starts from, verification, rollback and the decision trail to the specification. A
body lint checks these sections, the absence of local run paths and stale commit IDs before review.

## Worked example

On OWASP NodeGoat, a timed run planned about twenty per-package pull requests and took about fifty
agent runs. Grouped by risk class, the same work maps to six tracks in one ordered sequence: a test-first
track, in-range production refreshes, development-tooling changes, a runtime migration with its
browser-harness upgrade, a series of removals, and a template-engine replacement. Each item
starts from the integration head after the one before it, so its numbers are known before
implementation begins.
