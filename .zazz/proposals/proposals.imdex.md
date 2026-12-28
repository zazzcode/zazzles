# Zazzles proposal index

**Updated 2026-12-27.** Start here to compare proposals and find the decision each one needs.
The [implementation plan](../project/implementation-plan.md) records delivery status.

## Under consideration

| Proposal | Summary | Next decision |
| --- | --- | --- |
| [Reviewing test changes during unattended remediation](remediation-test-review.md) · 2026-12-27 | Preserve the original suite, add regression coverage and give any proposed test change its own early review in the stack. Keep unrelated repairs moving while the owner considers the request. | Decide who marks a proposal Ready, how approval is recorded, and when an intentional demonstration can run only on the original version. |
| [Reducing agent context costs](agent-context-tools.md) | Claude Code, Codex and Antigravity share one persistent QMD index in each of three active worktrees. Refresh changed documents automatically across 5–10 stacked PRs and prioritize each layer's active specs and standards. | Start with gopls, pilot QMD in one stack, then expand to all three. Measure tokens per correct task before deciding on Graphicle. |
| [Language Module Hybrid Architecture](language-module-hybrid-architecture/README.md) | Share equivalent analyzer rules and keep language semantics in the existing readers. | Reassess the design without the declined adapter proposal. Test one rule with Python, JS, TS and PHP. Require real-application parity, lower duplication and complexity, and independent review before expanding. |
| [Checking saved bindings](saved-binding-validation.md) | Check the relationship between a declaration, a call and the value it uses once for both saved readers. Keep the installed Agent independent of the scanner. | None. Superseded on 2026-12-26: saved readers check structure ([what the readers check](../architecture/saved-results.md#what-the-readers-check)). |
| [Python checks](python-checks.md) | 138 of the 194 known Python weaknesses that Code Scan misses have no check for their kind. 89 of them fit a check that exists for another language or is already specified. The proposed dependency on Language Adapters was dropped. | Revisit the order against the existing architecture. Decide whether secrets in the code come back into scope. |
| [A shared symbol index](shared-symbol-index.md) | One lookup in `parse` says what a name refers to, the same way in every language: the definition of a name, what a module exports, and the class of a value with its method. Each language fills one adapter. It first closes three gaps in how Python code is read (methods of a project class, star imports, imported constants). A stack graph and a SCIP index were tested or weighed and rejected. | **Decided 2026-12-25: not built now.** A throwaway trial replaced both existing lookups. No test and no report of 18 applications changed, but five answers are known to differ, and its shared part is smaller than the code of the two languages, so the owner chose three direct repairs in `langpy`. [Results of step 0](../evaluation/shared-symbol-index.md). Take it up again when a second user of the lookup or a third language needs it. |
| [Dependency Audit for Java: Maven and Gradle](audit-java.md) | Java has no lockfile, so Audit turns every input into one inventory and says where it came from: a `pom.xml` that Audit resolves with Google's Maven libraries, a Gradle lockfile, a CycloneDX inventory written by the project's own build, or a built JAR or WAR. OSV-Scanner, which Audit already runs, detects. Audit runs neither Maven nor Gradle. Step 0 is done: the resolver equals real Maven on 500 of 500 packages, versions and scopes, and OSV-Scanner's own resolution and archive reading lose packages ([results](../evaluation/audit-java-step-0.md), [learnings](../learnings/audit-java/README.md)). The goal is every capability the Node ecosystems have, in the same report: a table says for each one whether a tool, shared code or new Go code of ours supplies it. Maven recommendations come from resolving the changed project again; Gradle gets targets without trials. | Approve the target, the dependency on Google's libraries, the use of the deps.dev API and the order of ten steps. Then a specification for step 1. |
| [Java remediation plans: build the planner in Zazzles](audit-java-remediation-plan.md) | Audit gives a Java project findings and fix targets, but no upgrade plan, so the remediation Agent holds planning for Maven. No free, maintained tool gives a plan that was checked against the project's whole resolution, replays without network and needs no build. A prototype of such a search exists outside the repository: each change is one value in one `pom.xml`, tried by resolving the changed files again, in two parts (inside the major line; across it). It was measured on seven projects and reviewed four times, and each review found a flaw of a new kind. The proposal: build it in Go in Audit, in nine slices, behind a gate. | **Kept as the record of 2026-12-26; the note at its top names what came later.** Decided: two option stacks from one base, common upgrades below the fork, fixes grouped under 50 files. Open: build the search behind its gate, the rule for which versions fit together, and the texts for Java. The plan for every ecosystem is an initiative of its own, `audit-remediation-planner`, not merged yet. |
| [The remediation plan as a page for the owner](remediation-plan-for-the-owner.md) | The owner approves a plan and merges the pull requests, and no page shows the whole repair: which pull requests come, how they stand on each other, where a choice is to be made and why. Asked for every ecosystem, also when nothing is to decide: one HTML page with pictures, made in two stages, from Audit's data alone and then with the remediation Agent's investigation, and marked as which. | Decided: no run waits for the page, and it lives on a draft pull request of its own ([owner decisions](../specifications/agent/owner-decisions.md)). The first page, drawn by hand for verademo, is the accepted reference for content and styling (2026-12-26). Next: the second version of this proposal, on the branch `audit-remediation-planner`, then the specification of the record and of the Go code that draws the page. |
| [How the remediation framework's documents are organized](remediation-framework-documents.md) | A rule such as "two options with different benefits or risks give two pull requests" stands in three cards in other words, and a complete rule for a fix under 24 hours old was missed when Java was planned. Proposed: a read-only review of which card owns which rule and whether each decision of the Agent is found from the situation in which it comes up, and a list of what every package manager's card must answer. | Approve the review, and say whether it runs before the Java texts are written. No framework text changes without the owner's approval. |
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
