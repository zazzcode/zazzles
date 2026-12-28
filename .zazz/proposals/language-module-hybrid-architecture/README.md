# Language Module Hybrid Architecture: a declined proposal

This page is a short record. It is not a plan, an assignment or a prerequisite for any work.

## Outcome

**Declined by the owner on 2026-12-28.** The proposal was never built. Keep the
[existing language packages and shared core](../../architecture/README.md#language-adapters-and-the-shared-core).
See [design principle 2](../../standards/design-principles.md#2-one-rule-for-every-programming-language)
for the current rule.

## What was proposed

The proposal of 2026-12-25 asked whether repeated analyzer logic could be removed while each language's
rules stay easy to find, test and change. A language module would supply the facts that depend on its
language. A shared function would apply a rule when those facts mean the same in every language.

It was written to build on [Language Adapters](../language-adapters.md#outcome), which the owner declined
on 2026-12-27. Its design, migration steps, capability tables and the brief for an implementation session
were removed from this folder on 2026-12-28, so that nobody takes them for current guidance. The
[folder as it was](https://github.com/zazzcode/zazzles/tree/23c264c0aff6edbe92f47cb26104a469cc193979/.zazz/proposals/language-module-hybrid-architecture)
has them.

## What stays

- [What the earlier work established](research-findings.md): the evidence from the module experiments
  that came before this proposal. They matched only on synthetic programs, and a change meant as a
  refactor changed records.
- [The comparison protocol](evaluation.md): compare record by record on real applications before a
  structural change. Current specifications use it. It does not depend on this proposal.

## Before proposing it again

Start from a measured cost, such as the same rule repaired separately in several language packages.
Then follow the comparison protocol on real applications. A new structure for its own sake has been declined.
