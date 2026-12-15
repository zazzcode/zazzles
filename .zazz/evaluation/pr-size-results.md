# PR size results

Counts from [`tools/prsize`](../../tools/prsize/main.go) on merged history, recorded 2026-12-13 for
the [PR size limits](../specifications/pr-size-limits.md). Each pull request is counted from the
first parent of its merge commit to the merge commit, which is the comparison CI uses. No pull
request body was supplied, so nothing is declared generated or excepted. The limits were the
ones set when the rule was adopted: a warning at 50 counted files, a cap at 75 and a fixture
warning at 150. The
[learnings page](../learnings/pr-slices/README.md) gives the reading.

```bash
go run ./tools/prsize -base "<merge-commit>^1" -head "<merge-commit>"
```

The counter reads its settings from the base commit, and history before the limits were adopted
has no `.zazz/settings.yaml`, so this command fails there as written. These counts used the
limits and classes that file now holds, built into the counter before it read them from a
commit. To repeat one, count a pair of scratch commits that add the current settings file to
both the base and the head. An independent review repeated pull request 148 that way and got
the same numbers.

## Audit 19 as one pull request

[Pull request 148](https://github.com/zazzcode/zazzles/pull/148), base `1a48d723`, head
`6b2fcd98`. GitHub reports 435 changed files.

| Class | Files | Signal |
|---|---:|---|
| Counted | 176 | `exceeds` (cap 75) |
| Fixtures | 250 | `fixture_warn` (limit 150) |
| Mirrors | 6 | |
| Renames | 3 | |
| Generated | 0 | None declared |
| Excluded | 0 | |

## Audit 19 as five slices

The same 435 files, each assigned by path to the first slice that needs it. This is a partition
of the merged diff, not five rebuilt branches: a file that two slices would edit is counted once,
in the lower slice, so real slices would each be a few files larger.

| Slice | Counted | Size | Fixtures | Mirrors | Renames |
|---|---:|---|---:|---:|---:|
| Schedule capture and replay | 42 | `normal` | 22 | 4 | 3 |
| Discovery | 31 | `normal` | 107 | 2 | 0 |
| Runtime baselines and projection | 38 | `normal` | 54 | 0 | 0 |
| Reporting | 39 | `normal` | 25 | 0 | 0 |
| Agent intake | 26 | `normal` | 42 | 0 | 0 |
| Total | 176 | | 250 | 6 | 3 |

Shared files (the series specifications, `audit/cli/run.go`, the schema loader and its schemas)
went to the schedule slice, the lowest that owns them.

## The last 40 merged pull requests

Pull requests 107 to 176 that merged into `stage` with a merge commit.

| Size | Pull requests | Which |
|---|---:|---|
| `normal` (0–49) | 34 | The largest: 108 (46), 112 (36), 127 (32) |
| `warn` (50–74) | 3 | 107 (72), 113 (61), 159 (71) |
| `exceeds` (75 or more) | 3 | 126 (272), 146 (99), 148 (176) |

Under the limits the issue first proposed, 70 and 100, three would have warned (107, 146, 159)
and two would have exceeded (126, 148).

Two had 150 or more fixtures: 146 (196) and 148 (250). The counter's classes summed to GitHub's
changed-file count for every pull request except 163, where a renamed and edited file counts as a
deletion and an addition (18 against GitHub's 17).
