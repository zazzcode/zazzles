---
name: pr-builder
description: "Create, draft, refine, or update a pull request title and body from the current changes and verification evidence, as a draft by default. Use it before a draft is opened, or when its description no longer matches the change. It reviews nothing: use pr-review for one review, and pr-review-fix-loop to take the open draft through review and fixes."
---

# PR Builder Skill

## Purpose and scope

Prepare or refresh a draft's title, body and reviewer checks from the
actual diff and evidence. Report missing facts. Leave independent review,
repairs and the Ready decision to the other PR skills.

## Startup Sequence

Before drafting or updating PR content:
1. Read the project's instructions and PR standard when available. Identify local title, size, evidence, issue, test change and review requirements. Use the repository template when present.
2. Use repo guidance to determine where the project tracks its work: a specification in the repository, GitHub issues, or
   another system that `AGENTS.md` names.
3. Gather the authoritative links or paths that govern the PR:
   - primary work item link
   - deliverable specification, lightweight bug-fix specification, or external specification record
   - feature, proposal, or additional context only when they materially affect review
4. Gather the diff, commits, and verification evidence available.
5. Determine whether this is a single PR or a GH-stack PR, and capture stack position, parent branch, and dependent PRs when relevant.
6. Separate confirmed facts from assumptions or missing validation.
7. If a critical governing detail is still missing or ambiguous, follow [Missing Context](#missing-context).
8. Run [Pre-Draft Mechanical Checks](#pre-draft-mechanical-checks) against the pinned base so preventable process defects never reach Pass 1.
9. Then draft concise PR content that is accurate, evidence-backed, and suitable for opening a draft PR by default.

## Pre-Draft Mechanical Checks

Before opening or refreshing a draft against its pinned base commit, run the repository's mechanical checks:

1. **Title & scope labels:** Verify any required title prefixes or scope labels against the repository's canonical PR standard (never invent a label).
2. **PR size count:** Run the project's size counter (or raw changed-file count when none exists) against the pinned base and include the summary line beside the planned estimate.
3. **Existing test changes:** Diff test files, fixtures, test helpers and CI test selection against the pinned base (for example `git diff <base>...HEAD -- '*test*' '*testdata*'`). If existing coverage changed, put the repository's required test-change alert on **line 1** of the PR body.
4. **Commit trailers:** Inspect commit trailers across all commits in the PR range (for example `git log <base>..HEAD --format='%h %s%n%(trailers:only)'`) when the project requires co-author or attribution trailers.
5. **Docs & published commands:** Run the repo's documentation/markdown checks on changed docs, insert shell blocks literally so special characters (`$`) are not interpolated, read back any published verification commands, check shell syntax (`bash -n`), and confirm selected tests or benchmarks ran with nonempty output.

## Mission

Write a clear title and body for draft cleanup and human review. The builder never changes GitHub draft status.

The PR package should accurately explain:

- which governing deliverable, ticket, specification, or tracker record this PR belongs to
- what changed
- why it changed
- how it was verified
- which acceptance criteria were covered by automated tests versus manual confirmation
- whether the relevant automated tests passed
- what remains in draft, or the verification evidence for a reviewed PR
- what review-relevant risks or constraints remain
- for stacked PRs, where this PR sits in the stack and what parent assumptions it relies on

This skill packages work for review. It is a PR-document skill for creating and
maintaining PR descriptions, especially draft PR descriptions used by the
human-in-the-loop review workflow. It can be used by a Contributor Agent before
`pr-review` or by any agent after verification work converges.

It does not review code, replace implementation, QA judgment, Deliverable Owner
judgment, approval, or merge authority. It may help create or refine PR content, but it
must never approve or merge a PR.

## Use This Skill When

- the user or another agent asks to create, draft, update, or polish a PR
- a Contributor Agent needs a draft PR package before `pr-review` or human review
- verification is complete and the PR needs a high-quality description
- a deliverable needs consistent reviewer-facing evidence
- the repo has templates or conventions that should be applied reliably

## Required Inputs

Gather as many of these as are available:

1. Branch or diff against the target branch
2. Commit list or summary of changes
3. Primary work item link or identifier, such as the specification or issue
4. Deliverable specification path or external specification record when the work follows the Zazz methodology
5. Acceptance criteria or scenario groupings from the governing specification when available
6. Test commands and results
7. Manual validation steps
8. Additional domain-specific verification notes when relevant, such as API checks, data inspection, admin workflows, background jobs, or operational checks
9. Stack context when this PR is part of a GH-stack: stack map, parent branch, base branch, sibling PRs, and which acceptance criteria this PR owns
10. Known risks, migrations, feature flags, or rollout notes

If a detail is missing, derive it from repository state when possible. Do not invent verification that did not happen.

If a required authoritative identifier cannot be derived reliably, do not guess it. Follow [Missing Context](#missing-context).

## Draft PR Handling

Prepare new PRs as drafts. For an existing PR, read its status on GitHub.

- Include known holds in the opening description. Preserve unreleased holds and the workflow designation through every edit.
- In a draft, state what remains near the top. Include a short author checklist covering review, fixes, checks and
  missing evidence. Add a title marker only if the repository expects it.
- Remove draft notes for an already ready PR or when the loop lead prepares the final
  [Ready step](../pr-review-fix-loop/SKILL.md#ready). Summarize the verified change. Do not claim a transition
  until GitHub confirms it.
- Return the text to the caller. Only the loop lead may mark a verified draft ready.

## Tracking Context Detection

Before drafting the PR, determine which system should anchor the title/body:

1. Check `AGENTS.md` for explicit guidance.
2. Inspect specification paths, issue links and naming conventions.
3. Prefer the system that repo guidance declares as authoritative for the project.
4. If multiple systems are relevant, lead with the primary work item and include at most a few supporting links.
5. If the governing system or its identifier is unclear, follow [Missing Context](#missing-context).

## Missing Context

Most drafts are written with no person present. When a needed fact is missing, such as the governing specification among
several, a validation step or a field of the repo template:

1. Look for it in repo guidance, the specification, the commits and the PR.
2. If a person is there and only they know it, ask one short, targeted question for the minimum missing fact.
3. Otherwise go on. Keep the draft accurate but neutral, and mark the missing field clearly as needing human completion.
4. Never invent an ID, link or validation evidence, and never infer an authoritative ID from a branch name or commit message
   unless `AGENTS.md` authorizes that convention.

## Workflow

1. Inspect the repo for PR conventions:
   - `.github/pull_request_template.md`
   - `.github/PULL_REQUEST_TEMPLATE.md`
   - `.github/pull_request_template/*.md`
   - `.github/PULL_REQUEST_TEMPLATE/*.md`
   - other PR templates or contributing docs
   - [PR template](PR-TEMPLATE.md) as the default fallback template for this skill
2. Resolve the project's tracking system from repo guidance and capture the link block that should appear near the top of the PR.
3. If the authoritative work item or governing specification is missing, follow [Missing Context](#missing-context).
4. Read the diff and identify the real user-facing or system-facing behavior change.
5. Read supporting docs that define intent when present:
   - deliverable specification, lightweight bug-fix specification, or external specification record
   - verification evidence
   - issue or ticket context supplied by the user
6. Separate the PR content into:
   - context and links
   - why this PR exists
   - functional behavior summary
   - draft status and author checklist as described in [Draft PR Handling](#draft-pr-handling)
   - stack map when relevant
   - reviewer notes with checklist-style review items
   - acceptance-criteria review checklist sourced from the specification when available
   - testing and verification
   - manual or UAT validation steps mapped to acceptance criteria when possible
   - additional verification guidance only for concerns that actually matter to this PR, following repo templates or extensions when present
   - risks, rollout notes, or review blockers inside the current PR scope
7. Produce a concise PR title and body that match the repo's template if one exists.

## Draft or refresh

Before writing a title or body, apply the [content rules](references/content.md).
Use them for template precedence, evidence, reviewer notes and the final quality check.

## Hand off the draft

Check the final body against the actual diff and project requirements.
Retain required test alerts, authorization details, evidence and holds on
every refresh. Keep secrets, local paths and private notes out of PR text.

If asked only for a title and body, return the text. After opening a draft
start [pr-review-fix-loop](../pr-review-fix-loop/SKILL.md) or return the PR
to the assigned lead. Only the authorized loop lead may promote it.
