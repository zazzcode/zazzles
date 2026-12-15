# Why safe code gets confirmed

**Finding (2026-12-15).** On the lab the protecting code was in the request for every safe route that was confirmed. The
model gave a weak answer and the policy accepted it. Outside the lab, most false or arguable findings came from the
scanner's own fixed rules.

Judge `gpt-6-luna`, scanner build `38642830`. Read from saved answers. No new model call was made.

## Causes

| Cause | Lab, 14 safe routes | Other applications, 16 false or arguable |
| --- | ---: | ---: |
| The model misjudged clear evidence | 4 | 0 |
| An answer choice or contract sentence is literally true of a safe form | 4 | 3 |
| What a library or conversion does is not stated | 4 | 2 |
| A fixed rule or policy | 1 | 10 |
| Wrong scanner evidence | 0 | 1 |
| Label arguable | 1 | Included above |

In 13 of the 14 lab cases the winning answer held 0.47 to 0.68 of the probability. Protected needs 0.95. Confirmed needs
only the largest share.

## Labels from source

| Application | Language | True | False | Arguable |
| --- | --- | ---: | ---: | ---: |
| ThreatByte | Python | 7 | 2 | 1 |
| vulnerable-node | JavaScript | 12 | 0 | 0 |
| DVWA, 40 of 80 sites by a fixed rule | PHP | 27 | 5 | 8 |

One reader labeled them. The causes outside the lab are inferred where no request trace was saved.

## Confidence

A winning probability under 0.70 marks 17 of the 19 false findings that have a model answer, and 22 of 116 true ones. Some
families are weak on true findings too: 5 of 12 in vulnerable-node. Two false findings scored 0.90 and 0.94.

So confidence tells an engineer what to check first. It cannot decide a status. This agrees with
[rule 19](README.md#the-working-rules-what-to-send-the-judge-and-what-to-ask).

## Leads, in order

| # | Lead | Cost to decide | What is known |
| ---: | --- | --- | --- |
| 1 | Ask a second question for weak confirmed answers only: write one request that does this and trace it to the call. A failure moves the finding to Review, never to Protected | 110 requests | Differs from the rejected two-wording test: another question, weak records only, and it can only downgrade. Needs the owner's approval |
| 2 | Reword answer choices that a safe form satisfies, and the mysqli contract sentence | 130 requests | Wording changes move other answers. One rewording cost five true findings |
| 3 | A second model for weak answers | 55 requests | Gemini confirmed 4 of 71 lab controls where `gpt-6-luna` confirmed 15. One family measured |

Scanner rules to correct whatever the leads show: a `$where` substring that fires on a constant operand, the string-built
SQL rule on listed names and converted values, and the upload fact that reports a client file name the code replaces.

## Extracting intent from syntax

Three JavaScript slices tried to derive which records a query can reach, where a value lands, and which protection fits a
place. Each ended with a short list of open findings after three reviews, always from a shape the rules had not listed.
The same intent was plain to a reader. The next attempt asks the model:
[record reach question](../../specifications/scan/remediation-strategies/03-record-reach-question.md).
