# Decisions at C1 through C6

[Remediation Skills](README.md) · [Tiers](remediation-tiers.md) · [Agents and reviews](agents-and-reviews.md)

The Lead groups the open decisions, recommends an answer and states its effect. The plan records
answers with their checkpoint and time. The item specification also records C3, C4 and C6 decisions.

| Checkpoint | What you see | What you decide |
| --- | --- | --- |
| C1 · Scope | Audit freshness, coverage, severity and tier counts, readiness and unresolved targets | Scope and deferrals with reasons, plus whether to refresh stale findings |
| C2 · Plan | Units, grouped or standalone PRs, order, prerequisites and build and test commands | Approve or revise the plan, and choose grouping, test work, or separate or grouped specification review |
| C3 · Greenlight | The specification, its review and the Lead's answers | Explicitly greenlight the displayed item or allowed group, request changes, or defer |
| C4 · Change | Evidence of a failure or other contract change, the proposed response and alternatives | Split, escalate, accept a baseline, change approach, defer, or stop |
| C5 · First delivery | Branch, base, title, draft body, changed files and verification | Push and open the draft or keep the branch and body local |
| C6 · After review | Findings, dispositions and re-verification | Push rework to the existing draft, post a review comment, or keep the result local |

C1 scope and some C2 settings can be preset. C2 needs explicit approval of the plan, and C3 through
C6 always need an explicit answer. A run without someone to answer stops at the first unresolved
checkpoint. A C5 no still allows independent review of the local branch. You retain the final human
review and merge decision.
