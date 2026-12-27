# Document scope 1 — filter-scope facts for MongoDB document operations

- **Stack.** Branch 1 of a stacked lane of three. It stacks on the NoSQL operand-observation work recorded in
  [SQL and NoSQL judgment](sql-nosql-judgment.md): rounds 5 and 6 are committed at `65588497`, the agent reader fix
  for the v3 question at `e31e2f13`. Contract `mongodb-document-query-v1`, protocol `document-operation-v3`.
  [Branch 2, authorization candidates](document-scope-2-authorization.md) stacks on this branch, and
  [branch 3, filter peers](document-scope-3-filter-peers.md) on branch 2.
- **Asked for by the owner**, 2026-12-14: carry scope evidence into the NoSQL findings, so that a repair of operator
  injection does not leave the request free to choose another caller's record.
- **Scope.** JavaScript and TypeScript, records of the native `mongodb` driver only. Other stores and languages are
  later work ([non-goals](#non-goals-and-follow-ups)).

## 1. Capability

For each native MongoDB operation that takes a filter, Code Scan records a **filter-scope observation**: the top-level
keys of the filter and the objects merged into it, where each value comes from as far as the scanner read it (the
session, a server-assigned value, the request, a constant, or unknown), and structural facts about whether the request
chooses the record or can replace or bypass a key the code fixes. The observation is saved on the NoSQL use as
`filter_scope`. The finding's recommendation gains one scope action when the observation shows that the request
chooses the record. The installed source handoff tells the remediation agent to read both. The decision-model request,
the NoSQL policy, every outcome and every ID are unchanged.

### Problem, stated generically

A NoSQL operator-injection finding on a MongoDB route says what the request can inject. It says nothing about which
records the filter can reach. An engineer who removes the operators can still leave:

- a delete or update filtered only by a request value, where other operations on the same collection fix an owner key;
- a read whose fixed visibility condition is replaced because a request object is spread after it, or merged into the
  filter after it is set;
- a fixed condition placed inside an `$or` whose other element the request supplies, so a document can match without it.

After such a repair the injection record is correctly judged `data_only` and can become Protected, so the report no
longer shows the route. Nothing in the evidence told the engineer to pin the scope. This branch adds that evidence;
branch 2 adds an authorization claim of its own.

## 2. Required reading

- [AGENTS.md](../../../AGENTS.md), the orientation [code structure](../../docs/zazzles-agent-orientation.md#code-structure)
  and [documentation map](../../docs/zazzles-agent-orientation.md#documentation-map).
- [SQL and NoSQL judgment](sql-nosql-judgment.md), round 5: the observation rules this branch follows (recall first,
  literal truth of the cited lines, no safe-leaning sentence to the injection judge), and the round-4 constant rule.
- [Database package operations (spec 19)](detection-generalization/19-database-package-operations.md) S-1 to S-4a:
  how a native driver record is made and what its request holds.
- [NoSQL analysis guide, native MongoDB driver operations](../../../docs/scan/analysis/database-injection.md#native-mongodb-driver-operations).
- [Authorization analysis guide, JavaScript and TypeScript](../../../docs/scan/analysis/authorization.md#javascript-and-typescript).
- [Request size and evidence relevance](../../architecture/request-size-and-evidence-relevance.md#principles),
  principles 3 and 7.
- [Saved findings](../../../docs/scan/findings-schema.md#evidence-and-assessment) and
  [JSON Schema](../../../docs/scan/schema/zazzles.scan.findings.v4.schema.json).
- [Code Scan evidence for the remediation agent](../../../docs/agent/code-scan-evidence.md#triage-investigation-items)
  and the installed [source handoff](../../../agent/assets/remediate/references/sources.md#triage-investigation-items).
- Code, by file:
  - `scan/internal/langjs/document_operand_facts.go`: `documentOperandFacts`, `operandValues` (local names of request
    values), `callNamed`; `document_operand_proof.go`: `operandProof`.
  - `scan/internal/langjs/checks.go`: the `storeContract` branch.
  - `scan/internal/langjs/enumeration.go`: `requestValue`, `localConst`, `serverKeyedStore`, `keyedStoreCall`.
  - `scan/internal/langjs/authorization.go`: `chainOverwrites`, `overwrittenFields`;
    `authorization_reads.go`: `verifiedClaim`, `tokenClaimMembers`; `express_access.go`: `expressEntryAccess`,
    `authMiddlewareContracts`.
  - `scan/internal/langjs/next_practice_cache.go`: `practiceContextKind`; `next_handlers.go`: `unwrapTS`.
  - `scan/internal/report/findings.go` (`describe`, the `scopedGuidance` assignment), `scoped_guidance.go`,
    `guidance.go`.
  - `scan/internal/judge/client.go` (`payloadForm`), `equivalence.go` (`EquivalenceSignature`),
    `document_operation.go` (`documentPayload`).
  - `agent/internal/codescan/intake.go` and `wire_*.go`: the findings reader.
  - Test helpers: `nextRepo` in `scan/internal/langjs/nextjs_test.go`, `operandRecord` in
    `document_operand_facts_test.go`. `authorization_express_test.go` has one Express test to copy the fixture shape
    from; it has no shared helpers.
- Standards: [testing](../../standards/testing.md), [code structure](../../standards/code-structure.md),
  [spec hygiene](../../standards/spec-hygiene.md), [docs hygiene](../../standards/docs-hygiene.md),
  [Remediation skill authoring](../../standards/remediation-skill-authoring.md) for the installed asset, [PR process](../../standards/pr-process.md).
  The implementer re-checks [the standards index](../../standards/index.yaml) against the file list.

## 3. Invariants

1. **No model request changes.** For every record, `payloadForm` bytes and `EquivalenceSignature` are the same with
   `FilterScope` set and nil. `document-operation-v3` is not bumped.
2. **No ID or claim change.** `filter_scope` evidence is never added to `Context`, `Dependencies` or
   `completeness.evidence`: Use IDs hash the first two, and the generic request bundle sends all three. Finding and Use
   IDs are unchanged.
3. **Policy and status unchanged.** No NoSQL outcome, blocker, coverage limit or judged limit changes. No policy reads
   the observation, and nothing moves toward Protected.
4. **Versions unchanged.** `schema_version` 4 and `presentation_version` 7 stay; the field is additive analyzer
   metadata, which the schema already permits on a use.
5. **Literal truth.** Every sentence names the lines it was read from and is true of exactly those lines. A statement
   about absence says only what the scanner read.
6. **No names.** No application, route, file, helper, collection or field name from any sample in runtime logic,
   recommendation text or defaults. Key names in output are copied from the analyzed source.
7. **Cited files unchanged.** A record's cited files are the files of its sink, `Context`, dependency sources and
   transfers, and `completeness.evidence`. Every span in `filter_scope` lies in one of them, so the revision
   comparison's citation set for the record does not change.
8. **Not a family payload.** `filter_scope` is not counted in `savedClaimEndpoint`, so a `nosql_query_candidate`
   still carries none.
9. **Deterministic.** Same input, same bytes: keys and merges in the order of their last write, observations in the kind order of
   [4.5](#45-observations), then by span.

## 4. Semantics

### 4.1 Which calls get an observation

A native MongoDB record (contract `mongodb-document-query-v1`) whose call's member name is in the closed
**filter-position table** gets `filter_scope`, provided the argument at the filter position exists and is not a
function or arrow function (that shape is `Array.prototype.find` or a cursor callback, not a filter). Every other
record gets no field. The table locates the filter; it does not decide what is recorded, so spec 19's rule that
recording needs no method list is untouched. Names follow the MongoDB Node.js driver `Collection` API; `update`,
`remove`, `count`, `findAndModify` and `findOneAndRemove` are the forms of older drivers.

| Methods | Filter position |
| --- | --- |
| `find`, `findOne`, `countDocuments`, `count`, `deleteOne`, `deleteMany`, `remove`, `updateOne`, `updateMany`, `update`, `replaceOne`, `findOneAndUpdate`, `findOneAndDelete`, `findOneAndReplace`, `findOneAndRemove`, `findAndModify` | argument 0 |
| `distinct` | argument 1 |
| `bulkWrite` | for each element of a literal array argument 0 of the form `{ OP: { filter } }` with `OP` one of `updateOne`, `updateMany`, `deleteOne`, `deleteMany`, `replaceOne`: that `filter` |
| `aggregate` | for each top-level element of a literal array argument 0 that is an object literal with the single key `$match`: its operand |

A `bulkWrite` or `aggregate` argument that is not a literal array gives one filter with status `not_determined`,
reason `filter_not_literal`. For `aggregate` with a literal array: no `$match` element and every element an object
literal gives no field; an element that is not an object literal (`[matchStage, { $sort: … }]`, `[...base, …]`) gives
one filter `not_determined`, `filter_not_literal`, position `pipeline[i]`.

### 4.2 Normalization of a value

Before an origin is decided, a value expression is normalized by repeating these steps until none applies:

1. TypeScript and grouping wrappers are removed with `unwrapTS` (parentheses, `as`, `satisfies`, non-null `!`, type
   assertions).
2. An optional member access `a?.b` is read as `a.b`.
3. A conversion that keeps the value's identity is removed: `new ObjectId(x)`, `ObjectId(x)` and
   `ObjectId.createFromHexString(x)`, also spelled `ObjectID` (older drivers) or as the member form `mongodb.ObjectId`,
   with the name imported from `mongodb` or `bson` and not shadowed; `String(x)` and
   `Number(x)` with the global unshadowed; `x.toString()` with no argument; a template literal that is one
   substitution `${x}` and nothing else.
4. **One alias step**: an identifier bound by a `const` declarator in the function that holds the expression, declared
   before it, initialized with an expression (not a destructuring pattern other than a plain property projection
   `const { a } = X` or `const { a: b } = X`, read as `X.a`), and not shadowed at the use, is replaced by its
   initializer. Only one alias step is taken per value.

An operator object around a value (`{ $ne: uid }`, `{ $in: [uid] }`) is not unwrapped. It is a literal object, and
its origin follows the rules below; a session value inside it gives `unknown`, never `session`.

### 4.3 Origin of a value

Rules are applied in this order to the normalized value; the first that holds applies.

| Order | Origin | Holds when |
| --- | --- | --- |
| 1 | `server_assigned` | The value is a member chain `R.c.k` of the handler's request parameter `R`, and a middleware on the entry's chain (registration arguments before the handler) assigns exactly `R.c.k` by an expression statement at the top level of its body (not inside `if`, `switch`, a loop, `try`, a conditional or logical expression, or a nested function), with a right side whose origin in that middleware is `session` or `constant`; and no **write to** `R.c.k` (definition below) exists after that assignment in that middleware, in any other chain middleware, or in the handler before the call, and every chain middleware after the assigning one was resolved and read. Also a keyed lookup in a server-held store that `serverKeyedStore` or `keyedStoreCall` accepts |
| 2 | `session` | **Express:** a member chain `R.m…` with `m` one of `auth`, `user`, `oidc`, or the same member reached through a destructured handler parameter (`({ auth }, res)`, `({ auth: a }, res)`, the projection `verifiedClaim` reads), on an entry whose `expressEntryAccess` authentication is `required`; `R` is not shadowed at the use; no write to `R.m…` exists in any chain middleware other than the listed authentication contracts (`authMiddlewareContracts`) or in the handler before the call, and every chain middleware between the authenticating one and the handler was resolved and read. **Next.js:** a member chain of a value `V` that `practiceContextKind` maps to `next-auth:getServerSession` or `next-auth/next:getServerSession`, where `V` is bound by a `const` and no write to `V` or a member under it exists between its declaration and the call |
| 3 | `request` | The value contains a request value not classified by rules 1 and 2: a member of the request parameter (`requestValue`), a local name that `operandValues` lists for one of the record's dependencies when the identifier resolves to that binding (not shadowed by a parameter or local of the function holding the expression), or an expression whose span contains a dependency's source span. A value that mixes a request value with anything else is `request` |
| 4 | `constant` | A literal tree (literals, and objects and arrays of them), a conversion of 4.2 step 3 applied to a literal, or an identifier bound by a `const` in the same function or module to such a tree. For a primitive `const` nothing more is required. For an object or array `const`: never member-written (`X.k =`, `X[k] =`, `delete X.k`), never passed as a call argument, never aliased and not exported (the round-4 rule) |
| 5 | `unknown` | Anything else, including a value of rule 1 or 2 whose chain has a write, or whose chain middleware could not all be resolved |

A **write to `E`** is an assignment to `E` or to a member under it, a `delete` of either, `E` as the first argument of
`Object.assign`, or `E` (or an object it is a member of, down to the request parameter itself) passed as an argument
to a call other than a listed authentication contract and a response method (`res.status`, `res.json`, `res.send`,
`res.end` and the like). Rules 1 and 2 use this definition; an unresolved chain middleware counts as possibly writing.

**Helper step.** When the call is in a function `F` other than the handler, and a value normalizes to a parameter `P`
of `F`, the origin is the origin of the matching argument at the handler's call of `F`, evaluated in the handler,
only when all of these hold: exactly one call in the handler's body has a callee that is an identifier bound to `F`
(its declaration in the same module, or the import binding of `F`'s export); every parameter of `F` is a plain
positional identifier (no destructuring, default or rest); and `F` does not assign `P` or a member of `P` before the
call. Otherwise the origin is `unknown`. A spread argument at the handler's call of `F` gives `unknown` for every
parameter at or after it. Only one helper step is taken. This is stricter than `operandProof.siteCall`, which matches
by callee name only; the reader does not use `siteCall`. A value that normalizes to a parameter of `F` is decided by
the helper step alone; rules 1 to 5 are not applied to the parameter name.

What stays `unknown` today, by design: `req.session` and other session-store members, a value returned by an
application helper, the result of `jwt.verify` or another token library, NextAuth v5 `auth()` unless the practice
resolver maps it, cookies parsed by application code, and any value two or more helper steps away. Adding these is
follow-up (d).

### 4.4 Reading the filter: one ordered table

The filter expression `A` at the filter position, after `unwrapTS`, is matched against these rows in order. The first
row that matches decides the status, the reason and what is read.

| Row | Shape of `A` | Status and reason | What is read |
| --- | --- | --- | --- |
| 1 | Object literal | `determined` | Its members, by 4.4.1 |
| 2 | Identifier bound by a `const` or `let` declarator in the function holding the call, whose initializer after `unwrapTS` is an object literal | `determined`, unless 4.4.2 gives a reason | The literal, then the statements of 4.4.2 |
| 3 | Identifier, member chain or destructured name whose normalized value (4.2) **is itself a request value**: a member chain of the request parameter that rules 1 and 2 of 4.3 do not classify, a dependency's source expression, or a name `operandValues` lists for a dependency and that resolves to it in scope | `determined`, `request_whole`. For a local name, every reference between its declaration and the call other than the call argument (and other than the filter argument of another call in the table of 4.1) gives `not_determined`, `filter_escapes`. For a member chain of the request parameter, reads are allowed; an assignment to it or to a member under it, a `delete`, or its use as the first argument of `Object.assign` in the function before the call gives `not_determined`, `filter_escapes` | Lines A to B run from the declaration, or from the start of the function body for a member chain, to the call |
| 4 | Identifier that is a parameter of the function holding the call (not the handler) | `determined` when the helper step of 4.3 holds and the matching argument is itself a request value (as row 3), read as row 3; when the argument is an object literal, read as row 1 in the handler with the handler's lines; else `not_determined`, `filter_parameter` | as stated |
| 5 | Call expression | `not_determined`, `filter_from_call` | nothing |
| 6 | Conditional expression, `\|\|`, `??` | `not_determined`, `filter_conditional_expression` | nothing |
| 7 | Any other member chain, or an identifier bound to something rows 2 to 6 do not cover | `not_determined`, `filter_unread_binding` | nothing |
| 8 | Anything else | `not_determined`, `filter_expression_unsupported` | nothing |

An identifier whose alias step (4.2 step 4) yields a call, a conditional, `||` or `??` expression is read by row 5 or 6
on that expression, with the alias line cited. So `const q = buildFilter(req.body, uid); c.find(q)`,
`const q = cond ? req.query : {}` and `const q = sanitize(req.query)` are `not_determined`, never `request_whole`.

#### 4.4.1 Members of an object literal

Members are read in source order, each as a **write**:

- `key: value` and a shorthand `key` with a plain key (identifier, string or number literal): a key write.
- A computed key `[e]`: when `e` is a string literal, a key write of that name; when `e` has origin `request`, a key
  write recorded as key `[computed]` with origin `request` and `computed: true`; otherwise the filter is
  `not_determined`, `computed_key`.
- `...X`: when `X` (after `unwrapTS`) is an object literal, or an identifier of origin `constant` bound to an object
  literal (4.3 rule 4), its members are read in place (inlined); when `X` is a conditional expression whose branches
  are object literals, both branches are inlined and their writes are `conditional`; otherwise a **merge** of `X` with
  its origin.
- `$and` whose value is a literal array of object literals: each element's members are read in place as conjuncts (one
  level). Any other `$and`, and every `$or`, `$nor`, `$expr`, `$where` and `$text`, is a key write with `logical: true`.
  The object-literal elements of a literal `$or` or `$nor` array are also read by these rules, one level, so their keys,
  merges and effective origins are known to the observations of 4.5; their keys are not top-level keys.
- A method, getter or setter member: `not_determined`, `filter_expression_unsupported`.

#### 4.4.2 Statements after a local declaration (row 2)

The reader scans the statements of the function holding the call between the declaration and the call, at any depth,
in source order, except inside nested functions. Each reference to the name must be one of:

| Form | Effect |
| --- | --- |
| `name.k = v`, `name['lit'] = v` | key write of `k` |
| `name.k ??= v`, `name.k \|\|= v` | key write of `k`, `conditional` |
| `Object.assign(name, X1, …)` as an expression statement, `Object` unshadowed | a merge per source, in order; an object-literal source is inlined |
| the filter argument of another call in the table of 4.1 (`countDocuments(f)` before `find(f)`) | none |
| the call argument itself | end |

Any other reference gives `not_determined`: reassignment `filter_reassigned`; `name[e] = v` with non-literal `e`
`computed_key`; a reference inside a loop body `loop_built`; anything else, including `delete name.k`, a nested member
write, an alias, a call argument other than the operation, a read in a condition and a reference in a nested function,
`filter_escapes`.

A write is **conditional** when a branch construct (`if` or `else` branch, `switch` case, `try` or `catch` block,
conditional or logical expression, logical assignment) encloses the write and does not also enclose the call. A write
and a call inside the same `try` block or the same branch are not conditional relative to each other. A key written in
both branches of one `if`/`else` counts as one unconditional write whose origin is the weakest of the two. The same
definition applies to merges and to the members of an object literal (a conditional spread). `lines_read` lists, per
file, the lines from the declaration (or the literal) to the call, plus for row 4 the handler's call statement.

#### 4.4.3 Effective origin

Each key has an **effective origin**: take its last unconditional write and every conditional write after it (all
writes when none is unconditional). The weakest wins, in the order `request`, `unknown`, `constant`, `session`,
`server_assigned`. A key with no unconditional write is `conditional`. Each merge keeps its position and its
`conditional` flag. A key is **fixed** when its effective origin is `constant`, `session` or `server_assigned`, and
**caller-fixed** when it is `session` or `server_assigned`. `merge_before` additionally requires that the key's last
write is unconditional. The filter has **request selection** when a key's effective origin or a merge's origin is
`request`, or the filter is `request_whole`. Empty literal `{}`: determined, no keys; it gets the `empty_filter`
observation and no action.

### 4.5 Observations and sentence forms

Kinds, in output order. Sentences are binding; `L`, `M`, `A`, `B` are line numbers, `k` a key name copied from source,
`X` the cited code cut at 120 characters with an ellipsis.

| Kind | Holds when | Sentence |
| --- | --- | --- |
| `request_whole` | row 3, or row 4 read as row 3 | "The filter passed at line L is the request value `X`; on lines A to B the scanner found no write to it." For row 4: "The filter passed at line L is the parameter `p`, whose argument at the handler's call on line M is the request value `X`; the function holding the call does not write `p` on lines A to B." |
| `request_only` | at least one key, no `logical` key, no merge of another origin, every key's effective origin is `request`, and no key's value contains a `session` or `server_assigned` value | "Every key of the filter at line L (`k1`, `k2`) takes a request value; no key on lines A to B is set from a constant, the session or a server-assigned value." |
| `no_caller_key` | request selection, no caller-fixed key, and neither `request_whole` nor `request_only` holds | "Key(s) `r…` [and the object `X` merged at line M] of the filter at line L take request values; [key `k` mixes a request value with a session value;] [keys `c…` are constants;] [key `u` comes from `X` at line N, which the scanner did not classify;] no other key on lines A to B is set from the session or a server-assigned value." Bracketed parts appear when they apply |
| `merge_after` | a fixed key's last unconditional write precedes a non-inlined merge of origin `request` or `unknown` | "Key `k` is set at line L; the object `X` (from the request \| not read by the scanner) is merged after it at line M; a key `k` in `X` would replace it." With a conditional merge: "…is merged after it inside the conditional construct at line M; …" |
| `merge_before` | a fixed key's last write is unconditional and follows every non-inlined merge of origin `request` or `unknown`, and such a merge exists | "Key `k` is written at line M, after the object `X` merged at line L, so a key `k` in `X` does not replace it; the other top-level keys of `X` are added to the filter." Recorded for branch 2; it triggers no action |
| `fixed_in_request_choice` | **`$or`:** a fixed key `k` appears in an object-literal element of a literal `$or` array (read by 4.4.1), `k` is not a top-level key, and another element is not an object literal, is a spread, or has a key or merge of effective origin `request` or `unknown`. An element all of whose keys are fixed does not make the form hold | "Key `k` (line L) appears inside `$or` at line M and not at the top level of the filter; the `$or` element `X` at line N (has a key from the request \| has a key the scanner did not classify \| was not read by the scanner). A document that matches `X` satisfies this `$or` without `k`." The third choice is for an element that is not an object literal or is a spread |
| | **`$nor`:** a fixed key `k` appears only inside a `$nor` array | "Key `k` (line L) appears only inside `$nor` at line M; there it excludes documents that match it and does not limit the filter to them." |
| | **computed:** a fixed key `k` appears only inside the value of a `[computed]` key | "Key `k` (line L) appears only under the key computed from the request value `X` at line M; the request chooses the name of that key." |
| `fixed_conditional` | a fixed key that is `conditional` (no unconditional write, 4.4.3) | "Key `k` is set only inside the conditional construct at line L." |
| `empty_filter` | determined, no keys and no merges | "The filter at line L has no keys." |

Bounds: at most 16 keys and 16 merges per filter (`keys_omitted`, `merges_omitted` count the rest), at most 8
observations per filter (`observations_omitted`), at most 8 filters per call (`filters_omitted`). Evidence `text` is
the exact source of its span; a span longer than 400 bytes is narrowed to its first line, so text stays bounded and
still matches its span.

### 4.6 When the filter cannot be determined

**Decided default** (2026-12-14, the lead's decision under the owner's recall-first direction; the owner may revisit):
a `not_determined` filter is recorded with its reason and the cited expression, never left silent, and the record's
recommendation carries the unread action of 4.7. The record says only that the scanner did not read how the filter is
built, which is literally true, and it costs no request bytes.

### 4.7 Recommendation text

`scan/internal/report/filter_scope_guidance.go` (new) provides `appendFilterScope(g Guidance, u CandidateUse, f
Finding) Guidance`. It acts only on a `nosql_query_candidate`; a copied `filter_scope` on another use (branch 2) gets no
action from it. **One append site:** `describe` in `report/findings.go`, immediately after
`f.Recommendations = scopedGuidance(u, f)`. The action is appended last, after the investigation cap of six actions
and after the default investigation action, so both still appear. It is not appended when `f.Status` is
`not_applicable` (that claim has no remediation). The text is the same for finding, Review and protection records,
because the scope question does not depend on the injection answer.

- **Scope action**, when any filter has an **action-bearing observation**, for the first such filter in position
  order. `request_whole`, `request_only` and `no_caller_key` are always action-bearing. `merge_after`,
  `fixed_in_request_choice` and `fixed_conditional` are action-bearing only when the observation's key is
  caller-fixed, or the filter has no caller-fixed key whose last write is unconditional and follows every `request` or
  `unknown` merge; otherwise the observation is saved and no action is appended (so `{ owner: uid, $nor: [{ deleted:
  true }] }` and a conditional constant key beside a sound `owner: uid` get none). Text:
  "Filter at FILE:LINE: SENTENCE Removing operators or rebuilding the filter from allow-listed scalar fields does not
  stop the request from choosing which record this operation reads or changes. Set the owner or scope condition from
  the authenticated session or a constant, after every request-derived part of the filter, or state in the change why
  this operation needs none."
- **Unread action**, when every filter is `not_determined`:
  "The scanner did not read how the filter at FILE:LINE is built (REASON). After repairing operator handling, confirm
  that the filter limits this operation to records the caller may reach, or state why it needs no limit."
- **Nothing** otherwise, and for a use with no `filter_scope`.

`SENTENCE` is the sentence of that filter's first action-bearing observation, in the kind order of 4.5; `REASON` is
the first filter's `reason_text` (4.9). A folded finding shows the representative caller's action only, as every
folded recommendation does. Saved reports rebuild recommendations from uses (`report.Enrich`): a report saved before this branch has no `filter_scope` and keeps its text.

### 4.8 Reaching the remediation agent

**Decided path:** the agent intake carries neither recommendations nor `filter_scope`; it carries the item's `use_id`.
The measured failure was in repairs of reported injection, which are `repair` items, so the sentence must reach the
implementer of a repair, not only triage. In the installed source handoff
(`agent/assets/remediate/references/sources.md`) the sentence is added to "Select work from Scan evidence", directly
after the list of what the implementer is given, and to "Choose the repair". In `docs/agent/code-scan-evidence.md` it is
added to "Inspect a saved baseline", after the paragraph that says which statuses enter the repair list. The triage
section of each file links to it. The sentence:

"For a MongoDB document-operation item, read the `filter_scope` and the finding's `recommendations` of the item's use in
`findings.json`; they state whether the request chooses which record the operation reaches."

The intake code is unchanged; an acceptance test shows that a saved pair with `filter_scope` passes intake with the same
IDs (AC-10).

### 4.9 Reporting

`findings.json`, on each qualifying `nosql_query_candidate` use (abbreviated: every evidence item has the full
ordinary evidence shape with `kind`, `text`, `span` and `sha256`):

```json
"filter_scope": {
  "filters": [{
    "position": "argument 0",
    "status": "determined",
    "argument": {"kind": "filter_argument"},
    "lines_read": [{"file": "lib/a.js", "start_line": 12, "end_line": 19}],
    "keys": [{"key": "k", "origin": "session", "value": {"kind": "filter_key_value"}}],
    "merges": [{"origin": "request", "index": 2, "value": {"kind": "filter_merge"}}],
    "observations": [{"kind": "merge_after", "key": "k", "text": "...", "evidence": [{"kind": "filter_merge"}]}]
  }]
}
```

Per key: `key`, `origin` (the effective origin of 4.4.3), `conditional`, `computed`, `logical`, `value` and, when conditional, `condition` (evidence of
the enclosing construct's condition). Per merge: `origin`, `index` (its place in the write order), `conditional`,
`value`. `status` is `determined` or `not_determined`; `reason` and `reason_text` only for the latter. `position` is
`argument 0`, `argument 1`, `bulkWrite[i]`, `pipeline[i].$match` or `pipeline[i]`. Evidence kinds: `filter_argument`,
`filter_key_value`, `filter_merge`, `filter_condition`. HTML and SARIF show the recommendation only. `reason` is from
the closed list below; `reason_text` is the fixed text with its line number filled in:

| `reason` | `reason_text` |
| --- | --- |
| `filter_not_literal` | "the pipeline or operation list at line L is not a literal array the scanner reads element by element" |
| `filter_escapes` | "the variable is used on line L in a way the scanner does not follow" |
| `filter_reassigned` | "the variable is reassigned on line L" |
| `computed_key` | "a key is computed on line L in a form the scanner does not read" |
| `loop_built` | "the variable is written inside the loop at line L" |
| `filter_parameter` | "the filter is the parameter `p` of the function at line L, which the scanner did not follow to one argument at a caller" |
| `filter_from_call` | "built by the call at line L" and, when a dependency's source lies inside the call's arguments, ", which receives the request value `X`" |
| `filter_conditional_expression` | "chosen by the conditional expression at line L" |
| `filter_unread_binding` | "the expression `X` at line L is bound outside what the scanner reads" |
| `filter_expression_unsupported` | "the filter expression at line L has a form the scanner does not read" |

Long spans: a consumer must locate the filter argument with `filterArgs`, not from a saved span, because a span over
400 bytes is narrowed to its first line.

## 5. Scope and review shape

**Allowed directories:** `scan/internal/analysis/`, `scan/internal/langjs/`, `scan/internal/report/`,
`scan/internal/judge/` (tests only), `agent/internal/codescan/` (tests only), `agent/assets/remediate/references/`,
`agent/install/` (tests only, if they pin the changed text), `docs/scan/`, `docs/agent/`. One draft PR to `stage`, the
lowest branch of a `gh-stack` lane, in two commits: **commit A** types, saved validation, schema, guidance and the
agent line; **commit B** the reader.

| File | New or modified | Commit | Reason |
| --- | --- | --- | --- |
| `scan/internal/analysis/filter_scope.go` | new | A | Types, closed lists, `Validate` |
| `scan/internal/analysis/analysis.go` | modified | A | `CandidateUse.FilterScope`, JSON `filter_scope`, omitted when nil |
| `scan/internal/analysis/saved_evidence.go` | modified | A | Closed values and the cited-files rule of invariant 7 |
| `docs/scan/schema/zazzles.scan.findings.v4.schema.json` | modified | A | Optional `filter_scope` projection, so `TestSavedReportSchema` stays green in commit A |
| `scan/internal/report/filter_scope_guidance.go` | new | A | `appendFilterScope` |
| `scan/internal/report/findings.go` | modified | A | The one append site |
| `scan/internal/report/filter_scope_guidance_test.go` | new | A | AC-7 on hand-built uses |
| `scan/internal/judge/document_operation_test.go` | modified | A | AC-6 on hand-built uses |
| `scan/internal/analysis/saved_references_test.go` | modified | A | AC-8 |
| `agent/assets/remediate/references/sources.md`, `docs/agent/code-scan-evidence.md` | modified | A | The sentence of 4.8 |
| `agent/internal/codescan/filter_scope_intake_test.go` | new | A | AC-10 |
| `scan/internal/langjs/document_filter_scope.go` | new | B | Position function, normalization, origins, reader, observations |
| `scan/internal/langjs/checks.go` | modified | B | One call beside `documentOperandFacts` |
| `scan/internal/langjs/document_filter_scope_test.go` | new | B | AC-1 to AC-5 |
| `docs/scan/findings-schema.md`, `docs/scan/analysis/database-injection.md` | modified | B | Field description; filter-scope paragraph |

`scan/internal/report/guidance.go` and `scoped_guidance.go` are not changed. The lead adds the
[specification index](../spec-index.md) rows.

### Non-goals and follow-ups

Not in this branch: sending the observation to any model; any policy or status change; changing the agent intake
code; an authorization record (branch 2); Mongoose, MarsDB and other stores. Post-1.0.0 follow-ups, tracked in
[GitHub issue 207](https://github.com/zazzcode/zazzles/issues/207) and out of scope for this lane:

- (a) ranking unscoped writes and deletes above unscoped reads in presentation;
- (b) detecting request-controlled comparison oracles against secret or census fields (prefix or equality probes that
  return a boolean or a count);
- (c) other stores and ORMs (Mongoose, MarsDB, Prisma, SQL drivers) and other languages;
- (d) middleware and data-access-layer authorization modeling, including session stores and token libraries.

## 6. Decisions

**D-1. Report only; do not send the observation to the injection judge.**
**Why.** The injection question asks what the request can inject. Spec 19 and rounds 1 to 5 measured that added
sentences move unrelated injection answers; sending would need a protocol bump and a paid re-measure of every MongoDB
record for no gain in the injection verdict. Scope is judged in branch 2 by the authorization family.
**Rejected alternative.** Add it to `scanner_facts` — lost because it moves the bytes of every filter record (rule 7).

**D-2. `not_determined` is recorded, and gets the unread action** ([4.6](#46-when-the-filter-cannot-be-determined)).
**Why.** Recall first; the reader learns that scope was not read, at no request cost.

**D-3. A closed filter-position table, used only to locate the filter.**
**Why.** The filter's position depends on the driver method; the record stays method-agnostic.

**D-4. Origins come from existing readers, narrowed by stated disqualifiers.**
**Why.** `chainOverwrites` and `verifiedClaim` decide from a member name only; on their own they can call a request
value `server_assigned` or `session`. The disqualifiers of 4.3 keep every fixed origin literally true; each has a twin
test. A narrow `session` under-reports, and `unknown` is recall-safe because it is never counted as fixed.

**D-5. A typed field on the use, not an evidence role** (invariant 2).
**Why.** Evidence roles and `Context` reach the request bundle and Use IDs; a typed field reaches neither.

**D-6. One scope action, same text for every record type, one append site.**
**Why.** A Protected injection record is exactly where the problem was invisible; one site avoids duplicates and keeps
the existing caps intact.

**D-7. The agent reads the field through one handoff sentence, not a new intake field.**
**Why.** The intake already carries the item's `use_id`; a new intake field would change the intake schema, which this
evidence does not need.

## 7. Agent implementation rules

- **Worktree.** The worktree the owner assigns, verified per [AGENTS.md](../../../AGENTS.md#worktree-location). The
  lane is stacked with `gh-stack` in that one worktree. Commit and push only the feature branch; never merge; the PR
  starts as a draft and targets `stage`. Verify `git config user.name` and the `gh` profile before pushing.
- **Commits.** Commit A and commit B of section 5, each green. Scope check:
  `git diff "$(git merge-base stage HEAD)" --stat` lists only the files in section 5.
- **Run log.** `.zazz/ephemeral/document-scope-run-log.md`, section "Branch 1", append only: standards verification,
  owner answers, commits with command outcomes, deviations, evidence paths.
- **Agents.** A lead on `[opus]` owns integration, review and gates. A `[sonnet]` implementer may take commit A; commit
  B (normalization, origins, reader, observations) needs `[opus]`. Every agent is started with an explicit model, its
  description begins with that model, and every progress and final report has an agent, role and model table. Agents
  share the one checkout and own disjoint files; work on a shared file runs one agent at a time. No agent gets its own
  worktree or clone.
- **Autonomy.** Hard: invariants, scope, ACs, the tables of 4.1 to 4.5, the sentences, the reason list. Adaptive:
  helper names, file split, test helper mechanics.
- **Paid calls.** None. Every acceptance item is offline.
- **Halt conditions.** Stop and ask the owner when: the same test fails three times in a row; a file outside section 5
  must change; any request byte, Use ID or Finding ID changes; a policy or saved-protection check would need a change;
  a sentence cannot be made literally true for a fixture; a standard not listed in section 2 matches the file list.

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | Observations on twins: owner key last vs before a request spread (`merge_before` vs `merge_after`); constant visibility flag vs the same flag followed by `Object.assign(filter, req.query)`; fixed key at top level vs only inside `$or` with a request element; `$nor` and computed forms; `find(req.body)` and `const q = req.query; find(q)` give `request_whole`; delete by request `_id` only gives `request_only`; `deleteOne({ _id: req.body.id, archived: false })` gives `no_caller_key`; `deleteMany({ ...req.body, archived: false })` gives a request merge and `no_caller_key`; a key set inside one `if` gives `fixed_conditional`, set in both branches does not; `{$and: [{o: uid}, {$or: req.body.or}]}` is flattened and is not `request_only`; `{}` gives `empty_filter`. Conditional writes and effective origin: declaration, writes and call inside one `try` give no `fixed_conditional`; `f.o = req.query.o; if (x) f.o = uid` gives `no_caller_key`; `if (a) f.o = req.query.o; else f.o = uid` gives effective origin `request`; `Object.assign(f, req.query); if (c) f.o = uid` gives no `merge_before`. `$or`: `{ _id: id, $or: [{ o: uid }, { m: uid }] }` gives no `fixed_in_request_choice`; `[{ o: uid }, { m: req.body.m }]` does. `{ [req.query.f]: { o: uid } }` gives the computed form with "chooses the name of that key". `{ o: { $in: [uid, req.body.x] } }` gives `no_caller_key` with the mixed-value bracket, not `request_only`. `...DEFAULTS` of a constant object literal is inlined | `TestFilterScopeObservations` |
| AC-2 | Origins and their disqualifiers, each a twin: Express `req.auth.sub` on a `required` entry is `session`, on an entry with access `none` is `request`, with a chain middleware assigning `req.user` from a query is `request`, with a handler statement `req.user = req.body.user` before the call is `request`; `const uid = req.auth.sub` then `{o: uid}` is `session`; `new ObjectId(session.user.id)`, `String(req.auth.sub)`, `session?.user?.id`, `uid!` keep `session`; `{o: {$ne: uid}}` is `unknown`; a chain middleware's top-level `req.body.o = req.auth.sub` makes `req.body.o` `server_assigned`, the same inside `if`, or `req.body.o = String(req.body.o)`, does not; `const B = {p: true}` is `constant`, with `B.p = req.query.p` anywhere it is not; `getUser(req).id` and `req.session.uid` are `unknown`; `({ auth }, res)` with `auth.sub` is `session`. Write forms, each a twin: a chain middleware `Object.assign(req.body, req.query)` after the assigning one makes `req.body.o` `unknown`; `Object.assign(req.user, req.body)` or `attach(req)` in the handler makes `req.user.id` `unknown`; `enrich(session, body)` makes the next-auth value `unknown`; an unresolved chain middleware after the assigning one makes it `unknown`; `const PAGE = 20` passed to a call stays `constant`; App Router `const { id } = await request.json()` then `{_id: new ObjectId(id)}` is `request` | `TestFilterScopeOrigins` |
| AC-3 | Helper step: one direct call with plain positional parameters takes the argument's origin; `Promise.all([a.remove(sessionId), n.remove(body.o)])` (two calls of same-named functions), two call sites of the helper, a destructured or defaulted parameter, a helper that writes the parameter, a spread argument at the call, and a second helper step give `unknown`; handler `const owner = req.body.newOwner; await transfer(session.user.id, owner)` with helper `function transfer(owner, next) { return c.updateOne({ owner }, …) }` gives key `owner` origin `session` (the helper's parameter, not the handler's name) | `TestFilterScopeHelperStep` |
| AC-4 | Every row of 4.4 and every reason of 4.9 has one fixture; `find(JSON.parse(req.query.q))` and `find(sanitize(req.body))` give `filter_from_call` with the request value named; a filter read in a condition gives `filter_escapes`; a `let` reassigned gives `filter_reassigned`; `const q = buildFilter(req.body, uid)`, `const q = cond ? req.query : {}` and `const q = sanitize(req.query)` passed by name give `filter_from_call` or `filter_conditional_expression`, never `request_whole`; `find(req.body)` gives `request_whole` although `req.body` is read elsewhere, and `Object.assign(req.body, x)` before it gives `filter_escapes`; `countDocuments(f)` then `find(f)` reads both; `aggregate([{ $sort: … }])` gives no field and `aggregate([stage, { $match: … }])` gives `pipeline[0]` `filter_not_literal` | `TestFilterScopeShapes` |
| AC-5 | Positions and table: `bulkWrite` members and `$match` stages each get an item with their position; `findOneAndRemove` and `findAndModify` are read; `insertOne`, `estimatedDocumentCount`, a call with no filter argument and `toArray()` result `.find(d => …)` get no field. Every AC-1 row passes again with keys and collection renamed to arbitrary identifiers | `TestFilterScopePositions`, renamed rows of `TestFilterScopeObservations` |
| AC-6 | On hand-built native MongoDB uses with `FilterScope` of each status and of every kind, `payloadForm` bytes and `EquivalenceSignature` equal those with `FilterScope` nil | `TestDocumentOperationRequestIgnoresFilterScope` |
| AC-7 | On hand-built uses: the scope action appears exactly when a listed kind holds, last in the actions, for finding, Review (after the six-action cap and with the default investigation action kept) and protection records; the unread action exactly when every filter is `not_determined`; nothing for `not_applicable`, for `merge_before` alone, or with no field; every other action is unchanged | `TestFilterScopeGuidance` |
| AC-8 | A saved report with `filter_scope` round-trips through `ReadSaved` and `ValidateSaved`; an unknown origin, kind or reason, and a span outside the record's cited files (invariant 7), is rejected; a report without the field renders as before; `savedClaimEndpoint` still accepts the NoSQL use | `TestSavedFilterScope` |
| AC-9 | Offline measurement: on an unjudged scan of a JS/TS sample with native MongoDB records, the run log records the number of filters by status, reason and kind, the number of recommendations that gain an action, and a hand audit of every observation sentence against its cited lines, with each failure listed. The findings of a fixture with no native MongoDB record are byte-identical to the parent commit's. No threshold is set from one sample | Run log, "Branch 1 measurement"; `TestFilterScopeLeavesOtherFindings` |
| AC-10 | Agent reader: a saved findings and run pair whose NoSQL use has `filter_scope` passes intake, and its Finding and Use IDs and item fields equal those of the same pair with the field removed; the source handoff carries the sentence of 4.8 in "Select work from Scan evidence" and "Choose the repair", and `docs/agent/code-scan-evidence.md` in "Inspect a saved baseline", each triage section linking to it | `TestIntakeAcceptsFilterScope`; the installer tests |
| AC-11 | `go build ./...`, `go vet ./...`, `go test -race ./scan/... ./agent/...`, gofmt on changed Go files, and `go run ./tools/mdlint -all` on each directory with a changed document pass | Run log |

## 9. Test strategy

Reference data is created: synthetic Next.js Pages API, App Router and Express fixtures written inline. Next.js uses
`nextRepo` and `operandRecord`; Express fixtures copy the registration shape of `authorization_express_test.go` into a
small local helper. Judge, report and agent tests build uses and saved pairs by hand, because those packages cannot
import langjs test helpers. No sample application file is copied.

- `TestFilterScopeObservations` — one table, one row per kind and twin (AC-1), each run once with natural names and
  once renamed (AC-5); asserts kind, key, origin, and that each sentence's line numbers exist in the fixture and the
  quoted code occurs on them. Each fixture is analyzed twice and the field bytes compared (invariant 9).
- `TestFilterScopeOrigins` — one table over every origin rule and disqualifier (AC-2).
- `TestFilterScopeHelperStep` — one table (AC-3).
- `TestFilterScopeShapes` — one row per row of 4.4 and per reason (AC-4).
- `TestFilterScopePositions` — table over methods and positions (AC-5).
- `TestDocumentOperationRequestIgnoresFilterScope` — the guard for invariants 1 and 2 (AC-6).
- `TestFilterScopeGuidance` — kinds across record types (AC-7).
- `TestSavedFilterScope` — round trip and rejections (AC-8).
- `TestFilterScopeLeavesOtherFindings` — one Express fixture with Sequelize and SQL records, findings bytes compared
  with a golden file written from the parent commit (AC-9).
- `TestIntakeAcceptsFilterScope` — in `agent/internal/codescan` (AC-10).

Not added: tests of private helpers, whole-report golden files of MongoDB fixtures, a per-method byte test.

## 10. TDD entry point and execution sequence

**First failing test:** the scope-action row of `TestFilterScopeGuidance` for `merge_after`, on a hand-built use.

1. **Commit A.** Types and `Validate`; the field; saved validation; schema projection; `appendFilterScope` and the
   append site; the handoff sentence in both places; AC-6, AC-7, AC-8, AC-10.
2. **Commit B.** Position function, normalization, origins, the 4.4 reader, observations, the hook in `checks.go`;
   AC-1 to AC-5; the two documents; AC-9 and AC-11.

**Locked seam for branch 2 and branch 3** (shape binding, bodies adaptive):

```go
// scan/internal/analysis/filter_scope.go
type FilterScope struct {
	Filters        []FilterRead `json:"filters"`
	FiltersOmitted int          `json:"filters_omitted,omitempty"`
}

type FilterRead struct {
	Position            string              `json:"position"`
	Status              string              `json:"status"` // determined | not_determined
	Reason              string              `json:"reason,omitempty"`
	ReasonText          string              `json:"reason_text,omitempty"`
	Argument            Evidence            `json:"argument"`
	LinesRead           []LineRange         `json:"lines_read"`
	Keys                []FilterKey         `json:"keys,omitempty"`
	Merges              []FilterMerge       `json:"merges,omitempty"`
	Observations        []FilterObservation `json:"observations,omitempty"`
	KeysOmitted         int                 `json:"keys_omitted,omitempty"`
	MergesOmitted       int                 `json:"merges_omitted,omitempty"`
	ObservationsOmitted int                 `json:"observations_omitted,omitempty"`
}

type LineRange struct {
	File      string `json:"file"`
	StartLine int    `json:"start_line"`
	EndLine   int    `json:"end_line"`
}

type FilterKey struct {
	Key         string    `json:"key"`
	Origin      string    `json:"origin"` // server_assigned | session | request | constant | unknown
	Conditional bool      `json:"conditional,omitempty"`
	Computed    bool      `json:"computed,omitempty"`
	Logical     bool      `json:"logical,omitempty"`
	Value       Evidence  `json:"value"`
	Condition   *Evidence `json:"condition,omitempty"`
}

type FilterMerge struct {
	Origin      string   `json:"origin"`
	Index       int      `json:"index"`
	Conditional bool     `json:"conditional,omitempty"`
	Value       Evidence `json:"value"`
}

type FilterObservation struct {
	Kind     string     `json:"kind"`
	Key      string     `json:"key,omitempty"`
	Text     string     `json:"text"`
	Evidence []Evidence `json:"evidence"`
}

func (f *FilterScope) Validate() error
func (f FilterRead) RequestSelected() bool // 4.4.3
func (f FilterRead) CallerFixedKeys() []FilterKey

// scan/internal/langjs/document_filter_scope.go
type filterArg struct {
	position string
	node     *sitter.Node // nil with a not_determined reason
	reason   string
}

// filterContext carries what the record knows; every field is optional. With no
// handler and no dependencies, request and session origins are not decided and
// such values are unknown.
type filterContext struct {
	handler     *sourceModule
	handlerBody *sitter.Node
	entry       *analysis.EntryPoint
	values      []operandValue
}

func filterArgs(m *sourceModule, call *sitter.Node) ([]filterArg, bool) // false: not in the table, no field
func (s *moduleSet) readFilters(m *sourceModule, call *sitter.Node, ctx filterContext) *analysis.FilterScope
// The hook passes the report so the entry is available before EntryFacts is bound.
func (s *moduleSet) filterScope(report *analysis.AnalysisReport, u *analysis.CandidateUse) // sets u.FilterScope

// scan/internal/report/filter_scope_guidance.go
func appendFilterScope(g Guidance, u analysis.CandidateUse, f analysis.Finding) Guidance
```

`LineRange` reuses an existing type if one with the same JSON shape exists.

## 11. Definition of done

- [ ] Section 2 read; standards index checked against the file list; result in the run log.
- [ ] AC-1 to AC-11 green or recorded, each with its test, command or run-log entry.
- [ ] `git diff "$(git merge-base stage HEAD)" --stat` matches section 5.
- [ ] An independent `[opus]` reviewer, started fresh with this specification and the diff, reports no open item.
- [ ] Draft PR to `stage` links this specification and lists each AC with its evidence.

## 12. Open questions

None open. Decided default, 2026-12-14, the lead's decision under the owner's recall-first direction, which the owner
may revisit: the unread action is emitted for a record whose every filter is `not_determined`, worded "confirm that the
filter limits…" ([4.6](#46-when-the-filter-cannot-be-determined), [4.7](#47-recommendation-text)).

## 13. Run log protocol

Local and ignored: `.zazz/ephemeral/document-scope-run-log.md`, one section per branch. Append only. At session start
read this specification, the run log and `git log --oneline "$(git merge-base stage HEAD)"..HEAD`.

## 14. Agent implementation prompt

```text
You are the [opus] lead for "Document scope 1 — filter-scope facts" in the zazzles repository.
Worktree: the one the owner assigned; verify it per AGENTS.md before editing.
Specification: .zazz/specifications/scan/document-scope-1-filter-facts.md. Run log:
.zazz/ephemeral/document-scope-run-log.md, section "Branch 1". No tracker is used.
Read AGENTS.md, then section 2 of the specification. Follow section 7 for commits, agents, scope and
halt conditions. Work test-first from section 10, commit A then commit B. You may start a [sonnet]
implementer for commit A and an [opus] implementer for commit B, each with an explicit model, a
description that begins with the model, and disjoint files. Show an agent, role and model table when
you start agents and in every report; any agent you start that can start agents must do the same and
report the models it used. Review every diff and run the gates yourself. No paid calls.
When green, start a fresh [opus] verifier with this prompt:
  "Verify branch 1 of the document-scope lane against
   .zazz/specifications/scan/document-scope-1-filter-facts.md. Check each invariant and AC against
   the diff and the tests, run the AC-11 commands, and check every observation sentence in the
   fixtures for literal truth against its cited lines, including each origin disqualifier. Report
   PASS or FAIL per item, with file and line for each failure. Do not edit files."
Deliver: the branch pushed, the draft PR to stage, the run log updated, and the verifier report.
```

## 15. Implementation and review change log

### 2026-12-14 — Review r1 applied before implementation

An independent review (`[fable]`, review r1) found the draft not ready. Changes, by item: origin rules reordered and
aliases specified (4.2, 4.3; S1-M1); disqualifiers for `server_assigned`, `session`, `constant` and the helper step,
each with a twin (4.3, AC-2, AC-3; S1-M2); origin-preserving conversions listed, operator objects `unknown` (4.2;
S1-M3); `no_caller_key` added so a constant key does not silence the action (4.5; S1-M4); `merges` added and a request
merge counts as request selection (4.4.3, 4.9; S1-M5); one ordered shape table with a catch-all reason replaces the
steps (4.4; S1-M6); every sentence rewritten to be literally true, the `$nor` and computed forms written out, the
unread action reworded (4.5, 4.7; S1-M7); delivery to the agent through one handoff sentence, with an intake AC (4.8,
AC-10; S1-M8); a reader seam usable without a use (section 10; S1-M9). Should-fix and minor items: one append site,
AC-6 on hand-built uses, AC-9 offline, versions and ID invariant stated, `lines_read` a list, cited files defined,
evidence text bounded, method table corrected, schema moved to commit A, code references corrected, header updated,
follow-ups tied to issue 207. The unread action is recorded as a decided default. Branch 3 split out of branch 2.

### 2026-12-14 — Review r2 applied before implementation

The confirmation review (`[fable]`, review r2) listed seven remaining items, applied with its wording: conditional
writes defined by a branch construct that encloses the write but not the call, and an effective origin where the
weakest of the last unconditional write and later conditional writes wins (4.4.2, 4.4.3, 4.5; R2-1); row 3 requires a
value that is itself a request value, with separate provisos for a local name and a request member chain, and aliases
of calls and conditionals read by rows 5 and 6 (4.4; R2-2); a "write to `E`" includes an `Object.assign` target and
passing the object to a call, and every later chain middleware must have been read (4.3; R2-3); literal `$or` and
`$nor` elements read by their keys, the action gated for the three structural kinds, the computed and mixed-value
sentences corrected (4.4.1, 4.5, 4.7; R2-4); the reason texts written, the action sentence taken from the first
action-bearing observation, and the `aggregate` rules for no `$match` and non-literal elements (4.1, 4.7, 4.9; R2-5);
the handoff sentence placed where repair implementers read it (4.8, AC-10; R2-6); scope-resolved names and the helper
step deciding parameters alone (4.3, AC-3; R2-7). Should-fix: the hook takes the report; the action acts only on
NoSQL uses; a second table-method call may use the same variable; constant object spreads are inlined; the primitive
constant rule; destructured handler parameters; consumers locate the argument with `filterArgs`; `ObjectID` and
`mongodb.ObjectId`; a spread argument at the helper call; row 2 tested after `unwrapTS`; row 7 renamed
`filter_unread_binding`.
