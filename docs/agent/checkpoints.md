# The six decision points

[Remediation Skills](README.md) · [Tiers](remediation-tiers.md) · [Agents and reviews](agents-and-reviews.md) ·
[Glossary](README.md#glossary)

A run stops at six decision points, where you decide. The skill files call a decision point a
checkpoint. The Lead groups the open decisions, recommends an answer and states its effect. The plan
records each answer with its decision point and time. The item specification also records the
go-ahead, change-of-course and after-review decisions.

| Decision point | What you see | What you decide |
| --- | --- | --- |
| **Scope (C1)** | Sent after the starting audit, opening with its counts: records, dependency paths, production and development, distinct advisories and occurrences. Then your objective and how it will be measured, audit freshness, coverage, severity and tier counts, readiness, unresolved targets, and any training-app signals | Scope and deferrals with reasons, whether to refresh stale findings, and the program questions: removals, runtime majors, overrides and exceptions, merge strategy, a following code scan, publication, and whether to preserve teaching vulnerabilities (default: no) |
| **Plan approval (C2)** | The [plan set](remediation-program.md#the-plan-set): the ledger to zero, track map, execution order and merge order, and each track document. Also baseline checks, parent groups and what was investigated, units, whether each PR is independent or stacked, prerequisites and build and test commands | Approve or revise the plan set, and choose grouping, test work, or separate or grouped specification review |
| **Go-ahead per change (C3)** | The specification, its review and the Lead's answers | Explicitly greenlight the displayed item or allowed group, request changes, or defer |
| **Change of course (C4)** | Evidence of a failure or other contract change, the proposed response and alternatives | Split, escalate, accept a baseline, change approach, defer, or stop |
| **Publish (C5)** | Branch, base, title, draft body, changed files and verification | Push and open the draft, or keep the branch and body local |
| **After review (C6)** | Findings, dispositions and re-verification | Push rework to the existing draft, post a review comment, or keep the result local |

A remediation request includes in-scope intentional vulnerabilities by default. An explicit
preservation exception stays visible in the plan and closeout. The code phase has its own scope
decision, Code scope (C1′), where you record the scope after Code Scan findings are triaged.

For an interactive run, you settle the open decision points. For unattended remediation, the
Lead records reviewed decisions within the grant. A local-only delivery answer permits
independent review of local branches and draft bodies. You retain publication and merge
authority.

## Objective

At Scope (C1) the Lead confirms what the run is for. The default is to clear every reported finding in
the audited npm and pnpm projects, in production and development dependencies. You can set a threshold instead, such as no critical or
high findings in production, or name a bounded set of items. The plan always lists every finding.
The objective decides what the closeout report calls `met`, `partial` or `unmet`.

## Letting the agent decide for one run

Telling the agent to remediate unattended on a named target authorizes ordinary local
decisions at Scope (C1) through Change of course (C4) within the requested scope. Name the
decision points you want to keep, if any. The Lead records decisions and runs the same
independent reviews. An audit or planning request produces evidence or the plan and stops
before fixes.

Ordinary work includes supported exact-pin or major upgrades needed for clearance and the
associated behavior-preserving changes. Retiring a teaching scenario includes updating its
own expectations, fixtures and checks. Give separate approval for package-manager
overrides, vendored patches, prerequisites outside scope, waivers, and unrelated changes
to checks. For Publish (C5) and After review (C6), give exact draft publication authority or keep
work local. A setting, a previous run, or a repository note cannot grant that authority.

See the [worked local run](running-a-remediation.md#worked-local-run-for-a-known-vulnerable-lab).
