# Zazzles proposal index

**Updated 2026-12-22.** Start here to compare proposals and find the decision each one needs.
The [implementation plan](../project/implementation-plan.md) records delivery status.

## Under consideration

| Proposal | Summary | Next decision |
| --- | --- | --- |
| [Reducing agent context costs](agent-context-tools.md) | Claude Code, Codex and Antigravity share one persistent QMD index in each of three active worktrees. Refresh changed documents automatically across 5–10 stacked PRs and prioritize each layer's active specs and standards. | Start with gopls, pilot QMD in one stack, then expand to all three. Measure tokens per correct task before deciding on Graphicle. |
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
