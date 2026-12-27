---
last_updated_at: 2026-12-27
---

# Run artifacts

This standard governs where everything that a run produces is kept: a scan, an audit, a measurement, a build of a
sample application, or a trial program. It says what goes into Git, what is kept beside the worktrees, and what is
thrown away. It applies to all work on Zazzles.

Git holds what a reader, a test, a build or the product needs. A file that a run produced MUST be committed only
when one of them needs the file itself, and not only its numbers. The pull request that adds such a file MUST name
that reader. What a command can produce again, and nothing reads, stays out (owner direction, 2026-12-25; the test of
the reader is proposed with this standard).

`<container>` is the directory that holds `.bare/` and the worktrees
([worktree location](../../AGENTS.md#worktree-location)). Tracked pages write it as `<DEV_ROOT>/zazzcode/zazzles`.

Some rules below say that they are proposed with this standard. Such a rule has no earlier decision behind it. It
applies like every other rule once the owner has merged this standard.

## Where each kind usually goes

| Kind | Place | In Git | Seen by other worktrees | Kept until |
|---|---|---|---|---|
| A conclusion: the numbers, the verdict, the way to repeat the run | `.zazz/evaluation/`, and the reading of it in `.zazz/learnings/` | Yes | Yes | It is replaced, and then it is marked outdated ([learnings index](../learnings/README.md#how-to-add-to-this)) |
| A published answer key, a decision trace, and a script or data file that a later evaluation uses again | `.zazz/evaluation/` or `docs/samples/` ([`.zazz/ephemeral/README.md`](../ephemeral/README.md)) | Yes | Yes | The evaluation that uses it is dropped |
| An input or an expected result that a test reads, a golden file that a command writes again, pinned source data that a build or a test reads, and a generated file that the product embeds | The `testdata/` directory of the package that owns it, and for an embedded file that package itself ([testing](testing.md); [contributing](../../docs/contributing.md#refresh-the-runtime-schedules)) | Yes | Yes | The test or the product no longer reads it |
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

The first four rows are the usual places for what Git takes. They are not a limit: the test of the reader decides.
Where the last column links no owner, it is proposed with this standard on 2026-12-25.

## Raw output stays outside every worktree

Use a fresh run directory under `<container>/_test-findings/<sample>/run-<id>/` unless the
owner names another place outside every worktree. Pass the directory with `--output-dir`
for Code Scan. Give each Audit run a fresh directory and retain the entire bundle.
The only worktree exceptions are files that [Git takes](#what-git-takes) and the notes and
cache allowed in [local scratch](../ephemeral/README.md).

### Reference samples

Identify a fixture by upstream URL and agreed revision. Future fixture configuration must
allow a per-machine root override. Do not run a reference application for source inspection.
Treat the [pinned checkouts](../project/vulnerable-sample-apps.md#applications) as read-only.
Before and after scanning, verify the checkout exists, `HEAD` matches the pin and
`git status --porcelain --ignored` is clean. Agents MUST NOT edit, format, install dependencies
or write output there. Use the required source export for `vuln-django-play-plus` and
[an independent copy for repairs](../../docs/samples/reference-policy.md#remediate-a-copy).
The [orientation](../docs/zazzles-agent-orientation.md#available-vulnerable-sample-apps) lists
the usual locations.

### Retaining evidence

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

The test of the reader decides. The output of a build, a download cache and a container image can be produced again
and are read by nothing, so they stay out.

Files that pass the test are, for example: a fixture or a golden file, source data that is pinned as it was
published and a generated file that the product embeds
([contributing](../../docs/contributing.md#refresh-the-runtime-schedules)), a decision trace, a published sample
report, and a report or a screenshot that a specification shows. A fixture MUST be the smallest input that shows
the case, with its expected result beside it ([testing](testing.md)).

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

This rule is proposed with this standard, and applies to pages and numbers that are added after it. A review
recomputed a results page from its saved files and found wrong counts and runs that had not been saved
([pull request 682](https://github.com/zazzcode/zazzles/pull/682)).

### Desired ✅

```text
Raw output is under `<DEV_ROOT>/zazzcode/zazzles/_test-findings/<sample>/bearer-20261124-1/`
(`results.json`). Every run exited 1, which is Bearer's status for "findings present".
# .zazz/evaluation/bearer-results.md
```

## When the measurement ends

These rules are proposed with this standard.

When the measurement ends, its raw output stays in the run folder. The session MUST remove everything else that the
measurement created, wherever it is, unless the table above keeps it longer or the owner keeps it. That is, for
example, the caches, the containers, images and volumes, and the copies that it made to build or to measure. It MUST
ask the owner before it removes a volume that holds data which is not saved in the run folder.

While the measurement goes on, what a later session needs is kept in the run folder, with a note there that lists
it.

The session MUST NOT delete, stop or prune what this measurement did not create, unless the owner agrees. A cache
that it only added to, such as a shared Maven repository in the home directory, is not its own.

Its final report MUST list what it left outside the repository, with sizes: the run folder under `_test-findings/`,
and each image, container, volume and cache that stays.

## Paths in tracked pages

Resolve `<DEV_ROOT>` on each computer at the start of the session. Tracked pages and
configuration MUST name a local place by `<container>` or `<DEV_ROOT>` and MUST NOT
contain a home directory or a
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
- [Credential handling and live permissions](agent-execution.md#credentials-and-live-model-calls).
