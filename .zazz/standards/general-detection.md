---
last_updated_at: 2026-12-28
---

# General detection: frameworks, libraries and patterns

This standard governs how Code Scan learns to find something new, in every language: a framework, a library, a driver, or a form of code that was
missed. Read it before you write code that names one. The rules for records, facts and statuses are in [scan design](scan-design.md).

## Frameworks and libraries: the general rule first

**Always build the general solution for a pattern,** in every language. Support for one library after the other is a maintenance spiral without
an end (owner, 2026-12-16). So before code names a framework or library, the specification MUST answer two questions:

- **Which pattern is this, and which rule finds it without the name?** Build and test that rule first, on at least three libraries that
  share the pattern.
- **What does the name add?** Specific code MAY add precision, such as the order in which hooks run. It MUST NOT be needed to find an entry
  or a dangerous call. Without it the result is never Protected, because what the name would add was not read.

This holds for connectors too, where data enters or leaves. Those that exist keep their support
([boundary](../learnings/detection-generalization/README.md#boundary-owner-2026-11-25), owner, 2026-11-25); a new one needs the two answers.

**Code for a kind of entry is allowed; code for a provider is not needed** (owner, 2026-12-17). The kinds today are those that
[`--entry-kind`](../architecture/common-entry-dispatch.md#kinds-of-entries-and-what-is-read) selects: HTTP routes, browser code, GraphQL
resolvers, gRPC methods and functions called from outside. The list stays open: a message handler, a job or a command-line entry MAY become a
kind of its own. Go MAY know a kind, because each kind brings its input in its own way: a route a path, a query and a body; a resolver its
arguments; a gRPC method its request message; a message handler its message body. Go MUST NOT need to know which library provides it: a
resolver of Apollo, GraphQL Yoga, Mercurius, NestJS, type-graphql or a server it has never seen MUST be found by the same rule. As with the
two questions above, code for one provider MAY add precision, never the finding.

```js
const resolvers = { Query: { order: (_, { id }) => db.query('... WHERE id = ' + id) } };
createYoga({ schema: createSchema({ typeDefs, resolvers }) });   // one rule for a resolver must find both
new ApolloServer({ typeDefs, resolvers });
```

A test of a kind of entry covers at least three providers that share it, one of them a library the scanner has no code for (for example a
made-up package).

**Provider code that exists.** The JavaScript GraphQL entries read only `ApolloServer`
([Apollo GraphQL](../../docs/scan/analysis/node-inputs.md#bounded-apollo-graphql-analysis)) and the gRPC entries only `@grpc/grpc-js`
([unary gRPC](../../docs/scan/analysis/node-inputs.md#bounded-nodejs-unary-grpc-analysis)). Other providers reach the scan as
[functions without a route](../../docs/scan/analysis/node-inputs.md#functions-without-a-route). The provider code stays until one rule for
the kind finds the same entries for every provider; then it is reviewed for removal, with its test fixtures kept as regression
([issue 339](https://github.com/zazzcode/zazzles/issues/339)). New provider code needs the two answers above.

**A name that a reader matches is a row.** A name of a library, a framework or a builtin that a reader matches MUST be a row in the rows
file of its language (`scan/internal/analysispacks/declared_facts_<language>.go`). A reader MUST NOT quote such a name. `TestReaderNames`
looks for the whole name of a row in one string literal of a reader. A name with a dot fails in every reader, also beside other text, as in
`"subprocess.run("`. A name of one word fails only in the reader of its language and in the shared helpers of `scan/internal/parse`, and
only as a whole literal or between spaces. A place (file, declaration and word) that `scan/cli/testdata/reader-names-other-meanings.txt`
lists passes. It does not see a name in a pattern, a prefix, a name in parts, a name of one word joined to other text, as in `"fs.readFile"`
or `"exec,spawn"`, a name with a dot joined to another word, as in `"call/subprocess.run"`, a table reached through an import of
`analysispacks` under another name, or a library name that is no row yet, so the reviewer MUST look for each of these. The readers still
quote names from before this rule, and each move takes some of them out. A row is the known answer for a name. It MUST NOT be needed to find
a weakness.

## The goal: general patterns and the decision model

Code Scan MUST detect with general patterns and the decision model, and need as little framework, library or database
specific code as possible. Each specific adapter has to follow the methods, options and versions of its library, and that
is an upkeep burden. A new driver, ORM or library SHOULD need no scanner change (owner direction, 2026-11-25 and
2026-12-15;
[what was learned](../learnings/detection-generalization/README.md);
[technical approach](../../docs/technical-approach.md#generalize-detection-instead-of-listing-every-library)).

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
([keep evaluation separate](../docs/scan-remediation-iterative-improvement-guide.md#keep-evaluation-separate)).

Accept known safe forms instead of listing dangerous ones, from the start. Slices that listed dangerous shapes failed
review each time on one more shape
([working with agents](../learnings/remediation-framework/working-with-agents.md#reviews)).
