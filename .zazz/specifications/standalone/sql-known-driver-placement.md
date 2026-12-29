# Ask twice before a decision on constructed SQL with a known driver

[Specification index](../index.md) · [Specification 21](../scan/detection-generalization/21-sql-text-records.md) · [How a status is decided](../../architecture/decisions.md)

**State:** draft in review. Not built. The owner allowed the specification and paid validation runs on 2026-12-28.
Implementation needs a new word from the owner.

## Owner decisions, 2026-12-28

- Invariant 2 of specification 21 ("a record a contract makes today keeps its record and its request byte for byte") may
  change, if judged scans lose no correct finding.
- The records selected here may get new ids.
- The algorithm for the place of a value in the statement belongs to this specification.
- Paid runs with `gemini-decision-1` may validate the approach.

## Capability

When request data is written into the text of a SQL statement and the scanner knows the driver, a Confirmed or
Protected answer is checked with the general SQL question. The scanner tells the model where a value stands in the statement
only when that is true for every text that can reach the call.

## Problem

A call with SQL text gets one of two requests today.

| | No contract for the driver | A contract, "known driver" |
|---|---|---|
| Place of each value in the statement | sent (`statement_shape`) | not sent |
| Question | `sql-text-operation-v1`: can a request change the statement | the contract question |
| What it says of escaping | an escaped value inside quotes is data | "remains a construction finding" (`php.md`) |

So safe code with a known driver can be Confirmed, as here, where the `if` ends the proof that the PHP reader has for
straight-line code:

```php
$city = mysqli_real_escape_string($link, $_POST["city"]);
if (trim($city) === "") { exit; }
mysqli_query($link, "SELECT a FROM shops WHERE city = '$city'");
```

The place that is sent today can also be false. Offline at `fb85dfe7b`, unknown driver:

| Program | The scanner says | True |
|---|---|---|
| One branch builds the text with the value outside quotes, the later one inside. PHP, Python, JavaScript | inside a single-quoted literal | one path is outside quotes |
| `/* don't cache */` stands before an unquoted value. PHP, Python, JavaScript | inside a single-quoted literal | outside quotes |
| PHP: `$q = str_replace("'", "", $q)` after the text is built | inside a single-quoted literal | the quotes are gone |
| PHP: `"SELECT a FROM shops WHERE city = \"$v\""` | three values, all outside quotes | one value inside double quotes |

## What was measured

All runs used the unmodified scanner at `fb85dfe7b` and `gemini-decision-1`. Each program exists twice, with a known driver and
with one that has no contract. The code is otherwise the same, except for the escape function of the database. The second twin shows
what the general question answers. Two namings each, in PHP, Python and JavaScript. No program comes from a sample application.

**Two designs were compared.** *Replace:* a known driver gets the general question instead of the contract question. *Ask twice:*
the rule below. The rule and its pass condition were written down after rounds 1 to 3 and before round 4, which has new shapes.

| Distinct program pairs | Rounds 1 and 2 | Round 4 | Replace | Ask twice |
|---|---:|---:|---|---|
| Weak and Confirmed today | 57 | 38 | 9 lost to Review | 0 lost |
| Weak and Protected today | 3 | 0 | 3 corrected | 3 corrected |
| Safe and Confirmed today | 10 | 9 | 19 corrected | 8 corrected |
| Safe and Protected today | 12 | 6 | 2 fall to Review | 0 fall to Review |

- *Replace* loses one shape again and again: a PHP check that reports a bad value but does not stop the request, with
  the value inside quotes. The answer is `data_only` at 0.51 to 0.80. The question already says that such a check does not count.
- A sentence in the source that states the path as a fact ("when this check fails, execution continues") did not help: 3 of 8
  Confirmed with it, 3 of 8 without it.
- Two JavaScript pairs are not counted, because the twin without a contract got no general question.
- The false place did not turn an answer in the two-branch programs. All were Confirmed, at 0.69 to 0.94.

**Limits.** The twin stands in for the second question. The real second request of a known driver was not sent. One
model, small programs, and answers that were equal in three repeats. This supports the design and does not replace the acceptance.

## Part 1: a place that is stated is true

One shared rule in `scan/internal/parse`, for every language and with and without a driver contract.

**Algorithm.**

1. Start at the statement argument of the call and go back through the assignments, branches and helpers that the reader already
   follows. Collect each version of the text that can reach the call.
2. A version is a list of parts. A part is literal text or a value. A value is anything that is not literal text.
3. If a step cannot be followed, state no place. That is: a call that changes the finished text, a text that grows in a loop, a part of
   the statement written by code that was not read, or the limit of the work budget. A value itself may be unread, because its place does not
   depend on its content.
4. Read the versions as SQL from left to right, with these states: outside, single quotes, double quotes, backquotes, line
   comment, block comment. A quote in a comment opens nothing. An escape of the programming language is decoded first. A backslash inside a
   quoted literal still gives no place, because databases differ.
5. When all versions are the same text with the same values, state the place of each value. Otherwise state none.

A value written by the application itself, such as a condition that is put together elsewhere, can hold a quote and move
every later place. So a value that does not come from a request or from storage and was not read ends the statement of
places: no place is given for the record.

Step 5 is strict on purpose. Two versions with the same quotes and another table get no place, and the model reads
the source. A softer comparison needs a measurement first.

A record that loses its place is still sent, with its source. The labels stay: `outside quotes`, `inside a single-quoted literal`,
`inside double quotes`, `inside backquotes`.

## Part 2: ask twice

**Who is asked.** A SQL record with a driver contract that is Confirmed or Protected after its own policy, has a request
value in the slot `sql_text`, is no tagged template, and has an excerpt that holds the call.

**What is asked.** `sql-text-operation-v1` without a change, as a separate request, with the source and, where part 1 gives one,
the place of each value. The contract request keeps its bytes. The new evidence is left out of it.

**What the second answer does.** It counts only with `operation` = `runs_sql`.

| Today | Second answer | Result |
|---|---|---|
| Confirmed | `data_only` at 0.95 or more, and no stored value in the text | Review |
| Confirmed | anything else | Confirmed |
| Protected | `data_only` | Protected |
| Protected | `statement_text`, `name` or `cannot_tell` | Review |

- The second answer never makes a finding and never makes Protected. So invariant 3 of specification 21 is not touched.
- 0.95 is the Protected floor that exists. It was not chosen from these answers.
- The question asks about the request only. A stored value in the text therefore keeps a Confirmed record as it is.
- If the second request cannot be built or fails, the first result stays and the record says that there was no second answer.
- The reason of a changed record names both answers.

**Where it is saved.** As an entry of `assessment.resolutions`, the form that extra questions use today, with its
question version, answer and probability. The policy result stays derivable from the saved answers.

**Cost.** One more request for each selected record. In the eight samples that is at most 57 (46 Confirmed, 11 Protected).

## What changes

| Part | Change |
|---|---|
| `scan/internal/parse` and the SQL text readers of `langphp`, `langpy`, `langjs`, `langjava` | Part 1. Java where its reader has the same defect |
| Driver contract recorders in `langphp`, `langpy`, `langjs` | Attach the source and the place with the existing functions |
| `scan/internal/judge` | The second request and the table above, after the family policy, as the function-origin question works today. New evidence is left out of the contract request |
| Saved readers that check `resolutions`: `scan/internal/analysis` (`claims.go`, `saved_evidence.go`) and `agent/internal/codescan` | Know the new entry and derive the same result. The Agent keeps its own copy of the table, because it cannot import `scan/internal`. A shared fixture holds both to the same results |
| Documents | Specification 21 (invariant 2 and D-6, with a link here), `decisions.md`, `query-judgment.md`, `analysis-packs.md`, the database injection guide, the SQL capability guide |

The builder states in the pull request whether [the rules for requests](../../standards/decision-model-requests.md) need a new wire or evidence version, and why.

**No conditional on a language.** The rule reads the kind of contract, the status, the slot and the origin of a value. Fields that
only one language writes, such as the operand proofs of PHP, take no part in the selection. Tagged templates exist in JavaScript only. They are left
out because their placement depends on the tag function, which specification 21 judges by its own rule (D-8). The exclusion reads the record's
`template_tag` mark and not the language.

## Out of scope

- A new question, answer or sentence, and another floor.
- More forms of escaping or digit checks as proof in Go. An earlier attempt met 89 unsound forms.
- Records in Review. In round 4 two weak Python programs with a known driver were not sent at all, because a call on the
  value was not followed, while the general question confirmed their twins at 1.00. That is a gap of its own.
- NoSQL, bound parameters and records with stored values only.

## Five design questions

1. **Pattern.** Request data is written into the text of a statement, and what makes it safe depends on its place.
2. **Rule.** Two questions must not contradict each other before a record is decided. Three cases: escaped inside
   quotes behind a branch; a digit check that does not stop; escaped outside quotes.
3. **Languages.** One rule and one policy. The readers supply source and text, as they do today for unknown drivers.
4. **Simplest version.** Replacing the question has fewer steps, and lost 9 of 95 weak programs.
5. **Failure.** Without a second answer the first result stays, and the record says so. A test counts such records per language.

## Tests

Other names and tables than the samples. Each shape in PHP, Python and JavaScript where the language has it.

| Part | Shape | Expected |
|---|---|---|
| 1 | The four rows of the problem table | none, `outside quotes`, none, `inside double quotes` |
| 1 | Text grows in a loop; an unread application value before the request value; an unread helper returns the text | no place |
| 1 | One text through two branches that change something else; prepare and execute; `sprintf`; heredoc; helper parameter | the true place, or none |
| 1 | Escaped value inside backquotes | `inside backquotes` |
| 2 | Each row of the result table, with stubbed answers at 0.94 and 0.95 | as in the table |
| 2 | Stored value beside a request value, second answer `data_only` at 0.99 | Confirmed stays |
| 2 | Second answer `not_database_operation`, second request too large, request fails | first result stays, and the record says so |
| 2 | Bound only, stored only, tagged template, Review, unknown driver | no second request |
| 2 | Contract request of every record | bytes equal to the base |
| 2 | Save, reload, replay, HTML, SARIF and Agent import of a changed and an unchanged record | no error, same result |

Existing tests stay. The builder lists each pinned test or golden that must change, with its difference, and the owner agrees before it
is refreshed. The [reason for that rule](../../standards/testing.md#protect-existing-tests-during-a-repair) applies.

## Acceptance

The eight samples are juice-shop, oss-oopssec-store, dvwa, vuln-symfony, vuln-nextjs, ThreatByte, vulnapp-python and
vuln-django-play-plus, at the revisions of [the comparison](../../../docs/scan/scanner-comparison.md). The last one is scanned from its source export.

**Part 1, first pull request**

1. Its test rows pass and the four rows of the problem table fail before the change. `go test ./scan/...` passes.
2. Offline on the eight samples: each changed place is listed with the versions of the text. No other request changes.
3. A judged probe of the shapes of part 1, three spellings each, before and after: no weak program that was Confirmed is lost.
4. Each sample with a changed request is judged before and after. No correct finding is lost.

**Part 2, second pull request, after part 1 is merged**

1. Its test rows pass. `go test ./scan/... ./agent/...` passes.
2. Offline on the eight samples: number and order of records, gaps and blockers are equal to the base. Only selected
   records have new ids. They are compared by operation, entry and dependencies.
3. A judged probe with the real second request: at least the shapes measured above and ten new ones. No weak program that is
   Confirmed today becomes Review, and no weak program is Protected.
4. Judged scans of the eight samples before and after, on the same source. Every moved record is listed with both answers, their
   probabilities and its direction.
5. A separate evaluator reports totals. **No correct finding is lost**, and false positives do not rise. If one is lost, the change does not
   ship and the owner gets the list. Neither the floor nor the selection is adjusted to a sample.

## Separation

Builders and reviewers do not open answer keys, `.zazz/evaluation/`, `docs/samples/`, the evaluator's folder or
`sql-request-without-contract.md`, which labels places of a sample.

## Risks

- The real second request can answer otherwise than the twin. Part 2, criterion 3 shows it before the samples.
- The gain can be small: 8 of 19 in the probe. That is the price of losing none.
- A correct Protected can become Review. None did in 18 programs.
- Another model needs its own measurement. In specification 21 gpt-6-luna never reached 0.95, so for it the rule would lower no Confirmed record.
