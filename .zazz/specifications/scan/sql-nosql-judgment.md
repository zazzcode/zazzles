# SQL and NoSQL injection judgment

## Outcome and authorization

The user requests improving and running scan until SQL/NoSQL judgments are useful against known
Juice Shop answers, before logger-leak work. Use this same worktree, without manual verdict overrides.
The selected article is external evaluation evidence, not detector/model input.

## Scope

- Distinguish field validation, construction practice, and actual injection protection in typed assessments.
- Add an injection-specific semantic question for SQL/NoSQL uses; numeric conversion, verified binding,
  and enforcing constraints may protect syntax independently of the practice standard.
- Assemble bounded automatic source/binding/handler/middleware/control evidence for modeled query uses.
  Reuse existing checked-mode machinery and add verified MarsDB/MongoDB collection provenance.
- Require complete claim evidence and a completed injection-specific judgment before reporting a
  source-supported definitive vulnerability. Keep unresolved calls/paths/bindings Review; no route-name,
  challenge-label, manual-verification, or answer-file rules.
- Red marks scanner-supported vulnerability, orange construction practice, blue Review, green scoped
  protection. Upgrade one SQL issue instead of double-counting the same operation's practice finding.
- Reproduce login/search SQL and documented NoSQL expression/document cases plus safe/unknown controls.
  NoSQL document cases lacking established operator/type behavior remain explicit until evidence resolves.
- Per-alternative output constraints distinguish numeric/constant conditionals from raw-input siblings;
  native conversions require verified unshadowed bindings. Inconclusive is the human uncertainty label.
- Product analysis rules live under root `docs/analysis/`; `.zazz/` owns internal design/SDLC records.
- No target execution/exploitation. Offline tests first; at most six initial live OpenAI Decisions
  requests using gpt-6-luna, with no retries/fallback. Track calls/tokens; stop for unexpected provider errors.

## Acceptance

- Tests distinguish raw SQL, bound SQL, ORM values, numeric/allowlisted expression values, untrusted
  NoSQL selectors, fake same-name APIs, missing sources, guards, library bindings, and incomplete evidence.
- Injection answers are separate from practice protection; poor practice can coexist with protected syntax.
- Provider schemas reject missing/duplicate/invalid answers; legacy non-query question handling remains valid.
- Snapshot provenance and untrusted source/comments are retained; expected challenge outcomes stay outside bundles.
- Known-target runs record actual statuses, blockers, usage, and residual limitations. No red findings are
  manufactured to satisfy acceptance; unresolved cases require concrete diagnosis and follow-up implementation.
- JSON/HTML/SARIF share the verdict and preserve raw model answers and practice/validation evidence.

## Execution

Use the existing [execution discipline](../../docs/agent-execution-discipline.md),
[testing](../../standards/testing.md), [code structure](../../standards/code-structure.md), and
[report design](../../architecture/reporting-and-sarif.md). Keep bounded evidence and progress in ignored
`.zazz/ephemeral/sql-nosql-judgment-run-log.md`. No PR or merge; preserve unrelated existing edits.

## Implementation and review change log

### 2026-11-01 — Branch constraints and documentation ownership

User steering requests fixing a protected-control false positive, Inconclusive terminology, and
root product analysis guidelines. Added per-output numeric facts with nested/shadowed controls,
balanced question wording, public analysis guides, and internal query design. Protocol is v8.
The focused live pair now distinguishes protected and vulnerable conditionals while preserving
Juice Shop detection. Full latest-protocol corpus validation and final target reports remain pending;
logger-leak is handed off for a new session. See the [calibration record](../../evaluation/juice-shop/query-judgment-calibration.md).

### 2026-12-14 — MongoDB driver operand facts (branch `scan-nosql-request-control`)

**Request.** Improve NoSQL judgment of native MongoDB driver records (contract `mongodb-document-query-v1`, protocol
`document-operation-v2`) from a judged baseline: 43 of 54 vulnerable routes Confirmed, 11 in Review, 15 of 67 safe
routes Confirmed. Generic patterns only; no application, route, file or helper names in runtime logic or prompts.

**Diagnosis.** In 25 of the 26 wrong records the needed source was already in the request; the judge (one pass, no
reasoning tokens) did not take the step. One false confirmation lacked a definition: a constant `Map` used only through
`has` and `get`. Details and counts stay in the run log.

**Scope.**

- Evidence: a module-level value declaration used only through a member that resolves to nothing is sent as a
  referenced definition (`langjs/referenced_definitions.go`).
- Facts: `langjs/document_operand_facts.go` records the syntax facts listed in the
  [NoSQL analysis guide](../../../docs/scan/analysis/database-injection.md#native-mongodb-driver-operations) under
  role `document_operand_facts`; `judge/document_operation.go` sends them as `scanner_facts` with one task sentence.
- Unchanged: questions, choices, protocol version, policy, other contracts and families. A record with no fact and
  no new definition sends the same bytes.

**Acceptance.**

| AC | Criterion | Status |
|---|---|---|
| N1 | Offline twins: each fact appears on its vulnerable form and not on its safe twin; safe helpers the scanner does not model get no fact and stay in the source | Met: `TestDocumentOperandFacts`, `TestDocumentOperandFactsThroughHelpers`, `TestDocumentOperandFactsLeaveSafeHelpersToTheModel`, `TestReferencedDefinitionsMemberFallback` |
| N2 | The request carries `scanner_facts` only when there is a fact; the policy maps answers as before | Met: `TestDocumentOperationScannerFacts` |
| N3 | On the baseline corpus, only records with a fact or a new definition change their request | Met offline: 18 of 128 requests changed, 110 byte-identical |
| N4 | Paid check (owner's standing live check): no vulnerable route Protected; true Confirmed not below the baseline; false Confirmed not above it | Met by round 1 (`d2675406`): vulnerable Confirmed 43 to 48 of 54, safe Confirmed 15 to 14 of 67, none lost, none Protected |
| N5 | `go build`, `go vet`, `go test ./scan/...`, gofmt on changed files, Markdown lint on changed documents | Met before the paid check |

### 2026-12-14 — Round 2: what a value can be at the call

**Reading of round 1.** Facts that stated the consequence for the value ("it can be any JSON value") moved the
answer; facts that left that step to the model (a check that does not stop, a catch that keeps the value, an
unchecked sibling) lowered `data_only` without moving it. Round 2 states the shape a value can have at the
call, or what a helper on its way does to keys, where the syntax settles it. The facts are listed in the
[NoSQL analysis guide](../../../docs/scan/analysis/database-injection.md#native-mongodb-driver-operations).

**Not done, and why.** No question split per value: the provider protocol takes a fixed set of closed
questions per request, a per-value split would need a protocol version, variable question names and new
policy, and spec 19 measured that part questions combined by policy cleared 20 vulnerable routes. The
query-language note is unchanged, so 96 of 128 requests stay byte-identical. Request count stays one per record.

| AC | Criterion | Status |
|---|---|---|
| N6 | Offline twins for each round-2 fact | Met: `TestDocumentOperandShapes` |
| N7 | On the corpus, only records with a new fact change their request | Met offline: 32 of 128 requests changed against round 1, 96 byte-identical |
| N8 | Paid check: no true finding lost, none Protected; false Confirmed not above round 1 | Pending the lead's run |
