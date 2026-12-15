# Document scope 2 — authorization candidates for MongoDB document operations

- **Stack.** Branch 2 of a stacked lane of three. It stacks on
  [branch 1, filter-scope facts](document-scope-1-filter-facts.md) and uses its locked reader seam
  ([section 4.1](#41-integration-seam-with-branch-1)). [Branch 3, filter peers](document-scope-3-filter-peers.md)
  stacks on this branch.
- **Asked for by the owner**, 2026-12-14: when a MongoDB route lets an ordinary, well-typed request value choose another
  caller's record, Code Scan must report an authorization claim, not only a NoSQL injection claim.
- **Scope.** JavaScript and TypeScript, native `mongodb` driver operations on Express and Next.js HTTP entries. Other
  stores, entry kinds and languages are later work ([non-goals](#non-goals-and-follow-ups)).
- **Entry condition.** Branch 1 is merged or below this branch, with its origin disqualifier tests (AC-2, AC-3) and its
  conditional-write and write-form rules (branch 1 4.3 "write to `E`", 4.4.2, 4.4.3) green. A guard rests on those
  origins.

## 1. Capability

Code Scan emits an `authorization_candidate` (existing family, existing three questions, existing policy with one
narrowing rule) for a native MongoDB delete, update or bounded read whose filter the request selects. The record
carries the branch-1 `filter_scope`, turns a caller-fixed key the request cannot replace into an `ownership_check`
guard of form `query_scope`, records an early exit that compares a stored value with the session as a
`result_comparison` guard, and links to the NoSQL record on the same call, so the engineer and the remediation agent
see both claims on one operation.

### What the code does today, and what this corrects in the brief

The brief said the `authorization` family exists only for PHP and Symfony. The JavaScript front end
(`scan/internal/langjs/authorization.go`, `authorization_reads.go`) already records Express object-level candidates
for Sequelize writes, instance writes, Mongoose `findById` and `findOne` reads of owned models, and an `update` or
`remove` on a Mongo-style collection. What it does not cover, and what a native-driver application hits:

- native driver methods (`updateOne`, `deleteMany`, `findOneAndUpdate`, `find`, …): the collection rule matches only
  `update` and `remove`;
- Next.js entries: the producer reads Express entries only;
- reads with no schema: the read rule needs a Sequelize `belongsTo` or a Mongoose `ref` to a credential model; the
  native driver has neither, so the census and `owner_reference` cannot apply;
- sibling comparison: `peer_access` lists other entries that write the same storage key, with access and guard kinds;
  it compares roles, not filter keys. [Branch 3](document-scope-3-filter-peers.md) adds `filter_peers`.

## 2. Required reading

- Everything in [branch 1, section 2](document-scope-1-filter-facts.md#2-required-reading), and branch 1's
  [section 10 seam](document-scope-1-filter-facts.md#10-tdd-entry-point-and-execution-sequence).
- [Authorization analysis guide](../../../docs/scan/analysis/authorization.md), all sections.
- [Branch 2 of the Symfony lane](symfony-more-analyzers-2.md): the family's facts, questions and policy order.
- [Juice Shop and Next.js hardening 3](juiceshop-nextjs-hardening-3.md): the JavaScript `query_scope` and
  `written_values` decisions.
- [Mass assignment, security-field census](../../../docs/scan/analysis/mass-assignment.md#security-field-census).
- [Code Scan evidence for the remediation agent](../../../docs/agent/code-scan-evidence.md#triage-investigation-items)
  and the installed [source handoff](../../../agent/assets/remediate/references/sources.md#triage-investigation-items).
- Code:
  - `scan/internal/analysis/authorization.go`, `saved_protection.go` (`savedAuthorizationControls`).
  - `scan/internal/analysispacks/authorization.go`, `select.go` (`selectUse` requires `sink_binding` for a
    `RequiresAPI` family), `families.go`.
  - `scan/internal/judge/authorization.go`, `validation.go` (`protocolVersion`), `client.go` (family instructions).
  - `scan/internal/langjs/authorization.go`, `authorization_reads.go` (`sentResult`, `resultComparisons`),
    `authorization_participation.go`, `express_access.go`, `analysis.go` (producer order), `checks.go`,
    `node_input_facts.go` (`assembleNodeInputs`, `operationCentered`).
  - `scan/internal/report/findings.go`, `p5_explain.go` (`explainOutcomes`, `linkIndependentClaims`), `guidance.go`.
  - `agent/internal/codescan/wire_protection.go` (`authorizationProof`), `intake.go`.

## 3. Invariants

1. **Existing records unchanged.** Every authorization, NoSQL and other request that exists without this branch keeps
   its bytes, checked against request digests recorded on the branch-1 commit. `authorization-components-v9`,
   `authorization-response-disclosure-v1`, `authorization-participation-v1` and `document-operation-v3` are not bumped.
2. **Nothing moves toward Protected by a new rule.** The policy addition ([4.8](#48-policy)) only turns an outcome into
   Review. A new record reaches Protected only through the existing policy and the existing saved protection checks.
3. **Literal truth.** Every fact sent to the model is true of the lines it cites. The contract text states exactly
   which conditions the scanner classifies.
4. **No names.** No application, route, file, helper, collection or field name from any sample in runtime logic,
   instructions, recommendation text or defaults.
5. **Additive records.** The NoSQL record on the same call keeps its ID, evidence, request and outcome. An operation
   already recorded by the existing JavaScript producer is not recorded twice.
6. **Deterministic.** Records in use-list order of their NoSQL records; guards in source order.

## 4. Semantics

### 4.1 Integration seam with branch 1

This branch reads only branch 1's locked symbols: `analysis.FilterScope`, `FilterRead` (with `RequestSelected` and
`CallerFixedKeys`), `FilterKey`, `FilterMerge`, `FilterObservation`, `LineRange`; the origin values and observation
kinds of branch 1 sections 4.3 and 4.5; and `moduleSet.readFilters` with `filterContext`. It copies `FilterScope` from
the NoSQL use and does not change `document_filter_scope.go`. A change to the seam is a branch-1 change, rebased
upward.

### 4.2 Which operations are recorded

**Source records.** At producer time, each use in the list that is a `nosql_query_candidate` with contract
`mongodb-document-query-v1`, a `filter_scope`, and an entry of kind `http` whose framework is `express`, `nextjs` or
`nextjs-pages`. The implementer confirms that server-action entries are kind `http`; if not, they are excluded and the
guide lists the limit.

**Deduplication.** One candidate per (entry, invocation context, call span). A call span that already has an
`authorization_candidate` in the use list at producer time (the existing producer's native `update`/`remove` records)
gets none.

| Method group | `operation` | Recorded when |
| --- | --- | --- |
| `deleteOne`, `deleteMany`, `findOneAndDelete`, `findOneAndRemove`, `remove` | `delete` | the **write rule** |
| `updateOne`, `updateMany`, `update`, `replaceOne`, `findOneAndUpdate`, `findOneAndReplace`, `findAndModify` | `update` | the write rule |
| `bulkWrite` | `delete` if any member deletes, else `update` | the write rule over its members |
| `find`, `findOne`, `countDocuments`, `count`, `distinct`, `aggregate` | `read` | the **read rule** |

**Write rule.** Any filter has request selection (branch 1 4.4.3: a `request` key, a `request` merge or
`request_whole`); or every filter is `not_determined`; or no filter has a caller-fixed key and a dependency of the
NoSQL record lies inside the argument node that `filterArgs` returns (not a saved span, which can be narrowed).

**Read rule.** A filter is `determined`, has request selection, and has one of `request_whole`, `merge_after` (with a
request or unknown merge), `fixed_in_request_choice` or `fixed_conditional`. Branch 3 adds reads recorded on peers.

**Why this bound.** PHP bounds reads by census fields and Sequelize or Mongoose reads by an owned model; both say the
data is meant to be restricted. A schema-less collection has no such declaration, so the bound is evidence in the code
that a restriction was intended and can be defeated. A request-selected read with no such signal stays visible as a
NoSQL record with the branch-1 scope action. Writes and deletes are not bounded beyond request selection; recall comes
first.

A filter selected only by caller-fixed or constant keys is not recorded, as PHP does not record a row selected only by
a session value.

### 4.3 Facts of a record

| Fact | Value |
| --- | --- |
| `facets` | `object_level` for delete and update; `object_level`, `data_exposure` for read |
| `subject_class` | `mongodb-collection:NAME` when the receiver path (`sink_binding` of the NoSQL record) passes a `collection(...)` call whose first argument is a string literal; otherwise `mongodb-collection:unresolved`. The prefix differs from the existing producer's `collection:<variable>` on purpose: the two name different things and must not share a storage key |
| `subject_provenance` | `request_selected` |
| `operation` | as in 4.2; `storage_key` `js-` plus the subject class; span of the call |
| `security_fields` | empty: a native collection has no census |
| `method_safe` | `yes` for `GET`, `HEAD`, `OPTIONS`; `no` otherwise, including a Pages API entry with method `ALL` |
| `guards` | 4.4 |
| `written_values` | for an update, the existing `writtenValues` over the update document (argument 1) |

**Use fields.** `entry_id`, `invocation_context_id`, `Context` and `Dependencies` are copied from the NoSQL record, so
the handler and helper source reach the request and the existing linked-claim rule links the two. `filter_scope` is
copied. `ControlEdges` is empty, as on the existing producer's records. `sink` is the call with kind
`authorization_candidate`.

### 4.4 Guards

1. **Filter guard.** For each key whose effective origin (branch 1 4.4.3) is caller-fixed, whose last write is
   unconditional, that is not the key of a `merge_after` or `fixed_in_request_choice` observation, and whose value
   normalizes (branch 1 4.2) to the session or server-assigned value itself: `ownership_check`, form `query_scope`, evidence the key's value. A value under an
   operator object is never a guard (branch 1 makes it `unknown`).
2. **Result comparison guard.** An `if` statement in the handler, before the call or enclosing it, whose condition is an equality or inequality between a member of the result of a native MongoDB read in
   the same handler and a `session` value (branch 1 origins); the condition is an inequality (`!==`, `!=`, or a negated
   equality) and the consequence always returns or throws, or it is an equality whose consequence contains the
   operation; and the read's filter and the operation's filter select by the same normalized request value. Recorded
   with the existing `result_comparison` form (`resultComparisons` in `authorization_reads.go`, whose own operator
   check is not relied on): `ownership_check`, form `result_comparison`, evidence the condition. Any other comparison
   of a read result with a session value is rule 3.
3. **Other dominating early exit.** An `if` statement in the handler before the call, whose consequence always returns
   or throws, and whose condition reads a `session` value or a member of the result of a native MongoDB read in the same
   handler, and that is not rule 2: `guard_unclassified`, evidence the condition, and the gap `guard_unclassified` in
   `Completeness.Blockers`. A condition that reads only request values and constants is input validation and is not a
   guard. A condition that only tests that the session or one of its members exists (a negation, truthiness or null
   comparison whose single operand is the session value or any member chain under it, or `R.auth`, `R.user`, `R.oidc`
   or any member chain under them, combined only with `||` or `&&` of such tests) is an authentication check and makes
   no guard. `if (!session?.user?.id) return` is such a test.
4. **Unclassified filter key.** When no rule 1 or rule 2 guard exists: each key with effective origin `unknown`
   (including a `logical` key of effective origin `unknown`, such as `$or: [{ owner: uid }, { members: uid }]`), and
   each `conditional` key with a caller-fixed effective origin, gives `guard_unclassified`, form `query_scope`, and the
   blocking gap. With a rule 1 or rule 2 guard present they give no guard, so an unrelated
   unknown key (`createdAt: { $lt: new Date() }`) does not block a record that has a sound guard.
5. A `constant` key is not a guard: it scopes the operation but not to the caller. The model sees it in
   `filter_scope`.

**Decided default** (2026-12-14, the lead's decision under the owner's recall-first direction; the owner may revisit):
an unknown-origin key gives `guard_unclassified` only when no `session` or `server_assigned` guard exists (rule 4).

### 4.5 Entry access

- **Express:** the existing `expressEntryAccess` record, its sources and its gaps.
- **Next.js:** no access model exists. The request's `access` is `{authentication: "unresolved", sources: []}`; this is
  built in `wireAuthorization` only and is not saved (`EntryFacts.Access` stays nil). The entry location is the
  `entry_access` evidence, and the non-blocking coverage gap `entry_access_unmodeled` is recorded.

### 4.6 Required evidence and gaps

`completeness.evidence`: the family's `subject_selection` (the first request-derived key value, else the request merge,
else the whole-filter argument), `protected_operation` (the call), `entry_access`, `control_flow` (the call and each
guard), plus `filter_argument` (branch 1's argument evidence) and `sink_binding` (copied from the NoSQL record's
receiver path; `selectUse` requires it for the family). Required roles: the family's four and `filter_argument`.

Blocking: the family's existing list, which already includes `guard_unclassified`. A write recorded with every filter
`not_determined` gets the blocking gap `guard_unclassified`, detail "the scanner did not read the filter's keys".
Non-blocking coverage: `entry_access_unmodeled`, and `filter_scope_not_determined` with branch 1's reason.

Unmodeled and stated in the guide, never inferred: authorization in middleware other than the listed Express contracts;
checks in data-access layers more than one call from the handler; session libraries other than branch 1's forms; role
checks are seen only as rule-3 guards.

### 4.7 Contract, protocol and model request

- **Contract** `mongodb-document-authorization-v1` (new), semantics: "An authorization candidate is one MongoDB driver
  operation that deletes, updates or reads documents matching a filter that request data selects. The scanner records
  the filter's keys and where each value comes from as far as it read them, the entry's access, and two kinds of
  guard: a filter key set from the session that the request cannot replace, and an early exit in the handler that
  compares a stored value with the session or reads the session or a stored record. A test that the session exists is
  not recorded as a guard. Other conditions are in the source and are not classified. The scanner does not decide that a guard or an access record is enough."
- **Protocol** `authorization-document-v1` (new), selected in `protocolVersion` by this contract before the generic
  authorization version. Questions and choices are `AuthorizationQuestions` and `AuthorizationChoices` unchanged.
- **Family instruction.** The existing authorization instruction, plus for this contract only: "authorization.filter_scope
  lists each top-level key of the operation's filter and each merged object, with the origin of its value as the
  scanner read it (server_assigned, session, request, constant, unknown) and observations that cite their lines. A
  public operation may legitimately select any record."
- **Wire.** `wireAuthorization` adds `filter_scope` (from the use) for this contract, and the Next.js access of 4.5.
  Size: at most 8 filters of 16 keys, 16 merges and 8 observations, under about 4 KB; family facts are never shed
  (request-size principle 3).
- **Why a new protocol, not a bump.** Records of this contract are new, so no saved answer exists for them, and
  selecting by contract keeps every existing request byte-identical. Selection uses the family protocol for component
  digests, so existing digests do not move. This follows the response-disclosure and participation protocols.

### 4.8 Policy

`applyAuthorizationPolicy` accepts the new contract beside the two existing ones and runs unchanged, with one rule for
this contract only: **`access_adequacy` `adequate` without a recorded access whose authentication is `required` is
`answers_inconsistent`, whatever `guard_adequacy` is.** Both saved checks (`savedAuthorizationControls` and the agent's
`authorizationProof`) already reject a Protected record with `access_adequacy` `adequate` and no recorded access; the
rule makes the policy agree, so a Next.js record never produces a status its own reader rejects.

Shared participation is not computed for these records. An update that only records the caller's own participation can
reach Confirmed; AC-11 counts these.

### 4.9 Two findings on one operation

- **Link.** Same call span, same invocation context, different family: `linked_use_ids` links them both ways under the
  existing rule, in both the scanner and the agent reader. No fold.
- **Presentation.** JSON, HTML and SARIF show both with their own status, using the existing authorization finding type.
- **Recommendation.** The branch-1 scope action is not appended to the authorization finding (`appendFilterScope`
  acts only on NoSQL uses); the authorization finding has its own text. `guidance.go` gets an authorization branch for
  this contract: "Limit the filter at FILE:LINE to
  records the caller may act on: set the owner or scope key from the authenticated session or a constant, after every
  request-derived part of the filter, or state in the change why this operation is public." The linked-repair action
  ("The same call has a NoSQL injection record; repair both in one change: rebuild the filter from typed scalar values
  and keep the scope key last.") is appended in `explainOutcomes` after `linkIndependentClaims`, to a finding of this
  contract whose `linked_use_ids` names a `nosql_query_candidate`, because links do not exist when `describe` runs.
- **Remediation hand-off.** A Confirmed record enters the repair list; a Review record enters investigation.
  **Decided default** (2026-12-14, the lead's decision under the owner's recall-first direction; the owner may
  revisit): authorization items stay out of agent triage in this stack. **Consequence:** after an operator-only repair
  the NoSQL item turns Protected and leaves triage, and the authorization Review item stays open but untriaged; only a
  Confirmed authorization item reaches repair. **Follow-up, dated 2026-12-14:** after the first measurement (AC-11), add
  kind `authorization_candidate` with `api_model_id` `mongodb-document-authorization-v1` to the triage operation list in
  the source handoff. The contract ID makes that a one-line entry. This branch changes no agent file.

## 5. Scope and review shape

**Allowed directories:** `scan/internal/analysis/`, `scan/internal/analysispacks/`, `scan/internal/judge/`,
`scan/internal/langjs/`, `scan/internal/report/`, `agent/internal/codescan/` (tests only), `docs/scan/`. One draft PR
to `stage`, the middle branch of the `gh-stack` lane.

| File | New or modified | Reason |
| --- | --- | --- |
| `scan/internal/analysispacks/authorization.go` | modified | Contract, protocol constants and semantics |
| `scan/internal/analysispacks/` catalog tests that enumerate contracts or components | modified | New contract row |
| `scan/internal/langjs/document_authorization.go` | new | Producer: eligibility, dedupe, facts, guards, access, evidence |
| `scan/internal/langjs/analysis.go` | modified | Run the producer after check assembly and before `assembleNodeInputs` |
| `scan/internal/judge/validation.go` | modified | Select `authorization-document-v1` by contract |
| `scan/internal/judge/authorization.go` | modified | Accept the contract; the rule of 4.8; wire additions |
| `scan/internal/judge/client.go` | modified | The contract's instruction paragraph |
| `scan/internal/report/guidance.go` | modified | Recommendation for this contract |
| `scan/internal/report/p5_explain.go` | modified | Linked-repair action after linking |
| `scan/internal/langjs/document_authorization_test.go` | new | Fixtures |
| `scan/internal/judge/document_authorization_test.go` | new | Request shape, digests of existing requests, stub-judge policy |
| `scan/internal/judge/testdata/authorization_request_digests.json` | new | Digests recorded on the branch-1 commit |
| `scan/internal/report/document_authorization_guidance_test.go` | new | Recommendation and link rows |
| `scan/internal/analysis/saved_references_test.go` | modified | Saved compatibility rows |
| `agent/internal/codescan/document_authorization_intake_test.go` | new | AC-10 |
| `docs/scan/analysis/authorization.md`, `docs/scan/findings-schema.md` | modified | Native MongoDB section; field notes |

### Non-goals and follow-ups

Not in this branch: filter peers (branch 3); Fastify, Hapi, GraphQL, gRPC and browser entries; Mongoose and MarsDB;
a Next.js access model; participation evidence for native updates; any agent asset or triage change; inserts
(detection-generalization 06). **Stated limit:** native `update` and `remove` calls in an Express handler stay with
the existing producer, which counts any non-request selector value as an `ownership_check`; this branch does not change
those records ([OQ-1](#12-open-questions)). Post-1.0.0 follow-ups, tracked in
[GitHub issue 207](https://github.com/zazzcode/zazzles/issues/207) and out of scope:

- (a) ranking unscoped writes and deletes above unscoped reads in presentation;
- (b) detecting request-controlled comparison oracles against secret or census fields (prefix or equality probes that
  return a boolean or a count);
- (c) other stores and ORMs and other languages;
- (d) middleware and data-access-layer authorization modeling, including session libraries and Next.js access.

## 6. Decisions

**D-1. Records come from NoSQL records, after check assembly.**
**Why.** They carry the package-origin binding, contract, `Context` and the branch-1 observation; the existing
producer runs earlier and sees none of them. Running after assembly also keeps the records in checks mode.

**D-2. Reads bounded by a structural scope signal** ([4.2](#42-which-operations-are-recorded)).
**Why.** One record per query would bury the signal, and a schema-less collection has nothing else to narrow it.

**D-3. Early exits on the session or a stored record are guards; input validation is not** ([4.4](#44-guards)).
**Why.** The common safe pattern (load, compare owner with the session, exit) must not be Confirmed as unguarded, and
an unclassified exit on those values keeps the record in Review. Counting every early exit would park nearly every
route in Review, since most handlers validate input first. This narrows the reviewer's "any other dominating early
exit" to exits that read the session or a stored record.

**D-4. An unknown-origin key blocks only without a sound guard.**
**Why.** Recall first, without letting an unrelated key hide a record that has a sound guard.

**D-5. One narrowing policy rule for this contract** ([4.8](#48-policy)).
**Why.** The policy must not produce a status the saved readers reject.

**D-6. A contract-selected protocol** ([4.7](#47-contract-protocol-and-model-request)).
**Why.** It keeps existing requests byte-identical and follows the family's precedent.

**D-7. A separate subject prefix.**
**Why.** The existing producer names a collection by its variable; this one by its literal name. Sharing the prefix
would give one collection two storage keys under the same namespace.

## 7. Agent implementation rules

As [branch 1, section 7](document-scope-1-filter-facts.md#7-agent-implementation-rules), with these differences: run
log section "Branch 2"; scope check against this section 5; the producer, guards and policy need `[opus]`; a
`[sonnet]` implementer may take the documents and guidance. After any branch-1 commit, rebase this branch with the
stack. The paid measurement AC-11 is the owner's standing live check, run once by the lead when the owner asks; the
lead states the added request count in the run log first.

Additional halt conditions: any existing request digest changes (invariant 1); a fixture needs a sample name to pass;
a policy change beyond 4.8 seems needed.

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | Writes: a delete by request `_id` alone gives a record with no guard; with a session key written last, one `ownership_check`/`query_scope` guard; with the session key before a request spread, the guard; after it, no guard and `merge_after` in `filter_scope`; `deleteMany({ ...req.body, archived: false })` is recorded; App Router `const { id } = await request.json(); deleteOne({ _id: new ObjectId(id) })` is recorded | `TestDocumentAuthorizationWrites` |
| AC-2 | Guards: `findOne({_id})`, then `if (String(d.owner) !== session.user.id) return …`, then `deleteOne({_id})` gives a `result_comparison` guard; its twins `if (String(d.owner) === session.user.id) return …` and a read by `req.body.other` before a delete by `req.body.id` give `guard_unclassified`; `if (!session) return 401` and `if (!req.auth) return …` give no guard; an exit on `session.user.role !== 'admin'` gives `guard_unclassified` and a blocker; an exit on `!req.body.id` gives no guard; an unknown key with a session guard present gives no extra guard; an unknown key alone gives `guard_unclassified` and a blocker; a conditional session key gives `guard_unclassified`; a top-level `$or` of session keys gives `guard_unclassified`; a try-wrapped handler with `owner: uid` gives the filter guard; `if (a) f.owner = req.query.o; else f.owner = uid` gives no guard | `TestDocumentAuthorizationGuards` |
| AC-3 | Reads: a request-selected read with a constant visibility key and no override is not recorded; with a request object spread after the key it is; a read whose fixed key sits in a request `$or` element is; `find(req.body)` is | `TestDocumentAuthorizationReads` |
| AC-4 | Use shape: the record has `sink_binding`, `filter_argument` and the four family roles, the NoSQL record's `Context` and `Dependencies`, and passes `selectUse`; a native `update` already recorded by the existing producer gives no second record; in checks mode two NoSQL uses on one call give one record | `TestDocumentAuthorizationUse` |
| AC-5 | Policy, stub judge: write with `request_selected`, `none`, `inadequate` is Confirmed, including a delete by request `_id` behind `if (!session) return 401`; with a recorded guard and `adequate`, `inadequate` is Protected and passes `savedAuthorizationControls`; read with `merge_after` and the confirming answers is Confirmed | `TestDocumentAuthorizationPolicy` |
| AC-6 | Admin-only and Next.js access: an Express route behind a local middleware that ends the response on one branch stays `needs_evidence`; a Next.js record with `access_adequacy` `adequate` is `needs_evidence` for each `guard_adequacy` answer | `TestDocumentAuthorizationPolicy` |
| AC-7 | Existing records: request digests of every existing authorization fixture (JavaScript and PHP) and every NoSQL fixture equal those pinned from the branch-1 commit | `TestDocumentAuthorizationLeavesExistingRequests` |
| AC-8 | Link and presentation: the two findings list each other in `linked_use_ids`; the saved report validates; HTML and SARIF list both under the existing authorization type; the linked-repair action appears only with a linked NoSQL record | `TestDocumentAuthorizationReport` |
| AC-9 | Saved compatibility: a report saved before this branch reads and renders unchanged; a report with the new contract round-trips; the synthesized Next.js access is absent from the saved use | `TestSavedDocumentAuthorization` |
| AC-10 | Agent reader: the intake accepts a pair with the new contract, protocol, `filter_argument` role and new coverage gaps; a linked NoSQL and authorization pair; and one guard-Protected record. The NoSQL item's Finding and Use IDs equal those in the same pair without the authorization use | `TestIntakeAcceptsDocumentAuthorization` |
| AC-11 | Paid measurement (lead, the owner's standing live check on a JS/TS sample with native MongoDB records): the run log records new records by operation and status; a hand classification of every Confirmed and Protected new record as true or false, with the reason; the load-compare-exit pattern counted by status; participation-style false positives; Confirmed records behind a permission helper the scanner does not see (`if (!(await can(user, id))) return`); the added request count; the scan-time change. No threshold is set from one sample | Run log, "Branch 2 measurement" |
| AC-12 | `go build ./...`, `go vet ./...`, `go test -race ./scan/... ./agent/...`, gofmt on changed Go files, and `go run ./tools/mdlint -all` on each directory with a changed document pass | Run log |

## 9. Test strategy

Reference data is created: synthetic Express and Next.js fixtures inline, with arbitrary key and collection names,
including one fixture whose owner key has a meaningless name, so no test passes on a name. Judge, report, analysis and
agent tests build uses and saved pairs by hand.

- `TestDocumentAuthorizationWrites`, `TestDocumentAuthorizationGuards`, `TestDocumentAuthorizationReads`,
  `TestDocumentAuthorizationUse` — one table each (AC-1 to AC-4).
- `TestDocumentAuthorizationPolicy` — stub-judge table (AC-5, AC-6).
- `TestDocumentAuthorizationLeavesExistingRequests` — compares digests with the pinned file (AC-7). The file is written
  once on the branch-1 commit by a test flag and committed.
- `TestDocumentAuthorizationReport` — one integrated fixture through `report.Enrich`, saved validation, HTML and SARIF
  (AC-8).
- `TestSavedDocumentAuthorization` and `TestIntakeAcceptsDocumentAuthorization` (AC-9, AC-10).

Not added: per-method duplicates of the write rows (one row per group), and tests of private helpers.

## 10. TDD entry point and execution sequence

**First failing test:** the request-only delete row of `TestDocumentAuthorizationWrites`.

1. **Phase 0.** On the branch-1 commit, write the digest file of AC-7.
2. **Phase 1 — producer.** `document_authorization.go`, the call in `analysis.go`, facts, guards, evidence; AC-1 to
   AC-4.
3. **Phase 2 — judge.** Contract, protocol, wire, instruction, policy rule; AC-5 to AC-7.
4. **Phase 3 — report and readers.** Recommendation, linked action, saved and agent tests; AC-8 to AC-10.
5. **Phase 4 — documents**, then AC-11 when the owner asks for the live check.

Skeleton (shape binding, bodies adaptive):

```go
// scan/internal/analysispacks/authorization.go (additions)
const DocumentAuthorizationOperation = "mongodb-document-authorization-v1"
const DocumentAuthorizationProtocol = "authorization-document-v1"

// scan/internal/langjs/document_authorization.go
func (s *moduleSet) documentAuthorizationCandidates(out *analysis.AnalysisReport)
func (s *moduleSet) documentGuards(m *sourceModule, handler, call *sitter.Node, scope analysis.FilterScope, ctx filterContext) ([]analysis.AuthorizationGuard, []analysis.Gap)

// scan/internal/report/p5_explain.go (addition, after linkIndependentClaims)
func appendLinkedRepair(r *analysis.AnalysisReport)
```

## 11. Definition of done

- [ ] Section 2 read; standards index checked against the file list; result in the run log.
- [ ] Entry condition met: branch 1 below this branch, its AC-2 and AC-3 green.
- [ ] AC-1 to AC-10 and AC-12 green; AC-11 recorded when run.
- [ ] `git diff` of this branch against branch 1 matches section 5.
- [ ] An independent `[opus]` reviewer, started fresh with this specification and the diff, reports no open item.
- [ ] Draft PR to `stage`, stacked on branch 1, links this specification and lists each AC with its evidence.

## 12. Open questions

- **OQ-1.** Native `update` and `remove` calls in Express handlers are recorded by the existing producer, whose rule
  counts any non-request selector value as an `ownership_check`, which D-4 of this branch does not do. Should those
  native calls move to this producer (their records and IDs change), or stay as a stated limit? Recommended: stay for
  this lane, and decide with the first measurement, because moving them changes existing records and saved
  comparisons.

Decided defaults, 2026-12-14, the lead's decisions under the owner's recall-first direction, which the owner may
revisit: an unknown-origin key gives `guard_unclassified` only without a session or server-assigned guard (4.4);
authorization items stay out of agent triage in this stack, with the consequence and dated follow-up of 4.9.

## 13. Run log protocol

As [branch 1, section 13](document-scope-1-filter-facts.md#13-run-log-protocol), section "Branch 2".

## 14. Agent implementation prompt

```text
You are the [opus] lead for "Document scope 2 — authorization candidates" in the zazzles repository.
Worktree: the one the owner assigned; verify it per AGENTS.md before editing. This branch is the
middle branch of a gh-stack lane on branch 1 (.zazz/specifications/scan/document-scope-1-filter-facts.md).
Specification: .zazz/specifications/scan/document-scope-2-authorization.md. Run log:
.zazz/ephemeral/document-scope-run-log.md, section "Branch 2". No tracker is used.
Read AGENTS.md, branch 1's specification, then section 2 of this one. Check the entry condition.
Follow section 7 for commits, agents, scope and halt conditions. Work test-first from section 10.
Phases 1 and 2 need [opus] implementers; phases 3 and 4 may use [sonnet]. Start every agent with an
explicit model and a description that begins with it, give each disjoint files, and run work on a
shared file one agent at a time. Show an agent, role and model table when you start agents and in
every report; any agent you start that can start agents must do the same and report the models it
used. Review every diff and run the gates yourself. Run the paid check only when the owner asks.
When green, start a fresh [opus] verifier with this prompt:
  "Verify branch 2 of the document-scope lane against
   .zazz/specifications/scan/document-scope-2-authorization.md. Check each invariant and AC against the
   diff and the tests, run the AC-12 commands, confirm that no pinned request digest changed, and check
   the contract text and every model-facing sentence for literal truth. Report PASS or FAIL per item,
   with file and line for each failure. Do not edit files."
Deliver: the branch pushed, the draft PR to stage stacked on branch 1, the run log updated, and the
verifier report.
```

## 15. Implementation and review change log

### 2026-12-14 — Review r1 applied before implementation

An independent review (`[fable]`, review r1) found the draft not ready. Changes: `sink_binding`, `Context`,
`Dependencies` and producer placement specified (4.3, 4.6; S2-M1); the write rule covers request merges and every
request shape of branch 1 (4.2; S2-M2); load-compare-exit recorded as `result_comparison`, other exits on the session
or a stored record as `guard_unclassified`, the contract text says which conditions are classified (4.4, 4.7, AC-2;
S2-M3); the peer fact and its wording moved to branch 3 (S2-M4); the linked-repair action moved after linking (4.9;
S2-M5); the seam matches branch 1's locked reader (4.1; S2-M6); guards only for the session value itself, an entry
condition on branch 1's disqualifier tests, and the legacy-method rule recorded as a limit and an owner question (4.4,
non-goals, OQ-1; S2-M7); the policy rule restated on recorded access with an agent-reader AC (4.8, AC-10; S2-M8).
Should-fix: unknown keys block only without a sound guard; dedupe by entry, context and span; digests pinned for
AC-7; distinct subject prefix; file table completed; follow-ups tied to issue 207. Decided defaults recorded. D-3 narrows
the reviewer's "any other dominating early exit" to exits that read the session or a stored record, with the reason.

### 2026-12-14 — Review r2 applied before implementation

The confirmation review (`[fable]`, review r2) listed three remaining items, applied with its wording: a test that the
session exists makes no guard, with a policy row showing such a delete Confirmed (4.4 rule 3, 4.7, AC-2, AC-5; S2-R1);
the result-comparison guard needs an inequality that exits or an equality that contains the operation, and the same
selecting request value, else rule 3 (4.4 rule 2, AC-2; S2-R2); guards use branch 1's effective origin and
unconditional last write, a `logical` key of unknown origin gives `guard_unclassified`, the write rule uses the
`filterArgs` node, and the entry condition names branch 1's conditional and write-form rules (4.2, 4.4, entry
condition; S2-R3). Should-fix: AC-11 counts Confirmed records behind a permission helper; the branch-1 scope action is
not appended to the authorization finding.
