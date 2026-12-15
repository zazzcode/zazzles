# Asking which records a request can reach

**Finding (2026-12-15).** One question about record reach does not work yet. On the check records `gpt-6-luna` found 16 of
32 operations where an ordinary request reaches a record it should not, and closed the other 16. The rule needed 80%
found and at most 5% closed. It also failed the agreement bar in PHP, the only language with enough records: 43 of 67, 64%
where 70% was needed. It passed the limit on false alarms, 3 of 56. No product change follows. Gemini does not pass either.

The question comes from [specification 03](../../specifications/scan/remediation-strategies/03-record-reach-question.md).
It asks, for a recorded database operation in any language, which stored records an ordinary request can make it read,
change or confirm, with eight closed answers. Scanner build `38642830`, one attempt for each request, none failed.

Supports [measure before a question is built in](../../standards/scan-design.md#experiments-and-measurement). It is a failed experiment and
gives no rule of its own.

## Result

Labels: two Opus readers for each record, separately, from the source of the request, finished before the requests
they score. For 63 check records some names were replaced after labeling, see the limits. "Reachable" means `any_record` or `limit_can_be_changed`. "Closed" is any other answer except `cannot_tell`.

| Records | Agreed labels | Model | Reachable found | Reachable closed | Limited or public, answered reachable | Exact answer |
| --- | ---: | --- | ---: | ---: | ---: | ---: |
| Check: DVWA, ThreatByte, vulnerable-node | 90 of 91 | `gpt-6-luna` | 16 of 32 | 16 | 3 of 56 | 62 |
| | | Gemini | 20 of 32 | 12 | 4 of 56 | 65 |
| PHP (DVWA) | 67 | `gpt-6-luna` | 13 of 29 | 16 | 1 of 36 | 43 |
| Python (ThreatByte) | 18, not measured | `gpt-6-luna` | 3 of 3 | 0 | 2 of 15 | 14 |
| JavaScript (vulnerable-node) | 5, not measured | `gpt-6-luna` | None | None | 0 of 5 | 5 |
| Lab, decides nothing | 85 | `gpt-6-luna` | 16 of 18 | 2 | 10 of 67 | 62 |

| Change to the request, `gpt-6-luna` | Reachable found, before and after | Outcomes moved |
| --- | --- | ---: |
| Up to four comparable operations added, 60 records | 9 and 8 of 19 | 5 |
| One neutral sentence added, 30 records | 6 and 5 of 11 | 2 |

## What it teaches

- **Development records did not predict the result.** After one rewording all 7 reachable development records were found.
  They came from the lab, whose routes are short and alike.
- **Every miss on the check records is in DVWA.** `gpt-6-luna` found 8 of 11 reachable records when the request was under
  6,000 characters, and 8 of 21 above that. Gemini found 7 of 11 and 13 of 21. Size, application and code style change
  together here, and the 6,000 mark was chosen after seeing the answers. This is a lead and not a cause.
- **Most misses say the code fixes the record** although the request supplies the ID. Several of those statements bind the
  value. The model may take "safe from injection" for "limited".
- **Comparable operations did not help.** They moved 5 of 60 outcomes and found one reachable record fewer. The neutral
  sentence moved 2 of 30.
- **Scanner records are a small part of the gap.** Of 168 request-valued operations found in the four sources by a text
  method, 157 have a record, and ten of the other eleven are errors of that method. It cannot see forms it does not parse. The operations with no record in the specification's probe, such as Knex, SQLAlchemy and
  PyMongo, do not occur in these applications.

## Limits

- Both readers are the same model. They agreed on 215 of 219 records, which shows a clear brief, not that each label is
  right. One reader was unsure of 17 of the 29 reachable
  DVWA labels, mostly whether user names are private.
- After 63 check records were labeled, DVWA menu names that tell what a module teaches, and some display text, were removed
  from the requests. No database call, request value or check changed. The labels were kept without a second reading,
  although the specification asks for labels from the exact text that is sent.
- The check set was extended from 40 to 68 DVWA call sites after the labels showed 19 reachable records, one under the
  required 20. This was before any check request. Nothing else in the pass rule changed.
- All four applications were used to develop the scanner.

## Next attempt

Not started, and it needs a new proposal. Send only the statement, the code that builds it and the checks around it, so
that a page of unrelated helpers is not in the request. Choose development records from more than one application.
