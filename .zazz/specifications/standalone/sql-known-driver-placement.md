# Judge constructed SQL the same way with and without a known driver

[Specification index](../index.md) · [Specification 21](../scan/detection-generalization/21-sql-text-records.md) · [How a status is decided](../../architecture/decisions.md)

**State:** draft, corrected after one independent review. Not built. The owner allowed the specification only
(2026-12-28). Implementation needs a new word from the owner.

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
the general one (its decision D-6). The placement was added after that. The same specification then measured, on Gemini:

- escaped outside quotes: 8 of 8 Confirmed, seven text records and one contract record;
- escaped inside quotes: 0 of 7 Confirmed. All seven were Review, none Protected.

That set is small and covers one model, so it does not carry this change alone. The acceptance below measures it again.
For safe code of this kind Review is the expected result, not Protected.

## Order of work

Two parts, each with its own pull request. Part 2 starts only when part 1 is merged.

### Part 1: a placement that is stated is true

The placement can be wrong today. Offline at `fb85dfe7b`, with an unknown driver:

| Program | The scanner says | True |
|---|---|---|
| One branch builds the text with the value outside quotes, the other inside. PHP, Python, JavaScript | inside a single-quoted literal | one path is outside quotes |
| PHP: `$q = str_replace("'", "", $q)` after the text is built | inside a single-quoted literal | the quotes are gone |
| PHP: `"SELECT a FROM shops WHERE city = \"$v\""` | three values, all outside quotes | one value inside a double-quoted literal |

**Rule.** The scanner states a placement only when it holds for every text that can reach the call. With another
assignment on some path, a later change of the text, or a piece it cannot read, it states none. An escape sequence in a
string literal is text, not a value.

This is a defect of the shared placement and of its three readers. It changes requests of unknown drivers, so they are measured in this part.
A record that loses its placement is still sent, with its source.

### Part 2: one question for constructed SQL

A record is judged with `sql-text-operation-v1` when it has the general contract `sql-text-v1`, as today, or when all of
these hold:

1. a value of this request, not only a stored one, is in the slot `sql_text`;
2. the record has the placement of the statement text, under the rule of part 1;
3. no operand of the record has a proof, in full or in part;
4. it is not a tagged template;
5. an excerpt that is sent holds the call;
6. the text is a SQL statement by the shared statement test, not a fragment or another query language.

**Proofs** are the codes `escaped_in_quoted_literal`, `integer_conversion_result`, `digit_pattern_value`,
`hash_hex_result`, `native_hash_hex` and `sql_literal_quote_doubling`, and the evidence role `sql_all_inputs_hex`. They stand in one
shared table that the selection reads. A test fails when a recorder writes a proof that the table does not have.

Every other record keeps its request byte for byte: a value that is only bound or only stored, a statement without
request data, a fragment, a tagged template, a record with a proof.

The rule reads facts of the record. It names no language, driver, library, method or function. One shared function
evaluates it. The recorders call it before they attach anything, because the contract request sends all context, and an
attached excerpt would change a request that was not selected. The judge and the saved readers use the same function.

## What changes in part 2

| Part | Change |
|---|---|
| Shared selection | The rule above replaces the test on the contract id, in `judge` and its consumers |
| Recorders of driver contracts in `langphp`, `langpy`, `langjs` | Supply placement and source excerpts with the existing functions when the rule selects the record |
| Policy `applySQLTextPolicy` | Two guards, below |
| Saved readers: `savedInjectionControls` in `scan/internal/analysis/saved_protection.go`, `injectionProof` in `agent/internal/codescan/wire_protection.go` | Accept a SQL driver contract with this protocol. Today they reject such a Protected record, and the output of the scan is incomplete |
| `scan/internal/report` | Advice follows the question that was asked, not the contract id |
| Specification 21, the database injection guide, `decisions.md` | State the new rule |

**Guards in the policy.**

- A stored value in `sql_text` bars Protected, also beside a request value. The question asks about the request only.
  Without this, `data_only` for a safe request value makes a record Protected although a raw stored value is in the text.
- For a verified driver, `not_database_operation` gives Review, not "not applicable". The scanner has
  established that the call is a database call.

The other rules of the policy stay. A gap in the flow no longer keeps a selected record from being sent, but bars
Protected. Protected needs `data_only` at 0.95 and no gap.

The saved contract (`api_model`), the order of records, dependencies, gaps and blockers stay. No question, answer, sentence or limit is new.
Java has no driver contract for SQL. Only part 1 can touch it, and only where its reader has the same defect.

No conditional on a language is planned in shared code. A builder who needs one stops and changes this contract first.

## Open owner decision

**May the selected records get new ids?** The id of a record covers its context, and the excerpts are context. Decision D-4 of
specification 21 accepted new ids for other records. *Proposed:* yes. Selected records are compared by operation,
entry and dependencies. Otherwise the excerpts need a place outside the context, which is a new saved field.

## Out of scope

- More forms of escaping or digit checks as proof in Go. An earlier attempt met 89 unsound forms.
- The sentences about escaping and type checks in the language guidelines. Other records still get them.
- Fragments and other query languages of a known driver, such as DQL.
- The Protected floor, bound parameters, stored values, NoSQL and tagged templates.

## Five design questions

1. **Pattern.** Request data is written into the text of a statement, and what makes it safe depends on its place.
2. **Rule.** Same facts, same question. Three cases: escaped inside quotes behind a branch; digits only inside
   quotes in a nested block; escaped outside quotes, which stays Confirmed.
3. **Languages.** The selection, the placement rule and the policy are shared. The PHP, Python and JavaScript recorders
   supply the same two facts.
4. **Simplest version.** Change the test in the judge alone. It is not enough, because a contract record has no placement.
5. **Failure.** A record without placement or excerpt stays on the contract request. A test counts such records per
   language, so the loss is seen.

## Tests

New tests use other names and tables than the sample applications.

| Shape | Expected |
|---|---|
| Part 1: two branches with different quotes; text changed after it is built; escaped double quotes | no placement, no placement, one value inside a double-quoted literal |
| Weak: escaped, outside quotes, also in `LIMIT` and `ORDER BY` | general request, `outside quotes` |
| Weak: escaped, inside backquotes | general request, never `inside a quoted literal` |
| Weak: escaped inside quotes, then the escape is undone | general request, both calls in the source |
| Weak: an escape for another engine | general request, the escape in the source |
| Weak: a digit check that only prints | general request, the check in the source |
| Safe: escape, branch, query | general request, inside a quoted literal |
| Safe: digit branch around the query | the same |
| Safe: escape, then HTML encoding, query | the same |
| Near miss: one value escaped, one raw | both placements |
| Near miss: a digit pattern without anchors | general request |
| Mixed: a raw stored value beside a safe request value | never Protected |
| Construction: text through a helper parameter, prepare and execute of built text, `sprintf`, heredoc | a true placement or none |
| Kept: bound only, stored only, full or partial proof, tagged template, fragment, no request data | request bytes equal to the base |

Each shape runs for a known driver in PHP, Python and JavaScript where the language has it, beside its twin with an
unknown driver. For the same stubbed answers the placement, question and policy result are the same, apart from
`not_database_operation`.

**Pinned tests.** A trial for PHP changed `TestEscapeFactSentences`, `TestArchitectureBaseline`,
`TestOperationFunctionParity/php` and `TestStrategyCapture/php`. Python and JavaScript can add more. The builder lists each
one with its difference, and the owner agrees before a golden is refreshed.

## Acceptance

**Part 1**

1. The rows of part 1 pass and fail before the change. `go test ./scan/...` passes.
2. Offline on all eight samples: only placements that break the rule change, and each is listed.
3. The samples with a changed request are judged before and after. No correct finding is lost.

**Part 2**

1. The tests above pass and fail before the change where behavior changes. `go test ./scan/... ./agent/...` passes.
2. A Protected record of a known driver is saved, reloaded, replayed, written as HTML and SARIF and imported by Agent without an error.
3. Offline on all eight samples: the number and order of records, gaps and blockers are equal to the base. The list of records that
   change request is complete. Every other request has equal bytes and every other record its id.
4. No selected record exceeds the 64 KB limit of a request where its contract request was sent.
5. A judged probe of the shapes, three spellings each, before the samples. No weak, near-miss or mixed program is
   Protected. No weak program that the base confirms is lost.
6. Judged scans of the eight samples with `gemini-decision-1`, before and after, on the same source. Every moved record is
   listed with both answers, their probabilities and its direction. The Django sample is scanned from its source export.
7. A separate evaluator reports totals. **No correct finding is lost**, and false positives do not rise. If one is lost the
   change does not ship, and the owner gets the list. The rule is not narrowed to the records of a sample.

**Stop and ask** when a recorder in Python or JavaScript cannot supply the placement without a second reading of the text,
or when a judged result needs a new question or sentence.

## Separation

Builders and reviewers do not open answer keys, `.zazz/evaluation/`, `docs/samples/`, the evaluator's folder or
`sql-request-without-contract.md`, which labels places of a sample.

## Risks

- A model reads an escape as enough outside quotes. The weak shapes and the samples test it.
- Only Gemini is measured. In specification 21 another model, gpt-6-luna, confirmed 7 of 8 weak values and one safe value.
- A blocked record is now sent and can be Confirmed wrongly. Acceptance 6 and 7 of part 2 show it.
- More records become Review than Protected. That is accepted: a wrong Protected is worse.
