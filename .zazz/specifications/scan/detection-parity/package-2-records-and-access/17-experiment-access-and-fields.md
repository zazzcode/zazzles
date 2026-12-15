# 17 Experiment: permission for a chosen record, and sensitive fields

No product branch. Scripts and results on branch `parity-experiment-access`, base `stage`. Package 2; it may run once the owner approves the count, also while package 1 is built. Its result gates [18](18-record-access.md) and part B of [19](../package-3-check-families/19-field-writes.md), nothing else.
Parent: [package 2](README.md) · [shared contract](../contract.md)

## 1. Questions to answer

**A.** The request chooses which record an operation acts on. Can `gpt-6-luna` say what limits that choice, when Go states the choice as a fact and lists the conditions?

**B.** A field with a fixed name is written from the request. Can it say whether the caller may choose that field?

## 2. Why a new design

The first question asked "which stored records can a request reach", with the whole handler as evidence. It found 16 of 32 reachable records and closed the other 16. The results page says what went wrong and what to change
([learnings](../../../../learnings/detection-generalization/README.md#what-was-accepted-and-what-was-not), record reach):

| What failed | What is different here |
| --- | --- |
| Most misses answered "the code fixes the record", although the request supplied the ID | That answer does not exist any more. Go states that the request selects the record, from the statement or the filter |
| "Safe from injection" was taken for "limited" | The question names the record and the caller, and says that binding a value limits nothing |
| Requests over 6,000 characters were worse | Only the operation, the code that builds it, the listed checks and where the result goes. Target: median under 4,000 characters, none above 8,000 |
| One question carried the search and the verdict | Go finds operation, choice, conditions and checks. The model weighs only the limit |
| A closing answer closed the claim | No answer closes a claim alone. The policy needs a check that Go listed and that the model cites |
| Wording was chosen on one application | Development records come from at least three applications and all three languages |

It follows [requests to the decision model](../../../../standards/decision-model-requests.md): the binding is a fact of Go, the request has one purpose and one closed verdict question, nothing in it argues against the question, every safe outcome is a choice of its own, and both sides are measured.

## 3. The request

Source and structure, in this order:

1. `operation`: the statement or call, with `{1}`, `{2}` where values go in, and its action.
2. `chosen_by_request`: for example "the column id is compared with a value from the path". From the statement reader or the filter's structure.
3. `other_conditions`: each other condition of the statement with the origin of its value: caller, constant, stored, unknown. An empty list is left out, because text such as "none found" made the model doubt true findings.
4. `checks`: the conditions before and around the operation, and the checks before the handler, each as a numbered source excerpt.
5. `result`: what the code does with the result: sends it, changes it, deletes it, compares it.
6. `code`: the function that holds the operation, reduced to the statements that build it, hold a check or use the result. If the reduction is not certain, the whole function.

Nothing says that something is missing or unresolved. Names of files and routes are not sent.

## 4. The questions

**A, `caller_limit`**: "The request chooses which record this operation acts on. A bound or converted value is still the caller's choice. Which of the listed conditions and checks, if any, limits the choice to records that this caller may use?"

| Answer | Description |
| --- | --- |
| `no_limit` | None. The record belongs to a person, an account or an organization, or is not public, and any caller who reaches this code can name any of them |
| `limit_can_be_changed` | A condition exists, and a request value can change it, skip it or widen it |
| `tied_to_caller` | A listed condition or check compares the record with the identity that the server established for this caller |
| `role_for_all` | A listed check lets only callers pass whose role may act on every such record |
| `secret_of_the_record` | The request must supply a secret that belongs to the record, such as a password or a one-time code |
| `meant_for_everyone` | The code shows that these records are public to every caller, such as a catalog |
| `cannot_tell` | The supplied code does not show whose records these are or what a check does |

With `_cite`, the model names the number of the condition or check it relied on, as `resolve_*` questions do today.

**B, `field_choice`**: "The request supplies the value of the field {name} of {container}. Does letting the caller choose this value give the caller something that the application should decide?" Answers: `decides_privilege` (a role, level, permission, ownership, approval, balance or price of the record), `ordinary_data`, `limited_by_check`
(a listed check restricts who may send it, or which values), `cannot_tell`. Fields sent: every field that this write takes from the request, in one request for each operation, with one question for each field, at most eight.

## 5. Records

- Built by a script from saved reports and the pinned source, for operations that have a record today and for those that [14](14-statement-columns.md) can read. The script takes the structure from the same rules as 14 and [16](16-entry-access.md), by hand where code does not exist yet. The results page says how often by hand.
- **Labels** by two Opus readers, separately, from the exact text that is sent, before any answer. Records on which they disagree are reported and leave the count.
- **Development**: the 90 labeled records of the first experiment may be used, at most 40 of them, from at least three applications. One rewording of question and answers is allowed, then both are frozen.
- **Check set A**: 120 records that no experiment has used, at least 50 reachable and 50 limited or public, from all three languages. The pass rule is decided on this pooled set. Each language is reported; a language with at least 40 reachable and 40 limited records is also decided alone, any other is reported as *not decided for this language*.
- **Check set B**: 80 writes, 40 with a sensitive and 40 with an ordinary field, pooled over the three languages. Synthetic ones are allowed up to half and are reported apart.
- Names that give the answer away are neutralized by a written list, and comments are removed, before labeling.

## 6. Count, fixed now

| Use | At most |
| --- | ---: |
| A, wording: 40 records, two wordings | 80 |
| A, check set | 120 |
| A, the same records with today's three authorization questions, as comparison | 120 |
| A, neutral sentence, 30 records | 30 |
| B, wording: 20 records, two wordings | 40 |
| B, check set | 80 |
| B, neutral sentence, 20 records | 20 |
| **Total** | **490** |

One attempt for each request, no retries, a hard stop at the count that the owner approves after the requests are built. `gpt-6-luna` decides. No second model is asked.

## 7. Pass rules, fixed now

**A**

| Measure | Pass |
| --- | --- |
| Reachable records answered `no_limit` or `limit_can_be_changed` | at least 80% |
| Reachable records that the policy of section 8 would close | 0 |
| Limited or public records answered `no_limit` or `limit_can_be_changed` | at most 15% |
| Each language decided alone (40 and 40 or more) | found at least 70%, wrong at most 20% |
| Better than today's three questions on the same records | not worse on either kind of error by more than the neutral sentence moves |

All rows of A are measured on the pooled set unless the row says otherwise.

**B**, pooled: sensitive fields answered `decides_privilege` at least 80%; ordinary fields answered so at most 10%.

## 8. What each result means

| Result | Product |
| --- | --- |
| A passes | 18 ships with the question. `no_limit` and `limit_can_be_changed` can be Confirmed when the entry's access does not contradict it. `tied_to_caller`, `role_for_all` and `secret_of_the_record` give Protected only if the cited item is a condition or check that Go listed with the matching origin; otherwise Review. `meant_for_everyone` is Review with that note |
| A finds at least 60%, with at most 15% wrong | The question ships, and its answers raise nothing above Review. They are shown as information |
| A finds less | No question. 18 ships as records in Review with the facts, **without a request**: operation, chosen field, other conditions, checks. Missed becomes visible in every language |
| Today's three questions are better | They are used for the new records, under the existing protocol with a new neutral contract text |
| B passes | [19](../package-3-check-families/19-field-writes.md) sends it. Otherwise a named field gives Review only when its role is proven from the code: a check somewhere reads this field to decide access |

Whatever happens, no model answer alone marks a record as Protected or not applicable.

## 9. Acceptance

| AC | Criterion |
| --- | --- |
| AC-1 | Requests, labels, pass rule and count are written before the first request; the owner approved the count |
| AC-2 | Every row of section 7 is reported for each language and application, with the tokens used, the errors and what was not measured |
| AC-3 | The result, passed or failed, is in the learnings folder, and the decision is written into 18 and 19 |
| AC-4 | No file of the scanner changes |

## 10. What stays specific, and why

Nothing. The request names the statement and the project's own code. Records from ORMs and document databases use the same request, with the call in place of the statement.

## 11. Change log

- 2026-12-15 · Drafted.
- 2026-12-15 · Review 1: pooled check sets with a size that can decide the rule; its result gates 18 and 19 only; 490 requests.
