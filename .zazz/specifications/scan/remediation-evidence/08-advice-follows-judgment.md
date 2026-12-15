# 08 — Recommendations follow the judgment

Parent: [Remediation evidence](README.md). Standalone report-text slice: no status, request byte, Finding ID, Use
ID, saved fact, schema, protocol or policy changes. Branch `scan-advice-follows-judgment`, based on the current
stack tip (`scan-protection-catalog`). Recommendation: **1.0.0 release** — a repair agent reads the saved
recommendation first, and two defects made it contradict the assessment.

## 1. Capability

A record's saved `recommendations` agree with its final record type and status, and a confirmed database record
whose model answer names how the request changes the operation gets actions that fit that answer.

## Problem

1. **Fixed NoSQL actions.** `guidance()` (`scan/internal/report/guidance.go`) gives every NoSQL finding the same
   three actions whatever the model answered. For contract `mongodb-document-query-v1` the saved assessment holds
   `answers.request_control`, one of `operator`, `expression_text`, `pattern`, `name`, `written_fields`,
   `data_only`, `cannot_tell` (`analysispacks.DocumentOperationChoices`). The SQL text record (`sql-text-v1`) has the
   same question with `statement_text` and `name`; its binding action named a "verified driver" the record does not
   have, and a name cannot be bound.
2. **Review advice on findings.** `describe()` (`scan/internal/report/findings.go`) built the recommendation with
   `scopedGuidance` before `describeInterpreter` and `describeUpload` ran. Those steps raise code, template,
   redirect and upload records to `confirmed_vulnerability` or `poor_practice`, so such a finding kept the Review
   text "Resolve the specific claim blockers … Its current Review status does not establish a code defect". An
   upload `poor_practice` record over a protected assessment kept the "Preserve the verified protection" text.

## 2. Required reading

- Code: `scan/internal/report/findings.go` (`describe`), `scoped_guidance.go`, `guidance.go`, `code_redirect.go`;
  `scan/internal/judge/document_operation.go` and `sql_text_operation.go` (`applyDocumentPolicy`,
  `applySQLTextPolicy`: which answers confirm).
- [Database injection analysis guide](../../../../docs/scan/analysis/database-injection.md),
  [interpreting results](../../../../docs/scan/interpreting-results.md).
- Standards: [testing](../../../standards/testing.md), [docs hygiene](../../../standards/docs-hygiene.md).

## 3. Invariants

1. Record type, status, title, summary, uses, judge request bytes and equivalence signatures are unchanged. The
   architecture baseline changes only its report and SARIF hashes.
2. Every action is conditional on the kind of input it names, literally true for any record that carries it, and
   claims nothing about the code that the saved facts do not hold. It never says other kinds of input are absent.
3. Records of other NoSQL contracts (Mongoose, MarsDB, Prisma), other SQL contracts, older protocols, and Review,
   Protected and Not Applicable records keep today's text.
4. No reader changes: recommendations are free text that neither saved-report reader checks.

## 4. Contract

- `describe()` builds the recommendation after every family step, from the final record type and status.
- `guidance()` is `withPosture(kindGuidance(use))`. On the finding path `scopedGuidance` applies
  `answerActions(use, finding, kindActions)` before the posture and location lines are added.
- `answerActions` acts only for `confirmed_vulnerability` with a completed assessment:
  - `nosql_query_candidate`, contract `mongodb-document-query-v1`, protocol `document-operation-v3` or `-v2`:
    the kind actions are replaced by the actions of the answer, followed by one shared value action and one
    closing reach question (at most five actions after the location and posture lines):
    - `operator`: keys, whole filters, stages, pipelines or commands built in code from named fields; a spread
      or merged filter built from named fields with the fixed conditions last;
    - `expression_text`: no request text in `$where`, `$function`, `$accumulator` or mapReduce, a condition
      expressed with query operators and a computation with aggregation stages; inside an aggregation or update-pipeline expression (where a `$`-string is
      a field path and an object is evaluated) `$literal` or, in `$set` and `$addFields`, only a number or boolean, and a fixed list of field
      names where the request chooses a field;
    - `pattern`: escape every regular-expression metacharacter, or compare the whole value;
    - `name`: map to a fixed list of field, sort, projection, collection or database names with an
      own-property lookup;
    - `written_fields`: copy only named fields into the update or stored document;
    - shared, last, once: every compared or stored request value has its expected type (a primitive wherever a
      primitive is expected), checked before the call; `$eq` has that effect only in a query filter; inside an
      aggregation or update-pipeline expression the value is wrapped in `$literal` even after the type check,
      because a type-checked string that begins with `$` is still a field path there.
    - closing, last, once: a question, not a claim about the code: "Then ask what the repaired call can still
      reach: with an ordinary value, can the request select, create, change, delete or confirm a record or field
      this caller should not reach? If so, look at comparable operations in this project, first those on the same
      collection, for the intended condition, and set it in code where the request cannot replace it." It uses no wording such as
      "does not limit" or "is missing". Reason: in an independent verification, engineers who followed
      operator-only advice left the request free to choose another user's record although a comparable route in
      the same project showed the limit. It reads for every operation: a find or aggregate can select or confirm
      a record, an insert creates one, an update changes one, a delete deletes one, and a database command can do
      any of these; a command without a collection falls to the comparable operations elsewhere in the project.
  - `sql_query_candidate`, contract `sql-text-v1`, protocol `sql-text-operation-v1`: the first (binding) action is
    replaced; `statement_text` asks for a placeholder or bind API with no driver named and notes that `%` and `_`
    in a bound `LIKE` value still widen the match and are escaped, with an `ESCAPE` clause where the database needs
    one, when the value must match literally; and `name` says a name,
    ordering or keyword cannot be bound and must come from a fixed list in code. The other SQL actions stay.
- Saved and exported reports: `findings.json` is never rewritten. A native saved report's HTML and a
  `remediate scan-packet` copy the saved text, so reports written before this slice keep their text; SARIF export
  re-runs `Enrich` and shows the current text. `presentation_version` stays 7.

### Walk-through of the MongoDB actions

Each row is the code an engineer writes by following the answer's whole action set and nothing else (the shared
value action and the reach question included), and what is left. `v` is a request value; `T` the expected
primitive type; `me` the caller's identity. The reach column is what the closing question adds when a comparable
operation in the project shows an intended condition.

| Weakness | Answer | Code produced | Left | Reach question adds |
| --- | --- | --- | --- | --- |
| `$where` built by concatenation | `expression_text` | `find({ name: v })` with `typeof v === T` checked first (no JavaScript, query operator; shared action) | Nothing: an object `v` is rejected | `find({ name: v, owner: me })` when a comparable route limits by owner |
| `$regex` from `v` | `pattern` | `find({ name: { $regex: escapeRegExp(v) } })` or `find({ name: v })`, with `v` a string checked first | Nothing: no metacharacter or operator survives | the same owner condition on the search, set in code |
| `$expr: { $eq: ['$owner', v] }` | `expression_text` or `operator` | `$expr: { $eq: ['$owner', { $literal: v }] }` with `v` type-checked first | Nothing: `$literal` keeps a `$`-string or object as data; neither `$eq` nor the type check alone is relied on here | `$expr` replaced by `owner: me` when the request should not pick the owner |
| `$expr` with a type-checked string, `typeof v === 'string'` then `{ $eq: ['$owner', v] }` | any | `{ $eq: ['$owner', { $literal: v }] }`: the shared action wraps it even after the type check | Nothing: `v = "$owner"` compares as the text `$owner`, not the field | `owner: me` in the filter when the request should not pick the owner |
| Update pipeline `[{ $set: { note: v } }]` | `expression_text` | `[{ $set: { note: { $literal: v } } }]` with `v` checked | Nothing | the update's filter gains `owner: me` |
| Update pipeline `$set` with a type-checked string, `typeof v === 'string'` then `[{ $set: { note: v } }]` | any | `[{ $set: { note: { $literal: v } } }]` | Nothing: `v = "$password"` is stored as that text, not copied from the field | the update's filter gains `owner: me` |
| `$group: { _id: '$' + v }` | `expression_text` or `name` | `$group: { _id: '$' + FIELDS[v] }` with an own-property lookup in a fixed map | Nothing: only listed fields | a `$match: { owner: me }` stage before the group |
| `find(req.body)` (whole filter) | `operator` | `find({ email: b.email, status: b.status })`, each value checked | Nothing | `owner: me` added in code |
| `find({ ...req.query, owner: me })` | `operator` | `find({ status: q.status, owner: me })`, `q.status` checked, fixed condition last | Nothing: keys are named; a merge with fixed conditions last alone is not the advice | already set in code, last |
| `sort({ [v]: 1 })`, `db.collection(v)` | `name` | `sort({ [SORT[v]]: 1 })`, `db.collection(COLLECTIONS[v])` with own-property lookups | Nothing: inherited properties such as `__proto__` are not listed | the listed collections narrowed to those this caller may use |
| `updateOne(q, { $set: req.body })` | `written_fields` | `updateOne(q, { $set: { name: b.name } })`, `b.name` checked | Nothing: an outer `$set` value is data, and the type check rejects an object | `q` built with `owner: me`; a delete or insert gets the same check |

## 5. Scope

| File | New or modified | Reason |
| --- | --- | --- |
| `scan/internal/report/findings.go` | modified | Recommendation built last |
| `scan/internal/report/guidance.go` | modified | `kindGuidance` and `withPosture` split |
| `scan/internal/report/scoped_guidance.go` | modified | Answer actions on the finding path |
| `scan/internal/report/answer_guidance.go` | new | Actions per `request_control` answer |
| `scan/internal/report/advice_status_test.go` | new | AC tests |
| `scan/cli/testdata/architecture-baseline.json` | modified | Report and SARIF hashes of seven fixtures with upload findings |
| `docs/scan/interpreting-results.md`, `docs/scan/analysis/database-injection.md` | modified | Recommendation rules |

## 6. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | For every kind of every registered family, under every judged status and question version plus not-run and failed assessments, no `confirmed_vulnerability` or `poor_practice` record carries the Review title or text, and every Review record (`needs_review`, `needs_evidence`, `supported_potential`) carries the Review title and no "Remediate established" or "Change the observed operation" text. Every kind reaches a finding status in the test | `TestRecommendationFollowsStatusForEveryKind` |
| AC-2 | A confirmed `mongodb-document-query-v1` record under v3 and v2 gets the actions of its answer, every answer's set (`operator` included) says to wrap an expression value in `$literal` even after the type check, none of another answer's actions and none of the general NoSQL actions, ends with the shared value action and then the reach question, each exactly once, has at most five actions after the location and posture lines, and the reach question uses no claim wording ("does not limit", "is missing", "lacks") | `TestDocumentAdviceFollowsRequestControl` |
| AC-3 | A Mongoose record, a document record under the family protocol, a Review document record and a `poor_practice` document record keep today's advice and carry neither the value action nor the reach question | `TestDocumentAdviceFollowsRequestControl` |
| AC-4 | A confirmed `sql-text-v1` record gets the answer's binding (with the `LIKE` and `ESCAPE` note) or name action and no "verified driver" text; a driver-contract SQL finding keeps the driver binding action | `TestSQLTextAdviceFollowsRequestControl` |
| AC-5 | Uses, request digests and signatures in the architecture baseline are unchanged; only report and SARIF hashes move, for fixtures whose upload records are `poor_practice` | `TestArchitectureBaseline` (rebaselined), diff review |
| AC-6 | Every other scan and agent test passes unchanged | `go test ./scan/... ./agent/... -count=1` |

## 7. Decisions

**D-1. Gate on contract and protocol, not on the answer alone.** The answer values mean what the v2 and v3 choices
say only under those protocols; v1 asked a different question.

**D-2. Confirmed only.** `poor_practice` and Review document records keep today's text; no rule maps a Review
answer to repair actions.

**D-3. No presentation version change.** The change is display text; the readers do not compare it, and old saved
reports render their saved text.

## 8. Known limits

- SARIF rule `help` text comes from the first result of each rule, as before; the per-result
  `scan.recommendations` property carries each record's own advice.
- Reports saved before this slice keep the Review text on upload, code and redirect findings until rescanned.

## 9. Implementation and review change log

2026-12-15 · Specified and implemented together on `scan-advice-follows-judgment` from a pilot observation. Cause of
defect 2: `scopedGuidance` ran before `describeInterpreter` and `describeUpload` set the final status; status was
not set after `Enrich`. The SQL text slice was as simple as the document slice and is included.

2026-12-15 · Review r1 · The answer sets had replaced the generic scalar rule, so `expression_text` and `pattern`
steered to an unchecked `find({ name: v })`; "require a non-string type" admitted an object, which an expression
evaluates; and "`$eq`" holds only in a query filter. Every answer now ends with one shared value action, the
expression action admits only `$literal` or a number or boolean, and the walk-through table above checks each set.
The shared action says "the expected type, a primitive wherever a primitive is expected" rather than "a primitive",
because a stored field can legitimately hold an object. The merged-filter action now also says the request chooses
the keys, so following it alone does not leave request keys in the filter. The SQL `statement_text` action notes
`LIKE` wildcards. A `poor_practice` document record test was added.

2026-12-15 · Review r1 addition · Every confirmed MongoDB answer closes with the reach question after the value
action, so a repair that keeps values as data still checks which records an ordinary value can reach. Contract,
AC-2, AC-3 and the walk-through table carry it; the longest list (`operator`, `expression_text`) has four actions.

2026-12-15 · Review r2 · A type check before the call does not stop `"$owner"` inside `$expr` or an update
pipeline, so the value action now says to wrap an expression value in `$literal` even after the type check; two
table rows show the type-checked string. The reach question names create and delete and looks first at the same
collection, then the rest of the project. The `expression_text` action names aggregation stages for a
computation. The SQL `LIKE` note names the `ESCAPE` clause.

2026-12-15 · Review on `remediate-scope-and-document-queries` · A number or boolean is a value only in `$set` and
`$addFields`; in `$project` it means include or exclude. The `expression_text` action now says "or, in $set and
$addFields, accept only a number or boolean", agreeing with the installed document database standard.
`TestDocumentAdviceFollowsRequestControl` pins the narrowed clause, and the agent's drift test ties it to the standard.
