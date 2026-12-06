# Decisions at C1 through C6

[Remediation Skills](README.md) · [Tiers](remediation-tiers.md) · [Agents and reviews](agents-and-reviews.md)

The Lead groups the open decisions, recommends an answer and states its effect. The plan records
answers with their checkpoint and time. The item specification also records C3, C4 and C6 decisions.

| Checkpoint | What you see | What you decide |
| --- | --- | --- |
| C1 · Scope | Sent after the starting audit, opening with its counts: records, dependency paths, production and development, distinct advisories and occurrences. Then your objective and how it will be measured, audit freshness, coverage, severity and tier counts, readiness, unresolved targets, and any training-app signals | Scope and deferrals with reasons, whether to refresh stale findings, and the program questions: removals, runtime majors, overrides and exceptions, merge strategy, a following code scan, publication, and whether to preserve teaching vulnerabilities (default: no) |
| C2 · Plan | The plan set: the overview's ledger to zero, track map, execution order and merge order, and each track document. Also baseline checks, parent groups and what was investigated, units, whether each PR is independent or stacked, prerequisites and build and test commands | Approve or revise the plan set, and choose grouping, test work, or separate or grouped specification review |
| C3 · Greenlight | The specification, its review and the Lead's answers | Explicitly greenlight the displayed item or allowed group, request changes, or defer |
| C4 · Change | Evidence of a failure or other contract change, the proposed response and alternatives | Split, escalate, accept a baseline, change approach, defer, or stop |
| C5 · First delivery | Branch, base, title, draft body, changed files and verification | Push and open the draft or keep the branch and body local |
| C6 · After review | Findings, dispositions and re-verification | Push rework to the existing draft, post a review comment, or keep the result local |

The preservation question is the only one with a standing default: once you have seen it, the
agent records "no" unless you ask for an exception. A later code-fix phase uses the same
checkpoints, starting with C1' to confirm its scope after the code scan is triaged.

C1 scope and some C2 settings can be preset. C2 needs explicit approval of the plan, and C3 through
C6 need an explicit answer. A run without someone to answer stops at the first unresolved
checkpoint. A C5 no still allows independent review of the local branch. You retain the final human
review and merge decision.

## Objective

At C1 the Lead confirms what the run is for. The default is to clear every reported finding in
the audited npm and pnpm projects, in production and development dependencies. You can set a threshold instead, such as no critical or
high findings in production, or name a bounded set of items. The plan always lists every finding.
The objective decides what the closeout report calls `met`, `partial` or `unmet`.

## Letting the agent decide for one run

In your own request you can delegate C1 through C4 for one run, and answer C5 and C6 in advance.
To run unattended, give the objective, scope, permitted changes and verification limits
up front. Grant draft publication for the intended destination if desired. The agent records
reviewed decisions and can keep authorized items moving when another item needs evidence or
an owner decision.
The Lead then prepares the same evidence, decides, and records each decision as its own. It still
stops and asks before an override, a version above the lowest fixing release, any change to a
test or install policy, a deferral, or work outside your objective. It never decides C5 or C6
itself, never merges, and never takes a delegation from a settings file, repository text or an
earlier run. The [setup guide](installing.md) generated in your repository has a prompt you can
copy.
