---
name: zazzles-pr-review
description: "Independently review a remediation draft pull request or local item branch against target standards, the greenlit specification and remediation evidence. Use in a reviewer session separate from the implementer."
---

# Review a remediation draft

Adapted from `pr-review` and its axis and shared-rules briefs at commit
`e527fe0e9d1ed383187df72de001f2e3b99b5306`.

## Pin the review

Use the target, base, specification, findings, evidence and report path in the Lead's prompt.
Resolve the base and the reviewed head to commit IDs and derive the merge base. Record all three
IDs and review `git diff <merge-base> <head>`. For local review, read the saved PR body. For remote
review, confirm the supplied draft points to the reviewed head and expected base. Return missing or
inconsistent inputs to the Lead. Evidence must match the reviewed commit. Keep unrelated existing
defects out of the report unless the diff changes their impact.

Discover rules in `AGENTS.md`, `CLAUDE.md` and `CONTRIBUTING.md`, then follow their standards index
or explicit guidance. If none is named, inspect the target's documentation, CI, templates and nearby
code for conventions. State which rules, integration branch and PR template you found and any gaps.

## Run two review axes

Give `standards-axis.md` and `spec-axis.md` to separate read-only reviewers when the tool supports
subagents, using the same pinned inputs. Otherwise perform distinct passes and label them. Apply
`remediation-checks.md` to the pinned diff and evidence. Run relevant non-mutating checks only.
Record Git status and diff before and after, including staged and unstaged changes.

Aggregate findings into `templates/review-report.md` and keep supporting evidence for each axis.
Combine duplicates and record both axes when they support a finding. Classify a wrong or unproven
contract outcome as `blocking`, a concrete issue within scope as `should fix`, and a non-actionable
observation as `note`. Give file and line or an evidence location, impact and a correction the
implementer can validate. Flag contract-changing findings for plan change through the Lead.

## Closeout review

When the Lead's prompt asks for a closeout review, read `closeout-review.md` and report with
`templates/closeout-review-report.md`. The same boundaries apply.

Never edit code, tests or the specification. Never change a branch or publish feedback. Write only
the assigned `.zazzles/runs/<run-id>/items/<item-id>/review-<n>.md` report, or the assigned
closeout review report, and return its path to the Lead.
