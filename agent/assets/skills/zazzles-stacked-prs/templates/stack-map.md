# Stack map

In a run with a plan, put these tables in the stacked phase's document instead of a separate file.

| Run | Integration branch | Mode | Extension version | Updated |
| --- | --- | --- | --- | --- |
| `<run-id>` | `<branch>` | `gh-stack` or `explicit-bases` | `<version or none>` | `<time>` |

## Layers

List the bottom layer first.

| Layer | Work item | Branch | Base branch and commit | Why it needs its parent | Head | Draft PR | draft publication | review follow-up |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |

## Verification per layer

| Layer | Parent commit tested on | Parent-to-child diff reviewed | Checks and audits rerun | Evidence |
| --- | --- | --- | --- | --- |

## Changes

| Time | Layer | Old parent commit | New parent commit | Reason | Re-verified |
| --- | --- | --- | --- | --- | --- |

Record every restack, retarget after a merge and remote readback of base and head.
