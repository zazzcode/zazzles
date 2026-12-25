# Each invocation its own question: results of the repair

**25 December 2026 · [contract](../specifications/scan/invocation-evidence-repair.md) · [baseline measurement](invocation-evidence.md).** Offline results for the three slices, then a small paid comparison on `gemini-decision-1`. The offline part says which code and which target reach a question. The paid part says how one model answered 12 small programs. Neither is an accuracy claim for real applications.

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

## Offline: unrelated source

A1a with unused functions appended to the helper file. Request bytes of the first question.

| Copy | Unused functions added | Shown before | Shown after | Request bytes before | After |
| --- | ---: | ---: | ---: | ---: | ---: |
| Python control | 0 | 0 | 0 | 4,355 | 4,761 |
| Python 14,500 | 173 | 173 | 0 | 20,098 | 4,761 |
| Python 17,500 | 210 | 15 | 0 | 5,717 | 4,761 |
| JavaScript control | 0 | 0 | 0 | 4,631 | 5,048 |
| JavaScript 14,500 | 146 | 146 | 0 | 20,399 | 5,048 |
| JavaScript 17,500 | 177 | 12 | 0 | 5,887 | 5,048 |
| TypeScript control | 0 | 0 | 0 | 4,632 | 5,101 |
| TypeScript 14,500 | 126 | 126 | 0 | 20,256 | 5,101 |
| TypeScript 17,500 | 152 | 12 | 0 | 6,113 | 5,101 |

No required fact is missing in any copy. A request without padding grows by about 400 bytes: it now names the call and the value read, and shows the route statement and the imports of the handler's file. The effect of the final selection rule on the repository's own fixtures was not measured; the earlier name-following rule cut 224 records from 345,912 to about 75,000 excerpt bytes and was dropped because it lost code.

## After the third review: the selection rule was narrowed (2026-12-25)

A third review proved that the selection above still dropped code that decides the answer: a catch-all route before the record's route, an application factory that registers a hook, and a function another file imports. The rule was changed instead of repaired ([contract, slice 3](../specifications/scan/invocation-evidence-repair.md)): a file of at most 16,000 bytes is sent whole with comment prose blanked; of a larger file the same statements are cut, and each keeps its first lines and the mark `[body left out]`.

This replaces the "Shown after" and "After" columns of the table above. The gain in request size is gone:

| Copy | Unused functions shown | Request bytes |
| --- | --- | ---: |
| Python 14,500 | 173, whole | 20,606 |
| Python 17,500 | 210, first line only | 25,914 |
| JavaScript 14,500 | 146, whole | 20,918 |
| JavaScript 17,500 | 177, first line only | 23,968 |
| TypeScript 14,500 | 126, whole | 20,856 |
| TypeScript 17,500 | 152, first line only | 23,832 |

- No padded copy misses a required fact. The six copies are recorded as known discrepancies of the focus check.
- A file of many very small functions is larger above the limit than below it, because each cut ends an excerpt.
- **The paid comparison below was not repeated.** All 59 measured requests differ in bytes from the ones it used. In the one compared in full (Python A1b, first question) the difference is two blank lines; the other unpadded requests differ in a few items. Whether the answers hold was not measured.
- A cut that a size limit causes is stated on the record (`evidence_omitted_for_size`) and is not sent to the model.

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

JavaScript and TypeScript have the same shape with `read(Number(req.query.shelf))` and `req.query.shelf`.

## Paid comparison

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

## What this does and does not show

- **Shown offline, three languages:** each reachable pair has its own question that names its call and its value, in either order. Unused functions are shown again since the rule was narrowed.
- **Shown on 12 programs, one model, one run:** with that evidence the answers followed the conversion on each call. Without it, one question's answer stood for two calls.
- **Not shown:** accuracy on real applications; an effect of the smaller source on answers; other families than SQL text; PHP.
- **One wording risk remains.** The question says "one such input on one path is enough" beside a task that asks about one path. The answers here followed the path. The question text was not changed.

## Design result

- **Evidence quality** needed three corrections with one meaning: a record is one operation reached through one sequence of calls. Python and JavaScript each lost it in their own code and each got one small fix at its owner (`langpy/sql_text.go` with `pythonFlow.path`; `langjs/sql_text_record.go` with `flow.path`). The request and the source selection are shared.
- **Language-specific facts that were needed:** how each flow knows its open calls, and three syntax answers for the source selection. Everything else is language-neutral.
- **Architecture.** No new module type or adapter table was needed. The existing `BindingForms` was used a second time, by `parse.RelevantSource`. `CandidateUse.CallPath` is the one new shared fact. A simpler shared correction alone (the request change without the module fixes) does not work: Python would send two equal questions and JavaScript two questions with the same wrong input.

| Agent | Role | Model |
| --- | --- | --- |
| Fable | Lead, design, integration, paid comparison | Fable 5.2 |
| Measure, Py-identity, JS-identity, Focus | Bounded implementation | Opus 5.6, medium |
| Blind reader, two code reviews | Independent verification | Opus 5.6 |
