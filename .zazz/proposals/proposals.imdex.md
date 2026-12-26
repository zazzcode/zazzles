# Zazzles proposal index

**Updated 2026-12-26.** Start here to compare proposals and find the decision each one needs.
The [implementation plan](../project/implementation-plan.md) records delivery status.

## Under consideration

| Proposal | Summary | Next decision |
| --- | --- | --- |
| [Reducing agent context costs](agent-context-tools.md) | Claude Code, Codex and Antigravity share one persistent QMD index in each of three active worktrees. Refresh changed documents automatically across 5–10 stacked PRs and prioritize each layer's active specs and standards. | Start with gopls, pilot QMD in one stack, then expand to all three. Measure tokens per correct task before deciding on Graphicle. |
| [Language Module Hybrid Architecture](language-module-hybrid-architecture/README.md) | Share equivalent analyzer rules and keep language semantics in the existing readers. | Test one rule with Python, JS, TS and PHP. Require real-application parity, lower duplication and complexity, and independent review before expanding. |
| [Language Adapters](language-adapters.md) | Most detection holds for every language. Where a language writes something in its own way, a small adapter answers the question of one shared function. Four such adapters exist without the name. They stay in today's language packages, with tests that keep them small and alike. | Approve the meaning, the place in the code and the first four steps, which change no result. |
| [Python checks: one check for all languages, Language Adapters where they are needed](python-checks.md) | 138 of the 194 known Python weaknesses that Code Scan misses have no check for their kind. 89 of them fit a check that exists for another language or is already specified. One check serves all languages, on top of the Language Adapters. | Approve the order, and start with the arguments of a call. Decide whether secrets in the code come back into scope. |
| [A shared symbol index](shared-symbol-index.md) | One lookup in `parse` says what a name refers to, the same way in every language: the definition of a name, what a module exports, and the class of a value with its method. Each language fills one adapter. It first closes three gaps in how Python code is read (methods of a project class, star imports, imported constants). A stack graph and a SCIP index were tested or weighed and rejected. | **Decided 2026-12-25: not built now.** A throwaway trial replaced both existing lookups. No test and no report of 18 applications changed, but five answers are known to differ, and its shared part is smaller than the code of the two languages, so the owner chose three direct repairs in `langpy`. [Results of step 0](../evaluation/shared-symbol-index.md). Take it up again when a second user of the lookup or a third language needs it. |
| [Dependency Audit for Java: Maven and Gradle](audit-java.md) | Java has no lockfile, so Audit turns every input into one inventory and says where it came from: a `pom.xml` that Audit resolves with Google's Maven libraries, a Gradle lockfile, a CycloneDX inventory written by the project's own build, or a built JAR or WAR. OSV-Scanner, which Audit already runs, detects. Audit runs neither Maven nor Gradle. Step 0 is done: the resolver equals real Maven on 500 of 500 packages, versions and scopes, and OSV-Scanner's own resolution and archive reading lose packages ([results](../evaluation/audit-java-step-0.md), [learnings](../learnings/audit-java/README.md)). The goal is every capability the Node ecosystems have, in the same report: a table says for each one whether a tool, shared code or new Go code of ours supplies it. Maven recommendations come from resolving the changed project again; Gradle gets targets without trials. | Approve the target, the dependency on Google's libraries, the use of the deps.dev API and the order of ten steps. Then a specification for step 1. |
| [Java remediation plans: build the planner in Zazzles](audit-java-remediation-plan.md) | Audit gives a Java project findings and fix targets, but no upgrade plan, so the remediation Agent holds planning for Maven. No free, maintained tool gives a plan that was checked against the project's whole resolution, replays without network and needs no build. A prototype of such a search exists outside the repository: each change is one value in one `pom.xml`, tried by resolving the changed files again, in two parts (inside the major line; across it). It was measured on seven projects and reviewed four times, and each review found a flaw of a new kind. The proposal: build it in Go in Audit, in nine slices, behind a gate. | Approve building it. Approve the first phase outside the repository: close five open points, measure a larger corpus with real Maven, one more independent review, then an owner checkpoint before the search moves in. Decide fourteen questions, among them the plan in two parts, the rule for which versions fit together, and how a repair goes as an upgrade alone or as an upgrade with code changes: the plan says which it expects, the Agent's trial with the project's build and tests decides. The framework needs texts of its own for Java, with one draft for each step of a plan. Audit's output and the Agent's texts are validated together, in rounds on the sample applications. |
| [A local OSV database for signed remediation runs](local-osv-database.md) | Signed Agent runs need advisory evidence Audit cannot produce today. Options: the Agent accepts Audit's existing live-feed before-predicate basis; or Audit runs OSV-Scanner offline against a pinned, hashed OSV snapshot and writes its own receipts, so the detector can be re-run later; or unsigned rehearsals; or defer. Any snapshot lives with the runtime, never in the target application. Parked by the owner; not needed to finish Audit. | Lead recommends choosing between accepting live-feed evidence and building the local database (receipts A or B), deferred until a user needs signed proof on a real application. |

### Agent tooling at a glance

| Topic | What to review |
| --- | --- |
| [Three worktrees](agent-context-tools.md#three-active-worktrees) | How all three clients share each checkout's index across stacked PRs |
| [Automatic refresh](agent-context-tools.md#automatic-incremental-refresh) | How branch switches and uncommitted edits update the right index |
| [Active work](agent-context-tools.md#active-specifications-and-standards-first) | How the current PR selects the assigned contract and applicable standards |
| [gopls](agent-context-tools.md#b-improve-gopls-first) | Direct Go language-server lookups in Claude Code, Codex and Antigravity, verified against source |
| [QMD](agent-context-tools.md#c-add-qmd-and-observe-normal-use) | Which documents to index and how to prioritize current guidance |
| [Graphicle](agent-context-tools.md#d-optional-graphicle-integration) | When a graph adds enough value to justify a third tool |
| [Measurement](agent-context-tools.md#measuring-token-savings) | Paired tasks, cache accounting, quality checks, adoption and rollback |

## Earlier proposals in the project library

| Proposal | Summary |
| --- | --- |
| [Tree-sitter, Go dataflow and Jev](../project/03-jev-design-proposal.md) | Explores how deterministic analysis and model assessment share responsibility for evidence, judgments and review. |
| [Analyzer hardening and wire efficiency](../project/analyzer-hardening-and-wire-efficiency-proposal.md) | Reviews opportunities to consolidate analyzer logic, share evidence and reduce the data sent for assessment. |

For each new proposal, link its owning document, summarize the expected benefit and name the next
decision. When a decision is made, record the outcome and link the approved contract or decision
record. Keep the detailed reasoning in the proposal.
