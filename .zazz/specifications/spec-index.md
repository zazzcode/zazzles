# Specification index, by module

**Archived on 2026-12-27.** For current entries, use the [dated index](index.md).
This snapshot preserves the earlier module descriptions, delivery numbers, planned work
and recorded states. It is incomplete. See the [original directory notes](https://github.com/zazzcode/zazzles/blob/582153a8ac9632df2d5eeeec09512f7f78bca7f7/.zazz/specifications/README.md#specification-index)
for longer descriptions and the [project plan](../project/implementation-plan.md)
for the roadmap and functionality status.

**How the order was set.** Delivered work is ordered by the pull request that merged it into
`stage`, as the implementation plan records, and by the date each specification was first
committed where no pull request number is recorded. Planned work follows the plan's "Next up"
order. **Reconciled 2026-12-16** against `stage` at `b1287b42` for the rows that name a pull request.

"State" is the state the implementation plan or the specification header gives.

**Order** is one sequence across all modules, so the numbers show what was delivered or is planned
before what. Each module used a folder named like its code directory:
[`audit/`](audit/README.md), [`agent/`](agent/README.md) and [`scan/`](scan/). Repository-wide
specifications stayed in this directory's root or in a series folder under it.

## 1. Code Scan (`scan/`)

Specifications live in [`scan/`](scan/).

### Delivered and in progress

| Order | Specification | Delivers | First committed | State |
|---:|---|---|---|---|
| 1 | [Phase 0 skeleton](scan/phase0-skeleton/README.md) | The first repository and CLI skeleton; kept as history | 2026-10-11 | Historical foundation |
| 2 | [Tree-sitter route identification MVP](scan/tree-sitter-route-identification-mvp.md) | `scan --routes`: a JSON index of JS/TS routes and their handler chains | 2026-10-24 | Implemented |
| 3 | [Route string validation](scan/route-string-validation.md) | Request fields traced from a route to string uses, with validation evidence | 2026-10-31 | Implemented |
| 4 | [Sensitive-data logging](scan/sensitive-data-logging.md) | Findings for credentials and personal data written to logs | 2026-11-01 | Implemented |
| 5 | [SQL and NoSQL judgment](scan/sql-nosql-judgment.md) | Decision-model judgment of SQL and NoSQL injection, measured on Juice Shop | 2026-11-01 | Implemented |
| 6 | [XSS response analysis](scan/xss-response.md) | Reflected, template, stored and browser XSS, one type at a time | 2026-11-01 | Implemented |
| 7 | [Human-readable reports](scan/human-readable-reports.md) | The standalone expandable HTML report generated from saved JSON | 2026-11-01 | Implemented |
| 8 | [Python support](scan/python-support.md) | Python routes, requests, value flow and sinks through the shared engine | 2026-11-01 | Implemented |
| 9 | [Common entry and dispatch](scan/common-entry-dispatch.md): [01 model](scan/common-entry-dispatch-01-model.md), [02 consumers](scan/common-entry-dispatch-02-consumers-compatibility.md), [03 reporting selectors](scan/common-entry-dispatch-03-reporting-selectors.md), [04 browser events](scan/common-entry-dispatch-04-browser-events.md), [05 dynamic HTTP](scan/common-entry-dispatch-05-dynamic-http.md), [06 GraphQL](scan/common-entry-dispatch-06-graphql.md), [07 gRPC](scan/common-entry-dispatch-07-grpc.md), [08 acceptance](scan/common-entry-dispatch-08-acceptance.md) | One entry and dispatch model for HTTP, browser events, GraphQL and gRPC | 2026-11-03 | Merged (PR #8) |
| 10 | [Analysis pack MVP](scan/analysis-pack-mvp.md) | The embedded, versioned analysis-pack catalog, with SQL as its first user | 2026-11-05 | Implemented |
| 11 | [Components 01: NoSQL and input validation](scan/components-01-nosql-validation.md) | NoSQL and input validation moved into the component catalog | 2026-11-05 | Implemented |
| 12 | [Components 02: XSS](scan/components-02-xss.md) | XSS interpretation moved into the component catalog | 2026-11-05 | Implemented |
| 13 | [Components 03: outbound observations](scan/components-03-outbound.md) | Outbound destination observations moved into the component catalog | 2026-11-05 | Implemented |
| 14 | [XSS hardening](scan/xss-hardening.md) | Every documented XSS in five samples Confirmed, negatives held | 2026-11-07 | Implemented |
| 15 | [Node.js input and acquisition refactor](scan/node-http-input-refactor.md) | Transport-neutral request facts for Express, Fastify and Hapi | 2026-11-07 | Implemented |
| 16 | [Command injection analyzer](scan/command-injection.md) | Command injection for JS, TS and Python process and shell calls | 2026-11-07 | Implemented |
| 17 | [Shared Gemini Decisions provider](scan/gemini-decisions.md) | Google Gemini as a second decision-model provider | 2026-11-14 | Implemented |
| 18 | [Decision-model limits](scan/decision-model-limits.md) | RPM and TPM pacing of model requests | 2026-11-14 | Implemented. Its request cap was removed by 70 |
| 19 | [Path traversal analyzer](scan/path-traversal.md) | Path traversal and Zip Slip for JS, TS and Python file operations | 2026-11-14 | Implemented |
| 20 | [Path traversal tier-1 hardening](scan/path-traversal-hardening.md) | Fixes for path-traversal false positives, false protection and nondeterminism | 2026-11-14 | Implemented |
| 21 | [Cross-analyzer engine hardening (E1)](scan/analyzer-engine-hardening.md) | Family selection flags, the order in which records are judged, and context deduplication | 2026-11-14 | Implemented |
| 22 | [Shared guard and workspace manifest engine (E2)](scan/shared-guard-and-manifest-engine.md) | One guard engine for command and path, and workspace-aware package versions | 2026-11-14 | Implemented |
| 23 | [Analyzer assessment coverage](scan/analyzer-assessment-coverage.md) | Fewer unjudged records, each with an honest reason, and the first SSRF family | 2026-11-15 | Merged (PR #14) |
| 24 | [Wire bundle v7 (E3)](scan/wire-bundle-v7.md) | A compact evidence format for decision requests | 2026-11-15 | Merged (PR #14) |
| 25 | [Shared Node inputs and file APIs (E4)](scan/shared-node-inputs-and-file-apis.md) | Express middleware entries, URL and upload facts, Node `http` SSRF | 2026-11-15 | Merged (PR #15) |
| 26 | [Shared Python input acquisition](scan/python-input-refactor.md) | Python HTTP adapters on the shared request-fact schema | 2026-11-15 | Merged (PR #17) |
| 27 | [JavaScript conditional flow](scan/javascript-if-flow.md) | Branch-aware JS value flow through `if` statements | 2026-11-15 | Merged (PR #14) |
| 28 | [Data-path slicing](scan/data-path-slicing.md) | Evidence cut to the data path of each claim | 2026-11-15 | Deferred, not implemented |
| 29 | [Evidence relevance tier](scan/evidence-relevance-tier.md) | Helper and model relevance filtering and claim-relevant coverage gaps | 2026-11-15 | Measured and not adopted; not implemented |
| 30 | [Next.js support](scan/nextjs-support.md) | Next.js App and Pages Router entries, Server Actions and library contracts | 2026-11-16 | Merged (PR #18) |
| 31 | [Next.js phase 2 and code/redirect](scan/nextjs-phase-2-and-code-redirect.md) | Code injection and open redirect families, more Next.js practice checks | 2026-11-16 | Merged (PR #19) |
| 32 | [Practice accuracy and false-positive evaluation](scan/practice-accuracy-and-false-positive-evaluation.md) | Measured Next.js practice checks and an accuracy baseline | 2026-11-16 | Merged (PR #20, PR #21) |
| 33 | [Analyzer protection and flow coverage](scan/analyzer-protection-and-flow-coverage.md) | Guard protection to the final operand and stored-path flows | 2026-11-16 | Merged (PR #20). [Results](../evaluation/analyzer-protection-and-flow-results.md) |
| 34 | [PHP support (DVWA MVP)](scan/php-support.md) | PHP as a scanned language, measured on DVWA | 2026-11-16 | Merged (PR #23) |
| 35 | [Architecture update plan](scan/architecture-update-plan.md) | The ordered plan for architecture phases 0 to 9 | 2026-11-17 | Plan for phases 0 to 9 |
| 36 | [Phase 0: compatibility baseline](scan/architecture-phase-0-compatibility-baseline.md) | A golden test every later refactor must keep passing | 2026-11-17 | Merged |
| 37 | [Phase 1: registration graph](scan/architecture-phase-1-registration-graph.md) | An indexed store of the entry catalog | 2026-11-17 | Superseded by the source index |
| 38 | [Phase 1: source index](scan/architecture-phase-1-source-index.md), [summary completion](scan/architecture-phase-1-summary-completion.md) | A layered source index and per-callable summaries | 2026-11-17 | Merged (PR #24) |
| 39 | [Phase 2: pipeline and concurrent runners](scan/architecture-phase-2-pipeline-runners.md) | One directory walk and concurrent language runners | 2026-11-17 | Merged (PR #25) |
| 40 | [Phase 3A: PHP package](scan/architecture-phase-3-php-package.md), [Phase 3B: JS/TS and Python packages](scan/architecture-phase-3-js-ts-python-package.md) | One package per language adapter | 2026-11-17 | Merged (PR #26) |
| 41 | [Phase 4: parallel judge](scan/architecture-phase-4-parallel-judge.md) | Concurrent decision-model requests with a cap | 2026-11-17 | Merged (PR #27) |
| 42 | [Judge scan resume](scan/judge-scan-resume.md) | Resuming a judged scan that stopped part-way | 2026-11-18 | Deferred 2026-11-18, not implemented |
| 43 | [Judge transient retry and token estimate](scan/judge-transient-retry-and-token-estimate.md) | Retries on transient provider failures and a better token estimate | 2026-11-18 | Merged (PR #27) |
| 44 | [Phase 5: measured recall gaps](scan/architecture-phase-5-accuracy-gaps.md) | An offline inventory of known positives and one closed structural miss | 2026-11-17 | Merged (PR #28) |
| 45 | [False positives and Review noise](scan/accuracy-false-positive-noise.md) | Fewer false findings and less low-value Review, with recall measured | 2026-11-19 | Merged (PR #29) |
| 46 | [Model-assisted evidence resolution](scan/model-assisted-evidence-resolution.md) | The decision model resolves scanner blockers through cited evidence | 2026-11-19 | Merged (PR #30) |
| 47 | [Close findings gaps](scan/close-findings-gaps.md) | The remaining Review and missed rows on three samples | 2026-11-19 | Merged (PR #31) |
| 48 | [Judge request size reduction](scan/judge-request-size-reduction.md), [Judge evidence quality](scan/judge-evidence-quality.md) | Smaller decision requests, and the facts the model lacked on unsure records | 2026-11-19 | Merged (PR #33) |
| 49 | [Command bypass support](scan/command-bypass-support.md) | Guard-bypass judgment on guarded command paths | 2026-11-20 | Merged (PR #34) |
| 50 | [Prototype pollution analyzer](scan/prototype-pollution.md), [write shapes](scan/pollution-write-shapes.md) | The `pollution` family for JS and TS and more source-visible write shapes | 2026-11-20 | Stage 1 merged (PR #35). Library stage planned |
| 51 | [Prototype pollution walk start](scan/pollution-walk-start.md) | Pollution walks that start from module, local and property values | 2026-11-21 | Merged (PR #36) |
| 53 | [Unsafe deserialization analyzer](scan/unsafe-deserialization.md) | The `deserialization` family for Python, JS, TS and PHP | 2026-11-19 | Merged (PR #38). Lab scenarios and live evaluation open |
| 54 | [Phase 6: Symfony registration resolver](scan/architecture-phase-6-symfony.md) | Symfony routes as PHP entries | 2026-11-17 | Superseded by PHP Symfony support |
| 55 | [PHP Symfony support](scan/php-symfony-support.md) | Symfony websites across every supported analyzer family | 2026-11-19 | Merged (PR #39) |
| 56 | [Symfony application-security analyzers: lane contract](scan/symfony-more-analyzers.md) | Five stacked branches of application-security analyzers for PHP | 2026-11-23 | Branches 1 to 5 merged (PRs #42, #43, #45, #46, #47) |
| 56.1 | [Branch 1: information exposure, mass assignment, security-field census](scan/symfony-more-analyzers-1.md) | `exposure` and `mass-assignment` families | 2026-11-22 | Merged (PR #42) |
| 56.2 | [Branch 2: entry access rules and authorization](scan/symfony-more-analyzers-2.md) | Entry access requirements and the `authorization` family | 2026-11-22 | Merged (PR #43) |
| 56.3 | [Branch 3: account enumeration, recovery-secret delivery, weak password hashing](scan/symfony-more-analyzers-3.md) | The `account` family | 2026-11-22 | Merged (PR #45) |
| 56.4 | [Branch 4: configuration, SSRF through a shell URL client, lane closure](scan/symfony-more-analyzers-4.md) | The `configuration` family and `curl`/`wget` SSRF | 2026-11-22 | Merged (PR #46) |
| 56.5 | [Branch 5: plain-PHP recall on the PHP sample](scan/symfony-more-analyzers-5.md) | Two DVWA misses closed and two more configuration settings | 2026-11-23 | Merged (PR #47) |
| 57.1 | [Juice Shop and Next.js hardening, branch 1: existing analyzers on JavaScript and TypeScript](scan/juiceshop-nextjs-hardening-1.md) | Application-security families on Express apps, and the upload gap closed | 2026-11-24 | Merged (PR #48) |
| 57.2 | [Branch 2: scanner comparison on four samples](scan/juiceshop-nextjs-hardening-2.md) | Semgrep CE and Bearer rerun on four samples, with one comparison summary | 2026-11-24 | Merged (PR #49) |
| 57.3 | [Branch 3: misses, blocked records, reads and false positives](scan/juiceshop-nextjs-hardening-3.md) | The comparison's Juice Shop misses and false positives | 2026-11-24 | Merged (PR #50); judged acceptance not met, six rows open ([results](../evaluation/juiceshop-hardening-results.md#open-rows)) |
| 59 | [Detection generalization: series index](scan/detection-generalization/README.md), with its [delivery plan](scan/detection-generalization/delivery-plan.md) and specifications 00 to 23 | Detection by what an operation does, judged by the model, instead of per-library rules | 2026-11-25 | 17, 19, 21, 22 and 23 merged (PRs #52, #54, #56, #57); 20 closed unmerged; the rest draft |
| 66 | [Code Scan gaps surfaced by Daybreak](scan/fix-juiceshop-gaps/README.md) | Configured-secret logging, outbound destination provenance and reporting, and eager-loaded response disclosure | 2026-12-03 | Merged (PR #65). [Results](../evaluation/fix-juiceshop-gaps-results.md) |
| 70 | [No hard caps on the decision-model judge](scan/no-judge-cap.md) | Every finding that needs it is judged; `--judge-limit` remains a test and debugging parameter only | 2026-12-15 | Merged (PR #228) |
| 71 | [Follow a function called through its module](scan/js-module-member-calls.md) | JavaScript and TypeScript functions called as `module.name(...)` are followed into their file, so the operations inside them are recorded | 2026-12-15 | Merged (PR #231) |
| 69 | [Remediation evidence: series index](scan/remediation-evidence/README.md), specifications 01, 02a, 02b, 03a, 03b, 04 to 06, 07a, 07b, 08 | Work-item packet, operand positions, protection-form catalog, callers, route usage, repair inventory and judgment labelling for repair agents | 2026-12-14 | 01 merged (PR #211); 03a, 07a and 08 merged (PR #225); 02a and 02b parked and 03b absorbed ([decision](scan/remediation-strategies/README.md#effect-on-earlier-work)); the rest not implemented |
| 74 | [Code Scan reporting for remediation](scan/remediation-reporting/README.md), specifications 01 to 08, with [evidence guide](scan/remediation-reporting/evidence-guide.md), [scoped verification](scan/remediation-reporting/scoped-verification.md), [entry retrieval](scan/remediation-reporting/entry-retrieval.md) and [declared logging checks](scan/remediation-reporting/logging-privacy-checks.md) | Validated saved reports, the run manifest, coverage and claims, every caller in the HTML report, and Agent intake, comparison and verification | 2026-12-13 | 01 to 08 merged (PRs #167, #169, #171, #177, #178, #179, #181, #183); the four additions merged (PRs #184, #185, #186, #190, #191) |
| 75 | [Remediation strategies: series index](scan/remediation-strategies/README.md) | A repair strategy for each finding, chosen by the model's answer, with the guides that an agent needs to apply it | 2026-12-15 | Merged except 03, 06c and the design test |
| 75.0 | [00 Model confidence](scan/remediation-strategies/00-model-confidence.md) | The model's answers with their confidence in the packet and on the finding in the HTML report | 2026-12-15 | Merged (PR #225) |
| 75.1 | [01 Strategy index](scan/remediation-strategies/01-strategy-index.md) | The repair strategy that fits each finding, in the report and in the packet | 2026-12-15 | Merged (PR #225) |
| 75.2 | [02 Strategy cards](scan/remediation-strategies/02-strategy-cards.md) | One installed repair card for each strategy | 2026-12-15 | Merged (PR #235). No recorded result of the design test |
| 75.3 | [03 Record reach question](scan/remediation-strategies/03-record-reach-question.md) | One model question about which records an ordinary request can reach | 2026-12-15 | Experiment failed; not implemented |
| 75.4 | [04 Attempt limit and review log](scan/remediation-strategies/04-attempt-limit-and-review-log.md) | At most three failed attempts for an item, and one report for the owner | 2026-12-15 | Merged (PR #248) |
| 75.5 | [05 Answer meanings](scan/remediation-strategies/05-answer-meanings.md) | What each model question asks and what each answer claims | 2026-12-15 | Merged (PR #225) |
| 75.6 | [06 Shared code](scan/remediation-strategies/06-shared-code.md) | Places in the code that several entries reach, in the report and in the packet | 2026-12-15 | 06a merged (PR #225), 06b merged (PR #242); 06c not implemented |
| 77 | [Tests for the places a new analyzer must fill](scan/registered-kinds-tests.md) | A test fails while a new analyzer leaves one of its places empty | 2026-12-15 | Merged (PR #243) |
| 78 | [Generated lists in the user pages](scan/generated-document-lists.md) | Lists of classes, families, flags, statuses and strategies generated from the code | 2026-12-15 | Merged (PR #246) |
| 78.1 | [Read the handlers of an Express route chain](scan/express-route-chains.md) | `app.route(path).get(f).put(g)` gives one entry for each verb | 2026-12-15 | Merged (PR #251) |
| 78.2 | [Find the path table of a WSGI application by its use](scan/wsgi-path-registry.md) | WSGI entries without a fixed table name, and a panic in one entry no longer ends the scan | 2026-12-15 | Merged (PR #252) |
| 78.3 | [A password record is never cleared against its own evidence](scan/password-record-basis.md) | The answer "not a password" leaves the record in Review | 2026-12-15 | Merged (PR #253) |
| 78.4 | [A large project gets its run manifest](scan/run-manifest-limit.md) | Run manifests up to 128 MiB | 2026-12-15 | Merged (PR #254) |
| 78.5 | [Every branch of a Python elif chain is followed](scan/python-elif-chains.md) | Operations in the later branches of an `elif` chain are recorded | 2026-12-16 | Merged (PR #255) |
| 78.6 | [Missed log calls in Python, and no false "Protected"](scan/python-log-calls.md) | More Python log calls are found, and only a harmless call itself is Protected | 2026-12-16 | Merged (PR #258) |
| 78.7 | [One project list of sensitive field names](scan/project-sensitive-fields.md) | Code Scan and the Agent read one editable list, and no names stand in the code | 2026-12-16 | Merged (PR #260) |
| 78.8 | [Express routes that are dropped, and logins that do not run before the handler](scan/express-dropped-routes.md) | No Express route is lost without a note, and a login counts only where it runs | 2026-12-16 | Merged (PR #262) |
| 78.9 | [Routes of Node servers without the name of a framework](scan/general-node-routes.md), with the [Fastify and Hapi plugins](scan/fastify-hapi-plugins.md) | A route is found by the form of its call in every Node framework | 2026-12-16 | Merged (PR #263) |
| 78.10 | [The parts of a Node route are values](scan/node-route-values.md) | Path, verb and handler are read from constants, lists, tables and mounts | 2026-12-16 | In work |
| 78.11 | [Gemini is the standard decision model](scan/gemini-standard-model.md) | Examples and live checks use Gemini, and the SSRF guidance names values of the same request | 2026-12-16 | In work |
| 78.12 | [Functions that are called from outside the project](scan/functions-called-from-outside.md) | A dangerous call is found although the registration of its function was not read, in every language | 2026-12-16 | In work |
| 78.13 | [Operations that are known by their name](scan/operations-known-by-name.md) | A dangerous call of a package is found although no list names the package | 2026-12-16 | In work |
| 78.14 | [Common forms of Python web code](scan/python-common-forms.md) | Templates, SQL and logs are found in the forms of real Python applications | 2026-12-17 | In work |
| 78.15 | [A form-route record shows every use of its handler](scan/328-form-route-uses.md) | Every use of a function as a value (A), then the record of a route known only by its form with all uses of its handler (B) | 2026-12-21 | In work. A first; B a draft until its paid check |
| 78.16 | [A finding with an unread helper function is sent to the decision model](scan/unread-helper-functions.md) | Findings held back by an unread helper are judged, and a redirect to the request's own path is told from one that the sender steers | 2026-12-22 | In work |
| 78.17 | [A finding whose page output was not read is sent to the decision model](scan/unread-page-output.md) | Findings held back because the scanner did not read what a page does with a value are judged with the source of the page | 2026-12-22 | In work |
| 78.18 | [A call that names a page is recorded, and the decision model says whether it renders](scan/page-calls.md) | A page output is found although no reader knows the call that renders the page, in every language | 2026-12-23 | In work |
| 78.19 | [A page is found when its name does not stand in the call](scan/pages-named-elsewhere.md) | A page is connected to its call when a constant, a function made earlier or a class names it, in every language | 2026-12-24 | In work |
| 78.20 | [Which arguments contain a collected use?](scan/argument-use-containment.md) | Compare one byte-range rule across Python, JS, typed TS and PHP | 2026-12-25 | Pilot |
| 78.21 | [Runner names and single-entry reports](scan/runner-ownership.md) | Align recorded scope with runner slots and share single-entry bookkeeping | 2026-12-25 | In work |
| 78.22 | [Java callable inventory](scan/java-callables.md) | Record methods and directly returned lambdas with syntax-only coverage | 2026-12-25 | In work |
| 78.23 | [Java HTTP context](scan/java-http-context.md) | Keep route, method, invocation and positional binding evidence together | 2026-12-25 | In work |
| 78.24 | [Java logging](scan/java-logging.md) | Bind one message argument to the existing logging family | 2026-12-25 | In work |
| 78.25 | [Project sensitive data fields](scan/sensitive-data-fields.md) | Prefer the new YAML name while retaining both older paths | 2026-12-25 | In work |
| 78.26 | [Shared Java methods](scan/java-shared-methods.md) | Group Java logging operations by their enclosing method while keeping each route’s bindings | 2026-12-25 | In work |
| 78.27 | [A value that an earlier line gave a page is asked about by itself](scan/page-values-set-earlier.md) | A page that gets its values on one line and is shown on another is judged value by value, in every language | 2026-12-25 | In review (PR #663) |
| 135 | [Prototype writes and Java](scan/java-prototype-writes.md) | Keep Java map writes separate from JavaScript and TypeScript operations in mixed projects | 2026-12-26 | Merged (PR #692) |

### Planned

| Order | Specification | Delivers | First committed | State |
|---:|---|---|---|---|
| 130 | [Java registered methods](scan/java-registration.md) | Save source-backed handoffs without inferring execution | 2026-12-25 | In review |
| 131 | [Java path handling](scan/java-path.md) | Bind one file-read operand to the shared path analysis | 2026-12-25 | In review |
| 132 | [Java SQL text](scan/java-sql-text.md) | Keep statement text and the supplying invocation together | 2026-12-25 | In review |
| 136 | [Java process arguments](scan/java-command.md) | Keep executable and argument positions in a single vector | 2026-12-26 | Planned |
| 137 | [Java redirect destinations](scan/java-redirect.md) | Distinguish the response object from the request field that supplies the destination | 2026-12-26 | Planned |
| 138 | [Java script source](scan/java-code.md) | Distinguish script source from a data argument | 2026-12-26 | Planned |
| 139 | [Java template source](scan/java-template.md) | Separate inline compilation from resource lookup and render values | 2026-12-26 | Planned |
| 140 | [Java object deserialization](scan/java-deserialization.md) | Verify the data operand and preserve unknown type permissions | 2026-12-26 | Planned |
| 141 | [Java outbound HTTP observations](scan/java-outbound.md) | Keep fixed destinations and response data separate | 2026-12-26 | Planned |
| 142 | [Java server-side request destinations](scan/java-ssrf.md) | Bind a request string to the destination of a server call | 2026-12-26 | Planned |
| 143 | [Java document operations](scan/java-document.md) | Follow a parsed string to a typed MongoDB collection | 2026-12-26 | Planned |
| 144 | [Java multipart writes](scan/java-upload.md) | Keep the part, client filename and destination separate | 2026-12-26 | Planned |
| 149 | [Java declared field validation](scan/java-validation.md) | Join a named request field to its nonempty policy and guard | 2026-12-26 | Planned |
| 150 | [Java session cookie settings](scan/java-configuration.md) | Tie explicit flags to the cookie carrying a session identifier | 2026-12-26 | Planned |
| 151 | [Java request-selected fields](scan/java-mass-assignment.md) | Distinguish the name of a property from the assigned value | 2026-12-26 | Planned |
| 152 | [Java record authorization](scan/java-authorization.md) | Tie the manager lookup and removal to the requested record | 2026-12-26 | Planned |
| 153 | [Java password storage](scan/java-password-hash.md) | Require a password update to establish the use of a digest | 2026-12-26 | Planned |
| 154 | [Java account enumeration](scan/java-account-enumeration.md) | Link a login lookup to both responses and unresolved access | 2026-12-26 | Planned |
| 155 | [Java recovery delivery](scan/java-recovery-delivery.md) | Verify one replacement credential in an account update and a message | 2026-12-26 | Planned |
| 156 | [Java HTTP access declarations](scan/java-http-access.md) | Keep the registered method and distinguish a declared role from enforcement | 2026-12-26 | Planned |
| 145 | [Java reflected HTML output](scan/java-xss.md) | Bind a string to its servlet response and markup context | 2026-12-26 | Planned |
| 146 | [Java diagnostic response output](scan/java-exposure.md) | Require the diagnostic operation inside an HTTP body write | 2026-12-26 | Planned |
| 147 | [Java GraphQL resolvers](scan/java-graphql.md) | Bind a Spring controller argument to a declared parent and field | 2026-12-26 | Planned |
| 148 | [Java unary gRPC methods](scan/java-grpc.md) | Verify an explicit service definition and trace its scalar request field | 2026-12-26 | Planned |
| 159 | [Java HTTP handlers in their ordinary forms](scan/java-handler-forms.md) | Keep a handler as an entry when an annotation or a parameter beside it is not read | 2026-12-26 | In work |
| 160 | [Java: follow a request value through a handler body](scan/java-value-walk.md) | Follow a value through locals, branches and same-class methods; SQL text first | 2026-12-26 | In work |
| 161 | [Java: servlets as entries, and reads from the request object](scan/java-servlet-entries.md) | A class mapped by `@WebServlet` is an entry for `doGet` and `doPost`; a read from the request object starts a request value | 2026-12-27 | In work |
| 162 | [Java: a test whose answer the source fixes has one branch](scan/java-fixed-values.md) | A local that is declared with a constant and never assigned in its method has a fixed value; a test of an `if`, `?:` or `switch` with a fixed answer keeps one branch, and the other is not walked | 2026-12-27 | In work |
| 76 | [Detection parity](scan/detection-parity/README.md), with its [contract](scan/detection-parity/contract.md) and three packages of specifications | One level of detection in JavaScript, TypeScript, Python and PHP | 2026-12-15 | Plan order 1. Specifications merged (PR #244); no package implemented |
| 134 | [Python reading repairs](scan/python-reading-repairs.md) | Methods of a project class, imports of everything, functions that a framework runs, and constants of another file are followed in Python | 2026-12-25 | In work: slice 1 of 4 merged (PR #668) |
| 123 | [Shared access check](scan/645-shared-access-check.md), [the question and its measurement](scan/645-shared-access-check-question.md) | One question, for each entry whose request chooses a stored record, about what limits that choice; Python first. Overlaps package 2 of row 76 | 2026-12-25 | Parked draft: not approved, not started ([issue 645](https://github.com/zazzcode/zazzles/issues/645)) |
| 128 | [Registration and report files](scan/evidence-file-layout.md) | Separate registration, home assignment and rendering from their verification helpers | 2026-12-25 | In work |
| 63 | [Phase 7: npm corpus and direct-model baseline](scan/architecture-phase-7-npm-corpus.md) | A pinned npm library corpus, answer keys and a direct-model baseline | 2026-11-17 | Plan order 4 (waypoint W2) |
| 64 | [Phase 8: npm library mode](scan/architecture-phase-8-npm-library-mode.md) | Library-mode scanning on the existing analyzers | 2026-11-17 | Starts after phase 7 (waypoint W4) |
| 65 | [Phase 9: Drupal](scan/architecture-phase-9-drupal.md) | Drupal module routes as PHP entries | 2026-11-17 | Planned |
| 80.1 | [Document scope 1: filter-scope facts](scan/document-scope-1-filter-facts.md) | Where a MongoDB filter's keys come from, and a scope action in NoSQL recommendations | 2026-12-14 | Stopped 2026-12-15, not implemented. A new attempt needs a new proposal ([decision](scan/remediation-strategies/README.md#effect-on-earlier-work)) |
| 80.2 | [Document scope 2: authorization candidates](scan/document-scope-2-authorization.md) | Authorization records for native MongoDB operations | 2026-12-14 | Stopped 2026-12-15, not implemented. A new attempt needs a new proposal ([decision](scan/remediation-strategies/README.md#effect-on-earlier-work)) |
| 80.3 | [Document scope 3: filter peers](scan/document-scope-3-filter-peers.md) | Sibling filter-key comparison for those records | 2026-12-14 | Stopped 2026-12-15, not implemented. A new attempt needs a new proposal ([decision](scan/remediation-strategies/README.md#effect-on-earlier-work)) |
| 81 | [Code Scan outcome plan](scan/result-outcomes/README.md) | Carry established claims through reports and installed remediation | 2026-12-19 | Planned |
| 81.1 | [Result columns A](report-shared-code-middleware/350-result-columns.md#review-model) | Six result columns and shared counts | 2026-12-19 | Planned after step 05 |
| 81.2 | [Result columns B](report-shared-code-middleware/350-result-columns.md#review-model) | Report labels and SARIF levels | 2026-12-19 | Planned after step 05 |
| 81.3 | [Result columns E](report-shared-code-middleware/350-result-columns.md#review-model) | Confirmed data exposure on established findings | 2026-12-19 | Planned after step 05 |
| 81.4 | [Result columns P](report-shared-code-middleware/350-repair-impact.md#sequence-repairs-by-impact) | Sequence all repairs by impact in reports and installed guidance | 2026-12-19 | Planned after step 05 |
| 81.5 | [Result columns C](report-shared-code-middleware/350-result-columns.md#review-model) | One saved protection answer for every reader | 2026-12-19 | Planned after step 05 |
| 81.6 | [Result columns D1](report-shared-code-middleware/350-result-columns.md#review-model) | Result terminology in guides | 2026-12-19 | Planned after step 05 |
| 81.7 | [Result columns D2](report-shared-code-middleware/350-result-columns.md#review-model) | Sample views and final vocabulary checks | 2026-12-19 | Planned after step 05 |
| 81.8 | [Route identity under a mount](report-shared-code-middleware/350-router-mount-identity.md) | One entry for each way to a route, a saved fact for a prefix that was not read, and a comparison that explains a folded duplicate | 2026-12-21 | Proposed. No model request |
| 81.9 | [Outbound destination question](report-shared-code-middleware/350-outbound-destination.md) | One closed question that settles outbound records whose destination no input chooses | 2026-12-21 | Proposed. Paid check after step 07 |
| 81.10 | [A smaller report page](report-shared-code-middleware/350-page-size.md) | Each repeated text of the HTML page is printed once; only the page changes, and no detail is removed | 2026-12-21 | Proposed. No model request. Before the sample re-export |
| 81.11 | [Logging a whole configured address](report-shared-code-middleware/350-log-configured-address.md) | A scanner rule gives Poor practice when the whole value of a configured address is written to a log, with its own strategy “log the host only”; a host-only line is Protected by rule; one closed question for a value through unread code | 2026-12-21 | Proposed. Paid check after step 07 |
| 81.12 | [No limit on login attempts](report-shared-code-middleware/13-login-attempts.md) | One closed question for each route that checks or sets a credential; Poor practice at most when no limit on attempts is seen in the scanned code | 2026-12-21 | Proposed. Built first after step 07. Paid check on the owner's word |
| 81.13 | [Options of a call](report-shared-code-middleware/10-call-options.md) | 10a saves a call on a value that is not project code with its whole argument list; 10b asks one closed question about the arguments, also those not given | 2026-12-21 | Proposed. 10a sends no request. 10b has a paid check on the owner's word |
| 81.14 | [Cross-site change](report-shared-code-middleware/12-cross-site-change.md) | One closed question for each state-changing route that reads a cookie | 2026-12-21 | Proposed. After 10a. Paid check on the owner's word |
| 81.15 | [Route checks](report-shared-code-middleware/11-route-checks.md) | A comparison of routes by path, and one closed question whether what runs before a route is enough for what it does | 2026-12-21 | Proposed. One owner fork open. Paid check on the owner's word |
| 81.16 | [Hold triggers once](report-shared-code-middleware/363-hold-triggers-once.md) | A packet v2 response stores each distinct hold trigger once; a hold names its triggers by position | 2026-12-21 | In work |
| 81.17 | [Packet site needs an operation](report-shared-code-middleware/465-packet-site-operation.md) | A sink without a byte range or file digest is no operation, so it has no packet site and no same-operation peers | 2026-12-22 | In work |
| 81.18 | [A route-group closure is no handler](report-shared-code-middleware/php-route-group-closure.md) | A PHP closure whose body registers routes is a group body, not the handler of a route `ANY /` | 2026-12-22 | In work |
| 81.19 | [Candidates for the judge](report-shared-code-middleware/06c-judge-candidates.md) | The registration collector keeps the lines that the positive sign only counted, with their entry sets, in memory for the decision model; no saved byte changes | 2026-12-22 | In work |
| 81.20 | [What a middleware function does](report-shared-code-middleware/14-middleware-behavior.md) | Two closed questions for each placed middleware function: what the code does, then whether that is weak; Review at most | 2026-12-22 | Planned. After step 08 |
| 126 | [PHP reader layout](scan/php-reader-layout.md) | Separate value collection, helper dispatch and SQL text recording within the PHP reader | 2026-12-25 | In work |
| 124 | [Sensitive fields of a stored record in a response](scan/sensitive-record-fields.md) | The exposure analyzer records and asks about passwords, card data and personal data that a response sends, in Python, JavaScript and TypeScript; fixed text ends in Review | 2026-12-25 | Planned. The free count and each paid check wait for the owner's word |
| 125 | [Python call and route context](scan/python-call-context.md) | Protect caller, definition, argument and import relationships | 2026-12-25 | In work |
| 125.1 | [Python value collection](scan/python-value-layout.md) | Separate value collection, bindings and call facts while preserving the reader’s answers | 2026-12-25 | In work |
| 127 | [JavaScript and Python reader files](scan/reader-file-layout.md) | Group JS and TS flow, registration facts, routes and their language tests by responsibility | 2026-12-25 | In work |
| 133.1 | [Which invocation does the decision model see](scan/invocation-evidence.md) | An offline test of which call and which operation each SQL question identifies, in Python, JavaScript and TypeScript | 2026-12-25 | In review (PR #669). [Results](../evaluation/invocation-evidence.md) |
| 133.2 | [Give each invocation its own question](scan/invocation-evidence-repair.md) | One SQL question for each way to reach an operation, which names its calls and holds the source it depends on, in Python, JavaScript and TypeScript | 2026-12-25 | In review, three slices (PR #670, #671, #672) |

## 2. Dependency Audit (`audit/`)

Specifications live in [`audit/`](audit/README.md).

| Order | Specification | Delivers | First committed | State |
|---:|---|---|---|---|
| 60 | [Dependency Audit series](audit/README.md) | Package-manager audit with advisory detail, versioned findings JSON and reporting. The [improvement plan](audit/08-remediation-facts.md) covers remediation facts in 08 and service, driver, image and OS evidence in 07. The [service, image and base OS draft](audit/05-services-images-os.md) adds lifecycle upgrade recommendations. | 2026-11-28 | Plan order 2. 01 to 04 and 07 to 19 merged. 05 not written; [06 Yarn](audit/06-yarn.md) specified 2026-12-20, slices 1 to 5 implemented, not merged; the services, images and base OS draft not implemented |
| 87 | [Audit gaps from the first end-to-end remediation](audit/25-first-run-gaps.md) | A check of pnpm commands with the real pnpm (result: none is printed), one route for a leftover copy, a note on parent upgrades, usage per workspace member | 2026-12-22 | Slice 1 in review |
| 84 | [Audit HTML reports](audit/20-html-report/README.md) | Shared Zazzles styling and three project detail views for Audit, with a [Juice Shop mockup](audit/20-html-report/juice-shop-audit.html) | Not committed | Draft for review after the shared project views |
| 101 | [Audit support dates](audit/28-support-dates.md) | Audit shows until when each installed and proposed version line gets security fixes, or that it is unknown | 2026-12-23 | In work (issue #499) |
| 89 | [Audit reports say what is open](audit/26-report-open-findings.md) | Reports count the advisories without a plan, and tell a planned, an unaudited and a clean project apart | 2026-12-23 | In review |
| 114 | [Help, tools that are not used, and the last line](audit/31-tool-lookup-help.md) | `audit --help` works, an installed tool that Audit does not use is explained, and the last line has no false zero | 2026-12-23 | In review |
| 116 | [Count a copy as cleared only when it does not come back](audit/33-clears-check.md) | A row's `clears` leaves out a copy that a planned upgrade installs again, and says what to check when Audit cannot tell | 2026-12-23 | In review |
| 119 | [Hold a release whose new dependency is too young](audit/36-young-dependencies.md) | A release that brings in a package younger than the minimum release age is treated as too new itself; an unknown publish time is named | 2026-12-23 | In review |
| 133 | [Dependency Audit for Java, phase 1](audit/37-java/README.md) | A Maven project is audited, analysed and reported: packages resolved from `pom.xml` as Maven does, advisories with fix targets, paths, scope, SBOM and replay. Five specifications, one for each pull request: [ecosystem table](audit/37-java/37a-ecosystem-table.md), [Maven resolver](audit/37-java/37b-maven-resolver.md), [saved inventory](audit/37-java/37c-saved-inventory.md), [Maven findings](audit/37-java/37d-maven-findings.md), [reports and guides](audit/37-java/37e-maven-presentation.md) | 2026-12-25 | Specified. No package is built |
| 134 | [Dependency Audit for Java: recommendations and the way to parity](audit/38-java-remediation/README.md) | For a Maven project, each recommendation is one change of one value in one `pom.xml`, tried by resolving the changed files again; the plan, the digest, the reports and the queries show it as for Node. Five specifications, one for each pull request: [copies](audit/38-java-remediation/38a-maven-copies.md), [trials](audit/38-java-remediation/38b-maven-trials.md), [release facts](audit/38-java-remediation/38c-maven-release-facts.md), [rows for a change of a manifest](audit/38-java-remediation/38d-manifest-change-rows.md), [the plan](audit/38-java-remediation/38e-maven-plan.md), and beside the stack [the Agent reads a Maven run](audit/38-java-remediation/38f-agent-reads-maven.md). Later phases are outlined | 2026-12-25 | Specified. No package is built |
| 115 | [PHP record, code spans, Packagist status, Yarn 4 commands](audit/32-small-data-fixes.md) | Both flags read the documented PHP record, code spans are no paths, Packagist gives the current abandonment, and a Yarn 4 lockfile gives the commands | 2026-12-23 | In review |
| 118 | [Facts beside the plan](audit/35-python-and-age-facts.md) | npm commands keep the release-age limit, and Audit says when a fix can be installed, which Python packages lack a wheel, which floors are too low, and which advisory record covers the version | 2026-12-23 | In review |
| 116 | [Python pins that have to move](audit/33-python-pins-to-move.md) | Audit names the pins that exclude what a recommended Python release requires, or says that it is unknown | 2026-12-23 | In review |
| 112 | [Sort release lists once](audit/29-sort-releases-once.md) | Audit sorts the release list of a package once in a plan search, which makes `remediate outcome` and other replays of a capture faster with the same result | 2026-12-23 | In review |
| 113 | [Publisher advisories](audit/30-publisher-advisories.md) | Audit checks every installed public package against its publisher's own GitHub advisories, marks what no database lists yet, and avoids covered versions as targets | 2026-12-23 | In work (issue #523) |
| 129 | [pnpm command test fixtures](audit/pnpm-fixture-layout.md) | Organize the pnpm integration cases while preserving their order and exact inputs | 2026-12-25 | In work |

<a id="3-remediation-skills-agent"></a>

## 3. Remediation Framework (`agent/`)

[Implementation contracts](agent/framework-rebuild/README.md) define the workflow and its verification boundaries.

| Order | Specification | Delivers | First committed | State |
|---:|---|---|---|---|
| 62 | [Dependency remediation](agent/README.md) | Agent-led strategy, Go verification, signed evidence and independent review | 2026-12-12 | Core workflow implemented for qualified locked npm and pnpm projects |
| 72 | [Target application standards and team preferences](agent/target-preferences.md) | Installed README for project standards and a team preferences starter read before every repair | 2026-12-15 | Merged (PR #233) |
| 73 | [Source remediation workflow and automation](agent/source-remediation-workflow/README.md), specifications 01 to 05 | One repeatable loop for Code Scan findings, team settings, and a guide to running Audit and Code Scan in CI or on a schedule | 2026-12-15 | Slice 1, the automation guide, merged (PR #232); slices 3 and 4 not implemented |
| 82 | [Remediation outcome workflow](agent/result-outcomes/01-installed-workflow.md) | Installed skills, review history and verification of Sensitive Data Exposure | 2026-12-19 | Prerequisites in 350, workflow after checkpoint |
| 86 | [Skill organization and rules from the first end-to-end run](agent/skill-organization.md) | One card per package manager, a grouped skill entry, the rules accepted after that run, and two clearer card names | 2026-12-22 | In progress |
| 95 | [Working tests before the first upgrade](agent/tests-before-remediation.md) | A card that puts working tests before any upgrade, and seeded standards for writing them, one general and one per language | 2026-12-23 | In progress |
| 96 | [Prepare the project's text before a run](agent/prepare-project-text.md) | Step 0: a separate subagent removes or rewords text that would mislead a remediating agent, in any application | 2026-12-23 | In progress |
| 97 | [`remediate outcome`: explain unpaired copies](agent/outcome-several-copies.md) | `outcome` says why associations of a package with several copies stay undecided, and how the versions in the lockfile compare with the affected range | 2026-12-23 | In progress |
| 98 | [Zazzles improvement loop](agent/zazzles-improvement-loop.md) | A repository skill that finds gaps in zazzles on sample applications, discusses recommendations with the owner, builds them and repeats | 2026-12-23 | In review |
| 99 | [Proof that an attack is stopped, and required follow-ups](agent/proof-and-follow-up.md) | What proves that a fix stopped an attack, what to do when it cannot be tested, and a report section for a weakness that an upgrade does not remove | 2026-12-23 | In progress |
| 100 | [Find what an upgrade changed in the application](agent/check-upgrade-changes.md) | Steps that find removed features, new defaults and new limits after an upgrade, a start of the application as a developer does it, and saved logs of the first test runs | 2026-12-23 | In progress |
| 101 | [Look up the publishers' own advisories](agent/publisher-advisories-lookup.md) | The remediating agent compares every installed package with its publisher's advisories until Audit does it | 2026-12-23 | In progress |
| 102 | [The pull request tells the team everything](agent/pull-request-overview.md) | An overview of what is fixed, what is not and why, at the top of each pull request, because most runs are unattended | 2026-12-23 | In progress |
| 103 | [Prove a fix in Python and PHP, and cover what Audit does not check](agent/python-php-proof.md) | The commands and conditions that prove a fix there, a lookup for packages that Audit does not audit, and full commits for packages from Git | 2026-12-23 | In progress |
| 104 | [Plan upgrades in Python and PHP, and remove unused packages](agent/python-php-planning.md) | Removals before upgrades, packages that block each other, the order of a Python upgrade and the full installed list | 2026-12-23 | In progress |
| 105 | [User documentation of the remediation rules](agent/remediation-rules-docs.md) | `docs/remediation/`: what the remediation agent does, why, what a pull request shows and what a team can change, for packages, own code and both | 2026-12-23 | In progress |
| 106 | [`remediate installed`: what an install really contains](agent/installed-packages.md) | A list of the packages on disk after an install, and its use in `outcome` to settle unpaired copies and to find affected ones that the lockfile does not show | 2026-12-23 | Built, in review |
| 107 | [Working rules for reviews, models and runs](agent/working-rules.md) | At least two and at most four review passes, one table of models for several vendors, an improvement loop that tests the installed skill alone, and a terminal cheat sheet by purpose | 2026-12-23 | In review |
| 108 | [Review-fix loop for pull requests](agent/pr-review-fix-loop.md) | One skill that takes a draft through review passes and fixes until it is ready for the owner, and pull request skills that work without questions | 2026-12-23 | In review |
| 109 | [Choose a safe version and prove it is used](agent/choose-version.md) | Parents before forced versions, the cooldown period, the lockfile check, and corrections in the package manager cards | 2026-12-23 | In progress |
| 110 | [Replace a package that has no safe version](agent/replace-library.md) | Own code for the used part first, then another package, otherwise not fixed | 2026-12-23 | In progress |
| 111 | [Organize the installed skill and standards](agent/skill-index.md) | One index of all cards, step 0 first, a stronger model when stuck, shorter standards, new preferences | 2026-12-23 | In progress |
| 113 | [Starter files on an update of the installation](agent/starter-file-updates.md) | The installer renews a starter file that nobody changed and names each file it keeps; the install guide keeps private files out of container images; the message of a full review log says what an unattended agent does | 2026-12-23 | In review |
| 120 | [Set up the optional GitHub token](agent/publisher-token-setup.md) | Numbered setup instructions for the token of the publisher check, and what the remediating agent does when the check stops or GitHub refuses the token | 2026-12-23 | In review |
| 121 | [Check commands for the team, and advisories that a release only warns about](agent/command-and-warning-checks.md) | Four written checks for each command that the team gets, and a required follow-up when a new version only warns about an advisory | 2026-12-23 | In review |
| 122 | [Check the whole run before the final message](agent/closing-check.md) | A list of five points in the installed skill, kept with its proofs in the work record, so that reviews, the final audit and the final state are not lost in a long run | 2026-12-23 | In review |
| 157 | [Coding guidelines for Python](agent/coding-guidelines-python.md) | A starter standard for target applications, with a first section about imports | 2026-12-26 | In review |
| 158 | [The installer connects AGENTS.md and CLAUDE.md](agent/agent-files.md) | A section leads every coding agent to the remediation guide and the standards | 2026-12-26 | In review |

<a id="5-repository-and-release"></a>

## 4. Repository and release

Layout, tooling and release work that spans modules. The
[agent tooling plan](token-optomization-tools/README.md) gives the review order for series 85.

| Order | Specification | Delivers | First committed | State |
|---:|---|---|---|---|
| 52 | [Historical repository layout contract](repository-layout.md) | Original top-level module directories and per-module user docs | 2026-11-21 | Merged (PR #37) |
| 58 | [Markdown diff linting](markdown-diff-linting.md) | CI lint of added Markdown for prompt injection and hidden text | 2026-11-25 | Merged (PR #53) |
| 61 | First release of `scan` and `audit` (`first-release.md`) | Release workflow, macOS and Linux binaries, a GitHub Action, promotion to `main` | Not written | After Dependency Audit 05. Own worktree; the owner merges to `main` and tags |
| 67 | [CI selective tests](ci-selective-tests.md) | Pull-request CI tests only affected packages, split by area | 2026-12-08 | Merged (PR #95) |
| 68 | [PR slices and file-count limits](pr-size-limits.md) | A file-class counter, a configurable cap on counted files checked in draft review and CI, and slice rules for Zazzles pull requests | 2026-12-13 | Merged (PR #180) |
| 79 | [Documentation improvement](docs-improvement.md) | User guides, module landing pages and architecture references reorganized; kept as history | 2026-12-01 | Merged (PR #64) |
| 83 | [Project HTML detail views](report-detail-views.md) | One project default and an offline view selector for Code Scan and Dependency Audit | 2026-12-19 | Planned after the 350 checkpoint |
| 85.1 | [Worktree identity and baseline](token-optomization-tools/01-baseline.md) | Root checks and comparable client usage records | 2026-12-21 | In review · PR #432 |
| 85.1b | [GPT Sol baseline and collection](token-optomization-tools/01b-live-baselines.md) | Measure six tasks once each on GPT-6.2 Sol at medium effort | 2026-12-21 | In review · PR #438 |
| 85.2 | [Go navigation](token-optomization-tools/02-gopls.md) | Verify client navigation and replay the six Sol tasks with gopls available | 2026-12-21 | In review · PR #440 · savings inconclusive |
| 85.2b | [Go lookup instructions](token-optomization-tools/02b-go-routing.md) | Verify direct LSP definitions and callers in two Sol Medium tasks | 2026-12-21 | PR #446 · 2/2 correct · savings unproven |
| 85.3 | [QMD indexing](token-optomization-tools/03-qmd.md) | Persistent local search with automatic incremental refresh | 2026-12-21 | Local CLI pilot verified · two clients pending |
| 85.4 | [Active work](token-optomization-tools/04-active-work.md) | Select specs and standards for each stacked PR | 2026-12-21 | Planned |
| 85.5 | [Three-worktree trial](token-optomization-tools/05-rollout.md) | Verify isolation and measure savings per client | 2026-12-21 | Planned |
| 85.6 | [Graphicle experiment](token-optomization-tools/06-graphicle.md) | Measure added value on unresolved cross-package tasks | 2026-12-21 | Conditional on 85.5 |
| 126 | [Language support guidance](language-guidance.md) | Separate syntax, runner and analyzer verification | 2026-12-25 | In work |
| 160 | [Standards and agent guidance](standards-and-methodology.md) | Route project rules to their owners and align the Zazzles workflow | 2026-12-27 | In work |
| 161 | [Skill authoring](skill-authoring.md) | Separate Zazz framework and Remediation skill authoring and preserve target independence | 2026-12-27 | In work |

## Maintaining this index

Add entries and update state in [`index.md`](index.md). Follow
[catalog maintenance](../standards/spec-hygiene.md#maintaining-the-specification-index)
for new work, merges and older instructions that point here. Keep these tables as a snapshot.
