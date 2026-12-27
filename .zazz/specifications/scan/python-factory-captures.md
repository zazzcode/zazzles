# Python factory captures that can change

[Issue 745](https://github.com/zazzcode/zazzles/issues/745) covers one repair in `scan/internal/langpy`. A function body reads a captured name when it runs. The value at registration can already be stale or it can change later. Use lexical bindings and the existing dynamic-write index to keep uncertain values out of closure constants. Keep path discovery separate.
The existing `analysis.EntryPoint`, gaps and `analysis.CandidateUse` records go to `parse` unchanged in shape. No new provider, analyzer or judgment rule.

## Acceptance

1. A second write after a decorator or an unread write before it, including to a parameter or in another iteration, leaves no encoded template claim from an earlier text. Keep the unresolved value and its gap.
2. Check rebinding in the module too, including `global`, a loop, `with`, a pattern, `:=` and a write through `globals()`, before a call passes a name as an argument, including through a wrapper.
3. Preserve a stable literal, an independently passed raw template, a scalar copied before its source changes, and a last direct assignment to raw text. Retain generated paths when a captured value is uncertain.

## Verification

One PR against `stage`, estimated 5 counted files. Use synthetic programs based on the issue in `TestPythonFactoryCapture`.
Reproduce the failure first, then run the regression under the race detector, the Python package suite, vet and documentation checks.
Keep [caller evidence](../../architecture/common-entry-dispatch.md#the-records) separate and follow the [testing rules](../../standards/testing.md).

## Implementation and review change log

Pass 1 added a repeated loop write, an independent copy and a wrapper lookup. Check each read at its own point in the function and allow for another iteration after the decorator.

Pass 2 covers a prior iteration, an indirect nonlocal write, an unrelated namespace key and selection of one independent literal. The namespace index keeps track of literal keys as well as unrestricted calls. This brings the implementation to ten counted files.
