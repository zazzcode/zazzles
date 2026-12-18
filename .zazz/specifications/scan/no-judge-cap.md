# No hard caps on the decision-model judge

## Capability and authorization

Owner direction, 2026-12-15: "I really want to remove any hard caps on the decision model judge. We
only need to worry about this when contributing to Zazzles and testing scan functionality. End users
should never set caps, or their agent set a cap."

Later the same day: "can we keep as parameter to pass to the scan for testing and debugging but not
an env var setting", and "make sure not in any md doc and agent or user docs, skills, etc."

A cap leaves findings unjudged, and a team or its agent can take the report for a complete one.
`JUDGE_LIMIT` in an environment file capped every scan silently. Branch `scan-no-judge-cap`, stacked
on `scan-shared-code`.

## Required reading

[Agent rules](../../../AGENTS.md#authorization-and-delivery), [scan design](../../standards/scan-design.md),
[testing](../../standards/testing.md), [documentation hygiene](../../standards/docs-hygiene.md) and the
[decision-model limits contract](decision-model-limits.md) this one narrows.

## Behavior

1. **Environment variable.** The scanner no longer reads `JUDGE_LIMIT`. When it is set and a judge is
   configured, the scan prints one warning line saying it is ignored. The line never prints the value.
2. **Test and debugging parameter.** `--judge-limit N` works as before when typed on the command line.
   It is left out of the ordinary `--help` list. [Contributing](../../../docs/contributing.md) is the
   only guide that documents it. When it is used with a judge:
   - the console prints at the start and at the end that this is a limited test run, and at the end
     how many records were not judged because of it;
   - the saved report gains one `limitations` entry that begins `Limited test run:` and says the same;
   - the HTML report shows that entry as a notice at the top of the page;
   - SARIF carries the entry as a warning notification and sets `executionSuccessful` to false.
   A limited run is never shown as complete. A limit that left nothing unjudged was never reached:
   the run is complete, the console and saved report say only "Test run with --judge-limit N; the
   limit was not reached.", and HTML and SARIF show no limited-run notice. Existing saved fields carry the facts: `limitations`,
   `judgment.caps.use_limit` and the `request_cap` gate of each skipped use. No new field, enum value
   or protocol ID is added.
3. **Installed guidance.** The remediation guides installed in target applications say: never limit
   how many findings are judged; to scan less, scan one route, GraphQL resolver or entry. A test holds
   the sentence in both installed copies.
4. **Other limits.** Listed with a recommendation in the [table below](#other-limits-on-judging); none
   change here.
5. **Saved records.** `caps.use_limit` stays readable for older reports, and both readers keep
   accepting them. New ordinary runs record no limit (`use_limit` 2147483647), as an uncapped run did
   before. Request bytes and IDs do not change. The run schema describes the field as a test-run
   record.
6. **Documents.** Nothing a person or agent reads to work today mentions `--judge-limit`,
   `JUDGE_LIMIT` or tells anyone to limit judged requests, except contributing, the scanner's own texts
   for the parameter and the ignored variable, and the installed rule. A test walks those documents.
   Dated records keep the commands their runs used; where one could be copied as an instruction it
   gains the line "Scans judge every finding that needs it. Since 2026-12-15 a limit exists only as a
   test and debugging parameter."

## Other limits on judging

| Limit | Protects | Reason in existing fixtures and sample reports | Without it | Recommendation |
|---|---|---|---|---|
| Follow-up share, 25% of assessment requests | A runaway chain of evidence follow-ups | Recorded in 2 sample reports, both with 0 over the share; reached only in 2 unit tests | Every named follow-up the snapshot resolves is sent; at most one per record, so at most doubling the requests | Removed on 2026-12-15 (see change log); one follow-up per record stays |
| Path groups, 5 per record (`maxPathGroups`) | Request count of an over-limit XSS record | No committed fixture reaches it: the path-group fixtures have 2 groups | Every group is judged, one request each | Removed on 2026-12-15 (see change log) |
| Discovery limit, default 3 with `--discover-routes` | Spending on opt-in route proposals that never become findings | Never reached in a sample report; 2 remediation fixtures record discovery disabled | Every provisional binding asks once | Keep; it bounds an opt-in proposal step, not judging of findings |
| Request size, 64 KiB | The provider's input limit and cost per request | 0 sample reports; size cases only in unit tests | Oversized requests fail at the provider instead of being split or recorded | Not a cap of this kind; keep |
| TPM preflight | A single request larger than the configured token window | 1 judge fixture (`tpm_preflight`) | The request waits forever for a window it cannot fit | Not a cap of this kind; keep |
| Outage breaker, 5 consecutive failures after retries | Spending on a provider that does not answer | 0 sample reports; unit tests only | The scan keeps sending into an outage | Not a cap of this kind; keep |
| Account stop (HTTP 401/402/403) | A rejected key or exhausted account | 2 judge fixtures | Every remaining request fails the same way | Not a cap of this kind; keep |

## Acceptance

| Criterion | Test |
|---|---|
| `JUDGE_LIMIT` is not read; one warning without the value | `TestJudgeLimitConfiguration`, `TestJudgeLimitEnvironmentIgnored` |
| `--judge-limit` works and is absent from `--help` | `TestJudgeLimitConfiguration`, `TestJudgeLimitHiddenFromHelp` |
| Console, JSON, HTML and SARIF say limited test run with the unjudged count | `TestLimitedTestRunIsUnmistakable` |
| Older reports with request-limit records show the notice | `TestLimitedRunNoticeForOlderReport` |
| A limit equal to the requests needed is not reached and the run is complete; one less is a limited run | `TestJudgeLimitBoundary` |
| Ordinary runs record no limit; the scanner validates a limited run | `TestLimitedTestRunIsUnmistakable` |
| The Agent reader accepts real output of a limited run | `TestLimitedScanRunInspects` (`agent/cli`) |
| Installed rule in both copies | `TestInstallJudgingScopeGuidance` (`agent/install`) |
| No living document passes or recommends a limit | `TestLivingDocumentsHaveNoJudgeLimit` (`tools/docguard`) |

## Change log

- 2026-12-15: Created from the owner's direction.
- 2026-12-15: The document guard lives in its own test package, `tools/docguard`, so that only it,
  not the scanner's CLI tests, is selected when a living guide changes. `TestRepositoryReads` now
  names two dated records as its examples of prose no test reads, because the living guides it used
  are read by the guard. CI's documentation-only lane runs no Go tests, so the guard runs when a
  change also touches Go code and in full runs.
- 2026-12-15: The Agent packet already reports a capped use as unjudged (`request_cap`) and a
  comparison as `judgment_incomplete`; it states no run-level completeness, so its text is unchanged.
- 2026-12-15: The follow-up share is removed (lead, accepting the recommendation above). Every record
  whose named item the snapshot resolves gets its one follow-up; new runs record
  `judgment.caps.follow_up_percent` 100, which both readers already accept, and no longer write
  `follow_up_cap_reached`. Older reports that recorded 25 stay readable; the schema and findings
  guide describe 25 as historical. Nothing else relied on the share for order: follow-ups are planned in
  priority order whatever their number. (Corrected 2026-12-15: comparisons do add
  `judgment_caps_changed` when the caps differ; see the path-group entry below.)
  `TestFollowUpEveryRecord` replaces `TestFollowUpCap`; the shared-helper capture test checks the
  pinned historical 25 against the regenerated 100.
- 2026-12-15: A limit that was never reached no longer reads as incomplete (lead). With nothing left
  unjudged the saved limitation is "Test run with --judge-limit N; the limit was not reached.", the
  console says the same, and HTML and SARIF show a complete run. `TestJudgeLimitBoundary` covers N
  equal to the primary requests an ordinary run sends and one less.
- 2026-12-15: The documentation-only lane runs the guard (lead). `tools/testselect` writes
  `doc_guard=true` for a verified documentation-only diff, and the check job runs
  `go test -count=1 ./tools/docguard` on it; on the Go lane the guard is selected through the guides
  it reads. The patterns stay in `tools/docguard` alone. `TestRunDocumentationOnly` and
  `TestDocumentationLaneRunsGuard` hold the selection and the workflow step.
- 2026-12-15: Path groups are no longer capped at five per record (lead). Every group of an
  over-limit record is judged, one request per group, and a Confirmed group in any position makes the
  record Confirmed; the code never stopped after a Confirmed group, so none is skipped now either.
  The aggregate request digest covers every group. Both readers accept any group count and keep
  older reports readable: there the first five groups are digested and later groups are `not_run`
  with a null digest and `path_group_cap`. The run schema no longer caps a split `request_index`
  at 4. `TestPathGroupsBeyondFive` judges seven groups with only the last Confirmed;
  `TestPathGroupLedgerAnyCount` and `TestJudgmentGroupsAnyCount` hold both forms in both readers.
- 2026-12-15: A follow-up share that differs between an older baseline (25) and a current run (100)
  is recorded as `judgment_workload:follow_up_percent` (`judgment_workload_changed`, not blocking)
  and holds nothing, unless either side has a follow-up the share cut (`follow_up_cap_reached`);
  then it stays the blocking `judgment_caps_changed`. Other cap differences still block as before.
  `TestComparisonFollowUpShare`.
- 2026-12-15: `--judge-limit` with zero, a negative number or a non-number prints
  "--judge-limit requires a positive integer"; without `--judge` it prints that it has no effect
  (`TestJudgeLimitUsage`). The guard's patterns also catch `-judge-limit`, `judge_limit` and cap,
  limit or budget wording for model or judge requests or calls, judged findings and assessments
  (`TestJudgeLimitPatterns`). The Agent's `request_cap` to-verify text and its findings-guide row
  now match the installed rule. Older reports' HTML notice is headed "Limited run".
- 2026-12-15: Other numbers that leave a question unasked, listed for the lead and unchanged:
  `maxFlowGapQuestions` 4 (a record with more resolvable flow gaps gets no resolution questions),
  `maxCiteChoices` 6 (chains offered in one citation question), `maxNeededChoices` 4 (items the
  model may name for a follow-up), `analysispacks.MaxComponents` 32 and `MaxMaterialBytes` 16 KiB
  (a record over them gets no model request), the discovery limit (default 3), and analysis bounds
  that are not judging: helper levels 3 and 24 expansions, 128 derived registrations per site, 16
  targets and 64 contexts per entry, 10,000 derived records per scan.
- 2026-12-15: A path-group record's Confirmed reason counts every completed group, not only those
  before the Confirmed one (`TestPathGroupReasonCountsEveryGroup`). The document guard's patterns
  now also catch budgets, maxima and counts for judged findings, decision-model and LLM requests and calls.
  A match is excused only when the phrase is directly followed by a rate, concurrency or size word ("limits
  judge requests per minute"); the parameter and the variable are never excused. AGENTS.md now states the
  scope rule positively, so it does not read as an instruction to limit.
- 2026-12-15: This change was merged into `scan-shared-code` after that branch had gone to `stage`, so
  it reaches `stage` in a pull request of its own from `scan-app-iteration` (owner). That pull request
  also removes the judge limit and the family selection block from `.env.sample` (owner).
- 2026-12-15: No size exception (lead, after two reviews of zazzcode/zazzles#228). The notices on thirteen dated
  records (behavior 6) move to a documentation pull request of their own, because no gate forces them to land
  with this change. Until it lands, those older records show their original commands without the notice.
- 2026-12-15: The thirteen dated records have the notice (behavior 6). Two wordings from the last review of zazzcode/zazzles#228 stay as
  known limits of the text guard, because no document has them: "Cap judged findings at once to 20" passes, and "The provider
  enforces a rate limit on model requests" is a false alarm.
- 2026-12-18: A scan that stops (an account failure, an unresponsive model or an ended context) no
  longer gives the request-limit reason to records it did not send (zazzcode/zazzles#355). The
  scheduler decides per group, at the moment its next member would be sent: a stopped scan first,
  then no free use slot. Records that an account failure or an unresponsive model kept from being
  sent say `not sent: the scan stopped after <cause>` (before:
  `judge limit: stopped after <cause>`); records of an ended context keep
  `judge limit: pacing canceled: <error>`, and a record refused before HTTP (request size or TPM)
  keeps its own refusal whatever its rank. The notice for a report whose records carry the
  request-limit reason without a `Limited test run:` limitation is removed with its "Limited run"
  title, by this search: `git grep -n JudgeRequestLimitReason -- scan agent ':!*_test.go'` finds two
  writers, both in `scan/internal/judge/schedule.go` and both needing a binding limit; without
  `--judge-limit` the limit is `math.MaxInt32`, and with it the CLI always saves the limitation when
  a record was left unjudged; `runAnalysis`, the one path that passed a limit without that marker,
  had no caller and is removed. Older saved reports are not read for compatibility.
