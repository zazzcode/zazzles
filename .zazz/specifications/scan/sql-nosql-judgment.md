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
| N8 | Paid check: no true finding lost, none Protected; false Confirmed not above round 1 | Round 2 (`722abed7`): vulnerable Confirmed 48 to 51 of 54, safe Confirmed 14 to 8 of 67; one true finding lost (update data under a zod fact) and two safe controls moved from Protected to Review (scalar `$eq` facts). Corrected in round 3 |

### 2026-12-14 — Round 3: narrowed facts

- **Zod output as update data.** The schema fact said the value has only listed primitive keys. For a filter that
  settles operator control; for update data it says less than the call does, because the keys name the fields
  that change and the request chooses which listed ones it sends. The fact is now stated only when the output is a
  filter: not for the operand of `$set` or another update operator, nor for a whole update, replacement or stored
  document. **Reverted 2026-12-14:** the narrowing rested on the lead's labelling error; an independent
  verifier confirmed that `members/settings` is a safe control (a closed zod object strips unknown keys and only
  parsed primitive fields reach `$set`). The schema family was then removed altogether under the owner's
  recall-first direction (round 5).
- **Scalar comparison operands.** A sentence for `$eq`, `$ne`, `$gt`, `$gte`, `$lt` or `$lte` restated the
  query-language note and lowered `data_only` on safe records. Only the `$in` and `$nin` array operand keeps its
  sentence. A scalar comparison operand still suppresses the "any JSON value" fact.
- **Offline.** Six requests change against round 2, and each is byte-identical to its round-1 request; 122 are
  unchanged. Twins: `TestDocumentOperandShapes` (scalar comparison operand, zod output in `$set` and as a whole
  replacement).
- **Owner decision, not changed here.** Three safe `$where` routes are reported by the separate construction-practice
  finding ("A value is built into a NoSQL `$where` expression", `poor_practice`), while their injection answer is
  `data_only`. The [analysis guide](../../../docs/scan/analysis/database-injection.md#outcomes) keeps that practice
  finding by design; whether a constant chosen by an allow-list or a `Number` conversion should still raise it is
  the owner's decision.
- **Left in Review or Confirmed honestly.** Misses: a bracketed query-string parser that builds nested objects.
  False confirmations: a per-character regex escape, keys forced to one literal by a mapping, a filtered collection
  name, and `findOne(req.query)` (disputable).

| AC | Criterion | Status |
|---|---|---|
| N9 | The narrowed facts have twins; the six changed requests equal their round-1 bytes | Met offline |
| N10 | Gates green | Met |
| N11 | Paid check of round 3 (lead's run N3, head `1592e667`; one application, one model, gpt-6-luna) | Met: vulnerable Confirmed 51 of 54, safe Confirmed 8 of 67, `members/settings` Confirmed again, 6 Protected controls |

### 2026-12-14 — Round 4: review r1, only facts the code proves

An independent review found facts that can be false for the code; five leaned safe. Rule: when a fact cannot be
proven for the exact code, the scanner states none. Changes, each with a twin built from the reviewer's
counter-example (`TestDocumentOperandFactsNotProvable`, `TestDocumentOperandFactsStillStated`,
`TestDocumentOperandFactsDeterministic`):

- `JSON.stringify` in a template only when the text before it has balanced quotes and no backslash.
- Lookup fact only for the variable the conditional is assigned to, carried to the call unchanged; the constant
  is not exported and is only read (no alias, no other argument).
- Key-filter helpers matched by structure: the filter callback tests its key, the self-call maps the filtered
  entries' values, every return is the pruned entries, the parameter under a non-object test, or its elements
  mapped through the helper. Revivers: `key.startsWith('$') ? undefined : value` on the first parameter.
- Zod fact only for the whole parse output, with the schema resolved in scope and the zod name taken from the
  schema expression (deterministic).
- `$in`/`$nin`: object elements other than regular expressions are documents; "no regular expression" only
  when every step is unchanged.
- Body-value fact: unchanged steps only (a lookup `C[value]` or a choice of a constant is a change); conditions
  in the statement that reaches the call count; a call in a helper with a branch, throw or try gets no fact;
  wording conditioned on a JSON request body.
- `JSON.parse` fact: only unchanged steps after the parse.
- `typeof` limits only as the whole test or a top-level `||` operand; the sibling fact leaves out values another
  stopping check tests; the catch fact yields to a later stopping check of the value.

**Protocol version.** [Request size rule 7](../../architecture/request-size-and-evidence-relevance.md) batches
byte-moving changes into one versioned bump. Rounds 1–4 move bytes for MongoDB driver records only, so they take
one bump together: `document-operation-v3`, same questions and choices. Saved `document-operation-v2` reports
stay readable; their answers are not replayed onto v3 requests, so the next judged scan resends every MongoDB
driver record.

**Offline against N3.** 21 of 128 requests change, 107 are byte-identical. Thirteen change only the body-value
wording, and three (`$in`/`$nin` twice, lookup once) change only their fact text. Facts removed on measured
records: the body-value fact on three expression-text findings whose value is placed in JavaScript text, the
sibling fact on one operator finding whose key is built from the request, and the `JSON.parse` fact on one
operator finding whose value passes an equality check. All five were Confirmed in N3.

| AC | Criterion | Status |
|---|---|---|
| N12 | Every review item B1–B7 and S1–S5 has a twin that fails on `1592e667` and passes now | Met offline |
| N13 | Paid check: no true finding lost, none Protected; false Confirmed not above N3 | Met (lead's run N4, head `8e8222db`; one application, one model): vulnerable Confirmed 52 of 54, safe Confirmed 8 of 67 (three from the separate `$where` practice finding), `members/settings` Confirmed, 6 Protected controls |

### 2026-12-14 — Round 5: recall first, observations only

**Owner direction (2026-12-14).** Recall first: surfacing a possible vulnerability is better than caution about
false positives; the remediation agent decides later whether a repair is needed. A false positive shown as Review
or Confirmed is acceptable; a real issue cleared or pushed toward Protected is not. Policy thresholds are
unchanged: Protected still needs the existing strong `data_only` answer, and no fact is involved in it.

**Removed** (safe-leaning; this supersedes the round 2–4 work on them): a number or JSON placed in JavaScript
text, closed schema output (filter and update data), `$in`/`$nin` operands, constant-table lookups, literal
computed keys, recursive key filters, revivers that remove keys, and the type-limited half of the sibling fact
(the sibling fact as a whole). The referenced-definition inclusion stays: it adds source, no sentence.

**Kept, worded as observations of what was read** (review r2 items B7 and S1 applied in that sense): a check
that answers without returning or throwing; a check on a converted copy while the steps read do not convert the
value; a catch that neither stops nor replaces the value ("after it the value still holds the request value");
a value inside `$expr` or an expression stage; a request-body value or `JSON.parse` result, with the handler
lines read, no stopping `typeof` test or conversion there (otherwise no sentence), other stopping checks and
unread calls there, and what is not covered (the function that holds the call, route middleware); a key filter
that stops at one level; a reviver that contains `new RegExp(...)`.

**Tests.** `TestDocumentOperandObservations` (each kept family stated, and absent where the sentence would not be
true), `TestDocumentOperandFactsDeletedFamilies` (no removed sentence on any former form),
`TestDocumentOperandFactsRecallKept`, the round-1 tests in `document_operand_facts_test.go`, and the v3 saved
controls in `scan/cli/export_controls_test.go`.

**Offline against N4.** 33 of 128 requests change, 95 are byte-identical. Facts removed on measured records:
budget and topic (number and JSON in text), shelf and others (`$nin`), gateway and load (recursive filter, reviver
that removes keys), mobile and clock-in (schema), blend (computed key), options (lookup); the sibling half on
reception, open-up and shift. Reworded on every record with a body-value or `JSON.parse` fact. New body-value
observations on members/options, desk/checkin, desk/enter and reports/run.

| AC | Criterion | Status |
|---|---|---|
| N14 | No sentence leans toward `data_only`; kept sentences state only what the cited lines show (with the round-6 fixes below) | Met offline |
| N15 | Paid check: vulnerable Confirmed not below N4; none Protected that is vulnerable | Met (lead's run, head `ed706a9c`; one application, one model): vulnerable Confirmed 52 of 54, safe Confirmed 14 of 67 (up from 8, accepted under the recall-first direction), 6 Protected controls, no vulnerable route Protected |

### 2026-12-14 — Round 6: third review passed; wording made literal

The third independent review of the recall-first rework passed with no blocking item. Its non-blocking items are
fixed, each with a test in `TestDocumentOperandObservations`, `TestDocumentOperandFactsNonStoppingWording` or
`TestDocumentOperandFactsRouteMiddleware`:

- The value is also named by its source path with each field projection, so `typeof req.body.name` counts as a
  test of `name`; a call that takes the source object (`validate(req.body)`) is listed as unread.
- The route-middleware clause is added when the route registration passes callables before its handler, not
  only for middleware evidence.
- The non-stopping check says only that this statement does not stop the request.
- A `typeof` branch that calls anything other than a response method counts as possibly stopping; such a
  branch gets no non-stopping sentence.
- Lists stop at five items and count the rest; stale comments and unused helpers are removed.
- A function the value's own steps pass through (a decoder whose JSON.parse produced it) is not listed as unread.
- Offline against N5: 2 of 128 requests change (`sign-in/partner`: the non-stopping wording; `desk/pass`: an
  emptiness test is no longer listed as another check), 126 are byte-identical.

| AC | Criterion | Status |
|---|---|---|
| N16 | Each round-6 item has a test; gates green | Met offline |
