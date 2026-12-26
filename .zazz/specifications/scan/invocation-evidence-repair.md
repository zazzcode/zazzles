# Give each invocation its own question, with the code it depends on

## Capability

For every reachable pair of an invocation and an operation, the decision model gets one SQL text question whose text and supplied source identify the caller, its input, the conversion or check on that input, the helper, the receiver and the operation, and hold no unrelated function. The [measurement](../../evaluation/invocation-evidence.md) is the baseline: 44 questions identify 33 of 45 pairs, and a padded helper file brings up to 173 unused functions.

This contract follows the [measurement contract](invocation-evidence.md). Its tests are the oracle and stay fixed: a repaired defect makes its known discrepancy fail, and only then is that discrepancy deleted.

## Required reading

[Design principles](../../standards/design-principles.md), [request standard](../../standards/decision-model-requests.md), [scan design](../../standards/scan-design.md#go-establishes-facts-the-model-judges), [measurement results](../../evaluation/invocation-evidence.md), [Language Adapters](../../proposals/language-adapters.md#where-the-border-is).

## The five questions

1. **Pattern.** One function of the project is reached more than once from one entry, or holds more than one operation. Each way to reach an operation is its own question.
2. **Rule.** A record is one operation reached through one sequence of calls. Three cases: two calls in one handler, in either order; two handlers; two calls two functions deep.
3. **Languages.** The rule is the same. Python and JavaScript each drop it in their own code, so each language package gets one correction. No new Language Adapter: the source selection asks the two syntax tables that exist (`BindingForms`, and the grammar's top-level statements).
4. **Simplest version.** Slice 1 alone. It loses the Python question's target (both questions would read `request.args`) and leaves unrelated source in.
5. **Failure.** A missed call path gives fewer questions, which the strict measurement shows. A selection that cannot read a file falls back to today's excerpt, never to less.

## Slices

Three stacked drafts on the measurement draft. Each has its own acceptance.

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary checks |
|---|---|---|---:|---|---|
| Measurement ([contract](invocation-evidence.md)) | `sql-invocation-measure` | `stage` | 7 | none | The known discrepancies are what the scanner does today |
| 1 · A record per call path | `sql-invocation-identity` | `sql-invocation-measure` | 34 | The measurement | A1b, its reversal and the variant leave the known list in JavaScript and TypeScript |
| 2 · The question names its invocation | `sql-invocation-request` | `sql-invocation-identity` | 15 | `CallPath` | All 18 programs but B2a in JavaScript and TypeScript pass the strict measurement |
| 3 · Source by relevance | `sql-invocation-focus` | `sql-invocation-request` | 41 | `CallPath`, the order of excerpts, `evidence-v9` | The six padded copies leave the known list; the size limit of a request holds |

Slice 1 owns the shared field `CandidateUse.CallPath`, slice 2 the wire version. What `stage` does while only a part has merged:

- **Measurement only:** the scanner is unchanged.
- **After slice 1:** JavaScript and TypeScript ask about the input of each call. Python records both calls and sends two equal questions, which read `request.args` and share one answer. No question names its calls yet.
- **After slice 2:** each question names its calls and its input. A file up to 16,000 bytes is still sent whole, so unrelated functions go with it. When slice 2 is released alone, slice 3 needs wire version 10.
- **After slice 3:** the state that this contract describes.

A slice can be reverted alone only when no slice above it is on `stage`: slices 2 and 3 read `CallPath`, and slice 3 builds on the request of slice 2. Revert from the top.

### Slice 1 · A record per call path (`sql-invocation-identity`)

- `CandidateUse.CallPath` holds the calls on the way from the handler to the operation, outermost first. Each language package states it in its own way and `analysis.SameCallPath` compares two of them. It is the one meaning of a call path. It is not saved (see the owner decision below).
- `langpy`: the flow keeps the open calls in `path` and `addUse` copies them to every record. `sqlTextRecorded` counts a record as this call's only when its call path is the same. The saved context cannot serve: it also keeps the calls that have returned.
- `langjs`: the flow keeps the open calls in `path`, set where a function of the project is entered, and `addUse` gives them to every record when it is made. The text reading that `sqlTextTwin` and `sqlTextRecord` keep for a record is stored and read by the record's ID and call path. A callback that runs in a helper, such as that of `values.forEach`, keeps the path of the helper. A callback that is an entry of its own starts without one, although its context holds the calls around it (`TestSQLTextRecordInACallbackOfAHelper`, `TestCallPathOfACallbackEntryInsideAHelper`).
- `langpy`, followed methods: `followMethods` adds only the records that an entry does not have. It compares the call path too. Without it, a method that reaches an operation which the handler also reaches through a function lost its record when both had the same dependencies (`TestFollowedMethodCallPath`). `followMethods` handles every kind of record, so a followed method of any family can gain a record this way, and with it a question: a command or a log that a handler reaches through a function and through a method now has two. A command or a path that is reached twice through functions keeps one record, as before.
- **Limit for functions that the project does not call.** The search for such functions (`function_roots.go` in both packages) keeps one record for each entry and operation (`recordPicker.covered`). Two calls of a helper from a function entry still give one record, in Python, JavaScript and TypeScript. So does an operation that only this search reaches from a route.
- **Growth.** One record for each call path means more records and questions. Existing limits hold them: calls are followed three functions deep, and an entry has 24 helper calls, in Python 96 more for the later branches of an `elif` chain and 24 of its own for followed methods. Past a limit the scan leaves a gap.
- No saved field, no request text and no golden changes. Reports of programs with two such calls gain or correct a record; that is the repair.

**Who owns what** ([rule](../../standards/code-structure.md#1-package-layout)).

| Part | Owner |
| --- | --- |
| Syntax: which calls are open | `scan/internal/langjs` and `scan/internal/langpy`. `addUse` of each flow sets `CandidateUse.CallPath`, and so does the HTML output record in `langpy/templates.go`. Records made elsewhere, such as those of input validation and configuration, have none. |
| Type that crosses the boundary | `[]analysis.Evidence`: the span of each call, outermost first. It holds no syntax node and is not saved. |
| Shared identity | `scan/internal/analysis`: `CallPathKey` and `SameCallPath`. In this slice only the two language packages read them, to keep the records of two calls apart. |

`langphp` and `langjava` set no call path, so their records do not name their calls. In PHP, two calls of one helper give one SQL text record, with the input of the first call; a driver contract such as `php-mysqli-v1` records both. Java has no SQL records. Its log records are told apart by their transfers. A new reader sets `CallPath` and does not add a second identity.

**Owner decision: save the call path.** A saved Python report still cannot tell which of two calls a record belongs to, so the 64-program comparison of the Language Modules drafts, which this stack does not hold, lists `2.ambiguous` for A1b. Saving `call_path` is a schema change that touches golden reports.

Acceptance: the strict measurement passes A1b, its reversal and the variant in JavaScript and TypeScript. Python records two SQL uses with the right input each (the question stays ambiguous until slice 2). Unit tests at each owner: a second call in one handler, a helper two calls deep, the reversed order. The 64 originals and 17 variants of those drafts kept their saved relationships except where a row was wrong before; this was checked before the rebase onto `stage`.

### Slice 2 · The question names its invocation (`sql-invocation-request`)

The SQL text request gains, in `judge/sql_text_operation.go` only:

- `reached_through`: the calls of `CallPath`, each with file, line and text. Left out when the operation is in the handler itself or when no supplied excerpt holds a call: the request never names code it does not show.
- Each of `request_values` is the value as the source reads it: the text of the dependency's source, extended over the reads that directly follow it (`request.args`, then `request.args.get('shelf')`). Python records the container as the source; JavaScript records the read.
  - **What a read is.** A step of the kind `field_projection` that adds a field, one key or index in brackets, or a call of `get` (`sqlTextRead`). The rule is one for all languages. The kind alone is not enough: the scanner also records it for a slice and, in Python, for a method that it does not know, such as `request.get_data().decode()`.
  - **Where the name ends.** At the first step that is not such a read: a conversion around the read, `.strip()`, a check, a joined text, a fallback, a type assertion. A form that the list does not have makes the name shorter; it never adds a conversion.
  - **Limits.** A read through a variable or a pattern (`args = request.args`, `const { shelf } = req.query`) names the container. So does a read through a method other than `get`: `request.args.getlist('ids')[0]` is named `request.args`. For a nested read Python and PHP name the whole chain, JavaScript the first field. What is written inside the call of the read stays in the name: `request.args.get('q', type=int)`.
- Two calls on one line differ by their text. Two calls with the same text on one line get one question; that limit is recorded. A call that no excerpt shows is left out, so two records that differ only in such a call have equal questions and share one answer.
- One sentence in the task says where the calls are and that another call of the same function is a separate question. It does not claim that the list is complete or that a value passes through each call.
- Excerpts are ordered along the path: the handler's file first, then each file that a call leads into, then files that are not on the path. The operation's file is last, also when it holds a call of the path, unless it is the file of the first call.

**Who owns what.** `scan/internal/judge/sql_text_operation.go` is the one place that builds this request (`sqlTextPayload`). It reads records and no syntax tree: `call` comes from `Sink`, `reached_through` from `CallPath`, `request_values` from the source and transfer steps of each dependency. Every language package supplies the same `CandidateUse`, so a new language needs no code here. A PHP record has no call path: its request has `call` and `request_values` (`$_GET['f']['name']`) but no `reached_through` and no sentence about it. Its excerpts keep the order without a path: the handler first, then by file and place.

This is a change of request content. By the [request standard](../../standards/decision-model-requests.md#keep-proven-facts-in-the-record) it needs a new wire version and a paid measurement of the records that receive it. The fields are places in the supplied source, not conclusions. **Owner decision (approved 2026-12-25, done):** the wire version is `evidence-v9` in the scanner, the Agent module, the run manifest schema and the four judged fixture manifests, and the pinned request digests are refreshed by the tests' own commands. No other request changed, so the shared body of the other families keeps `evidence_version` 8. Both readers accept only the version of their build, as before.

Acceptance: strict measurement passes all 18 programs except B2a in JavaScript and TypeScript ([why](#tried-and-dropped)). A reviewer who sees only one decoded request names the pair.

### Slice 3 · Source by relevance (`sql-invocation-focus`)

`parse.RelevantSource` replaces the size rule for Python, JavaScript and TypeScript records (PHP keeps `SQLTextExcerpt`):

- For a place in a file, take the top-level statement that holds it. Enclosing conditions stay.
- For each name that statement reads, take the top-level statement of each file-level binding of that name (`Bindings.All`), and repeat for those. A name bound more than once brings every binding: the ambiguity is shown, not resolved. A name that is a parameter of the statement brings nothing.
- Places: the operation, the handler, each call of the path, each function the values pass through and each dependency source.
- Limits: a statement over 16,000 bytes, a file that did not parse, or more than 64 statements for one record fall back to `SQLTextExcerpt` for that place. Nothing is dropped silently.

This changes saved `source_excerpt` evidence, so golden reports that hold one change. **Owner decision:** no golden is refreshed in the unattended run; the draft lists each golden that differs and why.

Acceptance: the six padded copies show zero unused functions and no missing fact. The dropped-definition mutation still fails. Local import shadowing shows both bindings. Unit tests in `parse` with Python, JavaScript and TypeScript grammars: receiver two bindings deep, a name bound twice, a parameter that shadows a file-level name, a place outside any function, and each limit.

## Tried and dropped

**A literal argument that decides a branch (JavaScript, TypeScript).** In B2a the second caller passes `false` and the operation under `if (includeExtra)` is still asked about. Not following the branch was built and removed after review:

- Without more, the search for functions that nothing calls reads the operation again on its own and sends a larger question that names no caller.
- Marking the operation as read hides a real one: `read(value, false)` that calls `read(value, true)`, and a second call that the flow does not follow, such as `inventory.call(null, value, true)`, end with no record and no gap.

The assumption it disproved: that an entry's flow is the only reader of an operation. The pair stays a known discrepancy. A next attempt belongs in that search, or in a closed answer that lets the model say the operation is not reached on the stated path.

## Out of scope

PHP and Java. Families other than SQL text. The call-argument pilot. #636. Prompt wording of the two closed questions. A new saved field.

## Verification

```sh
go test -count=1 -run '^TestInvocation' ./scan/internal/judge
ZAZZLES_INVOCATION_STRICT=1 go test -count=1 -v -run '^TestInvocationRequest(s|Focus)$' ./scan/internal/judge
go test -count=1 ./scan/...
go vet ./scan/...
go test -count=1 ./tools/docguard && go run ./tools/mdlint -base stage
```

## Paid evaluation

After slices 1 to 3 pass offline and the decoded requests are reviewed, the lead may compare baseline and candidate on `gemini-decision-1` under the [ledger rules](invocation-evidence.md#conditional-paid-evaluation). Expected answers are fixed before the first send in the evaluation page.

## Change log

| Date | Source | Decision |
| --- | --- | --- |
| 2026-12-25 | Lead, from the measurement | Three slices. Identity in each language package, request and selection shared. Wire version and golden changes left to the owner. |
| 2026-12-25 | Paid comparison, Python | The converted value of the assignment variant was answered as text at 0.70 while JavaScript and TypeScript, whose requests name the read, were right. `request_values` now names the read in every language. |
| 2026-12-25 | Independent review of slices 1 and 2 | The JavaScript literal rule could hide a reachable operation: removed, recorded above. The JavaScript call path is kept on the flow, as in Python. |
| 2026-12-25 | Owner | Wire version bump and golden refresh approved. Slice 2 is `evidence-v9`; only request digests, the version and the values derived from them changed. |
| 2026-12-25 | First pass on slice 1 after the rebase | A query in a callback inside a helper lost its text reading, and a helper called in such a callback got the input of the wrong call. Each JavaScript record now gets its path when it is made, as in Python. Slice table, limits and the order of a revert added. |
| 2026-12-25 | First pass on slice 2 after the rebase | `request_values` could hold a conversion, a check or a joined text that is written after the read. The name now goes by what a step is, not by where it begins. The operation's file is last also when it holds a call of the path. |
| 2026-12-25 | Second pass on slice 2 | `getlist` is no longer listed as a read. The scanner records it as one only for a container that it does not know by name, so the rule was not true for `request.args.getlist('ids')`. Such a value is named by its container. |
| 2026-12-25 | Rework to the architecture rules on `stage` | Slice 1 names its owners and what PHP and Java do. Followed Python methods of `stage` keep a record per call path. |
| 2026-12-25 | Rework to the architecture rules on `stage` | Slice 2 names the one builder of the request, the record fields that it reads and what a PHP request holds. |
