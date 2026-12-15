---
last_updated_at: 2026-12-15
---

# Scan design

This standard governs how Code Scan finds operations, records facts, asks the decision model, saves results and
recommends repairs. It holds the rules that apply across weakness families; the
[analysis guides](../../docs/scan/analysis/README.md) own the judgment rules of each family. It applies to scanner
code, the analysis guides, Code Scan specifications and the installed remediation references. Each rule states a
decision already made and links the place that owns its evidence; it does not repeat the working rules, counts or
catalogs it links. How work on the project is done is in [project preferences](project-preferences.md).

## General patterns, not sample fixes

A change MUST be described as a pattern that can occur in any application: the code shape, the evidence and the
question. Names from a sample (application, route, helper, field, collection) and expected labels MUST NOT enter
runtime logic, prompts, guidelines, installed guidance or test fixtures. Fixtures are synthetic. Measurements MAY name
samples. A fix shaped by one sample passes on that sample and says nothing about the next one
([calibration](../../docs/scan/analysis/calibration.md);
[remediation evidence, rule 3](../specifications/scan/remediation-evidence/README.md#binding-owner-direction)).

When the scanner changes, the answer-key rows and per-record results of a development sample are read last, as an
acceptance check, never as a design input
([series contract §3](../specifications/scan/detection-generalization/contract.md#3-held-out-protocol)). A remediation
pilot still works through its own scan's baseline, and only a separate evaluator reads the key
([keep evaluation separate](../../docs/agent/scan-remediation-iterative-improvment-guide.md#keep-evaluation-separate)).

Accept known safe forms instead of listing dangerous ones, from the start. Slices that listed dangerous shapes failed
review each time on one more shape
([working with agents](../learnings/remediation-framework/working-with-agents.md#reviews)).

## Go establishes facts, the model judges

Go MUST find the operation and the request value by structure and state the binding as a fact. The decision model
says what the operation does and whether the request controls it. Go keeps the inbound and outbound connectors, entry
points, flow and the checks that evidence is sound. Before writing an extractor or a rule for one language, framework,
driver or library, ask whether a closed question to the model would settle it, and prefer the question (owner
direction, 2026-12-15). A new driver, ORM or library SHOULD need no scanner change, or as little as possible (owner
direction, 2026-11-25). Extractors that derive intent from syntax kept failing review on one more unlisted shape
([implementation plan](../project/implementation-plan.md#detection-generalization-direction);
[technical approach](../../docs/technical-approach.md#generalize-detection-instead-of-listing-every-library);
[working rules 1 and 2](../learnings/detection-generalization/README.md#the-working-rules-what-to-send-the-judge-and-what-to-ask);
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
driver, method or client form ([working rule 2 and the boundary](../learnings/detection-generalization/README.md#boundary-owner-2026-11-25),
owner, 2026-11-25).

Language neutral is the default. A weakness class that exists in only one ecosystem is the exception, and its record or
card MUST say so (owner direction, 2026-12-15).

## Facts are true of the lines they cite

Every fact MUST be literally true of the lines it cites. A fact about an absence says only what the scanner read and
within which bound: "not found within the bound" is a different record from "absent". When syntax cannot prove a
fact, a saved record says unknown. A fact records. It MUST NOT give, remove or suppress a verdict, and MUST NOT lean a
record toward safe. Protected needs evidence the scanner read: code the scanner could not follow is shown to the model
and bars Protected ([working rules 3 and 10](../learnings/detection-generalization/README.md#the-working-rules-what-to-send-the-judge-and-what-to-ask);
[remediation evidence, rule 2](../specifications/scan/remediation-evidence/README.md#binding-owner-direction);
[round 5](../specifications/scan/sql-nosql-judgment.md#2026-12-14--round-5-recall-first-observations-only);
[database injection](../../docs/scan/analysis/database-injection.md)).

A request leaves out what cannot be computed, because "not established" made the judge doubt true findings (working
rule 8). Proven facts stay out of the request as text: an added fact hits its target and moves other answers on both
models (working rule 9a). The one measured exception is a fact that replaces a sentence it contradicts. A new saved
fact is reported, not sent. It reaches a request only when a specification says so, with a new wire version and a
paid re-measure. Sentences a specification already sends stay under that specification's measurement
([remediation evidence, rule 5](../specifications/scan/remediation-evidence/README.md#binding-owner-direction)).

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
A false finding shown as Review or Confirmed is acceptable; a real one cleared or pushed toward Protected is not
(owner direction, 2026-12-14). Reduce a false finding with better evidence or a better question, never by hiding,
suppressing or downgrading it. Model confidence MUST NOT hide, skip, close, downgrade or reorder an item, and no
cut-off is added: wrong answers reach 0.98. The existing floor for a Protected answer in two operation policies is not
changed by this rule
([confidence in the packet](../../docs/agent/code-scan-evidence.md#hand-one-item-to-an-implementer);
[round 5](../specifications/scan/sql-nosql-judgment.md#2026-12-14--round-5-recall-first-observations-only);
[remediation strategies, rule 7](../specifications/scan/remediation-strategies/README.md#rules-for-every-specification-here);
[working rule 19](../learnings/detection-generalization/README.md#the-working-rules-what-to-send-the-judge-and-what-to-ask)).

## Questions to the model

Every request and question MUST follow the
[working rules](../learnings/detection-generalization/README.md#the-working-rules-what-to-send-the-judge-and-what-to-ask).
Specifications and guides link them and do not restate them. The recorded evidence shows three broken most often:

- **Send everything the answer depends on (rule 4).** 19 of 128 requests lacked a definition the handler used, and an
  unstated library or conversion caused 6 of 30 false or arguable findings.
- **Keep proven facts out of the request as text (rule 9a).** See the section on facts above.
- **Ask the thing you mean, and put each negative condition in the choice that carries it (rules 14 and 15).** A choice
  or contract sentence literally true of a safe form caused 7 of 30 false or arguable findings.

(Sources: [false confirmations](../learnings/detection-generalization/false-confirmations.md#causes);
[request wording](../learnings/detection-generalization/request-wording-and-agreement.md).)

### Desired ✅

```text
Is there an input that changes the operation beyond what the code lists?
# .zazz/learnings/detection-generalization/README.md, rule 14
```

### Not desired ❌

```text
What can the request control?
# answered "the name" for a request that picks one of two listed names: same source, rule 14
```

## Experiments and measurement

Before the first paid request, write the pass rule and the exact request count, and do not change them. Replay saved
answers offline first, and resend only requests whose text changed. Each probe request sent outside a scan gets one
attempt, no retries and a hard stop at the approved count. A measurement made by running the scanner keeps the
transport retries for transient failures ([AGENTS.md](../../AGENTS.md#credentials-and-live-model-calls)). Include a
neutral control, the same request with one neutral sentence; a difference smaller than the control's is not a result.
Make labels from source before any answer is seen. Record every result, passed or failed, and keep or revert the
change by its rule ([experiment method](../learnings/detection-generalization/experiment-method.md);
[working rule 17](../learnings/detection-generalization/README.md#the-working-rules-what-to-send-the-judge-and-what-to-ask);
[record reach experiment](../specifications/scan/remediation-strategies/03-record-reach-question.md#5-experiment-before-any-product-change)).

A result names the application, language, model and denominator; an unmeasured cell stays unmeasured. Applications
used in development are not evidence that a change generalizes, and a result says which were read during development
([remediation strategies, rule 6](../specifications/scan/remediation-strategies/README.md#rules-for-every-specification-here)).
Take one full baseline first. Then, while iterating, scan one route or resolver (`--route`, or `--entry-kind` with
`--entry-id`), not the whole application (owner direction, 2026-12-15;
[iterative guide](../../docs/agent/scan-remediation-iterative-improvment-guide.md#repeat-the-pilot-on-each-application);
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

## Saved records are contracts

`findings.json` has two readers: the scanner's saved-report validation and the Agent reader in
`agent/internal/codescan`. A new saved fact MUST be optional and additive, and both readers validate it in the same
change. `scan-run.json` is closed and gets no new field. Request bytes, Finding IDs, Use IDs and work IDs MUST stay
unchanged unless the change is about them. Saved reports are never regenerated, and older reports keep validating
([shared contracts](../specifications/scan/remediation-evidence/README.md#shared-contracts);
[wire versions](../../docs/scan/interpreting-results.md#evidence-wire-versions-and-historical-judgments)).

### Not desired ❌

```text
A role derived from a field that old reports already contain (XSSFacts.OutputContext) would make
both readers reject every old pair.
# rejected design: .zazz/specifications/scan/remediation-evidence/02a-operand-positions-record.md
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
