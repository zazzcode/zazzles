# Pull request topology

`process/03-plan.md` decides each phase's delivery (`parallel`, `stacked on <nn>` or `none`) and
documents it in the plan. This guide says how the branches are cut, verified and published.

## Cut and verify

- The serial run branch applies every phase in order. It is the verified combined result and the
  reference for the final audit.
- A parallel branch, `<run branch>-<nn>-<slug>` unless the request names a rule, is cut from the base
  by applying the phase alone, exactly as the alone dry run did. It is verified with the alone-run
  expectations saved under `evidence/dry-run/alone-<nn>/`.
- A stacked branch is cut on its predecessor's branch and verified with the serial expectations. Its
  evidence names the parent commit it was tested on, and an item verified only on top of its parent
  says so; it is not presented as an independent change.
- Each phase's `## Checkpoint` names its branch, its base and which expectations apply. An unmerged
  prerequisite is the only reason for a stack beyond a phase not proven alone.

## Publish

Open each draft with `--repo`, `--base` and `--head` written out from the phase's `## Checkpoint`
(`process/05-implement.md`). The base of a stacked draft is its predecessor's branch while that is
unmerged. Mechanics of a stack (the `gh stack` extension or explicit bases, `pull_requests.stacking`,
the stack map) are in the `zazzles-stacked-prs` skill. Pull requests from earlier runs are left
untouched; a new run uses new branch names. A submit, sync or restack command that can push is a
publication and needs the same grant as a push; with no grant use only local operations and confirm
that nothing was written to the remote.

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
