# Language Module Hybrid Architecture

**Proposal for Code Scan · 25 December 2026**

**Dependency update, 2026-12-27.** The owner [declined Language Adapters](../language-adapters.md#outcome).
The hybrid design remains a separate proposal. Read the original plans below against
the [current architecture](../../architecture/README.md#language-adapters-and-the-shared-core).
The earlier session brief does not authorize implementing the declined design.

## The decision

Can we remove repeated analyzer logic while keeping each language's rules easy to find, test and change? Give each rule one owner. A language module supplies facts that depend on that language. A shared function applies a rule when those facts have the same meaning across languages. Keep the current packages unless a smaller change cannot do the job.

The first test of success is a **cheaper change with identical results**. Improved findings require a separate experiment. The [pilot evidence](research-findings.md) shows why the distinction matters.

## Requirements for every candidate

| Requirement | Evidence needed before expanding |
| --- | --- |
| 1. Establish a real-application baseline | Pin `stage`, the candidate and the applications. Compare every record, including missing, duplicated and unmatched records. Publish a per-application reconciliation. [Comparison protocol](evaluation.md) |
| 2. Separate refactoring from behavior | Label every PR by purpose. A structural PR preserves observable behavior. Put changes to findings, evidence, prompts or saved identities in their own specified PRs. [PR sequence](migration-strategy.md) |
| 3. Reduce duplication **and** complexity | Measure both across all affected code, including adapters. Compare the simplest alternative on the same task. A new layer has to reduce total maintenance work. [Measurement rules](evaluation.md#maintenance-cost) |
| 4. Preserve regression expectations | Keep original assertions, fixtures, snapshots, discrepancy lists and negative controls intact throughout the refactor. Investigate every difference. [Regression checks](evaluation.md#regression-checks) |
| 5. Coordinate with Fable | Map both forthcoming analyzer specs to owners and dependencies before choosing a pilot. Reserve overlapping behavior for the owning spec. [Ownership process](shared-analyzers.md#coordinate-with-fable) |
| 6. Challenge the design independently | Give a fresh reviewer the same sources and measurements. Require a credible simpler alternative, a PHP counterexample and a written recommendation before wider adoption. [Decision process](migration-strategy.md#independent-decision) |

**Astra owns the design decision.** The new lead may shrink, replace or reject any proposed abstraction, including the hybrid design itself. Preserve the evidence, explain the alternative and keep the simpler working design if the added layer cannot prove its value. These six requirements still apply.

## PHP and future languages

Include PHP when designing the first contract. Implement and test the **same operation** with Python, JavaScript, TypeScript and PHP before expanding to another operation. Defer broad PHP migration. Java is a future test of the design. Do not add Java placeholders.

Start with the [session brief](next-session.md). The [design](design.md), [language capabilities](language-capabilities.md) and [shared analyzers](shared-analyzers.md) explain the proposed boundary. The [current package map](../../architecture/README.md) remains authoritative for shipped code.
