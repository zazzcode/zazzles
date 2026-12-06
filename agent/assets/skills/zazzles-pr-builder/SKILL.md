---
name: zazzles-pr-builder
description: "Prepare local commits, a draft pull request title and body, and review evidence for a greenlit remediation work item. Use as the implementer before handing back to the Lead for C5 or C6."
---

# Prepare a remediation draft pull request

Adapted from `pr-builder` and its pull request template at commit
`e527fe0e9d1ed383187df72de001f2e3b99b5306`.

## Discover target conventions

Read applicable `AGENTS.md`, `CLAUDE.md`, `CONTRIBUTING.md` and the repository's own PR template.
Check `.github/pull_request_template.md` and template choices in `.github/PULL_REQUEST_TEMPLATE/`
when the target has not named one. Report the conventions found for branches, titles, tracker links,
PR bodies and integration. Confirm the integration branch using target guidance or the host's
repository settings. Return ambiguity to the Lead for the committer's decision.

Use the target's item branch convention or `zazzles/<run-id>-<item-id>-<slug>`. Use the base the plan recorded. Open the
`zazzles-dependency-remediation` skill's `guides/pr-topology.md` only when the plan leaves the base
unset or the base is in doubt, and follow it then.
An item that passes its checks on the integration branch is independent: branch from and target
that branch. An item that needs a named, unmerged prerequisite, such as safety tests or a
qualified runtime, branches from and targets the prerequisite branch. Record the base and its
commit, the branch, the reason for any stacking, and the prerequisite and integration
relationship. For each stacked layer record its own base and head, its own diff against its
parent and its own acceptance evidence. When the parent changes, rebuild the layer on the new
parent locally and rerun its checks before reusing evidence. Use only local operations and follow the
`zazzles-stacked-prs` skill's `SKILL.md` for a stacked layer. A stacking tool's submit or sync can
push, so leave those to the Lead after C5 or C6.

## Local commit order

| Item | Commit order |
| --- | --- |
| Test | Test specification, then tests and named test configuration, then specification evidence and change log |
| Upgrade | Remediation specification, then dependency change and any approved application refactor, then specification evidence and change log, then review rework |
| Replacement | Greenlit design specification. Its first commit belongs on the eventual refactor branch. This item opens no PR |
| Refactor | Greenlit replacement specification, then refactor specification, then refactor and dependency removal, then specification evidence and change log, then review rework |

Commit the greenlit scope and omit unrelated work. Keep later decisions and rerun evidence with
specification evidence and rework as applicable. Use the title style of the target and identify the
work item and advisories where its conventions allow.

## Draft package

Preserve the target template's headings and order. Fill it with the remediation content in
`templates/pr-body.md`, or use that file when the target has no template. Either way the body
opens with the title line and the Summary, What was done, Why (justification) and Incidental
security effects sections. Run the body lint in the `zazzles-dependency-remediation` skill's
`process/07-pull-request.md` before handing back. Include the rationale
for the remediation route, grouping and base even when the repository has no matching heading.
Map proof to acceptance criteria and give reviewers specific steps with expected results. Confirm the changed files
and evidence against the committed comparison. Save the title, base and head, body, changed files
and results for the Lead. Save the body to `.zazzles/runs/<run-id>/items/<item-id>/pr-body.md`
whether delivery later stays local or opens as a draft.

Never push, open or mark a PR ready, approve, merge, or review your own work. Never change the
contract without C4. Only the Lead publishes a draft on an explicit C5 yes, and publishes any
rework on an explicit C6 yes. Supply the local branch and saved body for review after a C5 no.
