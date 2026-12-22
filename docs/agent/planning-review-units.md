# Plan review units

The remediation agent plans each substantive change as a set of small draft PRs
before it writes code. Each draft installs and passes its checks on its own,
apart from failures already on the base and any check that its PR body names
and a stacked draft retires. Each is sized for one independent review agent in
one pass. A huge draft that mixes
runtime pins, lockfiles, caller behavior and documentation overloads that review
across every area at once, so the agent avoids producing one. Size checks during the work keep the
plan honest. Slicing a finished branch is a last resort for when planning went
wrong.

The target repository's own size, atomicity, workflow and review rules take
precedence over these defaults.

## Plan before implementing

Before the first edit, the agent records a unit table. Each row is one draft:

| Field | Content |
| --- | --- |
| Branch and parent | The draft's branch and the branch it builds on |
| Prerequisites | What must land first, such as a runtime upgrade or a compatibility API |
| Review areas | Runtime pins and CI, lock evidence, caller behavior, or documentation and configuration; one per unit where the prerequisites allow |
| Estimated counted files | From Audit's runtime layer and actions, package relations and the caller inventory |
| Checks | Clean install, focused behavior tests, the target's required checks and Audit scopes |
| Planned exception | Only when a unit must exceed the limits below, with the reason |

A refactor keeps the table in its target-owned specification under
`.zazzles/specs/`, and the independent design review checks it. Routine
dependency work keeps it in the work record: the agent's plan for the run, kept
with its other run records and outside tracked files unless the target tracks
plans. Each draft PR body repeats its row.

The agent groups work by prerequisite. Independent changes become siblings on
the original base. Dependent changes stack on their immediate parent. A runtime
prerequisite comes first, with only the changes that depend on it stacked on
top. A manifest and its lockfile stay together when separating them would leave
a head that cannot install.

Before planning, the agent runs the target's own checks on the unchanged base.
It reports the failures already there and leaves them. When a check fails after
an upgrade, it repairs the code, not the check. Only three kinds of expectation
may change, each explained in its draft:

- A committed snapshot of published data, such as the advisories for the locked
  versions. When it is already stale, it is refreshed in its own draft below the
  drafts that touch it, with the source of each changed entry. The agent never
  adds to a list that makes a check ignore or accept advisories, lint errors or
  type errors.
- A check of the vulnerability itself, such as an exploit probe. When the target
  wants that check retired separately, the retirement is a draft stacked on the
  fix. Merge it into the fix's branch first, then merge the fix.
- Behavior or output that the library changed, shown by its documentation or
  source, when the code cannot reasonably keep the old one. A change that weakens
  a security control is never accepted.

A target rule that keeps a vulnerable version on purpose is overridden only when
your request covers that project, and the draft says so.

## Keep each unit small while working

A green checkpoint is a commit where the clean install and focused tests pass.
The agent keeps each checkpoint to one caller or package group and runs
`remediate stack` on the layers built so far. When a unit passes its estimate or
nears 70 counted files, the agent stops at that checkpoint and re-plans the
remaining work as a child or a sibling.

## Advisory limits

| Counted files | Signal | Meaning |
| --- | --- | --- |
| 0–30 | `small` | Small draft |
| 31–69 | `normal` | Continue within the unit |
| 70–99 | `warn` | Consider siblings or a stack |
| 100 or more | `exceeds` | Larger than desired; needs a recorded reason |

Staying under 100 files is desired, but not at the cost of an overcomplicated
implementation. The agent does not add adapters, throwaway intermediate states
or fragile ordering only to meet a number. A stack has at most three dependent
layers by default. When small layers and depth conflict, the agent keeps the
layers small, chains them and records a `depth` exception.

The signals are advisory. Nothing is held because of size or depth.

### What counts

- Every changed path in the draft's diff against its parent counts, including
  deletions, manifests, callers, tests, runtime pins, configuration, CI and
  documentation.
- Lockfiles count one file each and are listed separately for review. The
  stack check recognizes the lockfiles of the [supported stacks](../../README.md#dependency-audit):
  npm, pnpm, Python lockfiles and Composer.
- Generated snapshots that the plan declares, with their regeneration command
  and a reproducibility or parity check, are listed separately and not counted.
  Undeclared generated output stays counted.
- The count is not rename-aware. A rename counts as a deletion and an addition.

### Exceptions

A unit that must exceed a limit records one exception with a reason and the
verification that supports it, in the unit table, the stack plan and the draft
PR body.

| Class | Use |
| --- | --- |
| `atomic` | No smaller revision can install and pass checks, or a split would only overcomplicate the change |
| `mechanical` | A generated or tool-driven move that is reviewed by its command |
| `generated` | A regenerated output with reproduction and parity evidence |
| `depth` | More than three dependent layers to keep each layer small |

An exception never relaxes evidence, independent review or owner approval.

## Before independent review

Before it opens a draft, the agent runs `remediate stack` on the committed
head. For a head with 100 or more counted files, it reflects on whether the
unit can be sliced into smaller installable heads. If it can, it slices instead
of opening the large draft. If not, it confirms the exception and its reason
in the PR body. It reruns the check on the final heads before requesting
independent review and repeats the reflection for any head that changed. Each PR body also records the planned estimate, the actual
count and the reason for any difference.

## Last resort: slice an oversized layer

Slicing applies only when a committed layer has 100 or more counted files
without a fitting exception, re-planning the remaining work cannot fix it, and
smaller installable heads exist without added adapters, throwaway states or
fragile ordering. A layer at 70 to 99 files is not sliced; the agent records
its reason. The agent:

1. Records the planning miss: the estimate and the actual count, the cause and
   the correction to the plan.
2. Updates the unit table, cutting at existing green checkpoints where possible.
   Otherwise it groups the changed paths by prerequisite: compatibility, caller
   groups, then the final bump.
3. Rebuilds each slice on new branches from its parent and leaves the original
   branch untouched. It never force-updates a published branch.
4. Verifies every head with a clean install, tests and both Audit scopes,
   confirms that the top slice matches the original head's tree, and renews
   reviews.
5. If the original draft was already published, states in its PR body that the
   slices supersede it and links them. Closing it is left to the owner.

## Example: a runtime-dependent refactor

Two caller modules use an API that changes in a dependency update that needs a
newer runtime. The reviewed specification plans three layers:

| Layer | Parent | Content | Estimate |
| --- | --- | --- | ---: |
| 1 | `main` | Dual-compatible API or adapter, both caller groups and their tests, on the existing runtime | 35 |
| 2 | Layer 1 | Runtime pin and the minimum lockfile changes to install, verified in its environments | 12 |
| 3 | Layer 2 | Dependent package bump, adapter removal, scope comparisons and behavior checks | 20 |

The two caller groups share layer 1 only because, with the adapter, they fit
one review pass. An independent workspace cleanup is a sibling of layer 1 on
`main`. When the caller groups do not fit one review pass with the adapter,
layer 1 holds only the adapter and its tests, and each caller group gets its
own chained layer, with a `depth` exception instead of one
large caller layer.

## Check the layers

The installed [branch management guide](../../agent/assets/remediate/references/stack.md#check-the-layers-against-the-plan)
describes the plan file. The agent adds each layer to `PLAN.json` once it has a
commit and runs:

```sh
./.zazzles/bin/remediate stack . PLAN.json
```

The result lists each layer's changed paths. Under `sizes` it gives each layer's
`counted` files, `lockfiles`, `generated` paths, `depth`, `signal` and any
declared `exception`. Under `advisories` it lists each `size_warn`,
`size_exceeds` and `depth_exceeds` with its `branch`, `kind`, `value`, `limit`
and `excepted`, which is true when the layer's exception covers it. The check reads only
local commits and grants no permission to publish.
