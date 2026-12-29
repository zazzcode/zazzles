# Judge constructed SQL the same way with and without a known driver

[Specification index](../index.md) · [Specification 21](../scan/detection-generalization/21-sql-text-records.md) · [How a status is decided](../../architecture/decisions.md)

**State:** draft for independent review. Not built.

**Owner decision, 2026-12-28.** Invariant 2 of specification 21 ("a record a contract makes today keeps its record and
its request byte for byte") may change for the records selected below. The change ships only if judged scans lose no
correct finding.

## Capability

When request data stands in the text of a SQL statement, the decision model learns where in the statement it stands,
inside a quoted literal or outside quotes, and answers the same question whether or not the scanner knows the driver.

## Problem

A call with SQL text gets one of two requests today.

| | The scanner has no contract for the driver | The scanner has one |
|---|---|---|
| Place of each value in the statement | sent (`statement_shape`) | not sent |
| Question | `sql-text-operation-v1`: can the request change the statement | the contract question |
| What it says of escaping | an escaped value inside quotes is data | "remains a construction finding" (`php.md`) |

So knowing more about a call gives the model less. A value that is escaped for the quotes around it, or that can hold
digits only, can be Confirmed for a known driver. The reader proves some of these (`sqlOperandFacts` in `langphp`), but only in
straight-line code. An ordinary `if` between the escape and the query ends the proof.

```php
$city = mysqli_real_escape_string($link, $_POST["city"]);
if (trim($city) === "") { exit; }
mysqli_query($link, "SELECT a FROM shops WHERE city = '$city'");
```

Offline at `fb85dfe7b` this record has no placement and no fact. Without the `if` it has the fact
`escaped_in_quoted_literal`. With a method of an unknown object it has the placement.

## Why invariant 2 can change

Specification 21 kept the contract request because three records with an escaped value outside quotes were Review under
the general one (its decision D-6). The placement was added after that. The same specification then measured 8 of 8
escaped values outside quotes Confirmed, and 0 of 7 inside quotes. That set was small, so it is measured again here.

## The rule

A record is judged with `sql-text-operation-v1` when it has the general contract `sql-text-v1`, as today, or when all of
these hold:

1. a value of this request, not only a stored one, is in the slot `sql_text`;
2. the reader has the placement of the statement text;
3. the record has no fact that proves the value (the operand facts of `guidelines/facts.go`);
4. it is not a tagged template;
5. an excerpt that is sent holds the call.

Every other record keeps its request byte for byte. That includes a value that is only bound, a value that only comes from storage,
a statement without request data, and a record with a proof.

The rule reads facts of the record. It names no language, driver, library, method or function. The selection has one
owner in `scan/internal/judge`, next to `sqlTextOperation`, and all consumers of that function follow it.

## What changes

| Part | Change |
|---|---|
| `scan/internal/judge` | The rule above replaces the test on the contract id |
| Recorders of driver contracts in `langphp`, `langpy`, `langjs` | Attach the placement and the source excerpts with the existing functions (`parse.SQLTextPlacementEvidence`, `parse.AttachSQLTextSource` or the PHP excerpts) when 1 to 4 hold |
| `scan/internal/report` | The advice that follows `request_control` follows the question that was asked, not the contract id |
| Specification 21, the database injection guide, `decisions.md` | State the new rule |

The saved contract (`api_model`), record ids, order, dependencies, gaps and blockers stay. The policy is the existing
`applySQLTextPolicy`, without a change. Two of its effects are new for the selected records:

- a gap in the flow no longer keeps a record from being sent. It bars Protected;
- Protected needs `data_only` at 0.95 and no gap.

No question, answer, sentence or limit is new. A language package decides nothing: it reads a placement it can already
read. A form that it cannot read keeps the contract request.

Java has no driver contract for SQL and does not change.

## Out of scope

- More forms of escaping or digit checks as proof in Go. An earlier attempt met 89 unsound forms.
- The sentences about escaping and type checks in the language guidelines. Other records still get them.
- The Protected floor, bound parameters, stored values, NoSQL and tagged templates.

## Five design questions

1. **Pattern.** Request data is written into the text of a statement, and what makes it safe depends on its place.
2. **Rule.** Same facts, same question. Three cases: escaped inside quotes behind a branch; digits only inside
   quotes in a nested block; escaped outside quotes, which stays Confirmed.
3. **Languages.** The selection is shared. PHP, Python and JavaScript recorders supply the same two facts.
4. **Simplest version.** Change the test in the judge alone. It is not enough, because a contract record has no placement.
5. **Failure.** A record without placement or excerpt stays on the contract request. A test counts such records per
   language, so the loss is seen.

## Tests

New tests use other names and tables than the sample applications. Existing tests do not change. A pinned request
or golden that must change is listed for the owner before it is refreshed.

| Shape | Expected |
|---|---|
| Weak: escaped, outside quotes | general request, placement `outside quotes` |
| Weak: escaped inside quotes, then the escape is undone | general request, both calls in the source |
| Weak: a digit check that only prints | general request, the check in the source |
| Safe: escape, branch, query | general request, placement inside a quoted literal |
| Safe: digit branch around the query | the same |
| Safe: escape, then HTML encoding, query | the same |
| Near miss: one value escaped, one raw | both placements |
| Near miss: a digit pattern without anchors | general request |
| Kept: bound only, stored only, with a proof, tagged template, no request data | request bytes equal to the base |

Each shape runs for a known driver in PHP, Python and JavaScript where the language has it, beside its twin with an unknown
driver: the placement, question and policy result are the same for the same stubbed answers. For a stubbed
`data_only` with a gap the result is Review.

## Acceptance

1. The tests above pass and fail before the change where behavior changes. `go test ./scan/...` passes.
2. Offline on all eight samples: ids, order and records are equal to the base. The list of records that change request is complete, and
   every other request has equal bytes.
3. A judged probe of the shapes, three spellings each, before the samples. No weak or near-miss program is Protected.
   No weak program that the base confirms is lost.
4. Judged scans of the eight samples with `gemini-decision-1`, before and after, on the same source. Every moved record is listed with
   both answers, their probabilities and its direction. The Django sample is scanned from its source export.
5. A separate evaluator reports totals. **No correct finding is lost**, and false positives do not rise. If one is lost
   the change does not ship, and the owner gets the list. The rule is not narrowed to the records of a sample.

## Separation

Builders and reviewers do not open answer keys, `.zazz/evaluation/`, `docs/samples/`, the evaluator's folder or
`sql-request-without-contract.md`, which labels places of a sample.

## Risks

- A model reads an escape as enough outside quotes. Shape 1 and the samples test it.
- A blocked record is now sent and can be Confirmed wrongly. Acceptance 4 and 5 show it.
- More records become Review than Protected. That is accepted: a wrong Protected is worse.
