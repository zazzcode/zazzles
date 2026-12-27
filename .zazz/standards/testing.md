# Testing

Testing conventions for `zazzles`. Applies to `cmd/`, `scan/`, `audit/`, `agent/`, `internal/`, `tools/`, their
package `testdata/` directories, and CI workflow changes. Sections 4, 5, and 7 are written for Code Scan.

## 1. Principles

- Tests are the acceptance evidence for a deliverable. A deliverable that changes behavior without a
  test change has no evidence.
- Tests must be deterministic. No wall-clock dependence, no map-iteration-order dependence, no
  goroutine-scheduling dependence, no network access.
- Unit tests never call live Jev or LLM services. Semantic adapters use fixed typed responses.
- A test that can only pass on the author's machine is a bug in the test.

## Evidence for readers and shared decisions

Test [reading and deciding](code-structure.md#shared-decisions-and-readers) separately.
For a changed reader, exercise the applicable cases below using different names and
forms. Check what reaches the consumer.

| Input | Evidence to check |
| --- | --- |
| A declaration the reader understands | The normalized value and its source |
| An inspected area without a declaration | Absence limited to the area inspected |
| A declaration the reader cannot interpret | Its location and the reason it could not be read |
| A source the reader could not inspect | The gap stays visible. No claim of absence follows. |

These examples describe declarations. Preserve other observations, including partial
results and why a reader stopped at a bound. Where cases coexist, check that one does
not erase another. Compare **every affected summary** with the saved evidence, allowing
only [approved differences](spec-hygiene.md#justifying-a-language-specific-conditional-in-zazzles)
in presentation.

- **Shared policy.** Compare equivalent inputs from a second applicable language when
  available. Otherwise use independent examples and state the gap. Hold reference data,
  date, policy and any model answer constant. Change one relevant fact as a control.
  Check each affected implementation when behavior changes.
- **Shared discovery.** Add a file relevant only to another language. Verify that the
  results for an unaffected project stay the same with and without that file.
- **Tool precedence.** Run the reader on independent, representative inputs collected
  for another purpose. Record the cases and results. Prefer a comparison against the
  tool itself where feasible. Use authorized local inputs and deterministic fixtures.
  Keep live services out of tests.
- **Proof of coverage.** Name the test and distinguishing assertion for each changed
  rule. For a repair, show the failure on the original and success on the fix. If that
  comparison cannot isolate the rule, coverage is disputed or a new reader could
  return a plausible wrong value, temporarily disable the rule in isolation. Show
  that the assertion fails for the expected reason and passes with the rule restored.
  Keep the suite unchanged during this check. Follow the [repair requirements](#protect-existing-tests-during-a-repair)
  and [Code Scan tracing checks](bug-fixes.md#compare-tracing-defects-across-readers).

### Desired ✅

For a project that sets a release explicitly, vary a lower-priority setting and
assert the project release still wins. Then remove the project setting to show when
the other source matters. Compare the saved result and its summaries. See the
[Dependency Audit review](../learnings/audit-java/shared-decisions.md#what-changed-in-review)
and the [verification discussion](https://github.com/zazzcode/zazzles/issues/816#issuecomment-8127439113).

## Protect existing tests during a repair

The author MUST add a regression case, show it fails for the reported reason on the original
revision and run it unchanged on the fix. Authors MAY refine tests they add before replaying both
revisions. They MUST preserve existing tests, helpers, fixtures, snapshots, expected output and
test selection. This includes CI filters and generated baselines. A failure MUST trigger an
investigation of the implementation and the original behavior.

If an expectation appears wrong, the author MUST open a **separate draft PR** with the exact
cases, current and proposed behavior, reproducer, evidence, risk and replacement coverage. The
first commit MAY contain only a short proposal. The owner MUST explicitly approve the scope
before any edit to an existing test. Only the approved test work belongs in that PR. The repair
MUST link the decision and show the result on the combined revision. Neither draft may be
declared ready with unexplained failures. This rule follows the owner's bug-fix review direction.

### Desired ✅

A new regression fails on the original. An existing golden also fails on the proposed fix.
The author traces the difference to a lost input, fixes the reader and reruns both cases.

## 2. Test kinds

| Kind | Scope | What it proves |
|---|---|---|
| Unit | one function or rule | classification and transformation logic in isolation |
| Table-driven | rules, resolvers, bundlers | many inputs against expected outputs in one readable table |
| Golden file | parsing and resolution | a fixture repository produces the expected normalized graph |
| Graph fixture | path search and pruning | a hand-built graph yields the expected paths |
| End-to-end | the whole pipeline | a fixture repo plus a stubbed semantic adapter produces the expected JSON report |

Not every deliverable needs every kind. Every deliverable needs at least one that would fail if the
behavior regressed.

## 3. Table-driven tests

Prefer one table over many near-identical test functions:

- name each case with a short, specific string
- give each case the smallest input that exercises the difference
- assert on the specific field that matters, not on a whole struct dump, unless the whole struct is
  the contract
- keep the table next to the assertions so a reader can see input and expectation together

## 4. Golden files

Parsing and resolution are golden-file tested because the output is large and structural:

- fixtures live under the owning package's `testdata/` (for example `scan/internal/langjs/testdata/<language>/<case>/`,
  `scan/internal/langpy/testdata/<case>/`; multi-language fixtures in `scan/internal/pipeline/testdata/mixed/`) as real source files
- expected output lives beside them as a descriptive `.json` golden file
- update goldens with an explicit `-update` flag, never by hand-editing
- repairs MUST also obtain [explicit approval of an existing golden change](#protect-existing-tests-during-a-repair) before regeneration
- always review the golden diff in the PR — an unexplained golden change is the whole review
- golden files are ordered deterministically; if they are not, fix the emitter, not the test

## 5. Graph fixtures

Path search and pruning are tested against hand-built graphs rather than parsed source. This keeps the
test about the traversal algorithm:

- construct nodes and edges directly in the test
- assert on the exact ordered node IDs of each returned path
- include a case with a cycle, a case with an unreachable sink, and a case where a middleware node
  gates a sink
- assert that dead-end pruning removes what it should and nothing more

## 6. Concurrency

Parallel stages are tested for equivalence, not just for absence of races:

- run `go test -race ./...` as part of the change
- a test that only builds and measures large data and starts no goroutines may skip under the race
  detector with its package's `skipUnderRace` helper, called first in a top-level test; CI runs it
  again without `-race` (see [CI in the contributor guide](../../docs/contributing.md#verification)).
  The concurrent code it reaches must be raced by another test
- for any stage with a worker pool, assert that parallel output equals sequential output for the same
  input
- never assert on goroutine counts, timing, or completion order

For a Code Scan runner change, tests MUST cover full scans of single-language and mixed repositories
and explicit entries for each affected reader. Assert one inventory walk, the exact runners called
and the names recorded for each entry. Check unsupported files and supported files left unselected
separately. Compare reports across worker counts and verify that the same runner error wins when
several fail (`scan/internal/pipeline/pipeline_test.go`).

A mixed scan alone can hide a swap of Python and PHP names because the recorder sorts them.
The explicit entry cases in [the runner tests](https://github.com/zazzcode/zazzles/pull/651) require `python` for
`main.py` and `php` for `index.php`.

## 7. Semantic adapter stubbing

Current semantic judge adapters (`scan/internal/judge`) MUST be tested against a local `httptest`
server, never a live endpoint. The same requirement applies to a future independent reviewer:

- the stub returns fixed, schema-valid responses
- test the failure paths explicitly: timeout, malformed JSON, non-200 status, and retry exhaustion
- structural-only mode is tested with no endpoint configured at all
- missing/wrong-kind answers, invalid ranges/options, partial failure, cancellation, and exhausted
  budgets remain explicit; they never become safe results
- live semantic evaluation is a separate opt-in experiment on versioned human-labeled cases; its
  credentials and results are not unit-test requirements

## 8. Commands

Use the [contributor guide](../../docs/contributing.md#verification) for the full test, race,
vet and formatting commands. For a documentation-only diff follow the
[Markdown checks](../../docs/markdown-linting.md) and the documentation checks selected by CI.
During iteration, narrow the run to the affected package. Only refresh a golden when authorized
under [existing test protection](#protect-existing-tests-during-a-repair).

```bash
go test ./scan/internal/langjs/...
go test ./scan/internal/pipeline/... -run TestExpressLoginGolden -update
```

## 9. Evidence expected on a PR

- the exact command(s) run and their result
- for golden changes, the golden diff reviewed and explained
- for concurrency changes, the `-race` result
- for Code Scan runner changes, evidence that requests for unaffected languages match byte for byte
  ([runner trial](https://github.com/zazzcode/zazzles/pull/651))
- when saved results change, exercise both readers on old and new bundles. Verify acceptance
  for supported versions and the explicit rescan response for incompatible versions under
  [saved records](scan-design.md#saved-records-are-contracts). Report both outcomes
- for anything touching a semantic adapter, the stubbed-path results including the failure cases
- no skipped tests left behind, and no test disabled to make the change land
