# CI selective tests

Make pull-request CI test only the packages a change can affect, and finish well inside Go's
10-minute package limit without raising any time limit, deleting a test or weakening an assertion.
The [contributor guide](../../docs/contributing.md#verification) describes the resulting CI.

## Scope

- `tools/testselect` identifies documentation-only diffs before loading the Go package graph.
  Eligible files are ordinary Markdown in repository prose locations or a top-level module README.
  Data that no Go test reads is eligible too: sample pages, the saved results of other scanners
  under `docs/samples`, the files directly in `.zazz/evaluation` and other JSON in `.zazz`.
  The comparison includes deletions and both paths of a rename. Runtime assets, test fixtures,
  Code Scan's saved reports, the Dependency Audit samples, the folders below `.zazz/evaluation`,
  schema mirrors, workflow and tooling paths, and changes to file modes fall outside the
  documentation lane.
- For an eligible documentation-only diff, `tools/testselect` parses the repository's `*_test.go`
  files directly (reusing `scanTests`, `traceReads` and `readOverrides`, without running `go list`)
  to find every non-`tools/docguard`, non-`tools/testselect` package whose tests read a changed
  file. When every such read is listed in `reviewedNarrowing` and traces to particular tests, the
  diff stays in the fast documentation-only lane and the `check` job runs only those reading tests
  alongside `tools/docguard`. When any reading package is not on `reviewedNarrowing` for that read,
  or any matching read is untraced (such as in `init` or `TestMain`), `tools/testselect` exits the
  documentation-only lane and falls back to the normal Go lane so no reading test is skipped.
- A change to the files directly in `.zazz/evaluation` runs the Python tests of the scripts there,
  in the `check` job and in either lane.
- For other pull requests, `tools/testselect` uses changed files, the `go list -test` graph,
  embeds and the paths tests read outside their directory. It prints the reason for every package.
  Pushes to `stage` and `main` use the pushed range to identify documentation-only changes.
  Other pushes run the full Go suite. Missing or unverifiable comparisons select full coverage.
- A selected package runs whole unless `reviewedNarrowing` in `tools/testselect/select.go` lists
  it. A listed package runs only the tests that reach the literals naming the changed paths,
  under the race detector like the rest of its area, when all of these hold:
  - every reason it was selected is a non-Go file its tests read, not a changed Go file, a
    linked package, an embed or a file in its directory;
  - every such read lies under a path of the package's entry;
  - every such read is traced to particular tests. A literal in `init`, a blank variable or code
    `TestMain` reaches, or one no test reaches, is not;
  - the traced tests are not all of the package's tests.
- The trace follows a literal through helpers, variables, constants, methods and assignments to
  package variables. A method also belongs to every test that mentions its receiver type, because
  an interface called by another package or reflection can run it without naming it. Names are
  matched as identifiers, which can only add tests.
- The trace shows which tests name a path. It does not show every test a file can affect. It
  misses these:
  - a path taken from a file's content. `TestAutomationGuideLinksResolve` in `tools/docguard`
    opens every page the automation pages link to, and no literal names those pages;
  - a read the scan never sees: by a helper in another package, by a non-test file, or with a
    path built from `runtime.Caller` or `os.Getwd`;
  - a path passed to a function that stores it for another test, where the trace follows the
    path only to the caller;
  - a test that depends on what another test stored or changed.
- The reviewed list is therefore what makes narrowing safe, both on mixed Go-lane pull requests
  and in the documentation-only lane. An entry names a package and the read paths it holds for,
  and says why the tests holding the literals are every test those files can affect. It is added
  only after reading the package's tests. `tools/docguard` runs in under a second and stays whole
  (and always runs via `doc_guard` in the documentation-only lane).
- The full suite on every push to `stage` is the backstop for a test a narrowed pull request
  should have run.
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
- `TestScanTestsTracesReadsToTests`, `TestChooseNarrowsToReadingTests`,
  `TestMatrixRunsOnlyReadingTests` and `TestTestJobRunsReadingTestsUnderRace` cover tracing
  through helpers, variables, methods and assignments; untraced reads; mixed reasons; and the
  race-skipped tests among the narrowed ones.
- `TestScanTestsTracesMethodsThroughReceiverTypes` covers a method reached through
  `fmt.Stringer`, a suite run by reflection, pointer and generic receivers and an embedded type.
- `TestChooseNarrowsOnlyReviewedReads` confirms that a package with no entry, or with a read
  outside its entry's paths, runs whole.
- `TestRepositoryReads` confirms that a root README change beside code runs only the `audit/cli`
  tests that read it, that a linked guide changed beside code runs all of `tools/docguard`, that
  a change under `audit/testdata` runs all of `audit/cli`, and that every entry names a package
  and paths its tests read.
- `TestRunDocumentationOnly`, `TestRunPushCoverage` and
  `TestRunDocumentationExcludesRuntimeAndConfiguration` verify early exit without a Go graph,
  Markdown additions, deletions and renames, mixed PRs, full push fallback and sensitive paths.
- `TestRunDataOnly`, `TestCheckJobRunsEvaluationTests`, `TestRunDocumentationLaneDiscoversReaders`
  and `TestDocLaneCoversRepositoryReads` cover the data in the lane, the Python tests, AST
  discovery of reading tests in the fast lane, and Go-lane fallback for unreviewed or untraced
  readers. `TestUnreadDataIsNotRead` fails when a Go test names a file that the lane treats as
  unread, or a folder above one, unless its package is on the reviewed list `sampleFolderReaders`.
  It cannot see a listed package open another file of its folder, or a path that no literal names.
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

2026-12-20. A package selected only by non-Go files its tests read runs only the tests that
read them. A pull request that changed the root README with code ran the whole `audit/cli`
package for about 10 minutes for one test.

2026-12-20, review pass 1. Narrowing is limited to the reviewed list, because the trace cannot
see a path taken from file content: a linked guide changed beside code no longer ran the
`tools/docguard` link test. A method is traced through its receiver type. The limits of the
trace are stated above.

2026-12-22. Data that no Go test reads takes the documentation-only lane (owner's request). A pull
request of scanner results, sample pages and scoring scripts ran the Go suite for 12 minutes. The
Python tests of the scoring scripts now run in CI.

2026-12-31. Replaced the hardcoded `docLaneTests` table with AST discovery over `*_test.go` files
reusing `scanTests`, `traceReads` and `readOverrides` (issue #504). Reviewed doc-reading packages
with traced reads run their reading tests in the fast `check` job; unreviewed packages or untraced
reads exit the documentation-only lane and fall back to the Go lane so no reading test is skipped.
