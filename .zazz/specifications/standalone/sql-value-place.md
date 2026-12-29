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
| PHP: `"SELECT a FROM shops WHERE city = \"$v\""` | three values, all outside quotes | one value inside double quotes |

Causes: the readers keep the last assignment in source order, or the older text when a later step is not read. The shared
`SQLTextPlacement` knows no comments. The PHP reader takes an escape sequence for a value.

**A false place costs findings.** The same weak query, an escaped value outside quotes, was judged with `gemini-decision-1` and the
unmodified scanner. Only the SQL comment differs: `/* don't cache */` gives a false place, `/* do not cache */` the true one.
Three namings each.

| Reader | False place | True place |
|---|---|---|
| PHP | 1 of 3 Confirmed, 2 Review (`data_only` 0.56) | 3 of 3 Confirmed, 0.93 to 0.97 |
| Python | 3 of 3 Confirmed, 0.87 to 0.91 | 3 of 3 Confirmed, 0.95 to 0.97 |
| JavaScript | 3 of 3 Confirmed, 0.82 to 0.92 | 3 of 3 Confirmed, 0.93 to 0.97 |

In Python and JavaScript the query without any place stayed Confirmed too, at 0.87 to 0.96. PHP without a place was not measured. The two-branch
programs were all Confirmed with the false place. These are small programs and one model.

## The rule

**A place is stated only for a text that was read completely, from forms that are named here.** Every other form gives no place. The record is
still made and sent, with its source, and the model reads the place there. A form is added later only with a test and a reason.

The place is that of the value in the text as the program writes it. What the value contains is not part of the statement. The request
says so today.

### Step 1: one text reaches the call

Read the statement argument. Its text is complete when it consists of these forms only:

- string literals, with the escapes of the programming language decoded;
- concatenation, interpolation and the format calls that the reader reads today;
- a constant or a name whose definition the reader follows today and that is itself complete;
- a project helper with one return that is itself complete;
- a local variable, when every assignment and append to it runs on each path to the call, in source order. The
  text is then the result of all of them.

No place when one of these holds:

- an assignment or append to the variable stands in a branch, a loop, a handler of an error or a nested function;
- the variable gets the result of a call that is not in the list above;
- the variable can be changed under another name: an alias by reference, or an argument passed by reference or to a function whose
  parameters were not read, in a language that has reference parameters;
- the work budget ends.

### Step 2: values are whole

Each part that is not literal text is a value. When a value stands outside quotes and is the result of a call, or comes neither from the
request nor from storage, it can hold SQL with quotes of its own. When another value follows it, the record has no place. A value inside a quoted literal does not end the statement, because the text itself closes the literal.

### Step 3: read the text as SQL

Read from left to right with these forms, which the supported databases read alike:

- a quote `'`, `"` or a backquote opens a literal or name, the same quote closes it, and a doubled quote is one character;
- `/* … */` without another `/*` inside, and `-- ` with a space up to the end of the line, are comments. A quote in them opens nothing.

No place for the record when the text outside quotes has another form that databases read differently: `#`, `[`, `--` without a space, a
nested comment, a dollar quote. The same for a backslash inside a quoted literal, as today, and for a value inside a comment.

The four labels stay as they are: `outside quotes`, `inside a single-quoted literal`, `inside double quotes`, `inside backquotes`.

## What changes

| Part | Change |
|---|---|
| `scan/internal/parse/sql_text.go` | Steps 2 and 3, once for all languages. A reader hands over the parts and whether the text is complete |
| SQL text readers of `langphp`, `langpy`, `langjs`, `langjava` | Step 1. Each reads its own syntax and reports the same fact |
| Specification 21, `query-judgment.md`, the database injection guide | State when there is no place |

**One pull request**, about 12 counted files, base `stage`, no prerequisite. The shared fact and its four readers belong together, because
a reader without the fact would go on to state false places.

**Requests.** Only records with contract `sql-text-v1` change, and only in the field `statement` and the sentence that goes with it. The form of
the request, the question, the answers, the policy and the floor stay. Record ids stay, because they do not cover this evidence.
Invariants 2 and 3 of specification 21 stay. The evidence version follows
[the standard](../../standards/decision-model-requests.md): it stays the same, because no field, name or meaning changes and a field that
could be absent before can be absent now. If a reviewer of the code finds that the standard asks for more, the version is raised.

**Languages.** Shared code has no conditional on a language. Reference parameters and aliases exist in PHP only. Its reader reports them through
the same fact, "complete" or not, that every reader reports.

## Out of scope

- Records with a driver contract. See [what was dropped](#dropped).
- More forms of text that the readers could follow. Two branches with the same quotes and another table get no place.
- A new question or sentence.

## Five design questions

1. **Pattern.** A fact about a text is stated although the text was not read completely.
2. **Rule.** Only named forms count as read. Three cases: a branch, a changed text, a comment with a quote.
3. **Languages.** Four readers, one fact, one shared reading of SQL.
4. **Simplest version.** Send no place at all. In specification 21 the place moved escaped values inside quotes from one false finding to none, and
   PHP above shows its worth for weak code.
5. **Failure.** A missing place is seen: the record has no `statement_shape`. A test counts the forms that must keep theirs.

## Tests

Other names and tables than the samples. Every shape in PHP, Python and JavaScript, and in Java where its reader reads the form.

| Shape | Expected |
|---|---|
| Two branches with different quotes; `switch`; conditional append; append in a loop | no place |
| Text changed by a call after it is built; passed by reference; alias by reference (PHP) | no place |
| `/* don't cache */` and `-- don't cache` with a line end, then an unquoted value | `outside quotes` |
| `#`, `[owner's name]`, nested comment, `--` without a space, value inside a comment | no place |
| PHP `\"$v\"`, `\n` in the text | one value `inside double quotes`; the escape is text |
| Application call outside quotes that adds a quote, then a request value | no place |
| Two escaped values, each inside quotes | both `inside a single-quoted literal` |
| **Must keep the true place:** literal with concatenation, interpolation, format call, constant of another file, one-return helper, straight appends, heredoc, prepare and execute, one text used after an unrelated branch, value inside backquotes | the true label |

Existing tests stay. The builder lists each pinned test or golden that must change, with its difference. The owner agrees before it is
refreshed ([rule](../../standards/testing.md#protect-existing-tests-during-a-repair)).

## Acceptance

The eight samples are juice-shop, oss-oopssec-store, dvwa, vuln-symfony, vuln-nextjs, ThreatByte, vulnapp-python and
vuln-django-play-plus, at the revisions of [the comparison](../../../docs/scan/scanner-comparison.md). The last one is scanned from its source export.

1. The rows above pass, and the four rows of the problem table fail before the change. `go test ./scan/...` passes.
2. Offline on the eight samples: number, order, ids, gaps and blockers of all records are equal to the base. Only `statement_shape` differs. Each
   place that is lost or changed is listed with the form that caused it. A lost place whose text has only the forms of step 1 is a defect.
3. A judged probe, before and after, three spellings each: every weak shape above, an escaped value outside quotes followed by a second value, and a safe twin with the value escaped inside quotes. No weak
   program that is Confirmed before is lost, none is Protected, and no safe twin that was not Confirmed becomes Confirmed.
4. Each sample with a changed request is judged before and after with `gemini-decision-1`. Every moved record is listed with its
   direction. No correct finding is lost, and a separate evaluator reports the totals.

Builders and reviewers do not open answer keys, `.zazz/evaluation/`, `docs/samples/`, the evaluator's folder or
`sql-request-without-contract.md`, which labels places of a sample.

## Risks

- A record that loses its place can be judged worse than with a true one. Weak code can lose it too: an escaped value outside quotes that is
  followed by another value. Criterion 2 shows how many, and criterion 3 measures this shape, above all for PHP.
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
