# Request size and evidence relevance

[Architecture overview](README.md#overview) · [Trace judgment](trace-judgment.md) ·
[From source to evidence](evidence-and-claims.md)

This page explains how a request to the decision model is kept small, what is left out when it is too large, and which rules a
change of the representation has to keep. It is for whoever changes `bundle.go`, `compact_bundle.go`, `budget.go` or the context
that an adapter collects.

Measurements, tried strategies and their dates are in [request size measurements](../evaluation/request-size-measurements.md).

## Why size matters

- **Accuracy.** Text that does not matter for the claim changes answers. A correct guard was judged as missing because repeated
  gaps about other code were in the request.
- **Limit.** `requestLimit` in `scan/internal/judge/budget.go` is 64 KiB for the whole provider body. It is a limit of the
  scanner, not of a provider.
- **Cost.** Input tokens are paid for every request.

## Principles

1. **Changes without loss are always on.** They save on every request and take nothing from the model.
2. **Leaving something out is the exception.** It happens only above the limit, and it is visible in the request (a gap), in the
   record (`assessment.evidence_omissions`) and in the trace.
3. **What decides the claim is never left out:** the operation, the evidence of required roles and of roles that a policy reads,
   controls, the sources and transfers of each value, the ends of control edges, and context that the facts of the family point
   to. A piece of source is never cut in the middle.
4. **Choose by role, not by name.** No application, file or framework name decides what is dropped. A list of frameworks may add
   evidence. It may not say that something is safe to drop, unless that is read from the source.
5. **The same record gives the same bytes.** The order comes from stable keys, never from a map. Omissions are recorded, so a
   replay builds the same request.
6. **The saved evidence stays whole.** Only the text for the model changes. Spans, hashes and IDs of the report stay.
7. **One version for one batch.** Changes that move the bytes of existing requests are collected under one new version, because
   each version makes saved answers unusable for replay.

How a change of request content is decided and measured is in [requests to the decision
model](../standards/decision-model-requests.md#measure-a-change-to-a-request-or-question).

## SQL helper invocations

For [SQL text without a driver contract](../../docs/scan/analysis/database-injection.md#sql-calls-with-no-driver-contract),
a helper call can reach two operations. Two calls can reach the same operation. The language readers keep each active
call path separate before recording and lookup. A change to the recorded path can change the use ID. The judge keeps
the recorded evidence intact when it selects excerpts for a question.

The [shared walk](../../scan/internal/parse/sql_invocation.go) starts from operation, caller and dependency spans.
The language readers supply declarations and safe stopping points. The walk visits at most 4,096 nodes and selects at
most 64 module statements. If it cannot finish, it marks the limit and leaves the earlier recorded source in use.
The [request builder](../../scan/internal/judge/sql_invocation.go) sends exact half-open byte ranges for the invocation
and operation. It joins adjacent excerpts of one file only across a single line break.

A judged run containing explicit SQL invocation evidence uses `evidence-v9`. Other judged runs retain `evidence-v8`.
Scan and Agent check that choice against the recorded context. The question version stays `sql-text-operation-v1`.
See the [comparison and remaining limits](../evaluation/invocation-repair.md).

<a id="w8-model-facing-spans-without-byte-offsets-or-hashes--implemented"></a>

## Representation: always on, without loss

| What | How | Code |
| --- | --- | --- |
| Source once | Overlapping pieces of one file become one excerpt; evidence points into it | `sharedSourceExcerpts` in `source_excerpts.go` |
| Tables instead of objects | Evidence, excerpts, gaps and file names are rows with a column list | `compactBundleIDs` in `compact_bundle.go` |
| Lines instead of bytes | Rows have file, lines and columns. Byte positions and hashes stay in the report. Columns tell apart two operations on one line | `compact_bundle.go` |
| One form of the path | `dependencies` and `control_edges` are sent. `trace_graph` is made from them and is dropped | `compactBundleIDs` |
| Components by ID | Versions and digests stay in the record | `wireComponents` in `components.go` |
| Short names for identifiers | A hash that occurs twice becomes `i0`, `i1` and so on; one that occurs once is dropped | `localIdentity` in `wire_identity.go` |
| Repeated structure once | Equal ends of long transfer lists are stated once as `tN`. Empty trailing columns are dropped | `factorStructure` in `compact_bundle.go` |
| Masked comments | Comments are replaced by spaces, and only those spaces are then removed. Line breaks and all other spaces stay, because they can be part of a value | `ModelSource` in `parse/model_source.go`, `condenseMaskedSpaces` |
| Fixed sentences once | A fact is a code with its detail. The note for a code is sent only when the request names it. An unknown code stops the request | `guidelines/facts.go`, `facts.md` |
| Sections of the guidance | Only the sections that the family selects | [Components](analysis-packs.md#descriptor-and-selection-contract) |
| Gaps once | A gap of the entry that is already among the gaps of the claim is not repeated | `wireInvocation` in `entry_context.go` |

`expandStructure` restores the repeated structure, and the check of citations uses it. Questions about open points are planned
before identifiers and structure are shortened, so the chains they offer exist in the request.

The fixed parts of the input come first, so a provider can reuse them. Questions are outside that part, and the order of the outer
JSON keys does not change this.

## Selection: what an adapter does not collect

- **Middleware that only sets headers** is sent as one line with the names and values. `headerOnlyMiddleware`
  (`langjs/middleware_summary.go`) accepts only literal `setHeader` calls followed by one `next()`. Everything else keeps its
  source.
- <a id="s4-remove-repeated-gaps-at-the-source--implemented"></a>**Conditions in JavaScript** are modeled branch by branch, so an
  `if` adds its conditions and no repeated gap. Loops, `switch`, `try` with `finally` and a replaced request object still give
  gaps ([contract](../specifications/scan/javascript-if-flow.md)).
- <a id="s1-data-path-slicing--deferred-separate-contract"></a>**Not done:** sending only the statements on the path of the value
  ([contract](../specifications/scan/data-path-slicing.md)), and leaving out helpers, models and gaps that look unrelated
  ([decision](../specifications/scan/evidence-relevance-tier.md)). Both can hide a guard. Too few requests are near the limit to
  justify that.

## Over the limit

These steps run only when the compact request is still too large, until it fits. `budgetedPayload` (`client.go`) does the first two,
`assess` the others:

1. **Leave out context** (`budgetUse` in `budget.go`), whole pieces only and in a fixed order: first text that is contained in
   another piece, then pieces of other files, the largest first, then pieces of the same file, the farthest from the operation
   first. The gap `evidence_omitted_for_size` says how much of what kind is missing and where.
2. **Leave out the questions about open points.** A record is better judged without them than not at all.
3. **Split by path**, for XSS only.
4. **Send nothing.** The reason starts with `evidence_too_large` and lists the size of each part. The record stays in Review.

<a id="path-group-requests-over-the-floor--implemented-xss"></a>

**Splitting by path.** `planPathGroups` puts the values together whose source is in one file, and splits by storage key only when
that file alone is too large. As many groups as fit go into one request. Each request is complete for its paths and names the
withheld ones in the gap `path_group_omitted`. Every group is sent and has its own digest and its own replay. How the answers are
combined is in [the policies](decisions.md#the-policies). Other families have no such rule, because their policies do not combine
groups.

## Ablation protocol for lossy changes

Something may be left out of requests that fit today only with evidence that the answers stay right:

1. **Cases.** The [calibration pairs](../../docs/scan/analysis/calibration.md#regression-pairs): for each family and language at
   least one protected and one vulnerable case, and the largest real records.
2. **Arms.** The present request, and the request with the one change. Same provider, model and question version.
3. **Scope.** The owner sets it, for example one route. Every finding in it is judged.
4. **Compare** the choices and probabilities of each question, the final status and the input tokens. The change passes when no
   case moves toward a wrong result and right answers do not become clearly weaker. The threshold is written down before the run.
5. **Keep** the traces, and record each arm.

A change without loss needs the comparison of request bytes and unit tests, not a paid run. Still, a close answer can move with
any change of the text.

<a id="evidence-ledger"></a>

## Open points

- A limit in tokens would allow more source than one in bytes. The providers' own limits have to be confirmed first.
- A second, lower threshold for leaving out context does not exist. Almost no request is near the limit.

The ledger of what was measured is in [request size measurements](../evaluation/request-size-measurements.md#evidence-ledger).
