# 00 · Measure elapsed time, memory and output size

**Series** · Shared code in Code Scan results, 2026-12-16. The project owner owns acceptance.
This is a recurring verification assignment in the assigned feature worktree. The lead runs it
with an independent verifier. Its evidence accompanies the measured change. No separate PR.

## 0. Capability

### Why we need this

A report can list the same callers many times. Removing that repetition could help a
large report open faster, but saving new relationships also costs space and memory.
We need a baseline before the first change to tell which choices actually help.

### What changes

Establish a reproducible baseline before implementation. Compare each feature with its parent
and the complete series with the initial base. Find avoidable work, measure improvements and
explain regressions without making a percentage an automatic failure.

## 1. Required reading

Read this contract, [delivery order](README.md#delivery-order), [measurement rationale](design.md#6-cost-and-acceptance-measurements),
[packet measurements](research-scan-data.md#5-what-does-it-cost), [orientation](../../docs/zazzles-agent-orientation.md#available-vulnerable-sample-apps)
and [implementation gates](README.md#implementation-gates) for the standards and log convention.
Verify matches against [the index](../../standards/index.yaml). Read the assigned step's test strategy.
For command semantics see [saved runs](../../../docs/scan/running-scans.md#save-and-verify-a-run-bundle)
and [packet selection](../../../docs/agent/code-scan-evidence.md#hand-one-item-to-an-implementer).
Trace `runAnalysisConfigured` in `scan/cli/analysis.go`, `writeBundle` in `scan/internal/report/bundle.go`
and `RunPacket` in `agent/internal/codescan/packet.go`. No preceding feature is required for baseline capture.

## 2. Invariants

Offline only, with no provider, model, discovery service or credentials. One scan at a time.
Stop an individual scan at 60 seconds or 4 GB resident memory, whichever comes first.
Record a stopped attempt and reason. No extrapolation or silent exclusion. No editing a target,
switching to another checkout, altering evidence or dropping records to improve the result.

## 3. Scope and review shape

One measurement section per implementation PR, plus cumulative comparisons in 06, at completion of 07 and, when it is built, 08. No tracked
files, program, schema, benchmark service or additional checkout. The private measurement
record and build artifacts are the only outputs. New tests and improvements belong to the
feature that owns the measured path. Keep raw reports outside the checkout and target.
Report only aggregate figures and sanitized invocation details in review.

## 4. Decisions

- Compare two prebuilt binaries. Building during the timer mixes compiler cost with application work.
- Reuse a frozen input for reader comparisons and compare fresh bundles separately. This
  isolates decoding and rendering cost from changes in the data being read.
- Seek lower wall time and peak resident memory. An increase of **5% or more** in a comparable
  median or size triggers a closer look. Smaller cumulative regressions matter too. No
  percentage decides acceptance. A 6% cost with a clear explanation can be acceptable.
- Keep output semantics constant while measuring an optimization. A faster run that loses
  five caller links fails its functional contract regardless of time saved.

## 5. Agent implementation rules

Run from the assigned repository root after [worktree checks](../../../AGENTS.md#worktree-location).
Use the local series log only. Lead owns builds and timing. A helper can check counts while no
measurements are running. A fresh verifier checks the comparison independently. Use explicit
model labels and disjoint responsibilities. No concurrent benchmark jobs, branch manipulation,
commits, pushes or PR operations for this check. Follow the feature's halt rules. Stop an
invalid comparison for missing inputs, changed sample revision, unequal selections, absent
resource monitoring or missing parent binaries. Continue unaffected checks and report the gap.

## 6. Acceptance criteria

| ID | Observable result | Check |
| --- | --- | --- |
| P1 | Each pair identifies its two builds, identical input and configuration, execution order and limits. | Pair audit |
| P2 | Raw times, peak RSS, byte counts, sample counts and stops are recorded, with parent deltas for each step and original-base deltas at 06, after 07 and after 08 when it is built. | Cost matrix |
| P3 | Functional differences match only the step contract. IDs, request parity, member coverage and evidence remain intact. | Membership audit and the assigned step's named tests |
| P4 | Large and doubled cases expose scaling, including isolated page and packet work. | Growth check |
| P5 | Each signal has a cause or documented uncertainty and an action. A measured improvement, rejected experiment or reason no safe opportunity exists is recorded. | Cost review |
| P6 | No tracked changes or target changes arise from measuring. | `git status --short` before and after in the assigned checkout and read-only target |

## 7. Test strategy

**Pair audit.** Build the base before editing, retain its executables and hashes privately, then
build the candidate with identical Go toolchain and flags. Use `go build -o` with distinct
private destinations for `./scan/cmd/scan` and `./agent/cmd/remediate`. Preserve the initial
baseline through 08. For a sibling landing after another repeat against current integration. Record OS,
architecture, CPU, memory, power mode, browser, revision, exact arguments, target pin, read
inventory, selecting entry IDs, workload counts and output mode. Keep application caches,
background load and storage conditions comparable. Never time under the race detector.

**Cost matrix.** Start with the cases in [design section 6](design.md#6-cost-and-acceptance-measurements).
Use each applicable lane below
with a warm-up per binary and five pairs alternating which runs first. Use an OS process
monitor with elapsed wall time and maximum resident set size. On macOS use `/usr/bin/time -l`
and record RSS in bytes, on Linux `/usr/bin/time -v` and convert KiB to bytes. A separate
live watchdog or operator monitor enforces stops. Post-run timing alone cannot enforce them.

| Lane | Work to time separately | Record |
| --- | --- | --- |
| Scan | `scan --analyze --json --output-dir "" TARGET` with stdout to a private file | Elapsed, peak RSS and JSON bytes |
| Bundle | `scan --analyze --run-manifest --output-dir OUTPUT TARGET` with a fresh destination | Elapsed including read-back, peak RSS, indented findings, HTML, SARIF and manifest bytes |
| Text | `scan --analyze --output-dir "" TARGET` | End-to-end elapsed, RSS and stdout bytes, separate stderr |
| Export | `scan --export-html FILE` and `scan --export-sarif FILE` separately on identical accepted bytes | Per-command time, RSS and output bytes |
| Agent | `remediate scan-packet REQUEST` on the same entry selection, one item, a high-fan-out item and a valid batch | Version, time, RSS, bytes, items, memberships and omissions |
| Page | Cold local open to first usable summary, route-to-card jump, expansion and return | Wall time per task, DOM nodes and heap where available, with and without script |

Use a private inspection request with sorted entry IDs or work IDs from that capture. Report
new v2 versus v1 as a migration comparison, separately from like-for-like v1. Never reuse
work IDs across different byte streams. Use a monotonic timer for UI interactions, record
the event that ends each timer, use the same browser profile and viewport, and time no
network work. For new actions such as the first card jump, record absolute cost until
both builds support that action. Use same-record navigation tasks as a separately labelled
comparison. Measure ten visible jumps, a hidden-target reveal and a filter change. Count
filter traversals separately from cold opening. A blocked UI measurement is unmeasured. Identify unavailable lanes explicitly.

**Membership audit.** Compare every use and finding by ID, status, entry and invocation,
including grouped members. Verify protocol bytes on the step's local stub corpus. Reconcile
report totals under the expected rule. Where source pins differ from older published samples,
measure a fresh pair rather than treating historical figures as the base.

**Growth check.** Use synthetic records owned by the feature tests. Compare 2,000 and 4,000
entries at constant degree, then increase memberships per entry at fixed entry count. Include a
single shared function and one object with many registrations and few tied entries. Exercise up to 100,000
lightweight records in memory in the feature's projection tests, separately from the largest
pinned end-to-end corpus both readers accept. Respect the 512 MiB findings and reference
budgets and the scan limits. Record attempted and actual sizes and reasons for stopping.
An overflow tests a boundary and supplies no successful growth measurement. Count visits or allocations in the changed path and plot or tabulate time
and bytes per record and per edge. Separate sort overhead. Investigate repeated source reads,
per-entry rescans and materialized complements. A time ratio by itself cannot prove complexity.

**Legacy stress control.** Vary wrapper count and unwrapped neighbors independently.
Count saved wrapper use links and sibling IDs separately from new middleware links.
Check a small accepted pair first. For 1,000 wrappers with 2,000 common unwrapped neighbors,
the expected two million sibling references already exceed the existing reader budget.
Use a bounded synthetic budget test and arithmetic for that case, never a full oversized
scan. Verify documented reader rejection, no false success and no expansion of the
legacy lists into repeated report markup. Report the limit separately from candidate growth.

**Cost review.** For each metric show the five raw values, median, range, maximum observed
RSS, exact artifact bytes and `100 × (candidate − base) / base`. Use absolute change when
base is zero. Label a noisy improvement inconclusive if the paired direction reverses often
or the effect disappears on repetition. Recheck signals against a same-build control. Record
one of retain, optimize in this slice, defer with reason, or investigate further. Profile outside
the timer. Try the smallest compatible improvement within scope and repeat the same comparison.
Consider reusing the prepared presentation, interning definitions or skipping allocation of
unselected places. Wider evidence compression stays separate.

### Held-out check

**Why we need this.** A rule that was shaped on an application passes on that application.
Only an application that nobody looked at can show that the rule is general.

**No working application is held out today.** Every pinned application was used to develop
the scanner. One more, a NestJS gateway with three services and a catalog of its weaknesses,
was pinned on 2026-12-17. It was read for this design and the owner wants its GraphQL and
settings detected well. So it is a development and acceptance application for 06 to 09.
Record its first scan before any step changes code. That scan is its only untouched result.

**Pinned by the owner on 2026-12-21 for point 2 below:** the public
[CakePHP RealWorld example application](https://github.com/gothinkster/cakephp-realworld-example-app)
at commit `de154c8c5cbff108b07ad2abe4fc623ec56b5ad8`. It was chosen from its public description only:
no reader names its framework, and its sign-in check is registered once for many routes. Until its
inventory is committed, no agent who works on 06 to 08 reads or scans it. It is not built to be
vulnerable, so it checks registrations and ties, not detection of weaknesses.

| Step | What a held-out application would add | Rule |
| --- | --- | --- |
| 01 to 05 | Nothing. They change no detection and compare each build with its parent on the same input. | None needed. Never write "held out" in their results. |
| 06 and 08 | Whether the collection and the question work on code nobody tuned for. | The rule below. Without a pass, acceptance needs the owner's recorded word. |

1. **Blind fixtures, before the collector exists.** The first commit of 06 holds three small
   applications, one for each language. Each uses an invented registration interface, such as
   `bus.before(check)`. Their author has read only [06 section 0](06-middleware.md#0-capability).
   Their expected rows are written from the source and are not changed afterwards.
2. **One real application, pinned by the owner before the acceptance of 06.** It is public,
   in a supported language, uses a framework that no reader names, and registers at least one
   function for several entries. No agent has scanned it or read it for development.
3. **Its inventory comes first.** A labeller who works on neither the collector nor the
   question, and who has not seen any scan of the application, lists from the source every
   registration, whether its own lines or its object tie it to entries, and the entries behind
   it. For 08 the labeller also writes `runs` and `reach` for each row. The list is committed
   to the local log before the scan and is not changed afterwards.
4. **Then one scan, judged by the rule written here.** Scan it once with the integrated build.
   The points of the [06 pass rule](06-middleware.md#7-test-strategy) apply with their numbers:
   at least nine of ten listed registrations found, no false tie, at most one saved row in four
   clearly not for requests, and at least nine of ten registrations listed as tied get a tie.
   For 08 the points 2 and 3 of its [paid check](08-registration-question.md#7-test-strategy)
   apply to the application's candidates. Every point met is a pass, written “held out: passed”.
5. **A failed point** is written “held out: failed”, with the table, and is reported to the
   owner before acceptance. **When none is pinned,** 06.7 and 08.6 say “not held out”.
   Neither is a pass. Acceptance then needs the owner's recorded word, and the design is not
   called general in any guide. A failed or missing held-out check never passes silently.

## 8. TDD entry point and execution sequence

1. First exercise Pair audit on intentionally mismatched selection metadata. It must refuse a delta.
2. Pin the inputs and capture the base. Store one row per build, sample, lane and repetition.
3. Check membership before interpreting candidate costs. Run the paired matrix and growth check.
4. Recheck improvements and overhead. Review differences with the verifier. Compare 06 against the
   first base. Repeat after 07 and, when it is built, after 08, using the same initial base.
   Keep the checkpoints separate. Use the [held-out check](#held-out-check) at 06 and 08.
5. Attach aggregate results to the owning review. No production skeleton applies.

Example of the reporting format, using illustrative values only.

| Lane | Base median | Candidate median | Change | Interpretation |
| --- | ---: | ---: | ---: | --- |
| Packet time | 200 ms | 176 ms | −12% | Check equivalent membership and repeatability |
| Peak RSS | 100 MiB | 106 MiB | +6% | Investigate allocation and explain the trade-off |

## 9. Definition of done

- [ ] Reading, standards, input pins, baselines and scope verified.
- [ ] P1–P6 recorded with raw evidence and all limitations. Stopped cases remain visible.
- [ ] Independent verifier agrees on comparability and all reported gains.
- [ ] The owning step has the results and any open decision. Log is current.

## 10. Open questions

None on thresholds. Identify the monitoring method at the baseline check. The owner pins the
held-out application before the acceptance of 06, as the [held-out check](#held-out-check) says.

## 11. Run log protocol

Use the ignored series log described in [implementation gates](README.md#implementation-gates).
Read it and the feature contract before resuming. Append under 00 and the owning step with
standards, decisions, phases, deviations, manual evidence locations, issues, recoveries, QA
and verifier results. Never publish a raw capture.

## 12. Agent implementation prompt

```text
Act as measurement lead in the assigned sibling worktree at its root. Read AGENTS.md,
.zazz/specifications/report-shared-code-middleware/00-performance.md, its links, the
assigned feature specification and the shared local series log. Follow section 5.
Check baseline identity, standards, inputs and limits. Run the section 8 sequence offline.
Serialize measurements. Use a helper only for disjoint evidence review. Keep the logs
local. Produce comparable times, peak memory, sizes and an explanation of improvements
and costs for the owning PR. Create no files in the tracked tree. Use an explicitly
labelled fresh verifier with this prompt.
“Read the measurement contract, aggregate rows and private evidence. Recompute deltas,
check the selections, limits, noise and membership. Report PASS or FAIL per criterion,
with evidence and corrections. Change nothing.”
```

## 13. Implementation and review change log

2026-12-16 · Owner direction · Sections 4, 6 and 7 use 5% for investigation and require
checking for improvements. The resource stops remain in force.

2026-12-16 · Cost review · Sections 6 and 7 separate legacy fan-out, new actions and
bounded projection tests from comparable end-to-end measurements.

2026-12-17 · Owner direction on general detection · Section 7 says honestly that no application
is held out, where one is required and how to proceed. Checkpoints follow the new steps 06 to 08.

2026-12-17 · Review pass 1 · The held-out check has a pass rule written before the scan, a
labeller who has not seen the result, and the words “held out: failed” and “not held out”,
neither of which is a pass. The growth case is one object with many registrations.
