# Each invocation its own question: results of the repair

**25 December 2026 · [contract](../specifications/scan/invocation-evidence-repair.md) · [baseline measurement](invocation-evidence.md).** Offline results for the three slices, then a small paid comparison on `gemini-decision-1`. The offline part says which code and which target reach a question. The paid part says how one model answered 15 small programs. Neither is an accuracy claim for real applications.

## Offline: what the question identifies

Eighteen programs, 45 reachable pairs of an invocation and an operation, three pairs that cannot run.

| Language | Build | Sends | Identified | Missing | Ambiguous | Wrong input | Duplicate | Extra |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Python | baseline `51acd20f9` | 12 | 9 | 6 | 3 | 0 | 0 | 0 |
| Python | repair | 15 | 15 | 0 | 0 | 0 | 0 | 0 |
| JavaScript | baseline | 16 | 12 | 3 | 0 | 3 | 3 | 1 |
| JavaScript | repair | 16 | 15 | 0 | 0 | 0 | 0 | 1 |
| TypeScript | baseline | 16 | 12 | 3 | 0 | 3 | 3 | 1 |
| TypeScript | repair | 16 | 15 | 0 | 0 | 0 | 0 | 1 |

- Both call orders and the assignment variant pass in all three languages. The conversion follows its own value.
- **Unresolved:** in JavaScript and TypeScript the operation that a literal `false` argument rules out is still asked about (B2a). A rule that decided the branch was built and removed after review; the contract records why.
- A reader who saw only the 45 decoded requests of slice 2, and no code or identifier of the scanner, named the same pair for each and found none missing, repeated or misattributed.

## Offline: the source that is sent

**The rule now.** Each file of a record is cut into its top-level statements, whatever its size. A statement is sent whole when it has a place of the record, runs when the file is loaded, is another route that the same request may reach, or gives a value to a name that such a statement reads. All other statements are named in one line. A function that mounts the router or registers the route is sent in part: what can run before the mount, and the names of the rest. The details, limits and dropped forms are in the [contract, slice 3](../specifications/scan/invocation-evidence-repair.md#slice-3--a-slice-with-the-names-of-the-rest-sql-invocation-focus).

### Padded helper files

Bytes of the first request of A1a. The helper file is as it is, or padded with functions that share nothing with the record. "Baseline" is the scanner before the repair.

| Copy | Functions added | Shown, baseline | Shown now | Request bytes, baseline | Now |
| --- | ---: | ---: | ---: | ---: | ---: |
| Python, unpadded | 0 | 0 | 0 | 4,355 | 5,099 |
| Python 14,500 | 173 | 173 | 0 | 20,098 | 7,195 |
| Python 17,500 | 210 | 15 | 0 | 5,717 | 7,195 |
| JavaScript, unpadded | 0 | 0 | 0 | 4,631 | 5,477 |
| JavaScript 14,500 | 146 | 146 | 0 | 20,399 | 7,450 |
| JavaScript 17,500 | 177 | 12 | 0 | 5,887 | 7,450 |
| TypeScript, unpadded | 0 | 0 | 0 | 4,632 | 5,434 |
| TypeScript 14,500 | 126 | 126 | 0 | 20,256 | 7,530 |
| TypeScript 17,500 | 152 | 12 | 0 | 6,113 | 7,530 |

- No copy misses a required fact, and the focus check has no known discrepancy.
- Padding that reads the receiver of the record gives nearly the same sizes: 7,188 and 7,190 bytes in Python, 7,458 and 7,459 in JavaScript, 7,524 and 7,524 in TypeScript.
- The line of names has a limit of 2,000 bytes, so the request stops growing: 7,190 bytes with 300 and with 900 Python functions that read the receiver.
- **The cost:** a request without padding is 744 to 846 bytes larger than at the baseline, and the copies of 17,500 bytes are larger too. At the baseline these had only the 60 lines on each side of the operation.

### Three real programs

All SQL text records. "Before" is the same rule without opened functions and counted labels, not the pushed version and not the baseline. An excerpt is counted as JSON with its file, line and text. A request is the complete body for `gemini-decision-1`.

| Program | Records | Excerpts before | Excerpts now | Largest record now | Requests before | Requests now | Largest request now |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `vulnerable-node` | 20 | 86,578 | 72,944 | 7,292 | 198,489 | 185,005 | 15,836 |
| `vulnapp-python` | 14 | 17,344 | 17,344 | 2,094 | 78,207 | 78,585 | 6,880 |
| `capital` | 7 | 11,909 | 11,909 | 2,023 | 86,545 | 86,707 | 14,829 |

- After the first pass on slice 2, `request_values` holds the read only. This made the requests of `vulnerable-node` 76 bytes smaller, in 6 records. A reviewer repeated this count: 20 records, 185,005 bytes, the largest request 15,836.
- The requests of `vulnerable-node` are 6.8 % smaller. Its `server.js` mounts the routers in one function.
- The two Python programs have no mount as evidence, so nothing is opened. They grow because one sentence of the task is 27 bytes longer.
- `pygoat` and `NodeGoat` have no SQL text record.

### How it was measured

Everything in this section is offline, with no model call. The padded copies come from committed tests:

```sh
go test -count=1 -v -run '^TestInvocationRequest(Focus|SharedReceiver)$' ./scan/internal/judge
```

The three programs were scanned and each request was built with `Client.Preview`; the tests hold its body equal to the body that is sent. No committed test reproduces that table. Independent reviewers measured the excerpts and requests of the "now" columns again and got the same numbers. Nobody repeated the "before" columns.

### Earlier forms of the rule

Request bytes of the first question for the same padded copies. Neither form is in the code now.

| Copy | Silent omission | Small files whole |
| --- | ---: | ---: |
| Python 14,500 | 4,761 | 20,606 |
| Python 17,500 | 4,761 | 25,914 |
| JavaScript 14,500 | 5,048 | 20,918 |
| JavaScript 17,500 | 5,048 | 23,968 |
| TypeScript 14,500 | 5,101 | 20,856 |
| TypeScript 17,500 | 5,101 | 23,832 |

- **Silent omission** was the smallest. A review proved that it dropped code that decides the answer and did not say so.
- **Small files whole** sent a file of up to 16,000 bytes in full, and the first lines of every function of a larger one. The owner rejected it for its size: a request has a hard limit of 64 KiB.
- The very first form, which followed names only, cut 224 fixture records from 345,912 to about 75,000 excerpt bytes and lost code. The present rule was not measured on these fixtures.

### Gates on the final tree (2026-12-25)

After the owner approved the version and the refresh.

| Command | Result |
| --- | --- |
| `gofmt`, `go vet ./...` | Clean |
| `go test -count=1 ./...` | No test fails |
| `ZAZZLES_INVOCATION_STRICT=1 go test -count=1 -v -run '^TestInvocationRequest(s\|Focus)$' ./scan/internal/judge` | Only B2a in JavaScript and TypeScript fails |
| `tools/docguard`, `tools/mdlint` | Pass for the changed files |

Both slices are evidence wire version 9. Ten tests that pin saved excerpts or request digests failed before the refresh; what changed in them is in the [contract, slice 3](../specifications/scan/invocation-evidence-repair.md#slice-3--a-slice-with-the-names-of-the-rest-sql-invocation-focus).

## One question before and after (Python A1b, second call)

Before: one request for both calls.

```text
call: store.py line 5: db.execute("SELECT * FROM items WHERE name = '" + str(value) + "'")
request_values: ["request.args"]
source app.py from line 6: def one(): … both calls …
source store.py from line 1: the whole file
```

After: one request for each call. The second:

```text
call: store.py line 5: db.execute("SELECT * FROM items WHERE name = '" + str(value) + "'")
reached_through: app.py line 8: read(int(request.args.get('shelf')))
request_values: ["request.args.get('shelf')"]
source app.py from line 1: imports, app = Flask(__name__), @app.get('/one') and the handler
source store.py from line 1: import sqlite3, db = sqlite3.connect('items.db'), def read(value)
```

JavaScript and TypeScript have the same shape with `read(Number(req.query.shelf))` and `req.query.shelf`. In JavaScript the export of the helper file is only named: `[not shown in full in this file: module.exports = { read }]`.

## Paid comparison

**The first run was made on other request bytes.** It used the requests of an earlier form of the source rule. The run [on the present rule](#paid-comparison-on-the-present-rule) repeats it below.

Fixed before the first send: the same 12 programs for both builds (A1a, A1b, its reversal and the assignment variant in three languages), `gemini-decision-1`, SQL family only, one request at a time. Expected answer of `request_control`: `statement_text` for a raw value, `data_only` for a value through `int` or `Number`. Eight pairs per language.

| Language | Build | Questions | Own answer right | Own answer wrong | Answer of another pair's question | No answer |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| Python | baseline | 5 | 5 | 0 | 0 | 3 |
| Python | first candidate | 8 | 7 | 1 | 0 | 0 |
| Python | final | 8 | 8 | 0 | 0 | 0 |
| JavaScript | baseline | 5 | 4 | 1 | 3 (2 wrong) | 0 |
| JavaScript | final | 8 | 8 | 0 | 0 | 0 |
| TypeScript | baseline | 5 | 4 | 1 | 3 (2 wrong) | 0 |
| TypeScript | final | 8 | 8 | 0 | 0 | 0 |

- **Baseline, Python.** In each A1b form the one question was answered `statement_text`, which is right for the raw call it could be read as. The converted call got no answer of its own.
- **Baseline, JavaScript and TypeScript.** The one question names the input of the last call and its answer is shown for both. When the last call is the converted one (A1b), the model answered `statement_text` at 0.51 and 0.57 with both calls in view: wrong for the named input. In the reversal and the variant the raw call's answer was given to the converted call too.
- **First candidate, Python.** The converted value of the assignment variant (`rack = int(…)`, then `read(rack)`) was answered `statement_text` at 0.70. Its request said `request.args`; the JavaScript one said `req.query.rack` and was right. The request now names the read in every language (`sqlTextValue`). The final build was run again on all 12 programs and answered that pair `data_only` at 0.91.
- **Control, B2a.** Python: three questions, three right, in both builds. JavaScript: the three reachable pairs right in both builds. The pair that cannot run was answered `statement_text` at 0.65 by the baseline and `data_only` at 0.50 by the final build, which names the call with its `false` argument. The model has no choice that says "not reached".

Attempts: 78 by this run (0 retries), 39 by the other overnight run, 117 of 200. The padded copies and PHP were not sent.

### Paid comparison on the present rule

**40 requests in two parts, all answered as expected.** The first part was 30 requests. After the review of slice 2, `request_values` names the read without a TypeScript type assertion: `req.query.name`, where these requests had `req.query.name as string`. That changed 9 of the 30, all TypeScript, and nothing else in them. So the five TypeScript programs were [sent again](#the-typescript-programs-again). The present code, with `stage` merged at `7142f4853`, builds the 20 Python and JavaScript requests of the first part and the 10 TypeScript requests of the second byte for byte.

#### All 15 programs

Run on `b03d4b40b`, which is `94472ba85` since the rebase onto `stage` and sent the same bytes, the same day, with the same settings and the answers fixed before the first run: the same 12 programs, whose files are equal by SHA-256 to those of the first run, and the three A1a copies whose helper file is padded to 14,500 bytes. Two requests for each program, 30 in all.

| Programs | Requests | Right | Wrong | No answer |
| --- | ---: | ---: | ---: | ---: |
| 12 programs of the first run (Python, JavaScript, TypeScript) | 24 | 24 | 0 | 0 |
| A1a with a padded helper file, three languages | 6 | 6 | 0 | 0 |

- **12 of the 24 requests have the bytes of the first run's final build**: A1b, its reversal and the variant in Python and TypeScript, where the rule sends the same source and no line of names. Their answers are the same.
- **18 requests are new bytes**: all of A1a and the padded copies, and A1b, its reversal and the variant in JavaScript. Each carries a line of names.
- **The padded copies** were 7,195 to 7,607 bytes with 126 to 173 unused functions named and none shown. The converted value was answered `data_only` at 0.88, 0.84 and 0.77, against 0.97, 0.88 and 0.84 without padding. The raw value was answered `statement_text` at 0.97 or more in all six.
- **Lowest confidence of a right answer in this part:** 0.77, the converted value of the padded TypeScript copy.

#### The TypeScript programs again

Run on `04ee830cb` the same day, with the same settings and the same expected answers: 10 requests, 10 right. 9 have the new bytes. One, the converted call of the variant, has the bytes that were sent before.

| Program | Converted value, `data_only` | Raw value, `statement_text` |
| --- | ---: | ---: |
| A1a | 0.73 | 0.95 |
| A1a, padded | 0.78 | 0.98 |
| A1b | 0.93 | 0.98 |
| A1b, reversed | 0.91 | 0.98 |
| A1b, variant (`rack`, `title`) | 0.96 | 0.99 |

- **Lowest confidence of a right answer now:** 0.73, the converted value of A1a. With the longer name this request had 0.84.

#### Attempts

30 and 10, together 40 requests, each with one saved trace and HTTP 200. The runs wrote no manifest, so a retry before a success cannot be ruled out from the records; none was reported.

## What this does and does not show

- **Shown offline, three languages:** each reachable pair has its own question that names its call and its value, in either order. No unused function is shown, and the request names what it leaves out of a file that it covers.
- **Shown on 12 programs, one model, one run, with earlier request bytes:** the answers followed the conversion on each call. Without it, one question's answer stood for two calls.
- **Not shown:** accuracy on real applications; an effect of the smaller source on answers beyond these 40 requests; a function that mounts the router, which no paid request held; other families than SQL text; PHP.
- **Not shown above 64 KiB.** The largest request of the three programs has 15,836 bytes, so the budget that cuts larger requests was exercised by synthetic programs only. Its [known limits](../specifications/scan/invocation-evidence-repair.md#slice-3--a-slice-with-the-names-of-the-rest-sql-invocation-focus) are in the contract.
- **One wording risk remains.** The question says "one such input on one path is enough" beside a task that asks about one path. The answers here followed the path. The question text was not changed.

## Design result

- **Evidence quality** needed three corrections with one meaning: a record is one operation reached through one sequence of calls. Python and JavaScript each lost it in their own code and each got one small fix at its owner (`langpy/sql_text.go` with `pythonFlow.path`; `langjs/sql_text_record.go` with `flow.path`). The request and the source selection are shared.
- **Language-specific facts that were needed:** how each flow knows its open calls, and a few syntax answers for the source selection, such as which statements only define something and which route an entry has. Everything else is language-neutral.
- **Architecture.** No new kind of unit and no adapter table was needed. The source selection (`parse.AttachSQLTextSource`) reuses the existing `BindingForms`. `CandidateUse.CallPath` is the one new shared fact. A simpler shared correction alone (the request change without the fixes in the language packages) does not work: Python would send two equal questions and JavaScript two questions with the same wrong input.

| Agent | Role | Model |
| --- | --- | --- |
| Fable | Lead, design, integration, paid comparison | Fable 5.2 |
| Measure, Py-identity, JS-identity, Focus | Bounded implementation | Opus 5.6, medium |
| Blind reader, code reviews of the earlier forms | Independent verification | Opus 5.6 |
| Five review passes on the present form, and their fixer | Independent review and repair | Opus 5.6 |
