# Facts in a request: when they help

**Finding.** A fact the scanner proved and added to a request as text usually moved unrelated answers too. Three kinds of fact
are kept, each after a paid run of its own. A fourth was removed on 2026-12-28, because it was false for ordinary programs. So the default stays: keep facts in the saved record and out of the request
([the rule](../../standards/decision-model-requests.md#keep-proven-facts-in-the-record)), and send one only under a specification that measures
the whole set, both sides.

2026-11-25 to 2026-12-28. This page collects results that stood on four pages. It does not include what must always be sent: the
call, the binding, the request values and the source ([the rule](../../standards/decision-model-requests.md#send-everything-the-answer-depends-on)).

## Every attempt

| Date | Fact added | Records | Judge | Kept | Detail |
|---|---|---|---|---|---|
| 2026-11-25 | The scanner's paths and path conditions | MongoDB lab | `gpt-6-luna` | **No** | [The MongoDB request, probe 3](document-operation-request.md#judging-what-the-experiments-showed) |
| 2026-11-25 | Proven value facts | MongoDB lab, NodeGoat | `gpt-6-luna` | **No** | [Below](#value-facts-for-mongodb-2026-11-25-reverted) |
| 2026-11-26 | Proven value facts; paths and stopping tests | MongoDB, four applications | Gemini | **No** | [Request wording](request-wording-and-agreement.md#baseline-and-the-four-variants) |
| 2026-11-25 | PHP conversions and escapes, with the text that contradicted them replaced | PHP SQL | `gpt-6-luna` | **Yes** | [Below](#php-sql-operands-2026-11-25-kept) |
| 2026-11-26 | Where a value lands in the SQL literal | SQL text records | Gemini, then `gpt-6-luna` | **Yes, until 2026-12-28** | [Below](#where-the-value-lands-in-sql-text-2026-11-26-removed-2026-12-28) |
| 2026-11-27 | A field is the owner key of an association to the account model | Mass assignment | Both | **Yes** | [Results 22](../../evaluation/detection-generalization-results/22.md): 8 of 8 expected findings on both judges |
| 2026-12-14 | What the code around a MongoDB operand contains | MongoDB lab | `gpt-6-luna` | **Yes** | [Below](#mongodb-operand-observations-2026-12-14) |

## Value facts for MongoDB (2026-11-25, reverted)

**Proven facts about a value did not move this judge reliably.** Four syntax-only rules on `const` declarations (a native number
conversion; a membership test of a fixed list with a fixed fallback; a negated character-class filter; a closed Zod schema of
primitives) gave a fact to 13 lab records, all controls, and to no vulnerable route. Of the 8 that were flagged, 3 left Confirmed
(`clock-in`, `loads`, `options`) and 5 did not: `Number()` into `$where` was still called expression text at 0.29 for data_only
with the fact beside it. Two safe records with a fact became Confirmed that were not (`stats/amount`; NodeGoat
`/contributions`), and one Protected control fell to Review. Net: 18 flagged controls to 16 on the lab, 1 to 2 on NodeGoat. That
is the size of the noise. The rules were sound and tested against near forms; the reader of the facts is the limit. The code is
kept outside the repository in `_test-findings/vuln-nextjs/gnd-paid-4/reverted/`.

## PHP SQL operands (2026-11-25, kept)

- **The scanner had facts that the judge was not told.** For PHP, `numeric_conversion` was recorded and no note explained it;
  JavaScript had notes. Five safe PHP forms and `intval` were all `vulnerable` at 0.79 or more, with old and new text.
- **Facts and the text that explains them work together.** Facts alone cleared 1 of 14, text alone 2, both 5, with no true
  finding lost. There the fact replaced a sentence that contradicted it. Facts state only what the scanner's flow proves and are
  withheld when a later step could change the value.
- **This is in the scanner** ([PR #52](https://github.com/zazzcode/zazzles/pull/52)) with stricter facts. An independent review
  had found the first set unsound: 89 of 89 review forms stated a fact, and none does now. The result stayed 5 of 14 false
  findings removed and 0 of 25 true ones lost. It missed the bar written before the test, and the owner chose to implement it
  ([results 17](../../evaluation/detection-generalization-results/17.md)).

## Where the value lands in SQL text (2026-11-26, removed 2026-12-28)

[Round 2 of the SQL request](sql-request-without-contract.md#round-2-one-fix-kept-one-reverted) tried to fix the escaped,
unquoted value with a sentence and made things worse. The follow-up of
[specification 21](../../specifications/scan/detection-generalization/21-sql-text-records.md) sent the scanner's own reading
instead: the literal statement text with each non-literal part numbered and placed inside a quoted literal or outside quotes.

| | Wording (round 2) | Placement evidence |
|---|---|---|
| Escaped value outside quotes | Target stayed `data_only`; two near twins fell to Review | 8 of 8 Confirmed; the coin flip (0.49) went to 0.95 |
| Escaped value inside quotes | Not measured | The one false Confirmed (0.77) went to Review |
| Records that were already right | Two moved | 49 re-sent, none changed outcome |

- **A fact the scanner can read from the literal is worth more than a sentence about the general case.** The fact is
  about quotes in the text only; the model still works out what was done to the value.
- The table is Gemini. On `gpt-6-luna` the pass rule of the follow-up failed in two places: one safe escaped value inside quotes
  (0.60) and one tag that binds (0.46) were Confirmed
  ([specification 21](../../specifications/scan/detection-generalization/21-sql-text-records.md#gpt-6-luna-on-the-follow-up-2026-11-26)).

**Removed on 2026-12-28 (owner).** The table above measured programs whose place was true. For ordinary other programs it was
false: two branches, an apostrophe in an SQL comment, a text changed later, a statement sent in parts, a PHP variable changed by
reference. Five reviews of [a narrower rule](https://github.com/zazzcode/zazzles/pull/898) each found one more.
On `gemini-decision-1`, with requests that differ only in this statement:

| | With the place | Without |
|---|---:|---:|
| Weak programs Confirmed, of 45 | 43 | 44 |
| Weak programs with a false place Confirmed, of 9 | 7 | 9 |
| Safe programs Confirmed, of 27 | 0 | 0 |
| Safe programs Protected, of 27 | 13 | 8 |

- **The source slice that is sent today carries most of what the statement gave.** The escaped-value fixtures of the table above keep
  their outcomes without it, although one PHP answer is at 0.49 again.
- **The cost:** in PHP an escaped value outside quotes is less certain (one of three programs went to Review), and in JavaScript five
  safe programs with quotes doubled by hand are Review instead of Protected.
- **A fact that is true in the measured programs is not a sound fact.** Look for programs that make it false before the paid run.

## MongoDB operand observations (2026-12-14)

Observations about the code around an operand, sent as `scanner_facts` in protocol `document-operation-v3`. They differ from the
reverted value facts: they say what the cited lines contain or where a value comes from, and give a general rule of the language
beside it. [SQL and NoSQL judgment](../../specifications/scan/sql-nosql-judgment.md#rule-for-observations) owns the rule and every round.
One application (54 vulnerable, 67 safe routes in this count), `gpt-6-luna`, read during development.

| Request | Vulnerable Confirmed, of 54 | Safe Confirmed, of 67 |
|---|---:|---:|
| Before the facts | 43 | 15 |
| Round 1: first facts | 48 | 14 |
| Round 2: what a value can be at the call | 51 (one true finding lost) | 8 |
| Round 3: narrowed | 51 | 8 |
| Round 4: only facts the code proves | 52 | 8 |
| Round 5: facts that lean toward safe removed, by the owner's recall-first direction | 52 | 14 |
| Round 7, one version: quoted text only, without the general rules and the traced source | 44 (52 needed) | 14 |

- **Quoting the code alone was not enough.** The version that only quoted text failed its check. The general rules and the traced
  source were put back.
- **Sentences that state a consequence kept being false for one more form.** Each review found another shape. Now a sentence states
  what the lines contain, where the value comes from, a rule true in every program, or what is not covered.
- **Not shown.** The specification records no paid result for the wording after round 7. Gemini was not run on these facts.

## Soundness

Facts read from the flow's conclusions were unsound repeatedly. Two independent reviews show the same:

- **PHP.** All 89 forms of the review stated a fact that the code did not prove. After the rewrite none does. The tests add 210
  traps that each must make a record; a later re-review still found forms where a fact was wrong, and they were fixed
  ([results 17](../../evaluation/detection-generalization-results/17.md#soundness)).
- **MongoDB.** Every review found one more form where a sentence was false, each in a sentence that states a consequence
  ([rounds 4 to 7](../../specifications/scan/sql-nosql-judgment.md#rule-for-observations)).

Nobody has shown what the model does with a wrong fact.

## Before you add a fact

1. Is the source complete, so that the judge can read it there? If not, complete the source.
2. Does a sentence in the request contradict the code? Replace that sentence.
3. Only then add the fact, under the [rule](../../standards/decision-model-requests.md#keep-proven-facts-in-the-record), and measure the whole
   set ([experiment method](experiment-method.md)).
