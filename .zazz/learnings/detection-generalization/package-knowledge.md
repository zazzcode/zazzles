# Package and library knowledge: what generalizes

**Finding.** The scanner finds the operation and the value by structure; the judge says what the operation does. Asked that way, the
judge needed no list of packages. Asked "do you know this package", it failed. What stays specific is the connectors, each
language's reading of its syntax, and one note for each query language.

2026-11-25, with the state of 2026-12-15 added. The answers on packages come from forms the implementer wrote; the package question itself
was never run on a real application. Supports [state the binding, ask about the
operation](../../standards/decision-model-requests.md#state-the-binding-ask-about-the-operation) and
[the goal](../../standards/general-detection.md#the-goal-general-patterns-and-the-decision-model).

## What is known, by area

| Area | What was measured, 2026-11-25 | State, 2026-12-15 |
|---|---|---|
| SQL drivers, raw ORM calls | Unseen JavaScript 10 of 12 at 0.70, Python 9 of 9, no lookalike or made-up package claimed | The package question ([draft 16](https://github.com/zazzcode/zazzles/blob/6e08817d/.zazz/specifications/detection-generalization/16-package-question.md)) was not built. Records by [SQL text](sql-driver-independence.md) cover these calls |
| Version | The declared version raised both misses and moved no control above 0.35 | Include it if a package question is built |
| Constructors as callee, nested calls | Recorded in JavaScript; not asked about | Open |
| ORM builders, identifiers (`orderBy`) | Not tested. Needs a third answer beside value and SQL text: identifier | Open for builders. The SQL text question has an answer `name` |
| Validation libraries | 14 of 15 right, 11 at 0.65; the wrong one is a text rule called restricted at 0.47 | Below the bar |
| MongoDB, native driver | Not tested | Done: [package origin](database-package-operations.md), asked by query language |
| MongoDB (Mongoose), MarsDB | Not tested | Tested on the general request and [not moved](request-wording-and-agreement.md#baseline-and-the-four-variants) |
| Other databases | Not tested | Open: ask by query language, not driver |

On 2026-11-25 no local sample held an uncontracted SQL call (nine samples, 0 records). A day later the text probe logged one, a
PostgreSQL set-up script ([SQL driver independence](sql-driver-independence.md#recognition-by-the-sql-text-in-the-argument)).

## Rules that held

- **The binding is a scanner fact.** The model names no package; the scanner supplies the import.
- **A name is not knowledge.** Made-up packages with database-like names were answered `cannot_tell` because the question says so.
- **Asking "do you know this package" does not work.** It was 0.37 for a driver whose operation was answered at 0.94.
- **A resolved call gives a finding or Review, never Protected.** A verified contract always wins. *Newer:* the two general requests that
  were built can give Protected, at 0.95 or more with no reading limit.
- **One request per distinct operation,** keyed by import, version, callee and argument, so cost follows packages and not calls. This was the
  design of the package question; the requests that were built are one per record.

What stays specific: connectors; each language's extraction; query languages. A query language is a small set (SQL text,
document operators, script expressions, key-value, graph, search), so a new database means one entry, not one per driver.
This was a proposal. SQL text and document operators have been built this way since; a second document database has not been tried.

**Blockers of the scanner's own.** A `for` loop or a callback can hold a correct finding in Review whatever the judge says.
In the four applications 68 of 124 SQL records were unblocked; most of the rest were PHP value and storage gaps. *Newer:* for SQL
records in PHP and Python a limit elsewhere in the flow no longer holds the record
([specification 20](../../specifications/scan/detection-generalization/20-sql-flow-wide-limits.md)).

## What lists of libraries cost (2026-12-15)

Twelve applications were scanned and compared with 446 known weaknesses, from keys written before this run's results were read
([record](../../evaluation/application-scans-20261215.md)):

| Result | Count |
|---|---:|
| Found | 218 |
| Review | 21 |
| Missed, although the check covers the form | 17 |
| Not covered: the check exists in that language, but not for this form | 67 |
| Not covered: the check exists only in another language | 28 |
| Not covered: no language has this check | 95 |

- **Among the weaknesses that Code Scan has a check for, the missing form is the largest gap:** 67, against 28 for a missing language
  and 17 plain misses.
- **Checks tied to a list of libraries are a repeated cause.** Checks for record access, for request-chosen fields and for account
  lookups accept only listed ORM libraries. Records written with raw SQL, with another ORM or kept in memory then give no record.
- **How firm.** One count, `gpt-6-luna`, applications used in development; a second agent checked each key and table. How many of the 67 come from a
  library list, and not from another missing form, was not counted.

## NoSQL databases

Each database is named. The owner asked for the last three next (2026-11-25). **Their "query language" column is what a probe
must establish; it is not verified by any test or documentation read for this page.**

| Database | Support | Query language to establish |
|---|---|---|
| MongoDB, through Mongoose | Contracts exist | Document operators (`$ne`, `$in`, `$where`); casting depends on schema and version |
| MarsDB | Contract exists | MongoDB-style operators; `$where` runs JavaScript |
| MongoDB, native driver | Supported since 2026-11-26, JavaScript and TypeScript ([package origin](database-package-operations.md)) | The same operators, without Mongoose casting |
| Amazon DocumentDB | Next | MongoDB-compatible, so it is reached through MongoDB drivers. Which operators it rejects has to be read from its documentation. The native driver it likely needs is supported now |
| Amazon DynamoDB | Next | Two kinds: expression strings beside placeholder values, and PartiQL text (SQL-like). A request value in the expression text differs from one in the values |
| Elasticsearch | Next | Query DSL objects (a request object can change the query), query-string syntax, and scripts |

So the first questions are per query language, not per driver: document operators, expression text with placeholders, SQL-like
text, query DSL objects, scripts. DynamoDB's placeholders make it the closest to the SQL question already measured. DocumentDB may
come almost free now that the native MongoDB driver is recognized; not tried.

### Common MongoDB injections to cover (owner, 2026-11-25)

A lab set in `vuln-nextjs` on the native driver was built in its own session and is what
[package origin](database-package-operations.md) and [the MongoDB request](document-operation-request.md) were measured on.

| Form | What to find |
|---|---|
| Operator injection | A request object where a value is expected (`$ne`, `$gt`, `$in`, `$regex`), from JSON or bracketed query keys |
| Whole-filter input | A parsed request object used as the filter of a find, update, delete or count |
| `$where`, `$expr`, `$function` | Request text that runs as an expression or script |
| Pipeline input | Aggregation stages from the request |
| Update operators | A request object as the update document, or inside `$set`, including role fields |
| Sort, projection, field name | A request value as a name |
| `$regex` text | Unescaped user text in a pattern |
