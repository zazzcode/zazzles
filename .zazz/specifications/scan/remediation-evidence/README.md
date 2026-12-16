# Remediation evidence: what a repair agent needs from a saved Code Scan

This series specifies the facts Code Scan and `remediate` add so that a repair agent can act on a finding
from the saved evidence alone. It builds on the
[Code Scan reporting for remediation](../remediation-reporting/README.md) stack (01 to 08), which made the saved pair
(`findings.json` plus `scan-run.json`) the evidence authority and gave the Agent read-only intake, comparison and
verification. That stack answers "which caller and operation, was it covered, what stands between a changed report
and a verified repair". This series answers the implementer's question: "what exactly do I change, where, and how
will a rescan recognize the change".

## Why

A remediation pilot gave clean repair agents only scanner evidence, source and project standards, and verified the
repairs independently. The lead assembled each hand-off by hand. Several repair problems trace to facts the scanner
had, or could compute from syntax, but did not report. Stated generically:

| Observed problem | Missing fact | Slice |
| --- | --- | --- |
| The lead joined `findings.json` to the intake by hand: a work item has hashed IDs and spans but no path, entry name, title, summary or recommendation | A packet per work item from the saved pair | [01](01-work-item-packet.md) |
| Claims carry `operand_unrecorded`; the agent is not told whether the request value lands as a value, a key, a field or collection name, expression text or a pattern, and comparison cannot link a repaired operation to its original | Operand position on the claim | [02a](02a-operand-positions-record.md), [02b](02b-operand-positions-presentation.md) |
| Correct repairs were not recognized by the rescan (allow-list lookup, URL parse with origin check, sanitizer, script-context escaper) and stayed in Review; bound SQL parameters were recognized | Per-finding list of the protection forms a rescan can record, from a catalog tied to the recognizers | [03a](03a-protection-catalog.md), [03b](03b-protection-forms-per-finding.md) |
| The operation sat in a shared helper; agents found the other callers themselves and patched each route | Callers that reach the same operation or helper | [04](04-callers-and-siblings.md) |
| Agents found the fix by reading a sibling route that performs the same operation safely | Comparable operations with their saved status | [04](04-callers-and-siblings.md) |
| A functional regression came from not knowing what an ordinary client sends and what the route returns | In-repository client call sites, response contract and request fields read | [05](05-route-usage.md) |
| Agents reused existing helpers and libraries only after discovering them; allow-lists admitted secret fields | Matching helpers already imported, the sensitive-field census, tests that reach the route | [06](06-repair-inventory.md) |
| The intake returned 936 `coverage_incomplete` holds for 435 items, with subjects an agent cannot act on | Hold triggers and an assessed marker in the packet; a true label for incomplete judgments | [01](01-work-item-packet.md), [07a](07a-judgment-incomplete-label.md), [07b](07b-skip-gate.md) |
| Confirmed findings carried Review advice, and every NoSQL finding got one fixed action list whatever the model answered | Advice from the final status and the saved `request_control` answer | [08](08-advice-follows-judgment.md) |

The numbers in this table come from one application. No specification in this series uses an application, route,
helper or field name from any sample in runtime logic, prompts, defaults, installed assets or tests.

## Binding owner direction

These rules apply to every slice. Each specification restates them as invariants only where they constrain a
decision.

1. **Recall first.** The scanner surfaces; the decision model and the remediation agent decide. Go settles what
   syntax can settle and includes the right source.
2. **Literal truth.** Every reported observation is true of the lines it cites. It says what was read
   (`lines_read`, `scope`, a bound) instead of asserting an absence beyond it. "Not found within the bound" is a
   different record from "absent".
3. **No sample names.** No application, route, helper, field or collection name from any sample appears in runtime
   logic, prompts, defaults, installed guidance or test fixtures. Fixtures are synthetic.
4. **Isolation.** Answer keys, expected findings, prior solutions and evaluation material stay out of anything
   installed and out of every packet. The Agent commands read only the saved pair (and, for binding, the Git objects
   06 already reads).
5. **Reported, not sent.** A new fact is saved and presented. It is sent to the decision model only when a
   specification says so and follows the
   [wire version rule](../../../../docs/scan/interpreting-results.md#evidence-wire-versions-and-historical-judgments):
   a change to request content invalidates replay and needs a version change and a paid re-measure. Every slice in
   this series decides "reported only"; each states it and carries a request-bytes-unchanged test.

## Slices, order and release recommendation

The order is by effect on the pilot outcomes. Release slices come first.

| Slice | Delivers | Module | Depends on | Recommendation |
| --- | --- | --- | --- | --- |
| [01 Work-item packet](01-work-item-packet.md) | `remediate scan-packet`: everything an implementer needs for one work item from the saved pair, including hold triggers, the judgment view and same-site callers | Agent | The 06 intake command | **1.0.0 release.** Removes the manual join every hand-off needed; no scanner change. Merged into `stage` ([PR #211](https://github.com/zazzcode/zazzles/pull/211)) |
| [07a Judgment label](07a-judgment-incomplete-label.md) | `judgment_incomplete_both` instead of `judgment_lost` when neither capture has a complete judgment | Agent | None | **1.0.0 release.** One switch case makes a comparison reason true; no outcome changes. Merged into `stage` ([PR #225](https://github.com/zazzcode/zazzles/pull/225)) |
| [02a Operand positions: record](02a-operand-positions-record.md) | `uses[].operand_positions`, claim roles from the saved record, Agent reader, comparison rule | Scan + Agent | None | **Parked** ([decision](../remediation-strategies/README.md#effect-on-earlier-work)). Was: **1.0.0 release.** Must ship as one PR so same-tree baselines keep relating across the upgrade |
| [02b Operand positions: view](02b-operand-positions-presentation.md) | HTML, SARIF, recommendation action, packet field, guidance | Scan + Agent | 01, 02a | **Parked** ([decision](../remediation-strategies/README.md#effect-on-earlier-work)). Was: **1.0.0 release** with 02a |
| [03a Protection catalog](03a-protection-catalog.md) | JS/TS catalog of protection forms, catalog-driven XSS table, drift tests, no outcome change | Scan | None | **1.0.0 release.** The base 03b needs. Merged into `stage` ([PR #225](https://github.com/zazzcode/zazzles/pull/225)) |
| [03b Protection forms per finding](03b-protection-forms-per-finding.md) | `uses[].protection_forms`, saved catalog rows, action, SARIF, packet, guidance | Scan + Agent | 01, 03a; 02a for slots when present | **Absorbed by the strategy cards** ([decision](../remediation-strategies/README.md#effect-on-earlier-work)). Was: **1.0.0 release.** Tells the agent before a repair which forms a rescan can record |
| [04 Callers and siblings](04-callers-and-siblings.md) | (a2) helper call sites; (b) comparable operations with status | Scan + Agent | 01; (b) on [document scope 3](../document-scope-3-filter-peers.md), which is stopped | **Follow-up.** (b) is blocked, (a2) is open. Same-site callers already ship in 01 |
| [05 Route usage](05-route-usage.md) | Client call sites, response exits, request fields read | Scan + Agent | 01 | **Follow-up.** New JS/TS analysis with its own bounds |
| [06 Repair inventory](06-repair-inventory.md) | Imported protection libraries and verified helpers, sensitive-field census, tests that reach the route | Scan + Agent | 01, 03b | **Follow-up.** Needs the 03b saved rows. 03b was absorbed, so decide first where they come from |
| [07b Skip gate](07b-skip-gate.md) | The skip gate on the saved use, shown in findings, HTML and SARIF | Scan + Agent | None | **Follow-up.** The packet already shows the gate from the manifest |
| [08 Advice follows judgment](08-advice-follows-judgment.md) | Recommendations built from the final status; confirmed document and SQL text records get actions for their `request_control` answer | Scan | None | **1.0.0 release.** Report text only. Merged into `stage` ([PR #225](https://github.com/zazzcode/zazzles/pull/225)) |

The author's starting view was "01 to 03 release, 04 to 07 follow-up". The code changes it in two places. Callers
that reach the same operation site are already in the saved report (equal sink file and byte span across uses), so
that part of 04 costs nothing in the scanner and ships in the 01 packet. And the comparison reported
`judgment_lost` when neither capture had a complete judgment, before 07a corrected that label on its own.

## Shared contracts

### Saved fields and versions

- New scanner facts are optional, additive top-level fields on `uses[]` or on the report in `findings.json`, never
  fields inside family facts or the assessment, which reach requests or the saved-assessment checks. The
  [JSON Schema](../../../../docs/scan/schema/zazzles.scan.findings.v4.schema.json) and both readers accept additional
  fields there, so `schema_version: 4` and `presentation_version: 7` stay. Each slice adds its projection to the
  schema and [saved findings](../../../../docs/scan/findings-schema.md) and a saved-validation rule in both readers.
- Top-level use fields are outside the Use ID inputs (`scan/internal/parse/entry_context.go`) and outside requests
  (`scan/internal/judge/bundle.go` builds requests field by field), so Finding IDs, Use IDs and request bytes stay.
- `scan-run.json` (`zazzles.scan.run/v1`) is closed; no slice adds a manifest field.
- `findings.json` is never regenerated. New facts exist only in reports written by a build that has them. At scan time
  `report.Enrich` builds recommendations, so a new report's saved recommendations, and its HTML, include the new
  actions. A native saved report renders HTML from its saved findings without `Enrich`, so older reports render as
  before. SARIF export re-runs `Enrich` and shows an action only when the saved use carries the field it needs.
- The claim descriptor stays `claim/v1`. 02a fills operand roles that were empty and adds no descriptor field.

### Agent exposure

- `scan-inspect` default and `--evidence` output stay byte-identical; 01 commits golden outputs first. New facts reach
  the agent through `scan-packet` (01); 02b, 03b, 04, 05 and 06 add packet fields and therefore depend on 01.
- Every Agent command keeps the [shared limits](../remediation-reporting/06-agent-intake.md#shared-agent-limits-and-results).
- The Agent re-derives claim descriptors from saved uses and compares them with the manifest. 02a changes descriptor
  content, so scanner and reader change in the same PR; the unchanged-identity rule changes in that PR too, and a pair
  written without `operand_positions` keeps validating because roles derive exactly as today when the field is absent.

### Installed guidance

Installed guidance lives in `agent/assets/remediate/` and is checked by `agent/install/*_test.go` in both installed
copies. A slice that changes it names the reference file and the install test. Guidance tells the agent which packet
field to read and what it does not prove; it never names a sample or a finding count.

## Branches and review order

Integration branch `stage`. Every PR starts as a draft and needs human review; agents never merge. One PR per slice,
in the worktree the owner assigns. 01, 07a, 03a and 08 are merged; the last three came to `stage` together in [PR #225](https://github.com/zazzcode/zazzles/pull/225).

| Slice | Branch | Base |
| --- | --- | --- |
| 01 | `agent-scan-packet` | `stage` |
| 07a | `agent-judgment-incomplete-label` | `stage` |
| 02a | `scan-operand-positions` | `stage` |
| 03a | `scan-protection-catalog` | `stage` |
| 02b | `scan-operand-positions-view` | the later of `agent-scan-packet` and `scan-operand-positions`; `stage` once both merge |
| 03b | `scan-protection-forms` | the later of `agent-scan-packet` and `scan-protection-catalog`; `stage` once both merge |
| 04, 05, 06, 07b | named in each specification | `stage` after their dependencies merge |
| 08 | `scan-advice-follows-judgment` | the current stack tip (`scan-protection-catalog`); `stage` once it merges |

Topology: 01, 07a, 02a and 03a are independent sibling PRs. 02b and 03b stack on two parents each; when both parents
have merged they rebase on `stage`. Unmerged dependencies outside this series (document scopes 2 and 3) have no PR
number yet.

## Agent implementation rules shared by every slice

- Verify `pwd`, `git branch --show-current`, `git status --short --branch` and `git worktree list` before editing;
  work only in the assigned worktree ([AGENTS.md](../../../../AGENTS.md#worktree-location)). Preserve unrelated changes.
- Every agent started gets an explicit model; its description starts with the model, for example
  `[sonnet] packet implementer`; every progress and final report has an agent, role and model table. Opus for the
  lead, reviewers and any phase marked for it; Sonnet for fully specified phases. No subagent gets a worktree or
  clone; subagents own disjoint files and phases that share a file run in sequence.
- Run log: `.zazz/ephemeral/remediation-evidence-run-log.md`, one section per slice, append-only: standards
  verification, owner answers, phase commits with command outcomes, deviations, evidence paths, review findings.
- No paid model call is needed to implement any slice.
- Gates: `go build ./...`, `go vet ./...`, the slice's named tests with `-count=1`, `go test -race` on changed
  packages, gofmt on changed Go files only, and `go run ./tools/mdlint -all` on each changed Markdown directory.
- Shared halt conditions: an open question unanswered; the same test failing three times in a row; a file outside
  the slice's list; a judge request byte or Use ID changing; a sample name needed to make a test pass; a standard not
  named in the slice matching the file list.

## Lead defaults recorded 2026-12-14

Under the owner's direction, and open to the owner's revision: packet prose and repository-relative paths included,
packet private like `findings.json` (01); slot-only claim identity, rendering context as a role derived only from the
saved record, one-sided role absence accepted by the unchanged-identity rule, no new reviewed role transitions (02a);
not-recognized forms listed with no-fact fixtures, field named `protection_forms`, rows saved at report level, field only
in reports from a build with the catalog (03a, 03b); test locations opt-in (06).

## Implementation and review change log

2026-12-14 · Series drafted from the remediation pilot review. No implementation started.

2026-12-14 · Independent review r1 · Split 02 into 02a and 02b, 03 into 03a and 03b, and 07 into the standalone 07a
label fix and the 07b scanner follow-up; moved the packet's hold and judgment views into 01. Corrected the rendering
statement (older saved reports render HTML without `Enrich`), the dependencies on 01, and the 07a rationale. Recorded
the lead defaults above.

2026-12-14 · 07a implemented · Branch `agent-judgment-incomplete-label`, stacked on the current stack tip rather
than `stage`. Awaiting independent review and a draft PR.

2026-12-15 · 03a implemented · Branch `scan-protection-catalog`, stacked on `agent-judgment-incomplete-label`.
Rows narrowed to the recognizers; readings recorded in the 03a change log. Awaiting independent review.

2026-12-15 · 08 added and implemented · Branch `scan-advice-follows-judgment`, stacked on `scan-protection-catalog`.
A pilot showed recommendations that did not follow the assessment; report text only.
