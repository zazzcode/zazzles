# How to evaluate Hybrid Architecture

A structural change has two obligations. Preserve observable behavior and make equivalent rules cheaper to maintain. Evaluate accuracy separately. Keep the [testing standard](../../standards/testing.md) and the [saved results contract](../../architecture/saved-results.md) in force.

## Real-application baseline

Before production edits, freeze a comparison set of authorized real application revisions covering Python, JavaScript, TypeScript and PHP. Record any missing coverage explicitly. Use existing comparable saved outputs where available. Include Capital in the coordination record with Fable. Keep application source and private reports out of the proposal. Use offline, repeatable comparisons. No application execution or live model calls are required by this proposal.

1. Pin the exact `stage` commit, PR base and head, each application revision, inputs, toolchain, configuration, exclusions and output schema. Record the evidence version and whether assessments are present. Require identical conditions for a pair.
2. Establish repeatability on the base first. List any varying fields, explain why each is incidental and preserve the originals. Keep IDs, source locations, ordering where contractual, evidence and statuses in scope. If the base is unstable, resolve that before claiming parity.
3. Compare the pilot with its immediate parent and with pinned `stage`. If integration moved, repeat against the new base. For the historical module experiment also distinguish [the original parent comparison](https://github.com/zazzcode/zazzles/compare/462159faf...51acd20f9) from later integration changes.
4. Match records first by original identity within an application and record kind. Keep duplicates. Reconcile unmatched records by source location, caller, operation and occurrence for explanation. A changed native ID remains a difference. Flag ambiguous matches explicitly.
5. Compare the full records and cross-references, including entries, calls, candidate uses, evidence, limits, findings, grouped IDs, assessments and available request digests. Compare output summaries and contractual serialization separately. Missing information stays unverified.
6. Publish a per-application accounting and a field-level difference list with redacted examples. Retain the input manifest, exact commands and private evidence locally. A matching total cannot establish parity.

| Application and revision | Record kind | Base | Candidate | Identical | Changed | Removed | Added | Ambiguous base / candidate |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| Fill one row per comparison | Each kind | Count | Count | Count | Count | Count | Count | Count / count |

Reconcile both sides. Base equals identical plus changed plus removed plus ambiguous base. Candidate equals identical plus changed plus added plus ambiguous candidate. Report duplicate counts separately within each total. Two swapped callers can preserve every count and still fail.

**Acceptance for refactoring** requires complete coverage of the agreed panel and zero unexplained or intentional observable differences. An intentional behavior change belongs in a separate spec. Missing real-application records leave this requirement open even if every synthetic case passes.

## Maintenance cost

Freeze the affected decisions, files, tools and measurement method before editing. Compare the baseline, the smallest direct extraction and the proposed design on identical inputs. Include language adapters, shared helpers, registrations and translations. Report test code separately.

| Measure | How to count | Decision |
| --- | --- | --- |
| Duplicated rules | For each equivalent decision, count independent implementations beyond the first. List their symbols and justify equivalence. | Total must fall. Moving a copy leaves it counted. |
| Control complexity | Count conditional branches, loop sites, non-default cases and short-circuit operators in all affected production functions with the same method on each revision. Report totals and the largest function. | Aggregate must fall. Splitting functions cannot hide decisions. |
| Cost of a change | Rehearse the same small common-rule change and a language-only change on each design in isolation. Count files, packages, edits and tests required. | A shared rule should change in one place. Explain every new dependency or edit outside the affected language. |
| Overhead | Record new public symbols, adapter callbacks, conversions, lines, runtime, peak memory and request bytes on the same workload. Use repeated runs and report variation. | Investigate regressions and reject overhead without a demonstrated benefit. |

These are proposed counting methods. The spec may choose a better reproducible method before the trial. Both duplication and complexity must decrease. Reject a design that improves the counts by moving work outside the measured scope. Prefer the simpler solution when two alternatives perform equally well.

## Regression checks

Run the existing ordinary suite and relevant race, vet, formatting, documentation and CI checks. Preserve protected outputs, negative cases, known discrepancies and their strict diagnostics. Compare the historical synthetic panel when available, retaining its original expectations. Do not import a repair to make an architecture test pass.

For a behavior PR, establish the failing example first. Report previously correct, newly answerable, still unanswered and regressed cases separately. Evaluate the same distinguishable targets before claiming an accuracy gain. Keep model judgments separate from evidence availability. A measured improvement on synthetic examples cannot establish real-application accuracy.
