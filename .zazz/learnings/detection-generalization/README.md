# Learnings: detecting with general patterns and the decision model

**The goal (owner).** "One of our goals was to leverage the decision model and general patterns to not need to implement framework or
database specific support, or at least minimize it, since that is an upkeep burden" (2026-12-15). A new driver version, ORM
or validation library should need no scanner change, or as little as possible, and improving should be easy (2026-11-25). Other
scanners have rule packs; Code Scan has the decision model as the judge. The way there may differ by language.

**Why it matters.** Every adapter for one library has to follow that library's methods, options and versions. A list is never complete:
683 lines of driver forms found [0 of 30](database-package-operations.md#recording-what-did-not-work-or-cost-more-than-expected) on code
they were not written for. Code that uses a library outside the list can give no record at all, and then nothing in the report
points to it ([what lists cost](package-knowledge.md#what-lists-of-libraries-cost-2026-12-15)).

**Where the rules are.** These pages show why we believe something. What to do is in two standards:
[scan design](../../standards/general-detection.md#the-goal-general-patterns-and-the-decision-model) (goal, order of decisions, what is
recorded, statuses, experiments) and [requests to the decision model](../../standards/decision-model-requests.md) (what is sent, how a
question is written, how a change is measured). Nothing here approves work.

**What is still open.** Precision. The series bar is 95% of Confirmed records true. On the MongoDB lab Gemini reached 93% and
`gpt-6-luna` 75%; no vulnerable route was Protected on either
([judge model comparison](judge-model-comparison.md)). Lab results do not show accuracy on other code.

## When something is not detected: how to decide

[Scan design](../../standards/general-detection.md#when-something-is-not-detected) owns the order. First find the stage that fails, then try
the general ways before specific code. This is what each has given so far:

| Step | What we know | Read |
|---|---|---|
| Is there an entry at all? | Entries are the first layer everywhere. One application had 1 entry and 0 records until two general entry rules existed; then 20 entries and 30 records | [What did not work](database-package-operations.md#recording-what-did-not-work-or-cost-more-than-expected) |
| 1. What the language or a standard defines | SQL statement text in an argument found 159 of 159 contract records that can be an injection, in three languages, without a driver name | [SQL by its text](sql-driver-independence.md#recognition-by-the-sql-text-in-the-argument) |
| 2. The project's own code and data models | Following a call into another file recorded four missed queries. Reading the association to the account model replaced a guess from a field name | [Following calls](following-calls.md), [results 22](../../evaluation/detection-generalization-results/22.md) |
| 3. Package origin with a closed question | 0 to 57 of 57 vulnerable lab routes recorded, with one table line for the package | [Package origin](database-package-operations.md), [package knowledge](package-knowledge.md) |
| 4. Specific code, last | Worth keeping where it computes evidence that a question cannot: moving two document libraries to the general request took Juice Shop from 6 of 7 found to 4 of 7 (Gemini) | [Request wording](request-wording-and-agreement.md#baseline-and-the-four-variants) |

## Index by question

| You want to | Read |
|---|---|
| Find a dangerous call of a package that no list names | [Operations known by their name](operations-known-by-name.md#what-is-built) |
| Record a new kind of operation | [SQL by its text](sql-driver-independence.md#recognition-by-the-sql-text-in-the-argument) if its argument is text in a query language; [package origin](database-package-operations.md#recording-what-worked) if not |
| Find out why a library is not recognized, or support a new one | [Package knowledge](package-knowledge.md#what-is-known-by-area) |
| Add a database or query language | [NoSQL databases](package-knowledge.md#nosql-databases) |
| Follow a call, helper or module that is not followed today | [Following calls](following-calls.md#what-happened) |
| Find routes of a Node framework, or support a new one | [Routes of Node servers](finding-routes-of-node-servers.md#must-each-framework-have-its-own-code) |
| Find out why safe code is confirmed | [False confirmations](false-confirmations.md#causes) |
| Let a finding be Confirmed behind a check that is too weak, such as "starts with" | [Checks that read only a part of a text](partial-text-checks.md) (three ways failed) |
| Decide whether to accept an answer that our rules held back | [When our rules overrule the model](overruled-answers.md) |
| Correct a wrong answer of the model | [The order that worked](judge-model-comparison.md#how-to-use-this), then [what the errors were](document-operation-request.md#judging-what-the-experiments-showed) |
| Decide what to send, or make a request smaller | [Judge requests](judge-requests.md#size) |
| Add a fact to a request | [Before you add a fact](facts-in-requests.md#before-you-add-a-fact) |
| Change a question or its choices | [What wording does](request-wording-and-agreement.md#the-findings) |
| Let the model judge a whole log line | [One question about a log line](log-line-question.md#the-question) (tested, not built) |
| Find a weakness in middleware that holds no dangerous call | [What a middleware function does](middleware-behavior-questions.md) (tested, not built) |
| Judge a record that has no library contract | [SQL without a contract](sql-request-without-contract.md#what-it-shows) |
| Use or compare confidence | [Confidence](false-confirmations.md#confidence), [certainty](judge-requests.md#certainty) |
| Ask who may reach a stored record | [Record reach](record-reach.md#what-it-teaches) (the first attempt failed) |
| Compare or change the judge | [Judge model comparison](judge-model-comparison.md#four-applications-all-families-with-a-label-2026-12-15) |
| Prove that a change helps | [Experiment method](experiment-method.md#rules-used) |
| Prove that a change to the scanner loses nothing | [Compare with the change off and on](experiment-method.md#compare-with-the-change-off-and-on) |
| Pick the next piece of work | [Open leads](open-leads.md) |

## What was accepted and what was not

| Strategy | Accept | Why | Detail |
|---|---|---|---|
| Recording by package origin: follow the call's receiver back to the package import | **Yes** | 0 to 57 of 57 vulnerable lab routes recorded; held on NodeGoat; no record changed in nine other samples | [Package origin](database-package-operations.md#recording-what-worked) |
| Recording SQL by its statement text, with no driver named | **Yes** | 26 of 27 injectable driver forms Confirmed against 8 before, no bound twin Confirmed: Gemini, on forms the implementers wrote. On `gpt-6-luna` two bound forms were Confirmed until the bound parameter guard was applied | [SQL driver independence](sql-driver-independence.md#records-made-with-no-contract-judged) |
| Entry connectors: an Express app passed to a module, method handlers, Next.js wrappers | **Yes** | NodeGoat went from 1 entry to 20. This helps every family | [Package origin](database-package-operations.md#recording-what-did-not-work-or-cost-more-than-expected) |
| A request built for the one question, with the reworded question (protocol v2) | **Yes** | The best judged result on both models against what existed before: 16 Confirmed to 46 on gpt-6-luna, 52 on Gemini | [The MongoDB request](document-operation-request.md#strategies-what-works-what-shows-promise-what-does-not) |
| Scanner reading limits shown to the model; such a record is never Protected | **Yes** | No true finding was marked Protected in any scanner run | [Package origin](database-package-operations.md#recording-what-worked) |
| Following more calls, where only records are added | **Yes**, in review | Four missed queries recorded in twelve applications; no record lost. Twelve input validation records of one application became part of the new query records of the same field | [Following calls](following-calls.md) |
| Facts in the request: three kinds with their own measurement | **Yes, case by case** | PHP operands, owner keys, MongoDB observations. A fourth, the place in SQL text, was removed on 2026-12-28 | [Facts in a request](facts-in-requests.md#every-attempt) |
| Proven value facts, flow facts, paths or stopping tests added to the request | **No** | Each fixed its target and changed unrelated answers, on both models | [Facts in a request](facts-in-requests.md), [request wording](request-wording-and-agreement.md) |
| Proving what a function's result contains | **No** | Failed three review passes and took exponential time | [Following calls](following-calls.md#what-happened) |
| Extracting the intent of code from its syntax | **No** | Three slices, each with open findings after three reviews | [False confirmations](false-confirmations.md#extracting-intent-from-syntax) |
| Mongoose and MarsDB records moved to the generic request | **No** | Juice Shop 6 of 7 found became 4 of 7 (Gemini). Keep the evidence an existing contract computes | [Request wording](request-wording-and-agreement.md#baseline-and-the-four-variants) |
| Accepting every answer "vulnerable" that our evidence rules held back | **No** | 9 more known weaknesses detected, 19 more false positives, on saved answers of six applications (Gemini) | [Overruled answers](overruled-answers.md) |
| Confirming a command behind a check of only a part of its text | **No** | 6 of 6 weak programs Confirmed, and 3 of 6 safe ones (Gemini). A stricter rule still missed protections in three reviews, and covers 0 of 45 commands in 23 applications | [Checks of a part of a text](partial-text-checks.md) |
| Confirm only when two wordings agree | **No** | 93.5% against 92.5%, four true findings lost, twice the requests | [Why agreement failed](request-wording-and-agreement.md#why-agreement-failed) |
| A second question, or a second model, for weak answers | **No** | Both failed the rule fixed before the run | [False confirmations](false-confirmations.md#result-of-lead-1-the-second-question-2026-12-15) |
| One general question about which records a request can reach | **No** | `gpt-6-luna` found 16 of 32 and closed 16; Gemini found 20 of 32 | [Record reach](record-reach.md) |
| More questions, a confidence cut-off, a list of driver forms | **No** | Each was worse or found nothing on code it was not written against | [The MongoDB request](document-operation-request.md#strategies-what-works-what-shows-promise-what-does-not) |

## The pages

"Lab" is one Next.js application of near-twin safe and vulnerable routes, read during development. All applications named in
these pages were used for development unless a page says otherwise.

| Page | Holds | How firm | Date | What is newer |
|---|---|---|---|---|
| [Database package operations](database-package-operations.md) | Recording calls by the package their receiver comes from; what that cost | Recording is firm: lab, NodeGoat, 52 forms by another session. One package, JavaScript only | 2026-11-26 | Merged since |
| [The MongoDB request](document-operation-request.md) | Every experiment with that request, in order | Focused request: several runs, both models. The 93% is one lab and one draw | 2026-11-26 | Protocol v3 adds observations (2026-12-14); an unsure answer on a stored document is Review (2026-12-15) |
| [SQL driver independence](sql-driver-independence.md) | Which drivers are recognized; text against origin; recording with no contract | Twelve development samples, 27 forms by the implementers. No application with an unknown driver | 2026-11-26 | The recorders are in the scanner, so "today" in the older sections means before that |
| [SQL without a contract](sql-request-without-contract.md) | The same records judged with and without the driver contract; the Protected floor | One run and one wording for each round, Gemini | 2026-11-26 | The placement statement for the escaped, unquoted value was removed on 2026-12-28 ([why](facts-in-requests.md)) |
| [Package knowledge](package-knowledge.md) | What generalizes by area, the databases asked for next, what lists cost | Package question: forms by the implementer only. Lists: twelve applications, one count ([record](../../evaluation/application-scans-20261215.md)) | 2026-11-25, 2026-12-15 | SQL text records replace the package question for SQL; the native MongoDB driver is supported |
| [Following calls](following-calls.md) | Why following more code may only add records | One change in one language, five review passes, the last one passed, twelve applications offline | 2026-12-15 | |
| [The same weakness, written another way](same-weakness-same-result.md) | How often the way of writing decides whether a weakness is seen, with a number to repeat, and what was proposed | 583 small programs chosen by a reader of our code; 34 pull requests read by one agent | 2026-12-23 | Nothing is built or decided |
| [Operations known by their name](operations-known-by-name.md) | Finding a dangerous call of an unknown package by its name, and the question whether it is the operation | Python, forms by the implementer and a reviewer, offline; the question: `gemini-decision-1`, 8 requests, one run | 2026-12-17 | 8 of 8 answers right; look-alikes stay in Review, never Not Applicable |
| [PHP operations known by their name](php-operations-known-by-name.md) | The sets of the PHP slice (49 weaknesses, two batches of own forms), what stays quiet, what reviews 1 to 3 changed, the file question and one wording round for it | Sets by the implementer and the reviewer, scanned without a model; five small paid checks on `gemini-decision-1` (SQL parts 2 of 2, file question 6 of 7, redirects, requests and HTML 10 of 10, HTML with the new contract text 3 of 3, wording round reverted); applications only show that nothing was lost | 2026-12-17 | |
| [Routes of Node servers](finding-routes-of-node-servers.md) | Why a call that looks like a route leaves a gap when its server is not known, and which Node frameworks this fits | Two review passes on written examples; no application with Fastify or Hapi | 2026-12-16 | |
| [Judge requests](judge-requests.md) | Size, content, certainty, stability, comments in code | `gpt-6-luna`, several rounds; comments: ten records, one run | 2026-11-25, 2026-12-15 | PHP facts are sent since PR 52 |
| [Facts in a request](facts-in-requests.md) | Every fact tried in a request, kept or not | Seven attempts, each one run or a few; both models | 2026-11-25 to 2026-12-15 | It replaces "a fact helped once" |
| [Request wording and agreement](request-wording-and-agreement.md) | What a change of text does to other answers; why asking twice does not help | Gemini, four variants, four applications | 2026-11-26 | Other facts were kept later |
| [False confirmations](false-confirmations.md) | Why safe code is confirmed; confidence; the failed second question | `gpt-6-luna`, four applications, three languages, mostly one labeler | 2026-12-15 | |
| [Checks that read only a part of a text](partial-text-checks.md) | Three ways to confirm a command behind a "starts with" check, and why each fell | 12 small programs, one run, Gemini; the other two ways only by review, without a model | 2026-12-24 | Nothing is built. The wrong allow-list text is open |
| [Record reach](record-reach.md) | One question on record access that failed its test | Both models, 91 check records, mostly PHP | 2026-12-15 | |
| [Judge model comparison](judge-model-comparison.md) | Gemini and `gpt-6-luna` on identical requests | Lab, NodeGoat, then 245 requests in four applications | 2026-11-26 to 2026-12-15 | The 2026-12-15 section replaces "one family only" |
| [One question about a log line](log-line-question.md) | Whether the model can judge everything that a log call writes | `gpt-6-luna`, 101 requests, one wording, cases by the author of the question, no control | 2026-12-16 | |
| [Experiment method](experiment-method.md) | How a result becomes believable, and the mistakes made | Practice of all rounds | 2026-11-25, 2026-12-15 | Held-out applications are no longer required (2026-11-27) |
| [Open leads](open-leads.md) | What could become a change, with its state | Ideas | 2026-11-26, state of 2026-12-15 | The state column |

The operation-level tables are in the [results](../../evaluation/detection-generalization-results/), the plan of the series in its
[specifications](../../specifications/scan/detection-generalization/README.md), how it is built in
[query judgment](../../architecture/query-judgment.md), and the short public account in the
[technical approach](../../../docs/technical-approach.md#generalize-detection-instead-of-listing-every-library).

## The working rules: what to send the judge, and what to ask

Until 2026-12-15 this section held the rules, with numbers that other documents cite. They were split: what to do went to the
standards, and what was measured is in the pages above. The owner's reading behind them (2026-11-25): generalized identification
is mostly a matter of sending correctly crafted information and asking the correct question. The measurements agree: request and
question took MongoDB detection from 0 of 57 to 52 of 57 with 4 false positives. One addition: on identical evidence the model still
moved precision from 73% to 88%, so compare models once the request is right.

In the table, "Design" is [scan design](../../standards/scan-design.md) and "Requests" is
[requests to the decision model](../../standards/decision-model-requests.md).

| Old rule | It said | Rule now | Evidence |
|---:|---|---|---|
| 1 | The scanner states the binding; never ask whether the judge knows a package | [Requests, binding](../../standards/decision-model-requests.md#state-the-binding-ask-about-the-operation) | [Package knowledge](package-knowledge.md#rules-that-held) |
| 2 | Knowledge is stated once per query language | [Design, one rule for every language](../../standards/scan-design.md#one-rule-for-every-language) | [Package knowledge](package-knowledge.md#nosql-databases) |
| 3 | A fact records and never gives, removes or suppresses a verdict | [Design, facts](../../standards/scan-design.md#facts-are-true-of-the-lines-they-cite) | [The MongoDB request](document-operation-request.md) |
| 4 | Send everything the answer depends on | [Requests, send everything](../../standards/decision-model-requests.md#send-everything-the-answer-depends-on) | 19 of 128 requests lacked a definition ([the MongoDB request](document-operation-request.md#strategies-what-works-what-shows-promise-what-does-not)); [false confirmations](false-confirmations.md#causes) |
| 5 | Send how the receiver is defined, as source | [Requests, send everything](../../standards/decision-model-requests.md#send-everything-the-answer-depends-on) | [The MongoDB request](document-operation-request.md#strategies-what-works-what-shows-promise-what-does-not) |
| 6 | Say what a request value can be | [Requests, send everything](../../standards/decision-model-requests.md#send-everything-the-answer-depends-on) | [The MongoDB request](document-operation-request.md#strategies-what-works-what-shows-promise-what-does-not) |
| 7 | Nothing may contradict the question | [Requests, nothing against](../../standards/decision-model-requests.md#send-nothing-that-argues-against-the-question) | [Judge requests](judge-requests.md#content) |
| 8 | Leave out what cannot be computed | [Requests, nothing against](../../standards/decision-model-requests.md#send-nothing-that-argues-against-the-question) | [Judge requests](judge-requests.md#content) |
| 9 | A fact comes from a narrow pattern that fails closed | [Requests, facts](../../standards/decision-model-requests.md#keep-proven-facts-in-the-record) | [Facts in a request](facts-in-requests.md#soundness) |
| 9a | Keep proven facts out of the request | [Requests, facts](../../standards/decision-model-requests.md#keep-proven-facts-in-the-record) | [Facts in a request](facts-in-requests.md) |
| 9b | A library with its own contract does not gain from the generic request | Stays a learning: one run on Gemini | [Request wording](request-wording-and-agreement.md#baseline-and-the-four-variants) |
| 10 | A scanner limit is not a limit of a reader; bar only Protected | [Design, facts](../../standards/scan-design.md#facts-are-true-of-the-lines-they-cite), as a MUST | [Package origin](database-package-operations.md#recording-what-worked), [SQL without a contract](sql-request-without-contract.md#what-it-shows) |
| 11 | One purpose per request | [Requests, one purpose](../../standards/decision-model-requests.md#a-request-for-one-purpose) | [The MongoDB request](document-operation-request.md), [judge requests](judge-requests.md#size) |
| 12 | Do not trim a general request | [Requests, one purpose](../../standards/decision-model-requests.md#a-request-for-one-purpose) | [Judge requests](judge-requests.md#size) |
| 13 | One closed verdict question | Closed: [Requests, question](../../standards/decision-model-requests.md#write-the-question-and-its-choices). "Only one, never in parts" stays a learning: one probe on `gpt-6-luna` | [The MongoDB request](document-operation-request.md#judging-what-the-experiments-showed) |
| 14 | Ask the thing you mean | [Requests, question](../../standards/decision-model-requests.md#write-the-question-and-its-choices). The gain of one wording stays a learning | [Request wording](request-wording-and-agreement.md#ask-the-thing-you-mean) |
| 15 | Put negative conditions in the choice that carries them; safe outcomes are choices | [Requests, question](../../standards/decision-model-requests.md#write-the-question-and-its-choices) | From practice; no measurement is recorded. [False confirmations](false-confirmations.md#causes) shows related causes |
| 16 | A wording moves the operating point, differently per model | [Requests, measure](../../standards/decision-model-requests.md#measure-a-change-to-a-request-or-question) | [Request wording](request-wording-and-agreement.md) |
| 17 | Pass rule first; resend only what changed | [Design, experiments](../../standards/scan-design.md#experiments-and-measurement) | [Experiment method](experiment-method.md) |
| 18 | A judge can repeat itself and still depend on the text; count what every variant agrees on | Stays a learning: the repeats are one lab | [Request wording](request-wording-and-agreement.md#what-the-borderline-set-looks-like) |
| 18a | Agreement of two wordings does not reach the bar | Stays a learning: a failed experiment | [Why agreement failed](request-wording-and-agreement.md#why-agreement-failed) |
| 19 | Certainty is not correctness; no cut-off | [Design, recall first](../../standards/scan-design.md#recall-first-confidence-informs) | [Confidence](false-confirmations.md#confidence) |
| 20 | Test on forms someone else wrote and on an application nobody tuned for | Forms: [Design, experiments](../../standards/scan-design.md#experiments-and-measurement). The owner dropped the held-out application on 2026-11-27 | [Experiment method](experiment-method.md#what-does-not-count-as-evidence) |
| 21 | Compare models on identical bytes | [Requests, measure](../../standards/decision-model-requests.md#measure-a-change-to-a-request-or-question) | [Judge model comparison](judge-model-comparison.md#what-makes-the-comparison-fair-and-what-does-not) |

## Boundary (owner, 2026-11-25)

Each inbound and outbound connector (HTTP, gRPC, GraphQL, message queues and others) keeps specific support. It finds where
data enters or leaves and records one common fact. What an operation *does* with its argument is the part to generalize.
Query languages need their own content.

## Naming rule: always name the NoSQL database

"NoSQL" is never enough. Name the database and the path to it; [scan design](../../standards/scan-design.md#name-the-database) has
the rule. What the code supports today, from [`nosql.go`](../../../scan/internal/analysispacks/nosql.go):

| Write | Meaning |
|---|---|
| MongoDB, through Mongoose | Selectors of a Mongoose model. Cast details are stated for Mongoose 4.2.4 |
| MongoDB, native `mongodb` driver | Recorded by package origin and judged by query language; see [database package operations](database-package-operations.md). In the scanner since 2026-11-26 |
| MarsDB | MarsDB collections. They match selectors in the MongoDB style, and are **not** MongoDB |
| Not supported | Every other NoSQL database, and Python NoSQL |

Prisma filter objects sit in the same analyzer family but compile to SQL. Call them Prisma filters.

**Next databases (owner, 2026-11-25):** Amazon DocumentDB, Amazon DynamoDB and Elasticsearch. See [package
knowledge](package-knowledge.md#nosql-databases). Name each in full; "AWS NoSQL" is not a name.

## Where these pages come from

Judge requests, package knowledge, experiment method and open leads were written on 2026-11-25 on branch
`detgen-14-sql-calls-redesign`, which was never merged. Their evidence is there:
[specification 14](https://github.com/zazzcode/zazzles/blob/6e08817d/.zazz/specifications/detection-generalization/14-sql-calls-redesign.md),
[specification 15](https://github.com/zazzcode/zazzles/blob/6e08817d/.zazz/specifications/detection-generalization/15-judge-certainty.md),
[specification 16](https://github.com/zazzcode/zazzles/blob/6e08817d/.zazz/specifications/detection-generalization/16-package-question.md) (draft),
[results 14](https://github.com/zazzcode/zazzles/blob/6e08817d/.zazz/evaluation/detection-generalization-results/14.md) and
[results 15](https://github.com/zazzcode/zazzles/blob/6e08817d/.zazz/evaluation/detection-generalization-results/15.md). Without
access to GitHub, use `git show 6e08817d:<path>`.

On 2026-12-15 the pages were reordered, and the two longest were split by topic.
