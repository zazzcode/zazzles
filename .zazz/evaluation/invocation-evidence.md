# Which invocation does the decision model see? Measurement

**25 December 2026 · offline · [contract](../specifications/scan/invocation-evidence.md).** This page records what the unmodified scanner at `51acd20f9` sends for 18 small programs and six padded copies. `stage` at `a779ae61d` sends the same bytes. No model saw a request: the recorder answers HTTP 400 in process. It measures which code and which target reach a question. It says nothing about a model's answer.

## Result

The scanner sends 44 SQL questions for 45 reachable pairs of an invocation and an operation. Read alone, they identify 33 pairs.

| Language | Programs | Reachable pairs | Sends | Identified | Missing | Ambiguous | Wrong input | Duplicate | Extra |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Python | 6 | 15 | 12 | 9 | 6 | 3 | 0 | 0 | 0 |
| JavaScript | 6 | 15 | 16 | 12 | 3 | 0 | 3 | 3 | 1 |
| TypeScript | 6 | 15 | 16 | 12 | 3 | 0 | 3 | 3 | 1 |

The columns overlap and are not added into a score. All six separate-handler and two-operation pairs of A1a and B2b are identified in each language. Every difference is in the three A1b forms (two calls in one handler, their reversal, the assignment variant) and in B2a.

- **Python sends one question for two calls.** It reads `request_values: ["request.args"]`, shows both call lines and fits either. The second call in source order has no SQL record at all.
- **JavaScript and TypeScript send the same question twice.** Both name the input of the second call in source order. The first call's input is never asked about. A live run would send it once and reuse the answer for both records, because equal requests share an answer.
- **JavaScript and TypeScript ask about an operation that cannot run.** In B2a the second caller passes `false`, and the operation under `if (includeExtra)` is still asked about. Python does not ask.

Bytes of each request, in the order sent:

| Program | Python | JavaScript | TypeScript |
| --- | --- | --- | --- |
| A1a, two handlers | 4,355 and 4,362 | 4,631 and 4,642 | 4,632 and 4,643 |
| A1b, two calls in one handler | 4,398 | 4,666 twice | 4,677 twice |
| A1b reversed | 4,398 | 4,665 twice | 4,676 twice |
| A1b assignment variant | 4,439 | 4,727 twice | 4,743 twice |
| B2a, second caller passes `false` | 4,410 twice, 4,413 | 4,695 twice, 4,700 twice | 4,686 twice, 4,691 twice |
| B2b, both callers pass `true` | 4,410 twice, 4,412 twice | 4,695 twice, 4,699 twice | 4,686 twice, 4,690 twice |

Equal sizes in B2a and B2b are different requests; in A1b they are equal requests. No question that identifies its pair omits required source. For the three ambiguous Python questions this was not evaluated, because the required source depends on the pair.

## One example per language

Python A1b, the only request (question texts left out):

```text
call: store.py line 5: db.execute("SELECT * FROM items WHERE name = '" + str(value) + "'")
request_values: ["request.args"]
source app.py from line 6:
    def one():
        read(request.args.get('name'))
        read(int(request.args.get('shelf')))
        return 'ok'
source store.py from line 1: the whole file
```

JavaScript A1b, both requests, byte for byte equal (4,666 bytes each). TypeScript is the same with `app.ts` and `store.ts` (4,677 bytes).

```text
call: store.js line 4: db.query("SELECT * FROM items WHERE name = '" + value + "'")
request_values: ["req.query.shelf"]
source app.js from line 5:
    {
      read(req.query.name)
      read(Number(req.query.shelf))
      res.end()
    }
source store.js from line 1: the whole file
```

Reversing the two call lines makes Python record the other call and makes JavaScript and TypeScript name `req.query.name` twice.

## The first loss

| Language | Lost pair | Earliest stage the tests prove | Observation |
| --- | --- | --- | --- |
| Python | First call | Assembly | The record holds the read at `app.py:7` with the key in its transfers. The request says only `request.args`. |
| Python | Second call | Binding to recorded use | A validation record holds the call at `app.py:8`. No SQL record has its input. |
| JS, TS | First call | Binding to recorded use | The SQL record names the call at line 6 and depends on the input at line 7. |
| JS, TS | B2a extra | Discovery to recorded use | A record joins the second caller's input to the operation at line 6. |

The causes below were read from the code. A test did not prove them.

- `langpy/sql_text.go` `sqlTextRecorded` treats a record for the same entry and the same operation as this call's record. It does not compare the call.
- `langjs/flow.go` gives a record the ID of its invocation, file and operation byte. Two calls in one handler get one ID. `sqlTextTwin` stores the text reading under that ID and `sqlTextAdopt` gives both records the last one.
- `judge/sql_text_operation.go` sends the text of each dependency's source and no call site or path.

In both language packages, `langpy` and `langjs`, the record of an operation is identified without the call path. That is one shared meaning with one owner in each package.

## Unrelated source

A1a with unused functions appended to the helper file. Each cell is the first request; the second differs by a few bytes.

| Copy | Helper file bytes | Unused functions added | Shown to the model | Excerpt bytes | Request bytes |
| --- | ---: | ---: | ---: | ---: | ---: |
| Python control | 145 | 0 | 0 | 206 | 4,355 |
| Python 14,500 | 14,504 | 173 | 173 | 14,565 | 20,098 |
| Python 17,500 | 17,575 | 210 | 15 | 1,450 | 5,717 |
| JavaScript control | 206 | 0 | 0 | 244 | 4,631 |
| JavaScript 14,500 | 14,514 | 146 | 146 | 14,552 | 20,399 |
| JavaScript 17,500 | 17,552 | 177 | 12 | 1,386 | 5,887 |
| TypeScript control | 199 | 0 | 0 | 247 | 4,632 |
| TypeScript 14,500 | 14,563 | 126 | 126 | 14,611 | 20,256 |
| TypeScript 17,500 | 17,527 | 152 | 12 | 1,612 | 6,113 |

No required fact is missing in any copy. Below 16,000 bytes the whole helper file is sent. Above it the operation and up to 60 lines on either side are sent. `parse.SQLTextExcerpt` chooses by size and distance, and all three languages call it.

## What the comparison does not cover

- The comparator requires the handler through the call, the assignment, the conversion, the whole helper, the receiver, the driver import and the operation. It does not require the route registration or the caller's import of the helper, and today's requests hold neither.
- "Wrong input" is counted from the record's own call evidence against the input its question names. From the request text alone only the duplicate and the missing pair show.
- Eighteen programs of one shape. PHP and Java are not measured.

## Decision for the repair

1. Give a record the identity of its call path in `langpy` and in `langjs`. Read a literal argument that decides a branch in `langjs`.
2. Name the invocation and the path of each value in the request, in shared code. This is a change of request content: it needs the [request standard's](../standards/decision-model-requests.md#keep-proven-facts-in-the-record) wire version and paid measurement.
3. Select the operation's source by relevance in shared code, using the syntax answers that the language packages already give.

A simpler shared alternative for item 2 alone does not work: with only the Python early return removed, two requests would both say `request.args`.

## Reproduce

```sh
go test -count=1 -run '^TestInvocation' ./scan/internal/judge
ZAZZLES_INVOCATION_STRICT=1 go test -count=1 -v -run '^TestInvocationRequest(s|Focus)$' ./scan/internal/judge
ZAZZLES_INVOCATION_DUMP=/tmp/dump go test -count=1 -run '^TestInvocationRequest(s|Focus)$' ./scan/internal/judge
```

The first passes. Before the repair the second fails 17 subtests: three Python, four JavaScript and four TypeScript programs, and six padded copies. After slice 1 of the [repair](../specifications/scan/invocation-evidence-repair.md#slices) it fails 11: the three A1b forms in Python, B2a in JavaScript and TypeScript, and the six padded copies. After slice 2 it fails 8: B2a in JavaScript and TypeScript, and the six padded copies. After slice 3 it fails 2: B2a in JavaScript and TypeScript. The third writes each decoded request to a file.

| Agent | Role | Model |
| --- | --- | --- |
| Fable | Lead, trace, evaluation | Fable 5.2 |
| Measure | Offline tests | Opus 5.6, medium |
