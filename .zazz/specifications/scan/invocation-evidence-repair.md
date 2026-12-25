# Give each invocation its own question, with the code it depends on

## Capability

For every reachable pair of an invocation and an operation, the decision model gets one SQL text question whose text and supplied source identify the caller, its input, the conversion or check on that input, the helper, the receiver and the operation, and hold no unrelated function. The [measurement](../../evaluation/invocation-evidence.md) is the baseline: 44 questions identify 33 of 45 pairs, and a padded helper file brings up to 173 unused functions.

This contract follows the [measurement contract](invocation-evidence.md). Its tests are the oracle and stay fixed: a repaired defect makes its known discrepancy fail, and only then is that discrepancy deleted.

## Required reading

[Design principles](../../standards/design-principles.md), [request standard](../../standards/decision-model-requests.md), [scan design](../../standards/scan-design.md#go-establishes-facts-the-model-judges), [measurement results](../../evaluation/invocation-evidence.md), [Language Adapters](../../proposals/language-adapters.md#where-the-border-is).

## The five questions

1. **Pattern.** One function of the project is reached more than once from one entry, or holds more than one operation. Each way to reach an operation is its own question.
2. **Rule.** A record is one operation reached through one sequence of calls. Three cases: two calls in one handler, in either order; two handlers; one caller that a literal argument keeps from the second operation.
3. **Languages.** The rule is the same. Python and JavaScript each drop it in their own code, so each module gets one correction. No new Language Adapter: the source selection asks the two syntax tables that exist (`BindingForms`, and the grammar's top-level statements).
4. **Simplest version.** Slice 1 alone. It loses the Python question's target (both questions would read `request.args`) and leaves unrelated source in.
5. **Failure.** A missed call path gives fewer questions, which the strict measurement shows. A selection that cannot read a file falls back to today's excerpt, never to less.

## Slices

Three stacked drafts. Each has its own acceptance and can be reverted alone.

### Slice 1 · A record per call path (`fable-invocation-identity`)

- `CandidateUse.CallPath` holds the calls on the way from the handler to the operation, outermost first. Each module states it in its own way and `analysis.SameCallPath` compares two of them. It is the one meaning of a call path. It is not saved (see the owner decision below).
- `langpy`: the flow keeps the open calls in `path` and `addUse` copies them to every record. `sqlTextRecorded` counts a record as this call's only when its call path is the same. The saved context cannot serve: it also keeps the calls that have returned.
- `langjs`: `callPath` reads the `helper_call` evidence of a context, which holds the open calls only. The text reading that `sqlTextTwin` and `sqlTextRecord` keep for a record is stored and read by the record's ID and call path.
- `langjs`: a helper parameter that the call binds to a literal `true` or `false`, and that the helper does not write, decides an `if` on that parameter or its negation. The branch that cannot run is not followed. Anything else stays a may-path.
- No saved field, no request text and no golden changes. Reports of programs with two such calls gain or correct a record; that is the repair.

**Owner decision: save the call path.** A saved Python report still cannot tell which of two calls a record belongs to, so the 64-program comparison lists `2.ambiguous` for A1b. Saving `call_path` is a schema change that touches golden reports.

Acceptance: the strict measurement passes A1b, its reversal and the variant in JavaScript and TypeScript, and B2a in both. Python records two SQL uses with the right input each (the question stays ambiguous until slice 2). Unit tests at each owner: a second call in one handler, a helper two calls deep, the reversed order, and for the literal: `true`, `false`, a non-literal and a reassigned parameter. The 64 originals and 17 variants keep their saved relationships except where a row was wrong before.

### Slice 2 · The question names its invocation (`fable-invocation-request`)

The SQL text request gains, in `judge/sql_text_operation.go` only:

- `reached_through`: the calls of `CallPath`, each with file, line and text. Left out when the operation is in the handler itself or when no supplied excerpt holds a call: the request never names code it does not show.
- Two calls on one line differ by their text. Two calls with the same text on one line get one question; that limit is recorded.
- One sentence in the task says that only this path is the question.
- Excerpts are ordered along the path: the handler's file first, the operation's file last.

This is a change of request content. By the [request standard](../../standards/decision-model-requests.md#keep-proven-facts-in-the-record) it needs a new wire version and a paid measurement of the records that receive it. The fields are places in the supplied source, not conclusions. **Owner decision:** the wire version is pinned in four fixture files and the Agent module, so the bump is left for the owner and this draft does not merge without it.

Acceptance: strict measurement passes all 18 programs. A reviewer who sees only one decoded request names the pair.

### Slice 3 · Source by relevance (`fable-invocation-focus`)

`parse.RelevantSource` replaces the size rule for Python, JavaScript and TypeScript records (PHP keeps `SQLTextExcerpt`):

- For a place in a file, take the top-level statement that holds it. Enclosing conditions stay.
- For each name that statement reads, take the top-level statement of each file-level binding of that name (`Bindings.All`), and repeat for those. A name bound more than once brings every binding: the ambiguity is shown, not resolved. A name that is a parameter of the statement brings nothing.
- Places: the operation, the handler, each call of the path, each function the values pass through and each dependency source.
- Limits: a statement over 16,000 bytes, a file that did not parse, or more than 64 statements for one record fall back to `SQLTextExcerpt` for that place. Nothing is dropped silently.

This changes saved `source_excerpt` evidence, so golden reports that hold one change. **Owner decision:** no golden is refreshed in the unattended run; the draft lists each golden that differs and why.

Acceptance: the six padded copies show zero unused functions and no missing fact. The dropped-definition mutation still fails. Local import shadowing shows both bindings. Unit tests in `parse` with Python, JavaScript and TypeScript grammars: receiver two bindings deep, a name bound twice, a parameter that shadows a file-level name, a place outside any function, and each limit.

## Out of scope

PHP and Java. Families other than SQL text. The call-argument pilot. #636. Prompt wording of the two closed questions. A new saved field.

## Verification

```sh
go test -count=1 -run '^TestInvocation' ./scan/internal/judge
ZAZZLES_INVOCATION_STRICT=1 go test -count=1 -v -run '^TestInvocationRequest(s|Focus)$' ./scan/internal/judge
go test -count=1 ./scan/... 
go vet ./scan/...
go test -count=1 ./tools/docguard && go run ./tools/mdlint -base scan-astra-modules
```

## Paid evaluation

After slices 1 to 3 pass offline and the decoded requests are reviewed, the lead may compare baseline and candidate on `gemini-decision-1` under the [ledger rules](invocation-evidence.md#conditional-paid-evaluation). Expected answers are fixed before the first send in the evaluation page.

## Change log

| Date | Source | Decision |
| --- | --- | --- |
| 2026-12-25 | Lead, from the measurement | Three slices. Identity in each module, request and selection shared. Wire version and golden changes left to the owner. |
