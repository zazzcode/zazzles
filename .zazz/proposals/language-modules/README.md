# Language Modules for Code Scan

**Proposal · 24 December 2026.** Give the decision model the code it needs to judge a specific operation for a specific caller. Keep the Go rules that understand a language together in its module, so a developer can change one rule and test it in one place.

**Owner direction.** Start with [64 shared-code scenarios and separate isolation checks](evaluation.md). Use Python to [demonstrate better evidence selection](evaluation.md#prove-the-improvement-in-python), then check the same requirement in JavaScript and TypeScript. Keep the call-argument pilot ahead of any wider reorganization. This proposal authorizes no rewrite, live model calls or change to Dependency Audit.

## Two calls to the same Python helper

A handler passes two values to the same helper. Each invocation reaches the same database operation.

```python
read(request.args.get('name'))
read(int(request.args.get('shelf')))
```

A request containing both lines and the words `request.args` can still leave the model guessing which value to judge. For each invocation, the question and source together should identify the call site, the argument, its path through the helper, the receiver and the operation. Only the second value goes through `int`. Preserve any checks that apply to that path and make missing evidence visible. The model judges the effect on the operation.

| Read next | Decision it informs |
| --- | --- |
| [Shared code and middleware](shared-code-and-middleware.md) | Which facts must survive from a source line to a caller’s result? Where could Decision 1 help? |
| [Evaluation](evaluation.md) | How will we distinguish missing language support from a shared algorithm, reporting or scoring problem? |
| [Language Adapters](../language-adapters.md) | When does a shared function need a small table of syntax answers? |
| [Python checks](../python-checks.md) | Which existing checks could use those answers, and what needs a separate analyzer? |

## A Node.js scan from start to finish

Suppose a project contains JavaScript and TypeScript handlers, two callers of a shared helper and one callback registered with a server. The proposed pipeline takes these steps.

1. Walk the project once. Record the file inventory, explicit entry if supplied, configuration inputs, exclusions and requested mode.
2. Select the JS/TS module. It resolves the imports, definitions, call sites and callback arguments. Full analysis skips the Python and PHP runners. Route listing currently calls both. Initialization is separate.
3. The module supplies the forms its language uses. A shared reader can ask which expression is a returned value. A module can resolve that expression using its own scope and binding rules. A connector can add evidence about a documented framework convention.
4. The shared engine keeps the two invocations distinct. It keeps eligible registration evidence separate from invocations. It asks an existing family question only when the evidence and policy allow it.
5. The report shows one repair location for the shared helper with each caller’s result. Registering the callback does not place it on either route. If the callback has a finding, show the evidence the scanner actually has.

A mixed project legitimately needs more work. A Python template may contain JavaScript. The Python reader can request analysis of the embedded script and preserve its original source location without starting a second repository walk.

## Where the parts fit

```text
Project inventory + requested mode + entry
                  |
           pipeline selection
                  |
       +----------+----------+
       |          |          |
     JS/TS      Python      PHP       only selected modules run
       |          |          |
       +----------+----------+
                  |
    common evidence and recorded gaps
                  |
    analyzer policy and eligible questions
                  |
    per-caller results, shared cards and exports
```

A **Language Module** is an existing language package with a tested set of capabilities. Its analysis and route functions are runners. A **Language Adapter** is a smaller component inside that module. It answers the syntax questions of one shared function. A module can contain several adapters. There is no new plugin loader, package hierarchy or extra pass over the source.

| Owner | Responsibility | Where this belongs today |
| --- | --- | --- |
| Pipeline | Inventory, mode, selection, worker limits, deterministic assembly and reasons for exclusions | [pipeline](../../../scan/internal/pipeline/pipeline.go) |
| Language Module | Parse its inputs, resolve names and imports, follow language-specific calls and bindings, expose analysis and route functions | [langjs](../../../scan/internal/langjs), [langpy](../../../scan/internal/langpy), [langphp](../../../scan/internal/langphp) |
| Language Adapter | Read a particular grammar form for a shared function. Return the answer or say what could not be read. | [Existing tables and proposed tests](../language-adapters.md#this-pattern-is-in-the-code-today) |
| Connector | Add a documented library or framework fact when general evidence is insufficient. Keep names and versions local. | [General detection standard](../../standards/general-detection.md) |
| Shared engine | Define a fact, collect comparable evidence within bounds, preserve caller context, apply analyzer policy and decide what is shown | [Code Scan architecture](../../architecture/README.md) |

A shared function can ask a Language Adapter for a syntax answer. Each language can reach that answer differently. The meaning of the fact and the required evidence stay the same. Keep framework names, confidence thresholds and suppression decisions out of syntax adapters.

## Keep each language rule in one place

Write language-specific behavior directly in Go. A Language Module can own an algorithm as well as syntax tables. Give each behavior a clear owner and focused tests. Start with the existing reader for that responsibility. Split readers when their responsibilities differ, and reuse a reader wherever the same rule applies.

For example, a Python handler can import a different `read` from the one imported at the top of the file. The Python scope reader should identify the declaration that binds the name at this call site. The argument reader uses that answer to associate values with parameters. Both readers can preserve uncertainty. If the binding is ambiguous, keep the possible sources and the limitation.

The shared code uses these facts to keep invocations distinct and assemble the evidence for each question. A change to Python import semantics should have one home in `langpy`. The pipeline, request builder and report writer should never have to resolve the import themselves. When several languages need the same missing fact, define its meaning once and test how each module supplies it. Keep framework conventions in their connectors.

## What a module delivers

For each supported entry and form, test four obligations.

1. For each followed operation supply the definition, invocation, input, caller, controls and source locations.
2. For an observed outside value entering an unread call, account for the location and reason. Begin with a test-only count. Saving or displaying new gaps needs a separate contract.
3. Preserve handover evidence where the entry and registration contracts provide it. A handed-over function can itself be a recorded entry. Its registration assigns no route.
4. Identify unsupported forms, unread files and work limits within the declared scope. A missing record cannot establish that everything was read.

Use equivalent small programs to compare neutral answers across languages. A supported capability needs positive, negative and unclear examples. List each unimplemented capability separately from forms that the language lacks and instances the reader could not read. A known gap counts against coverage.

## Which work runs

Keep one executable and the fixed pipeline slots. [Inventory.Runners](../../../scan/internal/parse/inventory.go) already selects analysis. [Routes](../../../scan/internal/pipeline/routes.go) calls every reader. Reuse inventory facts for safe route exclusions. Add no module type or applicability registry until a second need is measured.

| Input | Behavior to preserve | Check before narrowing work |
| --- | --- | --- |
| JS or TS only | Only JS/TS full analysis runs | Measure route calls separately from package initialization |
| Python or PHP only | Full analysis includes the JS/TS base report, even without JS source | Keep the empty base, limitations, manifest and coverage comparison |
| Explicit registration file | Only its runner is selected | Preserve dependencies and any embedded work |
| Mixed tree | Stable JS/TS, Python, PHP assembly and error order | Preserve worker limits, IDs, exclusions and results |
| Embedded scripts | Python can invoke the JS reader inside its own run | Check source spans and duplicate reads. PHP has no equivalent delegation today |
| Configuration or no source | An empty full scan still has a valid base. PHP consumes the project configuration and deployment lists when selected | Preserve configuration-defined routes and gaps even without PHP source. Cross-project deployment detection belongs to [S11](../../specifications/scan/detection-parity/standalone-fixes.md) |

The [Scan validator](../../../scan/internal/report/run_inputs.go#L495-L505), [Agent validator](../../../agent/internal/codescan/wire_scope.go#L161-L186) and [coverage policy](../../../agent/internal/codescan/coverage_policy.go#L52-L85) depend on this runner contract.
Route mode has its own inputs. A Composer manifest and [route YAML](../../../scan/internal/langphp/symfony_routes.go#L33-L93) can yield a route and a missing-controller gap even when no PHP file exists. A filter based only on source extensions could lose them.

The [review](https://github.com/zazzcode/zazzles/pull/627#issuecomment-8039895712) measured about 0.26 ms and 0.7 MB for Python and PHP initialization together on one machine. Leave initialization alone. Evaluate binary separation only if a distribution requirement emerges.

## Sequence and limits

**Goal of the first new check.** Find weaknesses caused by options given to a call or left out. A library call may create a registered value, receive request data, or set a response value. [Contract 10](../../specifications/report-shared-code-middleware/10-call-options.md) defines the exact three places. Go names no library or option.

1. Measure callers, controls, handovers and isolation first. Compare missing capabilities separately. Trace missing evidence through to the recorded question. The programs locate gaps. They do not decide whether to build the pilot.
2. Prepare [adapter steps 1–4](../language-adapters.md#how-to-get-there). Explain the three unused PHP bindings. Check the existing producers without rewriting them. A small route selection change can proceed separately if it preserves all evidence. Use the Python example and JS/TS comparison to test evidence selection and ownership. Measure unread calls before proposing any new output.
3. Check the [series prerequisites](../../specifications/report-shared-code-middleware/README.md#pull-requests), including [issue 328](https://github.com/zazzcode/zazzles/issues/328). Planning 10a before a wider refactor leaves the order relative to step 13 to the owner.
4. **10a** tests one shared collector and small syntax adapters in all three packages. First count against the hand inventory, volume, size and time limits. Stop on a failed gate. Only after a pass save whole calls and argument definitions under a new rule with both readers. No new finding, page change or request.
5. **10b** asks Gemini Decision 1 a closed question about each saved call. Only an eligible complete input path can give a Confirmed vulnerability. Review and Poor practice remain distinct. The separate paid test needs owner approval and has a proposed ceiling of 250 requests. Choose an unused Python application before judging generalization.
6. Compare the pilot with its parent. Require measured evidence before reorganizing the packages. A new analyzer for a missing check and a repair to caller discovery solve different problems.

**Dependency Audit stays independent.** Its [usage hints](../../../docs/audit/guides/recommendations.md#usage-scan) cannot establish reachability or dismiss an advisory. Share import examples first. Preserve the [standalone standard-library build](../../architecture/sca-design.md) without Scan or Agent imports.

The [proposal index](../proposals.imdex.md) tracks the decision. The [existing architecture](../../architecture/README.md) and [shared-code contracts](../../specifications/report-shared-code-middleware/README.md) govern current behavior.
