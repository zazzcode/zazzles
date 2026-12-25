# Language capabilities and the PHP test

A [language module](README.md) is the existing package responsible for a language. A capability is a question one consumer needs answered. Describe the question, accepted inputs, meaning of the answer, source range, uncertainty and tests before proposing a Go type.

## Existing reference points

| Language | Current reader | What to challenge in the pilot |
| --- | --- | --- |
| Python | [langpy](../../../scan/internal/langpy/operation_function.go) | Local shadowing and a lambda with an expression body |
| JavaScript | [langjs](../../../scan/internal/langjs/operation_function.go) | A named function and an arrow expression with the same role |
| TypeScript | [langjs](../../../scan/internal/langjs/operation_function.go) | A typed wrapper around the expression, with a separate typed fixture |
| PHP | [langphp](../../../scan/internal/langphp/operation_function.go) | A closure, an arrow function and the omitted middle operand in a conditional |

The examples exercise the existing return reader. For the actual pilot, choose a repeated rule that has a real consumer in each reader. Supply an equally concrete matrix for that rule. A missing PHP capability is a reason to rescope the experiment or isolate new behavior in another spec.

## Concrete example for review

| Inert source | Expected distinction |
| --- | --- |
| Python `return lambda x: x` | The returned value is the callable itself. |
| JS `return x => x` | The arrow function is the returned value. |
| TS `return (x: number) => x` | The annotation leaves the same relationship. |
| PHP `return fn($x) => $x;` | The callable is the returned value. |
| Each language passes that callable to a wrapper and returns the wrapper call | The inner callable is an argument. Inferring that the wrapper returns it needs separate evidence. |

For the PHP short conditional, compare a form with a middle operand against one without it. Require the reader to identify the actual operand locations. Reject a design that invents a missing node or asks shared code to recognize PHP tokens.

## Candidate interface, only if necessary

When existing records cannot express a dependency lookup, try this small Go sketch against a direct function call. The names below illustrate a proposal. They are not an exported API.

```go
type declarations struct {
    candidates []analysis.Span
    complete   bool
}

type lookup func(use analysis.Span) declarations
```

A complete empty answer means that the lookup established absence. Several candidates preserve uncertainty. An incomplete answer can include known candidates and still leave an open question. Preserve the existing reason for any limit. Reject this sketch if a consumer would lose binding identity, ordering or the reason for uncertainty. Reuse an existing representation whenever it already answers the question.

**PHP must exercise production code in the first pilot.** A mock, an empty registration or a passing test that never reaches the shared rule is insufficient. Show a positive, a negative and an uncertain case for each language, then demonstrate that a change to the common rule would be caught by the same tests. Keep language-specific grammar tests beside their readers.
