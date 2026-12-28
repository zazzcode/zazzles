# Implementation plan

**Reconciled: 2026-12-16**, with `stage` at `632dd960`.

This page owns the roadmap: what exists, what comes next and what is planned. **Implemented** means that code and tests exist on
`stage` within stated limits. It does not mean complete coverage, and there is no release yet. Contracts are in the
[specifications](../specifications/index.md), measurements in `.zazz/evaluation/`. This page approves no work and no paid
model requests.

## Product goals and capability boundaries

| Module | What it does | State |
|---|---|---|
| [Code Scan](../../scan/README.md) (`scan/`) | Finds weaknesses, poor practices, open questions and protections in source | Implemented for JavaScript, TypeScript, Python, PHP and [selected Java handlers](../../docs/scan/running-scans.md#java-scan-scope-and-coverage). [Coverage varies](../../docs/scan/detection-capabilities.md#vulnerability-families) |
| [Dependency Audit](../../audit/README.md) (`audit/`) | Runs the package manager's audit, adds advisory data, and recommends and compares updates | Implemented for npm, pnpm, Python and Composer. [Design](../architecture/sca-design.md) |
| [Remediation Framework](../../docs/agent/README.md) (`agent/`) | Gives the user's coding agent a skill and the `remediate` tool | Signed workflow for qualified locked npm and pnpm projects. For Code Scan findings, repair guides, commands that inspect, compare and verify saved runs, and a review log |

Each tool keeps its own findings. The [boundaries](../architecture/README.md#products-and-their-boundaries) are in the architecture, the
planned paid product in the [editions overview](../../README.md#editions).

<a id="detection-generalization-direction"></a>

## Direction: generalize detection, let the judge decide

**The aim (owner, 2026-11-25):** a new driver version, ORM or validation library needs no scanner change, or as little as possible. The
scanner records an operation by what it does and where its data comes from, and the decision model answers closed questions about it.
The rules are in [scan design](../standards/general-detection.md#the-goal-general-patterns-and-the-decision-model), the reasons in the
[technical approach](../../docs/technical-approach.md#generalize-detection), the results in the
[learnings](../learnings/detection-generalization/README.md).

<a id="delivery-priorities"></a>
<a id="next-up"></a>

## Next up

Each item starts when the owner assigns it. See the [language roadmap](scan-language-foundation.md#java-after-the-first-logging-binding) for Java work and the [architecture guide](../architecture/README.md#changing-a-language-reader-or-analyzer) for changes to any reader.

| Order | Work | State |
|---|---|---|
| 1 | **Detection plan:** one level of detection in JavaScript, TypeScript, Python and PHP | **Planned.** The [specifications](../specifications/scan/detection-parity/README.md) are merged ([#244](https://github.com/zazzcode/zazzles/pull/244)), no package is built. See [below](#detection-plan) |
| 2 | **Dependency Audit** | Yarn ([specified](../specifications/audit/06-yarn.md), v1 and Berry; slices 1 to 5 implemented, not merged; [fix commands and the Agent's Yarn work](../specifications/audit/22-yarn-commands.md) in four stacked slices, not merged), then Java ([proposal](../proposals/audit-java.md) merged; Maven findings and the Java line are [merged](../specifications/audit/37-java/README.md); **paused on 2026-12-28 and not part of release 1.0.0**: [where it stands](../specifications/initiatives/java-dependency-audit/index.md#paused-on-2026-12-28)), the [remediation plan and its page](../specifications/initiatives/audit-remediation-planner/index.md) for npm, pnpm, Yarn, Python and PHP (started, nothing specified), Bun, services and base images. [Series](../specifications/audit/README.md) |
| 2, at the same time | **First release** of `scan` and `audit` for macOS and Linux | No specification yet. The owner merges to `main` and tags |
| 3 | **Remediation Framework** | [Contracts](../specifications/agent/README.md): Python, PHP and the qualifications that the signed workflow still lacks |
| 4 | **npm library scanning** | [Waypoints](#before-library-scanning) |

### Repairing Code Scan findings

**Planned on 2026-12-19 · Sensitive Data Exposure.** Apply the [outcome standard](../standards/scan-design.md#one-outcome-for-each-claim)
from existing detection evidence to reports and the installed remediation skill. [Issue 350](https://github.com/zazzcode/zazzles/issues/350)
adds Exposed alongside Vulnerable at the highest repair priority. Track this work in delivery order.

| Stage | Contract | Exit condition |
| --- | --- | --- |
| After the step 05 packet | [Code Scan plan](../specifications/scan/result-outcomes/README.md) and [shared contract](../specifications/report-shared-code-middleware/350-result-columns.md) | The six outcomes agree across records, reports, SARIF, manifests, Agent queries and review. The installed skill can act on a new exposure. [Impact sequencing](../specifications/report-shared-code-middleware/350-repair-impact.md#sequence-repairs-by-impact) puts the shared ten-route repair first and retains every local repair. |
| Checkpoint | [Comparison rules](../specifications/report-shared-code-middleware/350-result-columns.md#comparison-with-the-parent) | Every reclassification is accounted for. The owner decides the timing of middleware and the sample refresh. |
| Remediation session | [Agent plan and verification](../specifications/agent/result-outcomes/README.md) | Both installed skill copies, strategy guidance, review history and independent verification pass the end-to-end cases on install and refresh. |
| Code Scan reporting session | [Scan implementation plan](../specifications/scan/result-outcomes/README.md#implementation-plan) and [shared plan and tests](../specifications/report-detail-views.md#delivery-and-scope) | After the checkpoint and documentation, update the settings reader, then Scan, then installer selection. Verify `reports.default_view`, the Report cards fallback and offline switching in all four sections. |
| Separate Dependency Audit reporting session | [Audit 20](../specifications/audit/20-html-report/README.md) and [Juice Shop mockup](../specifications/audit/20-html-report/juice-shop-audit.html) | After V1–V5, verify [V6](../specifications/report-detail-views.md#acceptance) across five Audit lists. Reuse the shared default and selector. Verify transitions preserve filters and selection. Check that split view opens the selected instance’s advisories and preserves their individual severities. Apply the shared styling to comparison evidence and preserve its script-free reading order. |
| Audit package freshness | [Default-on proposal and F1–F4](../specifications/audit/20-html-report/README.md#default-package-freshness) | After Audit reporting, enable freshness on new assessments for eligible direct npm and pnpm dependencies. Retain explicit opt-out, cache-only offline lookups and saved evidence on replay. |

The reporting checkpoint does not complete the remediation session. The following work retains its own scope.

| Work | Not started |
|---|---|
| [Strategy series](../specifications/scan/remediation-strategies/README.md#where-things-stand) | Middleware definitions and the design test |
| [Source workflow](../specifications/agent/source-remediation-workflow/README.md#slices) | The installed workflow guide, after the design test, with the [open points of the review log](../specifications/agent/source-remediation-workflow/README.md#what-spec-04-must-add), and the page for owners |

<a id="detection-plan"></a>

### The detection plan

The [first round over twelve applications](../evaluation/application-scans-20261215.md) compared Code Scan with answer keys written
from source: of 446 known weaknesses 218 were found, 21 stayed in Review and 17 were missed although the form is covered. The rest
are forms, languages or kinds without a check. The plan has three packages, and work can stop after any of them:

1. **Following code.** Records that vanish because the scanner stops reading: choice statements, callbacks, loops, helpers, and entries
   registered in another module. Scan time comes first: 26 optional filters in one handler (one file in PHP) take a minute or more today
   ([Python](../../docs/scan/python-support.md), [PHP](../../docs/scan/php-support.md)).
2. **Records and access.** Who may act on a record that the request chooses.
3. **Check families.** Most of the [families without Python support](../../docs/scan/python-support.md#families-without-python-support),
   and the same rule in all languages.

Small fixes outside the packages come first where a package needs them. The decisions that the plan asks of the owner are in
[its README](../specifications/scan/detection-parity/README.md#decisions-for-the-owner-that-span-packages) and in the README of each package.

<a id="before-library-scanning"></a>

### Before library scanning (waypoints)

| Waypoint | Work | State | Needed before |
|---|---|---|---|
| W0 | [Command bypass support](../specifications/scan/command-bypass-support.md) | Merged ([#34](https://github.com/zazzcode/zazzles/pull/34)) | W4 |
| W1 | Judge the JavaScript command samples again, as a baseline | Owner's call | W4 |
| W2 | [npm corpus, answer keys and direct-model baseline](../specifications/scan/architecture-phase-7-npm-corpus.md) | Ready to assign | W3 stage 2, W4, W5 |
| W3 | [Prototype pollution](../specifications/scan/prototype-pollution.md), with [write shapes](../specifications/scan/pollution-write-shapes.md) and [walk start](../specifications/scan/pollution-walk-start.md) | Applications merged ([#35](https://github.com/zazzcode/zazzles/pull/35), [#36](https://github.com/zazzcode/zazzles/pull/36)). Libraries follow W2 and W4 | The pollution rows of the corpus |
| W4 | [Library mode on the existing analyzers](../specifications/scan/architecture-phase-8-npm-library-mode.md) | After W2 | Every library result |
| W5 | Option contracts for argument arrays, `git` first | No specification. Decide after W2 | The `simple-git` row |
| W6 | Judging libraries: trust of parameters, arguments of callers | No specification. After W4 | Paid library judgment |
| W7 | Code execution in libraries: compile-to-JS, deserialization, dynamic `require` | No specification. After W4 | `ejs`, `pug`, `lodash`, `ajv`, `node-serialize` |

<a id="completed-functionality"></a>
<a id="supported-capability-checklist"></a>
<a id="complete-delivery-list"></a>
<a id="analysis-pack-mvp-initiative"></a>
<a id="symfony-application-security-lane"></a>

## Completed functionality

Every row is an implemented subset on `stage`. What is read in which language and what is not is in
[detection capabilities](../../docs/scan/detection-capabilities.md); the families and their protocols are in the
[analyzer table](../architecture/analysis-packs.md#current-implementation-status).

### Main functionality merged since 2026-11-28

| Functionality | What it gives | Pull requests | Reference |
|---|---|---|---|
| Juice Shop gaps | Configured secrets in logs, credentials in related response records, outbound destinations | [#65](https://github.com/zazzcode/zazzles/pull/65) | [Results](../evaluation/fix-juiceshop-gaps-results.md) |
| Checks of saved reports | A saved report is validated before it is used, and old reports can be exported again | [#167](https://github.com/zazzcode/zazzles/pull/167) | [Reading a saved report](../architecture/saved-results.md#reading-a-saved-report) |
| Run manifest | `--run-manifest` records what was read, selected, judged and not covered | [#169](https://github.com/zazzcode/zazzles/pull/169), [#171](https://github.com/zazzcode/zazzles/pull/171), [#177](https://github.com/zazzcode/zazzles/pull/177), [#185](https://github.com/zazzcode/zazzles/pull/185), [#205](https://github.com/zazzcode/zazzles/pull/205) | [Run manifest](../architecture/saved-results.md#run-manifest) |
| Work with saved evidence | `remediate` inspects, compares and verifies runs and hands one item to an implementer | [#179](https://github.com/zazzcode/zazzles/pull/179), [#181](https://github.com/zazzcode/zazzles/pull/181), [#183](https://github.com/zazzcode/zazzles/pull/183), [#206](https://github.com/zazzcode/zazzles/pull/206), [#208](https://github.com/zazzcode/zazzles/pull/208), [#211](https://github.com/zazzcode/zazzles/pull/211) | [Saved evidence](../../docs/agent/code-scan-evidence.md) |
| Callers in offline reports | The HTML of a saved run, exported with its manifest, leads from each scanned caller to its shared group and recorded evidence | [#178](https://github.com/zazzcode/zazzles/pull/178) | [Open a saved run in HTML](../../docs/scan/running-scans.md#open-a-saved-run-in-html) |
| Declared logging checks | A project names one logging call at one caller, the request fields that it must not log and an approved fixed message. The scan records which of them it sees. The Agent generates such a check from the project's privacy settings | [#190](https://github.com/zazzcode/zazzles/pull/190) to [#193](https://github.com/zazzcode/zazzles/pull/193) | [Declared logging regression](../../docs/scan/running-scans.md#record-a-declared-logging-regression) |
| MongoDB observations | The scanner states what the lines show about a value that reaches a MongoDB call, and sends it with the question | [#209](https://github.com/zazzcode/zazzles/pull/209), [#226](https://github.com/zazzcode/zazzles/pull/226) | [Query judgment](../architecture/query-judgment.md) |
| Model confidence | The answer, its probability and the confidence stand beside each finding and decide no finding | [#225](https://github.com/zazzcode/zazzles/pull/225) | [Probability and confidence](../architecture/decisions.md#probability-and-confidence) |
| Repair strategies | Each finding names the pattern that repairs it | [#225](https://github.com/zazzcode/zazzles/pull/225) | [Repair strategies](../architecture/decisions.md#repair-strategies) |
| Answer meanings | Each model answer carries a sentence that says what it claims | [#225](https://github.com/zazzcode/zazzles/pull/225) | [Answer meanings](../architecture/decisions.md#answer-meanings) |
| Shared code | The report lists operations, functions and wrappers that several entries reach, and the work packet carries them | [#225](https://github.com/zazzcode/zazzles/pull/225), [#242](https://github.com/zazzcode/zazzles/pull/242) | [Shared code](../architecture/saved-results.md#shared-code) |
| Team preferences | The installer adds a file where a team says how its code is written, and every repair reads it first | [#233](https://github.com/zazzcode/zazzles/pull/233) | [Contract](../specifications/agent/target-preferences.md) |
| Strategy cards | One installed repair card for each strategy, with notes for JavaScript, Python and PHP data layers | [#235](https://github.com/zazzcode/zazzles/pull/235) | [Contract](../specifications/scan/remediation-strategies/02-strategy-cards.md) |
| Attempt limit and review log | `remediate review` stops an item after three failed attempts and writes one report for the owner | [#248](https://github.com/zazzcode/zazzles/pull/248) | [Contract](../specifications/scan/remediation-strategies/04-attempt-limit-and-review-log.md) |
| Judging every finding | A scan judges every finding that needs it | [#227](https://github.com/zazzcode/zazzles/pull/227), [#228](https://github.com/zazzcode/zazzles/pull/228) | [Contract](../specifications/scan/no-judge-cap.md) |
| How a result is decided | The user page explains Review and where a probability counts | [#229](https://github.com/zazzcode/zazzles/pull/229) | [Interpreting results](../../docs/scan/interpreting-results.md#how-a-result-is-decided) |
| Stored MongoDB documents | An unsure answer about a stored document stays in Review | [#230](https://github.com/zazzcode/zazzles/pull/230) | [Native MongoDB calls](../architecture/decisions.md#native-mongodb-calls-and-stored-documents) |
| Functions called through a module | `module.name(...)` in JavaScript and TypeScript is followed into its file | [#231](https://github.com/zazzcode/zazzles/pull/231) | [Contract](../specifications/scan/js-module-member-calls.md) |
| Automation guide | Audit and Code Scan in CI or on a schedule | [#232](https://github.com/zazzcode/zazzles/pull/232) | [Guide](../../docs/automation.md) |
| Standards of 2026-12-15 | [Scan design](../standards/scan-design.md), [model requests](../standards/decision-model-requests.md), [analyzers](../standards/analyzers.md) | [#225](https://github.com/zazzcode/zazzles/pull/225), [#234](https://github.com/zazzcode/zazzles/pull/234), [#236](https://github.com/zazzcode/zazzles/pull/236) | [Standards](../standards/README.md) |
| Architecture of 2026-12-15 | How a status is decided, what is saved, and a shorter overview | [#245](https://github.com/zazzcode/zazzles/pull/245) | [Architecture](../architecture/README.md#which-page-explains-what) |
| Coverage pages of 2026-12-15 | Languages, frameworks and limits corrected against the code | [#241](https://github.com/zazzcode/zazzles/pull/241) | [Detection capabilities](../../docs/scan/detection-capabilities.md) |
| Generated lists | The user pages take weakness classes, families, flags, statuses and strategies from the code, and a test compares them | [#246](https://github.com/zazzcode/zazzles/pull/246) | [Contract](../specifications/scan/generated-document-lists.md) |
| Entry pages of 2026-12-16 | README, orientation, scope and this plan brought up to date | [#247](https://github.com/zazzcode/zazzles/pull/247) | [Orientation](../docs/zazzles-agent-orientation.md) |
| Tests for new analyzers | A test fails when a new analyzer leaves one of its places empty | [#243](https://github.com/zazzcode/zazzles/pull/243) | [Analyzer standard](../standards/analyzers.md#create-a-new-analyzer) |
| Small detection fixes of 2026-12-16 | Express route chains, WSGI path tables and every branch of a Python `elif` chain are read, and a password record is not cleared against its own evidence | [#251](https://github.com/zazzcode/zazzles/pull/251), [#252](https://github.com/zazzcode/zazzles/pull/252), [#253](https://github.com/zazzcode/zazzles/pull/253), [#255](https://github.com/zazzcode/zazzles/pull/255) | [Standalone fixes](../specifications/scan/detection-parity/standalone-fixes.md) |
| Python log calls | More log calls are found, and no log line is Protected beside a raw secret | [#258](https://github.com/zazzcode/zazzles/pull/258) | [Contract](../specifications/scan/python-log-calls.md) |
| Sensitive field names | Code Scan and the Agent use one list that the project can edit | [#260](https://github.com/zazzcode/zazzles/pull/260) | [Contract](../specifications/scan/project-sensitive-fields.md) |
| Routes of Node servers | Routes are found by the form of the call in every Node framework, and no Express route is dropped without a note | [#262](https://github.com/zazzcode/zazzles/pull/262), [#263](https://github.com/zazzcode/zazzles/pull/263) | [Contract](../specifications/scan/general-node-routes.md) |
| Run manifest of a large project | The size limit is 128 MiB | [#254](https://github.com/zazzcode/zazzles/pull/254) | [Contract](../specifications/scan/run-manifest-limit.md) |
| Specification index | The index and the status pages brought up to date | [#257](https://github.com/zazzcode/zazzles/pull/257) | [Index](../specifications/spec-index.md) |

Pull request 225 also carries the commits of 213 to 222, which were closed and not merged on their own.

### Code Scan before that

| Functionality | Pull requests | Reference |
|---|---|---|
| SQL injection, with SQL text that no driver contract records | [#52](https://github.com/zazzcode/zazzles/pull/52), [#56](https://github.com/zazzcode/zazzles/pull/56) | [SQL rules](../../docs/scan/analysis/database-injection.md#sql-rules) |
| NoSQL injection, with native MongoDB calls found by their package | [#54](https://github.com/zazzcode/zazzles/pull/54) | [NoSQL scope](../../docs/scan/analysis/database-injection.md#database-specific-nosql-scope), [results](../evaluation/detection-generalization-results/19.md) |
| Cross-site scripting | | [Rules](../../docs/scan/analysis/xss.md), [results](../evaluation/xss-hardening-results.md) |
| Command and argument injection | [#34](https://github.com/zazzcode/zazzles/pull/34) | [Rules](../../docs/scan/analysis/command-injection.md), [results](../evaluation/command-bypass-support-results.md) |
| Code and template injection, open redirect | [#19](https://github.com/zazzcode/zazzles/pull/19), [#23](https://github.com/zazzcode/zazzles/pull/23), [#31](https://github.com/zazzcode/zazzles/pull/31) | [Code rules](../../docs/scan/analysis/code-injection.md), [redirect rules](../../docs/scan/analysis/open-redirect.md) |
| Path traversal | | [Rules](../../docs/scan/analysis/path-traversal.md), [results](../evaluation/path-traversal-results.md) |
| File upload | [#31](https://github.com/zazzcode/zazzles/pull/31), [#48](https://github.com/zazzcode/zazzles/pull/48) | [Rules](../../docs/scan/analysis/file-upload.md) |
| Server-side request forgery, outbound observations | [#14](https://github.com/zazzcode/zazzles/pull/14), [#15](https://github.com/zazzcode/zazzles/pull/15), [#46](https://github.com/zazzcode/zazzles/pull/46) | [Rules](../../docs/scan/analysis/ssrf.md) |
| Unsafe deserialization | [#38](https://github.com/zazzcode/zazzles/pull/38) | [Rules](../../docs/scan/analysis/deserialization.md), [results](../evaluation/deserialization-results.md) |
| Prototype pollution in applications | [#35](https://github.com/zazzcode/zazzles/pull/35), [#36](https://github.com/zazzcode/zazzles/pull/36) | [Rules](../../docs/scan/analysis/prototype-pollution.md) |
| Input validation, sensitive-data logging | | [Validation rules](../../docs/scan/analysis/input-validation.md), [logging rules](../../docs/scan/analysis/sensitive-data-logging.md) |
| Information exposure, mass assignment, authorization, account security, configuration | [#42](https://github.com/zazzcode/zazzles/pull/42), [#43](https://github.com/zazzcode/zazzles/pull/43), [#45](https://github.com/zazzcode/zazzles/pull/45), [#46](https://github.com/zazzcode/zazzles/pull/46), [#47](https://github.com/zazzcode/zazzles/pull/47) for PHP; [#48](https://github.com/zazzcode/zazzles/pull/48), [#50](https://github.com/zazzcode/zazzles/pull/50) for Express | [Symfony lane](../specifications/scan/symfony-more-analyzers.md), [Symfony results](../evaluation/symfony-results.md), [Juice Shop results](../evaluation/juiceshop-hardening-results.md) |
| Python, PHP, Symfony and Next.js | [#17](https://github.com/zazzcode/zazzles/pull/17), [#23](https://github.com/zazzcode/zazzles/pull/23), [#39](https://github.com/zazzcode/zazzles/pull/39), [#18](https://github.com/zazzcode/zazzles/pull/18) to [#21](https://github.com/zazzcode/zazzles/pull/21) | [Python](../../docs/scan/python-support.md), [PHP](../../docs/scan/php-support.md), [Symfony](../../docs/scan/symfony-support.md), [Next.js](../../docs/scan/nextjs-support.md) |
| Shared engine, language packages, parallel judging | [#24](https://github.com/zazzcode/zazzles/pull/24) to [#27](https://github.com/zazzcode/zazzles/pull/27) | [Architecture](../architecture/README.md#packages) |
| Model-assisted resolution of gaps, smaller requests | [#14](https://github.com/zazzcode/zazzles/pull/14), [#29](https://github.com/zazzcode/zazzles/pull/29), [#30](https://github.com/zazzcode/zazzles/pull/30), [#33](https://github.com/zazzcode/zazzles/pull/33) | [Resolution results](../evaluation/model-resolution-results.md), [request size](../architecture/request-size-and-evidence-relevance.md) |
| Providers, families, packs, reports | | [Decision models](../../docs/scan/decision-models.md), [analysis packs](../architecture/analysis-packs.md) |

### Dependency Audit and Remediation Framework

| Functionality | Pull requests | Reference |
|---|---|---|
| Audit for npm, pnpm, Python and Composer, with advisory data from OSV, NVD, KEV and EPSS | [#59](https://github.com/zazzcode/zazzles/pull/59), [#60](https://github.com/zazzcode/zazzles/pull/60), [#62](https://github.com/zazzcode/zazzles/pull/62), [#63](https://github.com/zazzcode/zazzles/pull/63) | [Audit guide](../../docs/audit/README.md) |
| Update candidates, digest, queries, workspaces, comparison, runtime lifecycle | [#70](https://github.com/zazzcode/zazzles/pull/70) to [#148](https://github.com/zazzcode/zazzles/pull/148), [#159](https://github.com/zazzcode/zazzles/pull/159) | [Audit series](../specifications/audit/README.md) |
| Signed dependency workflow, installer, review units | [#66](https://github.com/zazzcode/zazzles/pull/66) to [#147](https://github.com/zazzcode/zazzles/pull/147) | [Framework contracts](../specifications/agent/README.md) |

<a id="future-capability-branches"></a>
<a id="ordered-specification-backlog"></a>

## Planned functionality

These are goals, not approved work. Where the detection plan covers one, that plan decides the order.

| Goal | What remains |
|---|---|
| Scope of MongoDB queries | Who may reach the chosen record: specifications [1](../specifications/scan/document-scope-1-filter-facts.md), [2](../specifications/scan/document-scope-2-authorization.md) and [3](../specifications/scan/document-scope-3-filter-peers.md), stopped; a new attempt needs a [new proposal](../specifications/scan/remediation-strategies/README.md#effect-on-earlier-work) |
| Evidence for repair agents | Other callers, route usage, repair inventory: the open slices of the [series](../specifications/scan/remediation-evidence/README.md). Operand positions are [parked](../specifications/scan/remediation-strategies/README.md#effect-on-earlier-work) |
| Drupal | Routes and render arrays ([phase 9](../specifications/scan/architecture-phase-9-drupal.md)) |
| Authorization and mass assignment | Symfony voters, custom authenticators, forms and the serializer; ownership in plain PHP |
| Upload adapters | `express-fileupload` and Starlette |
| Databases | Other NoSQL databases and MongoDB in Python and PHP, each with its own measured run |
| Python | Links from an API to the browser for XSS |
| Cookies, sessions, headers, weak randomness | Requirements that the source establishes, with safe controls |
| Secret scanning | Committed secrets, apart from public keys, placeholders and test data |
| Stronger evidence | Helpers, guards and dispatch that stay open today ([direction](analysis-certainty-improvements.md)) |
| Independent Findings Review | A second reviewer, apart from the status Review ([what does not exist](../architecture/decisions.md#what-does-not-exist)) |
| Baselines and severity gates | An identity of findings that survives edits, and a gate in CI |
| General quality inspection, public packs, team standards | [Proposal](analysis-pack-mvp.md) |
| More entries and languages | Queues, and languages such as Go, each with its own contract |
| Dependency Audit | SARIF output |
| Remediation skills | Test setup for projects without tests, and guidance for deprecated APIs |
| Findings of other tools | An adapter that keeps their identity and evidence |
| Unseen applications | Measurements on code that was not used for development |
| XXE | Deferred by the owner (2026-11-16) |

### Deferred analysis boundaries

Windows paths and shells, symbolic links and race conditions at run time, a full control-flow rewrite, flows from a database into a
path or command, and rare archive and template engines are deferred
([reasons](analyzer-hardening-and-wire-efficiency-proposal.md#tier-3--high-effort--low-or-narrow-impact-future-work--do-not-implement-now)).
What is not supported must be visible as a gap and never appear as safe.

<a id="structural-analysis-and-semantic-judgment"></a>

## Acceptance targets

The [sample catalog](vulnerable-sample-apps.md#applications) owns the pinned applications and their expected findings. Evaluation
records own what was measured; an old count is not a current result. Checks use vulnerable, protected and open cases that were reviewed
in source, and answer keys never reach the model. Samples stay unchanged, and reports are written outside their folders
([policy](../../docs/samples/reference-policy.md)). How evidence and judgment are divided is in
[how a status is decided](../architecture/decisions.md).

<a id="how-a-phase-becomes-agent-manageable-work"></a>

## Maintaining this plan

Update a row when a pull request is merged, when a check changes a supported limit, or when the owner changes the order. Link contracts
and results instead of copying their numbers. A merged slice does not complete the next one. Work starts from the owner's request under
[AGENTS.md](../../AGENTS.md#authorization-and-delivery); session logs belong in `.zazz/ephemeral/`.

## Historical references

Older documents link here.

<a id="active-delivery-shared-gemini-then-path-traversal"></a>
<a id="delivered-foundation-optional-gemini-adapter-and-path-traversal"></a>
- **Gemini and path traversal:** [Gemini results](../evaluation/gemini-decisions-results.md),
  [path hardening](../specifications/scan/path-traversal-hardening.md)

<a id="first-build"></a>
<a id="phase-0--foundation-audit-and-tooling-decision"></a>
<a id="route-string-validation-delivery-sequence"></a>
- **Parser and routes:** [route MVP](../specifications/scan/tree-sitter-route-identification-mvp.md),
  [route validation](../specifications/scan/route-string-validation.md),
  [verification](06-route-validation-assessment.md#route-verification)

<a id="phase-11--python-adapter"></a>
- **Python:** [contract](../specifications/scan/python-support.md), [results](../evaluation/python-support-results.md)
