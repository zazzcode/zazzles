# Why safe code gets confirmed

**Finding (2026-12-15).** On the lab the protecting code was in the request for every safe route that was confirmed. The
model gave a weak answer and the policy accepted it. Outside the lab, most false or arguable findings came from the
scanner's own fixed rules.

Judge `gpt-6-luna`, scanner build `38642830`. Read from saved answers. "The lab" is one Next.js application of near-twin
safe and vulnerable routes. All four applications were used to develop the scanner.

Supports [write the question and its choices](../../standards/decision-model-requests.md#write-the-question-and-its-choices) and
[confidence informs](../../standards/scan-design.md#recall-first-confidence-informs).

## Causes

| Cause | Lab, 14 safe routes | Other applications, 16 false or arguable |
| --- | ---: | ---: |
| The model misjudged clear evidence | 4 | 0 |
| An answer choice or contract sentence is literally true of a safe form | 4 | 3 |
| What a library or conversion does is not stated | 4 | 2 |
| A fixed rule or policy | 1 | 10 |
| Wrong scanner evidence | 0 | 1 |
| Label arguable | 1 | Included above |

Over both columns, a choice or contract sentence that is literally true of a safe form caused 7 of 30, and an unstated library or
conversion 6 of 30.

In 13 of the 14 lab cases the winning answer held 0.47 to 0.68 of the probability. Protected needs 0.95. Confirmed needs
only the largest share.

## Labels from source

| Application | Language | True | False | Arguable |
| --- | --- | ---: | ---: | ---: |
| ThreatByte | Python | 7 | 2 | 1 |
| vulnerable-node | JavaScript | 12 | 0 | 0 |
| DVWA, 40 of 80 sites by a fixed rule | PHP | 27 | 5 | 8 |

A DVWA site is one finding type, status, file and line. The 40 were taken so that every kind is covered. One reader labeled
them. The causes outside the lab are inferred where no request trace was saved.

## Confidence

This section measures the probability of the winning answer. The `confidence` field that the packet shows is a separate,
usually lower number, so 0.70 here is not 0.70 there.

A winning probability under 0.70 marks 17 of the 19 false findings that have a model answer, and 22 of 117 true ones. True
findings can be weak too: 5 of 12 in vulnerable-node. Two false findings scored 0.90 and 0.94.

So confidence tells an engineer what to check first. It cannot decide a status. This agrees with
[the rule that no cut-off decides](../../standards/scan-design.md#recall-first-confidence-informs).

## Leads, in order

| # | Lead | Cost to decide | What is known |
| ---: | --- | --- | --- |
| 1 | Ask a second question for weak confirmed answers only: write one request that does this and trace it to the call | Spent: 108 requests | **Failed on `gpt-6-luna`**, see below. Do not build it |
| 2 | Reword answer choices that a safe form satisfies, and the mysqli contract sentence | 130 requests | Wording changes move other answers. One rewording cost five true findings |
| 3 | A second model for weak answers | Spent: 108 requests | **Failed its rule too**, narrowly, see below. It would also break the rule that a scan has one judge |

Scanner rules to correct whatever the leads show: a `$where` substring that fires on a constant operand, the string-built
SQL rule on listed names and converted values, and the upload fact that reports a client file name the code replaces.

## Result of lead 1: the second question (2026-12-15)

**It failed on the standing judge.** Records: the 55 confirmed findings whose deciding answer was below 0.70, from the lab
(27), DVWA (23) and vulnerable-node (5). Two share one request, so each arm is 54 requests. The arm kept the evidence bytes and replaced the questions with
one: "Write one concrete request value that does this, and trace it line by line to the call", with the choices `reaches`,
`stopped` and `cannot_tell`. The control is the original request with one neutral sentence. One attempt each, none failed.

| Rule, fixed before the run | `gpt-6-luna` | Gemini, same requests |
| --- | --- | --- |
| At least 9 of 13 false lab findings move to Review | 5, **fails** | 12 |
| At most 1 of 14 weak true lab findings moves in the arm only | 4, **fails** | 1 |
| No weak true finding elsewhere (21) moves in the arm only | 7, **fails** | 0 |
| The arm moves more findings than the control | 19 against 10 | 18 against 20, **fails** |
| None becomes Protected | 2 in the control, **fails as written** (safe code only) | 4 in the control, **fails as written** (safe code only) |

- On `gpt-6-luna` the second answer is as weak as the first. It moved 25% of the false findings (5 of 20) and 40% of the
  true ones (14 of 35).
- On DVWA it called all 7 false SQL findings reachable.
- Gemini fails the arm-against-control rule because its own control already moves 17 of the 20 false findings. It answers the
  original question better, so the second one adds little there.
- **The registered second opinion fails too.** That is Gemini's own answer to the weak records. It moves 17 of 20 false
  findings and loses none of the 14 in the lab, but it loses 3 of 21 weak true findings elsewhere, all in DVWA.
- **Not registered, so a lead and not a result:** Gemini's answer to the second question, applied to the weak findings of
  `gpt-6-luna`, moves 17 of 20 false and 1 of 35 true. The neutral sentence alone moves 7 and 3 on `gpt-6-luna`.

Limits: the model returns closed choices only, so no written value was seen. One DVWA finding is saved twice and counts
twice. One application was read during development.
All four were used to develop the scanner. Most labels have one reader. The 17 new DVWA labels were made from source
before any request and without the answers.

## Extracting intent from syntax

Three of the four unaccepted JavaScript slices tried to derive which records a query can reach, where a value lands, and which protection fits a
place. Each ended with a short list of open findings after three reviews, always from a shape the rules had not listed.
The same intent was plain to a reader. Asking the model about it failed its first test too:
[record reach](record-reach.md).
