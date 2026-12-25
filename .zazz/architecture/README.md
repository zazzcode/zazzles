# Architecture

This page is the map of Zazzles: its modules, the words used in the code and the documents, the way a scan runs, the packages, and
which page explains what. It is for an engineer or an agent who has to find the place for a change.

Direction is in [project.md](../project.md), the order of work in the [implementation plan](../project/implementation-plan.md),
the rules in the [standards](../standards/README.md), contracts in the [specifications](../specifications/README.md), and what was
measured in `.zazz/evaluation/` and `.zazz/learnings/`.

## Overview

Zazzles is one Go module with three products:

```mermaid
flowchart LR
    audit["Dependency Audit<br/>audit/"] --> auditFindings["Saved Audit evidence"]
    auditFindings --> framework["Remediation Framework<br/>agent/"]
    scan["Code Scan<br/>scan/"] --> scanFindings["Saved scan report and run manifest"]
    scanFindings --> framework
    framework --> plan["The user's coding agent:<br/>changes and verification"]
```

**Code Scan** reads the source of an application and never runs it. It finds operations that can be dangerous, follows the values
and checks that lead to them, asks a decision model closed questions about what the code does, and turns the evidence and the
answers into findings.

### Which page explains what

| Question | Page |
| --- | --- |
| How does source become evidence, and how far are values followed? | [From source to evidence and claims](evidence-and-claims.md) |
| What is an entry, and which code does it run? | [Common entries and dispatch](common-entry-dispatch.md) |
| Which analyzers exist, and how is their knowledge chosen? | [Analyzers and analysis packs](analysis-packs.md) |
| What is in a request, how is it sent, when may an answer be used again? | [Requests, answers and replay](trace-judgment.md) |
| How are requests kept small? | [Request size](request-size-and-evidence-relevance.md) |
| How does a record become a Confirmed vulnerability, a Confirmed data exposure, Protected or Review? Confidence, answer meanings, strategies | [How a status is decided](decisions.md) |
| What is saved, how is it checked, what do HTML and SARIF show? | [Saved results](saved-results.md) |
| How are database calls recorded and judged? | [SQL and NoSQL judgment](query-judgment.md) |
| Information exposure, mass assignment, authorization, account security | [Application-security analyzers](application-security-analyzers.md), [entry access](entry-access-and-authorization.md) |
| Settings and deployment files | [Configuration analysis](configuration-analysis.md) |
| Secrets and personal data in logs | [Sensitive-data logging](sensitive-data-logging.md) |
| Why is there no graph store? What is the larger graph design? | [Repository graph](repository-graph.md) |
| How does the dependency audit work? | [Dependency Audit design](sca-design.md) |
| How does remediation work? | [Remediation architecture](remediation-skills.md) |
| What is covered, for users? | [Detection capabilities](../../docs/scan/detection-capabilities.md) |
| Why this approach, compared with other tools? | [Technical approach](../../docs/technical-approach.md) |

<a id="product-boundaries-and-shared-engine"></a>

## Products and their boundaries

| Product | What it does | Boundary |
| --- | --- | --- |
| Dependency Audit, `audit/` | Runs the target's package manager audit for npm, pnpm, Python or Composer and writes versioned findings and a report | A pure Go program. It imports nothing from `scan/` |
| Remediation Framework, `agent/` | Gives the user's coding agent a skill and the `remediate` tool. It checks saved Audit and Code Scan evidence, and signed workflow actions for locked npm and pnpm projects | It shares no Go type with `scan/`, because it runs in a target without the scanner |
| Code Scan, `scan/` | Finds vulnerabilities, poor practices and open questions in source | Go's `internal` rule keeps its packages apart |

Each product has its own input and its own proof. Audit evidence says nothing about source code, and a source finding says nothing
about a dependency. A general inspection of code quality is an idea, not a product, and would need its own contract. Review is a
result of Code Scan for open questions, not a quality check.

## Analyzer terminology

An **analyzer** finds and judges one weakness in every supported language, such as the **SQL Injection Analyzer** or the **Mass
Assignment Analyzer**. Name it after its weakness. "Injection Analyzer" alone is ambiguous. The
[analyzer table](analysis-packs.md#current-implementation-status) lists all of them. When to change or create one is in the
[analyzer standard](../standards/analyzers.md).

| Term | Meaning |
| --- | --- |
| Analyzer | The capability for one weakness: finding, interpreting, judging and reporting. Not a Go package and not an engine |
| Shared engine | Parsing, entries, value flow, guards, requests and reports, used by all analyzers |
| Language Module | Existing language package with a tested set of capabilities |
| Runner | Function the pipeline invokes for analysis or route listing |
| Language Adapter | Syntax answers for one shared function |
| Connector | Recognizes a framework, driver or library in the project |
| Producer | Writes the evidence record for an analyzer |
| Analysis pack, component | The versioned knowledge of an analyzer, and one selectable part of it |
| Family | The registration of an analyzer, or of a few that share a pack and a policy |
| Entry | A place where an application can be entered |
| Candidate use, record | One operation that needs a judgment, with its evidence |
| Claim | One security question about one operation |
| Evidence | Source text with its span and the hash of its file |
| Dependency, trace | A value that reaches the operation, with every step. It is a static relation, not an execution |
| Contract, API model | What a library operation does. It applies only after its binding is verified |
| Gap, blocker | A fact that the scanner could not establish; a gap that matters for the claim |
| Assessment | The answers of the model and what the policy concluded |
| Finding | The shown record. It can be a defect, an open question or a protection |
| Review | The result for a claim that is not settled. No person or second model has looked at it |
| Poor practice | A finding for a weak construction, without proof of an exploit |

The XSS Analyzer covers reflected, stored and client-side XSS. Write "XSS Analyzer, stored XSS" in lists, so that it is not
counted as another analyzer. Recorded outbound calls are an observation; only the SSRF Analyzer makes a claim about them. These
names do not rename packages, IDs, protocols or flags, and older specifications keep their wording.

## Evidence validation

**Evidence validation** is the name for the checks in Go that facts and answers have to pass: verified bindings, the same value
and the same caller, guards on the relevant paths, open blockers, and answers that agree with each other and with the source.
Missing or contradicting evidence leaves a claim in Review, however sure the model is. The checks are part of every analyzer
([how a status is decided](decisions.md)). "Policy" means security rules, rules of an organization and scan settings. In the code,
`applyPolicy` and similar names keep their old meaning: the step that decides the status.

## Current provider decision

Code Scan needs a decision model for a complete result. It supports the providers `openai`, `gemini` and `jev` and uses exactly
one provider and one model in a run ([rule](../standards/scan-design.md#one-judge-per-scan)). Development and calibration use
Gemini with `gemini-decision-1` since 2026-12-16, and used OpenAI Decisions with `gpt-6-luna` before
([comparison](../learnings/detection-generalization/judge-model-comparison.md)). Gemini accepts only `gemini-decision-1`. Support for a provider does not mean that its answers
are equally good, and Jev has not been evaluated with live requests. A key alone selects no provider and allows no paid request.
How to set it up is in [decision models](../../docs/scan/decision-models.md).

Without `--judge`, records keep `not_run`. Evidence, scanner rules and export still work, but this is not a judged scan.

<a id="1-architecture-premise"></a>

## The way of a scan

1. Tree-sitter reads syntax. The language packages resolve names and follow values, calls and checks as far as their bounds allow.
2. The model answers closed questions about that evidence. It adds no facts.
3. Go checks the answers against the evidence and decides the status.
4. The report keeps evidence, answers and decision apart, so each can be checked.

The scanner is written in Go. The Tree-sitter grammars need cgo and a C compiler. Python is a language that is scanned, not a part
of the scanner; the Python scripts in this repository are for evaluation.

<a id="2-pipeline"></a>

## Pipeline

```mermaid
flowchart TD
    Repo["Target source"] --> Walk["walk: one list of files"]
    Walk --> Pipeline["pipeline: choose and run the language runners"]
    Pipeline --> Runners["langjs, langpy, langphp on the core in parse:<br/>entries, uses, evidence, gaps"]
    Runners --> Assemble["parse.Assemble: one report"]
    Catalog["analysispacks, guidelines:<br/>knowledge and questions"] --> Assemble
    Assemble --> Judge["judge: gates, requests, answers, policy"]
    Catalog --> Judge
    Judge --> Report["report: findings, JSON, HTML, SARIF"]
    Assemble -->|"without a judge"| Report
```

`scan/cmd/scan` calls `scan/cli.Run`, which connects the stages. All analyzers use the same stages.

- **One walk.** `pipeline` reads the list of files once and gives it to every runner.
- **Runners.** A full scan always runs JavaScript and TypeScript. Python and PHP run only when the target has such files. When one
  registration file is selected, only the runner of its language runs. Deployment files are read by the PHP runner
  ([configuration](configuration-analysis.md)).
- **Order.** Runners work at the same time and share nothing that changes. `parse.Assemble` joins their reports in a fixed order,
  so the same source gives the same IDs, JSON and requests. When several runners fail, the error of the first one in that order is
  returned.
- **Selection.** `analysispacks.Attach` adds the components of each record. A record whose selection fails is kept, with the
  reason.
- **Judging.** Every record that an answer can change is judged, without a limit on their number
  ([sending a request](trace-judgment.md#provider-boundary)). Answers of a live model can differ between runs.
- **Optional.** `--discover-routes` asks the model for route proposals. They stay apart from the results ([input and value
  facts](evidence-and-claims.md#transport-neutral-input-and-value-evidence)).

There is no cache between runs, no second reviewer and no gate on severity.

<a id="3-parsing-and-language-adapters"></a>

## Language adapters and the shared core

`scan/internal/parse` is the core that the languages share. Despite its name it does more than parsing. It holds only what at
least two language packages, `Assemble` or `pipeline` need, and `core_api.go` lists its functions with one line each.

- `langjs` owns JavaScript and TypeScript: module resolution, Express, Fastify, Hapi and Next.js, browser code, GraphQL and gRPC,
  libraries and templates.
- `langpy` owns Python: its web frameworks, DB-API, validation, logging, HTTP clients and templates. It imports `langjs` for one
  purpose: scripts inside templates (`AnalyzeInlineScripts`).
- `langphp` owns PHP and Symfony: entries, includes, service wiring, Twig, and the deployment files through `deployconf`.
- **Directions of import.** Language packages import `parse`. `parse` imports no language package, and no language package imports `pipeline`. Shared records
  contain no Tree-sitter node and nothing of a provider.
- A file extension that `lang` knows is not support for the language. Go and Java files are recognized and have no runner.

### Why the files live here

The unit of ownership is an existing Go package. A runner is an ordinary function. Go files in the same package can reuse
the parser, source locations and binding index without exporting those details to the pipeline. Placing a syntax table
beside its language reader also lets its tests exercise the real grammar. There is no additional `adapters/` subpackage.

| Location under `scan/internal/` | What belongs here and why |
| --- | --- |
| [langpy](../../scan/internal/langpy) | Python rules written in Go. Start with [modules.go](../../scan/internal/langpy/modules.go) for project imports, [unread_calls.go](../../scan/internal/langpy/unread_calls.go) for scoped binding lookup and [calls.go](../../scan/internal/langpy/calls.go) for helper calls. Keeping these responsibilities separate lets several consumers reuse the same scope rule. |
| [langjs](../../scan/internal/langjs) and [langphp](../../scan/internal/langphp) | JS and TS share call and value analysis while their grammars differ. PHP has its own entry and include rules. Each package can supply the same fact by a different algorithm. |
| `adapter_*.go` in each language package | Supply only the syntax answers a shared function needs. For example, [adapter_bindings.go](../../scan/internal/langpy/adapter_bindings.go) describes which Python forms bind or read a name. That table alone cannot say which import a particular call uses. |
| [parse](../../scan/internal/parse/core_api.go) and [pipeline](../../scan/internal/pipeline) | Keep shared readers and assembly rules reusable. The pipeline selects runners. It should not need Python import semantics to coordinate them. |
| [judge](../../scan/internal/judge) | Construct and schedule questions from recorded evidence. [Offline request tests](../../scan/internal/judge/language_modules_test.go) check what reaches the transport. A correct report alone cannot establish that the model saw the intended caller. |

**Review a second use of the same rule.** If two readers need to resolve a handler-local import, identify the binding once
through the same Python scope reader and test it at that boundary. If the readers disagree, trace the first difference
before adding another lookup. If a shared consumer drops an invocation, correct that consumer and verify the other
languages. This is a placement rule for changes. The [Python evidence experiment](../specifications/scan/invocation-evidence.md)
starts with repeated calls. The later repair checks local import shadowing separately.

### Capabilities of a language package

The [module tests](../../scan/internal/pipeline/language_modules_test.go) check which runners execute, configuration inputs and source locations. A full scan retains its JavaScript base even in a Python-only tree. An explicit Python entry can delegate an embedded script to the JavaScript reader. A PHP project can supply routes through configuration alone. Keep analysis and route selection separate.

Each module gives the shared core small tables of syntax answers in `adapter_*.go`. The [test inventory](../../scan/internal/parse/adapter_list_test.go) checks the four questions. JS and TS share one package but have separate grammar tests. The component guard also recognizes updates and shadowing declarations.

| Shared question | JS and TS | Python | PHP |
| --- | --- | --- | --- |
| Which guards apply here? | `GuardForms` | `GuardForms` | Shared binding unimplemented |
| Which declaration binds a name? | `BindingForms` | `BindingForms` | Shared binding unimplemented |
| Is a callable returned as a value? | `ReturnForms` | `ReturnForms` | `ReturnForms` |
| What runs inside an unread call? | `UnreadCallForms` | `UnreadCallForms` | Shared binding unimplemented |

PHP has assignments, guards and indirect calls. Its local readers do not supply those three shared tables. Registration facts also depend on project relationships and stay in the reader.

For a new language, start with a package that can parse its inputs and preserve their locations. Exercise the appropriate runners and both result readers. For each shared question, provide the grammar answers and examples with the form present, absent and obscured, or document what remains unsupported. Add framework knowledge in a connector and verify that existing reports and requests remain stable. See the [offline comparison](../evaluation/language-modules-offline.md). There is no runtime module registry.

<a id="shared-language-and-framework-layers"></a>

### Where a rule belongs

Put a rule into the most widely shared layer that can state it correctly:

| Layer | Owns | Shared by |
| --- | --- | --- |
| Framework connector | Entries, registration, request inputs, rendering and redirects of one framework | One framework |
| Language | Value flow, guards, stored values, operations of libraries | Every framework in the language |
| Claims, policy, report | Roles, blockers, questions, status, views | All languages |

The Next.js connector uses the JavaScript reader. So a rule about flow or a library holds for Express and Next.js
alike, unless it depends on something that only one framework has. A rule in one language has no effect in another until that
language has its own binding and tests.

<a id="11-implemented-package-boundaries"></a>
<a id="11-proposed-package-boundaries"></a>

## Packages

### Code Scan

| Package | Responsibility |
| --- | --- |
| `scan/cmd/scan`, `cmd/scan` | The program, and a wrapper for the old path |
| `scan/cli` | Flags, wiring, output modes, exit status, observation of the target repository for the run manifest |
| `scan/internal/walk`, `lang` | The list of files with its limits; languages by file extension |
| `scan/internal/pipeline` | One walk, choice and order of runners, checks and packs; the route list of `--routes` |
| `scan/internal/parse` | The shared core, `Assemble`, entry records, guards, completeness, stored writes |
| `scan/internal/langjs`, `langpy`, `langphp` | Language Modules with analysis and route runners |
| `scan/internal/deployconf` | Readers for deployment files. Not a language adapter |
| `scan/internal/analysis` | The shared records, their validation, saved reports, run manifest, shared code |
| `scan/internal/guidelines` | Embedded guidance for each language and family, and the notes of fact codes |
| `scan/internal/analysispacks` | Families, components, contracts, questions, strategies, answer meanings |
| `scan/internal/judge` | Requests, transport, answers, policies, resolution questions, replay |
| `scan/internal/report` | Findings, recommendations, groups, HTML, SARIF, text, files of a run |

Packages such as `flow`, `trace`, `policy` or `findings` do not exist. A new package needs a real user and an approved contract
([code structure](../standards/code-structure.md#1-package-layout)).

### Shared by Code Scan and the Remediation Framework

| Package | Responsibility |
| --- | --- |
| `internal/sensitivefields` | The list of sensitive field names: the embedded foundation list, safe reading of the project's file, matching. It imports neither tool |
| `internal/reportversion` | The version marks of a saved report and the rescan messages. It imports neither tool |
| `internal/scanmeaning` | The meanings the Agent reads: outcomes, check answers, problem keys, setting groups. It imports neither tool ([one owner for each meaning](decisions.md#one-owner-for-each-meaning)) |

### Shared by Dependency Audit and the Remediation Agent

| Package | Responsibility |
| --- | --- |
| `internal/yarnlock` | The one reader of Yarn 1 and Berry `yarn.lock` files, and the Yarn line of a project. It imports neither tool |
| `internal/nodelocal` | The local packages a Node lockfile installs, which belong to its owner's project in Audit's discovery and the Agent's inventory, and the npm lockfile location rules Audit's npm parser shares. It imports neither tool |

### Dependency Audit

| Package | Responsibility |
| --- | --- |
| `audit/cmd/audit` | The program, terminal detection and interrupts |
| `audit/cli` | Flags, evidence bundle and exit codes |
| `audit/internal/model` | Findings schema, scope, counts and labels |
| `audit/internal/run` | Project inventory, preflight and package manager processes |
| `audit/internal/parse/*` | Reports and lockfiles of npm, pnpm, Composer, pip-audit, OSV-Scanner and Python inputs |
| `audit/internal/enrich`, `cachedir` | Public advisory lookups and their cache |
| `audit/internal/facts`, `usage`, `lifecycle`, `platform`, `freshness` | Installed copies, references in code, runtime support, platform and registry evidence |
| `audit/internal/evidence`, `compare`, `digest`, `schema` | The evidence file, comparison of two audits, the digest of a dependency, schema validation |
| `audit/internal/report` | Findings files, HTML and the Markdown summary |

### Remediation Framework

| Package | Responsibility |
| --- | --- |
| `agent/cmd/remediate`, `agent/cli` | The `remediate` command in the target |
| `agent/install`, `agent/assets` | The installer, and the skill, standards and guidance that it delivers |
| `agent/internal/intake`, `comparison` | Saved Audit evidence and its comparisons |
| `agent/internal/codescan` | Saved Code Scan reports: validation, work items, packets, comparison |
| `agent/internal/control`, `input` | The signed state machine and checks of JSON input |

<a id="naming-and-compatibility"></a>

## Names that stay for compatibility

- `--strings` is an old name for `--analyze`. The internal functions are `pipeline.Analyze`, `AnalyzeWithChecks` and
  `AnalyzeWithOptions`.
- Reports write `analysis_guidelines`. It has nothing to do with the finding status Poor practice.
- Versions of reports, and the one message for a report of another version, are in [saved results](saved-results.md#versions).
- Old reports, transcripts and samples are never rewritten.

## Where older sections went

Other documents link to sections that this page no longer has. Their content is here:

| Old section | Now in |
| --- | --- |
| <a id="detailed-analysis-designs"></a>Detailed analysis designs | [Which page explains what](#which-page-explains-what) |
| <a id="acquisition-and-value-facts"></a>Acquisition and value facts | [Input and value facts](evidence-and-claims.md#transport-neutral-input-and-value-evidence) |
| <a id="source-index"></a>Source index | [Source index](evidence-and-claims.md#source-index) |
| <a id="multiple-entry-and-dispatch-mechanisms"></a>Multiple entry and dispatch mechanisms | [Common entries and dispatch](common-entry-dispatch.md) |
| <a id="4-normalized-representation-and-graph-views"></a>4. Normalized representation and graph views | [A claim and its record](evidence-and-claims.md#a-claim-and-its-record), [repository graph](repository-graph.md) |
| <a id="graph-storage-decision"></a>Graph storage decision: no general graph store | [Attempted and abandoned](repository-graph.md#graph-data-model-attempted-and-abandoned) |
| <a id="5-go-analysis-engine"></a>5. Go analysis engine | [Following values](evidence-and-claims.md#following-values) |
| <a id="6-detection-and-candidate-selection"></a>6. Detection and candidate selection | [Analysis packs](analysis-packs.md#boundary-and-ownership), [from the assessment to the finding](decisions.md#from-the-assessment-to-the-finding) |
| <a id="7-evidence-bundle-contract"></a>7. Evidence bundle contract | [What a request contains](trace-judgment.md#what-a-request-contains) |
| <a id="8-decision-assessment-and-findings-review"></a><a id="8-jev-assessment-and-findings-review"></a>8. Decision assessment and Findings Review | [How a status is decided](decisions.md), [what does not exist](decisions.md#what-does-not-exist) |
| <a id="provider-neutral-judge-boundary"></a>Provider-neutral judge boundary | [Sending a request](trace-judgment.md#provider-boundary) |
| <a id="9-findings-comparison-and-ci"></a>9. Findings, comparison, and CI | [Saved results](saved-results.md) |
| <a id="10-persistence-and-determinism"></a>10. Persistence and determinism | [Replay](trace-judgment.md#replay), [saved results](saved-results.md#what-must-not-break) |
| 12. Validation and unresolved decisions | [Testing standard](../standards/testing.md), [decision register](../project/03-jev-design-proposal.md#open-decision-register) |
