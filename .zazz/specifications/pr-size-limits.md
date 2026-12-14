# PR slices and file-count limits

Source: [Feature #150](https://github.com/zazzcode/zazzles/issues/150). Keep Zazzles development
pull requests small enough to review in one pass: plan the slices before implementation, count
each draft against its actual base, flag a draft at the cap in its review and in CI, and review
the boundaries between slices. Target-application remediation has its own guidance in
[review units](agent/framework-rebuild/review-units.md) and keeps its own advisory limits.

## What exists before this work

| Item | State on `stage` |
|---|---|
| Size and depth summary for target-application stacks (`agent/internal/intake/stack_size.go`) | Implemented for remediation plans. It counts lockfiles, has no fixture, schema-mirror or rename class, and reads declarations from a plan file. `agent/internal/` cannot be imported from `tools/`. |
| [PR process](../standards/pr-process.md) | One logical change per PR. No size, slice or stack rule. |
| [Human review strategy](../docs/human-in-loop-pr-review-strategy.md#decomposition-strategy) | Decomposes by review concern and names an approved stack map. Leaves the stack size and size signals as open decisions. |
| [gh-stack guide](../docs/using-gh-stack.md) | Stack mechanics with `gh stack`. Nothing about the size of a layer. |
| `pr-review` skill | Sizes a review with a raw `wc -l` of changed paths. |
| CI | No size check. |

## Scope

- `.zazz/settings.yaml`, whose `pull_request_size` section is the one place the limits, fixture
  directories, excluded files and schema mirrors are set.
- `tools/prsize`, a read-only counter that classifies every changed path between a pinned base
  and a head once under those settings, reports the classes and paths, and exits 1 for a pull
  request at the cap without a declared exception.
- A `size` job in `.github/workflows/ci.yml` that runs the counter on pull requests into `stage`
  and fails with it. The `result` job does not need it, so existing gates are unchanged.
- A new standard, [PR slices](../standards/pr-slices.md), registered in the
  [standards index](../standards/index.yaml) and listed in the standards map in
  `.zazz/standards/contextual-split.md`, with pointers from the PR process, spec hygiene,
  the contributor guide, the gh-stack guide, the human review strategy and the `pr-builder`,
  `pr-review` and `spec-builder` skills.
- [Counts of merged history](../evaluation/pr-size-results.md), including the Audit 19 pull
  request whole and as five slices, with their reading in
  [`.zazz/learnings/pr-slices/README.md`](../learnings/pr-slices/README.md), listed in the
  learnings index `.zazz/learnings/README.md`.
- This contract, listed in the specification README and index.
- `agent/internal/intake/stack_size.go`, comments only: removes the wording that called the
  target-application limits a pilot shared with Zazzles. No value or behavior changes there.

Out of scope: branch protection, merge and branch-deletion settings, the limits and installed
guidance for target applications, splitting any open pull request, and a counter for stack depth.

## Owner decisions (2026-12-13)

- **This is a rule, not a pilot.** The limits apply to every pull request into `stage` from the
  merge of this work.
- **Warn at 50 counted files and cap at 75.** The issue proposed 70 and 100. Why: 34 of the last
  40 merged pull requests are under 50, so the lower limits cost little and catch the pull
  request that reached 99. The fixture warning stays at 150.
- **The numbers are a setting, written once, in a YAML file.** They live in
  `.zazz/settings.yaml` and no standard, guide, workflow or tool source repeats them. Why: a
  limit copied into many documents drifts when it changes, and another repository can adopt the
  counter with its own values.
- **No rule on stack depth or on how a stack is updated.** Initiatives have run to 14 stacked
  branches, so the issue's limit of about five layers is dropped. Merging a lower fix up is
  ordinary practice and is not documented, and rebasing is not forbidden. `gh stack` manages
  the branches and shows the stack on GitHub. The standard says only what size needs: each
  layer is counted against its own parent.
- **A pull request over the cap is flagged, not blocked.** The CI `size` check turns red and
  stays out of the required `result` gate. The main control is earlier: the slice plan, the
  author's count before opening a draft, and the independent review of the draft, which reports
  an over-cap pull request as a blocking finding. Why: review and the standard should stop most
  oversized drafts before CI matters, and the owner decides at merge.

## Decisions

- **The cap fails the check; the other limits warn.** At `max_files_per_pr` counted files the
  counter exits 1 unless the pull request declares an exception. `warn_files_per_pr` and
  `warn_fixtures_per_pr` never change the exit status. Why: only the main count measures
  hand-written change.
- **Settings are read from the base commit.** A pull request that introduces the file is
  measured by its own copy. Why: a pull request must not be able to raise the cap it is measured
  against; a changed limit is reviewed like any change and applies from the next pull request.
  This covers the settings only. A pull request that changes `tools/prsize` or the `size` job
  is measured by its own code, and its review checks those changes directly.
- **The settings file is YAML with one section per tool.** The counter reads only
  `pull_request_size`, rejects unknown and repeated keys inside it, and accepts a limit only as
  a whole number. Why: the file is edited by hand and is the one place the numbers live, so the
  reason for each value sits in a comment beside it; the standards index and CI are already
  YAML; and other tools can add sections without breaking this one. JSON was weighed and lost:
  it keeps the tool free of dependencies and inside Markdown lint's coverage, but allows no
  comments. `gopkg.in/yaml.v3` is already a dependency of the module.
- **A setting in the CI workflow was rejected.** Why: only CI would see it, while the author's
  count and the draft review, the main controls, would need the number written again.
- **The stack walkthrough covers counting only.** The issue also asked to show that a lower
  change refreshes affected checks and that the interface test and its reviewer are recorded.
  Those are review rules in the standard's review areas, not counter behavior, so no tool
  evidence exists for them.
- **Audit 19 is compared as a partition of its merged diff by path.** The issue asked for
  slices against their own bases. Rebuilding five branches from a merged change was not worth
  its cost; the results page says what the partition cannot show.
- **Three size bands, not four.** The issue's `small` band had no action of its own, so the
  bands are `normal`, `warn` and `exceeds`.
- **An exception is declared by the author and accepted by the owner.** A declared exception
  turns the check green, the review checks it against the specification, and the owner accepts
  it by merging, as the only person who merges. Why: no new
  approval mechanism is needed and the reason stays in the pull request body.
- **The counter is a separate tool with its own limits.** Why: Go's `internal` rule blocks
  importing the remediation limits, and target applications keep their own advisory limits
  because a refactor there follows the application's own structure.
- **Classes are decided in a fixed order, first match wins:** pure rename, excluded file,
  declared generated output, proven mirror, fixture, counted. A pure rename is a pair of paths,
  so it is taken before the single-path classes; an excluded file that is renamed unchanged is
  listed as a rename. Why: each path is classified once and anything undeclared or unproven
  stays in the main count.
- **A pure rename is a 100% similar rename with an unchanged file mode.** Any other rename counts
  as a deletion and an addition. Why: only an exact rename needs no content review.
- **A mirror is proven by the tool.** A path in a configured copy directory is a mirror when its
  blob at the head equals the blob of the same name in the source directory, or both are absent.
  Zazzles configures `docs/audit/schema/` as copies of `audit/schema/`. Why: the comparison is the parity evidence and needs no trust in a declaration.
- **A fixture is any path inside a configured fixture directory name.** Zazzles configures
  `testdata`, where the [testing standard](../standards/testing.md) puts fixtures.
- **Declarations live in one fenced `pr-size` block of JSON in the PR body,** with the
  `generated` and `exception` fields the remediation plan already uses. A `generated` path ending
  in `/` covers the changed paths under it. Why: one shape for both, and Zazzles goldens come in
  directories.
- **A `generated` declaration is taken on trust by the counter and checked by the review.** The
  counter cannot run the command, so a declaration could hide hand-written files. The standard
  forbids that, the review checks each entry and also counts without the body, and the summary
  line always shows how many files were declared generated. Why: the review is the main
  control, and a counter that ran arbitrary commands from a pull request body would be unsafe.
- **An invalid declaration fails the command.** Why: a declaration that matches nothing or omits
  its command hides a stale claim.
- **The base must be an ancestor of the head.** Why: a count against a parent that has moved
  would include the parent's changes in reverse. Bringing the child up to date restores it.
- **CI reads the current pull request description.** Why: a re-run keeps the original event, so
  an exception added after a red check would otherwise never be seen.

## Acceptance

1. `go run ./tools/prsize -base <commit> [-head <commit>] [-body <file>] [-settings <path>] [-json]`
   prints a one-line summary, the settings it applied, the signals and the paths of each class.
   The built command exits 0 for a pull request under the cap or with a declared exception, 1
   for one at the cap without an exception, and 2 for a usage error, an unknown commit, a base
   that is not an ancestor of the head, missing or invalid settings or an invalid declaration.
   `go run` reports every failure as 1, so the CI job builds the command and runs the binary.
2. `size` is `normal` below `warn_files_per_pr`, `warn` from there up to the cap and `exceeds`
   at `max_files_per_pr` or more. Signals are `size_warn`, `size_exceeds` and `fixture_warn`.
   Each is `excepted` when the body declares an exception. `over_cap` is true only for
   `size_exceeds` without an exception.
3. Settings come from the base commit, or from the head when the base has none. They are
   rejected when the section is missing or has an unknown or repeated key, a limit is not a
   whole number, the limits are not `0 < warn_files_per_pr < max_files_per_pr` with a positive
   fixture warning, a fixture
   directory is not a single name, an excluded file is not a clean repository path, or a mirror
   is not two different directories ending in `/`.
4. A declaration is rejected when it has an unknown field, more than one `pr-size` block, a
   generated path that is absolute, unclean, an excluded file, repeated or matches no changed
   path, an empty command or check, an exception class other than `atomic`, `mechanical` or
   `generated`, or an empty reason or verification.
5. The standard states the slice plan, the settings, the count, the limits and checkpoints, the
   size finding a draft review reports, the check of `generated` declarations, the exception
   format, counting stacked layers and
   review areas, in the voice and example form [docs hygiene](../standards/docs-hygiene.md)
   requires. No standard, guide, skill, workflow or tool source states a limit's value.
6. The `pr-review` skill reports an over-cap pull request without a planned exception, and a
   `generated` declaration that covers hand-written files or whose command or check does not
   hold, as a `[rock]`, and an unexplained
   count in the warning band as a `[pebble]`. The `pr-builder` skill
   counts before opening or updating a draft.
7. The contributor guide gives the local command. On a pull request the `size` job fails when
   the counter does. The `result` job is the same as on `stage`.

## Verification

Offline Go tests in `tools/prsize` build throwaway repositories:

- `TestSizeBands` covers the boundary below and at each limit.
- `TestLimitsComeFromSettings` runs with small limits and another fixture directory, and shows
  that a class the settings do not name is not applied.
- `TestSettingsComeFromTheBase` shows that a head cannot raise its own cap, that the raised cap
  applies to the next pull request, that a head introducing the file is measured by it, and
  that settings absent from both commits are an error.
- `TestRejectedSettings` is one table of the rejected settings in item 3, including a limit
  written as text, a fraction or a truth value, and `TestRepositorySettings` loads the
  repository's own file.
- `TestExactRenameComesFirst` pins the first step of the class order.
- `TestClassifyEachPathOnce` covers the class overlaps: a declared golden under a fixture
  directory, an excluded and a nested `go.sum`, an identical and a differing mirror, a deleted
  mirror, a pure rename among fixtures, a renamed and edited file, a rename with a mode change
  and deleted paths. Every changed path appears in exactly one class.
- `TestSignalsAndException` covers the warning, the cap, the fixture warning, which never fails
  the check, and a declared exception.
- `TestRejectedDeclarations` is one table of the rejected declarations in item 4, and
  `TestParseBody` covers the block forms, including a line of inline code that looks like a
  fence.
- `TestStackWalkthrough` builds a three-layer stack, each case on a fresh repository. Each
  layer counted against its own parent holds only its own paths. After the bottom layer merges,
  a test merge of the child counted against its first parent, the comparison CI uses, holds
  only the child's paths. A parent with a lower fix is rejected as a base until the child is
  brought up to date, by a merge or a rebase. A sibling at the cap fails the check without an
  exception and passes with a mechanical one.
- `TestRun` covers the text and JSON output, the three exit statuses, the settings flag and
  reading the body file.

Run `gofmt -l tools`, `go vet ./...`, `go build ./...`, `go test -race ./tools/... -count=1` and
`go run ./tools/mdlint -base <base> -head HEAD`. The `size` job is verified on the pull
request: this change passes, and the workflow change makes CI run every area.

## Validation record

Recorded 2026-12-13 on the implementation branch, Go 1.27.3.

| Check | Result |
|---|---|
| `gofmt -l tools agent/internal/intake` | No output |
| `go vet ./...` | Passed |
| `go build ./...` | Passed |
| `go test -race ./tools/... ./agent/internal/intake -count=1` | Passed |
| `go run ./tools/mdlint -base <base> -head <change>` | No findings |
| Relative links and anchors in the 16 changed Markdown files | All resolve |
| `git diff` of `.github/workflows/ci.yml` | Additions only: the `size` job. The `result` job is unchanged. |
| Exit statuses of the built command | 0 under the cap, 1 at the cap, 2 for an unknown commit; `go run` gives 1 for the last |
| `go run ./tools/prsize` on this change | 27 counted, `normal`, with the settings read from the head |
| Limit values outside `.zazz/settings.yaml` | None in the standards, guides, skills, workflow or tool source; tests use their own |
| `go run ./tools/prsize` on 40 merged pull requests | Classes sum to GitHub's changed-file count; see the [results](../evaluation/pr-size-results.md) |

`go run ./tools/testselect -reads` lists no test that reads a changed document, and lists
`.zazz/settings.yaml` as read by the `tools/prsize` tests. Markdown lint does not cover YAML, so
the settings file is checked by those tests and by review. The full Go
suite was not run locally. The `size` job first runs on the pull request.
