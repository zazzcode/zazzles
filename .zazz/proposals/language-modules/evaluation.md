# How to test the Language Modules proposal

[Architecture](README.md) · [Shared code and middleware](shared-code-and-middleware.md)

**The first implementation is a test suite.** Compare two independent sets of synthetic programs on unchanged scanner code. Report where the first fact went missing. The study can finish with reproducible failures. Those failures guide the next decision.

## Prove the improvement in Python

Start with [the two Python calls](README.md#two-calls-to-the-same-python-helper). Write the expected caller, argument, conversion, control, helper, receiver and operation locations from the source before inspecting the output. Capture what the scheduler actually sends with an offline recording transport. Account for any invocation that gets no question, including the reason. A report can improve while every request stays identical.

| Case | What a reviewer must be able to establish from the question and supplied code |
| --- | --- |
| Two handlers each call the helper once | Each assessment uses the matching handler and its own input. |
| One handler calls twice | Both invocations are accounted for. The conversion applies only to `shelf`. |
| Reverse the two lines | The conversion follows the value when its position changes. |
| An input is converted before the call | The relevant assignment and its link to the argument survive. |
| A local import shadows a module import | The evidence identifies the declaration used at the call, or preserves the ambiguity without discarding a possible input. |

Keep new controls separate from the 64 originals. Compare the answerable facts before and after the change. Identify the first loss at discovery, binding, evidence assembly or scheduling. Count missed and misattributed invocations, irrelevant excerpts, duplicate questions and bytes. A different ID, shorter prompt or additional send alone cannot demonstrate improvement. Offline inspection measures the evidence provided. Measuring model accuracy requires a separate authorized evaluation.

**Check maintainability in the same experiment.** Show where the Python rule is implemented and tested. Try a second binding case. Can the same reader handle it without adding Python rules to other readers or shared code? Compare with a simpler shared correction. If shared logic alone solves the problem, credit that change and leave the value of a language-specific solution open.

**Confirm transfer in JavaScript and TypeScript.** Apply the same caller and conversion checks with `Number` and typed inputs. Report results separately. JS and TS share a module, so the two grammars give one additional implementation. State what the shared code reused unchanged and what each language supplied. A future Java module would independently test the cost of adding a new language.

## Read the evidence first

Read the [previous attempts](../../learnings/tried-and-dropped.md), [shared-code research](../../learnings/report-shared-code-middleware/README.md), [general detection experiments](../../learnings/detection-generalization/README.md) and [held-back findings](../../learnings/held-back-findings/README.md). Record which prior result motivates each assertion, its limits and what evidence could change the conclusion. Compare the [adapter proposal](../language-adapters.md) with the [existing reporting contracts](../../specifications/report-shared-code-middleware/README.md).

## Eight pairs in four languages

Two authors each develop four pairs independently. Each pair has two contrasting programs in each of JavaScript, TypeScript, Python and PHP. That gives **32 programs per author, 16 per language and 64 total**. JS and TS share a module, so the four columns exercise three implementations. Use native TypeScript syntax. Change one material fact in each pair and use operations the scanner already recognizes.

| Set | Pair | What changes between the two programs | What to check |
| --- | --- | --- | --- |
| A | 1. Caller identity | Two distinct entries call the helper, then one entry calls twice | Distinguish both invocations in decision evidence. Only distinct followed entries count toward a shared card |
| A | 2. Definition identity | Two aliases of one definition, then two definitions with equal names in separate files | Preserve the first group and keep the second separate |
| A | 3. Call or registration | Two route callers, then both plus a handover | Keep both callers. Check the function entry, handover evidence and any eligible saved row separately. Never invent a route |
| A | 4. Unread call | A third direct call becomes a runtime-selected call | Separate proven reach, proven non-reach and unresolved dispatch. Count missing diagnostics |
| B | 1. Control scope | Move an external control between callers, including a decorator or default parameter in Python | Its evidence follows the correct caller |
| B | 2. Operation coverage | One caller reaches the second operation, then both do | Each operation has the right caller results, including absence |
| B | 3. Returned values | Reverse which member each caller selects from the return of a helper inside the common function | Retain the right input and binding at the common operation |
| B | 4. Partial control | A check covers all paths, then only one | Keep the uncovered path distinct. Never clear the claim on partial coverage |

Report the original A1–A3 and B1–B3 as a 48-program core with the revised assertions. Show A4 and B4 as a 16-program extension.

1. Pin the product revision, offline runner, environment and result format. Each author writes an expected table from source before execution. Include entry, definition, call or handover, operation, control, expected result or absence and supporting locations.
2. Freeze sources and expectations independently. Exchange manifest digests and counts. Each author runs their own 32 before seeing the other results. Keep unsupported cases in the denominator and mark the limitation.
3. Exchange both sets and verify the digests. Each author reruns all 64 on the same test revision. Preserve disagreements and any corrected expectations alongside the originals. The two observations of a program still count as one case. Once exchanged, these programs no longer qualify as unseen.
4. Publish an eight-row, four-column comparison. Each cell identifies both members and every difference from expectation, marking the first. Report both authors’ results, unresolved disagreements and totals out of 16 per language. Keep diagnostics reproducible without turning a known defect into the expected answer.

## What to score

- **Discovery.** Compare the manually identified calls, definitions and handovers with the recorded ones. Count missing and invented relationships separately.
- **Analysis.** Compare the input, invocation, operation and controls. Distinguish a missing analyzer, a missing syntax fact and missing context. First prove that swapping two callers’ controls and outcomes with identical totals fails the comparison. A harmless request and a false confirmation are different measurements.
- **Decision input.** Match each eligible invocation to the recorded question and supplied source. Check omissions and duplicates even when the saved relationships are correct. Use the [Python comparison](#prove-the-improvement-in-python).
- **Presentation.** Derive expected groups a second time using only the relationships the scanner actually recorded. Check false merges, splits, duplicate callers, wrong results and missing rows. Compare saved and computed cards. Check each report format and the repair reader against the fields it promises.
- **Stability.** Validate a full bundle through `--validate-run`, Agent import and coverage comparison. Repeat on identical inputs with different enumeration order. Check IDs, caller order and evidence. Record fixture or harness errors separately from product failures.

Keep the [written-ways test](../../../scan/internal/judge/written_ways_test.go) and existing [shared-code tests](../../../scan/cli/shared_code_test.go) as separate baselines. A pass against a saved gap list can coexist with missing cases. Do not update those lists during measurement. Do not run application code or contact a model.

## A separate check for module isolation

A correct card does not reveal whether the scanner invoked unrelated readers. Measure selection, calls, startup and outputs independently using the [pipeline tests](../../../scan/internal/pipeline/pipeline_test.go) and [route fixtures](../../../scan/internal/pipeline/routes_test.go). These probes are outside the 64.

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
| A reader has no relevant inputs for this mode | Test a narrow exclusion against source and configuration inputs |
| No repeated gap or measurable cost | Keep the current structure and document remaining uncertainty |

For each failing cell the other author writes one fresh variant without inspecting the implementation of that form. Count a repeated gap only if it loses the same fact. Keep these variants outside the 64. Investigate the language reader first for one implementation, or the shared contract for two or more. Verify the cause at the boundary. JS and TS share a reader.

Rank a wrong Protected above silent loss, then a visible gap. Report per-language silent losses, request count and bytes, every lost fact, false merges and splits, limits and unresolved disagreements. Any lost existing detection or transferred protection blocks a change, regardless of totals. Compare time, peak memory and size under [the performance contract](../../specifications/report-shared-code-middleware/00-performance.md).

Rank repeated gaps alongside [known misses by cause](../../evaluation/code-scan-runs-20261223.md#why-226-known-weaknesses-are-missed). The panel uses recognized operations and cannot reveal the 161 missing-check cases among 226 misses. Keep the [Python roadmap](../python-checks.md) separate from test scores. For each proposed repair cite cases, competing explanations, benefit, cost, risk and a counterexample. Reconsider the approach when a third review finds another form of the same problem.
