# How to test the Language Modules proposal

[Architecture](README.md) · [Shared code and middleware](shared-code-and-middleware.md)

**The first implementation is a test suite.** Compare two independent sets of synthetic programs on unchanged scanner code. Report where the first fact went missing. The study can finish with reproducible failures. Those failures guide the next decision.

## Read the evidence first

Read the [previous attempts](../../learnings/tried-and-dropped.md), [shared-code research](../../learnings/report-shared-code-middleware/README.md), [general detection experiments](../../learnings/detection-generalization/README.md) and [held-back findings](../../learnings/held-back-findings/README.md). Record which prior result motivates each assertion, its limits and what evidence could change the conclusion. Compare the [adapter proposal](../language-adapters.md) with the [existing reporting contracts](../../specifications/report-shared-code-middleware/README.md).

## Six pairs in four languages

Two authors each develop three pairs independently. Each pair has two contrasting programs in each of JavaScript, TypeScript, Python and PHP. That gives **24 programs per author, 12 per language and 48 total**. JS and TS share a module, so the four columns exercise three implementations. Use native TypeScript syntax. Change one material fact in each pair and use operations the scanner already recognizes.

| Set | Pair | What changes between the two programs | What to check |
| --- | --- | --- | --- |
| A | 1. Caller identity | Two distinct entries call the helper, then one entry calls twice | Only distinct followed entries count toward a shared card |
| A | 2. Definition identity | Two aliases of one definition, then two definitions with equal names in separate files | Preserve the first group and keep the second separate |
| A | 3. Call or registration | Two calls, then one call and one handover | A handover supplies no second caller or invented route |
| B | 1. Control scope | Move a control from the first caller to the second | Its evidence follows the correct caller |
| B | 2. Operation coverage | One caller reaches the second operation, then both do | Each operation has the right caller results, including absence |
| B | 3. Returned values | Reverse which member each caller selects from the return of a helper inside the common function | Retain the right input and binding at the common operation |

1. Pin the product revision, offline runner, environment and result format. Each author writes an expected table from source before execution. Include entry, definition, call or handover, operation, control, expected result or absence and supporting locations.
2. Freeze sources and expectations independently. Exchange manifest digests and counts. Each author runs their own 24 before seeing the other results. Keep unsupported cases in the denominator and mark the limitation.
3. Exchange both sets and verify the digests. Each author reruns all 48 on the same test revision. Preserve disagreements and any corrected expectations alongside the originals. The two observations of a program still count as one case. Once exchanged, these programs no longer qualify as unseen.
4. Publish a six-row, four-column comparison. Each cell identifies both members and the first difference from expectation. Report both authors’ results, unresolved disagreements and totals out of 12 per language. Keep diagnostics reproducible without turning a known defect into the expected answer.

## What to score

- **Discovery.** Compare the manually identified calls, definitions and handovers with the recorded ones. Count missing and invented relationships separately.
- **Analysis.** Compare the input, invocation, operation and controls. Distinguish a missing analyzer, a missing syntax fact and missing context. A harmless request and a false confirmation are different measurements.
- **Presentation.** Derive expected groups a second time using only the relationships the scanner actually recorded. Check false merges, splits, duplicate callers, wrong results and missing rows. Compare saved and computed cards. Check each report format and the repair reader against the fields it promises.
- **Stability.** Repeat on identical inputs with different enumeration order. Check IDs, caller order and evidence. Record fixture or harness errors separately from product failures.

Keep the [written-ways test](../../../scan/internal/judge/written_ways_test.go) and existing [shared-code tests](../../../scan/cli/shared_code_test.go) as separate baselines. A pass against a saved gap list can coexist with missing cases. Do not update those lists during measurement. Do not run application code or contact a model.

## A separate check for module isolation

A correct card does not reveal whether the scanner invoked unrelated readers. Measure selection, calls, startup and outputs independently using the [pipeline tests](../../../scan/internal/pipeline/pipeline_test.go) and [route fixtures](../../../scan/internal/pipeline/routes_test.go). These probes are outside the 48.

| Probe | Record | What would block a change |
| --- | --- | --- |
| JS/TS only, Python only, PHP only | Selected modules and actual calls in full analysis and route listing | Missing report setup, changed findings, unexpected readers or routes |
| Mixed tree and explicit entry | Inventory walks, entry scope, module order and dependency reads | Broader scan scope, lost dependencies or unstable results |
| Embedded scripts and configuration-only projects | Source locations and configuration coverage | A skipped script, a duplicated repository walk or missing settings |
| Fresh process per mode | Package initialization, startup time and memory, with identical inputs | A proposed optimization lacks a measurable gain or changes results |

For a concrete baseline, run the pipeline’s Express fixture through the existing recording stages for full analysis. Run `TestExpressLoginGolden` separately with Go coverage of `langpy` and `langphp`. Compare hits in their route functions with package initializers. At `d0745a4c2`, the full analysis invoked only the JS/TS runner. The route test entered both other route readers. Both processes also initialized language-specific tables. This observation on one fixture says nothing about cost or whether another language parsed the JS files.

## How results guide the decision

| First difference | Smallest change to consider |
| --- | --- |
| A definition is wrong in one language | Inspect that module’s resolution and binding rules |
| One neutral question needs different grammar forms | Reuse an adapter or justify a new one with language examples |
| Equivalent evidence is mishandled across languages | Repair the shared consumer and preserve the language outputs |
| Correct records produce a wrong caller table | Inspect grouping or the saved-result reader |
| A caller key disagrees with a correct operation location | Report the evaluation mismatch separately |
| Evidence is complete but interpreting the operation is difficult | Propose the bounded offline comparison in [the middleware study](shared-code-and-middleware.md#where-a-decision-model-might-help) |
| Correct output requires unrelated module work | Separate shared setup and test a common selection plan |
| No repeated gap or measurable cost | Keep the current structure and document remaining uncertainty |

For each recommendation, cite cases, an alternative explanation, cost, risk and a counterexample. Preserve disagreements between reviewers. Choose the next change by demonstrated impact. Keep the [Python roadmap](../python-checks.md) separate from these totals. Missing check families need their own evidence.
