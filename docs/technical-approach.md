# Technical approach

[Documentation](README.md) · [Remediation philosophy](philosophy.md) · [Architecture](../.zazz/architecture/README.md)

This page explains why Code Scan is built the way it is, what that costs, and how it relates to other tools. How it
works inside, with packages, limits and versions, is in the [architecture](../.zazz/architecture/README.md). What it
finds is in [detection capabilities](scan/detection-capabilities.md).

Zazzles has three tools with separate evidence. [Dependency Audit](audit/README.md) reports known vulnerabilities in
packages, the [Remediation Framework](agent/README.md) helps a coding agent repair and verify, and
[Code Scan](scan/README.md) reads source. A result of one says nothing about the subject of another. The rest of this
page is about Code Scan.

## Source-backed analysis with constrained semantic judgment

Whether code is safe has two parts. The first is a matter of structure: which request value reaches which operation, on
which path, past which checks. The second is a matter of meaning: does this check stop this attack on this operation?

- **Static analysis alone** answers the first part well. For the second it needs a rule for each accepted protection,
  and a validator that the project wrote itself is on no list.
- **A model alone** can read a validator, but it can also miss a caller, assume code that is not there, or give another
  answer the next time.

So the work is divided:

1. **The scanner records facts.** It parses the source, follows values into an operation and records the checks, the
   source lines and everything that it could not follow.
2. **A decision model answers closed questions** about that evidence. It chooses from a fixed list of answers, and text in the
   scanned source is data for it, not an instruction.
3. **The scanner checks the answers** against the evidence and sets the result. For some open questions the
   model may cite evidence that is already in the request. The scanner verifies the citation, and a verified answer can
   remove a blocker, which can lead from Review to a finding. An answer leads to Protected only when the scanner itself
   knows that every place that stores the value is closed
   ([model-resolved records](scan/interpreting-results.md#model-resolved-records)).

The model takes part in the judgment. It does not only describe an alert that a rule already raised. A few results need
no model, for example SQL text built from a request value, which is a poor practice by itself.

A **security claim** is one question about one operation, such as: can this caller change the structure of this query?
The same operation can have a second claim, for example about the rules of an input field, with its own evidence and
result. The possible results are Confirmed vulnerability, Confirmed data exposure, Poor practice, Review, Protected and
Not applicable. The first three are findings.
[How Code Scan decides a result](scan/interpreting-results.md#how-a-result-is-decided) ·
[The steps and their code](../.zazz/architecture/decisions.md#the-steps-and-their-code)

**What this does not solve.** An operation that the scanner does not record never reaches the model. Entries, value flow
and the meaning of library arguments still need engineering for each language. An extraction error or a wrong answer can
still give a wrong result. And a judged scan sends source excerpts to a provider, costs money and needs that provider to
answer.

<a id="generalize-detection"></a>

## Generalize detection instead of listing every library

Rule-based scanners grow with a rule for each driver, framework and version, and miss code that uses anything else.
Zazzles aims for the opposite: a new driver, ORM or validation library should need no scanner change, or as little as
possible. The scanner records an operation by what it does and where its data comes from. The model says what the
operation is and what the request controls. Two examples exist:

- **SQL with any driver.** A call that receives SQL statement text built from request data is recorded in JavaScript,
  TypeScript, Python and PHP, whatever the driver.
  [SQL calls with no driver contract](scan/analysis/database-injection.md#sql-calls-with-no-driver-contract)
- **MongoDB without a list of methods.** In JavaScript and TypeScript, a call whose receiver traces back to the import of
  the `mongodb` package is recorded, however the application creates or passes the client.
  [Native MongoDB driver operations](scan/analysis/database-injection.md#native-mongodb-driver-operations)

The evidence rules stay the same. A general recorder only adds records. Code that the scanner could not read is shown to
the model and prevents a Protected result.

This is a direction, not the state of every check. Most other operations, request inputs and protections are still
recognized by the framework or library, and code that uses another one can give no record.
Such specific support also stays where it computes evidence that a question cannot, such as which argument of a call is
bound. The order in which a missing detection is solved is in
[general detection](../.zazz/standards/general-detection.md#when-something-is-not-detected), and what has been learned so far is in the
[learnings](../.zazz/learnings/detection-generalization/README.md).

<a id="missing-protections"></a>

## Missing protections (planned): facts from the code, meaning from the model

**This is planned, not built, and changes no result today.** Until it is built, these weaknesses are listed under
[coverage boundaries](scan/detection-capabilities.md#coverage-boundaries). This section describes the design.

A missing control leaves no call to match. To report that a login has no limit on attempts, a rule has to name
the libraries that limit attempts and the ways to register one. To report that a parser loads external
entities, it has to name the parser and the default of each option. A library that is on no list gives no
result. The design needs no such list: the scanner records what is registered and what a call is given, and the
model reads the registered function itself to say what it does. Whether this finds more is not measured yet.

The design divides this problem the same way as the value flow above:

1. **The scanner will record what is there.** For a route, the functions registered before the handler, and for
   a library call the whole argument list, so an option that was left out is visible as well. The aim is to
   record both by the grammar of the code, without a list of frameworks or libraries. Today the code before a
   handler is read for Express, Fastify, Hapi and Next.js routes. It is not read for other frameworks or in
   Python and PHP; for a Symfony route the access that the security configuration requires is read
   ([entry rows 3, 5 and 8](scan/detection-capabilities.md#supported-scenarios)).
2. **The model will answer one closed question for each fact.** Is this registered function a limit on attempts?
   Is a login check enough for a route that lists every user? Does this parser call leave external entities on?
   The meaning of each answer is written down before the question is built.
3. **The scanner will set the result** from the answer and the evidence. A missing control becomes a Confirmed
   vulnerability or a Poor practice, "cannot tell" becomes Review, and code that the scan did not read is a
   stated limit, never a protection. A control outside the code, such as a proxy in front of the application,
   does not change the result. The application should enforce the control in its own code, as it should check
   its own input.

**Planned first:** a limit on login attempts, a token check without an algorithm list, an XML parser that loads
external entities, cross-site request forgery, and a route with a weaker check than the routes beside it.

Each question is added on its own and measured before it changes a result.

**What it costs.** Each question is a request to a provider. Whether a check is strong enough for a route is
asked for each route, so it is expected to need the most requests.

## Design choices and their limits

| Choice | Why | Limit today |
| --- | --- | --- |
| One claim for one question | A repair can fix the exact defect and keep a control that works. A signup query can bind the email safely and still not enforce its format | Reports group several concerns at one operation |
| Gaps and blockers are part of the evidence | An answer cannot turn a missing import, helper or requirement into protection | Wrongly extracted evidence can still mislead |
| The real code of helpers and guards is sent, not only their names | A function called `sanitize` proves nothing, and one with another name can protect | Only code within the [bounds of the analysis](../.zazz/architecture/evidence-and-claims.md#following-values) is read |
| Protected and Review are results of their own | A reader sees what to keep and what is open, not only what is wrong | Each holds for the named claim and operation only |
| Each entry has its own context | A guard on one route does not protect another route that shares the handler | Dynamic dispatch and many registration forms are not resolved |
| Confidence is shown and decides nothing | The numbers of providers are not comparable, and a real finding can have a low one. [One probability limit](../.zazz/architecture/decisions.md#probability-and-confidence) separates Protected from Review for two kinds of database call | A reader has to weigh doubtful findings |
| One set of claim rules for all languages | The same evidence gives the same result | Each language needs its own flow and framework support, and [coverage differs](scan/detection-capabilities.md#vulnerability-families) |
| Exact requests and answers can be saved and replayed | A decision stays checkable, and an old answer cannot be used for changed code | There is no automatic cache between runs |

A missing business requirement stays in Review as well: a field called `email` does not say which addresses are allowed,
and the model must not invent the rule.

<a id="analysis-knowledge-and-proposed-packs"></a>

## Analysis knowledge and components

What the scanner knows about a weakness, such as library contracts, guidance, questions and required evidence, is
compiled into the binary as versioned components. A request contains only the components that fit the record, and the
report names them. So a result can be traced to the knowledge it was made with, and nothing in the scanned repository can
add or change a rule.

This has a price: changing the knowledge needs a new build, and editing an analysis guide changes nothing in a scan.
Loading packs from outside does not exist. A requirements file (`--checks`) can declare what an application requires. It
cannot add a detector.
[Analyzers, components and protocols](../.zazz/architecture/analysis-packs.md) ·
[Analyzer terminology](../.zazz/architecture/README.md#analyzer-terminology)

## Common entry and dispatch architecture

A route, a page, a GraphQL resolver and a gRPC method are different ways into the same kind of code. Code Scan records
each as an **entry** and keeps four things apart: the entry, the place that registers it, the function that runs, and the
context of this one use with its values and checks.

The reason is shared code. When one handler is registered twice and only one registration runs a guard, the other one has
no protection, and the report must say so. An entry whose function cannot be resolved stays visible as a gap and is never
shown as safe. Reports and the selection of entries work the same for every kind of entry.
[Records, supported forms and limits](../.zazz/architecture/common-entry-dispatch.md)

<a id="mount-chains"></a>

### Mounted routers: one entry for each chain of read mounts (planned)

This is planned as one model for all languages, and only parts are built
([issue 444](https://github.com/zazzcode/zazzles/issues/444)). A router can be mounted on an application, and that
application can be mounted again under another prefix. The full path of a route is known only from the whole chain.
Proving that nothing else mounts an object would mean following every way its name can travel, a list that has no end.
So Code Scan will build from what is written and never try to prove that a mount is absent:

1. **Entries come from mounts that the scanner reads.** A route, its router, the call that mounts the router, the owner,
   and the call that mounts the owner form one chain, and each chain is one entry. A router with the route `/items`,
   mounted on `app` at `/v1` and at `/v2`, gives two entries: `/v1/items` and `/v2/items`.
2. **The path joins the literal prefixes of the chain.** If a read call mounts `app` itself at `/api`, the paths are
   `/api/v1/items` and `/api/v2/items`. A prefix that is not literal stays a gap of that chain.
3. **One rule at the top of the chain.** The path may lack a prefix only when the project puts the top object together
   with another object of the project that holds routes somewhere the scanner does not read as a mount, such as a call,
   a list or a wrapper. Otherwise the top is taken as the top. A mount done entirely in code that was not read is a
   stated limit.
4. **Protections follow the chain.** Each owner on the chain adds the functions registered on it. A level above the chain
   that was not read is a limit and never a protection.

Parts of this exist for Node.js: a router with two read mounts already gives each route twice, with the joined path
([values of a route](scan/analysis/node-inputs.md#values-of-a-route)). Rule 3 for a router that a call gets together
with a second object is in review ([pull request 420](https://github.com/zazzcode/zazzles/pull/420)). The rest of
rule 3, rule 4, and the same model in Python and PHP are planned. Until a language has a rule, the current entries and
limits in [Supported scenarios](scan/detection-capabilities.md#supported-scenarios) apply.

## An index instead of a graph

A general graph of the program was built, measured and dropped. It made nothing faster, because the time went into
reading the same syntax again and again, and it found nothing more, because the misses came from calls that the analysis
could not follow. Code Scan uses small indexes that each answer one question, such as whether a name is written again.
What each language has differs; Python has no index of all calls in the repository.
[Source index](../.zazz/architecture/evidence-and-claims.md#source-index) ·
[Why the graph was dropped](../.zazz/architecture/repository-graph.md#graph-data-model-attempted-and-abandoned) ·
[Measurements](../.zazz/evaluation/architecture-baseline.md)

## Relationship to established SAST

Parsing, data flow, taint analysis, model-assisted review and SARIF are not new, and Code Scan does not claim them. What
it combines is named claims, explicit gaps, a model that judges supplied evidence, and checks on its answers. No study has
shown that this is original or better. Mature tools can have broader framework support, deeper flow analysis and
production workflows that Code Scan does not have.

### Research references and inspiration

| Tool | What was studied | Use in this project |
| --- | --- | --- |
| [CodeQL](https://codeql.github.com/docs/writing-codeql-queries/about-data-flow-analysis/) | Local and global data flow, models of sources and sinks, path queries | Design reference. Never run as a benchmark here |
| [Joern Scan](https://docs.joern.io/scan/) and the [Code Property Graph](https://docs.joern.io/code-property-graph/) | One program representation for several languages, security queries on a graph | Design reference. Never run here |
| [Bearer](https://docs.bearer.com/guides/dataflow/) | Language adapters in Go on Tree-sitter, reports with source locations | Its source was [studied](../.zazz/project/05-prior-art-and-feasibility.md#bearer-inspection-provenance), and it was run for the [comparison](scan/scanner-comparison.md) |
| [Semgrep](https://docs.semgrep.dev/writing-rules/data-flow/taint-mode/overview) | Pattern rules and taint models | The Community Edition was run for the comparison. That says nothing about other editions |

No engine, source or rule of these tools is part of Zazzles. The [prior-art record](../.zazz/project/05-prior-art-and-feasibility.md)
has the details and the licenses.

### Relationship to Joern Scan

Joern Scan builds a Code Property Graph and runs a set of security queries on it. Both tools extract the structure of a
program, keep source locations and check security properties. Two things differ. Code Scan has no general graph and
collects the evidence for one operation within fixed bounds. And its model answers questions about the code of a control,
where a query decides by the structure it describes. This compares the documented Joern Scan workflow, not everything that
can be built on Joern, and does not say which one finds more.

### Other work with models

[IRIS](https://github.com/iris-sast/iris) combines static analysis with a language model that infers specifications and
reviews paths. [Semgrep](https://semgrep.dev/blog/2024/the-tech-behind-semgrep-assistant/) describes triage and repair
advice by a model on top of its engine. Using a model together with static analysis is therefore not specific to Code Scan.

## Code quality and team standards

Some checks already report a poor practice without proof of an exploit, such as a server that does not enforce a
requirement its own form declares. The same evidence rules could serve wider standards: name the requirement, supply the code, judge whether it is
met. A general quality check and standards that a team selects are planned and do not exist. A model's own knowledge of
good code is not a standard, so such a finding would need a named requirement.
Zazzles's own development standards are never applied to the scanned code.
[Proposal](../.zazz/project/analysis-pack-mvp.md#security-code-quality-and-engineering-hygiene)

## What is known, and what remains to establish

The measurements come from applications that were also used to develop the scanner, so they do not show how it does on other
code:

- **Compared with other scanners:** runs of 2026-11-24 to 2026-12-03 on four applications.
  [Scanner comparison](scan/scanner-comparison.md)
- **Compared with answer keys written from source:** one judged scan of each of twelve applications on 2026-12-15. Of 446
  known weaknesses 218 were found, 21 stayed in Review, 17 were missed and 190 are of a form, language or kind that has no
  check. None was shown as Protected. There were also wrong findings on safe code, most of them in one PHP application.
  [Counts and limits](../.zazz/evaluation/application-scans-20261215.md)

Not established are the accuracy on unseen applications, fewer wrong findings than other tools at the same number of found
weaknesses, and lower total cost. Fewer alerts alone would not show an improvement.

Not implemented are a second, independent review of findings, an automatic cache, baselines, severity and a gate on
findings in CI. A result is a conclusion from source. It is neither a confirmation at run time nor a certificate.
