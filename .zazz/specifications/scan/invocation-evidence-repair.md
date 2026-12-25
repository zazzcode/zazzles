# Give each invocation its own question, with the code it depends on

## Capability

For every reachable pair of an invocation and an operation, the decision model gets one SQL text question whose text and supplied source identify the caller, its input, the conversion or check on that input, the helper, the receiver and the operation, and hold no unrelated function. The [measurement](../../evaluation/invocation-evidence.md) is the baseline: 44 questions identify 33 of 45 pairs, and a padded helper file brings up to 173 unused functions.

This contract follows the [measurement contract](invocation-evidence.md). Its tests are the oracle and stay fixed: a repaired defect makes its known discrepancy fail, and only then is that discrepancy deleted.

## Required reading

[Design principles](../../standards/design-principles.md), [request standard](../../standards/decision-model-requests.md), [scan design](../../standards/scan-design.md#go-establishes-facts-the-model-judges), [measurement results](../../evaluation/invocation-evidence.md), [Language Adapters](../../proposals/language-adapters.md#where-the-border-is).

## The five questions

1. **Pattern.** One function of the project is reached more than once from one entry, or holds more than one operation. Each way to reach an operation is its own question.
2. **Rule.** A record is one operation reached through one sequence of calls. Three cases: two calls in one handler, in either order; two handlers; two calls two functions deep.
3. **Languages.** The rule is the same. Python and JavaScript each drop it in their own code, so each module gets one correction. No new Language Adapter: the source selection asks the two syntax tables that exist (`BindingForms`, and the grammar's top-level statements).
4. **Simplest version.** Slice 1 alone. It loses the Python question's target (both questions would read `request.args`) and leaves unrelated source in.
5. **Failure.** A missed call path gives fewer questions, which the strict measurement shows. A selection that cannot read a file falls back to today's excerpt, never to less.

## Slices

Three stacked drafts. Each has its own acceptance and can be reverted alone.

### Slice 1 · A record per call path (`fable-invocation-identity`)

- `CandidateUse.CallPath` holds the calls on the way from the handler to the operation, outermost first. Each module states it in its own way and `analysis.SameCallPath` compares two of them. It is the one meaning of a call path. It is not saved (see the owner decision below).
- `langpy`: the flow keeps the open calls in `path` and `addUse` copies them to every record. `sqlTextRecorded` counts a record as this call's only when its call path is the same. The saved context cannot serve: it also keeps the calls that have returned.
- `langjs`: the flow keeps the open calls in `path`, set where a function of the project is entered, and each record gets the path of the flow that made it when that function returns. The text reading that `sqlTextTwin` and `sqlTextRecord` keep for a record is stored and read by the record's ID and call path. The context cannot serve here either: a callback that is an entry of its own copies the calls around it.
- No saved field, no request text and no golden changes. Reports of programs with two such calls gain or correct a record; that is the repair.

**Owner decision: save the call path.** A saved Python report still cannot tell which of two calls a record belongs to, so the 64-program comparison of the Language Modules drafts, which this stack does not hold, lists `2.ambiguous` for A1b. Saving `call_path` is a schema change that touches golden reports.

Acceptance: the strict measurement passes A1b, its reversal and the variant in JavaScript and TypeScript. Python records two SQL uses with the right input each (the question stays ambiguous until slice 2). Unit tests at each owner: a second call in one handler, a helper two calls deep, the reversed order. The 64 originals and 17 variants of those drafts kept their saved relationships except where a row was wrong before; this was checked before the rebase onto `stage`.

### Slice 2 · The question names its invocation (`fable-invocation-request`)

The SQL text request gains, in `judge/sql_text_operation.go` only:

- `reached_through`: the calls of `CallPath`, each with file, line and text. Left out when the operation is in the handler itself or when no supplied excerpt holds a call: the request never names code it does not show.
- Each of `request_values` is the value as the source reads it: the dependency's source, or a longer expression that begins at the same place when the first steps of its path are such expressions (`request.args`, then `request.args.get('shelf')`). Python records the container as the source; JavaScript records the read. A conversion around the read is not part of the name.
- Two calls on one line differ by their text. Two calls with the same text on one line get one question; that limit is recorded.
- One sentence in the task says where the calls are and that another call of the same function is a separate question. It does not claim that the list is complete or that a value passes through each call.
- Excerpts are ordered along the path: the handler's file first, the operation's file last.

This is a change of request content. By the [request standard](../../standards/decision-model-requests.md#keep-proven-facts-in-the-record) it needs a new wire version and a paid measurement of the records that receive it. The fields are places in the supplied source, not conclusions. **Owner decision (approved 2026-12-25, done):** the wire version is `evidence-v9` in the scanner, the Agent module, the run manifest schema and the four judged fixture manifests, and the pinned request digests are refreshed by the tests' own commands. No other request changed, so the shared body of the other families keeps `evidence_version` 8. Both readers accept only the version of their build, as before.

Acceptance: strict measurement passes all 18 programs. A reviewer who sees only one decoded request names the pair.

### Slice 3 · Source by relevance (`fable-invocation-focus`)

`parse.RelevantSource` replaces the size rule for Python, JavaScript and TypeScript records (PHP keeps `SQLTextExcerpt`). It returns the file of a place without what the place cannot depend on. Two kinds of top-level statement are left out, and nothing else:

- a statement that is one function and nothing more, when no statement that stays reads its name. A function that only such a function calls goes with it. A function that is exported, decorated or assigned stays: something outside the file, or the thing it is registered on, can call it. In Python a function that another file of the project imports, by name or with its module, stays too.
- a statement that is another entry and nothing more, when no statement that stays reads a name it binds or writes: a route's handler with its decorators in Python, one call with the handler as an argument in JavaScript. A function, class, condition or chain of calls that holds another entry stays whole.

Everything else at file level stays, read or not: imports, assignments, calls that register or set something, writes through a member, classes. The rule does not decide what such a statement does to the request. Comments between statements go.

- Places: the operation, each call of the path, each dependency source or transfer that no evidence covers, and each piece of context that the request sends. In JavaScript also the middleware and hooks of the route. So the file of the handler is shown by the same rule as the file of the operation.
- When what stays is over 16,000 bytes, or the file has a syntax error, there is no selection. The operation then keeps today's excerpt around it, and `parse.RelevantClosure` adds what the place depends on by name: its top-level statement and, for each name it reads, the statements that bind it at file level. A request is never less than today's.
- `parse.MergeSourceExcerpts` joins blocks of one file that overlap or touch, so no line is sent twice.
- A block carries its text for the model with comment prose blanked, as other evidence does. The files of the handler and of the functions on the way get 16,000 bytes in all; past that a place keeps its own evidence. `RelevantClosure` is limited to 16,000 bytes.
- Each module gives its syntax answers in one place (`sourceFile` in `langpy/modules.go` and `langjs/modules.go`): which node is the name of a value, which place only reads a name, which binding writes a name of an enclosing scope. "One function" comes from the `Functions` of the module's `BindingForms`. Entry places come from the module's routes.

This changes saved `source_excerpt` evidence and the requests built from it. **Owner decision:** no golden is refreshed in the unattended run. These tests pin the old excerpts or request digests and fail: `scan/cli` `TestArchitectureBaseline`, `TestExposureRoundTrip`, `TestRegistrationCapture`, `TestSharedCodeCapture`, `TestStrategyCapture`; `judge` `TestCommandPredecessorRequests`, `TestSQLDiscoveryBaseline`; `langjs` `TestAnalysisGolden`, `TestCheckedEvidenceGolden`; `langpy` `TestPythonInputPredecessorBaseline`. Every other test passes.

Known limits. A function that nothing in its file reads by name and that is still called through `getattr` or a registry keyed by text is left out; the old rule showed it in a file under 16,000 bytes. In JavaScript a function that another file uses stays only when its file exports it in a statement of its own. Another route that changes state this route reads is left out unless a kept statement reads a name it binds. A file whose statements other than functions and routes exceed 16,000 bytes gets no selection. The Express route-chain parity test now compares the two forms with adjacent source blocks counted as one, because one form is one statement and the other is two.

Acceptance: the six padded copies show zero unused functions and no missing fact. The dropped-definition mutation still fails. Unit tests in `parse`, `langpy` and `langjs` (JavaScript and TypeScript): an unread function and the function only it calls left out, a function read by a statement that stays kept, a decorated function kept, a member write kept, another entry left out wherever it stands in the file, a receiver assigned in another function, middleware and a request hook, a class method, and the size limit with its fallback.

## Tried and dropped

**A literal argument that decides a branch (JavaScript, TypeScript).** In B2a the second caller passes `false` and the operation under `if (includeExtra)` is still asked about. Not following the branch was built and removed after review:

- Without more, the search for functions that nothing calls reads the operation again on its own and sends a larger question that names no caller.
- Marking the operation as read hides a real one: `read(value, false)` that calls `read(value, true)`, and a second call that the flow does not follow, such as `inventory.call(null, value, true)`, end with no record and no gap.

The assumption it disproved: that an entry's flow is the only reader of an operation. The pair stays a known discrepancy. A next attempt belongs in that search, or in a closed answer that lets the model say the operation is not reached on the stated path.

**Selecting only what a place reads by name (slice 3, first form).** The source of a record was the statement of each place plus, transitively, the statements that bind the names it reads. It cut the excerpts of 224 fixture records from 345,912 to about 75,000 bytes and passed the measurement. Three reviews each found ordinary code that decides the answer and that no name leads to: middleware and request hooks, a function registered on another object than the route's, a write through a member (`app.locals.db = …`, `ALLOWED.add(…)`), `from x import *`. Each repair added a form to follow. The assumption it disproved: that what an operation depends on can be listed. The rule now removes only what is known not to matter. The name-following selection stays as the addition for a file that is too large.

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
| 2026-12-25 | Lead, from the measurement | Three slices. Identity in each module, request and selection shared. Wire version and golden changes left to the owner. |
| 2026-12-25 | Paid comparison, Python | The converted value of the assignment variant was answered as text at 0.70 while JavaScript and TypeScript, whose requests name the read, were right. `request_values` now names the read in every language. |
| 2026-12-25 | Slice 3 comparison on the repository fixtures | The first selection lost same-file middleware, a request hook and a receiver assigned in another function, which the whole-file excerpt showed by accident. Added as places, peers and outer writes. 224 SQL text records: excerpt bytes 345,912 to about 75,000 before these additions. |
| 2026-12-25 | Second independent review of slice 3, with probes | The subtractive rule dropped a statement that holds another entry and more (a start function that sets the receiver, a class with route methods, a condition around a hook), Python functions imported by another file, and sent handler comments unmasked; one record could pass 64 KiB; cost was quadratic in one file. All repaired with tests, except names used only as text. The measured requests did not change by a byte. |
| 2026-12-25 | Independent review of slice 3 | The name-following selection lost code the old excerpt showed and depended on route order. Third round of the same problem: approach changed to leaving out only unread functions and other entries. |
| 2026-12-25 | Independent review of slices 1 and 2 | The JavaScript literal rule could hide a reachable operation: removed, recorded above. The JavaScript call path is kept on the flow, as in Python. |
| 2026-12-25 | Owner | Wire version bump and golden refresh approved. Slice 2 is `evidence-v9`; only request digests, the version and the values derived from them changed. |
