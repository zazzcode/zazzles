---
last_updated_at: 2026-12-25
---

# Run artifacts

This standard governs where everything that a run produces is kept: a scan, an audit, a measurement, a build of a
sample application, or a trial program. It says what goes into Git, what is kept beside the worktrees, and what is
thrown away. It applies to all work on Zazzles.

Git holds what a reader or a test needs: the kinds in the first four rows of the table. Anything else that a command
can produce again MUST NOT be committed (owner direction, 2026-12-25).

`<container>` is the directory that holds `.bare/` and the worktrees
([worktree location](../../AGENTS.md#worktree-location)). Tracked pages write it as `<DEV_ROOT>/zazzcode/zazzles`.

## Where each kind goes

| Kind | Place | In Git | Seen by other worktrees | Kept until |
|---|---|---|---|---|
| A conclusion: the numbers, the verdict, the way to repeat the run | `.zazz/evaluation/`, and the reading of it in `.zazz/learnings/` | Yes | Yes | It is replaced, and then it is marked outdated ([learnings index](../learnings/README.md#how-to-add-to-this)) |
| A published answer key, a decision trace, and a script or data file that a later evaluation uses again | `.zazz/evaluation/` or `docs/samples/` ([`.zazz/ephemeral/README.md`](../ephemeral/README.md)) | Yes | Yes | The evaluation that uses it is dropped |
| An input or an expected result that a test reads, a golden file that a command writes again, and pinned source data that a build or a test reads | The `testdata/` directory of the package that owns it ([testing](testing.md)) | Yes | Yes | The test is removed |
| A published sample report | `docs/samples/` ([samples](../../docs/samples/README.md#refresh-the-saved-views)) | Yes | Yes | Not decided ([issue 680](https://github.com/zazzcode/zazzles/issues/680)) |
| An answer key that is withheld, because repair tests use the application | The run folder under `_test-findings/`. The tracked page names the place and does not publish the rows ([answer keys](../evaluation/answer-keys.md#what-the-keys-leave-out)) | No | Yes | The owner agrees to delete it |
| The raw output of a run: reports, bundles, tool output, logs, and the scripts and trial program that only this run used | `<container>/_test-findings/<topic or sample>/<run>/` | No | Yes | The owner agrees to delete it, and never while a page on an open branch cites it |
| Notes of the current task: run logs, handoffs, previews, one-off helpers | `.zazz/ephemeral/` | No | No | The task ends |
| The Go build cache | Where Go keeps it, or `.zazz/ephemeral/` ([`.zazz/ephemeral/README.md`](../ephemeral/README.md)) | No | Go's own cache: yes | It is cleaned |
| Tools that sessions share: the Go toolchain and module cache | `<container>/.tools/` ([worktree setup](../docs/worktree-setup.md#linked-computer-agent-toolchain)) | No | Yes | They are replaced |
| A download cache that a run creates for itself: a Maven repository, a Gradle home, an npm cache | The session's temporary directory | No | No | The measurement ends |
| A container image, a container and a volume that a run creates | The container tool's own storage | No | Yes, on the same computer | The measurement ends, unless the owner keeps it |
| A copy of a sample application that is made to build it or to measure it | A temporary directory, made with `git archive` | No | No | The measurement ends |
| A copy of a sample application that is being repaired | Its own checkout ([reference policy](../../docs/samples/reference-policy.md#remediate-a-copy)) | Its own repository | Yes | Not decided. This standard never deletes it |

Where the last column links no owner, it is proposed with this standard on 2026-12-25.

## Raw output stays outside every worktree

A run MUST write its output to `<container>/_test-findings/`, unless the owner names another place outside every
worktree ([`.zazz/ephemeral/README.md`](../ephemeral/README.md);
[orientation](../docs/zazzles-agent-orientation.md#branches-and-worktrees)). It MUST NOT write into a worktree, except
the tracked kinds of the first four rows and the notes and the cache that `.zazz/ephemeral/` takes. It MUST NOT write
into the checkout of a sample application
([orientation](../docs/zazzles-agent-orientation.md#available-vulnerable-sample-apps)).

A tracked page MUST NOT cite a file under `.zazz/ephemeral/` as its evidence. That folder holds nothing important, and
what another worktree needs does not belong there ([`.zazz/ephemeral/README.md`](../ephemeral/README.md)).

The scripts and the trial program that only this run used are part of its output. They MUST be kept in the same run
folder. This rule is proposed with this standard: a review that recomputed a results page from its saved files needed
them ([pull request 682](https://github.com/zazzcode/zazzles/pull/682)).

### Desired ✅

```text
... Output, keys, result
tables and checks are in `<DEV_ROOT>/zazzcode/zazzles/_test-findings/app-scans-20261215/`.
# .zazz/evaluation/application-scans-20261215.md
```

### Not desired ❌

```text
- Every other reading is under "Deviations" of the run log
  (`.zazz/ephemeral/juiceshop-nextjs-hardening-run-log.md`, not committed).
# .zazz/evaluation/juiceshop-hardening-results.md
```

## What Git takes

A build output, a download cache, a built archive and a container image MUST NOT be committed (owner direction,
2026-12-25).

The output of a tool is committed only as one of the tracked kinds of the first four rows: a fixture or a golden
file, a decision trace, a published sample report, or source data that is pinned as it was published
([contributing](../../docs/contributing.md#refresh-the-runtime-schedules)). A fixture MUST be the smallest input that
shows the case, with its expected result beside it ([testing](testing.md)).

A pull request that adds a file larger than 1 MiB outside `docs/samples/` MUST say in its description why the file
cannot be smaller. This limit is proposed with this standard and has no earlier decision behind it. The size of
`docs/samples/` is the subject of [issue 680](https://github.com/zazzcode/zazzles/issues/680). With `stage` at
`7142f4853`, 88 tracked files were larger than 1 MiB: 75 in `docs/samples/`, 11 under `testdata/` and 2 elsewhere.

### Desired ✅

```text
- fixtures live under the owning package's `testdata/` ... as real source files
- expected output lives beside them as a descriptive `.json` golden file
- update goldens with an explicit `-update` flag, never by hand-editing
# .zazz/standards/testing.md
```

## A results page names its files

A results page is a page under `.zazz/evaluation/` that reports the numbers of a run. It MUST state where the raw
output is, the commit of the code that ran, the versions of the tools, and for a container image its digest, and the
commands that repeat the run. Each number in it MUST be computed from a saved file, or be marked as not saved.

This rule is proposed with this standard. A review recomputed a results page from its saved files and found wrong
counts and runs that had not been saved ([pull request 682](https://github.com/zazzcode/zazzles/pull/682)).

### Desired ✅

```text
Raw output is under `<DEV_ROOT>/zazzcode/zazzles/_test-findings/<sample>/bearer-20261124-1/`
(`results.json`). Every run exited 1, which is Bearer's status for "findings present".
# .zazz/evaluation/bearer-results.md
```

## When the measurement ends

These rules are proposed with this standard.

When the measurement ends, or earlier when the owner agrees, the session MUST delete the copies that it made to build
or to measure, and the caches that it created for this run. A measurement that goes on in a later session keeps them
until then.

The session MUST NOT delete, stop or prune an image, a container, a volume, a cache or a folder that it did not
create. A cache that it only added to, such as a shared Maven repository in the home directory, is not its own.

Its final report MUST list what it left outside the repository, with sizes: the run folder under `_test-findings/`,
and each image, container, volume and cache that stays.

## Paths in tracked pages

A tracked page MUST name a place by `<container>` or `<DEV_ROOT>` and MUST NOT contain a home directory or a
session's temporary path ([portable workspace](../docs/zazzles-agent-orientation.md#portable-workspace-and-dev_root)).

## What this standard does not cover

- Which evidence a pull request carries: [testing](testing.md).
- How a sample report is refreshed and published: [samples](../../docs/samples/README.md#refresh-the-saved-views).
- How an unchanged baseline and a repair copy of a sample are handled: the
  [reference policy](../../docs/samples/reference-policy.md).
- Who may read an answer key: [project preferences](project-preferences.md).
- The saved folder of an Audit run and Audit's shared cache: the
  [Audit guides](../../docs/audit/guides/saved-audits.md) and
  [advisory sources](../../docs/audit/advisory-sources.md#shared-cache).
- Credentials and `.env` files: [AGENTS.md](../../AGENTS.md#credentials-and-live-model-calls).
