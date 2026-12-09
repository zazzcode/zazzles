# CI selective tests

Make pull-request CI test only the packages a change can affect, and finish well inside Go's
10-minute package limit without raising any time limit, deleting a test or weakening an assertion.
The [contributor guide](../../docs/contributing.md#verification) describes the resulting CI.

## Scope

- `tools/testselect` chooses test packages from the changed files, the `go list -test` package
  graph, embedded files and the paths each package's tests read outside their directory. It prints
  the reason for every package. Any failure selects more, never less.
- `.github/workflows/ci.yml` runs one `check` job (lints, format, vet, build, selection), one test
  job per area with selected packages, and a `result` job that passes only when every selected job
  passed. Pushes to `stage` and `main` test every package.
- Tests that only build and measure large data skip under the race detector through their
  package's `skipUnderRace` helper and run again without it in the same job.

## Acceptance criteria

- `TestChoose`, `TestLoadModule` and `TestRunWritesMatrix` cover a source file, a test file, a
  `testdata` file, an embedded file, a file read by another package's tests, a file in no package,
  documentation, `go.mod`, the workflow, `tools/`, renames and an unknown base.
- `TestRepositoryReads` fails when a test path literal resolves to the module root without a
  reviewed override, and checks that a documentation-only change selects nothing.
- On the pull request, probe commits show that an audit-only, a scan-only and an agent-only change
  each run only their area; a documentation-only change runs no test job; a workflow or `go.mod`
  change runs every area; a failing test in a selected package fails the run; a failing test in an
  unselected package passes the pull request and fails the full run. The pull request records the
  run IDs and job times.
- Every package's test step stays under 4 minutes in CI where the selection and race changes allow
  it; the pull request reports any package that does not.
