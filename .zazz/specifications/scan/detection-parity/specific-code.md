# Code that names a framework, library or driver

What Code Scan knows by name today in the families of the [detection parity plan](README.md), what could replace it, and what has to stay.
Read from `origin/stage` at `d644a960`. Paths are under `scan/internal/`.

**Owner's goal.** Use the decision model and general patterns, so that Code Scan needs no framework or database specific support, or as little as
possible. Every such adapter is an upkeep burden. Sources: [scan design](../../../standards/scan-design.md#go-establishes-facts-the-model-judges),
[learnings, the aim](../../../learnings/detection-generalization/README.md), [SQL driver independence](../../../learnings/detection-generalization/README.md),
[technical approach](../../../../docs/technical-approach.md#generalize-detection-instead-of-listing-every-library).

## How it is counted

One **specific entry** is one named package, framework or driver that one purpose in one language recognizes. Sequelize counts once for writes of a
record and once for mass assignment, because each has its own code. The standard library, the browser and extensions that ship with a language
(`mysqli`, `PDO`, `sqlite3` in Python, `fetch`) are not counted. [02](package-1-following-code/02-parity-table.md) turns this table into a register that a test keeps true.

What could replace an entry:

- **(a)** what the language or a public standard defines, such as the cookie attribute `HttpOnly`;
- **(b)** the project's own code or data model, read in general;
- **(c)** the package a value comes from, plus a closed question to the model;
- **(d)** nothing. It stays.

## JavaScript and TypeScript: 50

| Purpose | Named entries | Count | Where | Replace by |
| --- | --- | ---: | --- | --- |
| Entries | Express, Fastify, Next.js, Node `http` adapter, GraphQL servers, gRPC, finale-rest, epilogue | 8 | `langjs/routes.go`, `next_*.go`, `node_http.go`, `graphql_entries.go`, `grpc_entries.go`, `resources.go` (552 lines) | (d) for precise sources. Unknown frameworks get general entries: [13](package-1-following-code/13-handler-registration.md) |
| Access of an entry | express-jwt, passport, express-openid-connect | 3 | `express_access.go:26-30` | (b) for the project's own checks; (c) for a package check, shown as source: [16](package-2-records-and-access/16-entry-access.md) |
| Record chosen by the request | Sequelize writes, Sequelize reads, Mongoose reads, Mongo-style collections | 4 | `authorization.go`, `authorization_reads.go` (1,105 lines) | (b) and (c): [15](package-2-records-and-access/15-record-operations.md), [18](package-2-records-and-access/18-record-access.md). Models declared by a call (`sequelize.define`) are read today by none of them |
| Owner of a record | Sequelize `belongsTo`, Mongoose `ref` | 2 | `owner_reference.go` (281) | (b): [15](package-2-records-and-access/15-record-operations.md) |
| Fields chosen by the request | Sequelize, Mongoose, finale-rest | 3 | `mass_assignment.go` (439) | (c): [19](package-3-check-families/19-field-writes.md) |
| Account lookup | Sequelize, Mongoose | 2 | `enumeration.go` (631) | (c): [24](package-3-check-families/24-account-flows.md) |
| Password storage | Sequelize setter, Mongoose setter | 2 | `account.go` (372) | (b): [20](package-3-check-families/20-credential-storage.md) |
| Password check in a library | bcrypt, bcryptjs, otplib | 3 | `response_disclosure_credentials.go` | (c), after [29](package-2-records-and-access/29-experiment-package-operations.md) and a later decision to lift the Review cap. Stays in this plan |
| Credential in a related row | Sequelize, Prisma, Mongoose | 3 | `response_disclosure*.go` (1,012) | (b): [21](package-3-check-families/21-state-exposure.md) |
| Document database | Mongoose, MarsDB, Prisma filters, MongoDB driver | 4 | `mongoose_query_context.go`, `package_origin.go`, `analysispacks/nosql.go` | MongoDB driver is (c) already. The other three stay, see below |
| SQL client | Sequelize raw, Sequelize finder, sql.js, Prisma raw, better-sqlite3, PGlite | 6 | `sql_libraries.go` (347), `pglite*.go` (368), `sequelize_finders.go` | SQL text needs no name already. The contracts stay, see below |
| Server state | errorhandler, swagger-ui-express, prom-client | 3 | `exposure.go` (408) | errorhandler (b) for own handlers; the others (d) |
| Settings | express-session, cookie-session, serve-index | 3 | `configuration.go` (577) | cookies (a): [22](package-3-check-families/22-settings.md); serve-index (d) |
| Logs | winston, pino, morgan | 3 | `log_sinks.go`, `log_access.go` (586) | (c), as above. Stays in this plan |
| Requests to other services | axios | 1 | `outbound_ssrf.go:13-70` | (c), as above. Stays in this plan |

## Python: 16

| Purpose | Named entries | Count | Where | Replace by |
| --- | --- | ---: | --- | --- |
| Entries | Flask, Quart, FastAPI, Flask-RESTX, Bottle, Falcon, Django, aiohttp, Pyramid | 9 | `langpy/routes.go`, `entry_adapters.go`, `input_adapters.go` (879 lines) | (a) and (b): one general registration rule replaces the reader of each form; each framework keeps one line with its request object and path parts ([13](package-1-following-code/13-handler-registration.md)). The count stays 9, the code shrinks. One fixed registry name in WSGI goes (S6) |
| SQL client | psycopg, psycopg2, PyMySQL, MySQL Connector, and `sqlite3` for stored values | 5 | `sql.go`, `frameworks.go`, `analysispacks/contracts.go:115` | SQL text needs no name already. Contracts stay, see below |
| Requests to other services | requests, httpx | 2 | `calls.go:325-335` | (c), as above. Stays in this plan |

## PHP: 20

| Purpose | Named entries | Count | Where | Replace by |
| --- | --- | ---: | --- | --- |
| Entries | Symfony | 1 | `langphp/symfony_*.go` | (d); unknown ones: [13](package-1-following-code/13-handler-registration.md) |
| Access of an entry | Symfony configuration and attributes; Symfony checks in code | 2 | `symfony_access*.go`, `authorization_guards.go` (1,305 lines) | (d): the rule is in a configuration file |
| Fields with a meaning | Doctrine mapping, Symfony user contract | 2 | `security_fields.go` (539) | (b) in part: [15](package-2-records-and-access/15-record-operations.md) |
| Record chosen by the request | Doctrine | 1 | `authorization.go` (581) | (c): [18](package-2-records-and-access/18-record-access.md) |
| Fields chosen by the request | Symfony Form, Serializer, PropertyAccessor, payload mapping | 4 | `mass_assignment.go` (451) | (d) for the three mappings, which stay in Review |
| Account lookup | Symfony and Doctrine finder | 1 | `account_enumeration.go` (315) | (c): [24](package-3-check-families/24-account-flows.md) |
| Password storage | Symfony hasher setting, Symfony hasher class | 2 | `password_hash.go` (281) | (d) |
| Mail | Symfony Mailer | 1 | `mailer.go` (148) | (c), as above. Stays in this plan |
| Settings | `framework.yaml`, web profiler | 2 | `configuration_symfony.go` (285) | (d) |
| SQL client | Doctrine DBAL, Doctrine ORM | 2 | `doctrine_*.go` (1,195) | Stay: they also link stored values |
| Server state | Symfony response and Twig | 1 | `exposure.go` (256) | (d) |
| Requests to other services | Symfony HttpClient | 1 | `analysispacks/ssrf.go:20` | (c), as above. Stays in this plan |

## What it would save

| Group | Entries | Upkeep that ends |
| --- | ---: | --- |
| (a) and (b): cookies, owner, password storage, related rows, own error handlers, part of the PHP fields | 12 | Following model options, setter forms and association syntax of each ORM and each major version. Owner: these are the files with the most special cases, 2,650 lines in JavaScript alone |
| (c) with questions that exist or that [17](package-2-records-and-access/17-experiment-access-and-fields.md) decides: record operations, field writes, account lookups in JavaScript and PHP | 11 | Method lists of Sequelize, Mongoose and Doctrine. A new ORM, or a new method, needs nothing |
| (c) that waits for [29](package-2-records-and-access/29-experiment-package-operations.md) and a later decision on the Review cap: HTTP clients, loggers, password checks, mail | 11 | None in this plan; one list for each kind of library and each language stays |
| Stays | 52 | None |

**Target of the plan: at least 15 entries fewer at the end, counted by the register, after adding what the plan needs.** Only the 23
entries of the first two groups can go in this plan, so the target needs most of them. New entries that are
planned: three settings readers in Python (Flask, Django, FastAPI) and one table line for each MongoDB package in Python and PHP. An entry is removed only
in the pull request that shows, record by record, that the general way finds the same.

## Where this does not work, with the measured reason

| Case | Evidence | Consequence |
| --- | --- | --- |
| A contract that computes evidence | Moving Mongoose and MarsDB records to the general request: 6 of 7 found became 4 of 7 ([request wording](../../../learnings/detection-generalization/README.md)) | Mongoose, MarsDB, Prisma filters and the SQL contracts stay. The general way adds records beside them |
| SQL without a contract | Same outcome on 131 of 164 records. One true finding lost, and 20 safe records fell from Protected to Review ([SQL driver independence](../../../learnings/detection-generalization/README.md)) | Contracts stay where they exist. No new SQL contract is written |
| Following a value back to its package everywhere | The largest sample took 128 seconds with SQL packages in the table. A model class that inherits from a package class was not reached (same page) | [12](package-2-records-and-access/12-operation-names.md) and [15](package-2-records-and-access/15-record-operations.md) add the superclass step and spend from the allowance for new following of [03](package-1-following-code/03-work-budget.md). They ask only for calls that receive a request value |
| One general question about who may reach a record | 16 of 32 reachable records found, 16 closed ([record reach](../../../learnings/detection-generalization/README.md)) | A new design and a new experiment: [17](package-2-records-and-access/17-experiment-access-and-fields.md) |
| Deriving the limit of a query from its syntax | Three reviews each, not accepted ([false confirmations](../../../learnings/detection-generalization/README.md)) | Go lists conditions and their sources. It does not say that they are enough |
| Request data that a framework hands over | One application gave 1 entry of 20 until connector rules existed ([database package operations](../../../learnings/detection-generalization/README.md)) | Connectors stay (owner's boundary, 2026-11-25), reduced to what the code cannot show. An unknown framework gets general entries whose records stop at Review |
| A rule in a configuration file | It has no code to follow | Symfony access, `framework.yaml` and similar settings keep readers |

## The rule for an unknown name

An unknown framework, driver or library never means silence. It gives a record, at least Review, with a visible note that the library is not known; where the
source cannot show an operation, the stop is listed ([04](package-1-following-code/04-visible-stops.md)). Each specification says this for its own family under "What stays specific", and its
tests use invented names ([contract §3](contract.md#3-tests)).
