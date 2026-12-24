# Language Modules for Code Scan

**Proposal · 24 December 2026.** Give each supported language a clear place to handle its own syntax and execution semantics. Let one pipeline select the work a project needs. Keep the meaning of evidence, the security decision and the report consistent across languages.

**First decision.** Start with the [48 shared-code scenarios and separate isolation checks](evaluation.md). Use the results to choose the smallest useful change. This proposal changes no scanner behavior. It does not authorize a rewrite, model calls or a change to Dependency Audit.

| Read next | Decision it informs |
| --- | --- |
| [Shared code and middleware](shared-code-and-middleware.md) | Which facts must survive from a source line to a caller’s result? Where could Decision 1 help? |
| [Evaluation](evaluation.md) | How will we distinguish missing language support from a shared algorithm, reporting or scoring problem? |
| [Language Adapters](../language-adapters.md) | When does a shared function need a small table of syntax answers? |
| [Python checks](../python-checks.md) | Which existing checks could use those answers, and what needs a separate analyzer? |

## A Node.js scan from start to finish

Suppose a project contains JavaScript and TypeScript handlers, two callers of a shared helper and one callback registered with a server. The proposed pipeline takes these steps.

1. Walk the project once. Record the file inventory, explicit entry if supplied, configuration inputs, exclusions and requested mode.
2. Select the JS/TS module. It resolves the imports, definitions, call sites and callback arguments. Python and PHP do no analysis, route discovery or language-specific setup for this project.
3. The module supplies the forms its language uses. A shared reader can ask which expression is a returned value. A module can resolve that expression using its own scope and binding rules. A connector can add evidence about a documented framework convention.
4. The shared engine keeps the two invocations distinct. It records the registration line separately. It asks an existing family question only when the evidence and policy allow it.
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

A **Language Module** is the unit the pipeline selects. Initially each module is implemented by an existing language package. A **Language Adapter** is a smaller component inside that module. It answers the syntax questions of one shared function. A module can contain several adapters. There is no new plugin loader, package hierarchy or extra pass over the source.

| Owner | Responsibility | Where this belongs today |
| --- | --- | --- |
| Pipeline | Inventory, mode, selection, worker limits, deterministic assembly and reasons for exclusions | [pipeline](../../../scan/internal/pipeline/pipeline.go) |
| Language Module | Parse its inputs, resolve names and imports, follow language-specific calls and bindings, expose analysis and route functions | [langjs](../../../scan/internal/langjs), [langpy](../../../scan/internal/langpy), [langphp](../../../scan/internal/langphp) |
| Language Adapter | Read a particular grammar form for a shared function. Return the answer or say what could not be read. | [Existing tables and proposed tests](../language-adapters.md#this-pattern-is-in-the-code-today) |
| Connector | Add a documented library or framework fact when general evidence is insufficient. Keep names and versions local. | [General detection standard](../../standards/general-detection.md) |
| Shared engine | Define a fact, collect comparable evidence within bounds, preserve caller context, apply analyzer policy and decide what is shown | [Code Scan architecture](../../architecture/README.md) |

A Python-specific algorithm is appropriate when Python determines the meaning of a binding. Put it in the Python module. If the shared engine needs one syntax answer, expose that answer through an adapter. A second grammar may support the same fact by a different algorithm. Both answers need the same meaning and evidence. A framework name, a confidence threshold and a decision to suppress a record have no place in a syntax adapter.

## How the pipeline would choose work

Today [Inventory.Runners](../../../scan/internal/parse/inventory.go) uses a Go switch for explicit entries. Full scans always invoke the JS/TS runner because it owns the base report. The [analysis pipeline](../../../scan/internal/pipeline/pipeline.go) checks the selected slots. [Route listing](../../../scan/internal/pipeline/routes.go) calls all three readers. The adapter proposal leaves that scheduling behavior intact.

The first design to test is a small extension of the existing fixed runner slots. Associate each module’s analysis and route functions with one applicability decision. Build a plan once for the requested mode. The following is illustrative Go, with abbreviated types.

```go
type module struct {
    applies func(scope) bool
    analyze runFunc
    routes  routeFunc
}

for _, m := range modules {
    if m.applies(request) {
        selected = append(selected, m)
    }
}
```

The pipeline owns the ordered list and calls the selected function for the requested mode. The module owns the facts that make its capabilities applicable. Existing inventory checks may suffice. Add a callback only when the selection needs more information than a language flag. Keep the current worker cap, merge order and deterministic error order. Adapters do not register themselves or select runners.

| Input | Proposed selection | Evidence to preserve |
| --- | --- | --- |
| Node.js with JS or TS only | JS/TS for analysis and routes | No Python or PHP reader calls or eager language tables |
| Python only or PHP only | Corresponding module, with shared setup outside JS/TS | The same base report, settings, exclusions and findings |
| Explicit entry in a mixed tree | Entry’s module and any proven embedded work within scope | Needed dependencies remain visible without widening the entry scan |
| Multiple languages | Relevant modules in stable order | One inventory, stable IDs, file ownership and independent results |
| Embedded scripts | Host module requests the relevant script reader for the source span | Original location, no duplicate whole-project scan |
| Configuration only, unsupported files or incomplete inventory | Preserve applicable configuration readers and coverage limits | An empty selection cannot silently mean full coverage |

**Three levels of isolation need separate tests.** A package can be compiled into the binary, initialize lookup tables at startup and still skip its analysis runner. First verify dispatch for analysis and route listing. Next measure and defer avoidable startup work in unselected modules. Keep one executable by default. If excluding unrelated package code from the binary becomes a requirement, evaluate separate builds, transitive imports and mixed-project support as a separate decision.

## Sequence and limits

1. **Measure first.** Record the failures, including examples that already work. Keep the existing implementation as the baseline. A defect in grouping or answer-key attribution can be addressed without a new adapter.
2. **Separate scheduling from detection.** If isolated execution is warranted, first characterize base-report ownership and configuration-only behavior. Move common setup to a shared owner before removing any runner dependency. Compare reports, routes, gaps and prospective request bytes from identical inputs. Revert a selection change that loses evidence.
3. **Choose one missing fact.** Try the [existing adapter tables](../language-adapters.md#how-to-get-there) first. A new table needs the [adapter justification](../language-adapters.md#the-test-is-an-adapter-needed) and matched examples. Compare the proposed call-argument work with the strongest measured gap. Avoid moving unrelated producers.
4. **Review the next decision.** Keep a change only if its mechanism explains the observed differences and the controls still pass. If each review finds another spelling of the same defect, revisit the question under the [design principles](../../standards/design-principles.md). Treat file moves and unrelated cleanup as separate work.

**Dependency Audit stays independent.** Its [usage scan](../../../docs/audit/guides/recommendations.md#usage-scan) looks for references to dependencies across code, scripts and configuration. A literal module name and its location might support shared test examples. A reference cannot establish reachability, and missing references cannot dismiss an advisory. The [Audit design](../../architecture/sca-design.md) requires a standalone standard-library build with CGO disabled and no imports from Scan or Agent. Reuse the pattern or test cases first. A separate Audit study would need to show a common fact and equivalent semantics before sharing implementation.

The [proposal index](../proposals.imdex.md) tracks the decision. The [existing architecture](../../architecture/README.md) and [shared-code contracts](../../specifications/report-shared-code-middleware/README.md) continue to govern current behavior.
