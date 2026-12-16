# Architecture

**Implemented architecture.** Analyzers, packs, protocols and package tables were checked against `stage` on 2026-12-15. This document owns package responsibilities,
terminology and pipeline boundaries. Planned components are labeled explicitly. Product direction
lives in [project.md](../project.md), decisions in the [proposal](../project/03-jev-design-proposal.md),
and delivery order in the [implementation plan](../project/implementation-plan.md). The topic
documents in this directory (for example the [repository graph](repository-graph.md) and
[analysis packs](analysis-packs.md)) own their own designs.

## Overview

Zazzles is one Go module with three product modules. Dependency Audit and Code Scan
produce findings. The [Remediation Framework](../../docs/agent/README.md) guides the user's
coding agent through dependency changes and verifies signed workflow evidence for qualified
locked npm and pnpm projects. This document owns the **Code Scan** engine. The
[Dependency Audit design](sca-design.md) owns the `audit` command, and the
[product boundaries](#product-boundaries-and-shared-engine) section below covers how the modules
relate.

```mermaid
flowchart LR
    audit["Dependency Audit<br/>audit/"] --> auditFindings["Saved Audit evidence"]
    auditFindings --> framework["Remediation Framework<br/>agent/"]
    framework --> plan["User's coding agent:<br/>dependency changes and verification"]
    scan["Code Scan<br/>scan/"] --> scanFindings["Source findings"]
    scanFindings --> review["Manual source-finding handoff"]
```

**Code Scan in one pass.** The pipeline walks the target once and runs a language runner per
language present (JavaScript/TypeScript always, Python and PHP when files exist). Runners parse with
Tree-sitter into a layered source index and produce entries, candidate uses, evidence and explicit
gaps. Analysis packs select the knowledge and closed questions that apply to each candidate. The
decision model answers those questions, evidence validation checks each answer against the cited
source, and the report stage classifies results and writes JSON, HTML and SARIF. Offline runs skip
the model and keep assessments `not_run`. [§2 Pipeline](#2-pipeline) has the detailed diagram.

**Layered source index (engine direction, 2026-11-18).** Repository structure is held in per-file
binding and syntax indexes, a repository call index with explicit resolution kinds, and per-callable
parameter summaries, each built once per scan and immutable afterwards. There is no general graph
store; a typed graph over the entry catalog was
[tried and abandoned](repository-graph.md#graph-data-model-attempted-and-abandoned). The first index
steps cut offline scans from 64.16 s to 9.89 s (OWASP Juice Shop), 7.98 s to 3.49 s (VulnPy) and
1.01 s to 0.61 s (DVWA), with byte-identical findings, reports and model requests.
[§3 Source index](#source-index) · [spec](../specifications/scan/architecture-phase-1-source-index.md) ·
[measurements](../evaluation/architecture-baseline.md)

**Where to read next.** [Analyzer terminology](#analyzer-terminology) ·
[evidence validation](#evidence-validation) · [provider decision](#current-provider-decision) ·
[§2 Pipeline](#2-pipeline) · [§3 Source index](#source-index) ·
[§11 Package boundaries](#11-implemented-package-boundaries) ·
[detailed analysis designs](#detailed-analysis-designs)

## Analyzer terminology

An **Analyzer** is the capability that identifies and assesses a named security concern using
source evidence, applicable interpretation knowledge, semantic judgment and evidence validation.
The [analyzer table](analysis-packs.md#current-implementation-status) lists all of them with family, languages, pack and guide.
Name an analyzer after its weakness: **SQL Injection Analyzer**, **Mass Assignment Analyzer**. “Injection Analyzer” alone is
ambiguous. When to change, extend or create one is in the [analyzer standard](../standards/analyzers.md).

| Term | Architectural meaning |
| --- | --- |
| Analyzer | A named assessment capability spanning extraction, interpretation, judgment and reporting |
| Analysis pack | Versioned knowledge supporting an analyzer: applicable API contracts, guidance, questions and evidence requirements |
| Analysis component | A reusable item selected from the embedded catalog to compose an analysis pack's applicable knowledge |
| Shared analysis engine | The common parsing, binding/flow tracing, evidence, judgment and reporting infrastructure used by analyzers |
| Analysis family | The internal registration/grouping for related candidate kinds, contracts and protocols |

An analyzer is a capability, not necessarily a standalone Go package, engine or one-to-one pack.
Language/framework adapters supply facts to analyzers; they are not vulnerability-class analyzers.
The **XSS Analyzer** includes reflected, stored and client-side/DOM/framework capabilities. **Stored
XSS Analyzer** may name that subcapability in focused discussion; use **XSS Analyzer — Stored XSS**
in inventories so it is not counted as a separate engine. API-to-browser linkage is shared XSS
coverage, not another analyzer. Outbound observations feed the **SSRF Analyzer**, which assesses supported
outbound clients ([SSRF rules](../../docs/scan/analysis/ssrf.md)); observation pack selection alone
does not make an SSRF claim.

These documentation names do not rename packages, catalog IDs, candidate kinds, protocols, CLI
flags or finding-type labels. A report's **SQL Injection** type describes the concern being assessed;
**SQL Injection Analyzer** names the capability. Historical specifications and evaluation records
retain their original wording and contracts. The [capability checklist](../project/implementation-plan.md#supported-capability-checklist)
owns what has been delivered.

## Evidence validation

**Evidence validation** names the deterministic checks that source facts and model answers meet
claim-specific requirements: verified bindings, value/invocation identity, relevant path/guard
coverage, unresolved blockers and answer consistency. Missing or contradictory evidence keeps the
affected claim unresolved even when the model is confident. These checks apply across supported
target languages; Go is the scanner's implementation language.

This is an activity within each [analyzer](#analyzer-terminology), implemented by the shared engine.
Findings classification uses the validated facts and answers to assign the supported outcome.
Reserve **policy** for security rules, organizational requirements and scan configuration; internal
symbols such as `applyPolicy` retain their existing names.

## Current provider decision

Zazzles uses a provider-neutral **semantic judge** to analyze source-backed security claims.
The Go client supports explicit `openai`, `gemini` and `jev` transports. Development and live calibration
use OpenAI Decisions with `gpt-6-luna`; transport support does not establish equivalent provider
accuracy. Gemini uses only `gemini-decision-1` on v1beta Decisions; one
`JUDGE_DECISION_MODEL` applies to every analyzer. Jev has stub coverage but no live evaluation
in this delivery. Credentials do not select a provider or authorize a paid request. No provider/model
fallback occurs. See [decision-model setup](../../docs/scan/decision-models.md).

Decision-model judgment is core to a completed security assessment. Offline inventory, evidence
inspection, deterministic construction findings and saved-report export remain available.
A run without `--judge` leaves model assessments `not_run`; it does not complete a model-assessed
scan. A transport failure or stop remains visible.

**Independent Findings Review is planned.** It is a separate evidence review by an LLM reviewer,
not another name for the implemented semantic judge or the report's Review category.
There is no implemented reviewer stage or reviewer-completion field in current reports.

## Design rationale and strengths

The [technical approach](../../docs/technical-approach.md) explains the combination of bounded static
evidence, semantic judgment, separate claims, explicit blockers and preservation/repair guidance.
It compares documented SAST capabilities, distinguishes product differentiation from established
prior art and links measured case evidence and known misses. Better recall, precision, cost and
novel-repository generalization remain hypotheses until matched independent evaluation.
The [detection generalization direction](../project/implementation-plan.md#detection-generalization-direction)
records operations by effect and data origin rather than by a list of drivers or frameworks, and leaves the
judgment to the decision model under the same evidence gates.

## Detailed analysis designs

- [Repository graph](repository-graph.md): target-repository graph direction and bounded implemented subsets.
- [Evidence and claims](evidence-and-claims.md): source slices, requirements and completeness.
- [Trace judgment](trace-judgment.md): implemented evidence bundles, gates and exact-request replay.
- [SQL/NoSQL judgment](query-judgment.md): query evidence, PHP SQL operand facts, and the generalized recorders that
  need no per-driver contract: [native MongoDB operations by package origin](query-judgment.md#database-package-operations-native-mongodb-driver)
  and [SQL statement text records](query-judgment.md#sql-statement-text-records).
- [Reporting and SARIF](reporting-and-sarif.md): report records and implemented bounded SARIF export.
- [Standalone HTML](html-reporting.md): human-facing report and disclosure rows.
- [Dependency Audit design](sca-design.md): the `audit` command for npm, pnpm, Python and Composer.
- [Remediation Skills design](remediation-skills.md) covers npm and pnpm planning, units and checkpoints.
- [Analyzers and analysis packs](analysis-packs.md): the table of all analyzers, component ownership, selection, bounds,
  provenance and compatibility; [original proposal](../project/analysis-pack-mvp.md).
- [Application-security analyzers](application-security-analyzers.md): the operation-centered families (information exposure, mass
  assignment, authorization, account security, configuration), the security-field census and key origin.
- [Configuration analysis](configuration-analysis.md): allow-listed files, scopes and checks.
- [Entry access and authorization](entry-access-and-authorization.md): who can reach an entry.
- [Sensitive-data logging](sensitive-data-logging.md) and [finding types](finding-types.md).

## Product boundaries and shared engine

The [project goals](../project.md#purpose) and
[module boundaries](../project/implementation-plan.md#product-goals-and-capability-boundaries)
organize Zazzles into **Dependency Audit** (`audit/`), the **Remediation Framework** (`agent/`)
and **Code Scan** (`scan/`). Their user guides live under `docs/audit/`, `docs/agent/` and
`docs/scan/`.

Audit is a separate pure-Go program (`audit/cmd/audit`, built with `CGO_ENABLED=0`). It runs
the target's package-manager audit for npm, pnpm, Python or Composer dependencies and writes
versioned findings and an HTML report. It imports nothing from `scan/`.
[SCA design](sca-design.md) · [Audit specifications](../specifications/audit/README.md)

The Remediation Framework supplies the coding agent's skill and target-local tools. Its
controller qualifies saved Audit evidence and verifies signed workflow actions. Code Scan
analyzes source for vulnerabilities, evidence gaps and established poor practices. Reviewed
source findings use a separate handoff.
[Remediation evidence and coverage](../../docs/agent/how-it-works.md)

Scan and future Inspect can share static models, source evidence, semantic judgment and completeness
policy while retaining claim-specific requirements. Audit retains independent dependency/advisory
provenance. The Remediation Framework qualifies Audit bundles against the pinned revision
and their captured inputs. Each product capability has its own input and verification contract. Future quality presentation and domain-specific policy
require their own contracts. Review remains
an unresolved-evidence outcome, not the quality capability.

## 1. Architecture premise

Tree-sitter extracts syntax. Go adapters resolve supported bindings and establish bounded value/control
relationships. The semantic judge evaluates named claims using that evidence and the embedded
Analysis Guidelines. Evidence validation checks prevent model answers from overriding missing source facts or blockers.
The reporter preserves evidence and answers while producing Findings, Review and Protected records.

The scanner and its language adapters are implemented in Go. Tree-sitter grammars and bindings
require cgo and a C compiler. Python is a target language, not a separate scanner runtime.
Repository maintenance and evaluation utilities also include Python scripts; they are outside the
scanner binary. Analyzed applications are read as source, never executed by the analysis pipeline.

| Term | Meaning |
|---|---|
| Evidence validation | Deterministic checks of source facts and model answers for completeness, applicability and consistency |
| Analysis Guidelines | Versioned language documents with secure coding guidance and evidence interpretation instructions |
| Application requirement | A concrete field or behavior constraint supplied by source or an explicit scan check |
| API model | A versioned library contract, applicable only with verified binding/provenance |
| Entry | A logical analysis starting point; represented by common typed entries, registrations, dispatch and invocation records |
| Candidate use | A value-consuming security operation requiring claim-specific analysis |
| Claim | A particular question about injection, validation, rendering or logging |
| Evidence | Source text, span and snapshot hash supporting an observed fact |
| Dependency / trace | Supported static value relationships under declared conditions, not runtime execution |
| Gap | A fact the bounded analysis could not establish |
| Blocker | A gap relevant to the named claim that prevents a definitive conclusion |
| Assessment | Raw model answers, completion metadata and policy interpretation |
| Finding record | A presentation record; it can describe a defect, unresolved analysis or protection |
| Review | The current report category for unresolved evidence; no independent reviewer is implied |
| Findings Review | A planned independent review stage for identified issues and selected controls |

**Poor practice** remains a finding classification for established construction or enforcement defects.
It is distinct from the former document/type name `Practice`; the classification is not renamed.
No trace or model judgment proves runtime execution or exploitability.

## 2. Pipeline

```mermaid
flowchart TD
    Repo["Target source files"] --> Walk["walk and lang: selected manifest"]
    Walk --> Pipeline["pipeline: one walk, runner selection, concurrent runners, fixed-order merge"]
    Pipeline --> Parse["langjs, langpy, langphp: language runners with framework adapters, on the parse core"]
    Parse -->|"Per-language reports; parse.Assemble merges and finalizes"| Evidence["analysis: entries, candidate uses, evidence and gaps"]
    Guidelines["guidelines: embedded Analysis Guidelines"] --> Catalog["analysispacks: analyzer knowledge selection and bounded material"]
    Parse -->|"Verified applicability facts"| Catalog
    Catalog -->|"Selection provenance"| Evidence
    Catalog -->|"Selected interpretation and questions"| Judge
    Guidelines -->|"Material for a record outside every family"| Judge
    Evidence --> Judge["judge: bounded model requests and typed answers"]
    Judge --> Validation["judge: claim-specific evidence validation"]
    Validation --> Report["report: classification, guidance, JSON / HTML / SARIF"]
    Evidence -->|"Offline inspection and deterministic construction findings"| Report
```

Each analyzer uses these stages through the shared engine; the diagram shows processing responsibilities,
not a sequence of separate analyzers. `scan/cmd/scan` (and the root compatibility wrapper `cmd/scan`)
delegate to `scan/cli.Run`, which wires these stages and calls `scan/internal/pipeline` for
analysis. The pipeline walks the target once and passes that inventory to each language runner. A full
scan always runs the JS/TS runner, which owns the base report, and runs Python or PHP only when the
inventory has files of that language. A language with no files opens no grammar. Runners run
concurrently and share no mutable state. `parse.Assemble` merges their reports in the fixed JS/TS,
Python, PHP order and finalizes once, so completion order never affects IDs, JSON order or request
bytes. When several runners fail, the earliest runner's error in that order is returned. A `.py` or
`.php` entry runs only that language, and any other entry runs only JS/TS. Assessment requests
run concurrently up to `--judge-concurrency` (default 4), with optional caps assigned in priority
order before any request starts, so the same candidates are judged whatever the response timing.
Transient provider failures are retried up to three times; other failed or capped requests remain
failed or unassessed, and no provider fallback is automatic
([judged-scan reliability](../../docs/scan/decision-models.md#judged-scan-reliability)). Source evidence and candidate ordering are deterministic for identical
inputs; live model predictions have no assumed byte-stability guarantee.

There is no general repository IR builder, independent reviewer, persistent cache or severity CI gate
in this pipeline. Language runners and judge requests run concurrently; richer graph indexes are
future architecture choices.

### Shared analysis knowledge

The entry/dispatch model describes how application code is exposed and invoked. The component
catalog describes which scanner knowledge applies to each potential issue. These responsibilities
remain separate: a component declaration cannot establish a source binding or value transfer.

`scan/internal/analysispacks` composes language guidance, compiled capability references, verified API
contracts, claim questions and evidence obligations. The language adapter records a deterministic selection;
judge validates that selection and supplies the applicable material alongside source evidence.
Every judged family uses it. The outbound family uses it for observations without questions.
The [component design](analysis-packs.md#boundary-and-ownership) owns exact boundaries,
limits, provenance and verification. Packs are embedded, not externally loaded plugins.

### Acquisition and value facts

Entry/dispatch identity, acquisition, value evolution, sink semantics and judgment MUST remain
separate. Optional versioned `InputFacts` records acquisition kind/framework and source origin,
initial runtime type, type at the sink, transformations, lifecycle stages and source-backed controls.
A future queue adapter can emit the same records as HTTP or RPC; it MUST NOT require a new NoSQL,
SQL or command analyzer. TypeScript, GraphQL or protobuf declarations alone are not runtime proof.

```mermaid
flowchart LR
    A[Acquisition adapters: HTTP / RPC / future queues] --> V[Source-backed origin, types and transfers]
    V --> J[Judge supplied application controls]
    S[Reusable sink contracts] --> J
    J --> P[Evidence and consistency policy]
    P --> R[Finding / Protected / Review]
    D[Opt-in model discovery] --> Q[Source-referenced proposals]
    Q --> C[Independent source and dispatch checks]
    C -->|Existing verified binding| A
    C -->|Unresolved| U[Provisional coverage outside trusted flow]
```

The Node adapters lower bounded Express, Fastify and Hapi registration/configuration patterns into
shared invocations and flow. Mongoose's fresh default-ObjectId `findById` contract is independent of
HTTP and consumes separate operand/type evidence. Model interpretation assesses supplied validators
and hook code; mandatory gates reject absent implementations and inconsistent conclusions. Python
keeps its existing behavior; migration to the shared input-fact model remains deferred.

Model-assisted discovery is a separate opt-in acquisition phase with its own protocol/cap/traces.
The model selects snapshot-bound alternatives; source and dispatch validation belongs to the engine.
Only independently established bindings are trusted. Unverified proposals remain provisional coverage,
never synthetic entry/flow edges or vulnerability findings. See [Node input guidance](../../docs/scan/analysis/node-inputs.md)
and the [implementation contract](../specifications/scan/node-http-input-refactor.md).

## 3. Parsing and language adapters

Each language has its own adapter package; `scan/internal/parse` is the **language core** they share
(its name reflects its origin, not syntax parsing alone). The core holds only what at least two
adapters, `Assemble` or `pipeline` use: the walked `Inventory` and runner selection, `Assemble`,
entry registration and finalization, the shared claim, completeness and guard engines, spans, model
source and bounded text sources. Its **language core API** is indexed with one-line contracts in
`scan/internal/parse/core_api.go`. The core imports no adapter and references no adapter's flow model.
Shared records do not depend on Tree-sitter nodes or HTTP clients.

- `scan/internal/langjs` (JS/TS) owns Tree-sitter module sets, Express/CommonJS/ESM routes, Next.js,
  helpers, browser entries, GraphQL and unary gRPC, database/logging/outbound operations, templates
  and selected stored/cross-tier XSS relationships. Its runner builds the base report that
  `Assemble` requires for a full scan.
- `scan/internal/langpy` (Python) owns local modules, Flask/Blueprint, RESTX and FastAPI routes,
  value/control flow, DB-API, validation, logging, HTTP and template semantics. Supported inline
  template scripts reuse browser analysis through one bridge, `langjs.AnalyzeInlineScripts`; template
  text comes from the core `TextSources`. See [Python coverage](../../docs/scan/python-support.md).
- `scan/internal/langphp` (PHP) owns server-mapped PHP entries and bounded value, control and include flow.
- `scan/internal/deployconf` reads allow-listed deployment files (Apache, nginx, Dockerfile, cron, php.ini and the two environment keys). It is not a language adapter.
- Import direction: `langjs`, `langpy` and `langphp` import `parse`; `langpy` also imports `langjs`
  for the inline-script bridge only; no adapter imports `pipeline`.
- `pipeline.Analyze` discovers supported registration files across languages when `--entry` is
  omitted; `pipeline.AnalyzeWithChecks` additionally accepts explicitly declared security
  requirements. Each language runner receives the pipeline's single inventory and owns its parsers
  and module sets.
- File-extension recognition in `scan/internal/lang` does not imply an implemented language analyzer.

An API name alone is not proof of binding, source control or protection. Unknown calls, dynamic
registration, helper limits and unsupported control/heap behavior retain explicit uncertainty.
Adapter-specific limits and current case evidence belong in their contracts and coverage guides.

### Source index

Repeated whole-module syntax walks are replaced by per-file indexes that are built once and
immutable afterwards ([source index spec](../specifications/scan/architecture-phase-1-source-index.md)).

- **Implemented (JS/TS):** `binding_index.go` is a module's binding write index. It records
  identifier assignment targets, written member paths, aliasing declarations and escaping uses.
  `bindingReassigned` and `contractBindingStable` read it, with the same name-based, module-wide
  answers the walks gave. `binding_parity_test.go` keeps the old walks as oracles.
- **Implemented (Python):** each module keeps its candidate `register_blueprint`/`include_router`
  mount calls (`mountCalls`), replacing a whole-repository walk per route. `python_index_parity_test.go`
  checks it against the old walk.
- **Implemented (reports):** bundle files are written through a buffered writer.
- **Measured:** `call_resolution_measure_test.go` classifies every call site, and every call gap,
  by resolution class on a target. See the
  [results](../evaluation/architecture-baseline.md#phase-1-step-1c-call-site-resolution-2026-11-18).
- **Implemented (call index, JS/TS and Python):** `call_index.go` resolves each call site once
  per module to `direct`, `imported`, `method_on_known_class`, `builtin_method`, `package_member` or
  `unresolved(reason)`. Receiver types come only from binding-stable declarations. `call_effects.go`
  is a closed table of flow effects (`independent_result`, `container_write`); it never records protection.
- **Implemented (summaries, JS/TS):** `callable_summary.go` and `callable_summary_scan.go` build one
  parameter-indexed summary per callable, bottom-up over the call index with a bounded SCC fixpoint:
  the parameters the body reads, the parameters that may reach its result, and every blocking reason
  with a span (an unmodeled call, a mutable module binding, a closure, `this`/`arguments`, a heap
  write, dynamic code). A summary with no reason is closed. Flow applies a closed summary only where
  inline expansion refuses a call (depth, budget or recursion), or leaves an in-repository result
  unresolved, and every argument the body reads is inert. Inline expansion is unchanged wherever it
  expands. `summary_shadow_test.go` checks every inline expansion against the summary.
- **Implemented (summaries, Python/PHP):** `closed_summary.go` and each language's
  `*_callable_summary.go` cache parameter-indexed closed summaries at expansion refusals with inert
  positional arguments. The initial subset accepts simple expressions and direct/imported helper
  chains; ambient reads, decorators, mutation, unsupported syntax/binding and cycles remain blocked.
  Return parameters conservatively include every read parameter. Successful inline expansion stays
  unchanged. Shadow tests compare these summaries with real inline expansions.
- **Implemented (complete witnesses):** each language's `*summary_witness*.go` caches a bounded
  parameter-indexed recipe for returns, modeled transforms and sinks, with original source spans
  and resolved helper DAGs. At supported expansion refusals, concrete caller values instantiate the
  existing native flow/model operations, producing the same parameter, assignment, control,
  helper-return and sink evidence as inline execution. Candidate IDs and model facts are rebuilt
  per caller. Unsupported state/control/binding, async calls without an invocation proof, cycles and
  size limits retain explicit refusal behavior. Previously resolved inline/inert paths stay unchanged.
- **Implemented (finite Python dispatch):** a generated registry context can prove exact selector
  arguments and the corresponding source module/callable without importing code. Typed, immutable
  finite-value proofs are invocation-specific and separate from taint/protection; ordinary branches
  are not folded from those proofs. Shadowed, mutated, escaped, deleted, nonfinite or mismatched
  import bindings remain unresolved. This closes the measured 64 vulnpy helper-limit gaps.
- **Implemented (PHP resolution inputs):** `scan/internal/langphp` `call_index.go` and `project_resolution.go`
  provide exact Composer PSR-4 FQCN/method lookup and bounded Symfony/Drupal service maps, with
  `psr4`, `container_service` and explicit unresolved reasons. Symfony block-map autowiring resources
  and explicit class/alias maps, and Drupal `*.services.yml` classes carry config/definition spans.
  Unsupported YAML stays unresolved. For detected Symfony projects, the same walk provides allow-listed configuration and Twig templates. The Symfony adapter reports route registration, invokes controller actions, and reuses PHP flow, storage, and operation evidence. [Symfony analysis](../../docs/scan/symfony-support.md)
- **Implemented (PHP effects):** the closed `analysispacks.PHPBuiltinContentEffect` table retains
  content dependencies with unknown protection for six builtins. Mutating `array_shift` invalidates
  stale container shape. The table never establishes validation or context-appropriate encoding.
- **Implemented (lexical query cache):** immutable per-module `(node, name)` shadow queries reuse
  the original resolver's answers, avoiding repeated parent walks without expanding its semantics.
- **Planned:** broader branch/loop/recursive witness recipes and store summaries over module state;
  a flat syntax index for flow evaluation; and
  binding indexes for PHP when a PHP query needs one. Library mode and Drupal build on the
  call index and summaries.

Offline effect so far, with byte-identical reports: juice-shop 64.16 s → 9.89 s, vulnpy 7.98 s →
3.49 s, DVWA 1.01 s → 0.61 s ([measurements](../evaluation/architecture-baseline.md)).
Final phase 1 medians are 9.21 s, 3.42 s and 0.60 s respectively. Later accuracy steps have only
the listed gap/evidence deltas; no sample candidate is removed. Changed witnesses require fresh
judgment and cannot reuse an answer to the old request.

### Shared, language and framework layers

Analysis has three layers. A rule belongs to the most widely shared layer that can state it correctly:

| Layer | Owns | Shared by |
|---|---|---|
| Framework entry adapters | Entries, registration and dispatch, request inputs, framework rendering and redirect APIs: Express/Fastify/Hapi, Next.js (file-system routes, Server Actions, pages, Web Request API), Flask, Django, FastAPI and the other Python adapters | One framework |
| Language flow and library contracts | Value/control flow, guards, transfers, stores, constant folding and library operation models (Sequelize, Prisma, Mongoose, `fs`, `child_process`, `fetch`/axios; sqlite3, `subprocess`, `requests`) | Every framework in that language: JS/TS (`langjs`), Python (`langpy`) or PHP (`langphp`) |
| Claim assembly, verdict policy and reporting | Completeness roles, blockers such as `storage_origin_unresolved`, deterministic gates, judge questions and JSON/HTML/SARIF output | All languages |

Next.js is an entry adapter over the JS/TS layer, not a separate analyzer. A JS/TS flow or library
rule therefore applies to Express and Next.js alike, unless it depends on a framework construct (for
example a Next.js catch-all `[...path]` parameter). Python and PHP share the core in `parse` and the claim, policy and reporting
layer; a JS/TS flow rule has no effect in them until their adapters get an equivalent with its own paired fixtures.
The user-facing summary is [detection capabilities](../../docs/scan/detection-capabilities.md).

### Multiple entry and dispatch mechanisms

**Architecture decision:** analysis roots MUST be independent of HTTP routes. Entry kinds and dispatch
mechanisms are separate dimensions; language is another. An entry does not, by itself, establish an
untrusted source. Input origins and trust assumptions remain explicit evidence.

The shared design separates these concepts:

| Concept | Responsibility |
|---|---|
| Entry point | A logical analysis root with identity, kind, location and input/context roles |
| Registration | Source/configuration evidence exposing or wiring an entry, including generated registrations |
| Dispatch binding | A supported relationship from an entry/registration to possible callables, with conditions, order, provenance and unresolved alternatives |
| Callable | The function/method implementation, independent of the number or kind of registrations invoking it |
| Invocation context | Actual parameter/receiver/closure bindings and applicable controls for a particular dispatch path |
| Transport | Optional delivery context, such as an HTTP endpoint carrying GraphQL operations |

Implemented consumers include JS/TS HTTP, Python HTTP, browser script/component and explicit
DOM/window events, finite dynamic HTTP registration, bounded Apollo GraphQL resolvers and Node.js
unary gRPC handlers. Entry kinds remain independent of language and transport. Shared callable bodies
never supply a sibling invocation's controls. Message queues, CLI commands and scheduled jobs remain
outside this milestone.

`AnalysisReport` owns canonical entry/registration/dispatch/callable/context collections; candidates
and findings refer to `entry_id` and `invocation_context_id`. Method/path/mount data belongs only to
HTTP metadata. `RouteInventory` remains a separate schema1 HTTP view. Kind-specific selectors and
presenters use the same identities; saved schemas1/2 convert privately at the input boundary without
inventing missing invocation facts or changing historical answers.

Browser event input, GraphQL args/parent/context/info and gRPC request/metadata/callback roles remain
separate. Literal SDL/proto declarations establish supported registration/input bindings, not business
policy or sink protection. Unknown runtime composition, dispatch, applicable guards and reached limits
remain explicit gaps, including entries with no candidate. Transport relationships are metadata and
do not multiply resolver uses. No entry-wide safety label or runtime execution claim is produced.

The [implemented subsets and limits](../../docs/scan/running-scans.md#common-entry-selection-and-tagged-checks)
and [design](common-entry-dispatch.md) own the bounded contracts. The
[acceptance results](../evaluation/common-entry-dispatch-results.md#cross-entry-acceptance-2026-11-05)
record actual adapter-to-claim/report checks and unchanged HTTP/browser evidence. Automated acceptance and bounded localhost rendered interaction/narrow-layout review pass. The
[SQL/NoSQL closeout](../evaluation/common-entry-dispatch-results.md#sqlnosql-only-accuracy-refresh-and-rendered-review)
records the later accuracy refresh and remaining calibration limits; the common-entry milestone
merged through PR #8 on 2026-11-05. Broader GraphQL/gRPC application evaluation and a
full repository IR remain separate work.

## 4. Normalized representation and graph views

`scan/internal/analysis` is the shared record model. It contains `RouteInventory`, `AnalysisReport`,
`CandidateUse`, `Evidence`, `Dependency`, `Completeness`, `Assessment` and presentation records.

Three structures MUST remain distinct:

- **Route inventory:** `RouteInventory` lists syntactic route registrations and handler/call steps.
  Its schema-1 JSON is not a whole-program control/dataflow graph.
- **Evidence trace graph:** `scan/internal/judge` projects supplied dependencies/control edges into a
  request-local graph with evidence references, operand roles and a coverage ledger. It discovers
  no additional calls from surrounding text.
- **Repository graph:** the broader [repository graph design](repository-graph.md)
  describes planned canonical modules, operations, control flow and adjacency indexes. The complete
  generalized IR and indexes are not implemented by the current record package.

Route IDs include source offsets. They identify the analyzed snapshot and are not edit-stable issue
fingerprints. Candidate identities remain independent of model answers and report classifications.

### Graph storage decision

**Decided (2026-11-17):** no general graph store. Repository structure is held in the layered
[source index](../specifications/scan/architecture-phase-1-source-index.md): per-file syntax and binding
indexes, a repository call index with explicit resolution kinds, and per-callable summaries. A typed
in-memory graph over the entry catalog was implemented and abandoned. It indexed data that was never
on the hot path and could not change recall; see
[graph data model: attempted and abandoned](repository-graph.md#graph-data-model-attempted-and-abandoned).
Relation kinds, provenance and cycle handling still apply: call cycles are handled as bounded
fixpoints over strongly connected components, with explicit limit gaps. Traversal state remains
separate from shared records, and Gonum is not a storage dependency. See the earlier
[decision rationale](../project/03-jev-design-proposal.md#graph-representation-decision).

## 5. Go analysis engine

### Local flow first

Language adapters follow their supported assignments, projections, alternatives, guards and operation
operands. Unsupported loops, aliases, exception paths and dispatch remain gaps according to the adapter.
Source availability does not establish complete control flow or runtime feasibility.

### Bounded interprocedural flow second

Resolved helper arguments/parameters and returns carry dependency witnesses and source provenance.
Unknown bindings, recursion and reached expansion bounds cannot establish protection. Closed/inert
summaries retain their fast path; bounded JS/TS, Python and PHP witness recipes additionally carry
dependent values through supported callees and native sink models at expansion refusals
([source index](#source-index)). Whole-program heap/control analysis remains planned.

### Guards and mitigations

A guard applies only to the actual value, constraint, ordering and use it protects. Checking a sibling
field, ignoring a result or checking after the sink does not discharge the claim. API contracts require
verified import/constructor evidence. A sanitizer name alone does not terminate tracking.

### Protection is specific to a value use

Validation, query binding, HTML encoding, sanitization and sensitive-content classification are separate
questions. A bound SQL value can be protected against syntax injection while failing an established
email-format requirement. An escaped branch cannot lend protection to an unresolved sibling.
Protection requires every relevant modeled path; one supported unsafe path can establish a defect
under its stated conditions. Missing requirements remain uncertain rather than invented.

## 6. Detection and candidate selection

Deterministic Go logic recognizes supported operations and construction defects. The semantic judge
answers claim-specific questions about the supplied evidence. `scan/internal/guidelines` holds Markdown
Analysis Guidelines, not an executable pattern/rule engine. Current poor-practice findings and model
verdicts are reconciled by evidence validation and reporting code, not by a separate rules-engine package.

Guidelines combine secure coding recommendations with instructions about evidence and uncertainty.
They are embedded with `go:embed` and selected by language. Report metadata retains their ID/version;
a record outside every family includes the full applicable document. Families select validated sections
through the component catalog and record their digests. The Go document is preparatory guidance and does
not imply implemented Go source analysis. Scan [analysis guides](../../docs/scan/analysis/README.md) describe
product behavior; `.zazz/standards/` governs development. Neither is loaded dynamically by the binary.

## 7. Evidence bundle contract

Request size, evidence relevance, the request size budget and planned compaction are designed in
[request size and evidence relevance](request-size-and-evidence-relevance.md).

The [trace judgment design](trace-judgment.md) owns the evidence bundle (evidence version 8): deduplicated
source evidence, dependency witnesses, trace/control edges, roles, required evidence, API contracts,
exact field constraints and remaining blockers. Supplied evidence means present, not complete or
protective. Source/comments are untrusted data, never model instructions.

Model envelopes use `analysis_guidelines`. The generic question protocol is `candidate-use-v11`; the protocol of
each family is in the [analyzer table](analysis-packs.md#current-implementation-status). Outbound observations select
`pack.outbound` with catalog compatibility `outbound-observation-v1`, but have no model questionnaire
or assessment protocol. They return `not_run` without model calls and keep a requested scan incomplete;
Preview rejects them without producing a request body. JSON-only XSS observations also remain
unassessed. Renamed guideline documents carry new versions because their request text changed. Request identity includes the full
envelope and guideline body; old responses cannot be replayed on renamed/changed requests.

<a id="8-jev-assessment-and-findings-review"></a>

## 8. Decision Assessment and Findings Review

### Decision experiment and adapter

**Implemented:** the judge supplies named choice questions for validation, construction/protection,
injection, XSS and logging as applicable. It validates responses, completion state and answer details,
then applies claim-specific completeness and consistency gates. Model confidence cannot fill blockers.
Raw answers are retained separately from the final finding status.

### Provider-neutral judge boundary

`scan/internal/judge.Client` supports explicit OpenAI, Gemini and Jev transport selection using `net/http` and
`encoding/json`; no speculative provider interface is required. Provider keys stay out of evidence
and saved traces. Requests are bounded to 64 KiB and responses to 1 MiB, with deadlines. A transient failure is retried up to three
times; there is no provider or model fallback. Local HTTP stubs test the transports; live calibration is separate evidence.

### LLM Findings Reviewer contract

**Planned:** independent evidence review returns supported, disputed or needs-more-evidence outcomes.
The proposed first pass excludes the judge's conclusion to reduce anchoring, followed by bounded
comparison/reconciliation. Review of identified issues, uncertain cases and protected controls needs
its own schema, budget, model choice and evaluation contract. Current reports MUST NOT imply that
this stage ran. Its absence does not mean a Review-category record has received independent review.

## 9. Findings, comparison, and CI

`report.Enrich` derives presentation records from candidate uses and assessments. JSON retains raw
evidence/answers; HTML supports human review; SARIF supplies standard security-tool interchange.
Only final `protected_for_claim` records may use green protection styling. Review records name missing
evidence and findings name the supported defect; guidance is not a verified applied fix.

Finding records currently group multiple concerns within a use. Fully independent claim-level
counting, edit-stable fingerprints, baseline comparison and severity CI gates remain planned.
Exit 0 means execution completed, not that the target is secure. Exit 1 signals execution or requested
assessment failure; exit 2 signals invalid usage.

## 10. Persistence and determinism

**Implemented:** saved JSON reports and explicit decision traces. Preview/replay compares compact JSON
bytes, model/provider request content and question version. Changed evidence, guidelines, roles or
instructions cannot inherit an old answer. Reading a historical report is distinct from replaying a
decision onto newly generated evidence. Historical sample artifacts retain original versions/answers.

**Planned:** automatic persistent source/summary/decision caches, independent reviewer caches and
incremental invalidation. There is no automatic runtime cache implied by saved evaluation replays.

<a id="11-proposed-package-boundaries"></a>

## 11. Implemented package boundaries

### Dependency Audit

| Package | Responsibility |
|---|---|
| `audit/cmd/audit` | Process entry point, terminal detection and interrupt handling |
| `audit/cli` | Command flags, evidence bundle orchestration and exit codes |
| `audit/internal/model` | Findings schema, scope reconciliation, counts and shared labels |
| `audit/internal/run` | Project inventory, preflight and bounded package-manager processes |
| `audit/internal/parse/*` | Reports and lockfiles of npm, pnpm, Composer, pip-audit, OSV-Scanner and Python inputs |
| `audit/internal/enrich`, `cachedir` | Public advisory lookups and their shared cache |
| `audit/internal/facts`, `usage`, `lifecycle`, `platform`, `freshness` | Installed copies, references in the code, runtime support, platform and registry evidence |
| `audit/internal/evidence`, `compare`, `digest`, `schema` | The evidence companion, comparison of two audits, the per-dependency digest and schema validation |
| `audit/internal/report` | Findings I/O, HTML rendering and Markdown summary |

### Remediation Framework

| Package | Responsibility |
|---|---|
| `agent/cmd/remediate`, `agent/cli` | The target-local `remediate` command |
| `agent/install`, `agent/assets` | The installer and the skill, standards and guidance it delivers |
| `agent/internal/intake`, `comparison` | Saved Dependency Audit evidence and its comparisons |
| `agent/internal/codescan` | Saved Code Scan reports: validation, work items, packets, comparison. It shares no Go type with `scan/` |
| `agent/internal/control`, `input` | The signed remediation state machine and JSON input checks |

### Code Scan

Root retains one Go module (`go.mod` / `go.sum`). Scan packages live under `scan/`; Go's
`internal` import rule establishes the Scan package boundary under `scan/internal/`.

| Package | Current responsibility |
|---|---|
| `scan/cmd/scan` | Canonical `scan` executable wrapper calling `scan/cli.Run` |
| `cmd/scan` | Root compatibility `scan` executable wrapper calling `scan/cli.Run` |
| `scan/cli` | CLI arguments, pipeline wiring, request pacing, export modes, and architecture baseline tests |
| `scan/internal/walk` | Target file selection and manifest |
| `scan/internal/lang` | File-extension language registry |
| `scan/internal/pipeline` | Repository analysis orchestration: one walk, runner selection and concurrency, fixed-order assembly, check and pack attachment; route inventory (`Routes`, with its own walk and sort) |
| `scan/internal/parse` | Language core: `Inventory` (with `Runners` selection and `NormalizeEntry`), `Assemble`, entry finalization, the shared claim/completeness/guard engines, spans, model source and `TextSources`; the language core API is indexed in `core_api.go`. Imports no language package |
| `scan/internal/langjs` | JS/TS adapter: `Run` (base report plus JS/TS evidence), `Routes` (route-inventory part), `NewDiscoveryVerifier` and the inline-script bridge `AnalyzeInlineScripts`; imports `parse`, never `pipeline` |
| `scan/internal/langpy` | Python adapter: `Run` and `Routes`; imports `parse`, and `langjs` only for the inline-script bridge |
| `scan/internal/langphp` | PHP adapter: `Run` (report) and `Routes` (route-inventory part); imports `parse`'s core API, never another adapter's flow internals, `pipeline` or another language package |
| `scan/internal/deployconf` | Reads allow-listed deployment files; not a language adapter |
| `scan/internal/analysis` | Shared route, candidate, evidence, claim, assessment and report records |
| `scan/internal/guidelines` | Embedded versioned language Analysis Guidelines |
| `scan/internal/analysispacks` | Embedded family component catalog, deterministic selection and bounded material |
| `scan/internal/judge` | Evidence requests, provider transports, typed answers, evidence validation and explicit replay |
| `scan/internal/report` | Presentation classification, guidance and JSON/HTML/SARIF bundles |

The diagram names responsibilities, not additional packages to scaffold. Future `ir`, `flow`, `trace`,
`context`, `policy`, `findings` or reviewer packages require real consumers and an approved contract.
Today flow and evidence construction lives in the language packages and their core `parse`, claim gates in `judge`, and presentation
rules in `report`. Shared records import neither Tree-sitter nor provider transport.

### Naming and compatibility

`--analyze` is the documented analysis mode; `--strings` remains an external compatibility alias.
Internal APIs use `pipeline.Analyze`, `pipeline.AnalyzeWithChecks`, `CandidateUse` and `AnalysisReport`,
with no obsolete Go aliases; `parse` exports no `Analyze` functions in production code. Fresh analysis reports use schema4, `analysis_guidelines` and per-candidate component
provenance for every registered family; route inventory stays schema1. Export reads schemas1/2/3/4 and preserves original schema provenance and raw
assessments. Private legacy decoding maps `practice` metadata to `GuidelinesRef` and
legacy route/client associations into one current entry/context association.
New serialization emits only `analysis_guidelines`. Raw historical candidate IDs and status meanings are preserved; fresh candidate IDs
include snapshot/context/value witnesses and are not edit-stable finding fingerprints. Historical command transcripts and source-containing sample artifacts are not rewritten.

## 12. Validation and unresolved decisions

Golden fixtures verify parsing, source spans and deterministic evidence. Paired controls exercise
raw/protected/unknown paths and existing languages. Local HTTP stubs verify provider transports, malformed
answers, cancellation, payload limits, evidence validation and replay identity. CLI tests cover analysis,
compatibility flags, schema-1/schema-2 exports and mixed-language bundles. Native Go test/race, vet,
build and formatting checks follow the [contributor guide](../../docs/contributing.md).

Live sample calibration and source-reviewed case checks do not establish whole-program recall,
runtime exploitation, provider parity or independent findings review. See the [Python results](../evaluation/python-support-results.md)
and [XSS results](../evaluation/xss-implementation-results.md) for measured coverage and remaining gaps.
The [proposal decision register](../project/03-jev-design-proposal.md#open-decision-register) owns open design
choices; the [scope](../project/02-project-scope.md) owns project-level risks.

## CLI report artifacts

The [reporting design](reporting-and-sarif.md) owns canonical JSON/SARIF; the
[HTML design](html-reporting.md) owns the human-facing report. Current scan bundles contain
`findings.json`, `findings.html` and `findings.sarif`. Saved reports can be exported without rescanning
or model calls; comparator results remain separate evaluation artifacts.
