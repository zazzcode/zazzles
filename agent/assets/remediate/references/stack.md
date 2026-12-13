# Manage dependency branches

Respect the target's instructions, protected branches, naming, contribution
guide, CI, templates and signing requirements. Verify the actual destination,
identity, default or assigned base and pinned head. Check existing drafts and
branch ownership. Preserve local changes and other contributors' work.

## Choose review units

- For an [end-of-life release](runtimes.md), upgrade the runtime first. Use the
  Audit target by default and the fallback only for a recorded reason.
  Include only the dependency and caller changes required to make that
  layer testable. Stack only Audit's `dependent` actions on it and branch
  `independent` actions from the base. If the target requires an atomic
  change, test the runtime transition inside that proposal. Preserve
  existing published history.
- On a maintained runtime, start with independently passing compatible
  bumps and in-range lock refreshes.
  Include any required evidence snapshot in the same commit. Explain drift
  against a fresh unchanged baseline. Skip an empty first layer.
- Keep a breaking upgrade with the smallest necessary caller, configuration,
  test and documentation changes. Group shared fixes once. An audit pass
  alone does not justify another branch.
- Branch independent migrations from the compatible layer in parallel when
  they can be integrated in either order. Prefer sequential layers for shared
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

## Compare mutually exclusive options

When two solutions have meaningful tradeoffs, create sibling branches from
the same parent commit. Test and audit each independently. Within publication
authority, open a separate draft for each. Cross-link them as mutually
exclusive. Give the pros and cons of each, residual findings, compatibility,
test results, rollback and a recommendation. Never stack one option on the
other, combine their results or close the unselected PR.

## Verify the plan

Use `./.zazzles/bin/remediate stack REPO PLAN.json`. Replace the example
labels with full Git commit IDs available in the local repository.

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

List parents before children. Inspect the returned per-branch changed paths
and review the complete diffs. The command uses committed objects and the
supplied labels. A local result grants no permission and proves no remote state.

## Publish and maintain

Use the target's stack workflow where available. Check installed command
help and preview effects. With a shared branch lane, inspect `gh stack view --json`.
With independent checkouts or no stack support, use explicit parent bases.
Under separate publication authority, open drafts bottom up. Record parent
links, remaining findings, commands and results. Keep every PR in draft.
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
