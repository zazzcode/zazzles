# Judge requests: size, content and certainty

**Finding.** A small request built for one question is far more certain than a large general one. Text that contradicts the question
costs certainty. Shortening the general request by leaving parts out loses true findings. The probability of an answer says what to
check first and cannot decide a status.

2026-11-25, `gpt-6-luna` (the section on comments: 2026-12-15). Supports
[requests to the decision model](../../standards/decision-model-requests.md#one-purpose-for-each-request). Evidence "14" and "15" is in the
[results 14](https://github.com/zazzcode/zazzles/blob/6e08817d/.zazz/evaluation/detection-generalization-results/14.md) and
[results 15](https://github.com/zazzcode/zazzles/blob/6e08817d/.zazz/evaluation/detection-generalization-results/15.md) of a branch that was
not merged. What happens when facts are added is in [facts in a request](facts-in-requests.md).

## Size

- **A small focused request can be far more certain.** Same 18 forms, same model: 0 of 8 drivers at 0.70 with a 22 KB request and
  7 of 8 with 1.6 KB, with 92% fewer input tokens. Most of what was removed was our own instruction and tables. It answers a narrow
  question, not "is this vulnerable" (15). Later the same held for whole MongoDB records, on both models
  ([the MongoDB request](document-operation-request.md)).
- **Do not trim whole requests.** Dropping evidence by a list of kinds lost 52 of 256 true findings (arm F). Dropping only general
  text and tables (L2, 25% fewer bytes) lost two strong upload findings that a neutral control kept. Single-section arms are
  indistinguishable from noise (15, rounds 3, 4 and 6).

## Content

- **Contradicting text costs certainty.** A question that asks for package knowledge was answered by a request that said
  "answer from the supplied source alone". 14 removed the contradictions and calls were still `cannot_tell` on 4 of 8 drivers;
  the rest of the request still argued caution. Read a whole request, every sentence, before testing a question (14).
- **Two sentences said escaping never protects.** The PHP guideline and the MySQLi contract did, and 12 of 20 known false findings
  were values escaped inside quotes. Correcting the two sentences cleared 2 of 14, below the bar. *Newer:* text and facts together
  cleared 5, and that is [in the scanner](facts-in-requests.md#php-sql-operands-2026-11-25-kept) for records with a proven fact.
- **Leave a fact out when it cannot be computed.** "Not established" made the judge doubt a true finding and lost it.
- **Asking the judge what it needs is not a fix.** The bounded follow-up exists (one per record, 25% cap). On the four README
  applications 60 records named one item and none was sent: 49 not sent, 11 unresolved.

## Comments in the code

Comments of the scanned application reach the request. In one application whose comments named the weaknesses, 10 judged records had
the same status with and without the comments. The probabilities moved in both directions (for example 0.63 and 0.87, 0.73 and 0.47).
This is weak evidence: one application, one run each, `gpt-6-luna`, 2026-12-15. It does not show that comments never matter.

## Certainty

- It is the probability the model returns for the answer a verdict rests on. It is not correctness: 11 of 14 false SQL findings
  are at or above 0.70.
- 90% of true Confirmed findings are at or above 0.65 and 83% at or above 0.70; 44 of 257 are below 0.70.
- **As a cut-off on today's requests it is a bad trade:** 0.65 would drop 25 true findings to remove 4 false.
- In focused questions 101 answers at 0.65 or above had none wrong, on forms the implementer wrote.

[False confirmations](false-confirmations.md#confidence) has the newer measurement over three languages, with the same reading.

## Stability

Adding one neutral sentence changed the outcome of 6 of 54 weak true findings, and of 4 of 202 others. 75 of DVWA's XSS findings
share one cause and move together. Any change is judged against that noise.
