# Zazzles proposal index

**Updated 2026-12-27.** Start here to compare proposals and find the decision each one needs.
The [implementation plan](../project/implementation-plan.md) records delivery status.

## Under consideration

| Proposal | Summary | Next decision |
| --- | --- | --- |
| [Declared facts: one checked table for code that the scanner does not read](unread-code-facts.md) · 2026-12-27 | The readers hold 1,849 occurrences of names of libraries, frameworks and builtins in Go code, at 390 places: between 1,005 and 1,250 different names. Several defects of 2026-12-27 came from a protection that was credited by the spelling of such a name. Proposed: one table of typed rows in Go with ten closed kinds of fact in `analysispacks`, in small files by language group and package family. The owner decided the format on 2026-12-27. A reader hands the lookup the name and its proof of where the name comes from. The lookup finds the row and asks the reader whether the owning project locks the row's package. A fact that credits a protection needs that proof, a locked version in a checked range and a check against the real library. Every place that credits today from unread code is listed as a "known exception, not yet proven", and a new name that credits is added only as a row. No name table of today moves as a whole. The first slice builds the table and the reading of `composer.lock` with seven Twig rows, and changes no status. The [implementation plan](unread-code-facts-implementation.md) has the types, the ten kinds with checked example rows, the lookup, the binding in each reader, seven slices, the sample vuln-symfony as a worked target and the proposed wording for the standards. The counts and the list of known exceptions are in the [inventory](../evaluation/unread-code-facts-inventory.md). | Decide twelve points, each a yes or a no. The main ones: whether a checked row may credit a protection from code that the scanner did not read, which rewrites one sentence of `tracing.md` and one of `scan-design.md`; whether a lock-file entry is enough proof for a name that has no import; the first slice, with two lines in one existing test; whether the removal of the reader's own list waits for a count; the Encore slice with its change of two tests and the download of the bundle's source; the trial with 56 paid requests. |
| [Reviewing test changes during unattended remediation](remediation-test-review.md) · 2026-12-27 | Preserve the original suite, add regression coverage and give any proposed test change its own early review in the stack. Keep unrelated repairs moving while the owner considers the request. | Decide who marks a proposal Ready, how approval is recorded, and when an intentional demonstration can run only on the original version. |
| [Reducing agent context costs](agent-context-tools.md) | Claude Code, Codex and Antigravity share one persistent QMD index in each of three active worktrees. Refresh changed documents automatically across 5–10 stacked PRs and prioritize each layer's active specs and standards. | Start with gopls, pilot QMD in one stack, then expand to all three. Measure tokens per correct task before deciding on Graphicle. |
| [Language Module Hybrid Architecture](language-module-hybrid-architecture/README.md) | Share equivalent analyzer rules and keep language semantics in the existing readers. | Reassess the design without the declined adapter proposal. Test one rule with Python, JS, TS and PHP. Require real-application parity, lower duplication and complexity, and independent review before expanding. |
| [Checking saved bindings](saved-binding-validation.md) | Check the relationship between a declaration, a call and the value it uses once for both saved readers. Keep the installed Agent independent of the scanner. | None. Superseded on 2026-12-26: saved readers check structure ([what the readers check](../architecture/saved-results.md#what-the-readers-check)). |
| [Python checks](python-checks.md) | 138 of the 194 known Python weaknesses that Code Scan misses have no check for their kind. 89 of them fit a check that exists for another language or is already specified. The proposed dependency on Language Adapters was dropped. | Revisit the order against the existing architecture. Decide whether secrets in the code come back into scope. |
| [A shared symbol index](shared-symbol-index.md) | One lookup in `parse` says what a name refers to, the same way in every language: the definition of a name, what a module exports, and the class of a value with its method. Each language fills one adapter. It first closes three gaps in how Python code is read (methods of a project class, star imports, imported constants). A stack graph and a SCIP index were tested or weighed and rejected. | **Decided 2026-12-25: not built now.** A throwaway trial replaced both existing lookups. No test and no report of 18 applications changed, but five answers are known to differ, and its shared part is smaller than the code of the two languages, so the owner chose three direct repairs in `langpy`. [Results of step 0](../evaluation/shared-symbol-index.md). Take it up again when a second user of the lookup or a third language needs it. |
| [Dependency Audit for Java: Maven and Gradle](audit-java.md) | Java has no lockfile, so Audit turns every input into one inventory and says where it came from: a `pom.xml` that Audit resolves with Google's Maven libraries, a Gradle lockfile, a CycloneDX inventory written by the project's own build, or a built JAR or WAR. OSV-Scanner, which Audit already runs, detects. Audit runs neither Maven nor Gradle. Step 0 is done: the resolver equals real Maven on 500 of 500 packages, versions and scopes, and OSV-Scanner's own resolution and archive reading lose packages ([results](../evaluation/audit-java-step-0.md), [learnings](../learnings/audit-java/README.md)). The goal is every capability the Node ecosystems have, in the same report: a table says for each one whether a tool, shared code or new Go code of ours supplies it. Maven recommendations come from resolving the changed project again; Gradle gets targets without trials. | Approve the target, the dependency on Google's libraries, the use of the deps.dev API and the order of ten steps. Then a specification for step 1. |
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

## Declined proposals

| Proposal | Owner decision | Current reference |
| --- | --- | --- |
| [Language Adapters](language-adapters.md#outcome) | 2026-12-27 · The trial proved too fragile. Retain the existing package structure. | [Language packages and shared core](../architecture/README.md#language-adapters-and-the-shared-core) |

## Earlier proposals in the project library

| Proposal | Summary |
| --- | --- |
| [Tree-sitter, Go dataflow and Jev](../project/03-jev-design-proposal.md) | Explores how deterministic analysis and model assessment share responsibility for evidence, judgments and review. |
| [Analyzer hardening and wire efficiency](../project/analyzer-hardening-and-wire-efficiency-proposal.md) | Reviews opportunities to consolidate analyzer logic, share evidence and reduce the data sent for assessment. |

For each new proposal, link its owning document, summarize the expected benefit and name the next
decision. When a decision is made, record the outcome and link the approved contract or decision
record. Keep the detailed reasoning in the proposal.
