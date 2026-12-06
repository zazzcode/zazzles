# The remediation program

[Zazzles Remediation Agent Framework](README.md) · [Run a remediation](running-a-remediation.md) ·
[Checkpoints](checkpoints.md) · [Specifications](remediation-specs.md)

The overall goal is to remediate every security vulnerability in your application, both
dependency findings and code findings, using best practice. The result is a reviewed, verified set
of draft pull requests that leaves zero open findings in every scanned scope. Dependency
remediation is one phase of that program.

## Phases

Each phase has an input, numbered deliverables, an exit criterion and a checkpoint. A phase is done
only when its deliverables exist and its exit criterion is met.

| # | Phase | Key deliverables | Exit criterion | Checkpoint |
| --- | --- | --- | --- | --- |
| 0 | Dependency audit (step zero) | A committed root `.gitignore` rule for `.zazzles/ephemeral/`; `findings.json` and its remediation companion in a fresh folder there, the exact audit command, a reproducible re-run and the native audits | Fresh audit of a clean commit reproducible | — |
| 1 | Program intake | Goal, scopes, authority and training-app decision in the plan, decided with the audit's counts in hand; a context file of facts and your directives | Every C1 question answered and recorded | C1 |
| 2 | Dependency remediation | Regression baseline, plan set, draft pull requests, combined candidate, closeout and carry-forward list | Baseline green or its failures recorded; combined candidate re-audit clean in production and development scope, all gates green, closeout reviewed | C2 to C6 |
| 3 | Code scan | [Code Scan](../scan/README.md) findings on the Phase 2 combined candidate, triaged against the carry-forward list | Every finding marked fix, false positive or accepted | C1' |
| 4 | Code-fix remediation | Plan set, a failing test before each fix, draft pull requests, combined candidate, code closeout | Re-scan shows no open in-scope findings; dependency re-audit still clean | C2 to C6 |
| 5 | Final verification | Final re-audit and re-scan on one candidate, program closeout with merge order, metrics | Zero open findings in every scope, or each residual approved by you | Your sign-off |

Phases 2 and 4 use the same machinery: a plan set built from specifications, one agent per track,
independent review, draft pull requests and a combined candidate. Phase 3 scans the output of
Phase 2, so it never reports what the dependency upgrades already fixed. The installed skills
carry out Phases 0 to 2 today and apply the same evidence rules to the final verification.

## Intentionally vulnerable training apps

At intake the Lead looks for signs that the target is a deliberately insecure training app, such
as OWASP NodeGoat or Juice Shop: the project's name or README, manifest notes, tutorial routes,
tests that pass only while a vulnerability works, or a "do not deploy" disclaimer.

When it finds one, keeping the intentional vulnerabilities is **not** a requirement by default. The
goal stays to remediate everything. The C1 question states the default and asks only for an
exception: "Preserve the teaching vulnerabilities? Default: no." With the default, the agent takes
the simplest best-practice route even when it changes a teaching vulnerability, accepts safer
defaults such as escaping by default, and adds no work whose only purpose is to keep a
vulnerability working. A test that only asserts insecurity is removed or rewritten as its own
approved item. If you ask for preservation, each affected specification records the preserved
behavior as an invariant and the pull request body names it.

Code-level weaknesses that a dependency route fixes along the way go on the carry-forward list.
The code scan verifies them and skips them. Fixing something early is less work later, not scope
creep.

## The plan set

A remediation phase is planned as a set of linked documents in `.zazzles/runs/<run-id>/plan/`,
built from the full ledger in `plan.md`:

| Document | What it holds |
| --- | --- |
| `00-overview.md` | Summary, authority and directives, the ledger to zero, track map, execution order, merge order and the integration gate |
| `tracks/<track>.md` | One parallel group (independent items from one base) or one stacked series (each layer on the one below) |
| `integration.md` | How the combined candidate is built and verified |
| Item specifications | One per work item, tracked on its branch |

Tracks follow risk class and dependency chain, not one per package. For example: a test-first track
with CI repair and fast checks, one batched in-range refresh, direct majors with no application
change, the runtime migration with the harness migration it forces, replacements, removals, and
overrides last. Each track document, with the context file and its specifications, is the whole
brief for the one agent that owns the track. Every plan document is written from a template,
reviewed independently, approved (the overview and tracks at C2, specifications at C3) and changed
only with a change-log entry.

## Pull request bodies

Every draft body opens with a conventional-commit `# title` line and four sections, before any
evidence table:

| Section | Must contain |
| --- | --- |
| Summary | Two to four sentences: what was cleared, the route and the outcome |
| What was done | Every change: manifest edits, exact commands, lockfile effect, and code, configuration, test, CI and documentation edits by file |
| Why (justification) | For each change: the finding it clears, why this route, rejected alternatives with evidence, behavior risk, the training-app decision and the approval behind it |
| Incidental security effects | Code-level effects for the carry-forward list, or `none` |

Evidence follows: audit delta, residual copies with their controllers, lockfile changes, overlaps
with other pull requests, verification, rollback and the decision trail to the specification. A
body lint checks these sections, the absence of local run paths and stale commit IDs before review.

## Worked example

On OWASP NodeGoat, a timed run planned about twenty per-package pull requests and took about fifty
agent runs. Grouped by risk class, the same work maps to six tracks: a test-first track, a parallel
group of in-range production refreshes, a parallel group of development-tooling changes, a stacked
runtime migration with its browser-harness upgrade, a stacked series of removals, and a stacked
template-engine replacement. Two items that needed several unmerged prerequisites were verified
only in the combined candidate. The track map would have shown that before implementation began.
