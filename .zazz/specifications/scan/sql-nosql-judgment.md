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

## Rule for observations

Owner decision, 2026-12-15, revised the same day after the paid run of `823c79de`. Each operand
observation (`scanner_facts`) sentence is one of:

- (a) what the cited lines contain, checkable word for word by a person who sees only those lines;
- (b) where a value comes from, when the scanner traced every step and lists them;
- (c) a rule of JavaScript, JSON or MongoDB that is true in every program, from the fixed list
  `operandRules` in `scan/internal/langjs/document_operand_facts.go`, pinned by `TestOperandRulesPinned`;
- (d) what the statement does not cover.

No sentence says what this program does as a result. A provenance sentence speaks about the steps the
scanner traced, never about every run of the program. A sentence that cannot be stated truthfully is
dropped or replaced by a true one; the fact about the value itself stays. A replacement or fallback
fires only where a selection rule already chose the value, so no record that had no fact on
`3bd4741e` (agent-scan-packet) gets one. `checkNoConsequence` applies the consequence-word test
to (a) and (b) on every record the operand tests build, after the rules of (c) are taken out. A line in
another file than the fact's own is named with its file. No record may lose its facts:
`checkFactBaseline` compares each record's fact count with `testdata/operand_fact_counts.json`.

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

### 2026-12-14 — Round 7: observations literally true (branch `scan-operand-observation-truth`)

**Request.** An independent review reproduced false operand observations. Rule applied: prefer withholding a
sentence or clause over cleverer analysis; withhold only for inputs where the sentence could be false.

**Changes.**

- Scope: a value's names come only from transfers in the handler's own scope (`names`) or in the function
  that holds the call (`callNames`); names bound before a field read are containers, not the value. A listed
  check or call needs a whole identifier or access path of the value, not rebound below the handler body
  (block, loop, catch, callback parameter). Nested functions are not read for checks or calls.
- Call site: the handler statement is the one holding the call, a callback passed in it, or the resolved
  `helper_call` the scanner followed; a method of the same name elsewhere no longer anchors it. Otherwise
  the site is not located and no read observation is sent.
- Branches: "only answers" means every statement is a call chain of response methods on the handler's
  response parameter. "Can stop" means a `return` or `throw` at any depth outside nested functions.
- Wording made literal (bytes change on every record with these sentences): the non-stopping check now says
  "neither returns nor throws: its branch only calls methods of the response `res`, so when its test is true
  this statement stops the request only if one of those calls throws"; the absence sentence drops "that can
  stop the request" and "no conversion of it" (a conversion of a copy does not change the value at the call,
  so it no longer withholds the sentence) and names any exempt `if` line; "reads and assignments only" became
  "without a conversion" plus the exact list of steps `unchanged` accepts. `keepsValue` no longer accepts a
  computed lookup `C[x]` or a choice other than value-or-null in an assignment.
- Catch: the catch block must be empty or only call response methods, with no `return`/`throw` at any depth;
  the `try` must assign the value exactly once; no `finally` may assign it. "The request value" only when the
  value was bound by a plain read and not assigned again; otherwise "the value it had before the try
  statement". `reassigned` uses the same rule.
- Absence sentence withheld when any `typeof` operand may be the value: its path in any spelling
  (`req.body["name"]`, `req.body?.name`), another object's field of that name (`body.name`) unless rooted at
  the request object with a different path (`req.query.name`), a local assigned from the value or a renaming
  pattern, a computed access, a callback parameter, or any such `typeof` in a nested function.
- Item 7: a shadowed `String` (or other conversion) is not a native conversion (`nativeCall`). Middleware in
  an array or a fastify options object was already named through middleware evidence; regression tests added.
- Reviver fact: syntax `new RegExp(...)`, not text (a comment no longer matches).

**Sentences attacked** (A aliasing, S shadowing, N nested functions, L loops/labels, W switch, T ternary,
O logical short-circuit, C async callbacks, Q optional chaining, R early returns):

| Sentence | Tried | Result |
|---|---|---|
| `$expr` / expression stage | A, S, N, T, Q | names only from the call's function, not rebound; functions skipped |
| Non-stopping check | L, W, O, R, nested exit, other receiver | whitelist of response calls on `res`; else none |
| Converted copy | A, S (shadowed `String`), N, O, typeof sibling | every may-be-value part inside a native conversion; no function in the test |
| Catch keeps value | nested exit, call in catch, finally, two assignments, inner `let`, defaults | withheld or "value before the try" |
| Body value / `JSON.parse` steps | computed lookup, ternary choice, defaults | step list stated; lookups and choices excluded |
| No `typeof` test | A, S, N, L, W, T, O, C, Q, R, computed key | withheld (`TestDocumentOperandAbsenceWithheld`) |
| Other checks that test it | S, N, member property of another object, containers | deleted in review r2 |
| Passed to unread call | S, N (callback parameter), native conversions | callbacks skipped; conversions not listed |
| Function holding the call; route middleware | array, fastify options | unchanged; vacuously true when absent |
| Key filter one level; reviver `RegExp` | comment text | structural match; syntax match |

Known limits: a check through an alias is not listed under "Other checks" (incomplete list, not false); a
`typeof` of an unrelated local whose name ends in the field name withholds the absence sentence.

**Protocol version.** The wire rule in [interpreting results](../../../docs/scan/interpreting-results.md#evidence-wire-versions-and-historical-judgments)
says representation changes invalidate exact replay and need a fresh judgment; it does not require a new
protocol ID for fact text. `document-operation-v3` is unreleased and lives only in this draft stack, so it
stays v3. `TestDocumentProtocolAcrossReaders` (in `agent/cli`, where both public CLIs can run; Go's internal
rule blocks one package importing both readers) saves a judged record through the real scanner with a local
stub judge and reads it with the agent reader; a one-sided bump fails it.

| AC | Criterion | Status |
|---|---|---|
| N17 | Each reviewer input fails on `3bd4741e` and passes now | Met: `TestDocumentOperandFactsLiterallyTrue` |
| N18 | Typeof forms the absence sentence must not deny | Met: `TestDocumentOperandAbsenceWithheld` |
| N19 | A fresh judged document report passes both readers; a one-sided protocol change fails | Met: `TestDocumentProtocolAcrossReaders` |
| N20 | Gates green | Met offline; paid result to be re-measured by the lead |

### 2026-12-14 — Round 7, review r2: simplest literal forms

The second independent review of round 7 blocked on four items; the lead chose each fix. Every input below is a
case in `TestDocumentOperandReviewR2` that fails on `3c4b1f6a` and passes now.

- **"Other checks there that can stop the request and test it" deleted**, with its walk and `emptinessTest`.
  It leaned safe and was false for a throw caught in the branch, a throw inside an outer `try`, a check on the
  query's own result, and a check evaluated after the call in the same statement.
- **Absence sentence: any `typeof` withholds it**, nested functions included, except a direct
  `req.<source>.<other>` path that neither contains nor is contained in the value's path, and a `typeof` in
  the condition of an `if` with no `else` whose branch only calls response methods (named by line). Alias
  tracking (`aliases`, `may`, field-name matching) deleted. Inputs: `const [n] = [name]`, `[n] = [name]`,
  `holder.v = name`, `for (const v of [name])`, a generator yielding the value.
- **Non-stopping check speaks of the branch only**: "its branch neither returns nor throws and only calls
  methods of the response `res`, so when its test is true the branch stops the request only if one of those
  calls throws". The test itself may throw (`!validator.isEmail(email)`).
- **Catch**: withheld when the assignment is inside a loop in the `try`, or when a `finally` is not empty.
  Always "the value it had before the try statement"; `requestRead` deleted.
- **Converted copy**: withheld when a read statement assigns the value, or when the test has any identifier
  outside native conversion calls (`typeofGuard` and `conversionCallAround` deleted).
- **Plain forms checked** (`TestDocumentOperandPlainFormsExposed`): no check and `if (!name) return` keep the
  body-value sentence on Express, Fastify, Next.js pages and the app router. The app router never had it
  (source `req.json()`, step `await_request_read`); both are now accepted. This adds sentences on app-router
  records.
- **Recall cost, accepted by the lead's rule**: a `typeof` of any local (even a different value) withholds the
  body-value sentence for every value of the record (`TestDocumentOperandFactsRecallKept` now uses direct
  request paths for the checked siblings).

| AC | Criterion | Status |
|---|---|---|
| N21 | Each review r2 input fails on `3c4b1f6a` and passes now | Met: `TestDocumentOperandReviewR2` |
| N22 | Plain injectable forms keep the weakness sentence in four frameworks | Met: `TestDocumentOperandPlainFormsExposed` |
| N23 | Gates green | Met offline; paid result to be re-measured by the lead |

### 2026-12-14 — Round 7, review r3: one guarded rule for a different field

- **False:** `Object.assign(req.query, req.body)` or `req.query.name = name` before `typeof req.query.name` made
  the direct-path exception deny a test of the same value. The guard for request paths (writes, calls,
  aliases of `req` and its sub-objects) was not simple, so shape (a) is dropped as the lead allowed: a
  `typeof` of any request path withholds the absence sentence.
- **Needlessly withheld:** `const { a, b } = req.body; if (typeof a ...) return; find({ b })` lost the sentence
  about `b`. Shape (b) is kept: the operand is a bare identifier that resolves (not rebound below the handler
  body) to another plain property of the same `const` object pattern that binds the value; the pattern is a
  single-declarator handler statement with no rest element, computed key, nested pattern or repeated
  property and no default on either binding. Guard, limited to the pattern's source: the source is a static
  path or `x.json()` (awaited, optionally `|| {}` or `?? {}`), and no earlier handler statement names the
  source's root object at all. After the pattern the two fields are constants, so later code cannot join them.
  Accessors are not considered: plain JSON bodies and parsed queries have none. Middleware that writes the
  body before the handler is not covered by this statement (the middleware clause names it when evidence
  shows it).
- **Response parameter:** a handler named for an HTTP method (`export async function POST(request, ctx)`) is a
  Web Request route handler; its second parameter is not treated as the response.
- **Tests:** `TestDocumentOperandSiblingField` (two stated forms; twins for each pattern and guard condition:
  the value's own `typeof`, `let`, rest, computed key, nested pattern, either default, shadowed sibling,
  repeated property, source written, passed to a call, or aliased before, pattern of a call result, and the
  two reviewer inputs), `TestDocumentOperandWebRequestNoResponse`. `TestDocumentOperandFactsRecallKept` and
  the "sibling not checked" twin are back to their round-6 form.

| AC | Criterion | Status |
|---|---|---|
| N24 | The reviewer's false and withheld inputs fail on `11e79f1b` and pass now; every guard has a twin | Met |
| N25 | Gates green | Met offline; paid result to be re-measured by the lead |

### 2026-12-14 — Round 7, r3 addition: request-method checks before the pattern

The sibling guard rejected `if (req.method !== "POST") return …` before `const { a, b } = req.body`. An earlier
mention of the source's root is now allowed only as the object of a non-computed `.method` read that is not an
assignment, update or delete target, not a callee and not read further; every other mention still fails the
guard. Tests: `TestDocumentOperandSiblingMethodCheck` (method check on `req` and on `request`; `req.method = …`,
`req.method.call(…)` and a statement that also reads `req.body` withhold).

### 2026-12-15 — Round 7, r4: the sibling sentence states syntax

- **False:** `res.req.body.a = res.req.body.b; const { a, b } = req.body; if (typeof a …) return` passed the
  sibling guard (the alias names `res`, not `req`) and the scanner said the lines "contain no `typeof` test of
  `b`". The alias analysis is not extended. When the lines apply `typeof` only to siblings (and answer-only
  `if` conditions), the sentence now says what the syntax shows: the lines "apply `typeof` to `a`, another
  property of the object pattern at line N that binds `b`, and not to `b`" (plural: "`a` and `c`, other
  properties"). That is true however the values were assigned. The guard is unchanged and now only decides
  whether the sentence is made, so the observation count stays as on `af99706b`.
- **Sentence audit.** Each sentence the code can emit, checked as literal syntax against assignment (A),
  aliasing (L), shadowing (S) and control flow (C):

| Sentence | Verdict |
|---|---|
| `$expr` / expression-stage position | True: literal keys of the call's own object literal; names the operand, claims nothing about its value |
| Non-stopping check ("only calls methods of the response `res`") | False under S/A: `res` can be rebound (`catch (res)`, `var res`, `res = …`). Now "only calls methods of `res`" |
| Converted copy | True: the test has no identifier outside unshadowed native conversions; "the steps read" are the traced steps |
| Catch keeps the value ("only calls response methods") | False under S (`catch (res)`): now "only calls methods of `res`". False under C/A: a closure or hoisted function the `try` calls, or `for (key of …)` in the `try`, can write the value; now withheld (`functionAssigns`, for-in/of writes in `assignsTarget`) |
| Body value / `JSON.parse` value and steps | True: states the traced steps; a for-in/of write now also counts as a reassignment |
| No `typeof` test of the value | True except the sibling case above; now the sibling form |
| Answer-only `if` named by line ("methods of the response `res`") | False under S (a nested function or block can rebind `res`). Now "methods of `res`" |
| Passed to an unread call; function holding the call; route middleware | True: the list is not claimed complete; the two clauses are disclaimers |
| One-level key filter | True: the matched form passes values through unchanged |
| Reviver contains `new RegExp(...)` | False under S (an imported `RegExp`, or one declared or a parameter in a scope around it): now withheld |

- **Fixture effect.** Across the 191 records that the scan test suites produce with an operand-fact pass, the
  number of facts per record is unchanged; 11 records change text (5 sibling sentences, 6 "methods of `res`").
- **Tests:** `TestDocumentOperandSiblingAlias` (the reviewer's input; fails on `af99706b`),
  `TestDocumentOperandSiblingWordingForms` (two siblings, a later name of the value, an answer-only `if`),
  `TestDocumentOperandSiblingField` and `TestDocumentOperandSiblingMethodCheck` (now expect the sibling form
  and never the denial), `TestDocumentOperandFactsLiterallyTrue` (`catch (res)`, closure, hoisted function,
  `for (key of …)`), `TestDocumentOperandObservations` (a `RegExp` declared in the reviver or named by its parameter).

| AC | Criterion | Status |
|---|---|---|
| N26 | The reviewer's alias input fails on `af99706b` and passes now; no sentence denies a sibling-joined test | Met: `TestDocumentOperandSiblingAlias` |
| N27 | Every emitted sentence listed with a verdict; each false shape found has a failing-first test | Met: table above |
| N28 | Gates green | Met offline; paid result to be re-measured by the lead |

### 2026-12-15 — Round 7, r5: observations state only text

Review of `4c3ed07e` (three blocking, reproduced): the catch fact was false with `for (var key of …)` in the
`try`; "stops the request only if one of those calls throws" was false with `res.status(400).json(fail())`
in the `if` and catch forms; the reviver fact was false with a hoisted `var RegExp` or `RegExp = String`.
Every review so far found one more shape, each in a sentence that states a consequence. Lead decision: no
observation states a consequence; see [Rule for observations](#rule-for-observations).

**Sentences as they read now:**

| Fact | Sentence |
|---|---|
| Answer-only `if` | "The `if` statement at line N tests `<condition>`; its branch contains no `return`, `throw`, `break` or `continue` statement." |
| Converted copy | "The test of the `if` statement at line N, `<condition>`, contains `x` only inside `String(x)`." |
| Catch | "The catch block at line N contains no `return` or `throw` statement and no assignment to `x`." |
| Position | "`x` (line N) is inside `$expr`." / "`x` (line N) is a value in a `$set` stage of the array passed as the second argument of `updateOne`." |
| Body value, `JSON.parse` value | "`x` appears at line N: `<statement>`." (or "Line N contains `<statement>`.") then "Handler lines A to B contain no `typeof` expression[ outside the condition of the `if` statement at line N]." |
| Sibling | "Handler lines A to B apply `typeof` only to `a`, another property of the object pattern at line N that binds `b`." Renamed: "`a`, bound by another property (`x`)". Several: "`a` and `c`, other properties". |
| Key filter | "The function `f` at line N contains `<expression>`, with no `.map` call on the result of its `.filter`." |
| Reviver | "`JSON.parse` at line N is passed `revive`; the function `revive` at line M contains the expression `new RegExp(...)`." |

Deleted: the list of calls that take the value ("which was not read"), the clauses about the function that
holds the call and about route middleware, the traced-steps clause, "a field of a JSON request body can hold
any JSON value", "JSON.parse returns any JSON value", the `$` field-path explanation, and the reviver and
key-filter consequences. The judge's `documentFactsTask` now says that the facts state text and no consequence.

**Code removed** (only served consequences): `catchKeeps` (single assignment, loop, `finally`, closure and
quiet-catch rules), `functionAssigns`, `assignsAny`, `answerOnly`, `answerChain`, `responseName`,
`webMethods`, `emptyBlock`, `routeMiddleware`, `builtinCall`, `nativeConversion`, `takesSource`,
`allowedCall`, `isHandler`, `capped`, the unread-call walk, `enclosingFunctionName`, `mentions`, `pathRoot`,
the unused `stoppingTests`, the native-`RegExp` check, `keyFilter`'s return-shape analysis (`guardedReturn`,
`notObjectTest`, `isArrayTest`), the `res` field, the `siteCall` result of `operandCallSite` and the
source result of `valuePaths`. Added: `containsKind` and `writesNameText` (text
checks) and `anchorText` (quotes the statement). Selection is unchanged where it picks relevant lines:
`movesUnchanged`, `reassigned` (with `catchShape`), `siblingField`, `answers`, `mayExit`, `prunedEntries`.

**Fixture effect** (records the `./scan/...` suites produce with an operand-fact pass): against `af99706b`,
68 of 191 records change text; 14 gain facts (12 had none); none lose one (66 to 89 facts). The new facts
come from the selection the deleted rules had narrowed: catch blocks that call a function or have a loop,
`finally` or closure around them, `if` branches that call more than response methods, a converted-copy
test whose value is assigned later, and body values whose sentence those rules had withheld.

**Tests:** `TestDocumentOperandTextOnly` (the five reviewer inputs; each fails on `4c3ed07e`), the
consequence-word check in `operandRecord` (every record built by the operand tests), and existing tests
moved to the new text.

| AC | Criterion | Status |
|---|---|---|
| N29 | The reviewer's inputs fail on `4c3ed07e` and pass now | Met: `TestDocumentOperandTextOnly` |
| N30 | No emitted sentence contains a consequence word | Met: `checkNoConsequence` in `operandRecord` |
| N31 | The rule is in this contract and in the database-injection guide | Met |
| N32 | Gates green | Met offline; paid result to be re-measured by the lead |

### 2026-12-15 — Round 7, r6: sentences by kind, no record loses facts

The paid run of `823c79de` failed (44 of 54 vulnerable routes confirmed, 52 needed; safe unchanged at 14 of
67): the model needs the general rules and the traced source. Lead decision: restore group 1, keep text
plus a rule for the three sentences that failed review, and gate on fact counts.

**Sentences** (kind in brackets):

| Fact | Sentence |
|---|---|
| Body value (b, a, d, c) | "`x` is read from the request body and reaches the call without a conversion: each step traced after it is …. The handler statements read, lines A to B (those before the call and the one with it), contain no `typeof` test of `x`[ outside the condition of the if statement at line N]. It or its source is passed there to …, which was not read. The function that holds the call, `f` (line N[ of `file`]), is not covered by this statement. Route middleware and validation that run before the handler are not covered by this statement. A field of a JSON request body can hold any JSON value, an object or an array included." Superseded by r8. |
| `JSON.parse` value (b, a, d, c) | "`x` comes from `JSON.parse(…)` (line N) and reaches the call without a conversion: …" with the same middle and "JSON.parse returns any JSON value, an object or an array included." Superseded by r8. |
| Sibling (a) | "… apply `typeof` to `a`, another property of the object pattern at line N that binds `b`, and not to `b`"; renamed: "`a`, bound by another property (`x`)"; several: "`a` (bound by `x`) and `c`, other properties" |
| Converted copy (a) | "The check `…` (line N) tests `String(x)`, a converted copy, not the identifier `x` itself, and the steps read from `x` to the call do not apply that conversion to it." |
| Position (a, c) | "`x` (line N) is inside `$expr` (an aggregation expression): there a string that begins with $ is read as a field path or variable, not as data; only `$literal` keeps it data." or "… is a value of a `$set` stage of an aggregation pipeline: …" |
| Key filter | "`prune` (line N) removes keys that begin with $ only at the level of the object it is given: it does not call itself on the values of the remaining keys, so a nested object keeps its own keys that begin with $." (as in `4c3ed07e`) |
| `if` (a, c) | "The `if` statement at line N tests `<condition>`; its branch contains no `return`, `throw`, `break` or `continue` statement[ outside nested functions]. After a branch without such a statement, the statements that follow run as well, unless a call in the branch throws or ends the process." Superseded by r8. |
| Catch (a, c) | "The catch block at line N contains no `return` or `throw` statement and no assignment to `x`[ outside nested functions]. After such a block the statements that follow the try statement run as well, unless a call in the block throws or ends the process." Superseded by r8. |
| Reviver (a, c) | "`JSON.parse` at line N[ of `a.js`] is passed `revive`; the function at line M[ of `b.js`] contains the expression `new RegExp(...)`. What a reviver returns replaces the parsed value, and MongoDB matches a regular expression object as a pattern." |

**Review of `823c79de`, fixed here:** the sentence about lines A to B is now checked against every node that
touches those lines (a `typeof` after the call on the same line, a parameter default); when it is not true
there it is left out and the value keeps the rest of its fact. Lines in two files name both files. Only the
top-level key of an element of a pipeline array (the call's own, a `$lookup`/`$unionWith` pipeline, a
`$facet` output) is a stage. A shortened quote keeps the part naming the value, with the ellipsis outside
the backticks.

**Selection.** Group 1 selects as in `4c3ed07e`, except where a sentence was false or a rule served only a
removed consequence: the absence sentence's `if` exception and the `if` fact select a branch with no exit
statement outside nested functions (was: only response calls on `res`); the catch fact and the try exception
in `reassigned` use `catchShape` (the try block writes the name; the catch block has no return, throw or
write of it outside nested functions), which accepts every try the old `catchKeeps` accepted; the reviver
needs only the text `new RegExp(...)`. Each is a superset of the old rule. Removed: `catchKeeps`,
`functionAssigns`, the for-in/of case of `assignsTarget`, `answerOnly`, `answerChain`, `responseName`,
`webMethods`, `emptyBlock`, the native-`RegExp` check, the unused `stoppingTests`, and the `res` field. The
judge's `documentFactsTask` names the four kinds.

**Lost facts on `823c79de`, causes:**

1. A body value converted in a `try` whose catch answers through a callback (`res.status(400).json(list.map((x) => { return x; }))`):
   `catchShape` counted the callback's `return`, so the catch fact was withheld and `reassigned` then
   withheld the body fact (2 to 0). Fixed: exits and writes count outside nested functions; the sentence
   says "outside nested functions" when one has them.
2. A value tested by a stopping `if` on `=== undefined` or `=== ''`, and
3. an object tested with `!Object.keys(value).length`: the synthetic forms (pages, app router, Express
   router, inline and separate route modules) kept their facts on `823c79de`; no drop path was found from
   the description. In this commit group-1 selection is a superset of `4c3ed07e`, a failed line sentence no
   longer drops the fact, and the fact-count baseline guards every fixture.
4. Two fields of one parsed header (`s.user`, `s.org`): both facts became the same text ("Line N contains
   `const s = JSON.parse(…)`. …"), and the identical-text filter in `documentOperandFacts` kept one. The
   restored sentences name each value, so they differ again.

**Fixture effect** (171 records built by `operandRecord`): against `4c3ed07e` and `af99706b` no record has
fewer facts except `[{ $match: { x: { $set: b } } }]`, whose false stage sentence is gone (2 to 1); 16 and 10
records have more. Against `823c79de`, 3 records have fewer, all from 823-only selections that restoring
group 1 undid: the converted copy under a shadowed `String` and after a later assignment, and a key-filter
merge form.

**Tests:** `TestDocumentOperandTextOnly`, `TestDocumentOperandLineScope`, `TestDocumentOperandFileNames`,
`TestDocumentOperandStagePositions`, `TestDocumentOperandQuoteShortening`,
`TestDocumentOperandLostFactShapes` (all fail on `823c79de`), `TestOperandRulesPinned`, and the per-record
checks `checkNoConsequence` and `checkFactBaseline` in `operandRecord`.

| AC | Criterion | Status |
|---|---|---|
| N33 | Each review input of `823c79de` fails there and passes now | Met |
| N34 | No fixture record has fewer facts than on `4c3ed07e`, except a false sentence removed | Met: baseline |
| N35 | Rules of (c) are a pinned list; consequence words absent from (a) and (b) | Met |
| N36 | Gates green | Met offline; free real-code scan and paid result to be run by the lead |

### 2026-12-15 — Round 7, r7: no record loses its facts since agent-scan-packet

The free real-code check of `306f5a96` found three records with facts on `3bd4741e` and none since
`e5890379`. The causes, each fixed as a general rule:

- (Rule wording superseded by r8.) **A. A catch that exits only inside an `if`** (`catch { if (!id) return … }`): `catchShape` refused any
  exit, so the catch fact was withheld and `reassigned` withheld the body fact. Now the catch sentence names
  each such `if` and its condition, with the rule "When that condition is false, the statements that follow
  the try statement run as well, unless a call in the block throws or ends the process." An exit under an
  `else` gets no catch sentence. The `reassigned` exception also takes the agent-scan-packet rule (a catch
  that does not end in a return or throw and does not assign the name, no finally).
- **B. A typeof of the members in a callback** (`.every(([k, v]) => … typeof v === 'string')`): any typeof
  in the read statements withheld the body fact. Now only a typeof whose operand is spelled as a name or path
  of the value withholds it (outside an `if` with no `else`, no return or throw, only response calls: the
  agent-scan-packet selection). Any other typeof replaces the absence sentence by a quote: "A `typeof` test
  is at line N: `<statement>`."
- **C. Values read by a computed key in a loop** (`const value = req.body?.[field]`): `e5890379` made every
  computed subscript a lookup. Now a computed read of the value itself (the source, or a name that holds the
  value) is a read; a lookup by the value in another object is not.

**Provenance fallback** (step wording superseded by r8). A value of known origin chosen by a selection rule (a check, catch, converted-copy or
position fact names it, or a prior answer-only `if` tests it) whose own sentence was not stated gets "`x` is
read from the request body at line N: `<statement>`." and the first step not traced as unchanged, or the
statement that assigns it again. The converted-copy selection chooses the value even when a later
statement assigns it; the sentence then stands in for the withheld converted-copy sentence.

**Selection also returned to agent-scan-packet** for the `if` fact and the absence exception: the branch must
only call response methods (a call of any other function, `fail()` or `console.log`, may stop the request).

**Records against `3bd4741e`** (180 fixture records): 5 have fewer facts. `helper call anchored on the
resolved call`, `helper defined in the handler` and `typeof of a bracketed field` (1 to 0): the old sentence
said no stopping `typeof` test of the value while the lines hold `typeof id` or `typeof req.body["name"]`;
the same rule that withholds every visibly type-tested value withholds them. `nested return in the branch`
(2 to 1): the old non-stopping sentence was false (a `return` in the branch); the provenance sentence stays.
`$set nested under $match` (2 to 1): a false stage sentence. 2 records that had none now have one, both body
value facts: a value with a converted copy beside it (`const text = String(name)`) and a computed read
through a name of the body (`body[k]`). The provenance fallback adds no fact to a record that had none.
Against `306f5a96`, 4 records have fewer, all facts that `306f5a96` added beyond agent-scan-packet on
branches that call other functions.

**Tests:** `TestDocumentOperandRealShapes` (A, B and C with two variations each; exact text pinned; all fail
on `306f5a96` with no fact), the stored fact-count baseline, and `TestOperandRulesPinned` with the two catch
rules. "stops the request" was already in the consequence-word list.

| AC | Criterion | Status |
|---|---|---|
| N37 | A, B, C and variations have pinned facts and fail on `306f5a96` | Met |
| N38 | Every record with fewer facts than on `3bd4741e` is listed with its reason | Met |
| N39 | The fallback fires only where a selection rule chose the value | Met: no record goes from 0 by it |
| N40 | Gates green | Met offline; free real-code scan by the lead |

### 2026-12-15 — Round 7, r8: traced steps, not every run

The final review of `9a14b7e1` found five false sentences. Corrections (they supersede the r6 and r7 wording
above where they differ; the earlier entries stay as history):

- **"Reaches the call without a conversion"** was false when a try converts on success with an empty catch,
  with `for (var key …)` in the try, and when a hoisted function assigns the value. Body and `JSON.parse`
  values now read "`x` is read from the request body (line N). The steps the scanner traced from there to
  the call contain no conversion: each is …", and every other assignment to the value's names in the
  handler body, nested and hoisted functions included, is listed: "Line M also assigns `x`: `<statement>`."
- **Rules after a branch or catch** were false with a `finally` that returns or throws and with an endless
  loop. They now read "When the branch runs to its end, the statements after the `if` statement run next."
  and "When the block and any `finally` block run to their end, the statements after the try statement run
  next." (conditional: "When that condition is false and …"). This is stricter than the review's suggested
  "no `finally` block returns or throws", which an endless loop in the `finally` block would make false. A
  `finally` block that contains a `return` or `throw` withholds the catch sentence; the source sentence
  stays.
- **Fallback:** a value whose traced steps change it (`const w = T[name]`) "is traced back to the request
  body, read at line N"; the step sentence is "A step the scanner does not count as unchanged is at line N:
  `<text>`."; one fallback per value (by name).
- **Converted copy:** "The check `<test>` (line N) tests `String(x)`, not `x` itself.", naming what is inside
  the conversion; "The steps the scanner traced from `x` to the call contain no conversion." only when that
  is the value's own name and every traced step keeps it. The selection is as in r7: the converted copy
  chooses the value even when a read statement assigns it, and then the converted-copy sentence is withheld.
- **Type-tested values:** a `typeof` of the value withholds the fact only when the handler itself holds the
  call and the operand is spelled as a name or dot path; otherwise the test is quoted and the fact stays.
  This restores the three records that had a fact on `3bd4741e` and adds none.
- **Self-review fixes:** `$expr` counts only in the call's first argument (in an options argument it is not an
  aggregation expression), and the reviver rule says "in a query filter".

**Records:** against `3bd4741e`, the same two as r7 have fewer facts (`nested return in the branch`, `$set
nested under $match`) and the same two have one where they had none. Against `9a14b7e1`, two records have
fewer: `closure that writes the value, called in the try` (3 to 2) and `finally that can stop` (3 to 1),
because of one fallback per value and the withheld catch sentence under a returning `finally`. No record
that had a fact has none.

**Tests:** `TestDocumentOperandTracedSteps` (every review input; all fail on `9a14b7e1`), a `$expr` options
case in `TestDocumentOperandStagePositions`, and the rule list in `TestOperandRulesPinned`.

| AC | Criterion | Status |
|---|---|---|
| N41 | Each review input of `9a14b7e1` fails there and passes now | Met: `TestDocumentOperandTracedSteps` |
| N42 | Every sentence form attacked once; a clause that can be broken is fixed or dropped | Met: report table |
| N43 | No record below `3bd4741e` except the two listed in r7 | Met |
| N44 | Gates green | Met offline |

### 2026-12-15 — Round 7, r9: assignments by scope

Delta review of `5a2d6439`: `alsoAssigns` and `reassigned` ignored scope, so a write to a nested function's
own parameter or variable of the same name was listed as an assignment of the value and withheld the body
sentence. Both now skip a write whose name is bound below the handler body (`boundBelow`): parameters
(plain, destructured, default, rest), `let`/`const`/`function`/`class` declarations, catch parameters, and
`var` inside a nested function. A hoisted function without its own binding is still listed. `alsoAssigns`
also lists a write to the source path or a prefix of it before the value is read from it, in the same
sentence form. No wording changed. Tests: `TestDocumentOperandAssignmentScope` (six of its seven cases fail
on `5a2d6439`; the hoisted case guards the kept behaviour). No fixture record has fewer facts.

### 2026-12-15 — Round 7, r10: quote the checks of the value

The clause "Other checks there that can stop the request and test it" was removed in `11e79f1b` because it
could be false, so the model no longer heard of checks such as a format test. The body-value and
`JSON.parse` facts now quote them, directly before the general rule: "The handler also tests `x` at line N:
`<if statement>`." It is a quote and never says that the check stops the request, covers the value or is
enough. It covers `if` statements in the handler lines before the call (loops and blocks included) whose
condition tests the value in scope: an operand of a comparison, `in` or `instanceof`, a negation, a truth
test of the condition or of a `&&`/`||` operand, the object of a tested property or method access, or the
argument of a call whose result is compared, negated or the whole condition. An index or a call inside a
`&&`/`||` operand is left out, as are an `if` with a `typeof` and one that another fact names (the
non-exiting `if`, the converted copy, a catch condition). At most five, then the line numbers. Known limit:
ternaries, `&&` guard statements, `switch` and assertion calls. It adds text to existing facts only; no
record gains or loses a fact. Tests: `TestDocumentOperandAlsoTests`.

### 2026-12-15 — Round 7, r11: quote only checks the handler reaches unconditionally

Review of `a6c36f46`: `alsoTests` entered nested functions (a `return` in a `.find` callback leaves the
callback, not the handler) and quoted an `if` without its outer condition. It now stops at every function
node and quotes only an `if` reached through plain blocks, loop bodies, labels and try blocks, with no
`break` or `continue` in an earlier statement of an enclosing loop. An `if` inside another `if`, an
`else`, a `switch` case, a `catch` or `finally` block is not quoted. Known limits: checks in nested
functions, in conditional blocks and of block-scoped values are not quoted. Wording unchanged; no record
gains or loses a fact. Tests: eight new cases in `TestDocumentOperandAlsoTests`, all failing on `a6c36f46`.

### 2026-12-15 — Round 7, r12: one sibling rule for quoted checks

Review of `a9b1e1cd`: a check in a `try` whose catch does not exit was quoted, though a throw skips it and the
call still runs; labelled blocks and loops over request data had the same weakness. The list in
`unconditionalIf` is replaced by one rule: an `if` is quoted only when the statement list that directly holds
it (the handler body or a statement block, not a `switch` case) also holds, at a later position, the
statement that contains the database call, or the handler statement that reaches it when the call is in
another function. `earlierBreak` is removed: a `break` or `continue` that skips the check leaves the list
and skips the call too. Wording unchanged; no record gains or loses a fact. Tests:
`TestDocumentOperandAlsoTestsSiblingRule`; two r11 cases (a check in a loop or plain block before the call)
are now not quoted.
