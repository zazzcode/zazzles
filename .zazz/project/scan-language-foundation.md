# Adding languages to Code Scan

For current work use [the Java MVP order](#java-mvp-order-and-finish-line), [the architecture guide](../architecture/README.md#changing-a-language-reader-or-analyzer)
and the [entry and analyzer checks](#entry-and-analyzer-checks). [Java after logging](#java-after-the-first-logging-binding) lists the analyzers
and their contracts; the order in that table no longer applies.
The original delivery sequence below records how the runners, Java reader and Python controls were introduced.

## Java MVP: order and finish line

Owner direction, 2026-12-26. This section takes precedence over the order of the tables below.

**What a first scan of real code showed.** An offline scan without a decision model, built from
[#722](https://github.com/zazzcode/zazzles/pull/722) at `754554117`, read the three sample applications that
[evidence and ownership](#evidence-and-ownership) names:

| Application | Java files | Handlers in the source | Java HTTP entries found | Java records |
|---|---:|---|---:|---:|
| WebGoat-test `06a8609b3` | 716 | about 350 Spring mapping annotations | 4 | 0 |
| BenchmarkJava-test `86d670ff5` | 2,767 | 2,740 servlets with `@WebServlet` | 0 | 0 |
| VulnerableApp-test `694994d26` | 232 | 197 mappings of its own annotation, about 45 of Spring | 0 | 0 |

The reader lists the methods of every file, about 12,400. It took almost none of them as an HTTP handler, so
no analyzer got an input to follow. Every Java analyzer on `stage` recorded nothing.

**After step 2** ([handlers in their ordinary forms](../specifications/scan/java-handler-forms.md)):

| Application | Java HTTP entries | Java inputs | Java records | Unread-parameter gaps |
|---|---|---|---|---|
| WebGoat-test | 4 → 259 | 0 → 191 | 0 → 0 | 0 → 215 |
| BenchmarkJava-test | 0 → 3 | 0 → 0 | 0 → 0 | 0 → 8 |
| VulnerableApp-test | 0 → 10 | 0 → 3 | 0 → 0 | 0 → 5 |

There was still no Java record: the walk of a handler body stopped at the first statement that it did not follow.
In WebGoat-test 108 walks stopped at a local variable declaration, 59 at an `if`, 8 at a `try` and 15 at other
statements.

**After step 3, first part** ([the value walk](../specifications/scan/java-value-walk.md), SQL text only):

| Application | Java SQL records | `java_call_unread` gaps | `java_method_overridable` gaps |
|---|---|---|---|
| WebGoat-test | 0 → 20 | 0 → 472 | 0 → 17 |
| BenchmarkJava-test | 0 → 0 | 0 → 0 | 0 → 0 |
| VulnerableApp-test | 0 → 0 | 0 → 2 | 0 → 0 |

Of the 20 records in WebGoat-test, 9 are at a call that executes or prepares a statement, 1 passes the statement
to a method of another class, and 10 write the statement as text. The gaps are the places where a request
value goes into code that is not read and the result is used; they are the measure for the next parts: the other analyzers on the new
walk, and methods of other classes and superclasses. BenchmarkJava-test needs servlets.

**First live check**, 2026-12-26, by the owner's word: one judged scan of WebGoat-test, SQL family only, with
`gemini-decision-1`, built from `c89365d3a`. 20 requests, all completed, 17 seconds.

| Result | Records |
|---|---:|
| Confirmed | 8 |
| Not applicable: the call writes the statement as text, or passes it to another class | 11 |
| Review | 1 |
| Protected | 0 |

The eight confirmed records are calls that execute or prepare a statement built from the request. The ten
calls that write the statement as text were all judged to be no database operation. One execution,
`SqlInjectionLesson8.java:142`, was held in Review; its statement is built by concatenation in the source.
One call hands the statement to a method of another class that executes it, which the walk does not enter
yet. This is one application whose lessons are weak on purpose: it shows that real weaknesses are found and
confirmed, and says little about safe code.

**After step 4, servlets** ([servlets as entries](../specifications/scan/java-servlet-entries.md), SQL text only):

| Application | Java HTTP entries | Java inputs | Java SQL records | `java_call_unread` gaps |
|---|---|---|---|---|
| BenchmarkJava-test | 3 → 5,483 | 0 → 5,480 | 0 → 1,064 | 0 → 15,534 |
| WebGoat-test | 259 → 259 | 191 → 191 | 20 → 20 | 472 → 472 |
| VulnerableApp-test | 10 → 10 | 3 → 3 | 0 → 0 | 2 → 2 |

BenchmarkJava has an expected result for each test case. Of its category `sqli`, offline and without a decision model:

| Test cases | With a record | Without a record |
|---|---:|---:|
| Weak (272) | 196 | 76 |
| Safe (232) | 97 | 135 |

No case of another category has an SQL record. A record is no vulnerability, so this is no detection rate. The
[specification](../specifications/scan/java-servlet-entries.md#stated-limits) gives the causes of the cases without a record.
Path variables and request bodies of step 4 are open.

**After fixed values** ([a test whose answer the source fixes](../specifications/scan/java-fixed-values.md), offline):

| BenchmarkJava-test, `sqli` | With a record before | With a record after |
|---|---:|---:|
| Weak (272) | 196 | 196 |
| Safe (232) | 97 | 57 |

SQL records go from 1,064 to 916, and 419 tests leave the gap `java_branch_not_walked`. WebGoat-test gets one such gap
and no other change; VulnerableApp-test is unchanged. Of the 57 safe cases that keep a record, 41 have their code in a
nested class that the walk does not enter, and 16 turn on a method of a fixed string.

**Order of work.**

1. Finish [#722](https://github.com/zazzcode/zazzles/pull/722) as groundwork for the client binding.
2. Widen entry and input recognition with the
   [general rule first](../standards/design-principles.md#1-general-before-specific): mapping annotations in their ordinary
   forms ([specification](../specifications/scan/java-handler-forms.md)). The annotation of VulnerableApp is its own and is out.
3. Let the walk of a handler body go past a local variable declaration and into an `if` and a `try`, and follow a
   call whose result is assigned or used in a chain. This helps every Java analyzer.
4. Read servlet `doGet` and `doPost` with `getParameter`, then path variables and request bodies, in the order
   of the counts on the samples.
5. Measure the analyzers on `stage` on the samples and widen those that should have recorded something.
   BenchmarkJava has an expected result for each test case.
6. Publish further analyzers from the table below in the order in which the samples have code for them.
   An analyzer that nothing in the samples would reach comes last.

**Finish line.** The MVP is done when a stated share of the handlers and inputs of the three samples is read and the
analyzers record what the samples contain. The owner sets the numbers after step 2 shows what can be reached.
A count of analyzers is no finish line.

**Rules for this work.**

- Measure each change that reads Java on the three samples, offline, and give the counts before and after in the
  pull request. Fixtures alone do not show that real code is read.
- Both saved readers check structure only ([what the readers check](../architecture/saved-results.md#what-the-readers-check)).
  An analyzer that parses the text of a report excerpt is changed before it is published.
- [At most four review passes](../standards/pr-process.md#review-passes-run-in-series), and a change of approach when a
  third pass finds one more form of the same problem. A review asks: does the scanner record the right thing on real
  code, do both readers accept every report of the scanner, and do they reject each change on the closed list of the
  specification?
- Build each analyzer once, on its real parent, when it is its turn. Do not keep a stack of unpublished changes
  in step with every change below it.

## Delivery order

The following plan and its initial checks are historical. Current Java scope is in [running scans](../../docs/scan/running-scans.md#java-scan-scope-and-coverage).

| Work and branch | Base | Estimated counted files | Prerequisite and independent check |
|---|---|---:|---|
| [Organize the runners](../specifications/scan/runner-ownership.md) · `scan-language-foundation` | `stage` | 6–12 | [Argument containment](../learnings/argument-use-containment/README.md) retained. Existing reports and requests stay identical. |
| Java reader · `scan-java-reader` | Reviewed runner branch if needed, otherwise `stage` | 12–32 | Prove the grammar offline first. Show a useful operation, accurate coverage and agreement between Scan and Agent. |
| Python context tests · `scan-python-context-tests` | `stage` | 3–6 | After runner review, check exact associations in both creation orders. Changes to Python behavior belong to the reader work. |
| Language guidance · `scan-language-standards` | `stage` | 3–5 | Use the runner comparison and Java experiment to check the existing structure, testing and analyzer rules. |

The first change stands alone. Keep each later contract with its change. Follow the [slice rules](../standards/pr-slices.md#plan-the-slices-before-implementation). Only the Java change may extend saved scope. Back out its writer and readers together before reverting any parent. Each sibling leaves the runtime as it found it.

## Where a change belongs

- The inventory selects languages. The pipeline owns scheduling, names and error order. Shared assembly combines neutral reports. Each language reads its own syntax. Keep [the direct containment function](../../scan/internal/parse/value_uses.go) and add no general adapter until two callers show what needs to differ.
- For Java, first try a pinned grammar with the shared return helper. Distinguish a returned lambda from one passed to another call. Check malformed input, UTF-8 spans, licensing and build cost. Keep this trial private unless a caller needs it. Recognizing a filename alone says nothing about executable modes or enabled checks.
- Before activating a Java runner, cover explicit selection, the JS/TS base of full runs, ordered merging after PHP, unsupported and unselected files, worker equivalence and [both saved readers](../architecture/saved-results.md#the-two-readers). Preserve the meaning of old exclusions and fallback or change versions together. Document precisely what a Java user can run.
- For Python, compare a direct call with a renamed import. Keep two callers and a confusable definition apart. Measure distinct route, definition, parameter and value associations, including fixed inputs, ambiguity, cycles and import bounds. A swap at equal totals must fail. Report missing support separately from regression tests.

## Evidence and ownership

Use [the comparison protocol](../proposals/language-module-hybrid-architecture/evaluation.md) with saved evidence and inert fixtures. The Java inventory covers 716 tracked Java files in WebGoat-test at `06a8609b3`, 2,767 in BenchmarkJava-test at `86d670ff5` and 232 in VulnerableApp-test at `694994d26`. These counts describe layout only. No application build or execution is required.

Keep [symbol lookup and Python repairs](https://github.com/zazzcode/zazzles/pull/647), [access](https://github.com/zazzcode/zazzles/pull/646), [sensitive fields](https://github.com/zazzcode/zazzles/pull/650) and [invocation source selection](https://github.com/zazzcode/zazzles/pull/643) with their existing owners. Recheck the branch tips before touching a shared file. Keep the original Capital controls with that work. Report a reachable definition, a recorded operation and a judged outcome separately.

## Java analyzer rollout

The [catalog](../architecture/analysis-packs.md#current-implementation-status) already separates reader facts, selection, judgment and presentation. Start there. The [reader contract](../specifications/scan/java-callables.md) first covered definitions. [HTTP binding](../specifications/scan/java-http-context.md) and [logging](../../docs/scan/detection-capabilities/sensitive-data-logging.md#java-handlers) followed separately.

Before each analyzer starts, the architecture lead writes a tracked specification for that analyzer, a named implementer owns its adapter and tests, and a separate reviewer traces both a supported case and a case the reader must leave unresolved. Assign a dedicated implementation subagent and independent review subagent per analyzer. Work in waves. Serialize edits to the catalog, shared types, entry selection and saved readers. The lead reruns checks and reviews every diff. A shared family can have several analyzers with separate evidence requirements.

For each row, specify supported entry forms, source spans, scope limits, controls and an acceptance command. Compare the available JS/TS, Python and PHP implementations and explain missing counterparts. Keep syntax local. Test common rules against each current consumer before moving them. Measure repeated traversals, allocations, elapsed time and request bytes against the unchanged form. Preserve order, IDs, uncertainty and the exact requests of unaffected languages. Retain the simpler design on a tie. Use inert fixtures and saved evidence, reporting missing facts separately from unmeasured outcomes. The [binding checklist](../standards/analyzers.md#bind-another-language) governs any support claim.

| Specification to open | Family | Boundary the specification must test |
|---|---|---|
| SQL | `sql` | Keep the text and driver protocols distinct. Compare operation identity across equivalent forms. |
| Document queries | `nosql` | Show which document facts have a Java equivalent before using the JS-only protocol. |
| Cross-site scripting | `xss` | Account for reflected, stored and client-side output separately. Keep linked data records with their owner. |
| Command and argument handling | `command` | Keep the command and its arguments distinct through the common record. |
| Code execution | `code` | Check the code question independently of template evaluation. |
| Template evaluation | `code` | Retain the template context. Do not infer this binding from code execution. |
| Path handling | `path` | Prove the path role and preserve its exact argument association. |
| Uploads | `upload` | Distinguish the upload, its name and its destination. |
| Server-side requests | `ssrf` | Establish where a request runs and preserve the distinction from an outbound observation. |
| Redirects | `redirect` | Keep a shared location distinct from a shared invocation. |
| Deserialization | `deserialization` | Check the specific operation and its input relationship. |
| Prototype writes | `pollution` | Check applicability first. A Java map update alone has no JavaScript prototype semantics. Document an exclusion if appropriate. |
| Logging | `logging` | Preserve the identity of each value and the configured check, if present. |
| Information exposure | `exposure` | Coordinate with [sensitive fields](https://github.com/zazzcode/zazzles/pull/650). Separate output and document contexts. |
| Mass assignment | `mass-assignment` | Keep field identity and owner-reference distinctions through selection. |
| Authorization | `authorization` | Coordinate with [the access specification](https://github.com/zazzcode/zazzles/pull/646). Preserve request and resource identity across callers. |
| Account enumeration | `account` | Select only the enumeration questions. Check the other two account kinds as controls. |
| Account recovery | `account` | Identify the recovery record independently of account creation or lookup. |
| Password storage | `account` | Keep the password record and protocol distinct from recovery. |
| Configuration | `configuration` | Preserve application and deployment scope without applying a setting to a sibling application. |
| Input validation | `validation` | Preserve field and declared check identity. Keep the public family name `input-validation`. |

Track `outbound` separately as an observation with no judgment. Account creation is currently outside the judged catalog. Start with language-level call, parameter and entry evidence where the next specification needs it. Avoid a generic symbol index until the [existing lookup experiment](https://github.com/zazzcode/zazzles/pull/647) demonstrates a benefit.

## Java after the first logging binding

A route here means an HTTP handler, a GraphQL field resolver or a gRPC service method. A browser action remains
a separate entry. The first Java binding supports [selected HTTP handlers](../specifications/scan/java-http-context.md).
The table below plans additional work. It makes no new coverage claim.

Use [Java method grouping](../specifications/scan/java-shared-methods.md) with the existing
[shared code rules](../architecture/saved-results.md#shared-code). Preserve the invocation that supplies each
argument even when a single card names several operations. Keep the evidence that a framework received a
function separate from proof of which callers reached an operation. Start with the following independent
contracts. Each implementation has its own PR against updated `stage`. Estimates cover implementation and tests.
Use [the slice rules](../standards/pr-slices.md#plan-the-slices-before-implementation) if the file map grows.

| Delivery in order | Branch | Estimated files | Prerequisite and independent check |
|---|---|---:|---|
| [Registration evidence](../specifications/scan/java-registration.md) | `scan-java-registration` | 10–22 | Use the shared collector. Show a handed method and a direct call side by side. No inferred route reach. |
| [Path handling](../specifications/scan/java-path.md) | `scan-java-path` | 14–28 | Prove the nested path operand on a bounded call first. Verify an unrelated receiver and later logging. |
| [SQL text](../specifications/scan/java-sql-text.md) | `scan-java-sql-text` | 14–30 | Verify the merged invocation and source contracts. Reject a swapped caller even with equal operation counts. |
| [Command arguments](../specifications/scan/java-command.md) | `scan-java-command` | 18–28 | Reuse the integrated traversal. Verify the launch contract and every vector position, including the executable. |
| [Redirect destination](../specifications/scan/java-redirect.md) | `scan-java-redirect` | 18–26 | Admit a response separately from the input. Compare destination transfers from two callers. |
| [Script source](../specifications/scan/java-code.md) | `scan-java-code` | 21–29 | Use a declared instance field. Verify that adding one code operation leaves the template row unchanged. |
| [Template source](../specifications/scan/java-template.md) | `scan-java-template` | 16–24 | Reuse the script field lookup. Separate inline compilation from the values a template receives. |
| [Object deserialization](../specifications/scan/java-deserialization.md) | `scan-java-deserialization` | 20–29 | Verify the object decoder independently of its type policy. Unverified configuration stays in Review. |
| [Outbound observations](../specifications/scan/java-outbound.md) | `scan-java-outbound` | 18–28 | Record a literal destination with no questions. Retain caller ownership and invocation order. |
| [Request destinations](../specifications/scan/java-ssrf.md) | `scan-java-ssrf` | 20–30 | Use the same client proof. Verify that a request destination and a fixed sibling keep their own records. |
| [Document operations](../specifications/scan/java-document.md) | `scan-java-document` | 22–34 | Check the declared collection and parsed string. Keep the two document questions separate from the older driver questions. |
| [Multipart writes](../specifications/scan/java-upload.md) | `scan-java-upload` | 24–36 | Follow a named file part independently of the original name, destination and serving policy. |
| [Declared field validation](../specifications/scan/java-validation.md) | `scan-java-validation` | 22–36 | Separate the annotated field, required policy, tested local and normal use. |
| [Session cookie settings](../specifications/scan/java-configuration.md) | `scan-java-configuration` | 22–36 | Trace each explicit setting to the cookie added to the owning response. |
| [Request-selected fields](../specifications/scan/java-mass-assignment.md) | `scan-java-mass-assignment` | 24–38 | Verify the local target and keep a dynamic field name separate from its value. |
| [Record authorization](../specifications/scan/java-authorization.md) | `scan-java-authorization` | 24–38 | Preserve the lookup, exact operation and unresolved access in both saved forms. |
| [Password storage](../specifications/scan/java-password-hash.md) | `scan-java-password-hash` | 24–38 | Bind an account and an independent password update before accepting the digest basis. |
| [Account enumeration](../specifications/scan/java-account-enumeration.md) | `scan-java-account-enumeration` | 24–38 | Verify both responses and preserve unresolved access. |
| [Recovery delivery](../specifications/scan/java-recovery-delivery.md) | `scan-java-recovery-delivery` | 24–38 | Follow one generated value through the update and delivery of one message. |
| [HTTP access declarations](../specifications/scan/java-http-access.md) | `scan-java-http-access` | 22–36 | Preserve the registration and unresolved declaration without granting access credit. |
| [Reflected HTML output](../specifications/scan/java-xss.md) | `scan-java-xss` | 24–36 | Verify the response writer and HTML type before assigning the output context. |
| [Diagnostic response output](../specifications/scan/java-exposure.md) | `scan-java-exposure` | 22–34 | Require the diagnostic operation and the writer to belong to the same HTTP invocation. |
| [GraphQL resolvers](../specifications/scan/java-graphql.md) | `scan-java-graphql` | 24–38 | Bind the controller, field coordinate and named argument. Verify logging independently of HTTP. |
| [Unary gRPC methods](../specifications/scan/java-grpc.md) | `scan-java-grpc` | 24–38 | Join a service definition to a separate callback. Verify one request field and its logging path. |

### Entry and analyzer checks

For each change the lead owns runner integration, invocation dispatch, shared records, catalog selection and
documentation. Give each analyzer its own implementation agent for reader-local code and tests, then a different
independent reviewer on every pass. Work on disjoint files only. Integrate shared edits one at a time. Re-read
[language binding](../standards/analyzers.md#bind-another-language), [general detection](../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first)
and [saved results](../architecture/saved-results.md#the-two-readers). Keep a local append-only run log of pins,
failed experiments, results, limits and restart steps. Keep the architecture baseline in
`scan/cli/testdata/architecture-baseline.json` unchanged. If activation needs a new baseline, document the
difference and get separate authorization for that update before enabling the change.

1. Prove source ranges and the receiver, input and operation on inert code. Include fixed input, uncertain
   resolution, UTF-8, comments, reversed caller order and two unrelated methods with the same name. Keep the
   existing work limits and report gaps. Measure steps, allocations, time and request bytes on repeated calls.
2. Verify explicit selection, full runs, single-route filtering and browser-only selection under one, two and
   default workers. Check external JS and TS files in the backend tree and in a separate SPA module. A path
   shared by a UI and backend proves no runtime link. Exercise the shared-method and registration controls.
3. Test actual CLI bundles in both readers. Mutate the owner, source digest and affected field separately.
   Require invalid reports to fail for the intended reason. Retain old exclusions and incomplete coverage.
   Compare PHP, Python, JS, TS and unaffected Java reports, invocation IDs and offline request bytes, including
   [compatible saved evidence](../evaluation/runner-ownership.md#archived-evidence).
4. Run the named tests in each contract first. Then run `go test ./...`, targeted race tests, `go vet ./...`,
   documentation, formatting and both PR size checks from the repository root. Use inert inputs and saved
   evidence only. No application builds, package downloads or paid judgments. State what accuracy remains
   unmeasured. Stop expansion on reader disagreement, lost caller identity or unexplained prior request changes.
   Follow the review loop through green CI. The owner merges. Roll back each writer with its corresponding readers.

### Protocol work

Before enabling a second Java route kind, specify its registration, callable, dispatch, argument mapping,
selection and coverage in one contract per protocol. Use the [common entry model](../architecture/common-entry-dispatch.md#the-records).
For GraphQL, prove the resolver's parent type and field and identify the bound argument. Distinguish identical
field names on different types. For gRPC, prove the service and method and trace a unary request field to its
implementation. Keep an unbound method, ambiguous service, and streaming case as controls. Neither path may
pretend to be HTTP. Extend the writer, both saved readers and family selectors together. Require each analyzer
to demonstrate its binding on that protocol before enabling it. Repeat the shared helper, registration and mixed
UI tests with each new route form.
