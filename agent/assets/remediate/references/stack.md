# Manage dependency branches

Respect the target's instructions, protected branches, naming, contribution
guide, CI, templates and signing requirements. Verify the actual destination,
identity, default or assigned base and pinned head. Check existing drafts and
branch ownership. Preserve local changes and other contributors' work.

## Choose review units

Plan review units before writing code so each draft starts small. Size each
unit for one independent review agent in one pass, not just for a file count.
Give a unit one review area where the prerequisites allow: runtime pins and
CI, lock evidence, caller behavior, or documentation and configuration. A
draft that mixes areas overloads review. Record a unit table with branch,
parent, prerequisites, review areas, estimated counted files, checks and any
planned exception. A refactor keeps it in its [specification](migration.md).
Routine work keeps it in the work record: the lead's plan for the run, kept
with its other run records and outside tracked target files unless the target
tracks plans. Repeat each unit's row in its draft PR body. Estimate from Audit's runtime layer, `dependent` and
`independent` actions, `relations` and the caller inventory. Aim for under
70 counted files per unit where the prerequisites allow.

- Before planning units, run the target's own checks on the unchanged base and
  record each failure. On every later head, a check that passed there passes,
  and one that failed there does not fail in a new way. The only exceptions are
  under [change an expectation](#change-an-expectation). A check that is
  unstable or cannot run there gives no base result: [diagnose](ci.md) its later
  failures, and never report one as already on the base.
- For an [end-of-life release](runtimes.md), upgrade the runtime first. Use the
  Audit target by default and the fallback only for a recorded reason.
  Include only the dependency and caller changes required to make that
  layer testable. Stack only Audit's `dependent` actions on it and branch
  `independent` actions from the base. If the target requires an atomic
  change, test the runtime transition inside that proposal. Preserve
  existing published history.
- On a maintained runtime, start with independently passing compatible
  bumps and in-range lock refreshes. Skip an empty first layer.
- When a target rule forbids moving a pin, read why. Move it only when the rule
  exists to keep the vulnerability and the request covers that project by name
  or as part of the whole repository, and disclose the deviation. For any other
  reason, or none, look for a fix that the rule allows. Without one, hold the
  unit and report the rule. When the fix makes a rule's text false, edit the
  wording in the same unit and ask the owner in the PR body to confirm it at
  review.
- Update text that states the old version as current, in documentation,
  comments and messages, in the unit that moves it. Leave changelogs, dated
  records and fixtures that need the old version. In the PR body, name a
  companion package that is released with the upgraded one but stays on its
  old line, and why.
- Keep a breaking upgrade with the smallest necessary caller, configuration,
  test and documentation changes. Group shared fixes once. An audit pass
  alone does not justify another branch.
- Branch independent migrations from the compatible layer in parallel when
  they can be integrated in either order. Prefer sequential layers for shared
  callers or runtime changes. Each child targets its immediate parent. Respect
  a target that requires one atomic change.
- Run clean installs, installed version checks, meaningful tests and both
  Audit scopes for each head. Compare to its parent and the original base.
  For layers A → B → C use an A-pinned capture pair for A and C and
  a B-pinned pair for B and C. Reusing the A-pinned candidate for B
  will fail baseline binding. Reconcile a child with its parent and the
  base using
  `audit compare --before BASE --after HEAD --parent PARENT --format evidence`.
  Recheck the integrated result. Never add sibling clearance counts.
- Before calling siblings independent, trial-merge each pair in a disposable
  checkout, with a retirement draft first merged into its fix, and discard the
  result. A conflict in source, tests or other configuration makes them
  sequential layers. A conflict only in a manifest, the lock, a generated file
  or documentation does not: name the files in both PR bodies, with the
  combined manifest edit or wording and the command that regenerates the rest.

## Change an expectation

When a check fails after an upgrade, repair the code, not the expectation. A
test's own calls to the changed API are code. When a check already failed on
the base, report it and leave it: never re-record a test or behavior snapshot
that fails there. Never add to a list that makes a check ignore or accept advisories,
lint errors or type errors. Remove an entry only when the change makes it
unnecessary. Before planning a unit, search the target's instructions, tests and
expected findings for the package and version it moves. Only three kinds of
expectation may change, each with the reason and the old and new value in the
PR body:

- **A snapshot of published data**, such as the advisories for the locked
  versions. It holds a tool's output, and its check also fails when an entry
  disappears. A list whose check fails only on new entries accepts advisories.
  When the snapshot is stale on the base, refresh it alone, with the target's
  own command, in a prerequisite unit, and base every unit that touches the
  file on it, a runtime layer included. Give the outside source of each changed
  entry, and for an added advisory the unit that clears it or that it stays
  open. Report a change you cannot explain as a failure. Each later unit
  carries only its own effect on the file, in the same commit as its change.
  When the data moves again during the run, refresh it in the prerequisite
  unit, or in a new one once that has merged, and rebuild the units on it.
- **A check of the vulnerability itself**: an exploit probe or an expected
  finding. Retire it as the target says, or in the fix's unit when it says
  nothing. Unless the target says to delete a probe, keep it: make it fail on
  the old version and pass on the new one because the exploit was reached and
  rejected, not because the request missed it. When the target wants a separate
  change, stack it on the fix. The fix's head may then newly fail only the
  checks which that draft retires, named in its PR body. Say in both PR bodies
  that the owner merges the stacked draft into the fix's branch first.
- **Behavior or output that the library or runtime changed**, shown by its
  documentation or source, when the caller cannot reasonably keep the old one.
  Every changed line of a snapshot needs that proof. Never when the new behavior
  accepts, permits or leaves unescaped what the old one did not, or weakens
  another control: keep the control in the caller, or hold the unit.

## Size review units

A green checkpoint is a commit where the clean install and focused tests
pass. Keep each checkpoint to one caller or package group. At each one,
commit and run `remediate stack` on the layers that exist so far. When a
unit passes its estimate or nears 70 counted files, stop at that checkpoint
and re-plan the remaining work as a child or a sibling. A single checkpoint
that cannot be smaller is `atomic` or `mechanical`: record the exception.

Count each changed path in a draft's own diff against its pinned parent,
including deletions, manifests, callers, tests, runtime pins, configuration,
CI and documentation. Count one file per lockfile. Review its intended
installed versions, graph, Audit comparisons and clean resolver result
together. List generated snapshots separately with the regeneration command,
input evidence and a reproducibility or parity check. The target's own size
and atomicity rules govern.

When a unit's estimate or checkpoint count reaches 70, consider siblings or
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
- Stack a runtime prerequisite first and put only dependent changes on it.
  Land dual-runtime caller changes that stand on the original base as a
  preceding slice when that makes the runtime layer smaller.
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
the same parent commit. Test and audit each independently. Within publication
authority, open a separate draft for each. Cross-link them as mutually
exclusive. Give the pros and cons of each, residual findings, compatibility,
test results, rollback and a recommendation. Never stack one option on the
other, combine their results or close the unselected PR.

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
lists `size_warn` at 70, `size_exceeds` at 100 and `depth_exceeds` beyond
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
Under separate publication authority, open drafts bottom up. Record parent
links, remaining findings, commands and results. Keep every PR in draft.
Before requesting independent review, rerun `remediate stack` on the final
heads and repeat the reflection for any head that changed.
Request independent agent review of the exact diff and evidence. Address
findings, rerun affected checks and obtain passing re-review on the final
head. Record unresolved checks and blockers. Only the owner marks a draft
ready after review passes and they are satisfied with the implementation.
Never mark ready, enable auto-merge, merge or close a PR.

### Draft PR review checklist

- Link the sanitized [recommendation evidence](recommendations.md) for the exact
  planning baseline and candidate, with a record for all and production scopes.
- Record the adopted, rejected and deferred Audit actions, differences from
  native and targeted trials, and the evidence supporting those decisions.
- Record the unit's planned estimate and actual counted files with the reason
  for any difference, and its lockfiles, generated outputs, depth and any
  size or depth advisory with its exception, reason and verification.
- Record the failures already on the base, a check this head fails on purpose
  and the draft that retires it, the check that loads each overridden copy,
  and the result of the trial merge with each sibling.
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

If a parent changes or is merged by the owner, fetch its new base, verify
ownership and reassess each dependent diff. Rebuild affected layers in order,
renew evidence and reviews and recheck remote bases. Stop on divergence.
Sync can rewrite or publish history. Never force a shared update. After an
interruption, inspect live state before retrying a write.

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
