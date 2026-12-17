---
last_updated_at: 2026-12-13
---

# PR slices and file counts

This standard governs how Zazzles development work is split into pull requests a reviewer can
finish in one pass: how slices are planned, how a draft is counted against its base, which limits
apply, how an exception is declared, and how stacked slices are counted and reviewed. It applies
to changes in this repository. Target-application remediation follows the installed
[review-unit guidance](../../docs/agent/planning-review-units.md).

A pull request at or over the cap of counted files MUST be split or declare an exception.
Planning and the review of each draft are what keep pull requests under the cap; a red `size`
check in CI is the backstop that flags one that got through.

The numbers live in one place: the `pull_request_size` section of
[`.zazz/settings.yaml`](../settings.yaml). This standard and every guide name the limits by
their setting and MUST NOT repeat their values. The
[contract](../specifications/pr-size-limits.md#owner-decisions-2026-12-13) records the owner's
decisions behind them.

| Setting | Meaning |
|---|---|
| `warn_files_per_pr` | Counted files at which the author plans a split. |
| `max_files_per_pr` | The cap. At or over it a pull request is split or declares an exception. |
| `warn_fixtures_per_pr` | Fixture files at which the report warns. |
| `fixture_dirs` | Directory names that mark fixtures. |
| `excluded_files` | Files that are listed and never counted. |
| `mirrors` | Directories of published copies and the directories of their sources. |

The counter reads the settings from the pull request's base commit, so a pull request cannot
change the settings it is measured against. A change to the settings is itself a reviewed pull
request and applies from the next one. A pull request that introduces the settings file is
measured by its own copy. A pull request that changes `tools/prsize` or the CI
`size` job is measured by its own code, so its review MUST check those changes directly.

## Plan the slices before implementation

An initiative MAY span several deliverables. Each deliverable MUST have one branch, one draft
pull request, an outcome a reviewer can check alone, its own acceptance checks and passing
gates. A test, implementation or review-fix commit is a step inside its deliverable, not a
slice.

A specification that plans more than one pull request MUST carry a slice table with each
slice's branch, base, estimated counted files, prerequisites and boundary checks. Slices that
build on one another form a stack; independent slices are siblings that each target `stage`.
Each slice's contract and evidence MUST sit beside its implementation. The plan MUST name the
lowest slice that owns a shared schema or evaluator change, and higher slices MUST keep that
contract compatible as they land. The plan MUST say what state `stage` is in while only part of
the stack has merged.

Split by review concern, following the
[decomposition strategy](../docs/human-in-loop-pr-review-strategy.md#decomposition-strategy).
The file count measures the result; it MUST NOT be the reason a cohesive change is cut in two.

### Desired ✅

```markdown
| Slice | Branch | Base | Est. counted | Prerequisites | Boundary checks |
|---|---|---|---:|---|---|
| Schedule capture and replay | audit-19a-schedules | stage | 42 | none | Replay test reads the captured schedule |
| Discovery | audit-19b-discovery | audit-19a-schedules | 31 | Schedule schema | Discovery output validates against the lifecycle schema |
| Reporting | audit-19f-report | audit-19b-discovery | 39 | Discovery records | Report test renders a discovery fixture |
```

### Not desired ❌

```text
[AUDIT+AGENT+DOC] Runtime lifecycle evidence and Python upgrade evaluation
# one draft, 435 changed files: schedule capture, discovery, recommendation,
# reporting and Agent intake together (pull request 148). Focused checks
# passed and a later cross-slice review still found further cases.
```

## Count each draft against its pinned base

Authors MUST count a draft with the repository counter against its actual base commit: the merge
base with `stage` for a bottom or sibling slice, and the parent branch's tip for a higher slice.

```bash
go run ./tools/prsize -base "$(git merge-base origin/stage HEAD)"
go run ./tools/prsize -base <parent-tip> -head <slice-tip> -body pr-body.md
```

The counter puts every changed path, deletions included, in exactly one class. The first
matching row wins, and anything undeclared or unproven stays in the main count.

| Class | Paths | Treatment |
|---|---|---|
| `renames` | A rename with identical content and file mode | Listed as one entry. Any other rename is a deletion and an addition. |
| `excluded` | The files in `excluded_files` | Listed, never counted. |
| `generated` | Output declared in the PR body with its command and check | Listed separately. |
| `mirrors` | A file in a `mirrors` copy directory that is identical to its source at the head | Listed separately. A copy that differs is counted. |
| `fixtures` | Any path inside a directory named in `fixture_dirs` | Separate count, with its own warning. |
| `counted` | Everything else: product code, hand-written tests, docs, skills, standards, specifications and schema sources | The main count. |

On pull requests into `stage`, the `size` job in CI runs the same count against the current
pull request description and puts its summary and signal lines in the job summary. A slice that
targets a parent branch is counted locally until it targets `stage`.

The command fails when the base is not an ancestor of the head. Bring the slice up to date
with its parent or pin its actual base; do not count against a parent that has moved.

## Limits and checkpoints

| Counted files | Size | Action |
|---|---|---|
| Under `warn_files_per_pr` | `normal` | Continue within the slice's scope. |
| From `warn_files_per_pr` up to the cap | `warn` | Plan the split at the next green checkpoint. Record the reason when only a small remainder, roughly fewer than ten files, completes the slice. |
| `max_files_per_pr` or more | `exceeds` | The author MUST split the pull request or declare an exception. Until then the counter exits 1 and the CI `size` check is red. |

A pull request with `warn_fixtures_per_pr` or more fixtures gets a warning. Fixtures never fail
the check.

The `size` check is not required for merge. A red check tells the owner the pull request is
over the cap with no declared reason, and the owner decides at merge.

Authors MUST run the counter before opening a draft and after each push to it. A head at or
over the cap MUST be split before the draft is opened, unless its specification planned an
exception.

Authors MUST estimate each slice before starting. At each green checkpoint, a commit where the
slice's gates pass, the author MUST report counted files, fixtures and generated changes. When a
split is needed, the author MUST finish the current passing checkpoint, keep its evidence in the
lower draft, and start the next dependent branch from that checkpoint, or a sibling when the
remaining work is independent. A split that only moves a boundary is recorded in the plan. A
split that changes acceptance or scope MUST go through a specification update.

Each draft pull request body MUST give the counter's summary line, with the base it used, and
the slice's planned estimate.

## Declare generated output and exceptions

Declarations live in one fenced `pr-size` block of JSON in the pull request body. `generated`
entries name a changed file, or a directory ending in `/`, with the command that reproduces it
and the test or provenance evidence. An `exception` names its class, reason and verification:

- `mechanical`: the generating command or script, so a reviewer can reproduce the move.
- `generated`: reproduction and parity evidence for the refresh.
- `atomic`: why smaller slices would fail their own gates.

A `generated` entry MUST cover only files its command writes. Hand-written code, tests and
documents MUST NOT be declared generated, even inside a directory of generated files. The
counter cannot run the command, so it takes a declaration on trust and the review checks it.

An exception MUST be planned in the specification and repeated in the pull request body. A
declared exception turns the `size` check green; the owner accepts it by merging. It removes no
review, test or evidence gate. Agents MUST NOT treat their own declaration as acceptance. "The
change was already written this way" is not a reason. After adding a declaration to an open
pull request, push a commit or re-run the `size` job so CI reads the new description.

### Desired ✅

````markdown
```pr-size
{
  "generated": [
    {
      "path": "audit/testdata/golden/",
      "command": "go test ./audit/cli -run TestBundleReplay -update",
      "check": "TestBundleReplay passes without -update"
    }
  ],
  "exception": {
    "class": "mechanical",
    "reason": "Moves audit/internal/freshness sources under testdata without edits",
    "verification": "git diff -M100% --stat shows only exact renames for the moved files"
  }
}
```
````

## Review of a draft pull request

The independent review of a draft pull request MUST run the counter on the reviewed head, with
the pull request body, and record its summary line. The review treats the result as a
standards finding:

- At or over the cap with no declared exception, the review MUST report a blocking finding.
  The pull request is not approvable until it is split or an exception is declared.
- A declared exception MUST be checked against the specification. An exception the
  specification did not plan, or whose reason or verification does not hold, is a blocking
  finding.
- Each `generated` entry MUST be checked: its command reproduces the files it covers and its
  check holds. A declaration that covers a hand-written file, or whose command or check does
  not hold, is a blocking finding.
- The review MUST also run the counter without the pull request body. When only the `generated`
  declarations keep the pull request under the cap, the review says so and checks each entry
  as closely as an exception.
- In the warning band, the review MUST report a `[pebble]` unless the pull request body records
  the planned split or the small-remainder reason. Recording one of them is the fix.
- A count well above the slice's planned estimate is reported even below the warning, so the
  next slice is planned better.

The fixer resolves a size finding like any other: it splits the work at the last green
checkpoint, corrects the declaration or records the planned exception, then the review runs
again.

### Desired ✅

```text
Size: prsize: 81 counted (exceeds), 12 fixtures, 0 generated, 0 mirrors, 0 renames, 1 excluded
Without the body: the same count. No declaration.

[rock] pull request size — 81 counted files, at or over max_files_per_pr, with no exception
Why: pr-slices.md requires a pull request at the cap to be split or to declare an exception
its specification planned. The specification plans one pull request and no exception.
Fix: Split at the last green checkpoint: keep the schema and its loader here and move the
report changes to a dependent pull request. Or plan an exception in the specification and
declare it in a pr-size block.
```

### Not desired ❌

````text
```pr-size
{"generated":[{"path":"src/","command":"make","check":"ok"}]}
```
prsize: 0 counted (normal), 0 fixtures, 79 generated, 0 mirrors, 0 renames, 0 excluded
# 79 hand-edited files under src/ declared generated; the check is green and
# no size signal is raised (reproduction from the review of pull request 180)
````

## Stacks

- Each layer of a stack is one slice. The bottom pull request targets `stage`, each child
  targets its immediate parent, and each layer is counted against its own parent.
- A stack has no fixed depth. An initiative MAY run to many layers when each layer is a
  deliverable a reviewer can check alone.
- A fix MUST go in the lowest unmerged layer that owns it. Shared behavior across layers gets
  one review at the top of the stack.

`gh stack` creates, updates and merges the branches and shows the stack on each pull request.
This standard adds only the count per layer. The [gh-stack guide](../docs/using-gh-stack.md)
owns the commands. Agents do not merge.

## Review areas

- For larger or cross-area work, reviewers MUST review assigned areas on the same pinned head.
  An area SHOULD hold roughly 15–30 counted files, and a review SHOULD use at most six areas.
- Each changed path MUST have one reviewing owner, and each producer-consumer boundary MUST have
  a named reviewer and a shared test.
- Important fixture values are reviewed through their tests. A generated file is inspected
  directly when a finding depends on it.
- Each review records the reviewer's role, the reviewed commit, findings and evidence.
- Review passes run in sequence. Within a pass, independent reviews MAY run side by side. One
  fixer verifies each finding, records its disposition and reruns the gates before the next pass.

## Related standards

- [pr-process.md](pr-process.md) — titles, one logical change per pull request and draft-first
  human merge.
- [spec-hygiene.md](spec-hygiene.md) — the specification that carries the slice table.
- [testing.md](testing.md) — fixtures, goldens and the evidence a pull request carries.
