# One shared containment check for call arguments

**Keep the direct function for this rule.** A change to the end boundary now takes one edit in one package instead of three. All four languages caught that change. The [contract](../specifications/scan/argument-use-containment.md) tests maintenance cost and compatibility. It makes no claim about detection accuracy.

The strongest case for the larger adapter is that it also removes repeated indexing and protects two preconditions. That version has eight fewer control sites than the direct helper. It still took exactly the same edits on both rehearsed tasks and required three maps and a language callback in its interface. Reconsider it when the file-bucketing or sorting policy itself needs to change. Do not generalize this result to declaration lookup, other analyzers or a broader migration.

## What changed

The three `noteValuesOf` methods each excluded arguments holding an existing use. All three called identical copies of `holdsUse`. They now call [parse.HoldsUse](../../scan/internal/parse/value_uses.go) with the same two arguments. Each `noteCallValues` still groups nonempty file names and sorts each bucket by start byte. The shared function finds the first possible start by binary search, then scans until the exclusive end. A wider span at the same start does not rule out a narrower one.

The caller must select the right file, byte range and order. JS and TS tests use identical offsets in different files. In PHP a named argument selects its value. Unpacking exposes the inner node for the literal check but the whole `...$options` is the unresolved argument. Moving that selection into the shared rule would change source identity. Unknown arguments remain visible. The exclusion never decides whether an argument is safe.

## Three implementations

| Measure | Original | Direct | Index with callback |
| --- | ---: | ---: | ---: |
| Extra implementations of containment | 2 | 0 | 0 |
| Extra implementations of grouping and sorting, two rules | 4 | 4 | 0 |
| Control sites in selected functions | 86 | 80 | 72 |
| Largest selected function | 22 | 22 | 22 |
| Physical lines in selected functions | 266 | 248 | 229 |
| Control sites in all four files | 1,110 | 1,104 | 1,096 |
| Largest function in those files | 35 | 35 | 35 |
| Lines in all function declarations | 2,944 | 2,926 | 2,907 |
| Production lines added / removed | 0 / 0 | 16 / 39 | 46 / 85 |
| New exported names inside Scan | 0 | 1 | 2 |
| New callback parameters | 0 | 0 | 1 |
| Additional traversals or conversions | 0 | 0 | 0 |

The [base](https://github.com/zazzcode/zazzles/commit/41ec794caab1d455eb8fdbcb3b7f01adad06beef) and [test parent](https://github.com/zazzcode/zazzles/commit/f35f8584304cc713f5ec428b5f5c7596b11b5a8c) have identical production files. The [direct implementation](https://github.com/zazzcode/zazzles/commit/0487c0f5b7405f5e3a864433ab561d326ad75d2f) adds 26 lines of boundary tests. The parent adds 148 reader test lines shared by all alternatives. No existing test or expectation changed.

For the callback trial a Go overlay on the direct implementation moved the fused receiver and span loop from the three `noteCallValues` functions into `(*parse.ValueUses).CallValueIndex(firstName func(string) string)`. It returned the original receiver-binding, first-name and per-file span maps. JS and Python kept their original name splitting in closures. PHP supplied `phpFirstName`. No new type, package, dependency or public API was needed.

Count each Go AST `if`, loop, non-default case and short circuit once, including nested functions in their enclosing declarations. Count physical lines from the function start through its last brace. The selected functions include all `noteCallValues`, `noteValuesOf`, `phpFirstName`, the predicates and the callback trial's index. Their respective counts by category were 39/22/0/25, 37/20/0/23 and 33/16/0/23. The wider count covers every function in `value_uses.go` in the three readers and parse. The maximum stayed in PHP's `noteValue`. The direct change removes six decisions from a large body of code. Its saving is local.

### Change rehearsals

The following disposable changes used the same four reader cases in every version. Each production edit below touched one site per file and one file per package. The tests stayed unchanged.

| Change | Original sites | Direct sites | Index sites | Reader cases that rejected it |
| --- | ---: | ---: | ---: | --- |
| Change the contained end from inclusive to strict | 3 | 1 | 1 | Python, JS, typed TS, PHP |
| Use the inner node for PHP's unpacked argument location | 1 | 1 | 1 | PHP alone |
| Force containment true, then false | 3 each | 1 each | 1 each | All four on each run |

The direct design leaves the index preconditions at three sites. A reader that groups across files can suppress a genuine unresolved argument. A separate linear check verified file membership, ordering and all 357 containment answers in all three designs. Capital contributed 153 positive and 128 negative queries across Python and JS, Goof 26 and 18, TS 22 and 5, Symfony PHP 3 and 2. Symfony JS contributed none. Five PHP queries are weak evidence by themselves. The named arrow, nested callable and unpacking test is essential.

## Application reconciliation

The [application pins and protocol](../specifications/scan/argument-use-containment.md#evidence-boundaries) were fixed before the production edit. Go 1.27.3 on darwin/arm64 used the default walk of clean trees, no entry or family filters and archived entry scope. Original manifests list only the Git directory as a walk exclusion. The historical producer was `676776b3d95af83b222c40d9df9fdbf1365615e6`, with report 4, presentation 7, shared-code rule 5 and evidence-v8. Original assessments came from `gemini-decision-1`. No target application or decision model ran during this trial.

**Each cell gives the identical count on all three builds.** Both alternatives were compared with the test parent. The production code for that parent is identical to pinned stage. Changed, removed, added, ambiguous on either side and duplicate identity counts were all zero. The field difference list is empty. Scalar counts and byte lengths also agree. A zero for unread reasons means none were recorded. Every recorded unread file was a test without an entry. Full records include nested evidence, limits, grouping, IDs and cross-references. Nested reference counts describe their parent records and should not be added to them.

### Fresh collection on pinned sources

| Record | Capital PY | Capital JS | Goof | TS | Symfony PHP | Symfony JS |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Uses before text references | 299 | 366 | 35 | 24 | 256 | 0 |
| Uses after text references | 299 | 366 | 35 | 24 | 262 | 0 |
| Argument values | 69 | 44 | 17 | 5 | 0 | 0 |
| Parameter spans | 14 | 14 | 2 | 0 | 4 | 0 |
| Unread files | 23 | 8 | 1 | 0 | 1 | 0 |
| Unread reasons | 23 | 8 | 1 | 0 | 1 | 0 |
| Rows | 51 | 0 | 5 | 3 | 7 | 0 |
| Objects | 15 | 4 | 3 | 1 | 2 | 0 |
| Collected candidates | 33 | 272 | 4 | 3 | 11 | 0 |
| Saved rows | 51 | 0 | 5 | 3 | 7 | 0 |
| Saved objects | 13 | 0 | 2 | 1 | 2 | 0 |
| Candidate inputs | 33 | 272 | 4 | 3 | 11 | 0 |
| Untied without object | 46 | 272 | 2 | 0 | 4 | 0 |
| Over budget | 0 | 0 | 0 | 0 | 0 | 0 |

The full-name pass added six Symfony uses. The first comparison only captured the earlier 256. Independent review caught that omission. The corrected protocol preserved both ordered inputs and repeated the baseline before editing production code.

### Saved reports and replay

| Record | Capital | Goof | Symfony | Flask | TS |
| --- | ---: | ---: | ---: | ---: | ---: |
| entries | 41 | 20 | 34 | 19 | 20 |
| registrations | 41 | 20 | 34 | 19 | 20 |
| dispatch_bindings | 41 | 20 | 34 | 19 | 20 |
| callables | 41 | 18 | 32 | 18 | 19 |
| functions | 42 | 19 | 26 | 15 | 15 |
| invocation_contexts | 41 | 20 | 34 | 19 | 20 |
| uses | 94 | 39 | 84 | 32 | 29 |
| findings | 94 | 39 | 84 | 32 | 29 |
| files | 159 | 17 | 41 | 1 | 3 |
| gaps | 1 | 0 | 0 | 0 | 0 |
| limitations | 10 | 8 | 9 | 9 | 7 |
| analysis_guidelines | 2 | 1 | 2 | 1 | 1 |
| finding_types | 14 | 17 | 25 | 16 | 18 |
| applications | 0 | 0 | 1 | 0 | 0 |
| shared_code.places | 3 | 0 | 8 | 0 | 0 |
| shared_code.cards | 1 | 0 | 2 | 0 | 0 |
| shared_code.included_pages | 0 | 0 | 0 | 0 | 0 |
| shared_code.registrations | 51 | 5 | 7 | 0 | 3 |
| shared_code.objects | 13 | 2 | 2 | 0 | 1 |
| shared_code.file_digests | 0 | 0 | 3 | 0 | 0 |
| Assessments | 94 | 39 | 84 | 32 | 29 |
| Grouped use references | 3 | 0 | 13 | 0 | 0 |
| Manifest rows with a request digest | 21 | 22 | 84 | 15 | 10 |
| JSON bytes | 2973578 | 1746378 | 4342311 | 852311 | 780939 |

Capital, Goof (nodejs-goof), TS (vulnerable-typescript-app) and Symfony (vuln-symfony) use fresh registration production on pinned sources. Flask (vulnerable-flask-app) is an extra reader-only control because the available source tree has a different revision. The 278 finding records include grouped members. There were 246 on the four source-backed reports. No model request was sent. The digest count describes archived manifest rows.

**Reproduction.** Use the clean revisions in the [input table](../specifications/scan/argument-use-containment.md#evidence-boundaries) with their original report and run manifest. The local record preserves the harness, commands, exact input digests, binaries and complete unmodified outputs. This change includes no application source or private reports.

1. Verify the manifest's target revision, tree, producer and artifact digest. Match judgment rows to original use IDs. Use `analysis.ReadSaved`, `report.ValidateSavedGroups` and `report.WriteIndentedJSON`. Verify the exact archived bytes. Keep original wire and decoded fields separately.
2. With test-only overlays, open each set from the default inventory and apply `ScopeOfReport` to the archived entries. Use Python's method index and the Python and PHP `valuesOfSkipped` walks for the whole selected set, including their ordinary test and syntax filters. Run `noteTexts`. For JS use the fresh search path in `runValueUses` starting after report creation. Run `noteCallValues` and `Sort`. Keep parameter keys as sorted full spans. Capture all fields before and after `AddFullNameLines` where applicable.
3. Run `CollectRegistrations`, the JS reader placements and `SavedRegistrations`. Capture the intermediate and saved collections. Combine JS first with `AddRegistered`, then apply `BudgetRegistered`. Regenerate display records via `report.Enrich` on the fixed evidence and assessments. Validate the resulting report again. In the first single-language replay Capital's `shared_code.untied_without_object` was 46 instead of 318. Its JS side supplied the other 272. The revised run includes both JS supplements. Neither has saved rows or objects. Reject this cross-process join for inputs where those would require preserving private state.
4. Run each arm three times in fresh processes. Compare all 42 serialized outputs per run, including both representations and both mixed-language supplements. Require the four rebuilt reports and all five reader round trips to match the original wire bytes. Within each kind match native IDs first, then structural identities such as declaration, site, value and receiver spans for records without IDs. Preserve multiplicity and compare ordering separately by byte equality. Reconcile unmatched occurrences by location and caller for explanation only. The comparator rejected changed IDs, swapped callers, shuffles, changed references, duplicates, missing records and formatting-only differences.

This exercises the changed producer, its registration consumer and final serialization against fixed application evidence. It does not regenerate entries, underlying finding evidence, judgments or live requests. Fresh end-to-end parity remains unverified. Keep any change to those behaviors separate.

### Historical controls

The [earlier comparison](https://github.com/zazzcode/zazzles/compare/462159faf...51acd20f9) tested another module design. Its merge base with stage is `11049c07c`. Subsequent integration included page analysis. No prior module implementation or paid evaluation was imported.

For all three designs the [historical tests](https://github.com/zazzcode/zazzles/tree/51acd20f91422f71ef7a8842896b871b99175846/scan/cli/testdata/language-modules) ran via disposable overlays. The test harness redirected the fixture path and logged digests separately. The 64 original programs and 17 follow-ups produced the same 162 report hashes across file-creation orders. Strict mode still failed on the original discrepancies. The comparison preserved all 65 reported differences across 37 programs, including variants. Synthetic request recording through an in-process transport produced identical bodies twice per design, 140,272 bytes per ten sends. These are separate synthetic controls.

### Timing and memory

This timing series ran alongside builds and tests. Each repetition started seven fresh test processes in sequence for the same five archived inputs and six language collections. Rotate the three designs, discard one warm-up per design and keep nine repetitions. Elapsed time includes process startup, parsing, validation and writing all intermediate outputs. Peak memory is the maximum child RSS from `wait4`. Validate every output byte after each repetition.

| Design | Elapsed ms, median (min–max) | Peak MiB, median (min–max) |
| --- | ---: | ---: |
| Original | 1,293 (1,170–1,384) | 58.61 (54.50–71.70) |
| Direct | 1,369 (1,123–1,615) | 58.19 (54.05–69.31) |
| Index with callback | 1,356 (1,020–1,678) | 63.27 (58.70–69.33) |

Under contention, the direct helper’s median elapsed time was 5.9% higher. A sequential microbenchmark also varied with load. Both versions of the predicate allocated zero bytes per call. On arm64 the disassembly differed only in address loading and the symbol of the stack-growth jump. A paired check alternated the two functions in one process on 128 sorted spans. Each of 20 measured pairs made 1,024,000 calls per function with 509,000 positives. Median user CPU time was 13.80 ns per call for the original and 13.13 ns for the direct helper. These observations do not establish a speed improvement.

## Follow-up on ordering and parity

**The sort is necessary.** The JS reader can encounter a named reference before an inline function that appears earlier in source order. With the bucket sort removed in a disposable build, the original focused cases stayed green. The application comparison detected 40 extra argument values in Capital JS and 20 in Goof. One saved Goof object changed. We kept the production sorts.

The [additional test](../../scan/internal/langjs/argument_use_test.go) puts the inline function before the named reference in a single call. It asserts the two exact source spans independently of collection order and requires zero extra call values. Both JS and TS failed when only the JS reader's bucket sort was removed. Both passed on the original, direct and callback implementations. This adds 23 test lines to the original comparison, with the parent tests intact. Run `go test -count=1 -run '^TestCallValueSourceOrder$' ./scan/internal/langjs`. The [design lessons](../learnings/argument-use-containment/README.md) explain how the example applies to another reader.

### What the two comparisons establish

On 25 December 2026 we repeated the offline comparison between pinned stage and [the first reviewed head](https://github.com/zazzcode/zazzles/commit/980fde252eb52af23a3344792d9fb521f81e88a7). The follow-up changes only tests and documentation. In the production diff, each removed function matches the shared function byte for byte after renaming. Each call retains the original arguments.

| Comparison | What was generated on both sides | Result |
| --- | --- | --- |
| Four pinned applications and the extra saved report | Fresh value and registration collection for four trees, final serialization on fixed evidence, five saved-reader round trips | All 42 files matched in each of three runs per revision. All 629 record and scalar comparison rows balanced, including repeated representations. No changed, missing, extra, ambiguous or duplicate records. |
| 81 synthetic programs, each in two file creation orders | Fresh CLI reports and run manifests for each test binary, three runs per revision | All 162 report pairs matched exactly, including 408 entry and 406 finding occurrences. All 764 coverage rows and 408 coverage events matched. The only manifest difference was the producer executable hash, verified against each test binary. |

The 162 comparisons include two orders for each program. Counts are per repetition. The historical application manifests were inputs. Their 134 entries, 328 coverage rows and 278 judgment rows do not constitute a new run of the application pipeline. No complete application output pair from the pinned producers was available. A claim about fresh end-to-end behavior on those applications remains open.
