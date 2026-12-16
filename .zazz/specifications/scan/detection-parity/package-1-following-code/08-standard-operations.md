# 08 Standard functions of the language

Branch `scan-standard-operations`, base `scan-bindings-and-objects`. Package 1, wave 5, first. Pattern 10, and the built-in part of Zazzles issue 224.
Parent: [package 1](README.md) · [shared contract](../contract.md)

The measured numbers of section 8 are taken after 06 and 07 are merged.

## 1. Capability

A value that passes ordinary functions of the language keeps its sources and gets a known shape: any value, an object or list, text, a number, a yes or no, or a key that the request
chose. Safe queries then leave Review because the code was read, in JavaScript, TypeScript, Python and PHP.

This is a **precision step**, one of the exceptions of [contract, rule 1.2](../contract.md#1-invariants): it makes values better known, so it can also hide a weakness. The owner approves it first (decision 1 of [package 1](README.md#decisions-for-the-owner)). It is measured with its own rule.

## 2. Why

In one judged scan 20 records stayed in Review because "Protection would rest on code the scanner did not follow itself". 14 of them stopped at built-ins or inline
callbacks. Python and PHP have the same limits ([pattern 10](../01-patterns.md#10-standard-functions-treated-as-unknown)), and some standard ways to read the request are not sources at all.

## 3. Required reading

[Shared contract](../contract.md) · Zazzles issue 224 · [facts and limits](../../../../standards/scan-design.md#facts-are-true-of-the-lines-they-cite) · [facts in the record](../../../../standards/decision-model-requests.md#keep-proven-facts-in-the-record) · [following calls](../../../../learnings/detection-generalization/README.md) ·
[database injection](../../../../../docs/scan/analysis/database-injection.md). Code: `langjs/flow.go:1303-1351`, `langjs/query_evidence.go:141`, `langjs/helper_resolution.go:40-125`,
`langjs/call_effects.go`, `langjs/document_operand_*.go`; `langpy/calls.go:136-220`, `langpy/values.go:237-269`; `langphp/calls.go:180-330`;
`judge/document_operation.go:196-240`, `judge/sql_text_operation.go:255-275` (`judged_limits`), `guidelines/facts.md`.

## 4. Behavior

### 4.1 Neutral effects

`parse.StandardEffect`: what one function of a language does with its input.

| Effect | The result | Examples |
| --- | --- | --- |
| `same` | is the input | `Object.freeze`, `copy.copy` |
| `decoded` | can be any value, objects and lists included | `JSON.parse`, `json.loads`, `json_decode` |
| `text` | is text that holds the input's content | `String`, `JSON.stringify`, `str`, `json.dumps`, `strval`, `implode`, `join` |
| `text_part` | is text, a part or a rewritten copy | `slice`, `trim`, `replace`, `substr`, `strip`, `encode`/`decode` |
| `number` | is a number, or not a number | `Number`, `parseInt`, `int`, `float`, `intval` |
| `flag` | is true or false | `Array.isArray`, `includes`, `isinstance`, `in_array` |
| `keys`, `values`, `pairs` | are the names, the elements, or both | `Object.keys`, `.items()`, `array_keys` |
| `from_pairs` | is an object whose names come from the input | `Object.fromEntries`, `dict(…)`, `array_combine` |
| `collected` | is a list or object made of the inputs | `concat`, `Object.assign`, `array_merge`, `[...a]` |
| `element` | is one element | `at`, `pop`, `get` on a map written in the source, `next(iter(x))`, `current` |

- A neutral **shape** travels with the value: `any`, `structure`, `text`, `number`, `flag`. A join gives the weaker shape; `any` is the weakest. The shape says nothing about safety.
- The shape of a source comes from the entry notes that exist: a JSON body is `any`, a path parameter is `text`.
- Two facts about names travel too: "a name in this object may come from the request", and "only these names" when a literal list limited them. The second holds for the top level only. Nested names stay open.

### 4.2 The lists

Each language has one table of its own standard functions, taken from the language reference, with that reference in a comment. It is a list of the language, and it is closed: a function that is not in it stays
unknown. No package function is in it. First content: the list of issue 224 for JavaScript and the counterparts in Python and PHP, then those that the offline comparison shows most often as the reason
of a limit. The pull request lists them with counts.

### 4.3 Standard ways to read the request that are missing

`req.get(name)`, `req.header(name)` and `req.param(name)` in Express; `request.url`, `path`, `full_path`, `view_args` and `get_data()` (`data` is a source already, `langpy/values.go:246`) in Flask and Quart; `filter_input`,
`filter_input_array`, `getallheaders`, `apache_request_headers` in PHP. Each is a row in the input adapter of its connector, with its shape.

### 4.4 What keeps its limit

A name that the project declares or assigns, such as `const JSON = …`; a replaced method; a reviver or an `object_hook`; a callback that was not read; recursion; a wrong number of
arguments. The gap text of today stays with the reason.

### 4.5 What changes in the result

- The value of a call with an inline function, when the whole function was read and contains no unknown call. To read it, 08 reads the
  inline function in the first walk for its return value only, with no records; this is part of the exception. The receiver's sources
  stay in every case; only the gap and the shape change:

  | Call | Value |
  | --- | --- |
  | `map`, `flatMap` | the join of the function's returns and the receiver's sources |
  | `filter`, `find`, `findLast`, `filter(...)[0]` | the element of the receiver; the function returns a flag |
  | `reduce`, `reduceRight` | the join of the initial value, the returns and the receiver's sources |
  | `then` | as [06](06-functions-and-elements.md), section 4.4 |

  A helper or method of the project keeps today's value.
- A read function leaves no gap. So `judged_limits` becomes shorter, and an answer `data_only` at 0.95 or more can give Protected. That is the intended effect and the risk of this change.
- **Shape rule**, for document database operations only, where a structure can carry an operator: Protected needs the shape of every request value at the operation to be `text`, `number` or `flag`, or the names to be limited and their values to have such a shape. A value of shape `any` or `structure` keeps the record in Review even with a strong answer. SQL with bound parameters is not touched. This rule only blocks. The pull request lists every record that was Protected before and is Review after; pass: none outside document database operations.
- Nothing is added to the request text. The shapes are saved as evidence and not sent ([standard](../../../../standards/decision-model-requests.md#keep-proven-facts-in-the-record)).

## 5. Cost and bounds

One table look-up for each call, and no walk of its own. Shapes are one small field on a value and join in constant time. Limited names: at most 64, then "unknown names".
No more requests than today; the requests of records with removed limits get shorter.

## 6. Tests

- For each effect and language a form where the request can still change the operation and one where it cannot: `JSON.parse(x)` keeps "any value"; `String(JSON.parse(x))` does not.
- A filter on top-level names with a nested operator below: still open.
- Each case of 4.4: the limit is there with its reason.
- `dict(request.args)` against `dict(request.json)`; `json_decode($x)` with and without `true`; `(string)` and `(array)` casts in PHP.
- Document operations, SQL text, command, path and output each once, because all families use the flow.
- Invented names: a package function called `parse` on an invented package is unknown.
- Each row of the table of 4.5, with a request receiver and a constant callback.
- **Vulnerable forms for each effect**: for every effect of 4.1 and each language, one form where the request still controls the operation after the function, such as `JSON.parse` into a document filter or `str.replace` that keeps a quote. These forms go into the paid check of section 8.

## 7. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | Every criterion of issue 224 is met: fixtures in both directions, nested names, callbacks (from 06), shadowed names and revivers, no lost evidence on a real application, the effect on other checks listed, a list for Python and PHP, the guide | One row for each in the pull request |
| AC-2 | No finding of today becomes Review or Protected, and no known vulnerable route becomes Protected. Either blocks the work | Section 8 |
| AC-3 | No record loses a source | `recorddiff` |
| AC-4 | The shape rule of 4.5 blocks Protected when an `any` value arrives at a document database operation, and never touches a SQL record | Judge tests with stubbed answers at 0.99 |
| AC-5 | A test lists the table of each language and checks that no entry is a package function | Package test |
| AC-6 | `arr.map(x => 'a')`, `arr.filter(x => x.ok)`, `arr.find(...)` and `arr.reduce(...)` keep the receiver's request sources | Package tests, three languages |

## 8. Measurement

One scan before and one after, with the same inputs and model, of the applications chosen by a rule written into the run log before the first request: the one with the most `judged_limits` in each of JavaScript, Python and PHP, and the application whose scan issue 224 reports, named in the run log. Only records whose request changed are sent, plus the vulnerable forms of section 6. At most 150 requests; the exact number comes from the preview. Pass rule: AC-2 holds; every vulnerable form of section 6 is a finding or Review, none Protected; and of the records that stayed in Review only because of a function in the new tables, at least half leave Review. If AC-2 fails for one effect, that effect is removed and the records that used it are sent again once.

## 9. Documents

The guide pages that list supported functions and remaining limits, for each language; issue 224 is closed by the pull request.

## 10. What stays specific, and why

The request readers of 4.3 belong to connectors: a framework defines what `req.get` returns. Functions of packages are not read here; [29](../package-2-records-and-access/29-experiment-package-operations.md) tests a question for them.

## 11. Out of scope

`crypto`, awaited package results, query-string parsers from packages, validation libraries, whether an escape protects in SQL (pattern 34).

## 12. Change log

- 2026-12-15 · Drafted. About 28 counted files.
- 2026-12-15 · Reviews 1 to 3 of the plan applied; the plan's change log says what changed.
