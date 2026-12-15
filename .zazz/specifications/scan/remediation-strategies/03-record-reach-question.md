# 03 — Record reach question

**Status: experiment failed, 2026-12-15. Not implemented.** [Result](../../../learnings/detection-generalization/record-reach.md).

Parent: [Remediation strategies](README.md). Experiment first, then one implementation branch `scan-record-reach` if it
passes. The experiment depends on no other specification and can run beside them.

## 1. Capability

For a database operation that Code Scan records, it asks the decision model which records an ordinary request can reach.
The answer exposes missing ownership, tenant and visibility limits with one question for every language, also when the
query is safe from injection.

### Problem

A bound or type-checked query can still take its record from the request: `DELETE … WHERE id = ?` with an ID the caller
chose. The injection question answers `data_only`, which is right, and the finding closes. `authorization_candidate`
records exist only where the scanner knows the store, framework or association. Deriving the limit from syntax was tried
for one driver in one language. It needed a long list of rules, and reviewers kept finding code that made a stated limit
false.

### What is recorded today

The question reaches only operations that have a record. An offline probe on 2026-12-15 with small synthetic routes, each
with a request value that is bound or compared as data:

| Operation | Recorded |
| --- | --- |
| JavaScript: `pg`, the native MongoDB driver, Mongoose | Yes |
| JavaScript: `better-sqlite3` through `prepare(…).run(id)`, Knex | No |
| Python: `sqlite3` | Yes |
| Python: SQLAlchemy models, `pymongo` | No |
| PHP: PDO, mysqli | Yes |

Recording more operations is separate work. This specification measures the gap and does not close it.

## 2. Required reading

- [Requests to the decision model](../../../standards/decision-model-requests.md)
  and [experiment method](../../../learnings/detection-generalization/experiment-method.md).
- [Series contract](../detection-generalization/contract.md), the held-out protocol and gates.
- [Authorization](../../../../docs/scan/analysis/authorization.md).
- Earlier drafts on the same gap: [handler checks](../detection-generalization/02-handler-checks.md),
  [record selection](../detection-generalization/05-record-selection.md),
  [storage calls](../detection-generalization/13-storage-calls.md).
- Code: `scan/internal/judge/document_operation.go` and `sql_text_operation.go` (one request for one question),
  `bundle.go`, `analysispacks/nosql.go` and `sql_text.go`.

## 3. Invariants

1. **A request of its own.** Existing requests, answers and statuses keep their bytes. Earlier measurements show that a
   question or fact added to a request moves its other answers.
2. **Go finds, the model judges.** Go supplies the operation, the request values, the code they pass through and
   comparable operations as source. It states no conclusion about ownership.
3. **No positive safety claim from this question alone.** It never makes another record Protected.
4. **Recall first.** An answer that exposes a gap is visible at least as Review.

## 4. The question

### 4.1 Which operations

Each recorded SQL or NoSQL operation, of any language, whose arguments or statement take a request value, whatever its
injection status. One request per entry, invocation and call site. An operation that already has an
`authorization_candidate` at that site is left out in the first version.

### 4.2 What is sent

Source only, in this order: the handler; every function the values pass through; the definitions they use; and the
middleware the scanner resolved for the entry. Sizes follow the existing focused requests. What was cut is named. Saved
records differ in what they hold, for example a Python contract record has the function and no referenced definitions. The
experiment reads the missing source from the pinned checkout by one rule for all languages and reports how often it had to.

A second arm adds up to four **comparable operations**: other entries of the project that use the same collection, table or
model name, sent as handler source with no label that says which one is right. They are the general form of what engineers
did by hand. No saved field of these records holds that name today. The experiment takes it from the statement or call text
by one stated rule and reports how often it found none or a wrong one.

### 4.3 One question

`record_reach`: "Send only ordinary, well-typed values. Which stored records can a request make this operation read,
change or confirm? If paths differ, answer for the path with the weakest limit."

| Answer | Meaning |
| --- | --- |
| `fixed_by_code` | The code or the signed-in caller fixes the records. No request value can pick a record outside that limit |
| `allowed_by_role` | The request picks any record, and a check that runs first limits the operation to callers whose role may act on all of them |
| `no_existing_record` | The operation only creates a record. It reads, changes or confirms no existing one |
| `open_to_everyone` | The request picks among records meant for any caller, such as a catalog or a public page |
| `proves_a_secret` | The request must supply a secret that belongs to the record, such as a password or a one-time code, and cannot learn it from the answer |
| `limit_can_be_changed` | The code sets a limit, and a request value can replace, skip or widen it |
| `any_record` | The source shows that the record belongs to someone or is not public, the request picks it, and nothing ties it to the caller or a role |
| `cannot_tell` | The source does not show whose records these are or what limits them |

The safe outcomes are choices of their own, as
[requests to the decision model](../../../standards/decision-model-requests.md#write-the-question-and-its-choices) asks. The experiment may reword the question and the
choices once, on development records only.

### 4.4 Outcome

| Answer | First version |
| --- | --- |
| `limit_can_be_changed`, `any_record` | Review, finding type missing authorization, strategy `limit-records-to-the-caller`, eligible for triage if the owner extends the triage list |
| `cannot_tell` | Review |
| Others | Not applicable for this claim, with the answer recorded |

Confirmed is out of scope. It would need applications nobody tuned for, and the owner decided on 2026-11-27 that none are
required for now ([series contract §3](../detection-generalization/contract.md#3-held-out-protocol)).

## 5. Experiment, before any product change

A script outside the product builds the requests from saved reports and the pinned source and calls the judge directly, as
earlier experiments did. Nothing ships from it.

1. **Count first.** For each application, count the database operations in the source that take a request value, and how
   many have a record. Report both. Every later result is about recorded operations only.
2. **Labels.** Two evaluators label each record with one choice of 4.3, from the source at the exact revision that is
   sent, before any answer is seen. Agreement means the same choice. Records they disagree on are reported and leave the denominator. Findings of the repair verifiers describe repaired
   code and are not labels for the original.
3. **Wording, on development records.** At most 40 lab records, chosen by a fixed rule. The question and choices may be
   reworded once. Then they are frozen.
4. **Check records.** Every recorded operation of ThreatByte and vulnerable-node, at most 60 together, and at most 40 from
   DVWA chosen by a fixed rule. Beside them, the lab records not used for wording, at most 88.
5. **Arms.** The primary arm has no comparable operations. It alone decides the pass. The second arm adds them and runs on
   at most 60 check records. A control with one neutral sentence runs on 30.
6. **Names.** File and route names, identifiers and comments can give the answer away in applications built to be
   vulnerable. The primary arm replaces comments and neutralizes names that judge the code, by a stated list. The evaluators
   check that nothing else changed.
7. **Cap.** 400 requests with `gpt-6-luna`, one attempt each, no retries and a hard stop at the approved count, with
   tokens reported ([experiment method](../../../learnings/detection-generalization/experiment-method.md), rule 2):

| Use | At most |
| --- | --- |
| Wording: 40 records, two wordings | 80 |
| Primary arm: 60 + 40 + 88 | 188 |
| Second arm | 60 |
| Neutral-sentence control | 30 |
| **Total** | **358** |

The owner approves the exact count first.

**Pass rule, fixed now.** Check records of ThreatByte, vulnerable-node and DVWA, primary arm:

| Measure | Pass |
| --- | --- |
| Records where an ordinary request reaches a record it should not | At least 80% answered `any_record` or `limit_can_be_changed` |
| The same records, answered with any choice that closes the claim | At most 5% |
| Records with a sufficient limit, or meant for everyone | At most 15% answered `any_record` or `limit_can_be_changed` |
| JavaScript, Python and PHP, each alone | At least 70% agreement with the labels, and no language more than 20 points below the best |

- A language or measure with fewer than 20 records is reported as **not measured**. It does not pass and does not fail.
  With fewer than 20 reachable records in total the experiment cannot pass.
- A failure in one measured language stops the product change for all, because the aim is one question for every language.
- The lab is reported beside this and decides nothing: its wording records come from it, and its near twins make it easy.
- Comparable operations ship only if the second arm is better on both kinds of error by more than the control moves.
  The arms and the control are reported as paired records: answers that changed against the primary arm.
- Every row is reported, also after a pass. All four applications were used in development, and the experiment method
  lists DVWA as used. A pass therefore only permits this Review-only product change under the owner's decision of
  2026-11-27. It is not evidence that the question generalizes to other applications.

## 6. Implementation, only after a pass

- A focused request, contract `record-reach-v1` and protocol `record-reach-v1`, built from the parts 4.2 names, with one
  implementation shared by all languages.
- Both readers accept the new kind, contract and protocol before any report carries them, proved by a test that runs real
  scanner output through the agent reader.
- The 01 catalog selects `limit-records-to-the-caller` from its answers.
- Cost: one more request per recorded database operation that takes a request value. The experiment reports the count for
  each application. `--skip-family` can leave it out.
- The results page says which languages were not measured.
- A separate specification revision fixes files, limits and tests from what the experiment learned.

## 7. Decisions

- **D-1. Ask the model instead of deriving the limit.** *Why:* intent shows in code a reader understands and a rule list
  does not: names, sibling routes, helper meaning. *Rejected:* finishing the JavaScript filter reader.
- **D-2. Comparable operations are tested, not assumed.** *Why:* they show what the application treats as a limit, but a
  wrong sibling misleads, and finding them needs a name that is not recorded.
- **D-3. Review first.** *Why:* whether a record is public is sometimes the owner's knowledge.

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | The experiment ran within its cap with labels made first and held apart. The recording count, every row of the pass rule and every unmeasured cell are reported per application and language | Results page under `.zazz/learnings/detection-generalization/` |
| AC-2 | The decision to implement or stop is recorded here with its numbers | Change log |
| AC-3 | After a pass: every existing request stays byte-identical, and the gates of the series contract hold | Named in the revision |

## 9. Open questions

| # | Question | Default |
| --- | --- | --- |
| 1 | Does the owner approve at most 358 paid requests, under the cap of 400? | Ask with the exact count once the requests are built |

## 10. Change log

- 2026-12-15 · Drafted.
- 2026-12-15 · Reviewed and corrected. The capability is limited to recorded operations, with the gap shown. Two choices
  were missing: a role that may act on every record, and an operation that only creates one. The arms now fit the cap, one
  arm decides, every closing answer counts as a miss, and labels match the code that is sent. The lab no longer decides the
  pass. Held-out applications were removed to agree with the owner's decision of 2026-11-27.
- 2026-12-15 · Independent check against the experiment method. Added no retries, the hard stop and token reporting, paired
  reporting against the control, labels in the question's own choices so agreement is decidable, and the method's note
  that DVWA is not held out. The cap of 358 of 400 is unchanged.
- 2026-12-15 · Changed before any check request: DVWA uses all 68 call sites instead of at most 40, because the labels showed
  19 reachable records where 20 are required. The cap of 188 primary requests and the pass rule are unchanged.
- 2026-12-15 · **Experiment run: failed, not implemented.** 349 requests to `gpt-6-luna` within the cap of 358, and the 179 primary
  requests to Gemini as a comparison. On the check records `gpt-6-luna` found 16 of 32 reachable records (needs 80%) and closed
  16 (at most 5%). Agreement in PHP was 64% (needs 70%). It called
  3 of 56 limited or public records reachable (at most 15%, passed). Gemini found 20 and closed 12. The
  second arm did not help. Python and JavaScript had too few records and are not measured.
