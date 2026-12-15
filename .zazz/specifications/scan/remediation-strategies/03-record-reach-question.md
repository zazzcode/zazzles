# 03 — Record reach question

Parent: [Remediation strategies](README.md). Experiment first, then one implementation branch `scan-record-reach` if it
passes.

## 1. Capability

For an operation that reads or changes stored records, Code Scan asks the decision model which records an ordinary request
can reach. The answer exposes missing ownership, tenant and visibility limits in any supported language and database,
also when the query is safe from injection.

### Problem

A bound or type-checked query can still take its record from the request: `DELETE … WHERE id = ?` with an ID the caller
chose. The injection question answers `data_only`, which is right, and the finding closes. `authorization_candidate`
records exist only where the scanner knows the store, framework or association. Deriving the limit from syntax was tried
for one driver in one language. It needed a long list of rules, and reviewers kept finding code that made a stated limit
false.

## 2. Required reading

- [Working rules for judge requests](../../../learnings/detection-generalization/README.md#the-working-rules-what-to-send-the-judge-and-what-to-ask)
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

Each recorded database operation, of any language, whose arguments or statement take a request value, whatever its
injection status. One request per entry, invocation and call site. An operation that already has an
`authorization_candidate` at that site is left out in the first version.

### 4.2 What is sent

Source only, in this order: the handler; every function the values pass through; the definitions they use; the middleware
the scanner resolved for the entry; and up to four **comparable operations**. A comparable operation uses the same
collection, table or model name in the same project, from another entry. It is sent as its handler source, with no label
that says which one is right. Sizes follow the existing focused requests. What was cut is named.

Comparable operations are the general form of what engineers did by hand: in every incomplete repair of the pilot, another
route in the project showed the intended limit.

### 4.3 One question

`record_reach`: "Send only ordinary, well-typed values. Which stored records can a request make this operation read,
change or confirm?"

| Answer | Meaning |
| --- | --- |
| `fixed_by_code` | The code or the signed-in caller fixes the records. No request value can pick a record outside that limit |
| `open_to_everyone` | The request picks among records meant for any caller, such as a catalog or a public page |
| `proves_a_secret` | The request must supply a secret that belongs to the record, such as a password or a one-time code, and cannot learn it from the answer |
| `limit_can_be_changed` | The code sets a limit, and a request value can replace, skip or widen it |
| `any_record` | The request picks a record that belongs to someone or is not public, and nothing ties it to the caller |
| `cannot_tell` | The source does not show whose records these are or what limits them |

The safe outcomes are choices of their own, as the working rules ask. The experiment may reword the question and the
choices once, on development records only.

### 4.4 Outcome

| Answer | First version |
| --- | --- |
| `limit_can_be_changed`, `any_record` | Review, finding type missing authorization, strategy `limit-records-to-the-caller`, eligible for triage if the owner extends the triage list |
| `cannot_tell` | Review |
| Others | Not applicable for this claim, with the answer recorded |

Confirmed needs the owner's decision after a measurement on applications nobody tuned for.

## 5. Experiment, before any product change

A script outside the product builds the requests from saved reports and calls the judge directly, as earlier experiments
did. Nothing ships from it.

1. **Development records.** The database operations of the Next.js lab that take a request value: one per route, at most
   128. The key is the lab's own plus the verifiers' findings, held by an isolated evaluator.
2. **Check records.** Every such operation in ThreatByte and vulnerable-node, and at most 40 from DVWA chosen by a fixed
   rule. An evaluator labels them from the source before any answer is seen.
3. **Arms.** With and without comparable operations, and a neutral-sentence noise control on 30 records.
4. **Cap.** 400 requests with `gpt-6-luna`, one attempt each. The owner approves the exact count first.

**Pass rule, fixed now**

| Measure | Pass |
| --- | --- |
| Lab routes where a verifier showed another record reachable with an ordinary value | At least 80% answered `any_record` or `limit_can_be_changed` |
| Lab routes whose limit a verifier confirmed | At most 15% answered that way |
| PHP check records and Python check records, each alone | At least 70% agreement with the labels, no language more than 20 points below JavaScript |
| Known reachable record answered `fixed_by_code` | At most 5% |

Report every row, also when it passes. A failure in one language stops the product change for all of them, because the aim
is one question for every language.

**Held-out.** Before Confirmed is considered: two applications in different languages, with keys made in a separate
session, as the series contract describes.

## 6. Implementation, only after a pass

- A focused request, contract `record-reach-v1` and protocol `record-reach-v1`, built from the parts 4.2 names, with one
  implementation shared by all languages.
- Both readers accept the new kind, contract and protocol before any report carries them, proved by a test that runs real
  scanner output through the agent reader.
- The 01 catalog selects `limit-records-to-the-caller` from its answers.
- Cost: one more request per database operation that takes a request value. The experiment reports the count for each
  application, and a flag can leave the family out.
- A separate specification revision fixes files, limits and tests from what the experiment learned.

## 7. Decisions

- **D-1. Ask the model instead of deriving the limit.** *Why:* intent shows in code a reader understands and a rule list
  does not: names, sibling routes, helper meaning. *Rejected:* finishing the JavaScript filter reader.
- **D-2. Comparable operations as evidence, without a verdict.** *Why:* they show what the application treats as a limit.
  *Risk:* a wrong sibling misleads. The experiment measures both arms.
- **D-3. Review first.** *Why:* whether a record is public is sometimes the owner's knowledge.

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | The experiment ran within its cap with keys held apart, and every row of the pass rule is reported per language | Results page under `.zazz/learnings/detection-generalization/` |
| AC-2 | The decision to implement or stop is recorded here with its numbers | Change log |
| AC-3 | After a pass: every existing request stays byte-identical, and the gates of the series contract hold | Named in the revision |

## 9. Open questions

| # | Question | Default |
| --- | --- | --- |
| 1 | Does the owner approve up to 400 requests for the experiment? | Ask with the exact count once the requests are built |

## 10. Change log

2026-12-15 · Drafted.
