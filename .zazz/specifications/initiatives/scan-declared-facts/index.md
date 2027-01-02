# Declared facts

[Specification history](../../index.md#declared-facts) · Code Scan · Started 2026-12-28

**Purpose, in the owner's words, 2026-12-28:** "I also do not want any library or function names
hard coded — this is what we built this [for]", and "the idea was to centralize 'names' for
functions and libraries in the Go data structure instead of scattered through the code." The rows
stand in one Go file for each language. On the findings: "we need less 'review' and more
vulnerable or protected".

**Owner:** the project owner.
**Name:** the owner calls this initiative "Declared Facts". The two proposals keep their file
names, which say "unread code facts". Both mean the same thing.

**This page is a map.** Each fact of the initiative has one place of record, and this page links
to it and does not repeat it.

| What you look for | Its one place |
| --- | --- |
| The state of each written document, and its pull request | [The specification history](../../index.md#declared-facts) |
| Each contract's number, file, branch, base and prerequisites | [The contracts and their slices](implementation-plan.md#the-contracts-and-their-slices) |
| The order of the work | [The order of work](implementation-plan.md#the-order-of-work) |
| What the owner decided, in the owner's words | [Answered](implementation-plan.md#answered) |
| The questions that are open for the owner | [Needed now](implementation-plan.md#needed-now) |
| Whether a change waits for the findings baseline | [What a change needs from contract 09](implementation-plan.md#what-a-change-needs-from-contract-09) |
| The judged run of the eight samples, and the scale of what this work can decide | [The fresh run](implementation-plan.md#the-fresh-run-of-2026-12-28), [the scale](implementation-plan.md#the-scale-said-plainly) |
| The types, the lookup and what the names test does | [Contract 20](20-python-command-calls.md#d-3--the-shared-types-and-the-lookup) |
| How far the names test reaches for a name of one word, and what passes it | [Contract 22](22-js-module-operations.md#d-6--the-names-test-and-a-name-of-one-word) |
| The trial with DOMPurify | [Contract 21](21-package-evidence-in-requests.md#the-trial-of-2026-12-28) |
| The pass rule, and the budget of judged scans | [Contract 09](09-findings-baseline.md#d-5--the-pass-rule-the-gains-and-how-each-is-computed) |
| The contracts of the first plan, which are not in the tree | [The existing contracts](implementation-plan.md#the-existing-contracts) |

## What it is

Code Scan meets names of code that it does not read: a function of a package, a class of a
framework, a builtin of the language. Today each reader holds such names as quoted strings in its
own Go code. This initiative puts them into typed tables, with one rows file for each language
and one table for each category, and the reader asks its table where it compared strings.

The work has two tracks.

| Track | What it does | What changes in a scan |
| --- | --- | --- |
| 1 · Centralize | Moves the existing names into the rows files, as they are | Nothing. The output is byte-identical |
| 2 · Tighten | One small change at a time: evidence that the decision model is shown, a row checked against the real library, a repair of a wrong credit | The records that the change lists |

The plan has [why](implementation-plan.md#why-we-need-this), with an example of each track, and
[where the approach is weak](implementation-plan.md#where-the-tag-approach-fails-or-is-weak).

## Boundaries

| Part | Owner |
| --- | --- |
| The tables, the lookup, the rows files, the names test and every move of names | This initiative |
| The goals, the safety rule and the options that were weighed | The proposal [Declared facts](../../../proposals/unread-code-facts.md) |
| The kinds, the proofs and the check of a row: the reference for track 2 | The proposal's [implementation plan](../../../proposals/unread-code-facts-implementation.md) |
| Every counted place with a name of unread code | The [inventory](../../../evaluation/unread-code-facts-inventory.md) |
| Records that were never sent to the model | [#350](https://github.com/zazzcode/zazzles/issues/350), [#429](https://github.com/zazzcode/zazzles/issues/429) |
| The lookup of a PHP function name | [A Feature issue](implementation-plan.md#the-php-function-lookup-is-a-feature-issue) |
| A PHP value with a declared scalar type counts as text | [#864](https://github.com/zazzcode/zazzles/issues/864) |
| One question for each unread callee in place of word lists | [#329](https://github.com/zazzcode/zazzles/issues/329) |

## Documents by date

| First recorded | Document |
| --- | --- |
| 2027-01-01 | [83 — JavaScript and TypeScript logger options](83-js-log-options.md) |
| 2027-01-01 | [84 — Morgan format names in JavaScript and TypeScript](84-morgan-formats.md) |
| 2027-01-01 | [85 — Python decorators and base classes](85-python-class-names.md) |
| 2027-01-01 | [86 — Python regular expression flags](86-python-regex-flags.md) |
| 2027-01-01 | [87 — Request collection methods in JavaScript and TypeScript](87-js-web-collection-methods.md) |
| 2027-01-01 | [88 — Awaited request reads in JavaScript and TypeScript](88-js-web-awaitables.md) |
| 2027-01-01 | [89 — Upload field names in JavaScript and TypeScript](89-js-upload-fields.md) |
| 2027-01-01 | [90 — Python HTTP client module roots](90-python-client-modules.md) |
| 2027-01-01 | [91 — JavaScript and TypeScript collection writes](91-js-receiver-writes.md) |
| 2027-01-01 | [92 — Python collection writes](92-python-receiver-writes.md) |
| 2027-01-01 | [93 — JavaScript and TypeScript builtin objects](93-js-builtin-objects.md) |
| 2027-01-01 | [94 — JavaScript and TypeScript summary globals](94-js-summary-globals.md) |
| 2027-01-01 | [95 — JavaScript and TypeScript page globals](95-js-page-globals.md) |
| 2027-01-01 | [96 — Python language roots](96-python-language-roots.md) |
| 2027-01-01 | [97 — JavaScript and TypeScript path operations](97-js-path-operations.md) |
| 2027-01-01 | [98 — PHP account sources](98-php-account-sources.md) |
| 2027-01-01 | [99 — Qualified Python decoder names](99-python-qualified-decoders.md) |
| 2026-12-31 | [59 — JavaScript and TypeScript callbacks](59-js-callbacks.md) |
| 2026-12-31 | [60 — Java inherited method names](60-java-object-methods.md) |
| 2026-12-31 | [61 — Java HTTP entries and their parameters](61-java-http.md) |
| 2026-12-31 | [62 — Java logging method names](62-java-logging.md) |
| 2026-12-31 | [63 — Java annotation elements](63-java-annotation-elements.md) |
| 2026-12-31 | [64 — Java implicit type names](64-java-implicit-types.md) |
| 2026-12-31 | [65 — Java interpreter names](65-java-interpreter-names.md) |
| 2026-12-31 | [66 — PHP Doctrine fluent setters](66-php-doctrine-setters.md) |
| 2026-12-31 | [67 — PHP Doctrine builder text and roots](67-php-doctrine-builder.md) |
| 2026-12-31 | [68 — PHP Doctrine DBAL methods](68-php-doctrine-dbal.md) |
| 2026-12-31 | [69 — PHP Doctrine ORM methods](69-php-doctrine-orm.md) |
| 2026-12-31 | [70 — PHP Doctrine finders](70-php-doctrine-finders.md) |
| 2026-12-31 | [71 — PHP Doctrine receivers and storage](71-php-doctrine-receivers.md) |
| 2026-12-31 | [72 — PHP mail arguments](72-php-mail-arguments.md) |
| 2026-12-31 | [73 — PHP invocation order](73-php-invocation-order.md) |
| 2026-12-31 | [74 — Symfony request properties](74-symfony-properties.md) |
| 2026-12-31 | [75 — JavaScript and TypeScript logger methods](75-js-logger-methods.md) |
| 2026-12-31 | [76 — Python logger methods](76-python-logger-methods.md) |
| 2026-12-31 | [77 — Express registration verbs](77-express-verbs.md) |
| 2026-12-31 | [78 — Next.js method order](78-next-methods.md) |
| 2026-12-31 | [79 — Python HTTP verbs](79-python-http-verbs.md) |
| 2026-12-31 | [80 — Python route selectors](80-python-route-selectors.md) |
| 2026-12-31 | [81 — Python URL patterns and includes](81-python-url-patterns.md) |
| 2026-12-31 | [82 — Python logging options](82-python-log-options.md) |
| 2026-12-30 | [38 — JavaScript database package names](38-js-store-packages.md) |
| 2026-12-30 | [39 — JavaScript Prisma method names](39-js-prisma-methods.md) |
| 2026-12-30 | [40 — JavaScript model write names](40-js-model-writes.md) |
| 2026-12-30 | [41 — JavaScript SQL method names](41-js-sql-methods.md) |
| 2026-12-30 | [42 — Java servlet request methods](42-java-servlet-methods.md) |
| 2026-12-30 | [43 — Java receiver names](43-java-receiver-names.md) |
| 2026-12-30 | [44 — Java instance method names](44-java-instance-methods.md) |
| 2026-12-30 | [45 — Java static binding names](45-java-static-bindings.md) |
| 2026-12-30 | [46 — PHP string transform names](46-php-string-transforms.md) |
| 2026-12-30 | [47 — PHP string calls with unknown effect](47-php-string-calls.md) |
| 2026-12-30 | [48 — PHP file call names](48-php-file-calls.md) |
| 2026-12-30 | [49 — PHP MySQLi function names](49-php-mysqli-calls.md) |
| 2026-12-30 | [50 — PHP callback names](50-php-callbacks.md) |
| 2026-12-30 | [51 — Symfony request, bag and upload method names](51-symfony-inputs.md) |
| 2026-12-30 | [52 — Python final names for function selection](52-python-final-names.md) |
| 2026-12-30 | [53 — Qualified Python framework calls](53-python-framework-calls.md) |
| 2026-12-30 | [54 — Control flow and Python exit calls](54-control-flow.md) |
| 2026-12-30 | [55 — JavaScript and TypeScript exit calls](55-js-exits.md) |
| 2026-12-30 | [56 — PHP named exits](56-php-exits.md) |
| 2026-12-30 | [57 — Python callbacks](57-python-callbacks.md) |
| 2026-12-30 | [58 — JavaScript and TypeScript receiver reads](58-js-receiver-reads.md) |
| 2026-12-29 | [26 — The output libraries and template engines of the JavaScript reader, as rows](26-js-output-libraries.md) |
| 2026-12-29 | [28 — PHP process calls, output transforms and validators](28-php-builtins.md) |
| 2026-12-29 | [29 — Python directory and archive calls](29-python-path-calls.md) |
| 2026-12-29 | [30 — PHP array and file predicates](30-php-predicates.md) |
| 2026-12-29 | [31 — Python client and redirect names](31-python-destinations.md) |
| 2026-12-29 | [32 — Python path functions, constructors and methods](32-python-path-tables.md) |
| 2026-12-29 | [33 — PHP numeric results](33-php-numeric-results.md) |
| 2026-12-29 | [34 — PHP digest calls](34-php-digests.md) |
| 2026-12-29 | [35 — PHP content effects](35-php-content-effects.md) |
| 2026-12-29 | [36 — JavaScript independent results](36-js-independent-results.md) |
| 2026-12-29 | [37 — JavaScript model finder names](37-js-model-finders.md) |
| 2026-12-28 | [09 — The baseline, the census and the sample fixtures](09-findings-baseline.md) |
| 2026-12-28 | [20 — The first slice: the command calls of Python](20-python-command-calls.md) |
| 2026-12-28 | [21 — The import and the version of a package, shown to the decision model](21-package-evidence-in-requests.md) |
| 2026-12-28 | [22 — The calls of `child_process` and `fs` of the JavaScript reader, as rows](22-js-module-operations.md) |
| 2026-12-28 | [Implementation plan](implementation-plan.md) |
