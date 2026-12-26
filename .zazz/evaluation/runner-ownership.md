# One name per runner and one path for single-entry reports

Keep the direct change. A separate file costs six more lines and touches one more file in the fourth-runner trial. Neither layout changes dispatch. A full PHP-only directory still needs the JS/TS base. An explicit `view.PHTML` still runs PHP alone.

[Contract](../specifications/scan/runner-ownership.md) · Base `23f6a3f3c` · Production change `5b8601d4c` · Go 1.27.3, darwin/arm64

## What changed

| Variant | Production files | Lines | Control sites | Maximum per function | Extra name rules | Extra single-entry sequences |
|---|---:|---:|---:|---:|---:|---:|
| Original | 2 | 352 | 53 | 14 | 2 | 1 |
| Direct | 2 | 355 | 52 | 13 | 0 | 0 |
| Grouped | 3 | 361 | 52 | 13 | 0 | 0 |

Count every function in `pipeline.go`, `assemble.go` and the trial `runners.go`, including closures once. Count each if, loop, non-default case and short circuit. The saved list and debug literals both repeated the mapping in `analysis.InputRunner`. The direct and grouped versions initialize three keyed names from that mapping. The one remaining selection of a non-nil report uses `cmp.Or` after the exact-one check. Pipeline now imports the existing language constants directly. No new package, exported symbol, callback, conversion, dependency module or walk. The new tests add 212 lines.

**Rehearsal.** Disposable Go overlays added a fourth inert runner through selection, scope, execution and assembly. Each design changed three packages, plus one test in pipeline. The original and direct versions touched four production files each, the grouped version five. The same 13 edit sites were needed in each, counting the input mapping, three inventory sites, five pipeline sites (slot, name, binding, selection and assembly call) and four assembly sites (signature, validation, single and full). The original single-entry site needed another bookkeeping block. The others only added a pointer to the choice. The stub test checked explicit, mixed selection, a single report, ambiguous reports and a merged gap. This estimate excludes the grammar, downstream saved contracts and other packages' test callers. A separate trial made only the PHP binding reject a sentinel entry. All variants needed one binding edit and one import in one production file, one package and one test.

## Offline controls

- A scope-only Python/PHP name swap left the dispatch test green. The new tests rejected four cases including uppercase PHTML and a PHP-only directory. Mislabeling only PHP debug output failed separately. The full mixed set alone hid the swap after sorting.
- Both single-entry cases rejected removal of the whole sequence or any one of its three calls. Six invalid combinations rejected the same inputs with the same diagnostic. The original file/hash conflict test stayed intact.
- Two base runs and both candidates matched on 61 existing fixture reports and 15 synthetic cases with workers 0, 1 and 2. Each candidate produced 12 validated CLI bundles and the same three errors for explicit Java, Go and missing Python. One walk per analysis. The successful cases had 17 entries, 20 file rows, 30 uses and 30 findings with no duplicate IDs within a kind. The 30 offline request previews per worker setting matched all 360,738 bytes and their native digests. No live requests.
- Compare reports, input snapshots, slots, per-language registration order, complete request bodies, CLI results and saved artifacts. The first HTML comparison caught the executable digest displayed twice. Verify it against each binary before comparing the remaining HTML and manifest bytes. The generated output directory in stderr and interleaving between languages also vary. No report field was excluded. Deliberate ID, deletion, duplication, order, request and scope changes all failed comparison.

## Archived evidence

[Five pinned pairs](../specifications/scan/argument-use-containment.md#evidence-boundaries) from `676776b3d`, schema 4, presentation 7, evidence-v8. Verify the original findings and manifest hashes, input digest and source revision first. Scan validated each pair and reserialized each report. Agent independently loaded each pair. Both repeated base reads and the direct candidate agreed byte for byte within each reader.

| Application | Findings | Nonempty request digests | Compared rows on each side | Rows with native IDs | Identical |
|---|---:|---:|---:|---:|---:|
| Capital | 94 | 21 | 697 | 468 | 697 |
| nodejs-goof | 39 | 22 | 253 | 215 | 253 |
| vuln-symfony | 84 | 84 | 470 | 402 | 470 |
| vulnerable-flask-app | 32 | 15 | 208 | 190 | 208 |
| vulnerable-typescript-app | 29 | 10 | 213 | 192 | 213 |

Count each top-level list item or scalar and split the shared-code object by field. Compare nested fields in place. Match by ID, then source and context for records without IDs, otherwise full content. Across 136 application and record-kind comparisons there were zero duplicate identities, changed, missing, added or ambiguous rows. The historical digests belong to fixed manifests. This checks reader compatibility only. No fresh application run, new judgment or accuracy comparison was made.

## Cost on 256 inert files

Each comparison alternated eight base and eight candidate processes per worker setting. Each process analyzed 64 files per language with an input recorder and four Go processors. Times cover analysis only. Memory is process peak resident size. Values are medians with ranges.

| Pair | Workers | Base ms | Candidate ms | Base MiB | Candidate MiB |
|---|---|---|---|---|---|
| Direct | Default | 109.9 (108–121) | 108.7 (107–113) | 47.8 (46–50) | 47.3 (46–50) |
| Direct | Serial | 135.5 (132–140) | 135.2 (131–139) | 44.8 (44–45) | 44.6 (44–45) |
| Grouped | Default | 137.9 (124–187) | 133.9 (120–208) | 48.9 (47–52) | 47.9 (46–50) |
| Grouped | Serial | 166.8 (149–318) | 176.6 (154–257) | 45.0 (45–47) | 45.3 (45–46) |

The grouped serial median rose about 6%, within a wide spread that also affected its paired base. The direct comparison showed no material cost. The two base timings differ enough that comparing unpaired times would mislead. These measurements support keeping the smaller edit, with no speed claim.
