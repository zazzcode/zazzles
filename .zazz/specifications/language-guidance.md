# Language support guidance

A file extension, an executable reader and an enabled check answer different questions. Keep that distinction in the existing standards. A fourth general framework would duplicate the [design principles](../standards/design-principles.md#2-one-rule-for-every-programming-language).

## Scope and verification

One documentation draft from `scan-language-standards` to `stage` (five counted files). Only this specification, the spec index and three existing standards change. Check the [standards index](../standards/index.yaml), [contextual split](../standards/contextual-split.md), [documentation hygiene](../standards/docs-hygiene.md) and [reference structure](../standards/docs-hygiene-reference-structure.md). Use the [runner trial](https://github.com/zazzcode/zazzles/pull/651) and a private Java grammar test as examples. No runtime, sample or analysis rule changes.

1. [Code structure](../standards/code-structure.md#1-package-layout) must make syntax ownership, shared consumers, boundary types and any dependency on another language reader explicit. Check the wording against the direct containment function, the PHP binding and existing template delegation.
2. [Testing](../standards/testing.md#6-concurrency) must cover full, mixed, explicit, unsupported and unselected cases, deterministic errors, workers, one walk, request stability and both saved readers when affected. Confirm that a Python/PHP name swap would fail the proposed checks.
3. [Analyzers](../standards/analyzers.md#bind-another-language) must separate recognition, supported modes and actual family bindings. Check language-specific naming and entry restrictions against current selectors. Keep evidence, request isolation and measurement obligations intact.
4. Check scoped Markdown lint, links, `go test ./tools/docguard`, `git diff --check`, PR size and CI. No Go changes or new standard.

## Delivery

Review the three examples first. Edit in place only where the current wording leaves a gap. The lead owns scope, contract, index and delivery. A contributor edits the three standards. Record the evidence in the ignored language foundation run log. Stop on a conflict with shipped behavior, a broader policy change or a failed check. No open decisions. Reverting this draft restores the previous guidance.

- [ ] Every criterion is supported by an example or a check.
- [ ] Two independent passes and CI finish on the final diff. The owner merges.

## Implementation and review change log

Review pass 1 identified the former HTTP-only wording as a real counterexample. Show both accepted entry kinds beside it. The scope is unchanged.
