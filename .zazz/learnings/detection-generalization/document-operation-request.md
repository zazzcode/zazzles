# The MongoDB request: experiments in order

**Finding.** A request built for one question, with the query language stated next to it, took the same model on the same
records from 16 Confirmed to 47 of 57. Rewording that question took Gemini to 52, with 4 of 71 controls Confirmed. More
questions, flow facts and a confidence cut-off did not help.

2026-11-25 and 2026-11-26. Models: openai `gpt-6-luna` unless Gemini is named; one answer per request. All numbers are from the
`vuln-nextjs` lab at `aeae20a` (57 vulnerable routes, 71 controls) unless NodeGoat is named. The lab was read during development.
[Results](../../evaluation/detection-generalization-results/19.md). How the records are found is in
[recording by package origin](database-package-operations.md). Supports [one purpose for each
request](../../standards/decision-model-requests.md#one-purpose-for-each-request) and [send everything the answer depends
on](../../standards/decision-model-requests.md#send-everything-the-answer-depends-on).

**What is newer.** The request built here was protocol v2. Since 2026-12-14 the scanner sends `document-operation-v3`: the same
questions and choices, plus observations about the operand ([facts in a request](facts-in-requests.md#mongodb-operand-observations-2026-12-14)).
Since 2026-12-15 an unsure answer on a stored document is Review
([specification 19, change log](../../specifications/scan/detection-generalization/19-database-package-operations.md#change-log)).
The numbers below are for v1 and v2.

## Judging: what the experiments showed

| Run | Request | Vulnerable routes called vulnerable (of 57) | Vulnerable routes cleared | Controls flagged (of 66 recorded) |
|---|---|---:|---:|---:|
| Paid check 1 | Existing NoSQL protocol: 30 KB, eight questions | 42 raw; **16 Confirmed** after policy | 3 raw; **2 Protected** | 23 raw; 9 Confirmed |
| Probe 1 | Focused: 7 KB, two questions (what is the call; what does the request control) | **51** | 6 | 14 |
| Probe 2 | Probe 1 plus three part questions (shape, position, limits) | 48 by the verdict question; 36 from the parts | 9; 20 | 15; 3 |
| Probe 3 | Probe 1 plus the scanner's paths and path conditions | 48 | 9 | 16 |
| Paid check 2 | Probe 1 built into the scanner | **47 Confirmed**, 10 Review | **0 Protected** | 18 Confirmed, 10 Protected, 38 Review |
| Paid check 3 | NodeGoat, same protocol, held out for the judge | 4 Confirmed: 3 true, 1 false | 0 | 3 Review |
| Paid check 4 | Check 2 plus four scanner-proven value facts, on the 15 records that have one | Reverted: see [facts in a request](facts-in-requests.md#value-facts-for-mongodb-2026-11-25-reverted) | | 3 of 8 flagged controls cleared, 2 safe records newly Confirmed |
| Paid check 6 | Check 2 plus the module-level definitions the handler uses, on the 39 records that lacked one | 46 Confirmed, 11 Review | 0 Protected | 17 Confirmed: four routes moved, two each way |
| Probe 4 | Check 6's source; the question reworded as "is there an input that changes the operation beyond what the code lists" | 46 | **11** | **11** |
| Paid check 5 | Check 6's request, unchanged, on **Gemini gemini-decision-1** | **50 Confirmed**, 7 Review | **0 Protected** | **7 Confirmed**, 9 Protected, 50 Review |
| Paid check 7 | Probe 4's question on Gemini; **built in as protocol v2** | **52 Confirmed**, 5 Review | **0 Protected** | **4 Confirmed**, 11 Protected, 51 Review |
| Paid check 8 | NodeGoat with protocol v2, both judges (3 true records, 4 safe) | Gemini 3 of 3 Confirmed; gpt-6-luna 2 of 3 | 0 Protected | 1 of 4 safe Confirmed on each, a different record |
| Paid check 10 | Protocol v2 on gpt-6-luna through the committed scanner, in the OpenAI adapter's own choice order | 46 Confirmed, 11 Review | 0 Protected | 15 Confirmed, 6 Protected, 45 Review |
| Paid check 9 | Protocol v2 on gpt-6-luna with the answer choices in the order Gemini receives them: the same bytes for both models | 43 Confirmed, 14 Review | 0 Protected | 10 Confirmed |

- **A small request with the query language next to the question is far better than the general one.** Same records, same model:
  16 Confirmed to 47, with a quarter of the input (870,000 tokens to 223,000). No answer was `cannot_tell`.
- **The general protocol failed for reasons that were not reasoning.** About 50 records had an empty `input_source` role because the
  automatic check's field names do not match `req.body?.id`, a whole body or a header; `guard_coverage` was answered `no` on 27
  records, 15 of them with no limit shown; most answers were under 0.55.
- **More questions made it worse.** The `limits` part was answered "limited" on whole request filters. A verdict derived from parts
  cleared 20 vulnerable routes. Ask one verdict question.
- **Sending the scanner's flow facts did not help this judge.** Paths and path conditions fixed two wrong clears and broke five others.
  The difference between probes 1 and 3 is noise. They are not sent.
- **The remaining errors are reasoning on near twins, with the evidence present.** Missed: a type check with no return, a check of
  another field, a string in `$expr` or an update pipeline, a `catch` that keeps the raw value, an unsigned token. Flagged: `Number`
  into `$where`, `JSON.stringify` as one literal, a schema that drops unknown keys, a helper that removes `$` keys at every depth, a
  constant map, a flat query.
- **The data_only answer is not safe to trust at any confidence seen.** Wrong clears ran from 0.60 to 0.90. The policy asks 0.95 and no
  reading limit; it gave 0 Protected vulnerable routes and 10 Protected controls. The floor was chosen after seeing the answers.
- **About 6 of 128 weak answers move with any wording change.** Voting over three wordings gave 49 found, 0 cleared and 18 controls
  flagged: no better on false positives.
- **One control is disputable.** `findOne(req.query)` in a Next.js route is keyed safe because the query is flat; `?$where=…` is still a
  top-level operator key. The judge flags it at 0.99.

Four further variants were tested on Gemini and none was kept:
[request wording and agreement](request-wording-and-agreement.md).

## Strategies: what works, what shows promise, what does not

The owner's position (2026-11-25): the model is not the issue; the issue is whether sufficient and correct information and
the right question reach the judge. The evidence supports the second half strongly and contradicts the first half.

**Works** (measured, kept)

| Strategy | Evidence |
|---|---|
| A request built for one question: query-language notes, the call, the receiver path, request values, source; two closed questions | 16 Confirmed to 47 on the same records and model, a quarter of the tokens. Agrees with [judge requests](judge-requests.md): a small focused request is far more certain |
| The query language stated once, next to the question, and an entry note for what a request value can be | No `cannot_tell` in 900 answers; `req.query` in Next.js stopped being read as nested |
| The binding as a scanner fact (the receiver path), never "do you know this package" | `operation` answered `database_query` on every true database call. Agrees with [package knowledge](package-knowledge.md) |
| Leave out what cannot be computed; never send "unknown" | The general protocol's coverage questions were answered `no` on 27 records with nothing wrong |
| A conservative Protected: a strong answer and no reading limit | 0 vulnerable routes Protected in every scanner run, on both models |
| Per-record text only; resend only requests whose text changed | 89 to 115 of 128 answers reused per experiment. Agrees with [experiment method](experiment-method.md) |
| **A second judge model on the same request** | Gemini: 50 of 57 Confirmed and 7 controls Confirmed (88% of Confirmed are vulnerable) against 46 and 17 (73%) for gpt-6-luna. Same bytes of evidence. The two agree on 106 of 128 routes |
| **Ask whether an attack input exists beyond what the code lists**, not what the request "controls" | On Gemini: 50 to 52 vulnerable Confirmed and 7 to 4 controls Confirmed, none Protected (93% of Confirmed are vulnerable). Built in as protocol v2. On gpt-6-luna the same wording cut flagged controls 17 to 11 but cleared five more vulnerable routes, one at 0.98: a wording is measured per model |

**Shows promise** (one measurement)

| Strategy | Evidence | What it needs |
|---|---|---|
| Complete source: the definitions of constants and functions the handler uses | 19 of 128 requests lacked one. Sending them was net zero on gpt-6-luna (two better, two worse) | Built in, because judging code that is not shown is wrong in principle. Re-measure on Gemini |
| Use both models and treat disagreement as Review | They disagree on 22 routes; where both confirm, 5 controls remain | **Replaced.** It needed an owner decision, because two providers per record double the cost. A scan uses one judge ([scan design](../../standards/scan-design.md#one-judge-per-scan)) |

**Does not work** (measured, dropped)

| Strategy | Evidence |
|---|---|
| The general NoSQL protocol for these records | 16 of 57 Confirmed, 2 vulnerable routes Protected |
| More questions: shape, position, limits, then a verdict | The verdict got worse; a verdict derived from the parts cleared 20 vulnerable routes |
| Flow facts in the request: paths and path conditions | Two fixed, five broken: noise |
| Proven value facts in the request (number, fixed alternative, filter, closed schema) | 3 of 8 cleared, 2 safe records newly Confirmed: noise. Other facts were kept later: [facts in a request](facts-in-requests.md) |
| A confidence cut-off for findings | No threshold separates the two groups; wrong clears reach 0.98 |
| Voting over wordings on one model | 49 found, 18 controls flagged: no gain |
| A list of driver forms | 0 of 30 on code it was not written against |

## Is it what is sent, or the model?

Both. Information and question took one model from 16 confirmed to 47, and one more change to the question took the other from
88% to 93% with more found, so the owner's hypothesis holds. The model is the second lever: on identical evidence it moved
precision from 73% to 88%, and it decides whether a better question helps or hurts (the same rewording cost gpt-6-luna five
findings and cost Gemini none). With the answer choices in the same order the two models still differ by nine findings and six
false positives. So fix the request and question first, then compare models on identical bytes
([judge model comparison](judge-model-comparison.md)).

## How firm each finding is

Only the lab requests on Gemini were sent twice, and every lab number comes from an application read during development. Read the
findings by how many independent measurements stand behind them.

| Firm: seen in several runs, on both models or on two applications | Evidence |
|---|---|
| A request built for the one question beats the general request | 16 to 46 or more Confirmed in every later run |
| Gemini judges these records better than gpt-6-luna | Lab on protocol v1 (50 and 7 against 46 and 17), lab on identical bytes (52 and 4 against 43 and 10), NodeGoat (3 of 3 against 2 of 3) |
| No vulnerable route is Protected under the conservative rule | Every scanner run: five on the lab, three on NodeGoat |
| More questions, flow facts and these value facts do not help gpt-6-luna | One run each, all inside the noise of about six routes |

| Single measurement: a direction, not a number to rely on | What would make it firm |
|---|---|
| The reworded question helps Gemini (88% to 93%) | It is repeatable, and it is one draw of the borderline set: four variants range from 85% to 93% |
| Choice order moves gpt-6-luna by about three routes | That is the size of the noise; a repeat |
| The 93% itself | It moves by two points per route. A lab not read during development |
| The 0.95 floor for Protected | It was set after seeing answers; on gpt-6-luna one wrong answer reached 0.98 |
| Complete source is worth sending | Net zero on gpt-6-luna; not measured on Gemini |

Since measured: Gemini answers the same request identically (128 of 128); Mongoose and MarsDB records do better on their
own contracts than on the focused request.

## What was still wrong with protocol v2

The best measured configuration of v2 is Gemini: 52 of 57 vulnerable lab routes Confirmed, none Protected, 4 controls Confirmed:
93% of Confirmed routes are vulnerable, against a bar of 95%. The lab is built from near twins, so ordinary code should be
better; not measured.

- **Controls still Confirmed:** `topic` (a complete literal in `$where`), `load` (a reviver that drops `$` keys), `export` (a
  character filter) and `finder` (disputable).
- **Vulnerable routes in Review:** `partner` (a check with no return), `portal`, `terminal` (a string in `$expr`), `entry` (a
  `catch` that keeps the raw value), `teams`.
- **The false positive that both models still make is one form:** an update or `$set` whose written keys the code fixes, answered
  `written_fields`. That choice needs the same treatment `name` got ([ask the thing you
  mean](request-wording-and-agreement.md#ask-the-thing-you-mean)): say what is not an input.

Not shown: a held-out application keyed before the scan, and a repeat on gpt-6-luna. Open work is in
[open leads](open-leads.md#native-mongodb-driver-what-is-left).
