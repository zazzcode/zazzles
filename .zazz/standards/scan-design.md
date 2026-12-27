---
last_updated_at: 2026-12-27
---

# Scan design

This standard governs how Code Scan finds operations, records facts, asks the decision model, saves results and
recommends repairs. It holds the rules that apply across weakness families; the
[analysis guides](../../docs/scan/analysis/README.md) own the judgment rules of each family. It applies to scanner
code, the analysis guides, Code Scan specifications and the installed remediation references. Each rule states a
decision already made and links the place that owns its evidence; it does not repeat the counts or catalogs it links.
What is sent to the decision model and how a question is written is in
[requests to the decision model](decision-model-requests.md). How work on the project is done is in
[project preferences](project-preferences.md).

Two topics have their own standard: [general detection](general-detection.md), for frameworks, libraries and patterns, and
[tracing](tracing.md), for how far code is followed.

## Go establishes facts, the model judges

Go MUST find the operation and the request value by structure and state the binding as a fact. The decision model
says what the operation does and whether the request controls it. Go keeps the inbound and outbound connectors, entry
points, flow and the checks that evidence is sound. Before writing an extractor or a rule for one language, framework,
driver or library, ask whether a closed question to the model would settle it, and prefer the question (owner
direction, 2026-12-15). Extractors that derive intent from syntax kept failing review on one more unlisted shape
([extracting intent from syntax](../learnings/detection-generalization/false-confirmations.md#extracting-intent-from-syntax);
[implementation plan](../project/implementation-plan.md#detection-generalization-direction);
[remediation learnings](../learnings/remediation-framework/README.md)).

When Go maps a saved answer to a strategy, the mapping MUST NOT add a verdict or change a status
([remediation strategies, rule 2](../specifications/scan/remediation-strategies/README.md#rules-for-every-specification-here)).
Statuses come from the operation policies and the fixed rules the
[analysis guides](../../docs/scan/analysis/README.md) define, such as the construction-practice finding shown as poor
practice. This standard does not change them; whether one should still apply to a form is the owner's decision
([round 5](../specifications/scan/sql-nosql-judgment.md#2026-12-14--round-5-recall-first-observations-only)).

## One rule for every language

Here "language" means programming language. Records, questions, answers, strategies and recommendations MUST state
one rule that holds in every supported programming language. Language, framework and library specifics live in
connectors and in language notes, which hold examples and library differences only. A selector keys on the finding
kind, the question and its closed answers and, where those cannot tell two repairs apart, one of the closed codes of
the [strategy index](../specifications/scan/remediation-strategies/01-strategy-index.md). It never keys on a language,
framework, driver, package, file, route or field
([remediation strategies, rules 1 and 3](../specifications/scan/remediation-strategies/README.md#rules-for-every-specification-here)).

Query languages keep their own content, stated once per query language (SQL text, MongoDB documents) and not per
driver, method or client form ([boundary](../learnings/detection-generalization/README.md#boundary-owner-2026-11-25),
owner, 2026-11-25).

Language neutral is the default. A weakness class that exists in only one ecosystem is the exception, and its record or
card MUST say so (owner direction, 2026-12-15).

## Compare tracing defects across readers

For each static analysis (SAST) tracing fix the author MUST state the failure without language
syntax. Which input, operation, protection or limit changes or disappears? The author MUST
reproduce it and pair it with a working control, then compare the equivalent operation in every
supported reader. A shared reader still needs each applicable language exercised.

The PR MUST point to the tested revision, command or named test and observed evidence per
language. Compare source and sink, dependencies, context, protection and gaps as applicable.
A reader without the operation needs a concrete reason. An untested applicable reader MUST
be identified as unverified and blocks Ready. Offline evidence says nothing about a paid verdict.

The author MUST explain whether a shared rule can consume the same facts from multiple readers.
Shared code SHOULD operate on proven facts. Syntax, binding and evaluation order belong to the
reader that can establish them.

After two unsuccessful attempts at a related defect the author MUST reassess the assumption
that failed, post the evidence and file or update a linked bug for the affected reader.
The lead MAY continue within the [review limits](pr-process.md#review-passes-run-in-series)
when the evidence supports the approach. Repeated variants call for a general solution
or a smaller claim. The handoff MUST include revision, minimal inputs, expected
and actual evidence, working control, code locations, attempts and their results, remaining
risk and the next check. A regression or unmet criterion in this PR still blocks it.

### Desired ✅

[Template placement](https://github.com/zazzcode/zazzles/issues/784) depends on what an earlier
field writes. JS and TS use EJS and Handlebars. [PHP](https://github.com/zazzcode/zazzles/issues/785)
uses Twig. Compare an emitted script opener with a literal opener and an escaped one. Share
tracking of emitted markup. Keep each engine's escape rules local. For [a Python closure](https://github.com/zazzcode/zazzles/issues/745),
compare rebinding after creation in JS and TS with PHP capture by value and by reference.
Keep Python's lookup timing local when the evidence shows different rules.

### Not desired ❌

A Python example passes. The author assumes the other readers agree or copies Python's
lookup rules into the shared parser without checking their different capture behavior.

## Facts are true of the lines they cite

Every fact MUST be literally true of the lines it cites. A fact about an absence says only what the scanner read and
within which bound: "not found within the bound" is a different record from "absent". When syntax cannot prove a
fact, a saved record says unknown. A fact records. It MUST NOT give, remove or suppress a verdict, and MUST NOT lean a
record toward safe. Protected needs evidence the scanner read: code the scanner could not follow is shown to the model
and bars Protected. A limit of the scanner is not a limit of a reader: it MUST NOT by itself keep a record from being
judged, and such a record is never Protected
([package origin](../learnings/detection-generalization/database-package-operations.md#recording-what-worked);
[SQL without a contract](../learnings/detection-generalization/sql-request-without-contract.md#what-it-shows);
[remediation evidence, rule 2](../specifications/scan/remediation-evidence/README.md#binding-owner-direction);
[round 5](../specifications/scan/sql-nosql-judgment.md#2026-12-14--round-5-recall-first-observations-only);
[database injection](../../docs/scan/analysis/database-injection.md)).

A saved fact is not a sent fact. When a fact may reach a request is in
[keep proven facts in the record](decision-model-requests.md#keep-proven-facts-in-the-record).

### Desired ✅

```text
a catch that neither stops nor replaces the value ("after it the value still holds the request value")
# kept in round 5: .zazz/specifications/scan/sql-nosql-judgment.md
```

### Not desired ❌

```text
a number or JSON placed in JavaScript text, closed schema output (filter and update data), …, constant-table lookups, …
# removed in round 5 as safe-leaning: .zazz/specifications/scan/sql-nosql-judgment.md
```

## Recall first; confidence informs

A potential weakness MUST stay visible, at least as Review. The remediation agent decides whether code needs a change.
A false finding shown as Review, Confirmed vulnerability or Confirmed data exposure is acceptable; a real one cleared
or pushed toward Protected is not (owner direction, 2026-12-14). Reduce a false finding with better evidence or a
better question, never by hiding, suppressing or downgrading it. Model confidence MUST NOT hide, skip, close,
downgrade or reorder an item, and no cut-off is added: wrong answers reach 0.98. The existing floor for a Protected
answer in two operation policies is not changed by this rule
([confidence in the packet](../../docs/agent/code-scan-evidence.md#hand-one-item-to-an-implementer);
[round 5](../specifications/scan/sql-nosql-judgment.md#2026-12-14--round-5-recall-first-observations-only);
[remediation strategies, rule 7](../specifications/scan/remediation-strategies/README.md#rules-for-every-specification-here);
[confidence](../learnings/detection-generalization/false-confirmations.md#confidence)).

## Questions to the model

Every request and question MUST follow [requests to the decision model](decision-model-requests.md). Specifications and
guides link it and do not restate it.

## Experiments and measurement

What applies only to requests and questions is in
[measure a change](decision-model-requests.md#measure-a-change-to-a-request-or-question).

Before the first paid request, write the pass rule and the exact request count, and do not change them. Replay saved
answers offline first, and resend only requests whose text changed. Each probe request sent outside a scan gets one
attempt, no retries and a hard stop at the approved count. A measurement made by running the scanner keeps the
transport retries for transient failures ([AGENTS.md](../../AGENTS.md#credentials-and-live-model-calls)). Include a
neutral control, the same request with one neutral sentence; a difference smaller than the control's is not a result.
Make labels from source before any answer is seen. Record every result, passed or failed, and keep or revert the
change by its rule ([experiment method](../learnings/detection-generalization/experiment-method.md);
[record reach experiment](../specifications/scan/remediation-strategies/03-record-reach-question.md#5-experiment-before-any-product-change)).

A result names the application, language, model and denominator; an unmeasured cell stays unmeasured. Applications
used in development are not evidence that a change generalizes, and a result says which were read during development.
Forms that the implementer wrote show that a path works, not how accurate it is. A change in recognition SHOULD be
tested on forms that another session wrote. The earlier rule also asked for an application nobody tuned for; the owner
dropped that part on 2026-11-27
([what does not count](../learnings/detection-generalization/experiment-method.md#what-does-not-count-as-evidence);
[forms another session wrote](../learnings/detection-generalization/database-package-operations.md#recording-what-worked);
[series contract §3](../specifications/scan/detection-generalization/contract.md#3-held-out-protocol);
[remediation strategies, rule 6](../specifications/scan/remediation-strategies/README.md#rules-for-every-specification-here)).
Take one full baseline first. Then, while iterating, scan one route or resolver (`--route`, or `--entry-kind` with
`--entry-id`), not the whole application (owner direction, 2026-12-15;
[iterative guide](../docs/scan-remediation-iterative-improvement-guide.md#repeat-the-pilot-on-each-application);
[entry selection](../../docs/scan/running-scans.md#common-entry-selection-and-tagged-checks)).

## Judge every finding

A scan MUST judge every finding that needs it, whoever runs it: end users and their agents leave every finding to the
judge, and to scan less they scan one route, GraphQL resolver or entry. The request-limiting parameter in the
contributor guide exists only for contributors testing and debugging scan functionality: it is left out of `--help`, no guide, example, installed file or workflow passes it, and a run that
uses it says it is a limited test run in every output (owner direction, 2026-12-15;
[judging without a cap](../specifications/scan/no-judge-cap.md); [contributor guide](../../docs/contributing.md)).

## One judge per scan

A scan MUST use one judge: one provider and one model, with no automatic fallback and no second model for some
records. Changing the project's judge needs every family measured on the new one. A wording moves answers differently
on each model, so results from two judges do not add up
([judge model comparison](../learnings/detection-generalization/judge-model-comparison.md#how-to-use-this);
[false confirmations, lead 3](../learnings/detection-generalization/false-confirmations.md#leads-in-order);
[AGENTS.md](../../AGENTS.md#credentials-and-live-model-calls)).

## One outcome for each claim

For the [six-outcome design](../specifications/report-shared-code-middleware/350-result-columns.md#what-the-six-columns-mean),
Code Scan MUST assign one final status per existing claim. An established disclosure of sensitive content
to an inappropriate destination MUST count as Exposed. Vulnerable and Exposed MUST have equal repair
priority. The evidence source, a check answer and the final status MUST remain distinct.

Reports, exports, review tools and the installed remediation skill MUST consume the shared meaning.
Each problem MUST count in one home only. Reports and the Agent MUST
[sequence all repairs by impact](../specifications/report-shared-code-middleware/350-repair-impact.md#sequence-repairs-by-impact).
Reach from registration alone MUST NOT imply a finding on each route.
A change MUST include a paired example, both readers, an export check and an installed routing check
for each affected outcome. Implementers MUST stop on an unexplained reclassification or lost caller.
The [Scan plan](../specifications/scan/result-outcomes/README.md) and
[Agent plan](../specifications/agent/result-outcomes/README.md) own migration and acceptance.

### Desired ✅

A verified credential emission can be Exposed with an unjudged check. The packet routes it to repair.
The reviewer checks the affected output and callers using synthetic data.

### Not desired ❌

A field name alone becomes a confirmed disclosure, or an installed skill leaves a proven disclosure
out of the repair list because the model did not run.

## Saved records are contracts

`findings.json` has two readers: the scanner's saved-report validation and the Agent reader in
`agent/internal/codescan`. **Saved reports are not kept compatible across versions.** A reader supports the version its own build writes:

- Both readers change in the same change. A saved fact MAY be required or renamed.
- A reader given a report of another schema, presentation or rule version says so once, names the version and asks for a
  rescan with this build. It MUST NOT convert, regenerate or fall back.
- Published samples and pinned captures are regenerated by the change that changes them.
- `scan-run.json` stays closed. A new final status MUST be admitted in the existing `findings_by_status` map and both validators. No new top-level field is added. Request bytes, Finding IDs and Use IDs MUST stay unchanged unless the change is about them.
  Work IDs MUST stay stable on identical findings bytes. Regenerated reports MUST validate their own digest-bound IDs.
- Inside a report of this build, a value of an open saved string that no table knows, such as a new protection word, is
  kept and read as not judged, never rejected.

Earlier contracts that kept older reports readable are history
([shared contracts](../specifications/scan/remediation-evidence/README.md#shared-contracts);
[wire versions](../../docs/scan/interpreting-results.md#evidence-wire-versions-and-historical-judgments)).

### Not desired ❌

```text
A reader meets a report without setting_scope, fills the scope in from the scope text of an older
build and shows the page as if this build had scanned it.
# converts an older report; say that it is another version and ask for a rescan instead
```

## Reaching a target application

Everything an agent needs to act on a finding MUST reach a new target application through the installer, with no
Zazzles checkout afterward: the tools, the guidance, the strategy cards, and the meaning of each field, question and
answer they show (owner direction, 2026-12-15). The scanner is not installed: the operator runs it. Installed guidance
says which field to read and what it does not prove. It never names a sample or a finding count. A change to installed
guidance names its reference file and install test
([reaching a new application](../specifications/scan/remediation-strategies/README.md#reaching-a-new-application);
[answer meanings](../specifications/scan/remediation-strategies/05-answer-meanings.md);
[installed guidance](../specifications/scan/remediation-evidence/README.md#installed-guidance)).

### Not desired ❌

```text
A packet row says request_control = operator, and nothing installed in a target application says
what that means.
# .zazz/specifications/scan/remediation-strategies/05-answer-meanings.md
```

## Name the database

Records, guides, questions and reports MUST name the database and the path to it, never "NoSQL" alone. MarsDB is not
MongoDB, and Prisma filters compile to SQL. Write "MongoDB, through Mongoose" or "Amazon DynamoDB"; "AWS NoSQL" is not
a name ([naming rule](../learnings/detection-generalization/README.md#naming-rule-always-name-the-nosql-database)).
