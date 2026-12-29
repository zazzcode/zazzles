# State the place of a value in SQL text only when it is true

[Specification index](../index.md) · [Specification 21](../scan/detection-generalization/21-sql-text-records.md) · [How a status is decided](../../architecture/decisions.md)

**State:** draft in review. Not built. The owner allowed the specification and paid validation runs on 2026-12-28.
Implementation needs a new word from the owner.

## Capability

For a call with SQL text and no driver contract, the decision model is told whether each value stands inside a quoted literal
or outside quotes (`statement_shape`). With this change that statement is true or it is not made.

## Problem

Offline at `fb85dfe7b` the scanner states these places:

| Program | The scanner says | True |
|---|---|---|
| One branch builds the text with the value outside quotes, the later one inside. PHP, Python, JavaScript | inside a single-quoted literal | one path is outside quotes |
| `/* don't cache */` stands before an unquoted value. PHP, Python, JavaScript | inside a single-quoted literal | outside quotes |
| PHP: `$q = str_replace("'", "", $q)` after the text is built | inside a single-quoted literal | the quotes are gone |
| `sql.add("SELECT … WHERE street = '" + v)`, then `sql.add("' ORDER BY " + s)`. All four languages, second call | inside a single-quoted literal | outside quotes |
| PHP: `"SELECT a FROM shops WHERE city = \"$v\""` | three values, all outside quotes | one value inside double quotes |

Causes: the readers follow a text through several steps and keep the last assignment in source order, or the older text when a later step is not read. The shared
`SQLTextPlacement` knows no comments. The PHP reader takes an escape sequence for a value.

**A false place costs findings.** The same weak query, an escaped value outside quotes, was judged with `gemini-decision-1` and the
unmodified scanner. Only the SQL comment differs: `/* don't cache */` gives a false place, `/* do not cache */` the true one.
Three namings each.

| Reader | False place | True place |
|---|---|---|
| PHP | 1 of 3 Confirmed, 2 Review (`data_only` 0.56) | 3 of 3 Confirmed, 0.93 to 0.97 |
| Python | 3 of 3 Confirmed, 0.87 to 0.91 | 3 of 3 Confirmed, 0.95 to 0.97 |
| JavaScript | 3 of 3 Confirmed, 0.82 to 0.92 | 3 of 3 Confirmed, 0.93 to 0.97 |

A second run judged 21 programs in each of the three languages, once with a true place and once with none. A backslash inside
a second SQL literal makes today's scanner state no place, and is the only difference.

| | True place | No place |
|---|---|---|
| Weak programs Confirmed, of 36 | 34 | 35 |
| Safe programs Confirmed, of 27 | 0 | 0 |
| Safe programs Protected, of 27 | 13 | 9 |

So a missing place costs little, and a false one can cost a finding. The one weak program that only the true place confirmed is PHP with an escaped
value outside quotes. There the answers fall from above 0.90 to about 0.60 without a place. These are small programs and one model.

## The rule

**A place is stated only when the program writes the whole statement in one expression with one value.** Three reviews found new forms in
which a text that is put together elsewhere gives a false place. This rule does not follow a text at all. Every other record is still
made and sent with its source, without a place, and the model reads the place there.

A *value* is any part of the text that is not a string literal, with all that is done to it inside the expression. The place is that of the value
in the text as written. What the value contains is not part of the statement, as the request says today.

All four conditions hold:

1. **One expression.** The text is one of these two, and nothing else:
   - the SQL text argument of the call itself, written there. An argument inside another call, such as `run(text("…"))`, does not count;
   - the only assignment of a local variable of the function or method that makes the call. The variable is named exactly twice in that function, in
     the assignment and in the call. Names in functions nested in it count. A third mention of any kind gives no place, also a declaration
     without a value or a line that prints it.

   A variable at the top level of a script or module gives no place, because code in another file can change it. Only the argument itself counts there.
2. **A whole statement with one value.** The text is a statement, not a fragment, by the shared statement test (`SQLStatementText`, class
   `statement`). The expression is a concatenation or an interpolation (template string, f-string, PHP string or heredoc) of string
   literals and exactly one value. Two values, a format call, a join, a conditional, a tagged template or
   any other expression as the text give no place.
3. **Literal text before the value,** with the escapes of the programming language decoded.
4. **A reading that databases share.** The text before the value has only these forms that touch quotes:
   - `'`, `"` or a backquote opens, the same character closes, and a doubled one inside is one character;
   - `/* … */` and `-- ` with a space, up to the end of the line, are comments, and a quote in them opens nothing.

   No place when that text has `#`, `[`, `--` without a space, `/*!`, a second `/*` inside a comment, a dollar quote, a quote directly after the letter
   `q`, or a backslash inside a quoted literal. No place when the value stands in a comment.

The text after the value cannot change its place and is not read for it.

Some code writes a local variable without naming it: `include`, `require`, `extract`, `parse_str`, `eval` and `$$name` in PHP, and `eval` in JavaScript.
One of these in the same function gives no place when the text comes from a variable.

The four labels stay: `outside quotes`, `inside a single-quoted literal`, `inside double quotes`, `inside backquotes`.

## What changes

| Part | Change |
|---|---|
| `scan/internal/parse/sql_text.go` | Conditions 2 to 4, once for all languages |
| `langphp` (`sql_text_emit.go`, `sql_text_record.go`, `sql_text_pieces.go`), `langpy` (`sql_text.go`, `sql_named.go`), `langjs` (`sql_text_record.go`, `sql_text_pieces.go`), `langjava` (`sql_text.go`, `values.go`) | Condition 1. The reader hands over the literal parts and the value of that one expression, or nothing |
| Tests and test data of these five packages | The rows below |
| Specification 21, `query-judgment.md`, the database injection guide | When there is no place |

**One pull request**, about 20 counted files, base `stage`, no prerequisite. The shared rule and its four readers belong together.

**What the readers follow today stays.** They still follow constants, helpers and appends to find the record, its values and its source. Only the
place no longer rests on that.

**Requests.** Only records with contract `sql-text-v1` change, and only by the field `statement` and its sentence, which are absent more often.
Wording, questions, answers, policy and floor stay. Record ids stay, because they do not cover this evidence. Invariants 2 and 3 of specification 21
stay. The evidence version stays, because no fact, field or meaning is new and the field can be absent today.

**Gaps.** A missing place adds no gap. Today the Java reader adds `work_limit` when the place is refused, and that would bar Protected.

**Languages.** Shared code has no conditional on a language. Which code writes a variable without naming it is a matter of the syntax of PHP and
JavaScript. It stays in their readers, which then hand over nothing, as every reader does when condition 1 fails.

**Saved reports.** [Scan design](../../standards/scan-design.md) asks that the change regenerates what it changes.

- Pinned captures with a place today: `strategy-capture`, `data-exposure` and `registrations` in `scan/cli/testdata`, and `string-flow` in
  `scan/internal/langjs/testdata`. The builder compares each and regenerates only those that differ, after the owner agrees.
- Published reports with a place today: juice-shop, vulnapp-python and capital. The lead regenerates those that differ, not the builder, who does not
  open that folder. A judged scan of capital is then part of criterion 4.

## Out of scope

- Records with a driver contract. See [what was dropped](#dropped).
- A place for a text with several values, or one that is put together in more than one step. Stating the first value only would need a new sentence in
  the request, and that needs a measurement of its own.
- A new question or sentence.

## Five design questions

1. **Pattern.** A fact about a text is stated although the text was not read completely.
2. **Rule.** One expression, one value. Three cases: a branch, a text changed later, a comment with a quote.
3. **Languages.** Four readers find one expression in their own syntax. One shared reading of SQL.
4. **Simplest version.** State no place at all. It is simpler and can never be false. In the measurement above it left fewer safe programs Protected
   and weakened the PHP answers for an escaped value outside quotes.
5. **Failure.** The record has no `statement_shape`. A test holds the forms that must keep theirs.

## Tests

Other names and tables than the samples. Every shape in PHP, Python and JavaScript, and in Java where its reader reads the form.

| Shape | Expected |
|---|---|
| Two branches; `switch`; conditional or straight append; append in a loop | no place |
| Text changed by a call, by reference or through an alias; printed before the call; a list that is changed and joined | no place |
| Variable of the module that another handler changes; destructuring assignment to the variable | no place |
| Text from a constant, a helper or another file; format call (`%`, `.format`, `sprintf`, `String.format`) | no place |
| Two calls that each add a part of the statement, the second part starts with a closing quote | no place for the second |
| Tagged template (JavaScript); text inside a wrapper call | no place |
| Two values, also when a helper returns the first with its closing quote | no place |
| PHP: `include`, `extract`, `eval` or `$$name` in the function, text in a variable; JavaScript: `eval` | no place |
| Text in a variable at the top level: another file changes it through `$GLOBALS`, or an including file sets it first | no place |
| The variable is changed in a nested function | no place |
| `/* don't cache */`, or `-- don't cache` with a line end, then an unquoted value | `outside quotes` |
| `#`, `[owner's name]`, `/*!`, nested comment, `--` without a space, dollar quote, `q'`, value in a comment, before the value | no place |
| The same forms after the value | the true label |
| PHP `\"$v\"`, and `\n` before the value | `inside double quotes`, and the true label |
| Python `{v!r}` outside quotes | `outside quotes`: the value is the result of the conversion |
| **Must have the true place:** concatenation, template string, f-string, PHP interpolation and heredoc, as the argument, also at the top level, and through one local variable of a function, with the value in each of the four places | the true label |
| Java: `[` before the value | no place, and no new gap |

Existing tests stay. `TestJavaSQLTextLimits` pins the gap that goes away. The builder lists each pinned test or golden that must change, with its difference. The owner agrees before it is
refreshed ([rule](../../standards/testing.md#protect-existing-tests-during-a-repair)).

## Acceptance

The eight samples are juice-shop, oss-oopssec-store, dvwa, vuln-symfony, vuln-nextjs, ThreatByte, vulnapp-python and
vuln-django-play-plus, at the revisions of [the comparison](../../../docs/scan/scanner-comparison.md). The last one is scanned from its source export.

1. The rows above pass, and the five rows of the problem table fail before the change. `go test ./scan/...` passes.
2. Offline on the eight samples: number, order, ids, gaps and blockers of all records are equal to the base. Only `statement_shape` differs. Each place that
   is lost or changed is listed with the condition that caused it.
3. A judged probe, before and after, three spellings each: every weak shape above, an escaped value outside quotes that loses its place because of a
   second value, a helper and an append, and a safe twin with the value escaped inside quotes. No weak program that is Confirmed before is lost, none is
   Protected, and no safe twin that was not Confirmed becomes Confirmed.
4. Each sample with a changed request is judged before and after with `gemini-decision-1`. Every moved record is listed with its
   direction. No correct finding is lost, and a separate evaluator reports the totals.

None of the eight samples is a Java project, so criterion 1 alone covers Java.

If criterion 3 or 4 fails because a true place is lost, the work stops and the owner decides. The rule does not get one more form.

Builders and reviewers do not open answer keys, `.zazz/evaluation/`, `docs/samples/`, the evaluator's folder or
`sql-request-without-contract.md`, which labels places of a sample.

## Risks

- Many true places are lost: every text with several values, from more than one step, or in a variable at the top level, which is common in PHP pages. In the fresh run of the eight samples 15 of the 53 records
  with a place have several values. How many more lose it by condition 1 is not known before criterion 2.
- PHP is the weak point, because its answers for an escaped value outside quotes depend on the place most. Criterion 3 measures it.
- A call that receives a whole statement is taken to receive it from its start. A program that sends an open quote in an earlier call is read wrongly.
- A database can read a listed form in its own way. Then the label is wrong for that database only.

## Dropped

The first drafts of this specification also changed how SQL with a **known driver** is judged. The owner cut that on 2026-12-28. Each program was
judged with a known driver and as a twin with an unknown one, which shows what the general question answers. Counts are distinct program pairs, in PHP,
Python and JavaScript.

| Known driver, as assessed today | Replace the question | Ask twice, lower only at 0.95 |
|---|---|---|
| 95 weak, Confirmed | 9 lost to Review | 0 lost |
| 3 weak, Protected | 3 corrected | 3 corrected |
| 19 safe, Confirmed | 19 corrected | 8 corrected |
| 18 safe, Protected | 2 fall to Review | 0 fall |

- *Replace* loses weak programs. Seven of the nine are PHP programs with a check that reports a bad value and goes on. One of the others had a false place.
- *Ask twice* lowers a Confirmed record by its probability, which [scan design](../../standards/scan-design.md) forbids. It can also lose a weak
  program whose unsafe value was not traced, beside a value that is escaped. The probe had no such program.
- Look again when the scanner can show each value of the text, traced or not, and no decision rests on a probability.
