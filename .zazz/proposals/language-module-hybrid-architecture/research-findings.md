# What the earlier work established

The [Hybrid Architecture proposal](README.md#outcome), declined on 2026-12-28, drew on two different experiments. One changed where code lived. The other changed what evidence survived. Keep the conclusions separate.

## Layout and behavior

The module experiment compared CLI JSON on 64 synthetic programs across 164 runs. Its archived binaries identify `090d37a9a` and `fed26f1d7`. Outputs matched exactly for those inputs. A separate panel included 17 follow-ups for 81 observations. See the [offline study](https://github.com/zazzcode/zazzles/blob/51acd20f91422f71ef7a8842896b871b99175846/.zazz/evaluation/language-modules-offline.md).

**Missing evidence.** The experiment did not compare the module branch record by record with `stage` on real applications. The later [#634 to #635 comparison](https://github.com/zazzcode/zazzles/compare/462159faf...51acd20f9) isolates the module change. Its common ancestor with the proposal's integration base is `11049c07c`. Later integration changes include page analysis. Attribute those separately.

The [invocation repair study](https://github.com/zazzcode/zazzles/blob/354a41d1a9aacb3392dbc4ccc6a138c8347504bb/.zazz/evaluation/invocation-repair.md) measured a **behavior change** on synthetic inputs.

| Measure | Before | After |
| --- | ---: | ---: |
| Distinguishable caller and operation pairs | 33 of 45 | 45 of 45 |
| Python pairs | 9 of 15 | 15 of 15 |
| Correct answers on intended targets, both decisions required | 10 of 24 | 21 of 24 |
| Correct on the same 12 scorable targets | 10 of 12 | 12 of 12 |

The original Python comparison had two scorable targets out of eight. Both were correct. The candidate answered seven of eight correctly. Across languages, the same assigned numeric example remained wrong. The 39 paid attempts belong to that completed experiment. Reuse its results. Keep this pilot offline.

The historical repair also changed one Python record and nine record occurrences across four JS captures. IDs, request digests and related references changed even where use counts did not. The [CI run at 354a41d1a](https://github.com/zazzcode/zazzles/actions/runs/51752576103) failed the two protected comparisons. Preserve these as examples of why totals alone cannot establish compatibility.

## What Fable contributed

Fable reported that extracting duplicate Python and JS logic removed 115 lines. He also traced three Python cases to analyzer ownership within language packages. These are leads for the inventory. Verify the actual changes and traces independently before attributing a score or maintenance gain to them. The earlier repair still recorded 51 open discrepancies, 27 involving PHP. Discrepancies can overlap and are not counts of distinct findings.

## What to preserve

| Prior work | Reusable evidence | Decision left open |
| --- | --- | --- |
| [#627](https://github.com/zazzcode/zazzles/pull/627) and [#634](https://github.com/zazzcode/zazzles/pull/634) | Original rationale, synthetic cases, independent expectations and negative controls | Which checks remain useful on the new base? |
| [#635](https://github.com/zazzcode/zazzles/pull/635) | Language ownership and adapter organization | Does it reduce the cost of a second change? |
| [#636](https://github.com/zazzcode/zazzles/pull/636) | Separate Python selection experiment | Keep its behavior and review decisions separate. |
| [#638](https://github.com/zazzcode/zazzles/pull/638) | Caller and operation comparison with source-based expectations | Can the measurement stand independently of the repair? |
| [#644](https://github.com/zazzcode/zazzles/pull/644) | Evidence improvements, counterexamples and compatibility deltas | Which behavior changes merit their own follow-up? |

None of these drafts is a prerequisite for accepting the proposal. Keep historical observations tied to their original revisions. The [new evaluation](evaluation.md) starts with a fresh baseline.
