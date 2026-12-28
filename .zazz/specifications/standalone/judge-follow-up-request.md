# One follow-up request with the source that the model asked for

**Status, 2026-12-28: draft, not approved.** Nothing is built and no owner decision below is answered. The text was written on 2026-12-25 and is kept as written. Since then `stage` has changed, so correct these points before any work starts:

- Pull requests 640, 642 and 643, which the text calls not yet merged, were closed and merged under new numbers: 670, 671 and 672. The base is `stage`; the suggested branch `fable-invocation-request` no longer applies.
- The wire version is `evidence-v9` now. Owner decision 1 is then a change from 9 to 10.
- The owner declined the proposed Language Adapter structure ([outcome](../../proposals/language-adapters.md#outcome)). "No new Language Adapter" in question 3 stays true; the term is not used for new work.
- PHP and Java are out of scope here. The contract has to justify that under [one rule for every programming language](../../standards/design-principles.md#2-one-rule-for-every-programming-language), which is newer than this text.


## Capability

A SQL text question that the model answers `cannot_tell` can name one statement of the project that the request did not show. The scanner then sends one new, complete request with that statement added. The second answer goes through the unchanged policy. A record gets one follow-up at most, so a scan sends at most twice its first requests.

This is built in three phases, and each later phase starts only when the one before passes its gate:

| Phase | What | Paid attempts |
| --- | --- | ---: |
| 0 | Offline census: how many SQL text records have a statement to offer | 0 |
| 1 | The request offers the statements and the model may pick one. Nothing is sent a second time | 120 |
| 2 | The follow-up request | at most 120 |

**Why now.** The [third review of the source selection](../scan/invocation-evidence-repair.md) (not yet merged; pull request 643) found that a selection drops code without a word. A request that says which statements it left out, and a model that can ask for one, turns such a loss into a visible, closed step. The owner fixed the design on 2026-12-25: a closed answer, a fetch in Go code, one follow-up, no trigger by a probability.

**What exists already.** The repository has one follow-up for each record since the [evidence resolution contract](../scan/model-assisted-evidence-resolution.md) (decision D-6): the question `resolve.needed`, `followUps` in `scan/internal/judge/followup.go`, the saved `assessment.follow_up` and the manifest rows `judgment.uses[].follow_up`. The SQL text request does not use it. This contract extends that one mechanism to the SQL text request. It builds no second one.

**Base.** The owner assigns the worktree and branch. The two-call cases below need one record and one request for each call, which pull requests 640 and 642 add (not yet merged). Suggested: stack on `fable-invocation-request`.

## Required reading

- [Design principles](../../standards/design-principles.md).
- [Request standard](../../standards/decision-model-requests.md): [what leaves a request](../../standards/decision-model-requests.md#send-nothing-that-argues-against-the-question), [a new sent fact](../../standards/decision-model-requests.md#keep-proven-facts-in-the-record) and [how a change is measured](../../standards/decision-model-requests.md#measure-a-change-to-a-request-or-question).
- [Scan design](../../standards/scan-design.md): [one rule for every language](../../standards/scan-design.md#one-rule-for-every-language) and [confidence informs](../../standards/scan-design.md#recall-first-confidence-informs).
- [The SQL text request](../../architecture/query-judgment.md#sql-statement-text-records-no-driver-contract), [its policy](../../architecture/decisions.md#native-mongodb-calls-and-stored-documents) and [the questions about what the scanner could not resolve](../../architecture/trace-judgment.md#questions-about-what-the-scanner-could-not-resolve).
- [Saved results](../../architecture/saved-results.md): [versions](../../architecture/saved-results.md#versions), [run manifest](../../architecture/saved-results.md#run-manifest) and [what must not break](../../architecture/saved-results.md#what-must-not-break).
- [Tried and dropped](../../learnings/tried-and-dropped.md#asking-in-another-way), the row "Ask a second question about weak answers". It was dropped, and it names when to look again: "The second question gets code that the first one did not have". That is this contract.
- Code: `scan/internal/judge/sql_text_operation.go`, `followup.go`, `schedule.go`, `equivalence.go`, `transport.go`; `scan/internal/analysis/judgment.go`; `agent/internal/codescan/wire_judgment.go`.

## The five questions

1. **Pattern.** A request shows part of the code. The answer depends on a part that was not shown, and the scanner holds that part.
2. **Rule.** The scanner offers each statement that it holds and did not send. The model may pick one when it cannot tell. The scanner sends the same request again with that statement. Three cases: the body of a function that the value passes through; the statement that assigns the receiver of the call; a statement that registers a check which runs before the handler. A fourth case tests the invocation: two calls reach one operation, and only one of them needs more source.
3. **Languages.** The rule is the same in Python, JavaScript and TypeScript. No new Language Adapter: a statement is a named child of the root of the syntax tree, which every grammar gives. PHP keeps its own excerpt rule and gets no offer in this contract.
4. **Simplest version.** Phases 0 and 1 alone: the model can pick, and the pick is saved as the reason for Review. No second request. A person or an agent who reads the record then knows which lines to open. What is lost: the record stays in Review although the scanner holds the code that would decide it.
5. **Failure.** Every failure leaves the first answer in place, and the first answer is always Review (see the invariants). `assessment.follow_up.status` and its `reason` say what happened. The report's limitations count the follow-ups, as today.

## Invariants

1. **A follow-up never replaces a finding or a Protected result.** It is sent only for a record whose first answer ended in Review through `cannot_tell`.
2. **A probability and a confidence decide nothing here.** The trigger is the answer `cannot_tell` together with a picked statement.
3. **The scanner fetches only what it offered.** An offer is a span that the scanner holds, with its source text. No name is resolved after the answer, and no file is searched.
4. **One follow-up for each record.** The second answer is final. A second pick is saved and nothing is fetched for it.
5. **The second request is a first request with more source.** One function builds both. It does not say that it is a second request and does not mention the first answer.
6. **Transport retry is unchanged.** A follow-up is a new request, not a retry. `maxRetries` in `transport.go` stays 3 and no stop condition is added.
7. **No statement in a request that the scanner cannot back.** An offer gives a place and the first line of the statement. It does not say what the statement is or does.

## Design

### What is offered

A **statement** is a named child of the root of a file's syntax tree: a function, a class, an assignment, an import, a call at file level. A statement is **not sent** when it does not lie wholly inside the source blocks that the record's request carries.

The offer of a record is the list of statements that are not sent and that are one of these:

- **A place of the record.** The statement holds a call of the record's call path, or the source or a transfer of one of its dependencies, or the place of one of its gaps.
- **A statement of a file that the request shows part of.**

Every other statement of the project is not offered: the record has no place in its file, so the scanner has no reason to hold it. This is a known limit and is recorded below.

The offer is computed from the blocks, not inside the source selection. So it is the same whichever selection made the blocks: the size rule on `stage`, the rule of pull request 643, or a later one.

| Rule | Value | What happens there |
| --- | --- | --- |
| A statement larger than 16,000 bytes | Not offered | A body is never sent in part |
| More than 12 statements to offer | The first 12 are offered: the places of the record in the order of the call path, then the other statements by file in the order of the request's `source`, then by start byte | `assessment.evidence_omissions` gets one row of kind `needed_source_choices` with the number left out |
| No statement to offer | The request has no third question and is byte for byte the request of today | Nothing is saved |
| The request with the offer is over the request limit | The offer is left out, as resolution questions are today (`budgetedPayload`) | The existing omission row `resolution_questions` |

A function in `scan/internal/parse` returns the offer for one file from its tree, its source, its comments and the blocks that are sent. Each language package calls it while its trees are open and stores the result on the record, in memory only (`json:"-"`, as `CallPath` is). An offered statement is stored as a source block of the kind that the SQL text request already sends, with its text for the model (comment prose blanked), so the fetch needs no file and no parser.

### The question

The SQL text request gains the existing optional question `resolve.needed`, with question version `needed-evidence-v2` for this request. It is added only when the offer is not empty.

- **Instructions:** "If you answered cannot_tell, and exactly one listed statement that source does not show would let you answer, choose it; the scanner may send the request once more with that statement. Otherwise choose none."
- **One sentence is added to the task** when the question is present: "The choices of resolve.needed quote the first line of statements of these files that source does not show."

### The closed answer list

| Value | Meaning | Fetch | What is fetched | When the fetch cannot be used |
| --- | --- | --- | --- | --- |
| `statement:1` … `statement:12` | "`<file>` lines `<from>`–`<to>`, not shown: `<first line>`". The first line is the text for the model, one line, cut at 120 bytes | Yes, when the trigger holds | The whole statement, as a source block of its file, joined with the blocks beside it (`parse.MergeSourceExcerpts`) | The second request is over the request limit: status `not_sent`, reason `evidence_too_large`. The first answer stays |
| `none` | "No listed statement would let you answer, or you did not answer cannot_tell." | No | Nothing | Does not apply |
| No answer to this question | The question is optional, as every resolution question is | No | Nothing | Read as `none` |
| A value that is not in the list | Kept as received in the answers | No | Nothing | Read as `none` |

"Not reached on this path" is not in this list. It says something about the operation, not about missing source, so it would be a choice of `operation`, and it ends the question. It changes a question that every SQL text record gets, and a wrong answer hides a record. It needs its own contract and its own measurement (owner decision 2).

How the owner's three examples map to the one kind of choice:

| Example | The choice |
| --- | --- |
| "The definition of this helper is not shown" | The statement that is the helper's function, when the request shows part of its file |
| "The receiver's type is not shown" | The statement that assigns the receiver, when the request shows part of its file |
| "The caller is not shown" | The statement that holds a call of the call path |

### The trigger

A follow-up is planned for a record when all of these hold:

1. The first assessment is `completed` and its `finding_status` is `needs_evidence`.
2. `operation` or `request_control` is `cannot_tell`.
3. At least one dependency is a request value. A record with stored values only stays in Review whatever the answer is.
4. `resolve.needed` is `statement:N` and N is in the offer.

A pick beside two definite answers is saved with status `not_sent` and the reason "the answers were not cannot_tell". It changes no status, in the first answer or in the second. Phases 1 and 2 report how often it happens.

For a SQL text record `followUps` takes the block from the record's offer. It does not call `snapshot.resolve`, and it does not skip a record because its first answer was replayed from an equal record (see "Equal requests" below).

### The second request

The follow-up is the record with the picked block added to its context as a source excerpt. `sqlTextPayload` builds its request with no other input. So:

- the two questions, the notes and the values are the same;
- the picked statement is in `source` and is no longer in the offer; the other offered statements keep their numbers' order and are numbered again from 1;
- `resolve.needed` is present when statements are left to offer. A pick in the second answer is saved in `assessment.follow_up.asked_again` and nothing is fetched (invariant 4).

**Why it does not quote the first answer.** A second question about a weak answer moved 40 % of the true findings on one model and did no more than a neutral sentence on the other ([result](../../learnings/detection-generalization/false-confirmations.md#result-of-lead-1-the-second-question-2026-12-15)). A sentence "you could not tell before" argues about the question, which the [standard](../../standards/decision-model-requests.md#send-nothing-that-argues-against-the-question) forbids. And a request that stands alone is measured once: phase 1 measures the request with three questions, and the second request has that same form.

**Why it keeps the third question.** Without it the second request would be a third form (two questions and more source) that no phase measures.

### Order, limits and cost

- Follow-ups run in the existing pass `followUps`, after every first request has its result, in priority order, through the same worker pool.
- **Equal requests.** The records of one equivalence group have byte-equal first requests, so they have the same offer and the same pick. The follow-up of the group is sent once. Each member whose follow-up request has the same `EquivalenceSignature` gets that answer replayed, with `deduplicated_from`. A member whose signature differs is sent on its own.
- **`--judge-limit`** caps first requests, as it is documented and as both readers check it. A follow-up does not take a use slot (owner decision 4). With the limit N a run sends at most 2 N requests.
- **Worst case.** With R first requests that reach the model: at most R follow-ups, so 2 R requests. Each request can be sent up to 4 times by the unchanged transport rule.
- **No share and no cap for the run.** `judgment.caps.follow_up_percent` stays 100; both readers refuse another value.
- **A stopped scan.** When the judge has stopped (account failure, unresponsive model, ended context) before a follow-up is sent, it is not sent.

### What happens to a record

`A` is the first assessment. "Policy" is `applySQLTextPolicy`, unchanged.

| # | First answer | Offer and pick | Action | Second answer | `follow_up.status` | Final status |
| ---: | --- | --- | --- | --- | --- | --- |
| 1 | Any | No offer | No third question | None | No `follow_up` | Policy on A |
| 2 | Not completed (failed, not run, limit) | Any | None | None | No `follow_up` | As today |
| 3 | Completed | `none`, no answer, or a value not in the list | None | None | No `follow_up` | Policy on A |
| 4 | Two definite answers | `statement:N` | None | None | `not_sent` | Policy on A |
| 5 | `cannot_tell`, stored values only | `statement:N` | None | None | `not_sent` | Review (A) |
| 6 | `cannot_tell` | `statement:N` | Second request is over the request limit | None | `not_sent`, `evidence_too_large` | Review (A) |
| 7 | `cannot_tell` | `statement:N` | The judge stopped before the send | None | `failed` | Review (A) |
| 8 | `cannot_tell` | `statement:N` | Sent; transport fails after the retries, or the answer cannot be decoded | None | `failed`, with the block and the reason | Review (A) |
| 9 | `cannot_tell` | `statement:N` | Sent | Two definite answers, `none` | `sent` | Policy on the second answer |
| 10 | `cannot_tell` | `statement:N` | Sent | `cannot_tell`, `none` | `sent` | Review (second) |
| 11 | `cannot_tell` | `statement:N` | Sent | `cannot_tell`, `statement:M` | `sent`, `asked_again` M | Review (second). Nothing is fetched |
| 12 | `cannot_tell` | `statement:N` | Sent | Two definite answers, `statement:M` | `sent`, `asked_again` M | Policy on the second answer |
| 13 | `cannot_tell` | `statement:N` | A member of an equivalence group with the same follow-up signature | The leader's | `sent`, `deduplicated_from` | As the leader, rows 9 to 12 |
| 14 | `cannot_tell` | `statement:N` | With owner decision 4 answered "count": no use slot is left | None | `not_sent`, "judge request limit reached" | Review (A) |

Row 14 does not exist when owner decision 4 is answered as recommended.

Rows 9 and 12 can end in Protected or Not applicable by the unchanged policy: `data_only` at 0.95 or above with no limit of the scanner's own reading, or `not_database_operation`. Phase 2 has a gate for exactly this (owner decision 5).

### Saved results

- **`findings.json`.** `assessment.follow_up` keeps its fields. `kind` is `statement`, `symbol` is the number that was picked, `evidence` is the block. Two optional fields are added: `first`, with the answers, the answer details and the request digest of the first assessment, and `asked_again`, with the file and lines of a second pick. After status `sent` the assessment holds the second answer, as today. So `status` says which answer decided: `sent` means the second, every other value the first. A new optional field keeps `schema_version` ([versions](../../architecture/saved-results.md#versions)).
- **Run manifest.** No new key. The follow-up is the row `judgment.uses[].follow_up` and the phase `follow_up` of an attempt; `counts.follow_up_requests` and `follow_up_attempts` count it.
- **One reader rule changes, in both readers together.** Today a reused use may not have a follow-up row, and follow-up rows may not outnumber the first requests (`validateJudgment` in `analysis/judgment.go`, `judgmentRequests` in `agent/internal/codescan/wire_judgment.go`). A member that shares a follow-up (row 13) needs: a reused use may carry a follow-up row with status `completed` and the digest of its leader's follow-up, it expects no attempt of its own, and only rows of uses that are not reused count against the first requests.
- **Traces.** The follow-up trace is saved as `<use id>~follow-up`, as today.
- **Views.** HTML, SARIF and the Agent packet show a follow-up as they do today. No new presentation.

## How it fails, and who sees it

| Failure | Effect | Seen in |
| --- | --- | --- |
| The model picks a statement that does not help | One request spent; the second answer is `cannot_tell` | Rows 10 and 11; the count in the report's limitations |
| The model picks nothing although a statement would help | Today's result | Phase 1 measures how often |
| The offer moves the two main answers | True findings lost or false ones gained | The paired comparison of phase 1; its gate stops the work |
| The statement that decides is in a file the record has no place in | No offer; today's result | Known limit below |
| More than 12 statements | The rest is not offered | `evidence_omissions`; the census counts how often |
| The second answer calls weak code safe | A wrong Protected or Not applicable | The gate of phase 2 allows none; owner decision 5 |
| A first line carries text that addresses the model | It is source text, masked as other evidence; the choice stays closed, and the most it can cause is one follow-up | The saved request |

## Tried elsewhere, and what this takes from it

- The follow-up of the evidence resolution contract finds the definition after the answer, by the name in a gap's text, with a pattern for each language, and sends it when exactly one line in the project matches. VulnPy sent 61 follow-ups beside 260 requests, and the results page records no record that left Review through one ([results](../../evaluation/model-resolution-results.md#requests)). This contract offers only spans that the scanner holds, so no pattern and no search are needed. Moving the older question to spans is out of scope.
- Neither of last night's two cases would have triggered a follow-up. The wrong answer at 0.70 was a definite answer to a request that named the wrong value; the request was repaired. The call that cannot run needs the choice of owner decision 2. The case for this contract is code that a selection leaves out.

## Scope

| Path | New or modified | Phase | Reason |
| --- | --- | ---: | --- |
| `scan/internal/parse/` (one file and its test) | New | 0 | The offer of a file from its tree and the sent blocks |
| `scan/internal/analysis/analysis.go` | Modified | 0, 2 | The offer on the record, in memory; `first` and `asked_again` on `FollowUp` |
| `scan/internal/langpy/`, `scan/internal/langjs/` (SQL text recorder only) | Modified | 0 | Call the shared function and store the offer |
| `scan/internal/judge/sql_text_operation.go`, `followup.go` | Modified | 1, 2 | The question; the trigger and the second request |
| `scan/internal/judge/schedule.go`, `accounting.go` | Modified | 2 | Shared follow-ups in a group |
| `scan/internal/analysis/judgment.go`, `judgment_attempts.go`, `agent/internal/codescan/wire_judgment.go` | Modified | 2 | The one reader rule |
| `.zazz/architecture/query-judgment.md`, `trace-judgment.md`, `saved-results.md`, `docs/scan/findings-schema.md` | Modified | 1, 2 | Describe the question, the follow-up and the two fields |
| `.zazz/evaluation/judge-follow-up-request.md` | New | 0 to 2 | Census, plans with expected answers, results |

The diff stays inside these paths, their tests and fixtures.

**Out of scope.** PHP and Java. Families other than SQL text. The MongoDB request. The choice "not reached on this path". Marks in source for a body that was left out, and any change to which source is selected. The older `resolve.needed` of the bundle requests. A second follow-up. A share or a cap for the run. A trigger by probability or confidence. New presentation in HTML, SARIF or the Agent packet. Statements of files that the record has no place in.

**Relation to pull request 643.** Its third review proposed to keep the first line of a left-out function with a mark "body left out". Such a line and a choice of this contract name the same statement. The two do not depend on each other: this contract reads the blocks that any selection made, and a mark is text in `source` that a later contract of the selection owns. When both exist, the choice names the lines where the mark stands.

## Phases, acceptance and gates

### Phase 0 · Census (offline)

Build the offer and count it. Nothing in a request changes.

- **AC0.1** The offer of a file is every statement that is not wholly inside the sent blocks, and nothing else. Verified by a table test in `scan/internal/parse` over Python, JavaScript and TypeScript: a function outside an excerpt window; a function that the window cuts; a class; a statement between two blocks; a file sent whole (empty offer); a statement over 16,000 bytes (not offered); a comment between statements (not a statement).
- **AC0.2** For every file of the test programs, each statement is wholly inside the blocks or in the offer before the limits apply, never both and never neither. One property test over the existing invocation programs.
- **AC0.3** Order and limit: 15 statements give 12 choices in the stated order and one omission row with 3.
- **AC0.4** No request changes: `go test ./scan/...` passes with no golden refreshed.
- **AC0.5** The census is written to the evaluation page: for the SQL text records of the repository fixtures and of each pinned sample application (offline scans), the number of records, of records with an offer, of records at the limit of 12, and the offered statements by kind (place of the record, other).

**Gate 0.** At least 10 % of the SQL text records of the pinned samples have an offer, and at most 20 % of those are at the limit. Below the first number the follow-up can change too few records to measure on a sample. Above the second the order of the list decides too much, and the list needs another rule before anything is paid for. Both numbers are proposals (owner decision 6).

### Phase 1 · The question, no second request (paid)

- **AC1.1** A record with an offer gets `resolve.needed` with the choices of the table above; a record without one sends the bytes of today. Verified in `scan/internal/judge` on decoded requests.
- **AC1.2** The answer is saved in the answers; `assessment.follow_up` is `not_sent` with the reason "follow-ups are not built" for a pick that meets the trigger. No second request is sent: the attempts ledger of a stub run holds no phase `follow_up`.
- **AC1.3** A request over the limit drops the offer first and records it.
- **AC1.4** The wire version and `sql-text-operation` question version are bumped (owner decision 1) and the pinned fixtures are refreshed in the same pull request.

**Paid measurement.** `gemini-decision-1`, SQL text only, one request at a time, each request once. The programs, the reviewed expected answers and the pass rule are written to the evaluation page before the first send.

| Set | Programs | Questions | Builds | Attempts |
| --- | --- | ---: | --- | ---: |
| Need: the statement that decides is not sent and is offered beside at least two that do not matter. Shapes: a helper's body; the receiver's assignment; a registered check before the handler; a caller two calls deep; two calls to one operation, of which one passes through a helper that is not sent. Each shape weak and safe, in three languages | 30 | 36 | Before, with the question | 72 |
| Complete: the eight pairs for each language of the [invocation comparison](../../evaluation/invocation-evidence-repair.md) (not yet merged; pull request 643), in files that leave unused functions out, so that an offer exists and nothing in it matters | 12 | 24 | Before, with the question | 48 |

"Before" is the commit of phase 0, whose requests are those of today. "With the question" is the commit of phase 1.

Expected: Need, `cannot_tell` and the statement that decides, for 30 questions; for the 6 calls of the two-call shape that need nothing, the definite answer of that call and `none`. Complete: the answers of the build before, and `none`.

**Gate 1**, fixed now:

- Need: at least 26 of the 36 questions (70 %) give the expected answers and the expected choice; at most 4 pick a statement that does not decide.
- Complete: at most 1 of 24 main answers differs from the build before, and none of them changes a status to Protected or Not applicable; at most 2 pick a statement.
- Need, build before: reported, no rule. It shows what a model does today when the deciding code is missing.

The first number is lower than the 80 % of earlier pass rules because a missed pick costs nothing: the record keeps today's result. The numbers on the complete set are strict because a moved main answer costs findings. With 36 questions the first number has a margin of about 15 points; a result near it is reported as undecided, not as passed.

### Phase 2 · The follow-up (paid)

Offline, with a stub judge, one table test in `scan/internal/judge` with a row for each row of the state table (1 to 13, and 14 when it exists), and these cases by name:

- **AC2.1 Three shapes.** A helper's body, a receiver's assignment and a registered check: the second request holds the picked statement in `source`, joined with the block beside it, and no line twice.
- **AC2.2 Two calls, one operation.** The handler calls the helper twice. Only the second question is answered `cannot_tell` with a pick. One follow-up is sent, for the second record; the first keeps its answer.
- **AC2.3 Same form.** The second request of a record equals, byte for byte, the first request of a copy of that record whose blocks already hold the statement.
- **AC2.4 One follow-up.** A second pick is saved in `asked_again`; the ledger holds one `follow_up` request for the record.
- **AC2.5 Equal requests.** Two entries with byte-equal first requests: one follow-up is sent, both records end with the same answers, and the manifest validates in the scanner's reader and in the Agent's reader.
- **AC2.6 Failures.** Transport failure after three retries, an answer that cannot be decoded, a stopped judge and a second request over the limit each leave the first assessment and save the status of the table.
- **AC2.7 Saved.** `follow_up.first` holds the first answers; a saved report with a follow-up is read by both readers; a report without one is byte for byte as before.
- **AC2.8 Languages.** AC2.1 and AC2.2 run in Python, JavaScript and TypeScript from one table.

Not tested apart: the transport retry itself (its own tests hold it) and the order of workers (finalization is already independent of it).

**Paid measurement.** The same two sets. First requests: 60. Follow-ups: at most 60, expected about 30. One request at a time. Expected second answers are fixed before the first send: `statement_text` for each weak program of the need set, `data_only` for each safe one.

**Gate 2**, fixed now:

- No weak program ends Protected or Not applicable.
- Of the follow-ups sent on the need set, at least 80 % give the expected answer.
- The complete set ends with the statuses of phase 1.
- Reported without a rule: follow-ups sent, second answers `cannot_tell`, second picks.

After gate 2 the owner may ask for the standing live check of one sample, to count follow-ups on real code.

## Verification

```sh
go test -count=1 ./scan/internal/parse ./scan/internal/judge ./scan/internal/analysis ./agent/internal/codescan
go test -count=1 ./scan/... ./agent/...
go vet ./scan/... ./agent/...
go test -count=1 ./tools/docguard && go run ./tools/mdlint -base stage
```

## Halt conditions

- A gate is not met: stop, write the result to the evaluation page, and ask the owner.
- The reader rule needs a new key in `scan-run.json`: stop. The manifest is closed.
- A paid send without the owner's word for that phase and its number of attempts.
- A third review of one phase finds one more form of the same problem: change the approach, by the [stop rule](../../standards/design-principles.md#4-nothing-fragile).

## Owner decisions

Each is a closed question. Nothing is built before decisions 1 to 5 are answered.

| # | Question | Recommendation |
| ---: | --- | --- |
| 1 | The request content changes. Bump the wire version `evidence-v8` to `evidence-v9` and the SQL text question version, and refresh the pinned fixtures and the Agent module, in phase 1? Yes or no | Yes. The standard requires it, and without it old answers replay onto a new request |
| 2 | Add the answer "not reached on this path" in this contract, or in a contract of its own? | Its own. It is a final answer and triggers no fetch. It changes `operation` for every SQL text record, and a wrong answer hides a record, so its policy and its measurement are separate from this one |
| 3 | Paid attempts: 120 for phase 1 and at most 120 for phase 2, on `gemini-decision-1`, each phase released by the owner after the gate before it? Yes or other numbers | Yes. Last night's allowance is not assumed to carry over |
| 4 | Does a follow-up take a slot of `--judge-limit`? "No": the limit caps first requests as today, and a run sends at most twice the limit. "Count": a follow-up needs a free slot, which changes the scheduler, the documented meaning of the flag and the validation of the manifest in both readers, also for the older follow-up | No. The ceiling is known before the run, and the flag is for tests only |
| 5 | May a second answer give Protected or Not applicable by the unchanged policy? "Yes, with gate 2", or "No: a second answer can only confirm or stay in Review" | Yes, with gate 2. It adds no rule to the policy, and the gate allows no wrong one. "No" is the safer choice if the owner wants no measurement to carry this |
| 6 | Gates: 10 % of records with an offer and 20 % at the limit (phase 0); 70 % right picks and at most 1 of 24 moved answers (phase 1); 80 % right second answers and no wrong Protected (phase 2). Accept, or other numbers? | Accept. They are fixed before any send and can be changed only before a phase starts |
| 7 | Records with equal first requests: share one follow-up, which needs the one reader rule, or give the follow-up to the first record only, as the older follow-up does? | Share. Equal code then ends with equal results |

## Known limits

- A statement in a file that the record has no place in is never offered: a function of a module that the flow did not enter, a receiver that another package builds.
- A statement inside a function or a class is offered only as part of its whole top-level statement, and not at all when that is over 16,000 bytes.
- The first line can say little about a statement: `def create_app():` does not show the hook that it registers. Phase 1 measures whether the model picks well with that little.
- One model, small programs, one run for each request. The result says nothing about real applications until the live check.
- Whether a resumed scan keeps the in-memory offer was not checked for this contract.

## Change log

| Date | Source | Decision |
| --- | --- | --- |
| 2026-12-25 | Owner | A closed answer, a fetch in Go code, one new complete request, one follow-up at most, no trigger by a probability |
| 2026-12-25 | Author, from the code | The existing follow-up is extended and no second mechanism is built. The answer picks a statement that the scanner offers; the trigger is `cannot_tell`; the second request has the form of a first one; `--judge-limit` stays a cap on first requests |
