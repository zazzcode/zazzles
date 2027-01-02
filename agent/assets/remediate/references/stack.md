# Manage dependency branches

Respect the target's instructions, protected branches, naming, contribution
guide, CI, templates and signing requirements. Verify the actual destination,
identity, default or assigned base and pinned head. Check existing drafts and
branch ownership. Preserve local changes and other contributors' work.

## Keep a log of the run

Beside the work record, the lead keeps `.zazzles/runs/remediation-log.md`. Write an entry
when it happens, not at the end:

- **A difficulty:** what happened, and how you solved it or why it is still open.
- **A decision that you made without the team:** what you chose, the other options and
  the reason.

Never write secrets in it and never commit it. What the team must know still stands in the
[pull request](behavior.md#start-with-the-overview).

## Choose review units

Plan review units before writing code so each draft starts small. Size each
unit for one independent review agent in one pass, not just for a file count.
Give a unit one review area where the prerequisites allow: runtime pins and
CI, lock evidence, caller behavior, or documentation and configuration. A
draft that mixes areas overloads review. Record a unit table with branch,
parent, prerequisites, review areas, estimated counted files, checks and any
planned exception. A refactor keeps it in its [specification](migration.md).
Routine work keeps it in the work record: the lead's plan for the run, kept
in `.zazzles/runs/`, which Git ignores, unless the target tracks plans. Write down there
what is done, also the commit of step 0, so that another session can go on. For upgrades, begin the
table with [the plan's units](dependencies.md#apply-a-plan-row), one row for each: its project (`dir`, and the
ecosystem where one folder has two), its ID, its parent, its steps, and the audit that the plan came from.
Repeat each unit's row in its draft PR body. You may split a unit that is
too large: each part names the unit. Estimate from the steps, `relations` and the caller inventory. Aim for under
50 counted files per unit where the prerequisites allow.

- If this run installed Zazzles, that commit has a draft of its own below all others. It is
  no application change: leave it out of the unit table and the stack plan. The
  base for every count and size is the commit of step 0, or this commit when step 0 changed
  nothing.
- The draft with the [prepared text](prepare-text.md), if there is one, is the
  base for everything else. Treat its commit as the original base. Reviewers
  of repairs do not open its diff.
- Put [working tests](tests.md) first after it. They need a draft of their own when the project had
  no tests, when they are more than a few files or when sibling drafts follow.
- Put the [removal of unused packages](dependencies.md#find-out-whether-anything-uses-a-package)
  into its own draft. [The rule below](#what-a-draft-stands-on) says what stands on both.
- For an [end-of-life release](runtimes.md), upgrade the runtime before the
  packages that need it. Use the Audit target by default and another supported line only for a
  recorded reason.
  Include only the dependency and caller changes required to make that
  layer testable. If the test tool had to
  move together with the runtime, that layer is the tests draft. If the target requires an atomic
  change, test the runtime transition inside that proposal. Preserve
  existing published history.
- On a maintained runtime, start with independently passing compatible
  bumps and in-range lock refreshes.
  Include any required evidence snapshot in the same commit. Explain drift
  against a fresh unchanged baseline. Skip an empty first layer.
- Keep a breaking upgrade with the smallest necessary caller, configuration,
  test and documentation changes. Group shared fixes once. An audit pass
  alone does not justify another branch.
- Split independent migrations into parallel drafts where
  [the rule below](#what-a-draft-stands-on) allows it. The plan has decided it for its
  units, also when they change the same lock. For other work, prefer sequential layers for shared
  locks, callers, generated files or runtime changes. Each child targets its
  immediate parent. Respect a target that requires one atomic change.
- Run clean installs, installed version checks, meaningful tests and both
  Audit scopes for each head. Compare to its parent and the original base.
  For layers A → B → C use an A-pinned capture pair for A and C and
  a B-pinned pair for B and C. Reusing the A-pinned candidate for B
  will fail baseline binding. Reconcile a child with its parent and the
  base using
  `audit compare --before BASE --after HEAD --parent PARENT --format evidence`.
  Recheck the integrated result. Never add sibling clearance counts.

### What a draft stands on

The plan says it: **a draft stands on the draft of its unit's `parent`,** and not on the last draft that you made. Two units
with the same `parent` stand beside each other. Below the first one is the commit of
step 0, or the one with a first lockfile. This section adds only what the plan cannot know. Decide it in the
trial, before you publish.

- **A unit without a draft,** because there was nothing to do, its work failed or it is held: what stood on it stands on its `parent`.
  What needs a unit that failed or is held, is held with it. For a held runtime, that is each step whose `runtime.state` is `needed`.
- **A unit whose draft the owner closed** counts as one without a draft. So does each one that needs it, because it cannot be
  built again. Without a draft it is `not_made`. With a draft, write "Held: it needs PR #N, which was closed. Please close this
  one too" into its `note`, and do no more work on it.
- **Free each draft that stays from all of those below it,** also one that is `ready`. Go from the lowest one up:
  1. Point it at the nearest draft below it that stays, or at the branch into which that one was merged.
  2. Merge this new base into it.
  3. Take out what it still has of their changes with a new commit. A published branch is never rewritten.
  4. Proof: `git diff` against the new base shows only its own change. Then test and review it again, and write
     "Built again without PR #N" into its `note`. N is the real number, and each closed one is named.
- **Removals that you found** go into the unit `removals`. If the plan has none, their draft comes right after the tests, and
  what stood on the tests stands on it.
- **A change that also needs another draft** stands on that one, such as an update that runs only on the new
  runtime. If only some steps of a unit need it, give those a draft of their own there. Everything that they need
  must still be below them: move that too.
- **Two drafts that need each other** become one, in the place of the lower one. Its PR names both units. An example is a
  test tool that has to move together with the runtime. Then the removals come below that draft, where the old tool
  still tests them, and what stood on the removals stands on that draft. If no test runs on the old runtime, the
  removals come right after it, and the updates on them.
- **Projects that take their runtime from one file** and move to the same version share one runtime draft. The tests of
  the second project stand on the common updates of the first, and the runtime stands on those of the last. If they move
  to different versions, there are two runtime drafts, the higher version on the lower one. Where the plan knows the file, it
  has this already: `shared_with` names the other projects of a runtime unit, and `parent_project` the project of a
  `parent` that is not in the unit's own one. Otherwise decide it yourself. On each runtime draft, run the tests of every
  project that takes its runtime from that file, on both drafts when there are two. If a project cannot run on the version of a draft,
  hold that draft and say so in its `note`.
- **Work without a unit,** such as a [replaced library](substitution.md#choose-the-replacement), a pin to a commit or a
  runtime that the plan does not name, stands on the last of the tests and removals drafts, or on the draft
  whose change it needs.
- **The [full list](ecosystems/python.md#write-down-the-full-installed-list) of a Python project** stands on the last
  draft of that project.
- **Nothing stands on a draft that may not be merged as it is:** a [young release](cooldown.md#when-the-only-fix-is-younger),
  or one of two [options](#compare-mutually-exclusive-options), except the drafts of that option. What needs it waits.

Code Scan drafts, the integration branch, the installation and the prepared text have their place in their own cards.

## Size review units

A green checkpoint is a commit where the clean install and focused tests
pass. Keep each checkpoint to one caller or package group. At each one,
commit and run `remediate stack` on the layers that exist so far. When a
unit passes its estimate or nears 50 counted files, stop at that checkpoint
and re-plan the remaining work as a child or a sibling. A single checkpoint
that cannot be smaller is `atomic` or `mechanical`: record the exception.

Count each changed path in a draft's own diff against its pinned parent,
including deletions, manifests, callers, tests, runtime pins, configuration,
CI and documentation. Count one file per lockfile. Review its intended
installed versions, graph, Audit comparisons and clean resolver result
together. List generated snapshots separately with the regeneration command,
input evidence and a reproducibility or parity check. The target's own size
and atomicity rules govern.

When a unit's estimate or checkpoint count reaches 50, consider siblings or
a stack. Staying under 100 files is desired, but never at the expense of an
overcomplicated implementation. Do not add adapters, throwaway intermediate
states or fragile ordering only to meet the number. Keep at most three
dependent layers by default. When small layers and depth conflict, prefer
small layers: chain them and record a `depth` exception. Never fold caller
groups into one layer to save depth. Record why a larger, atomic or deeper
unit is needed in the unit table first, then as a plan `exception` and in
the draft PR body. An exception leaves evidence, review and approval gates
in force and cannot qualify an unmatched remote draft.

- Group by prerequisites first. Split package work by independent project,
  workspace lockfile or compatible parent group when each resulting head
  resolves. Give a broad refresh its own unit only with an independent goal
  and evidence.
- Keep each manifest and its lock update together when separating them would
  leave a head that cannot install. If no intermediate revision can install
  and pass checks, use one atomic unit and record why.
- Land dual-runtime caller changes that also work on the old runtime as a
  preceding slice, a first part of the runtime draft, when that makes the runtime layer smaller.
- Check every head with a clean install using the pinned resolver, focused
  behavior tests and the target's required build and checks. Check installed
  versions and keep fresh Audit comparisons for each applicable scope. Verify
  runtime changes in their expected environments. Recheck approvals and
  review whenever affected evidence changes.
- For a cross-area draft, assign review areas such as runtime pins and CI,
  lock evidence, caller behavior, and documentation or configuration. Pin
  every review to the same head and record the interfaces between areas.
  Consolidate resolutions and rerun affected gates before a passing
  final-head review.

## Compare mutually exclusive options

When two solutions have meaningful tradeoffs, create sibling branches from
the same parent commit. When the plan's `shape` is `fork`, its Option A and Option B are two such
solutions, and [the rule on drafts](#what-a-draft-stands-on) holds for their units. Test and audit each independently. Open a separate draft for each. Cross-link them as mutually
exclusive. Name them "Option A" and "Option B", and write "merge only one" in both. Give the pros and cons of each, residual findings, compatibility,
test results, rollback and a recommendation. Never stack one option on the
other, combine their results or close the unselected PR.

An option that is too large for one draft is a stack of its own: slices of that option, each
on the one before, [sized as review units](#size-review-units). Every draft of it carries the
option's name and its place, such as `OPTION A, 2 of 3 (merge only one stack):`, and links the
first draft of the other option. Write "merge only one stack" in each. Whoever merges takes
one stack whole, from its bottom, and leaves the other.

Stack no other work on an option: nobody knows yet which one stays. Only slices of the same
option stand on it. Work that needs one of them waits until one is
merged; list it under "Not fixed, and why" in the overview.

## Check the layers against the plan

Use `./.zazzles/bin/remediate stack REPO PLAN.json`. Build `PLAN.json` from
the unit table as each layer gets its first commit, and run it with the
layers that exist so far. Replace the example labels with full Git commit IDs
available in the local repository.

```json
{
  "repository": "owner/app",
  "base": "main",
  "base_sha": "<original>",
  "layers": [
    {"base": "main", "base_sha": "<original>", "branch": "bumps", "head": "<first>"},
    {"base": "bumps", "base_sha": "<first>", "branch": "migration", "head": "<second>"}
  ]
}
```

List parents before children. A layer may also declare `generated` outputs
and one `exception` copied from the unit table. Use the class `atomic`, `mechanical`, `generated` or
`depth`, and give a reason and the verification that supports it.

```json
{"base": "runtime", "base_sha": "<first>", "branch": "callers", "head": "<second>",
 "generated": [{"path": "test/__snapshots__/api.snap", "command": "npm test -- -u",
   "check": "rerun on a clean install shows no diff"}],
 "exception": {"class": "atomic", "reason": "pin and lock must land together",
   "verification": "clean install and caller tests on this head"}}
```

Inspect the returned per-branch changed paths and review the complete diffs.
`sizes` gives each layer's `counted` files, `lockfiles`, `generated` paths,
`depth` and `signal` (`small`, `normal`, `warn` or `exceeds`). `advisories`
lists `size_warn` at 50, `size_exceeds` at 100 and `depth_exceeds` beyond
three layers, and marks those covered by a matching exception: `depth`
covers depth and the other classes cover size. The summary is
advisory and not rename-aware: a rename counts as a deletion and an addition.
Undeclared generated output stays counted. The command uses committed objects
and the supplied labels. A local result grants no permission and proves no
remote state.

## Publish and maintain

Use the target's stack workflow where available. Check installed command
help and preview effects. With a shared branch lane, inspect `gh stack view --json`.
With independent checkouts or no stack support, use explicit parent bases.
Before opening a draft, run `remediate stack` on its committed head. If it
has 100 or more counted files, reflect on whether it can be sliced into
smaller installable heads. If it can, follow
[slice an oversized layer](#slice-an-oversized-layer) instead of opening it.
If not, confirm the exception and its reason in the PR body.

**When to publish.** Push the branch and open its draft as soon as the unit is implemented,
checked and committed, parents first. Do not collect the drafts for the end of the run. The
review and the fixes then happen on the draft. A request to fix findings permits this.

**Where to publish.** Only in the project's own repository, the one that `origin` names. Give
it by name, such as `gh pr create --draft --repo OWNER/REPO --base PARENT --head BRANCH`: in
a fork, `gh` can choose the repository that it was forked from. If there is no remote, or the
account may not push or open drafts, keep each unit as a local branch, review it there, and
name the branches in the overview, which is then your
[final message](behavior.md#start-with-the-overview).

Record parent links, remaining findings, commands and results. Keep every PR in draft.
Before requesting independent review, rerun `remediate stack` on the final
heads and repeat the reflection for any head that changed.
Finish writing the evidence before the review starts. For each round, assign a fresh
independent agent who has never written, fixed or reviewed this pull request. Ask that
agent to review the exact diff and evidence. Reviewers report findings only. They must
never make fixes on this pull request, even in later rounds.

Save each review report as the reviewer returned it, before acting on it, with the run
records. Note the reviewer's model, the round and the exact revision reviewed. The author
or a new agent who has never reviewed this pull request makes any fixes and reruns the
affected checks. Have a fresh reviewer check the fixes and the full change. Check the final
revision of the design or draft. Call it reviewed only when a saved report passes that revision.
A later change needs a new check.

Four review rounds for one draft are the limit. When the second still finds problems, you
may [call in a stronger model](recovery.md#call-in-a-stronger-model). When the fourth does,
stop work on this draft: list the open review findings under "Not fixed, and why", and go
on with work that does not depend on it. If no other agent can review, write "Not reviewed
by another agent" there. Never call your own check a review.

Record unresolved checks and blockers. Only the owner marks a draft
ready after review passes and they are satisfied with the implementation.
Never mark ready, enable auto-merge, merge or close a PR.

### Draft PR review checklist

- Check the [overview](behavior.md#start-with-the-overview): every finding of the
  draft is in one of the two tables, each open one says why and what it needs, and
  nothing that the team must know stands only in a report. In the last draft, check
  this for the whole run.
- Link the sanitized [recommendation evidence](recommendations.md) for the exact
  planning baseline and candidate, with a record for all and production scopes,
  or, where evidence is kept private, state its results in the PR body.
- Record the adopted, rejected and deferred Audit actions, differences from
  native and targeted trials, and the evidence supporting those decisions.
- Record the unit's planned estimate and actual counted files with the reason
  for any difference, and its lockfiles, generated outputs, depth and any
  size or depth advisory with its exception, reason and verification.
- Check that the PR says which sources show zero advisories and on which date,
  [publishers](publisher-advisories.md) included.
- Check each proof against step 2 of [behavior and delivery](behavior.md). Do not
  ask for an attack test that is impossible or not allowed. Check that the PR
  names each open [required follow-up](behavior.md#required-follow-up) and the
  [differences between the versions](behavior.md#compare-the-old-and-the-new-version).
- Check every command, update step and undo step in the PR, and each command of the
  project that uses an upgraded package, for the
  [four points](behavior.md#commands-that-you-give-the-team). You need not run them.
  You may try one when in doubt, [safely](behavior.md#run-the-application-safely).
- For each critical or high advisory that the PR counts as fixed, check whether the
  new version only adds a warning or documentation. If so, and the application
  still does the unsafe thing, it is not fixed: the PR needs a
  [required follow-up](behavior.md#required-follow-up).
- Record unresolved coverage gaps, attempted recovery and affected work.
  Hold closure for unresolved gaps. The draft PR is the owner review gate.

Read each PR back from the authenticated host. Add an `observed` array to a
copy of the original plan. Each observation includes the actual four layer
fields plus `repository` and `head_repository` (both owner/repo), positive
`number`, `state` of `open` and `draft` of true. Run the same command. Require
`matched_readback`. Never derive observed values from the plan. This checks
same-repository drafts only. Follow [CI diagnosis](ci.md). Re-audit each exact
published head and the exact integrated commit when available. Capture and read
recommendation evidence for both scopes at those revisions.

**The host refuses a push,** for example because of a secret in the old history. Never
go around the refusal, and do not use a link that unblocks it. Finish, check and review
the branches locally. No PR is possible then, so
[open an issue](behavior.md#start-with-the-overview) with the overview and the refusal,
if you are allowed to. Never write the secret there.
If the secret is in a commit that you made in this run and that is not published, take it
out of that commit, use an invented value and push again. Push the branches that the host
accepts: only the refused ones stay local.

**The base moves during the run.** If the new commits change no manifest, lockfile or
runtime version, keep the audited commit as `baseline_revision`. Record both commits and
the comparison that shows this. Otherwise run Audit again on the new base.

If a parent changes or is merged by the owner, fetch its new base, verify
ownership and reassess each dependent diff. Rebuild affected layers in order,
renew evidence and reviews and recheck remote bases. Stop on divergence.
Sync can rewrite or publish history. Never force a shared update. After an
interruption, inspect live state before retrying a write.

## Integrate the drafts

Code Scan work and the final checks need one commit with every reviewed dependency draft of
this run. Do not wait for a merge:

- All drafts are in one stack: take the head of the top draft.
- Some stand beside it: merge them all into a new local branch and run the checks there.
  When two change the same lockfile, keep the one on the branch and apply the steps of the other draft again.
  Publish it as a draft with the title "Integration only, do not merge", which links the
  drafts it holds. Its base is that of the lowest one.
- Leave out each draft with a [young release](cooldown.md#mark-the-draft-with-the-young-release)
  and all [mutually exclusive options](#compare-mutually-exclusive-options). Name them in the
  overview: the checks and Code Scan ran without them.

Base the Code Scan drafts on that commit. If a draft in it changes later, integrate again
and repeat the checks.

## Slice an oversized layer

Slicing a finished branch is a last resort when planning went wrong. It
applies when a committed layer has 100 or more counted files without a
fitting exception, re-planning the remaining work cannot fix it and smaller
installable heads exist without added adapters, throwaway states or fragile
ordering. When no such heads exist, keep the layer and record an `atomic`
exception: no smaller head installs and passes checks, or a split would only
overcomplicate the change. A layer with a fitting exception keeps it. A
`warn` layer is not sliced. Record its reason.

Record the planning miss in the unit table and the PR body: the estimate
and actual count, the cause, such as missed callers, undeclared generated
output, added scope, a wrong boundary or skipped checkpoints, and the
correction. Update the unit table first. Cut at existing green checkpoints
where possible. Otherwise group the layer's `paths` by prerequisite:
compatibility, then caller groups, then the final bump. Rebuild each slice
on its parent on new branches and leave the original branch untouched.
Verify every head with a clean install, tests and both Audit scopes.
Require that the top slice's tree equals the original head's tree. Renew
reviews. Never force-update a published branch. If the original draft is
already published, state in its PR body that the slices supersede it, link
them and leave closing it to the owner.
