---
last_updated_at: 2026-12-25
---

# Run artifacts

This standard governs where everything that a run produces is kept: a scan, an audit, a measurement, a build of a
sample application, or a trial program. It says what goes into Git, what is kept beside the worktrees, and what is
thrown away. It applies to all work on Zazzles.

Git holds what a reader or a test needs. It MUST NOT hold what a command can produce again (owner direction,
2026-12-25).

`<container>` is the directory that holds `.bare/` and the worktrees
([worktree location](../../AGENTS.md#worktree-location)).

## Where each kind goes

| Kind | Place | In Git | Seen by other worktrees | Kept until |
|---|---|---|---|---|
| A conclusion: the numbers, the verdict, the way to repeat the run | `.zazz/evaluation/`, and the reading of it in `.zazz/learnings/` | Yes | Yes | It is replaced, and then it is marked outdated |
| An answer key, a decision trace, and a script or data file that a later evaluation uses again | `.zazz/evaluation/` or `docs/samples/` | Yes | Yes | The evaluation that uses it is dropped |
| An input or an expected result that a test reads | The `testdata/` directory of the package that owns the test | Yes | Yes | The test is removed |
| A published sample report | `docs/samples/` | Yes | Yes | The [reference policy](../../docs/samples/reference-policy.md) says |
| The raw output of a run: reports, bundles, tool output, logs, and the scripts and trial program that only this run used | `<container>/_test-findings/<topic or sample>/<run>/` | No | Yes | No tracked page cites it any more |
| Notes of the current task: run logs, handoffs, previews, one-off helpers | `.zazz/ephemeral/` | No | No | The task ends |
| The Go build cache | Where Go keeps it, or `.zazz/ephemeral/` | No | No | It is cleaned |
| Tools that sessions share: the Go toolchain and module cache | `<container>/.tools/` | No | Yes | They are replaced |
| A download cache of a build or a package manager: a Maven repository, a Gradle home, an npm cache | The session's temporary directory | No | No | The run ends |
| A container image | The container tool's own storage | No | Yes, on the same computer | The run ends, unless the owner keeps it |
| A copy of a sample application that is made to build it or to measure it | A temporary directory, made with `git archive` | No | No | The run ends |
| A copy of a sample application that is being repaired | Its own checkout, as the [reference policy](../../docs/samples/reference-policy.md#remediate-a-copy) says | Its own repository | Yes | The reference policy says |

The owners of the places: [`.zazz/ephemeral/README.md`](../ephemeral/README.md) for task notes, answer keys and
decision traces, [worktree setup](../docs/worktree-setup.md#linked-computer-agent-toolchain) for `.tools/`, the
[orientation](../docs/zazzles-agent-orientation.md#available-vulnerable-sample-apps) for sample checkouts, the
[learnings index](../learnings/README.md#how-to-add-to-this) for evaluation and learnings pages, and
[testing](testing.md) for fixtures.

## Raw output stays outside every worktree

A run MUST write its output to `<container>/_test-findings/`
([`.zazz/ephemeral/README.md`](../ephemeral/README.md)). It MUST NOT write into a worktree, except the tracked pages
and fixtures of the first four rows and the notes in `.zazz/ephemeral/`. It MUST NOT write into the checkout of a
sample application ([orientation](../docs/zazzles-agent-orientation.md#available-vulnerable-sample-apps)).

A tracked page MUST NOT cite a file under `.zazz/ephemeral/` as its evidence. A session in another worktree cannot
read it, and a deleted worktree takes it along.

The scripts and the trial program that only this run used are part of its output. They MUST be kept in the same run
folder, because a reviewer who recomputes a number needs them
([pull request 682](https://github.com/zazzcode/zazzles/pull/682), where a review recomputed a results page from its saved files).

### Desired ✅

```text
The raw outputs, the scripts and the program are in `<container>/_test-findings/audit-java-step-0/`,
beside the worktrees and outside Git.
# pull request 682, .zazz/evaluation/audit-java-step-0.md
```

### Not desired ❌

```text
- Every other reading is under "Deviations" of the run log
  (`.zazz/ephemeral/juiceshop-nextjs-hardening-run-log.md`, not committed).
# .zazz/evaluation/juiceshop-hardening-results.md
```

## What Git takes

A build output, a download cache, a built archive and a container image MUST NOT be committed (owner direction,
2026-12-25). A raw tool output MUST NOT be committed as it is. A fixture MUST be the smallest input that shows the
case, cut from the raw output or written by hand, with its expected result beside it ([testing](testing.md)).

A pull request that adds a file larger than 1 MiB MUST say in its description why the file cannot be smaller. This
limit is proposed with this standard on 2026-12-25 and has no earlier decision behind it. On that day 11 of the 2,131
files under `testdata/` were larger.

### Desired ✅

```text
The probe of step 0 is a test, with Maven's trees as the expected result. Tests run without network
on saved documents.
# pull request 682, .zazz/proposals/audit-java.md, step 2. The probe and its trees are about 70 KB; the
# 562 MB that the real build downloaded are not kept.
```

## A results page names its files

A page under `.zazz/evaluation/` MUST state where the raw output is, the base commit, the versions and digests of the
tools and images, and the commands that repeat the run. Each number in it MUST be computed from a saved file, or be
marked as not saved. A review recomputed the first results page of one run from its saved files and found wrong
counts and runs that had not been saved ([pull request 682](https://github.com/zazzcode/zazzles/pull/682)).

An image or a tool that is not kept MUST be recorded by its exact version or digest, so that it can be fetched again.

### Desired ✅

```text
32 vulnerable packages are shipped. OSV-Scanner finds 21. The other 11 are under wrong names.
...
Can such a JAR be identified? Yes, in the one case tried. From the session, not saved.
# pull request 682, .zazz/evaluation/audit-java-step-0.md
```

## When the run ends

The session MUST delete the copies it made to build or to measure, and the download caches it filled. It MUST NOT
delete an image, a volume, a cache or a folder that it did not create. Its final report MUST list what it left
outside the repository, with sizes: the run folder under `_test-findings/`, and any image or cache that stays (owner
direction, 2026-12-25).

## Paths in tracked pages

A tracked page MUST name a place by `<container>` or `<DEV_ROOT>` and MUST NOT contain a home directory or a
session's temporary path ([portable workspace](../docs/zazzles-agent-orientation.md#portable-workspace-and-dev_root)).

## What this standard does not cover

- Which evidence a pull request carries: [testing](testing.md).
- How a sample report is curated and published, and how a copy of a sample is repaired: the
  [reference policy](../../docs/samples/reference-policy.md).
- The saved folder of an Audit run and Audit's shared cache: the
  [Audit guides](../../docs/audit/guides/saved-audits.md) and
  [advisory sources](../../docs/audit/advisory-sources.md#shared-cache).
- Credentials and `.env` files: [AGENTS.md](../../AGENTS.md#credentials-and-live-model-calls).
