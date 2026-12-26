# Which call arguments already contain a collected use?

A reader can see both a callable inside an argument and the argument as a whole. Counting the latter again as an unknown value can change a registration object's totals. The [pilot](../../proposals/language-module-hybrid-architecture/README.md) tests whether sharing this one exclusion makes it cheaper to change while preserving every observable result.

## 1. Contract and required reading

Read [design principles](../../standards/design-principles.md#before-you-build-five-questions), [package boundaries](../../standards/code-structure.md#1-package-layout), [one rule](../../standards/scan-design.md#one-rule-for-every-language), [analyzer tenets](../../standards/analyzers.md#tenets), [collection A](328-form-route-uses.md#what-changes), [saved results](../../architecture/saved-results.md#versions), [evaluation](../../proposals/language-module-hybrid-architecture/evaluation.md), [testing](../../standards/testing.md#8-commands) and [review](../../standards/pr-process.md#review-before-stacking). Verify the [standards index](../../standards/index.yaml) including general detection, tracing, project preferences, documentation and spec hygiene and PR slices.

Base `stage` is `41ec794caab1d455eb8fdbcb3b7f01adad06beef`. Proposal `1d4649766` has the same scan tree. The assignment covers offline refactoring only. Keep public APIs, binary inputs, language selection, entry discovery, findings, IDs, locations, order, limits, model traffic, fixtures, snapshots and all existing assertions unchanged. No new language, registry, framework rules, graph walk or behavior repair.

### Inventory and ownership

All three readers in `scan/internal/lang{py,js,php}/value_uses.go` collect value uses. Each `noteCallValues` groups every nonempty value file separately, including uses without a receiver, sorts by start byte and supplies the matching bucket to `noteValuesOf`. Each `holdsUse` has one caller there. JS handles typed TS too. Each check suppresses a second `parse.CallValue` for a held argument. [The collector](../../../scan/internal/parse/registrations.go) consumes those values. Existing `TestValueUsesForRegistrations` covers mixed arguments but does not isolate all four boundaries.

| Candidate | Decision |
| --- | --- |
| Same-file containment | All three implementations search the same sorted spans and compare the same bounds. The reader already selected the argument. No grammar answer is missing. |
| Building the index | Each reader also indexes receiver bindings in that loop. Python splits at a dot, JS at any of `.[(`, PHP uses `phpFirstName`. Measure a single-pass alternative with a local first-name callback. A second traversal solely for spans loses the existing fusion. |
| Sharing `madeBy` or `addValue` | Reject here. Following page values depends on the language's assignments and calls. An ambiguous Python method and a PHP callable named by text have different limits. |
| Callable returns | Already shared by `parse.Returned`. Renaming its grammar yields no savings. |

The access draft [#646](https://github.com/zazzcode/zazzles/pull/646), `.zazz/specifications/scan/645-shared-access-check.md` at `dcc0da1ebf564db24003b8add63f10e998507e1a`, owns stored-record selection, Python and JS producers, registration additions, checks, grouping, requests, reports and their tests. Keep these and the Capital cases with that owner. The [symbol proposal](https://github.com/zazzcode/zazzles/pull/647) at `2600f989d75513baec78ad6ff5b10ca73985ff87` names an exposure update and its star-import dependency. No second tracked draft or revision was found in the branch and open PR inventory. Reserve response returns, exposed fields, stored-record facts, their tests, name lookup and Python call repairs for those owners. Do not treat the index proposal as a second analyzer spec. Recheck before submission. This pilot owns only the neutral byte predicate, its callers and boundary tests. It neither resolves names nor changes registration policy.

## 2. Acceptance and test strategy

1. **Freeze the baseline.** Verify equal production trees, application pins and clean inputs. Repeat the base in fresh processes before the production edit. Compare all available kinds by the [record protocol](../../proposals/language-module-hybrid-architecture/evaluation.md#real-application-baseline). Reject even a one-byte output difference. Keep original raw inputs and a redacted field list. Count duplicates separately. Test the comparator on changed IDs, duplicated, missing and shuffled records.
2. **Exercise the readers.** Add `TestArgumentUseContainment` in each reader. Check actual use and value spans, receiver binding, absence of an extra unknown and survival of an unresolved argument. A literal is a short-circuit control. Test equal offsets in distinct files. Preserve `TestValueUsesForRegistrations`. On isolated builds force the predicate true and false. Each language must detect both mutations. Test on the old code first.
3. **Extract one rule.** Given the existing sorted same-file spans, find the first start at or after the argument start. Accept any span starting strictly before the exclusive end and ending at or before it. A negative answer says only that this bucket has no such span. Keep uncertainty in the existing records. Verify nil, equality, nesting, adjacent ranges, partial overlaps, equal starts in either order and the empty right edge in `TestHoldsUse`. Check all four call paths with Go references and the mutations from criterion 2.
4. **Compare maintenance and compatibility.** Repeat criterion 1 against the immediate reviewed parent and pinned stage. Require no lost records or changed bytes, fewer independent implementations beyond the first and fewer total control sites. Compare the unchanged, direct and callback versions under the same protocol below. Publish a per-application reconciliation and any evidence limits. Incomplete producer coverage blocks broad adoption and any claim of full parity.
5. **Verify and challenge.** Run `go test ./...`, `go test -race ./...`, `go vet ./...`, changed-file `gofmt -l`, `git diff --check`, repository Markdown lint, size checks and CI on each final head as applicable. Run the historical synthetic CLI panel separately and compare its strict diagnostics. A fresh Astra reviewer must independently check paths, PHP counterexample, smaller alternative, raw results, costs and recommendation.
6. **Protect source order.** A JS or TS reader can meet a named reference before an earlier inline function. Add `TestCallValueSourceOrder` to the existing JS argument test file. In both languages observe the two distinct held values and no extra call value. Preserve all parent assertions. Prove both cases fail with just the JS bucket sort removed in a disposable overlay, then pass on stage and both trial designs with sorting intact. Document the counterexample, the limits of the offline comparison and guidance for another language. Make no additional production change.

| Reader | Held inside argument | Independent control and uncertainty |
| --- | --- | --- |
| Python | Keyword with a lambda or local function | Literal and unknown parameter in another keyword |
| JS | A named function or an arrow nested in an argument | Literal and computed or unbound argument |
| Typed TS | Typed arrow under an expression wrapper | Literal and typed unknown value |
| PHP | Named argument with an arrow or closure | Literal and unpacked unknown variable. Preserve the ellipsis in the recorded range. |

### Evidence boundaries

Use the following fixed panel. Full source pins apply to the neutral value collection. Saved inputs come from the original offline archive of judged runs made by `676776b3d`, report 4, presentation 7, evidence-v8. Include their original assessments and request digests where present. Keep the historical producer distinct from current reader output.

| Application | Revision | Inputs |
| --- | --- | --- |
| Capital | `70c0bfd93d83b266f8e85fb7b21509718b657ac0` | Python and saved |
| nodejs-goof | `add14ba59e98240d9e00a235dd7d42cd61ae9912` | JS and saved |
| vulnerable-typescript-app | `7f8b240a2f02beba099da3632d1ba679ff8bc32f` | TS and saved |
| vuln-symfony | `086f81f941501bd1170b249e01107ba99beb2962` | PHP and saved |
| vulnerable-flask-app | `a67cbe590698dc4a0422f28e2495a40af559e257` | Additional saved control only. The local source revision differs. |

Use Go 1.27.3 on darwin/arm64, the default inventory, archived entry scope and offline Go test overlays. Read each archived report with the current saved reader and compare its serialization. Separately call the actual language value collectors on pinned source with that scope, then collect registration rows on the fixed entries. Preserve ordered uses, call values, parameters with full span keys, unread files and reasons, rows, objects and candidate records. Compare native identities and full bytes including nested fields. Keep the exact commands, inputs, settings and outputs locally. These runs exercise the production predicate without generating new security findings or judgments. A replay cannot establish a fresh end-to-end application scan. Report uncovered paths, unavailable requests and incompatible versions explicitly. Never refresh a snapshot.

### Frozen cost method

Count all functions in the four production files below, and separately `noteCallValues`, `noteValuesOf`, `phpFirstName`, all containment implementations and added helpers. Use Go AST counts of if statements, loops, non-default cases and binary short circuits, including closures once. Give the maximum too. Count redundant implementations separately for containment, grouping and sorting. List symbols, callbacks, conversions, line deltas, tests and traversals. Compare three or more repeated runs for elapsed time and peak resident memory on identical workloads. Keep request bytes distinct from zero live calls.

Rehearse changing inclusive end equality to strict and separately changing only PHP's unpacked range to the inner node. Count production files, packages, edit sites and failing tests for each design. Use disposable overlays only. The second change must stay local. Retain the smallest design that improves both measures. Reject an adapter unless the direct function misses a required case or the extra dependency demonstrably improves maintenance on those tasks.

## 3. Delivery and scope

| Slice | Branch | Base | Estimated counted files | Prerequisite and boundary |
| --- | --- | --- | ---: | --- |
| Contract and regression tests | `scan-astra-hybrid-contract` | `stage` | 14 | Existing proposal directory and its index, this contract, spec index, three new `scan/internal/lang{py,js,php}/argument_use_test.go` files. Criteria 1, 2 and relevant checks in 5. No production changes. |
| Structural change and results | `scan-astra-hybrid-architecture` | Reviewed contract tip | 11 | Criteria 3–6. Change `scan/internal/{langpy,langjs,langphp,parse}/value_uses.go`, `scan/internal/parse/value_uses_test.go` and `.zazz/evaluation/argument-use-containment.md`. The follow-up adds to `scan/internal/langjs/argument_use_test.go`, refines this contract and adds the lesson in `.zazz/learnings/argument-use-containment/README.md` with its two index entries. |

The lower ref is a checkpoint in the assigned worktree. Alone it leaves stage behavior unchanged. The upper preserves the lower tests and adds the order regression after the original comparison. No schema change. Record exact tips in the PR evidence. Revert the extraction commit to restore the old readers while retaining the tests.

```mermaid
sequenceDiagram
    participant L as Contract and tests
    participant U as Extraction
    participant R as Independent review
    L->>R: Base results and mutation failures
    R->>U: Reviewed parent and frozen tests
    U->>R: Same tests, full comparison and costs
```

## 4. Execution and agent implementation rules

1. Check the sources and ownership first. Freeze the panel and tests on the assigned branch. Review the lower draft before building on it.
2. Start with `func HoldsUse(held []analysis.Span, value analysis.Span) bool` in the existing parse file. Preserve the original binary search and bounds. No public API outside Scan. Run criterion 3 and measure the callback alternative in isolation. Prefer leaving the code alone if neither design passes.
3. Compare the same inputs. Report missing proof separately. Recheck stage, parent, head, ownership, diff, CI and [serial review limits](../../standards/pr-process.md#review-passes-run-in-series). Repeat comparisons if the integration base changes.

Work from the assigned repository root. The lead serializes shared edits and integrates disjoint Sol contributions. Record attempts and restarts in the ignored hybrid run log. No external tracker. Commit green checkpoints and push feature refs normally. Never force, merge or close earlier drafts. Stop the affected step on unverified ownership, missing references, an unresolved question, a scope or standards mismatch, three repeated failures, two failed formatting repairs or a behavior difference. Preserve evidence and resolve or try a smaller design before continuing that step. The owner delegated design choices. No open design question requires a reply.

### Definition of done

- [ ] Required reading, matched standards, approved scope, exact comparisons and run log verified.
- [ ] Each owned criterion has test or manual evidence. Every missing comparison is explicit.
- [ ] Independent review, formatting, tests, size, draft checks and pinned CI pass. Nothing outside scope changed.

### Agent implementation prompt

> Work in the existing scan-astra-research worktree. Read AGENTS.md, this contract at .zazz/specifications/scan/argument-use-containment.md and its collection dependency, then follow section 4 in order. Verify standards, tests first, strict scope, halt conditions and the local .zazz/ephemeral/hybrid/run.md log. Delegate disjoint files to Sol, serialize overlaps and integrate evidence. Deliver tested code, the updated log and draft PRs. Dispatch a fresh Astra with this brief — independently trace each reader, challenge with PHP, compare the simpler alternative, recalculate costs and record deltas, check negative controls, review both axes and report retain, simplify or reject with evidence. Do not edit or merge.

## Implementation and review change log

| UTC | Source | Sections and effect |
| --- | --- | --- |
| 2026-12-25 08:52 | Owner assignment and independent design review | 1–4. Limit the pilot to containment. Separate neutral production measurements from historical saved records. |
| 2026-12-25 14:15 | Owner follow-up and [sort control](https://github.com/zazzcode/zazzles/pull/649#issuecomment-8062148787) | 2–3. Keep the shared predicate. Add the missing order case and record lessons on adding languages. Leave broader cleanup for separate review. |
