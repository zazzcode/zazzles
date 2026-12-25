# Which call reached each SQL question?

**The baseline loses a different fact in each reader.** Python drops the second call to the same operation in one handler. JavaScript and TypeScript keep both calls but send the second input twice. All three include unrelated definitions from the operation file and omit source that ties the handler to its imported helper.

This is an offline [measurement](../specifications/scan/invocation-evidence.md) on the production tree of [#635](https://github.com/zazzcode/zazzles/pull/635) at `51acd20f9`. The [earlier Python experiment](https://github.com/zazzcode/zazzles/pull/636) is separate. No application or decision model ran.

## How to reproduce it

From the root of this revision, run the [contract checks](../specifications/scan/invocation-evidence.md#test-strategy-and-execution). Add `-v` to read the captured requests. The ordinary tests hold source expectations and observed discrepancies separately. The strict diagnostic deliberately fails on this baseline. A repaired observation must also fail the ordinary test until the stale discrepancy is removed.

[Source cases and mutations](../../scan/internal/judge/invocation_evidence_test.go) locate each call and operation in the final files. [Request tests](../../scan/internal/judge/invocation_requests_test.go) compare the assembled uses, previews, traces, attempts and bodies with one worker, all families and a recording transport returning HTTP 400. Each run starts fresh. Counts below are for one run. A question means one scheduled SQL assessment with both closed decisions, `operation` and `request_control`. Bytes count UTF-8 excerpt text and the entire encoded request separately.

| Language | Reachable | Explicitly absent | Sent | Matched distinct pairs | Missing | Ambiguous | Wrong input | Duplicate | Extra on absent pair | Excerpt bytes | Request bytes |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Python | 15 | 1 | 12 | 9 | 6 | 3 | 0 | 0 | 0 | 3,371 | 52,829 |
| JavaScript | 15 | 1 | 16 | 12 | 3 | 0 | 3 | 3 | 1 | 5,085 | 74,967 |
| TypeScript | 15 | 1 | 16 | 12 | 3 | 0 | 3 | 3 | 1 | 5,123 | 74,973 |

Match the target before scoring context. Count a pair once, even if identical questions repeat within its program. Count a wrong input when the recorded helper call and the decoded question disagree. Those counts overlap. Python's three ambiguous questions account for neither call in each of three two-call programs. The other three assessments never reached scheduling. The three separate Python validation records were skipped for missing validation evidence. No validation question was sent.

All 44 bodies omit the helper import in the caller file. The 12 Python bodies omit the route decorator. The 32 JS and TS bodies start at the callback body, losing its registration and parameters. Each retains the operation, helper and database setup. Both B2 operations occur in the same source block, even when one is unreachable. A missing question and a missing source block are different failures.

## What a reader sees

The operation question asks “What does the call do with SQL text? Decide from the call and source.” The other question asks whether an input can change the statement beyond the choices in the code. These are the [actual questions](../../scan/internal/analysispacks/sql_text.go). Below are the distinguishing parts of the recorded source and the target in each request.

- [Python A1b](../../scan/cli/testdata/language-modules/A-py.txt) has `read(request.args.get('name'))` at app.py line 7 and `read(int(request.args.get('shelf')))` at line 8. The one question targets `db.execute("SELECT * FROM items WHERE name = '" + str(value) + "'")` at store.py line 5. It gives `request.args` and both calls under `def one():`. There is no way to choose between them.
- [JavaScript A1b](../../scan/cli/testdata/language-modules/A-js.txt) shows `read(req.query.name)` and `read(Number(req.query.shelf))` at app.js lines 6–7. Both questions identify `req.query.shelf`. Both target `db.query("SELECT * FROM items WHERE name = '" + value + "'")` at store.js line 4.
- [TypeScript A1b](../../scan/cli/testdata/language-modules/A-ts.txt) shows `read(req.query.name as string)` and `read(Number(req.query.shelf as string))` at app.ts lines 6–7. Both target the same expression at store.ts line 4 and identify only `req.query.shelf`. The cast on the first value does not call `Number`.

| Program per language | Python | JavaScript | TypeScript |
| --- | --- | --- | --- |
| A1a, separate handlers | name, shelf | name, shelf | name, shelf |
| A1b, raw first | ambiguous, only name recorded for SQL | shelf twice | shelf twice |
| Reversed, converted first | ambiguous, only shelf recorded for SQL | name twice | name twice |
| [Assigned values](../../scan/cli/testdata/language-modules/variants-A.txt), converted rack then raw title | ambiguous, only rack recorded for SQL | title twice | title twice |
| B2a, second caller passes false | 3 of 3 | 3 plus section → stock | 3 plus section → stock |
| B2b, both pass true | 4 of 4 | 4 of 4 | 4 of 4 |

There are 12 originals, three independent assignment variants and three reversals. In [Python](../../scan/cli/testdata/language-modules/B-py.txt), [JS](../../scan/cli/testdata/language-modules/B-js.txt) and [TS](../../scan/cli/testdata/language-modules/B-ts.txt), line 4 reads items and line 6 reads stock under `if includeExtra`. Presence of both expressions cannot establish reachability or a common judgment.

## First loss and the smaller alternative

The repeatable test starts at the result of `pipeline.Analyze`. It bounds the first loss between the source and that result. Separate temporary logging on the same sources narrowed the interval without changing a decision.

1. In [Python recording](../../scan/internal/langpy/sql_text.go), log the input key and `sqlTextRecorded` result just before its early return. A1b yields name/false and shelf/true. Reversal yields shelf/false and name/true. The assignment case yields rack/false and title/true. The key checks the entry and operation span. Both inputs have already reached the recorder.
2. At [JS storage and adoption](../../scan/internal/langjs/sql_text_record.go), log the incoming source, whether the map slot was occupied, and the old and adopted sources. Both grammars store name then shelf in one slot. [Check assembly](../../scan/internal/langjs/checks.go) replaces name with shelf. Reversal and assignment produce the same overwrite with name and title respectively. For B2a the extra section operation already reaches storage. The [helper frame](../../scan/internal/langjs/helper_flow.go) binds the parameter without carrying the literal into the branch test.
3. The [excerpt policy](../../scan/internal/parse/sql_text.go) admits unrelated definitions before [request assembly](../../scan/internal/judge/sql_text_operation.go). The builder keeps containing blocks. It cannot recover imports missing from the record.

Try the smallest shared correction by pairing the distinct recorded call expressions with their existing dependencies and operation, without changing the producers. This identifies the first Python call but leaves the second absent. On JS and TS it pairs the first call with the wrong dependency in all three orders. Collapsing equal bodies also loses a valid caller. A shared selector can still order and deduplicate source ranges. The next comparison should preserve the active call path before either reader loses it and test whether the same rule works on assigned values. Keep Python binding decisions in `langpy` and JS and TS semantics in `langjs`. These examples establish no model accuracy or benefit from reorganizing packages.

## Six additional focus inputs

Append unused functions to the A1a helper until it first crosses each requested size. Keep the original prefix byte for byte. Count appearances per body. The two numbers in each byte column are for the raw and converted caller respectively. The originals above are the controls.

| Language | Helper bytes | Added | Unused shown per request | Excerpt bytes | Request bytes |
| --- | ---: | ---: | ---: | --- | --- |
| Python | 145 | 0 | 0 | 206 / 212 | 4,355 / 4,362 |
| Python | 14,529 | 464 | 464 | 14,590 / 14,596 | 20,595 / 20,602 |
| Python | 17,505 | 560 | 30 | 1,135 / 1,141 | 5,402 / 5,409 |
| JavaScript | 206 | 0 | 0 | 244 / 253 | 4,631 / 4,642 |
| JavaScript | 14,534 | 398 | 398 | 14,572 / 14,581 | 19,755 / 19,766 |
| JavaScript | 17,522 | 481 | 58 | 2,331 / 2,340 | 6,832 / 6,843 |
| TypeScript | 199 | 0 | 0 | 247 / 256 | 4,632 / 4,643 |
| TypeScript | 14,527 | 398 | 398 | 14,575 / 14,584 | 19,756 / 19,767 |
| TypeScript | 17,515 | 481 | 59 | 2,370 / 2,379 | 6,871 / 6,882 |

The 12 additional bodies all retained the A1a inputs and receiver. Each omitted the same two caller facts as its control. A file threshold and a line window both included unused functions. The shorter large-file requests still fail. A completeness mutation removes required source while reducing bytes and must also fail.
