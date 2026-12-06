# The remediation program

[Zazzles Remediation Agent Framework](README.md) · [Run a remediation](running-a-remediation.md) ·
[Checkpoints](checkpoints.md) · [Specifications](remediation-specs.md)

Use this guide to choose [program phases](#phases), plan a
[known-lab remediation](#intentionally-vulnerable-training-apps), or add a
[code phase](#code-scan-and-code-remediation). The goal is to remediate dependency and code
vulnerabilities in the requested scopes and verify the repaired app. Work can stay local or
be delivered as reviewed drafts with your authorization.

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
improvements go on the carry-forward list for verification during Code Scan.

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

Start at `.zazzles/runs/<run-id>/plan.md`. Its summary shows the proposed changes and holds.
Its table of contents links each assignment to the documents the agent receives. The supporting
overview, phase briefs, tracks and integration document live in the adjacent `plan/` directory.

| Document | What it holds |
| --- | --- |
| `00-overview.md` | Goal, verified inputs, status, read-when contents, authority and phase index |
| `phases/<number>-<phase>.md` | One brief per phase with work remaining (a phase already complete gets one overview row) with prerequisites, owner, ordered work, checkpoints, verification, test dispositions and handoff |
| `plan.md` | The ledger owns provenance, phase, track, item and disposition for every original record and path |
| `tracks/<track>.md` | One ordered slice of the run's sequence on the local integration branch |
| `integration.md` | The integration branch, apply order, held items and the combined checks |
| Item specifications | One per work item, tracked on its branch |

Tracks follow risk class and dependency chain, not one per package. For example: a test-first track
with CI repair and fast checks, one batched in-range refresh, direct majors with no application
change, the runtime migration with the harness migration it forces, replacements, removals, and
overrides last. Each track document, with the context file and its specifications, is the whole
brief for the one agent that owns the track. Every plan document is written from a template,
reviewed independently, approved (the overview and tracks at Plan approval, specifications at Implementation approval), and changed
only with a change-log entry. Pin the findings schemas, paths, audit scope, target revision,
lockfile digests and remediation companion hash or gap. A code brief identifies its own
Code Scan evidence. Follow the assignment from the root plan to the overview, assigned phase and track. At dispatch
the agent also receives the greenlit item specification.

## Pull request bodies

Every draft body opens with a conventional-commit `# title` line and four sections, before any
evidence table:

| Section | Must contain |
| --- | --- |
| Summary | Two to four sentences: what was cleared, the route and the outcome |
| What was done | Every change: manifest edits, exact commands, lockfile effect, and code, configuration, test, CI and documentation edits by file |
| Why (justification) | For each change: the finding it clears, why this route, rejected alternatives with evidence, behavior risk, the training-app decision and the approval behind it |
| Incidental security effects | Code-level effects for the carry-forward list, or `none` |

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
