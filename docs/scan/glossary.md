# Glossary

[Code Scan documentation](README.md) · [Interpreting results](interpreting-results.md) · [Detection capabilities](detection-capabilities.md)

Short meanings of the words in a report. What each status means and what to do with it is in
[result statuses](interpreting-results.md#result-statuses).

## Labels that are not a weakness

A category, also called a finding type, names the risk that was looked at. It is not a verdict: a
Protected record has a category too. The [coverage index](detection-capabilities.md#vulnerability-families)
lists the weaknesses with their CWE, family and page. Four more labels can appear:

| Label | Meaning |
|---|---|
| **Input Validation** | A rule for a field, or its enforcement, is looked at. A poor practice needs a rule that applies and evidence that it is not enforced |
| **Account Creation Validation** | A rule for a field applies before an account is stored |
| **Outbound Request Safety** | The code calls another system, and the record shows where the address comes from. An SSRF claim is a separate record |
| **Sensitive Operation Review** | An operation may need a review, and no more specific category fits |

In HTML, select a category to open its definition, coverage and repair approach. JSON and SARIF carry
the same definitions.

## Words

- **Assessment:** the model's answers to the questions about one record, and what the scanner
  concluded from them.
- **Blocker:** a missing fact that is needed to decide a claim. Another gap can concern the rest of the
  analysis and not block the claim.
- **Candidate, use, record:** an operation that the scanner found in the source, with its locations,
  helpers, conditions and open points. The decision model judges candidates.
- **Carrier:** the entry that a setting is recorded on, because every record needs one. It links to
  the setting and is not its cause. [Where each problem is
  shown](interpreting-results.md#where-each-problem-is-shown)
- **Check answer:** what the saved check in front of one operation says for its own claim. It is not the
  status of the finding. [A finding's status and a check's
  answer](interpreting-results.md#status-and-check-answer)
  - **protects:** the check is enough for this claim. The finding can still be Review.
  - **does not protect:** the check is not enough for this claim.
  - **not judged:** there is no answer, or its word is not known. It says nothing about the code.

  The report saves it as `protection_answer` beside each assessment
  ([findings schema](findings-schema.md)).
- **Claim:** one security question about one operation, field or control, such as whether an input can
  change a database query.
- **Decision model, judge:** a model that picks one answer for each question from a fixed list and
  writes no text. [What a decision model does](decision-models.md#what-a-decision-model-does)
- **Entry:** where outside input comes in: a route, a resolver, a browser event or a PHP file.
- **Evidence validation:** the scanner's check of an answer against the source it cites. A confident
  answer never fills a gap in the evidence.
- **Family:** a group of checks that you can select together, such as `sql`.
  [Families](running-scans.md#analyzer-families)
- **Finding:** a record whose result asks for a repair: a Confirmed vulnerability, a Confirmed data
  exposure or a Poor practice. A record in Review is not a finding yet.
- **Home:** the one place in the report where a problem is shown with all its records: the Settings
  part for a setting that holds beyond one entry, a page for a file it includes that one other entry
  opens directly, a row of shared code and middleware for a function that two or more entries
  reach, otherwise its entry. Other places link to it.
  [Where each problem is shown](interpreting-results.md#where-each-problem-is-shown)
- **Caller:** an entry that reaches a shared place: a route, a browser entry or a function entry. A
  shared place lists each caller once, with its own result. [Shared code and
  middleware](interpreting-results.md#shared-code)
- **Registered function:** a function of the project that a line hands to other code, such as `check` in
  `app.use(check)`. The line is its **registration**. It is a fact about the code and no problem, and it does not
  say that the function runs for a route. [Registered functions](interpreting-results.md#registered-functions)
- **Model-resolved:** the status rests on a point that the scanner could not settle and the model
  answered with evidence that was checked. [Model-resolved
  records](interpreting-results.md#model-resolved-records)
- **Problem:** one operation and one type, such as SQL Injection, in one place. It can stand for
  many records and is counted once, by its worst result. [Where each problem is
  shown](interpreting-results.md#where-each-problem-is-shown)
- **Poor practice:** an established weak construction that is worth a repair without a demonstrated
  exploit.
- **Result columns:** Vulnerable, Exposed, Poor practice, Review, Protected and Not applicable. They
  count problems. A single result in Vulnerable reads Confirmed vulnerability, and one in Exposed
  reads Confirmed data exposure. [The six results](interpreting-results.md#result-statuses)
- **Shared findings:** the column of an entry row that counts, each once, the problems the entry
  reaches whose home is elsewhere, a shared place, an including page or a settings group, where its
  own result there asks for a repair. The entry's own problems are its entry-specific findings.
- **Shared function:** a function, such as middleware or a helper, that two or more entries reach.
  It has one row, with the callbacks written in it: one place to repair, with its
  entries listed once. Each weakness in it keeps its own status, line and evidence, and fixing one does
  not close another. [One place to repair](interpreting-results.md#one-function-one-place-to-repair)
- **Source, transfer, sink:** where a value comes from, how it is carried, and the operation that uses
  it. They are relations in the source, not a trace of a running program.
- **True positive:** the named finding is right about its own claim. A poor practice that is right does
  not prove the related injection.
