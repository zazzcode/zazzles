# Pull request topology

`process/03-plan.md` decides each phase's delivery (`parallel`, `stacked on <nn>` or `none`) and
documents it in the plan. This guide says how the branches are cut, verified and published.

## Cut and verify

- The serial run branch applies every phase in order. It is the verified combined result and the
  reference for the final audit; a phase that changes no tracked file opens no pull request.
- Verification follows the cut: every pull-request branch is verified with expectations from a dry run of exactly how it is cut. A
  parallel branch, `<run branch>-<nn>-<slug>` unless the request names a rule, is cut from the base by
  applying the phase alone, exactly as the alone dry run did, and uses the alone-run expectations
  under `evidence/dry-run/alone-<nn>/`. A stacked branch is cut on its predecessor's branch, the
  nearest phase it needs, and uses `evidence/dry-run/stacked-<nn>-on-<mm>/`; it may use the serial
  expectations only when its stack parent chain equals the serial apply order up to that phase, and
  the plan says so. An unmerged prerequisite is the only reason for a stack beyond a phase not proven alone. A stacked branch's evidence names the parent commit it was tested on.
- Each phase's `## Checkpoint` names its branch, its base and which expectations apply, and
  `guides/phase-writing.md` gives the cut-and-return sequence.

## Publish

The plan documents stay local by default, so a pull request body is self-contained: the checkpoint
description rendered for publication (`guides/phase-writing.md`).


Open each draft with `--repo`, `--base` and `--head` written out from the phase's `## Checkpoint`
(`process/05-implement.md`). The base of a stacked draft is its predecessor's branch while that is
unmerged. Mechanics of a stack (the `gh stack` extension or explicit bases, `pull_requests.stacking`,
the stack map) are in the `zazzles-stacked-prs` skill. Pull requests from earlier runs are left
untouched; a new run uses new branch names. A submit, sync or restack command that can push is a
publication and needs the same grant as a push; with no grant use only local operations and confirm
that nothing was written to the remote.

## Dry run, branch shortcut and final listing

- In the dry run, rehearse the push and remote checks against a local bare repository standing in for the remote (a
  bare clone in the disposable area and a URL rewrite for the dry run only); only the hosting service's
  own commands (`gh pr create`, `gh pr view`) stay `Not verified`.
- A pull-request branch whose stack parent chain equals the serial apply order may be created at the
  serial commit (same tree, no re-apply); the pull request then shows the serial commit. Branches whose
  chain differs are cut and re-applied.
- The final verification lists the run's pull requests with numbers, draft state, base and head
  (`gh pr list --json number,isDraft,baseRefName,headRefName`) and checks that the default branch is
  untouched.

## Conflicts and changes

- A shared lockfile can conflict at integration. After one parallel pull request lands, regenerate
  the other's lockfile on the updated base by rerunning that phase's own commands, then its Verify.
- When a lower layer changes, restack, review the new parent-to-child diff and rerun the child's
  affected checks and audits before its evidence is used again.
- After a parent merges, the committer (or the host) retargets the child; the agent never retargets.
  Rerun the child's checks on the new base when asked.
- When a pilot's tested base differs from the integration base by setup commits, replay only the
  approved phase commits on the pinned integration base in disposable staging, compare the exact
  `git diff --binary` of both heads, and reuse verification only when every executed input matches.
