---
last_updated_at: 2026-12-15
---

# Requests to the decision model

This standard governs what Code Scan sends to the decision model, how a question and its answer choices are written, and how
a change to either is measured. It applies to every weakness family, programming language, database and judge. What the
scanner records, when a status is given and how experiments are run is in [scan design](scan-design.md); the
[analysis guides](../../docs/scan/analysis/README.md) own the questions of each family.

Each rule links the learning that supports it. The learning holds the measurements, the failed attempts and the limits. A
rule holds for every judge unless it says "measured on `gpt-6-luna` only". A new measurement can change a rule: change it here,
with the date, and record the measurement in the learning.

## State the binding, ask about the operation

Go MUST find the operation and the request value by structure and state how they are bound. The question MUST ask what the
operation does, or whether an input can change it. It MUST NOT ask whether the model knows a package, driver or framework: a
model that answered what the operation of a driver does still said that it does not know the package
(measured on `gpt-6-luna` only; [package knowledge](../learnings/detection-generalization/package-knowledge.md#rules-that-held);
[what Go and the model each do](scan-design.md#go-establishes-facts-the-model-judges)).

### Desired ✅

```text
operation: does the call run SQL, or is it not a database operation?
# docs/scan/analysis/database-injection.md, SQL calls with no driver contract
```

### Not desired ❌

```text
Do you know this package?
# .zazz/learnings/detection-generalization/package-knowledge.md
```

## Send everything the answer depends on

- **Source.** Send the handler, every function the value passes through, and the definitions of the constants and functions
  they use. A model MUST NOT judge code that it is not shown.
- **Origin of the receiver.** Send how the receiver or callee is defined, from the package import to the call, as source. The
  model then reads which library it is.
- **What a value can be.** State what a request value can be when the handler reads it, such as any JSON value or only a string.
  The connector knows this; the model does not reliably know it.
- **What a library or conversion does**, when the answer depends on it and the source does not show it.

(Sources: [the MongoDB request](../learnings/detection-generalization/document-operation-request.md#strategies-what-works-what-shows-promise-what-does-not);
[false confirmations](../learnings/detection-generalization/false-confirmations.md#causes).)

## Send nothing that argues against the question

Read the whole request, every sentence, before a question is tested. No sentence may contradict the question, argue for
caution in general, or say that a sanitizer never protects. Such text costs certainty and causes false findings. Leave out what
the scanner cannot compute: "unknown" or "not established" made the model doubt true findings (both measured on `gpt-6-luna`
only; [judge requests](../learnings/detection-generalization/judge-requests.md#content)).

### Not desired ❌

```text
answer from the supplied source alone
# in a request whose question needs knowledge of a package:
# .zazz/learnings/detection-generalization/judge-requests.md
```

## Keep proven facts in the record

A new fact is saved and reported, not sent. Sent as text it can hit its target and move unrelated answers, on both judges. A fact
reaches a request only when a specification says so, with a new wire version where the
[version rules](../../docs/scan/interpreting-results.md#evidence-wire-versions-and-historical-judgments) ask for one, and a paid
measurement of the whole set. First try to complete the source, and to replace a sentence that contradicts the code. Facts that a
specification already sends stay under its measurement
([facts in a request](../learnings/detection-generalization/facts-in-requests.md);
[remediation evidence, rule 5](../specifications/scan/remediation-evidence/README.md#binding-owner-direction)).

A fact that is sent MUST come from a narrow source pattern and MUST be withheld when the pattern does not prove it. It MUST NOT be
read from a conclusion of the flow. It states what the lines contain, not what follows from it for the program. Reviews
found false facts in both languages where this was not so
([facts in a request](../learnings/detection-generalization/facts-in-requests.md#soundness);
[facts are true of the lines they cite](scan-design.md#facts-are-true-of-the-lines-they-cite)).

## One purpose for each request

Build a request for the one question it asks, with the knowledge of the query language next to the question. Do not send a
general request with more questions in it
([the MongoDB request](../learnings/detection-generalization/document-operation-request.md#judging-what-the-experiments-showed)).

Do not shorten a general request by leaving out sections or kinds of evidence: that lost true findings (measured on `gpt-6-luna`
only). Build the focused request instead
([judge requests](../learnings/detection-generalization/judge-requests.md#size)).

## Write the question and its choices

- **Closed.** A question has a fixed list of answer choices.
- **Ask the thing you mean.** Read a wrong answer first as a correct answer to a badly put question. The gain of one better
  wording does not carry over: the example below helped on Gemini and cost true findings on `gpt-6-luna`.
- **No choice may be literally true of a safe form** when it counts as a finding. The same holds for the contract text beside the
  question (measured on `gpt-6-luna` only).
- **Put a negative condition in the choice that carries it**, not at the end of another choice (measured on `gpt-6-luna` only).
- **Make the safe outcomes choices of their own.**

These rules say how to write a first version. They do not predict that a new wording is better: a sentence added to a choice has
also lost true findings. Every change is measured as the next section says
([request wording](../learnings/detection-generalization/request-wording-and-agreement.md);
[false confirmations](../learnings/detection-generalization/false-confirmations.md#causes);
[a wording that was reverted](../learnings/detection-generalization/sql-request-without-contract.md#round-2-one-fix-kept-one-reverted)).

### Desired ✅

```text
Is there an input that changes the operation beyond what the code lists?
# .zazz/learnings/detection-generalization/request-wording-and-agreement.md
```

### Not desired ❌

```text
What can the request control?
# answered "the name" for a request that picks one of two listed names: same source
```

## Measure a change to a request or question

The method of every experiment is in [scan design](scan-design.md#experiments-and-measurement). For requests and questions also:

- **Both sides, the whole set, on the judge that will run it.** A change of wording moves answers away from its target, and
  differently on each judge. Report what was found and what was falsely flagged, before and after.
- **Never keep a wording for one record.** Measure all records that receive it.
- **Compare judges only on identical bytes.** Read the request that each adapter sends: the order of the answer choices can
  differ.

(Sources: [request wording](../learnings/detection-generalization/request-wording-and-agreement.md);
[judge model comparison](../learnings/detection-generalization/judge-model-comparison.md#what-makes-the-comparison-fair-and-what-does-not).)

### Not desired ❌

```text
"Escaping does not help outside a quoted literal" written into two answer choices: the target did not
move, and two findings that were right fell to Review
# reverted: .zazz/learnings/detection-generalization/sql-request-without-contract.md
```
