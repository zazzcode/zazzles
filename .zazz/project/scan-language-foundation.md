# Adding languages to Code Scan

A selected runner must describe the same files in the saved run and in its registration listing. Today these names can drift even when the right code runs. Start by making them agree. Then prove each new ability at its consumer.

## Delivery order

| Work and branch | Base | Estimated counted files | Prerequisite and independent check |
|---|---|---:|---|
| [Organize the runners](../specifications/scan/runner-ownership.md) · `scan-language-foundation` | `stage` | 6–12 | [Argument containment](../learnings/argument-use-containment/README.md) retained. Existing reports and requests stay identical. |
| Java reader · `scan-java-reader` | Reviewed runner branch if needed, otherwise `stage` | 12–32 | Prove the grammar offline first. Show a useful operation, accurate coverage and agreement between Scan and Agent. |
| Python context tests · `scan-python-context-tests` | `stage` | 3–6 | After runner review, check exact associations in both creation orders. Changes to Python behavior belong to the reader work. |
| Language guidance · `scan-language-standards` | `stage` | 3–5 | Use the runner comparison and Java experiment to check the existing structure, testing and analyzer rules. |

The first change stands alone. Keep each later contract with its change. Follow the [slice rules](../standards/pr-slices.md#plan-the-slices-before-implementation). Only the Java change may extend saved scope. Back out its writer and readers together before reverting any parent. Each sibling leaves the runtime as it found it.

## Where a change belongs

- The inventory selects languages. The pipeline owns scheduling, names and error order. Shared assembly combines neutral reports. Each language reads its own syntax. Keep [the direct containment function](../../scan/internal/parse/value_uses.go) and add no general adapter until two callers show what needs to differ.
- For Java, first try a pinned grammar with the shared return helper. Distinguish a returned lambda from one passed to another call. Check malformed input, UTF-8 spans, licensing and build cost. Keep this trial private unless a caller needs it. Recognizing a filename alone says nothing about executable modes or enabled checks.
- Before activating a Java runner, cover explicit selection, the JS/TS base of full runs, ordered merging after PHP, unsupported and unselected files, worker equivalence and [both saved readers](../architecture/saved-results.md#the-two-readers). Preserve the meaning of old exclusions and fallback or change versions together. Document precisely what a Java user can run.
- For Python, compare a direct call with a renamed import. Keep two callers and a confusable definition apart. Measure distinct route, definition, parameter and value associations, including fixed inputs, ambiguity, cycles and import bounds. A swap at equal totals must fail. Report missing support separately from regression tests.

## Evidence and ownership

Use [the comparison protocol](../proposals/language-module-hybrid-architecture/evaluation.md) with saved evidence and inert fixtures. The Java inventory covers 716 tracked Java files in WebGoat-test at `06a8609b3`, 2,767 in BenchmarkJava-test at `86d670ff5` and 232 in VulnerableApp-test at `694994d26`. These counts describe layout only. No application build or execution is required.

Keep [symbol lookup and Python repairs](https://github.com/zazzcode/zazzles/pull/647), [access](https://github.com/zazzcode/zazzles/pull/646), [sensitive fields](https://github.com/zazzcode/zazzles/pull/650) and [invocation source selection](https://github.com/zazzcode/zazzles/pull/643) with their existing owners. Recheck the branch tips before touching a shared file. Keep the original Capital controls with that work. Report a reachable definition, a recorded operation and a judged outcome separately.
