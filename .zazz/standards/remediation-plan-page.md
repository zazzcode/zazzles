---
last_updated_at: 2026-12-29
---

# The page of a remediation plan

This standard governs `remediation-plan.html`, the page on which an owner decides what to merge.
The owner set its form on 2026-12-29 from a draft for juice-shop. The general rules for
[HTML reports](html-reports.md) hold too, with [the differences below](#style). The plan's
[record](../../docs/audit/reference/records.md) holds the data.

## Who makes it, and from what

- Dependency Audit writes the record and the page together with its report. The page MUST be drawn
  from saved records alone, with Go code and a template, and MUST NOT ask a model.
- The record of the plan MUST NOT change after Audit wrote it, because `audit query validate`
  builds it again and compares. What the remediation did is [a record of its own](#after-the-work).
- A sentence MUST NOT say more than the record holds. What is not known is said in words.

## The order of the page

| Part | Content |
|---|---|
| Header | Zazzles and "Dependency Remediation Plan" in green on one line. The repository's name. Revision, date and scope |
| Opening line | Only when several directories have dependencies: that it is a monorepo, and what it contains |
| For each directory | The plan in short, the recommendation, the path, what stays open |
| Details | Folded: the steps with their commands, the warnings, the sources, the references |

- **A project is the whole repository.** A part of it is named by its directory, such as
  "Root directory" or `frontend`. A role such as "backend" is used only when saved evidence says it.
- **An exploited package** stands above the plan, with the phase that fixes it. It MUST be matched
  by name and version.

## Phases and options

- **One plan is shown as one plan.** With major upgrades it has Phase 1, updates only, and Phase 2,
  major upgrades. Without them it has no phases.
- "Option A" and "Option B" MUST be used only for two separate plans of which one is merged.
- Each phase or option says in the same order: what it fixes, rework, runtime, pull requests,
  decisions, and what stays open.
- **Rework** is "None expected", "Likely" or "Not known". When the versions do not say whether a step
  is a major upgrade, it is "Not known".
- **A count for a phase** is Audit's credit, so it says "about". It is shown only when the credits of
  the phases add up to the count at the end of the plan.
- One sentence says what the owner trades by going on to the next phase.

## The path

The path is a flowchart from today to the end of the plan, also for a simple sequence.

- Each phase has numbered steps. Tests, removals, updates, forced versions, a change of the runtime
  and major upgrades are separate steps.
- **Each planned pull request MUST have a box of its own** inside its step. The number of boxes MUST
  equal the number of planned pull requests in the record, and a test compares them.
- A box has its name, its state and what it changes. Before the work the name is "Pull request 3 of 16"
  and the state is "planned".
- "You can stop here" stands after a phase that can be merged alone.

## A decision

"Decision required" marks a step that asks the owner something a normal update does not: a forced version
or a change of the runtime. It MUST open and show:

1. The question, in one sentence.
2. What "yes" means and what "no" means, with what stays open and which later step is lost.
3. How to answer. Today that is merging or closing the pull request.

The page takes no answer itself. It MUST NOT offer a way to answer that is not built. A major upgrade
has no such mark, because the owner approves it by merging.

## After the work

These rules hold when the remediation reports back. That is planned as
[slice 09](../specifications/initiatives/audit-remediation-planner/implementation-plan.md#the-specifications)
and not built.

- The remediation writes which planned pull request became which real one, in a record of its own. The
  page is then drawn again from both records.
- The box shows the real number, such as `#103`, as a link to the pull request, and its state: open,
  merged, closed or not made.
- Only a plain HTTPS address is a link. A number without a saved address is text.
- A planned pull request that was not made keeps its box and says why. A pull request MUST NOT take the
  box of another one.
- The page says when the states were read, because a file does not follow the pull requests.

## Style

- The page MUST load nothing and have no script. Long lists and decisions use `details`, and print
  shows what they hold.
- It has neither the **Coverage & limitations** nor the **Evidence** disclosure. Its warnings and
  sources MUST state the limits.
- Phase 1 and Option A are green. Phase 2 and Option B are violet. Amber marks a warning and
  "Decision required". Color MUST NOT be the only sign.
- Every label of a severity MUST name it in words.

A plan made from Code Scan would use the same header with "Code Scan Remediation Plan". Its content is
not decided.

### Desired ✅

```text
Step 3  3 forced versions   Decision required
  [ Pull request 3 of 16 · planned · handlebars 4.7.9 → 4.7.10 ]
  [ Pull request 4 of 16 · planned · moment 2.0.0 → 2.31.0 ]
  [ Pull request 5 of 16 · planned · ws 8.21.0 → 8.23.4 ]
```

### Not desired ❌

```text
18 updates in one pull request | 3 forced versions, each its own pull request
# One box for four pull requests. A reader cannot tell which need a decision, or link them later.
```
