# Open leads and their state

**State on 2026-12-15.** Most leads of November 2026 were built, replaced or measured. Open are a second document database, ORM builders,
validation libraries with facts, and a better `written_fields` choice. A lead is not a plan; each needs the owner's word before a
paid run.

The order is the expected value for accuracy as judged on 2026-11-26.

| # | Lead | Why | What decides it | State, 2026-12-15 |
|---:|---|---|---|---|
| 1 | Fact codes for PHP, as JavaScript has | Conversions and escapes were recorded and unexplained; PHP text said casts do not protect. The escaping text alone cleared 2 of 14 (**below the bar**) | New PHP forms first, then the 56 judged records as a check: no true finding lost or Protected, most of the false cleared | **Built**, [PR #52](https://github.com/zazzcode/zazzles/pull/52). 5 of 14 false SQL findings cleared, 0 of 25 true lost, 0 true Protected; below the bar set beforehand, and the owner chose to build it ([facts](facts-in-requests.md#php-sql-operands-2026-11-25-kept)) |
| 2 | Package question (spec 16) | Removes per-driver work | A count of such calls in real applications (none in nine samples), then its 44-request probe | **Replaced** for SQL by [records from the SQL text](sql-driver-independence.md) |
| 3 | ORM builders and identifiers | Same question, one more answer | A probe with builders and lookalikes | Open |
| 4 | Query languages for MongoDB, MarsDB, then Amazon DocumentDB, Amazon DynamoDB and Elasticsearch | Document, expression and script semantics differ by database; the owner asked for the last three next | A probe across drivers, by query language | MongoDB native driver **built**. MarsDB tested and not moved. The last three open ([databases](package-knowledge.md#nosql-databases)) |
| 5 | Validation libraries with computed facts | 14 of 15 right, under the bar | New forms with the facts the scanner holds | Open |
| 6 | Reporting certainty | 44 of 257 true findings rest on a weak answer | Additive report field; verdicts unchanged | **Built** for the remediation packet, which shows each answer with its probability and confidence ([code scan evidence](../../../docs/agent/code-scan-evidence.md)) |

Newer leads stand with their result: [weak confirmed answers](false-confirmations.md#leads-in-order),
[record reach](record-reach.md#next-attempt), [following calls](following-calls.md#how-firm-it-is).

## Native MongoDB driver: what is left

Specification 19 was merged on 2026-11-26 ([PR #54](https://github.com/zazzcode/zazzles/pull/54)) with its precision bar not met.
Tuning the wording had stopped paying ([request wording and agreement](request-wording-and-agreement.md)).

| # | Lead | Why | Cost | State, 2026-12-15 |
|---:|---|---|---|---|
| 1 | Protocol v2 through the scanner on gpt-6-luna, in the order its adapter sends | 46 of 57 found, none Protected, 15 of 71 controls Confirmed (75%). Safe to run; noisier than Gemini | 128 requests, spent | **Done** 2026-11-26 |
| 2 | Say in the `written_fields` choice that keys the code fixes are not an input | The one false-positive form seen on a real application, on both models | About 130 requests; a wording change may reshuffle other answers | Open |
| 3 | Read the four stable false positives again | `people/finder` (`findOne(req.query)`) is arguably a true finding; then the lab is at 94.6% | None | Open |
| 4 | Let the policy check an answer against a fact the scanner proved | The stable false positives are not uncertainty, so asking again does not help | A change to the series contract: the owner's decision, a new proposal | Open. The observations of 2026-12-14 are another way: they go to the model and change no policy ([facts](facts-in-requests.md#mongodb-operand-observations-2026-12-14)) |
| 5 | A second database or an SQL driver in the origin table | The real test of "general" | A new proposal | SQL was solved by its text. A second document database is open |

## What a pull request needed in this series

The [series contract](../../specifications/scan/detection-generalization/contract.md) and the
[pull request process](../../standards/pr-process.md) own this. On 2026-11-25 the list was: the change is on its own branch from `stage`,
and

1. Its replay gate passes: no true finding lost, none Protected that was not, false findings not up, per family.
2. Every request of another family or language is byte-identical.
3. Its gates G1 to G7 pass on the nine samples and, by script, on the reserved control.
4. Held-out evidence exists where the series contract requires it, or the owner accepts its absence in writing. *Replaced on 2026-11-27:*
   the owner no longer requires it.
5. It reverts alone.
6. **Its design is written in `.zazz/architecture/`, with the tested benefit** (owner, 2026-11-25): what changed, why, the measured result
   per family and the limits, in the document that owns the topic. Write it with the change that passes, not before.
