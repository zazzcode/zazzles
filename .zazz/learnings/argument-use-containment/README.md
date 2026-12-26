# Sharing a rule across language readers

**Keep one owner for the byte comparison. Keep syntax with the reader.** In the [containment trial](../../evaluation/argument-use-containment.md), a boundary change fell from three edits to one while a PHP-only change still took one. That supports one small function. The trial leaves the organization of other analyzers open.

| Design | Decision | Reason |
| --- | --- | --- |
| Local copies in Python, JS including TS, and PHP | Replace | Each reader asked the same question about two byte ranges. A fix had to reach all three. |
| [Shared function](../../../scan/internal/parse/value_uses.go) on sorted spans | Keep for this rule | All four languages detected a wrong boundary. No new traversal or callback. |
| Shared index with a receiver-name callback | Defer | It removed eight more control sites and guaranteed ordering. Neither rehearsed change saved another edit. The interface returned three maps and required each reader to supply a name splitter. |

## A small case that distinguishes the designs

A reader records an inline function or a reference to a named function as a use. When it later sees the enclosing argument, counting it again as an unresolved value would inflate the registration object's totals.

```js
function keep(x) { return x }
const bus = make()
bus.use(x => x, keep)
```

The JS reader can collect the named reference before the arrow even though the arrow comes first in the file. A binary search on that collection order misses both uses. The [order test](../../../scan/internal/langjs/argument_use_test.go) expects both source ranges and zero extra values. The other reader cases passed when we removed sorting. This one failed in both JS and TS. The application comparison caught the same mistake in two applications.

The ordering problem makes the shared index attractive. Its cost comes from a different decision in the same loop. Readers also collect receiver names there. Python splits at a dot. JS also handles brackets and calls. PHP keeps the dollar sign in `$bus->routes`. Moving the whole loop therefore couples the index to three naming rules. Revisit this if a real task requires changing how readers group or order spans.

PHP provides another boundary. In `$bus->attach(...$options)` the reader examines the inner expression to test for a literal but records the original argument including the ellipsis. A shared normalizer would change the location. [The PHP test](../../../scan/internal/langphp/argument_use_test.go) guards that choice.

## A review checklist for the next language

These are prompts for a design review. The [package map](../../standards/code-structure.md#1-package-layout) and [one rule for every language](../../standards/scan-design.md#one-rule-for-every-language) describe the existing boundaries.

1. **Trace one operation.** Name the reader that selects syntax, the code that applies the shared rule and the consumer that uses the result. An engineer should be able to follow the path without searching every language.
2. **Write down the input contract.** For containment, the reader selects the argument, the file and the start-sorted spans. The shared function decides only whether a span fits. Preserve unknown values and unread files. A false result says nothing about code the reader never saw.
3. **Test agreement and disagreement.** Use the same positive, negative and unknown expectations in every reader. Include one case specific to the new grammar. Change a bound, drop the sort and mix files in disposable tests. Check that the relevant case fails.
4. **Rehearse two changes.** A shared correction should take one edit. A syntax correction should stay in its reader. If adding a language forces edits in unrelated readers, trace which fact is missing or which package owns two responsibilities.
5. **Challenge each new interface.** Start with the existing types. A language switch in a shared decision, a callback used by one caller or a map converted straight back into another map merits a closer look. Keep an abstraction when an actual second consumer or a measured change justifies it.

## Evidence and limits

The [comparison](../../evaluation/argument-use-containment.md#application-reconciliation) used three runs per design. The four source applications were known during development. The inputs included archived entry scope and assessments. PHP exercised only five application queries. No new model judgments ran. The separate synthetic programs exercised fresh report production. These results measure maintenance and compatibility within that scope. They cannot predict how much of a fifth language will be shareable.

On 25 December 2026 [baseline review](https://github.com/zazzcode/zazzles/pull/648#issuecomment-8061682212) caught missing records after enrichment. [Verification](https://github.com/zazzcode/zazzles/pull/648#issuecomment-8061772445) confirmed both snapshots. [First](https://github.com/zazzcode/zazzles/pull/649#issuecomment-8062072854) and [second](https://github.com/zazzcode/zazzles/pull/649#issuecomment-8062144418) independent reviews supported the direct function. The [ordering experiment](https://github.com/zazzcode/zazzles/pull/649#issuecomment-8062148787) then exposed the gap in the original reader tests.
