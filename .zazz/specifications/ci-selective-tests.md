# CI selective tests

Make pull-request CI test only the packages a change can affect, and finish well inside Go's
10-minute package limit without raising any time limit, deleting a test or weakening an assertion.
The [contributor guide](../../docs/contributing.md#verification) describes the resulting CI.

## Scope

- `tools/testselect` identifies documentation-only diffs before loading the Go package graph.
  Eligible files are ordinary Markdown in repository prose locations or a top-level module README.
  The comparison includes deletions and both paths of a rename. Runtime assets, test fixtures,
  sample artifacts, schema mirrors, workflow and tooling paths, and changes to file modes fall
  outside the documentation lane.
- For other pull requests, `tools/testselect` uses changed files, the `go list -test` graph,
  embeds and the paths tests read outside their directory. It prints the reason for every package.
  Pushes to `stage` and `main` use the pushed range to identify documentation-only changes.
  Other pushes run the full Go suite. Missing or unverifiable comparisons select full coverage.
- `.github/workflows/ci.yml` runs the `check` job for selection and Markdown lint on every event.
  It lints shipped assets and checks installer shell syntax when selected. The Go `build` job
  handles formatting, vet and builds. Area jobs run selected tests. A documentation-only diff
  skips the Go build and test jobs. The `result` job requires lint and the expected status of
  the Go jobs, including the verified skip for a documentation-only diff.
- Tests that only build and measure large data skip under the race detector through their
  package's `skipUnderRace` helper and run again without it in the same job.

## Acceptance criteria

- `TestChoose`, `TestLoadModule` and `TestRunWritesMatrix` cover a source file, a test file, a
  `testdata` file, an embedded file, a file read by another package's tests, a file in no package,
  documentation, `go.mod`, the workflow, `tools/`, renames and an unknown base.
- `TestRepositoryReads` fails when a test path literal resolves to the module root without a
  reviewed override. It confirms the ordinary selector still tracks shipped remediation assets,
  the remediation walkthrough and Audit guide reads.
- `TestRunDocumentationOnly`, `TestRunPushCoverage` and
  `TestRunDocumentationExcludesRuntimeAndConfiguration` verify early exit without a Go graph,
  Markdown additions, deletions and renames, mixed PRs, full push fallback and sensitive paths.
- On the pull request, probe commits show that an audit-only, a scan-only and an agent-only change
  each run only their area; documentation-only changes run Markdown lint and the result gate;
  a workflow or `go.mod`
  change runs every area; a failing test in a selected package fails the run; a failing test in an
  unselected package passes the pull request and fails the full run. The pull request records the
  run IDs and job times.
- Every package's test step stays under 4 minutes in CI where the selection and race changes allow
  it; the pull request reports any package that does not.

## Implementation and review change log

2026-12-13. Split the Go checks from Markdown lint and added the documentation-only lane for
PRs and verified push ranges. Scoped the installer guidance tests' repository-root reads to
their actual assets and walkthrough.
