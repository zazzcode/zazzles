---
last_updated_at: 2026-12-16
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

## The goal: general patterns and the decision model

Code Scan MUST detect with general patterns and the decision model, and need as little framework, library or database
specific code as possible. Each specific adapter has to follow the methods, options and versions of its library, and that
is an upkeep burden. A new driver, ORM or library SHOULD need no scanner change (owner direction, 2026-11-25 and
2026-12-15;
[what was learned](../learnings/detection-generalization/README.md);
[technical approach](../../docs/technical-approach.md#generalize-detection-instead-of-listing-every-library)).

### Frameworks and libraries: the general rule first

**Always build the general solution for a pattern,** in every language. Support for one library after the other is a maintenance spiral without
an end (owner, 2026-12-16). So before code names a framework or library, the specification MUST answer two questions:

- **Which pattern is this, and which rule finds it without the name?** Build and test that rule first, on at least three libraries that
  share the pattern.
- **What does the name add?** Specific code MAY add precision, such as the order in which hooks run. It MUST NOT be needed to find an entry
  or a dangerous call: without it the result stands in Review.

This holds for connectors too, where data enters or leaves. Those that exist keep their support
([boundary](../learnings/detection-generalization/README.md#boundary-owner-2026-11-25), owner, 2026-11-25); a new one needs the two answers.

### When something is not detected

First find the stage that fails: no entry, no record, a record that is not sent, or a wrong answer. A wrong answer is
handled under [requests to the decision model](decision-model-requests.md). For a missing entry or record, use the first step
that works, in this order (owner, 2026-12-15):

1. **What the language or a public standard defines:** a call, an assignment, an import, statement text in a query
   language, a cookie attribute.
2. **The project's own code and data models:** follow its helpers and modules, and read its model definitions and
   associations.
3. **The package a value comes from, with a closed question.** Go traces the value to the import and states that as a
   fact. The model says what the operation does. A package costs one table line and no list of its methods.
4. **Specific code for one framework, library or database.** The specification MUST say why steps 1 to 3 do not do it.
   Accepted reasons are evidence that a question cannot compute, such as which argument is bound or which hook surely runs, and a
   rule that stands only in a configuration file (lead default, 2026-12-15, open to the owner's revision). "It is a connector" is no longer
   a reason (owner, 2026-12-16).

How a change is then made is in [analyzers](analyzers.md#decide-change-bind-add-a-form-or-create).
[What each step has given so far](../learnings/detection-generalization/README.md#when-something-is-not-detected-how-to-decide)
is in the learnings.

### Desired ✅

```text
A call that no driver contract records is recorded when an argument is SQL statement text.
# step 1, no driver named: .zazz/specifications/scan/detection-generalization/21-sql-text-records.md
```

### Not desired ❌

```text
A list of driver forms, 683 lines: 0 of 30 on the second batch of routes.
# .zazz/learnings/detection-generalization/database-package-operations.md

A route reader for Fastify and Hapi alone. Koa, Hono and Restify write the same call and stayed unread.
# .zazz/learnings/detection-generalization/finding-routes-of-node-servers.md
```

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

## How far to trace

Tracing finds the dangerous call, the input that reaches it and the code between them. It MUST NOT be used to prove in Go
that a value is safe (owner direction, 2026-12-16).

1. **Start at the dangerous call.** When the call itself makes the value safe, stop there. `db.execute("... WHERE email = ?", [email])` is
   protected for SQL, although nothing was sanitized.
2. **Otherwise trace back only to collect the code** between the input and the call: the handler, the functions on the way, sanitizing and
   validation.
3. **The model decides** whether that code allows an exploit, with a closed question about the operation, such as "Can an input change this
   command?".
4. **Code that was not read is shown as a limit**, and the result is then never Protected.

Validation protects when what it lets through cannot break out of the place of use. The allowed characters decide, not the name of the check.
For a value inside quotes in SQL text, a general email check lets `o'brien@example.com` through and does not protect. A check that allows
only `[A-Za-z0-9._-]`, one `@` and a domain does. So the model MUST see the check itself and the place of use. The check counts only when it
covers the whole value, runs on every way to the call, stops the request when it fails, and the checked value is the one that is used.

A protection holds for its own claim only. A bound parameter does not protect the same value in HTML, and does not decide whose
order a user may read.

**Warning sign:** a change needs a list of all the ways in which code can do something, such as change a variable or send a value, and a
review finds one more way. Stop, and do not add that way. Ask whether the call itself shows the answer, or whether a closed question to the model settles it.

### Desired ✅

```text
logging.info("posted, key length %s", len(key)): the line itself shows that everything in it is harmless. Protected.
logging.info("posted %s, key length %s", payload, len(key)): it does not. Review, and the model gets the code.
# .zazz/specifications/scan/python-log-calls.md, rule 1
```

### Not desired ❌

```text
A list of every form that can change payload, about 1,900 lines of Go for three languages. Two reviews in a row found
one more form: payload["hook"] = key, then for m in payload["messages"]: m["auth"] = key.
# removed in pull request 258
```

## Following more code only adds records

When the scanner starts to follow code that it did not follow before, the change MUST only add records. Every earlier
record stays, with the same or more request sources, and none moves closer to Protected. A call that was followed before
keeps its behavior, and a newly followed call keeps the value it had while it was not followed. A record may be replaced
only by a named other record that carries the same fact. Less uncertainty about a value can hide a weakness elsewhere
([following more code](../learnings/detection-generalization/following-calls.md), 2026-12-15). Show it with the scanner run
with the change off and on
([how to compare](../learnings/detection-generalization/experiment-method.md#compare-with-the-change-off-and-on)).

### Desired ✅

```text
Every record of the scan with the lookup off is still there with it on, with the same or more sources and no status
closer to Protected. Only a validation record may fold into the new operation record of its field.
# scan/internal/langjs/module_lookup_property_test.go (PR #231)
```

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
A false finding shown as Review or Confirmed is acceptable; a real one cleared or pushed toward Protected is not
(owner direction, 2026-12-14). Reduce a false finding with better evidence or a better question, never by hiding,
suppressing or downgrading it. Model confidence MUST NOT hide, skip, close, downgrade or reorder an item, and no
cut-off is added: wrong answers reach 0.98. The existing floor for a Protected answer in two operation policies is not
changed by this rule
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
