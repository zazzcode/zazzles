# Which part owns a rule?

[Hybrid Architecture](README.md) originally assumed the small, consumer-specific tables in [Language Adapters](../language-adapters.md#outcome). The owner declined that structure on 2026-12-27. The proposed change is to look for equivalent decisions repeated inside those packages and move each proven common rule to one owner.

## Follow a single fact

A function can return a callable directly or pass it as an argument to another function. The syntax varies. The question about which expression supplies the return value is common. On the proposed base, [the existing Go implementation](../../../scan/internal/parse/operation_function.go) already separates those concerns.

```go
func Returned(n *sitter.Node, g *ReturnGrammar) bool
```

This is an existing signature. A language describes its expression forms. One shared walk handles the forms. Use this as a control when evaluating the next candidate. Renaming a table alone earns no maintenance credit.

```mermaid
flowchart TD
    P[Pipeline selects existing readers] --> PY[Python]
    P --> JS[JavaScript and TypeScript]
    P --> PH[PHP]
    PY --> F[Source facts with locations and limits]
    JS --> F
    PH --> F
    F --> S[Shared rule where meanings agree]
    S --> E[Existing evidence and report records]
    E --> J[Existing decision and reporting paths]
```

The diagram describes responsibility. Facts can pass directly between functions. It requires no intermediate store, universal syntax tree, new registry or extra repository walk.

## Where the code belongs

| Question | Proposed owner | Review signal |
| --- | --- | --- |
| Which declaration does this name refer to here? | Existing language reader, using its scope and binding rules | Changing a grammar form should touch only the relevant reader and tests. |
| What does a particular library promise? | Existing connector or library contract | A language adapter should never need a list of framework names. |
| Which facts are required together for this analysis? | Existing shared algorithm when meanings agree | Two language packages repeating the same decision are candidates for extraction. |
| How are facts represented, judged and saved? | Existing analysis records, model request, policy and report owners | Moving code must preserve source identity, decisions and saved output. |

Keep the distinction between a syntax answer and an analyzer decision explicit. An adapter can identify which expression a language returns. It cannot infer that a returned value is safe. See [scan design](../../standards/scan-design.md) and [analyzers](../../standards/analyzers.md).

## Alternatives the lead must compare

1. Leave the implementation in place and improve its tests. Prefer this when the apparent duplication expresses genuinely different rules.
2. Extract just one ordinary shared function accepting existing values. Prefer this when no extra syntax question is needed.
3. Add a narrow adapter only when an identified language difference makes the simpler extraction insufficient. Document that difference with a failing example.

If the shared function starts selecting behavior by language name, revisit which fact the reader should supply. If an adapter has to reconstruct a complete analyzer, reconsider sharing that rule.
