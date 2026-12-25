# Runner names and single-entry reports

## Capability and decisions

A scan can run Python and still save the PHP runner name if two positions change in a second list. Give saved scope and debug output one name for each execution slot. Use [InputRunner](../../../scan/internal/analysis/inputs.go) because it already maps JS and TS to one name. Keep the three explicit language bindings because they accept different options. No new syntax adapter is needed.

A Python or PHP entry already has a finalized report. After validating that exactly one arrived, choose that pointer and run the common bookkeeping once. Preserve the separate full merge because it assigns applications and finalizes entries across languages. Keep [argument containment](argument-use-containment.md) intact.

Read the [plan](../../project/scan-language-foundation.md), [orientation](../../docs/zazzles-agent-orientation.md#code-structure), [principles](../../standards/design-principles.md#before-you-build-five-questions), [package rules](../../standards/code-structure.md#1-package-layout), [saved contracts](../../standards/scan-design.md#saved-records-are-contracts), [comparison protocol](../../proposals/language-module-hybrid-architecture/evaluation.md) and [test commands](../../standards/testing.md#8-commands). Check the [standards index](../../standards/index.yaml) including project preferences, docs and spec hygiene, slices and review.

## Scope and invariants

One structural draft from `scan-language-foundation` to `stage`, pinned at `23f6a3f3cd8a72737a678c675029c47f6974f7ff`. The name and report must agree for the same selection. One walk, fixed JS/TS, Python, PHP order, earliest error by slot. No changes to selection, routes, syntax, findings, requests, evidence, schemas, saved readers, fixtures or old assertions. No Java activation, Python repair, registry, public interface or speculative slot.

| Owned files | Purpose |
|---|---|
| `scan/internal/pipeline/pipeline.go` and focused tests in that package | Modify name binding and test observable scope. Try grouping the slots and bindings in a private overlay. |
| `scan/internal/parse/assemble.go` and `assemble_test.go` | Share single-entry bookkeeping and characterize valid and invalid combinations. |
| This new contract, the spec index, [roadmap](../../project/implementation-plan.md#next-up), new language plan and `.zazz/evaluation/runner-ownership.md` | Record the decision, tests and measurements. |

## Acceptance and test strategy

1. **Runner identity.** Use `TestEntryModesSelectOneLanguage`, `TestRegistrationListing`, `TestInputPathExclusions`, `TestInputUnsupportedRunner` and a table of actual recorded names. Exercise JS, typed TS, Python, PHP, PHTML, full mixed selection and Java fallback. Keep unknown and unselected reasons distinct. A private Python/PHP swap must fail even when dispatch passes.
2. **Assembly.** In `assemble_test.go` exercise neither, both, each alone and empty entry without JS. Preserve the exact error text and nil output on rejection. For valid cases assert pointer identity, registration budgeting, stored-write census and origin retention. Preserve `TestAssembleListsAFileOnce` including changed hashes. Reject a mutation that skips bookkeeping.
3. **Execution.** Run `TestWorkersEquivalence`, `TestFullScanWalksOnce`, `TestPythonOnlyScanSkipsPHP`, `TestRunnersFollowEntryModes` and `TestEarliestRunnerErrorWins` repeatedly. Compare base and candidate on inert full and explicit inputs, serial and parallel. Include file identities, ordering, complete serialized records and available request bytes. Require zero differences. Validate archived reports separately from new output.
4. **Evidence.** Use the five archived report pins in the [prior contract](argument-use-containment.md#evidence-boundaries). Re-read each on base and candidate. Compare IDs, multiplicity, order, nested data and bytes, including saved assessments. Control the comparator with changed, missing, duplicated and reordered rows. Report incompatible or absent inputs. No claims of fresh application parity.
5. **Cost.** Compare unchanged, direct and grouped variants. Across all production functions in the two files and any split, count ifs, loops, non-default cases and short circuits once, including closures. Require fewer total sites and fewer duplicated decisions. Report maximum, lines, dependencies, rotated elapsed time and peak memory over at least three trials. Rehearse adding a fourth runner and changing PHP alone, counting files, packages, sites and tests. Prefer direct placement on a tie. Reject unjustified overhead.
6. **Delivery.** Run `go test ./...`, `go test -race ./...`, `go vet ./...`, changed-file `gofmt -l`, `git diff --check`, `tools/mdlint`, `go test ./tools/docguard` and `tools/prsize` against the actual base. Require independent design challenge, [serial review](../../standards/pr-process.md#review-passes-run-in-series) and CI on the final diff.

## Execution and halt conditions

Start at the assigned root. Freeze the original code and inputs, run the controls, then add characterization tests on the old behavior. Prove the negative controls with disposable overlays. Key names by slot and reuse them in the existing functions. In `Assemble`, keep the guard before choosing a report. No new production file is planned. Measure all designs before accepting one. Revert the production change alone if it fails, keeping useful characterizations.

The lead owns shared files, scope, integration and Git. Separate contributors own pipeline, assembly and private measurements. Record attempts, commands, failures and restart points in the append-only ignored language foundation run log. Resolve differences before advancing. Stop the affected step on ownership conflict, scope drift, missing evidence, unexplained output changes or repeated failures. Preserve failed trials and try a smaller design. No open design question remains. Push only feature refs and leave merges to the owner.

### Definition of done

- [ ] Each criterion has evidence, including negative controls and any limits.
- [ ] The diff is in scope, independent findings are resolved and final checks pass.

### Implementation brief

> Read AGENTS.md, this contract and the local run log. Verify the assigned checkout and standards. Follow the acceptance checks in order, serialize shared edits and keep evaluation offline. Return results and risks. Independent reviewers should challenge the simpler option with PHP and check the full diff and evidence without editing.

## Implementation and review change log

No changes recorded.
