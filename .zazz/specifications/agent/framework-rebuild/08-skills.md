# 08 Focused Lead skills

## Capability and scope

Requires 07 for delivery activation, 01–06 for matching guidance.

## Implementation contract

Provide a compact Lead entry and focused strategy cards. Describe authority, data provenance, test proof and closeout once. Assign design, implementation and independent review to the appropriate actors.

Install a focused automation entry, dependency loop and separate Code Scan handoff.
Route mixed runs through an exact combined revision and preserve unresolved work.
Show contributor and operator examples, required pins, retry and completion semantics.
No dependency receipt can substitute for Code Scan evidence.

## Acceptance

Every listed trigger has a small reachable card and a proof obligation. A fresh fixture run follows the router while a held or missing helper stops the affected action.

## Select one remediation strategy

In `agent/assets/remediate/`, update `SKILL.md` to choose the objective and
route the current task. Keep release selection in `references/strategy.md`,
dependency evidence in `references/dependencies.md`, shared design in
`references/migration.md` and Code Scan repairs in `references/sources.md`.
Add `references/substitution.md` for changing libraries and
`references/behavior.md` for the shared regression and PR evidence.
Keep application plans private. Leave the controller, scanner, evidence
formats, signing and publication unchanged.

Run the new `TestInstallRemediationRoutes` in `agent/install/routes_test.go`
with `go test -count=1 ./agent/install`. Both installed copies must route
an upgrade, a substitution, a Code Scan repair, a refactor and a behavior
check to their own instructions. Check the linked evidence requirements.
Review mixed cases with and without the integrated handoff. Require the
original backlog and fresh final evidence for combined work. Explicit
source-only work cannot establish dependency readiness.

## Batch review before integration

Both installed source guides must distinguish the selected batch from the
full verification history. Require independent job records, preserve each
pinned checkout and read the original work state before reporting credit.
Keep final verification on a separate integrated execution. Preserve the
[verification contract](../../scan/remediation-reporting/08-rescan-verification.md)
and existing receipt format. Exercise both installed copies with
`TestInstallRemediationProofBoundaries` and replay
`TestScanRepairRescanIndependentAcceptance` for exit zero without credit
and a held selection with an accepted repair elsewhere.

## Implementation and review change log

The owner placed the pilot workflow in the Zazzles checkout. Keep the
build and intake exercise separate from installed application instructions.

Pilot review showed that the source guide went directly from comparison to
final verification. An accepted item elsewhere in history can make the
total positive. Require the batch and per-item checks above.

The owner requested focused instructions by change type. Share refactor
design and test evidence across strategies so each path keeps the same
proof requirements. Verify both installed entry points against the same cases.

Independent review identified possible confusion between regression failures
and signed observations, and between source scope and dependency actions.
`TestInstallRemediationProofBoundaries` checks the two passing signed runs,
the source-only limits and final capture and Audit requirements in both copies.

## Disappearing investigations

Update `agent/assets/remediate/references/sources.md` to distinguish
investigation review from removal and repair acceptance. Keep the original
action and work ID. A missing Review claim must stay held even with a
review disposition. Run `TestInstallSourceDisposition` in
`agent/install/source_navigation_test.go` for both installed copies and
`TestMissingInvestigationCredit` in the new
`agent/internal/codescan/missing_investigation_test.go` against the existing
verifier. Contrast absent and reviewed investigations with an eligible
repair removal. Preserve coverage and proof gates. No verifier changes.

## Target standards

Consult the target standards index for matching paths or activities. Load
only applicable standards. Give agents a focused guide under the installed
docs for editing project settings and exact field aliases. Use the reviewed
backend role, including opaque aliases, to select the fields for a known
logging operation. Keep the template, test oracle and evidence independent.

## Deterministic event policy

Add a read-only logging-check command. Read only the selected project
settings and field catalog with strict bounds. Generate one exact Scan check
from a reviewed selector, approved names and constant event template.
Never consume live values or perform runtime interpolation. Fail privately on
unknown names, malformed files or mismatched policy. Test omission, fixed
markers, opaque names, tax identifiers, symlinks and ambiguous configuration.
Exercise the installed binary and both sides of the known login case.

## Select a design and verify the original operation

Route local contract restorations to the PR rationale and strategy. Use the
[target design contract](target-specs.md) for complex changes. Prefer one
recommended solution unless meaningful tradeoffs require independent sibling
drafts. Keep the owner's merge decision separate from implementation.
Require per-use judgment checks and a fresh eligible rerun after resolving
a gate. Distinguish skipped uses from disappearance and keep missing evidence
open. Include project customization examples. Check both installed copies
with `TestInstallRemediationProofBoundaries` and replay the verification cases.

## Select work independently of evaluation

For Code Scan, restrict implementation to authorized repair items from
[bound intake](../../scan/remediation-reporting/06-agent-intake.md#intake-contract)
and eligible investigation items that [triage](#triage-investigation-items)
found need a change.
Keep evaluation material separate before loading project context. Require a
fresh implementation context after exposure. Rebuild and rerun reporting
after scanner changes. Preserve earlier evidence and all caller obligations.

Update `agent/assets/remediate/SKILL.md`, its `references/sources.md` and
`references/behavior.md`, `agent/assets/zazzles-spec-builder/SKILL.md` and
the editable `agent/install/standards/sensitive-data-logging.md` seed.
Avoid assuming paired variants. Keep installation ownership, selection
logic, verification, dependency policy and acceptance authority unchanged.

Run `TestInstallEvidenceOnlySourceHandoff` in `agent/install/source_navigation_test.go`
against both installed guides and the seed. Run
`TestScanInspectSelectionUsesOnlyNativeEvidence` in `agent/cli/scan_test.go`
with and without unrelated labels. Require identical response bytes, the
same protected control and exclusion, and zero repairs even when a label
targets the protected use. Reject a label-only bundle and extra request
keys with empty stdout. Direct invocation of either installed spec builder
must follow the source handoff before opening project files and require a
fresh design context after exposure.

2026-12-14 · Owner review · The previous guidance assumed an evaluation
environment. Require a source-backed handoff for ordinary projects and
repeat the installed and native controls above.

## Triage investigation items

Code Scan surfaces potential vulnerabilities. The remediation agent decides
during remediation whether each surfaced item needs a change. Add a triage
section to `agent/assets/remediate/references/sources.md` before repair
selection, link it from work selection and the intake step, and route
`SKILL.md` and `agent/assets/zazzles-spec-builder/SKILL.md` to it. Both
installed copies come from these assets. Keep the guidance generic.

Decide eligibility from saved Scan evidence only. Triage requires
`scan-inspect --evidence`; the agent joins each item's `use_id` to its
`judgments` row. By owner decisions on 2026-12-14 the scope is deliberately
limited to the MongoDB document operation and the Mongoose operation
contracts: the item's `kind` is `nosql_query_candidate` and the row's
`api_model_id` is `mongodb-document-query-v1`, `mongoose-model-query-v1`,
`mongoose-model-query-v2`, `mongoose-path-id-objectid-v1` or
`mongoose-find-by-id-objectid-v1`. The kind alone is not enough, because the
scanner also gives that kind to verified ORM filter-object calls
(`prisma-filter-object-v1`) and MarsDB collection calls
(`marsdb-collection-v1`). Those items, every other kind (including judged
SQL and XSS Review items) and rows with a null `api_model_id` keep the
earlier rule and stay open until fresh Scan evidence supports a repair.

The triage operation list in `sources.md` is the only place that sets the
scope. A later per-analyzer decision adds an entry there and updates
`TestInstallInvestigationTriageKindScope`, `docs/agent/code-scan-evidence.md`
and this contract.

An item of a listed operation is eligible when binding is `bound`, `action` is
`investigate`, `status` is `needs_review`, `needs_evidence` or
`supported_potential`, `assessment_state` is `completed` and the row shows
`completed` or `reused` from a completed origin. A false
`execution_complete` means a partial judgment. It stays inconclusive for
verification; triage records it as a limit and the agent's own reading
covers the unexamined paths. The agent records the item's holds and
blockers, including `coverage_incomplete`, with the disposition. Items whose
assessment did not run (`not_run`, `failed`, any skip gate including
`evidence_gate` and `observation_only`) are not eligible by default. The
operator makes them eligible by resolving the recorded reason and running
the eligible judgment, then triaging the fresh capture.

Each eligible item gets one disposition. `repaired` follows the repair-item
rules: permission, a behavior test that fails before and passes after, and
the smallest supported change. `no_change` needs a test pinning the
protective behavior, a negative control that fails without the protection
and a one-paragraph reason citing lines. `needs_owner` records a question
about intended scope, ownership or business rules that the evidence and
project standards do not state. For each caller the agent also states
whether a plain, well-typed request value can reach data or effects the
route appears meant to restrict. An unclear intended scope is `needs_owner`.
A reachable restricted value is a separate observation and adds no scan work.

Keep the original `work_id`, `status` and `action`. Triage never rewrites
scanner evidence and never makes an investigation a repair item. A
disposition is the agent's claim. Every triaged item stays open, with the
disposition attached, until the independent `investigation` disposition,
independent verification and a comparable rescan accept it. An item the
scanner still reports stays open regardless; a missing report closes nothing.
Evaluation isolation, protected controls and the rule that a missing finding
or zero count closes nothing stay unchanged.

The default intake does not expose the operation contract, so add one
additive field under `--evidence` only: each `judgments` row carries
`api_model_id`, the `api_model.id` saved on that use in `findings.json`, or
null when absent or not a safe label. Default output bytes stay identical
under [06](../../scan/remediation-reporting/06-agent-intake.md#per-use-judgment-evidence).
The schema lists the field as optional so earlier saved responses stay
valid. `SKILL.md` keeps repair eligibility with Go; triage eligibility
follows the source handoff using the fields Go reports.

Acceptance: run `TestInstallInvestigationTriageEligibility`,
`TestInstallInvestigationTriageKindScope`,
`TestInstallInvestigationTriageDispositions` and
`TestInstallInvestigationTriageRecord` in
`agent/install/triage_guidance_test.go` against both installed copies and
both spec-builder copies. Run `TestIntakeJudgmentOperationContract` in
`agent/internal/codescan/intake_judgment_test.go` for a MongoDB document
use, an ORM filter use of the same kind, an unmodeled use and an unsafe
label, and `TestScanInspectJudgments` in `agent/cli/scan_test.go` for the
field on saved evidence and unchanged default output. Each fails on the assets before this change. They
pin the eligibility rule and its placement before repair selection, the
operation list read from its bullets only as the exact eligible set, with an
ORM filter and a MarsDB collection of the same kind, an unmodeled use and
judged SQL and XSS Review items excluded, the
not-eligible-by-default rule and operator step, each disposition's proof,
the scope question, the triage record, verification wording and the
existing isolation rules. Existing installed-content tests stay green.
Update the triage path in `docs/agent/code-scan-evidence.md`.

2026-12-14 · Owner decision · Code Scan should surface potential
vulnerabilities rather than suppress them for fewer false positives. The
remediation agent decides whether a surfaced item needs a repair. A pilot
surfaced every known vulnerable NoSQL route in one application, but about
a fifth stayed in Review and never reached an engineer. Clean repair
agents given five actually safe items declined to change all five and
proved it with tests. Repairs that removed operator injection still left
another user's records reachable with an ordinary value, which the scanner
evidence did not mention. Add the triage path above.

2026-12-14 · Owner decision · Limit triage to NoSQL document-operation
findings for now. Other finding types keep the earlier rule until each
analyzer is tuned. Express the limit from saved evidence in one list.

2026-12-14 · Independent review · `nosql_query_candidate` also covers ORM
filter objects, which are outside the owner's scope. Gate on the use's
saved operation contract, exposed as `api_model_id` under `--evidence`.
Require `--evidence` for triage, treat partial judgment as a recorded limit,
record holds and blockers, keep every triaged item open until independent
acceptance, and qualify Go's eligibility role in `SKILL.md`.

2026-12-14 · Owner decision · Triage also covers the Mongoose operation
contracts `mongoose-model-query-v1`, `mongoose-model-query-v2`,
`mongoose-path-id-objectid-v1` and `mongoose-find-by-id-objectid-v1`, all
of kind `nosql_query_candidate`. ORM filter objects
(`prisma-filter-object-v1`), MarsDB (`marsdb-collection-v1`), every other
kind and rows with a null `api_model_id` stay excluded. The Scan
JavaScript analyzer assigns the first two and the last to
`nosql_query_candidate` uses (`langjs/checks.go`,
`langjs/mongoose_query_context.go`, `langjs/mongoose_path_id.go`). No
current analyzer assigns `mongoose-path-id-objectid-v1`. Scan still
defines it as a NoSQL contract (`analysispacks/nosql.go`) and its report
and judge code handle it for that kind, so a saved report can carry it.
`TestInstallInvestigationTriageKindScope` asserts the exact eligible set.

## Repair scope, ordinary input and document queries

Update `agent/assets/remediate/references/sources.md`, the source of both
installed copies:

- Add "Read the packet" before triage: record `coverage_incomplete` as the
  operator's work, give `group` and `same_operation` members their own
  repairs and plan `linked` items on one handler together.
- Move the reach question from triage into "Choose the repair" so it
  applies to every item. The agent looks for the intended limit in the
  project's own code, applies one consistent limit with its own failing
  test and names the route it came from. Missing or contradictory evidence
  keeps the injection repair, gives `needs_owner` with the plausible answers
  and an expected-fail test, and never reports the item as simply repaired.
  Every item ends with a triage disposition. Triage links to the rule.
- Add "Keep ordinary input working": build the allowed set from what the
  project sends, stores, documents or handles in a sibling route and test
  each ordinary form. Operators, stages, field names and names of existing
  things follow a list held in code, never a blocklist. A caller-invented
  name is built in code from a required fixed prefix only this route
  writes plus the value limited to letters, digits and a few safe
  separators, without a format the project never stated. An incomplete
  ordinary set gives the narrowest shown set and `needs_owner`.
- Add "Prove the result": `no_change` on a bound repair item with the
  triage proof, structural plus ordinary-behavior proof when no harmless
  input shows the weakness, and how to run a negative control.
- Route "Query parameters" to a new starter standard,
  `agent/install/standards/document-queries.md`, embedded, seeded and
  indexed like the others. Each rule has one desired and one not-desired
  example with illustrative names. Its value rules agree with the scanner's
  MongoDB recommendation in `scan/internal/report/answer_guidance.go`: a
  type check before every compared or stored value, `$eq` protects only in
  a query filter (including a `$match` stage without `$expr`), and inside
  an aggregation or update-pipeline expression the value is wrapped in
  `$literal` even after the type check. A checked number or boolean needs
  no wrapper only in `$set` and `$addFields`.

The installer seeds only missing starters. A refresh of an earlier
installation adds `document-queries.md`, asks the owner to review routes and
leaves the existing index and every existing standard unchanged, edited or
not. No installer code changes beyond embedding the file.

Acceptance: `TestInstallRepairScopeQuestion`,
`TestInstallRepairBehaviorAndProof`, `TestInstallPacketReading`,
`TestInstallDocumentQueryStandard`,
`TestDocumentStandardRefreshKeepsProjectStandards` and
`TestDocumentStandardMatchesScannerAdvice` in
`agent/install/repair_scope_guidance_test.go` fail on the assets before this
change and pass after it for both installed copies.
`TestInstallInvestigationTriageDispositions` now checks the triage link to
the reach question. The standards tests include the new file. Update
`docs/agent/installing.md` and the triage path in
`docs/agent/code-scan-evidence.md`.

2026-12-15 · Engineer reports · Engineers who used the installed guidance
on scanner packets differed on bound repair items whose scope was unclear:
one applied the limit a comparable route showed, others left an open
question although such a route existed. Two chose allow-lists narrower than
what existing callers send. Add the rules above. Reading: the brief's
`needs_owner` and `no_change` for repair items use the triage disposition
vocabulary, so every item now ends with one of the three dispositions; the
negative-control wording is read as "stash nothing and leave saved copies
alone; edit the working file and restore it from a copy made just before".

2026-12-15 · Independent review · A guess rule that preferred blocking the
weakness over an allow-list invited stage blocklists and name rules that
fail on later collections; replace it with the allow-list rules above. A
`$match` stage without `$expr` is a query filter, where `$eq` protects and
`$literal` is unknown. Limit the number-or-boolean exemption to `$set` and
`$addFields`. State that limiting reach makes an item `repaired` and that
`no_change` needs a "no" to the reach question. Limit structural proof to
poor practice and converted values. Word `linked` as independent claims on
the same operation. A new test ties the standard's value sentences to the
scanner's MongoDB recommendation.

2026-12-15 · Independent review r2 · Filtering characters or checking
existence still lets a caller name something the application uses later,
so a caller-invented name requires a fixed prefix, in the guide and in the
standard's names rule. A triage `no_change` needs the reach answer no. The
scanner's `expression_text` action now limits the number-or-boolean
exemption to `$set` and `$addFields`, and the drift test covers it.

## Build tools and reconcile the baseline

Route the product's `AGENTS.md` to a repository-only exercise. Build
the two Go tools, run the synthetic shared-helper control and check the
native pair against the complete work list. Account for folded callers
before focusing a repair. Keep the independent job, model, evidence and
final verification requirements unchanged. Document the reusable pilot
objective, separate product and application drafts, first-run proof and
fresh repeat after product changes. Track coverage and independent outcomes
by application, language, framework and tool revision. Require explicit
limits on cross-project claims. No scanner or verifier changes.

Execute the Bash blocks in `docs/agent/scan-remediation-iterative-improvment-guide.md` from a clean
product root. Verify with `agent/install/install.sh install --target` on
a disposable directory that neither installed copy includes the pilot
guide or links to it. Require two work items, one folded member and two unrun assessments.
Dropping one item must fail reconciliation. Repeat the comparison on a
validated zero-use control with no findings array. Expect zero matched
items and no implied repair credit. Repeat
`TestScanInspectSelectionUsesOnlyNativeEvidence` in `./agent/cli` to
confirm that unrelated labels cannot select work.
