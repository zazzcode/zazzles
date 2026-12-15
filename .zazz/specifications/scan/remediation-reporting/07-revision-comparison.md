# 07 — Reconcile original claims across revisions

## Capability and required reading

Compare two independently pinned captures without losing original work IDs.
Read [06](06-agent-intake.md#intake-contract), [claim identity](04-coverage-and-claims.md#identity-rules),
[Audit comparison evidence](../../../../docs/audit/findings-schema.md#comparison-evidence)
and [the existing review boundary](../../agent/framework-rebuild/05-refactor-and-behavior.md#implementation-contract).

## Scope and review shape

One Agent comparison PR. In `agent/internal/codescan/`, keep the bound
capture comparison in `compare.go`, exact request checks in
`compare_request.go`, receipt encoding and inventory in `compare_result.go`,
and claim outcomes in `comparison_outcome.go`. Keep typed matching in
`match.go`, caller and invocation identity in `comparison_identity.go`,
reciprocal edges in `comparison_graph.go`, and independent review in
`relationships.go`. Keep bounded partial-ingress lookup and caller evidence
compatibility in `comparison_weak.go` so the lookup can be reviewed
separately from edge selection. Keep the cited-source inventory behind an
unchanged identity in `comparison_citations.go`. Keep bounded proof-group compatibility in
`comparison_proofs.go` so group matching can be reviewed independently.
Separate scope reconciliation, policy and
claim-local coverage into `coverage.go`, `coverage_policy.go` and
`coverage_delta.go`. These package-local splits keep bounded input and
graph checks, evidence policy and result encoding independently reviewable.

Add `match_test.go`, `comparison_coverage_test.go`,
`comparison_inventory_test.go`, `comparison_limits_test.go`,
`comparison_weak_test.go`, `comparison_proofs_test.go` and
`comparison_unchanged_test.go` in that package.
Check partial relationships against an all-pairs reference, and test
proof-group matching, contradictory members and expansion limits.
Use `agent/cli/scan_compare_test.go`
for the command acceptance tests and `agent/cli/scan_compare_request_test.go`
for strict requests, carry and reversed Git history. Add the
[comparison schema](../../../../docs/agent/schema/zazzles.agent.scan-comparison.v1.schema.json)
and extend `agent/cli/cli.go` and `docs/agent/code-scan-evidence.md`.
Exclude automatic patching, matching by model, signed verification, approval and
dependency clearance. Do not change the baseline reader.

## Comparison contract

`remediate scan-compare REQUEST.json` uses the [comparison schema](../../../../docs/agent/schema/zazzles.agent.scan-comparison.v1.schema.json).
Supply `before` and `after` as complete 06 binding requests. Both sides must bind
independently. Verify that the candidate is the same revision or that its
local Git history contains the original revision. Unverifiable lineage
returns a diagnostic hold. Retain independently pinned `carry_forward` from either binding
with its own origin namespace. Omit `work_ids` to select all originals or supply
a nonempty, bytewise sorted set of original work IDs. Compute the whole
inventory and regressions even when the request selects a subset. With an
explicit selection, count linked candidates and keep additions in the whole
totals. The default selection uses the whole counts.

Optional `relationships` propose `moved`, `split` or `merged` edges using work ID,
candidate Finding ID and a review reference. Accept reviewed edges only under a
separately retained `relationship_review` with an approved decision, reviewer,
review reference and complete ordered before and after pins, including run IDs.
The review covers the exact set of proposed edges. Each edge supplies typed
caller, claim, operation and operand evidence for both endpoints. Check it
against both bound reports. Preserve each dependency index and its roles at
both endpoints. A reviewed move can account for a helper edit that changes
`sql_text` to `sql_parameters`. The recorded roles must agree with their
respective reports even when the role change runs in the opposite direction.
A proposal without independent review remains uncertain even when it overlaps
an automatically compatible edge. Keep the overlap as a possible link until
review resolves it. Validate review groups in canonical edge order. Reject
duplicate, foreign, stale, or incompatible mappings and inconsistent review evidence.

Compute `edge_set_sha256` by length-framing `scan-relationship-edges/v1`, the
canonical before pins, the canonical after pins, and the canonical reviewed
edges ordered by work ID then Finding ID. Canonical JSON uses compact UTF-8,
recursively bytewise sorted keys and literal HTML characters. JSON values
framed as individual hash inputs omit the trailing LF. Frame each field
with its unsigned 64-bit big-endian byte length.

Return schema, `kind: comparison`, `algorithm: claim/v1`, and the ordered
`before` and `after` pins, including both objective digests. Return `rows`,
`candidates`, `new`, `regressions`, `investigations`, `holds`, `coverage_changes`,
`whole_counts`, `selected_counts`, `before_carry_forward` and
`after_carry_forward`. Include the baseline state and whether the comparison
has measured coverage or isolates evaluator drift on one tree. Stream computed
and diagnostic receipts with canonical JSON field order and one trailing LF.
Apply the response byte limit to the full receipt, including that LF, before
publishing it.

Form `comparison_id` as `scmp-` plus the SHA-256 of nine length-framed
fields in order. Use schema, algorithm, canonical before pins, canonical
after pins, canonical selection, canonical proposals, canonical review,
before carry digest, and after carry digest. Sort proposals and reviewed
edges by work ID then Finding ID. Use an empty selection array by default
and JSON null for an omitted review. This binds the receipt to the ordered
executions even when they produce identical report bytes.

For each carried origin hash the single length-framed canonical object
with `origin`, `work_id`, `finding_id`, `ticket_ref` and `state`. Hash the
length-framed text `scan-comparison-carry/v1` followed by these row digests
in 06 carry order to derive each side's carry digest. Encode each digest
as lowercase hexadecimal text. The retained item is recoverable by its
origin and work ID. This allows the comparison to bind carry receipts
without constructing another in-memory copy of the projected items.

Use [06 bounds and ordering](06-agent-intake.md#shared-agent-limits-and-results).
Count each bound side and each distinct explicit carry location per binding.
An origin read under a separate binding consumes another slot in the same
invocation budget. Account for shared invocation evidence before building
matching identities. Reuse those facts across its claims while preserving
each claim's own receiver and operation evidence. Order rows by original
work ID, candidates by Finding ID, edges by both IDs, and holds by subject
then reason, including when both bindings are held.
Each original has exactly one row with its work ID, selected flag, relation,
candidate IDs, original evidence, coverage changes, outcome, reasons, next
action and successors. Keep the corresponding evidence and reverse links
on each candidate. List each candidate once, including ambiguous candidates
and merges. A carried origin can remain pending while the primary pair
yields a computed comparison with its hold.

### Matching and outcome rules

Derive an in-memory candidate index in the reader within verified repository
lineage. Hash the 03 length-framed fields `claim/v1`, language, entry kind,
logical entry digest, caller context digest, claim kind, check, component,
canonical operation JSON and canonical operand JSON. Use the digest of an
ingress node containing the canonical JSON of the typed logical entry.
Represent caller context with the digest of its interned structured facts.
Hash each node by length-framing its kind, scalar count as decimal text,
scalar values and ordered child digests. Reuse shared nodes to avoid
serializing wide dispatch and invocation facts per finding. Retain the exact
typed values and child structure, including receiver evidence, for equality
checks after bucketing. Use typed language-specific qualified symbols and exact
case. For HTTP use uppercase
method and exact route pattern, browser event and target, GraphQL operation
and qualified field, or gRPC service and method. Preserve opaque instance IDs,
recorded receiver and closure origins, and any per-use receiver bindings.
Use nonblank source-backed text for registration, callable definition,
dispatch conditions, and origin and receiver proofs. Retain each known
typed ingress, instance and source anchor of a related entry. These facts
can rule out a link independently. Complete related entry evidence requires
all three. Unknown origins and missing or unbacked evidence keep the
relationship uncertain. Recognize a source-derived
instance only when its encoded path and file digest agree with the entry's
bound source location. Keep opaque IDs verbatim in a distinct namespace,
including when an ID resembles the source format. Verified receiver evidence
can preserve a witnessed source-derived instance when the file digest changes.
Keep the same namespaces in coverage, including contexts with zero uses.
Account for the invocation's origin references before constructing its
shared facts.
Exclude line positions, messages, severity, status and presentation groups.
Keep component versions and evaluator policy as separate compatibility gates.
[Snapshot IDs](../../../../scan/internal/analysis/entry_ids.go) include source
coordinates and [SARIF groups](../../../../scan/internal/report/sarif.go)
can collapse callers. Neither suffices for matching after movement.

Keep every hash bucket and compare structured facts. Build the complete
compatible graph before choosing edges. Prefer a compatible exact ID only
when independent typed evidence distinguishes that occurrence on both sides.
Otherwise require unique reciprocal equivalence. A duplicate same-operand
operation without a discriminator holds all competitors even if one ID survived.
Unchanged cited source under a unique surviving ID is such a discriminator.
Do not persist another ID. Reconcile the union of expected and observed
contexts even when both inventories are empty. Report scope holds separately.

1. Check repository lineage and compare effective coverage for each original
   caller, check and claim. Compare policy inputs, build, enabled components,
   guidelines, model/questions, completeness, limits and actual judgment.
   A changed ID or input digest is expected after edits. A narrower scope, stale
   assessment or unknown coverage holds the affected row. A changed evaluator
   requires a fresh baseline on the original tree under the candidate policy.
   Keep the old evidence and reconcile the two baselines separately. A change
   in configured judgment caps or discovery policy holds matched claim
   comparisons even when both judgments completed. Keep actionable successors
   open and carry the policy hold on the row and successor. Require a comparable
   evaluator before crediting candidate resolution or recording a protection
   regression, whether the trees differ or agree. Record physical request and
   retry totals as observed workload. Full selection describes the requested breadth.
   Measured coverage also requires affirmative check completion on each
   side and reconciliation of the scope union. Retain an unmeasured
   discovery row as informational when completed declared checks cover the
   same context on both sides and their coverage remains comparable.
   Discovery without measured checks keeps the scope uncertain.
2. Match identical snapshot ID plus compatible claim and caller first. An
   unchanged identity needs the same Finding ID and Use ID, each unique on
   its side. It also needs equal entry, invocation and dispatch IDs and equal
   typed ingress, caller, operation and operand roles. The other recorded
   facts must be compatible. Every repository file cited by either side's
   finding, descriptor, use, grouped or linked use, entry, registration,
   dispatch, callable, invocation or related entry needs one read inventory
   digest. That digest must agree with each cited digest and be equal on
   both sides. The scanner's IDs bind the entry and callable file digests but
   only the sink's path and offset, so the inventory supplies the missing
   evidence. Such an edge is `matched` with basis `snapshot` even when claim
   evidence is incomplete. It removes every other automatic edge of both
   endpoints, including logical duplicates and possible links. Reviewed
   relationships are added afterwards. Its row keeps the coverage delta and
   successor outcome of any matched row. A `candidate_resolved` or
   `regressed` successor on such an edge also lists the informational reason
   `cited_source_unchanged`, which is neither a hold nor an outcome change.
   The walk cites evidence, spans, registration files and inventoried source
   paths in the decoded records, including check matches. It does not see
   scanner fields the reader does not decode, such as dependency transforms. For changed
   IDs use a unique, reciprocal logical match with typed entry, caller, check,
   operation and operand evidence. Label `matched` or `moved` and retain the basis.
   Tied or weak candidates without a known contradiction are `ambiguous`.
   Reject a weak link when observed ingress, caller or instance, component,
   operation or operand facts conflict. Keep compatible incomplete ingress
   in the possible graph even after its snapshot ID changes. Use known entry
   kinds and route, field, service or target anchors to limit candidate lookup.
   Include unknown anchors as possible partners, charge expansion before
   building edges, and check the known typed facts on every edge. Retain
   independently evidenced dispatch, input, closure and receiver facts when
   another caller fact is unknown. Preserve repeated input and closure proofs
   within each role and parameter. Compare known collections without using
   an unknown in another slot to cover a contradiction. Preserve known
   origin metadata, related entries and sources when some origin evidence
   is missing. An origin with none of these known facts leaves an unknown
   member in its slot. Each recorded blank member can account for one
   observed proof. A genuinely absent collection leaves its capacity unknown.
   Check partial proof assignments within the invocation budget. An exact snapshot ID cannot override
   conflicts. Retain unsupported successors in the candidate inventory
   and count unrelated actionable findings as additions. An unmatched baseline
   is `missing`.
   Do not choose by closest line, display text, category, first match or counts.
3. Require explicit reviewed edges for `split` and `merged` and for a `moved`
   relation that depends on a typed operand change. Retain every original
   through a merge and record partial success per successor. Retain unreviewed
   hints and unmatched competitors as uncertainty. All successors require
   evidence before an original can progress. Send an intentional removal to
   independent removal review.
4. Use the following outcomes. A single actionable successor keeps the original
   open even when others improve. Keep any holds alongside that result.

| Observation | Outcome and next step |
| --- | --- |
| Same actionable issue remains | `open`, repair and rescan |
| Same claim now supported as protected with comparable coverage | `candidate_resolved`, verify intended behavior and protection |
| Independent practice claim remains despite a protected security claim | `open` for that practice |
| Missing, newly inapplicable, ambiguous, weaker coverage or failed judgment | `held`, explain what evidence or new scan is needed |
| Previously protected claim loses protection under comparable coverage and evaluator policy | `regressed`, investigate and restore or explicitly review the change |
| Preserved protection or unchanged out-of-scope context | `unchanged`, retain control |
| No original relationship | Inventory as `new`, classify with 06 and flag new actionable findings |

Keep relation, outcome and holds separate. Report one outcome per successor.
For multiple successors retain every reason and summarize in descending
precedence `regressed`, `open`, `held`, `candidate_resolved`, `unchanged`.
Require positive protection for every repair successor before advancing.
A Review claim needs investigation until independently disposed. A newly
actionable previously inapplicable claim enters open work. Lost evidence
alone is a hold. An ambiguous candidate is inventoried once with possible
reverse links and is never simultaneously new. Report unresolved Review items separately.
Changed coverage or a changed tool can
make an issue newly observed. Label it `introduced` only with comparable prior
coverage and evidence linking it to the change. Preserve unclassified additions.
An empty baseline yields `no_baseline_findings`, never a repair count. Exit 0 for
a computed comparison, 2 with diagnostic JSON for binding or comparability holds,
1 with no partial output for invalid input.
On invalid binding return diagnostics only for that hold. For authentic
narrower captures return all rows with local holds and exit 2. A computed
comparison with open work but no comparison hold exits 0 and stays advisory.

## Acceptance criteria

1. **AC1** — `TestScanRelations` moves a helper, duplicates a similar operation,
   then splits and merges callers. Force a hash collision, identical typed
   operations and an exact-ID competitor. Reorder sets under fixed pins for
   byte stability. Regrouped report bytes require new pins with the same links.
   Ambiguity never resolves by ordering. Duplicate or foreign mappings fail.
   Exercise both directions of an independently reviewed operand-role change,
   a missing or stale ordered review and competitors outside the reviewed graph.
   `TestComparisonUnreviewedNaturalEdge` keeps an overlapping automatic link
   possible, and `TestComparisonInvalidReviewOrdering` checks stable diagnostics
   when multiple review groups fail.
2. **AC2** — `TestScanPartialRepair` uses the two-caller fixture. One protected
   caller advances, one excluded caller is held. A split with one open successor
   stays open. Removing one claim cannot close a linked practice.
3. **AC3** — `TestScanComparisonDrift` holds changed checks, tool, model, cap loss,
   missing path or stale pin. An unrelated resolved gap does not hold another row.
   A same-tree evaluator change is separated from source regressions.
   `TestComparisonEvaluatorPolicyGatesMatchedClaims` checks selected protection
   and an unselected loss of protection under changed caps and discovery policy on
   the same and different trees. Repeat both transitions under an unchanged
   policy with different request totals.
4. **AC4** — `TestScanWholeRegression` reports a new finding and lost protection
   outside the requested subset even when total counts fall. Include zero-to-zero,
   zero-to-new and equal-count replacement cases. No result is a signed clearance.
5. **AC5 — Unchanged identity.** `comparison_unchanged_test.go` relates
   claims with unrecorded operands across two captures of the same source as
   `matched` with basis `snapshot` and no `relationship_ambiguous`. The rows
   keep `unchanged`, `open` or `held` for preserve, repair and investigate
   items, with no addition or resolution. A weak-compatible decoy original or
   candidate neither steals the link nor makes it ambiguous. A changed,
   unread, unstable or disagreeing cited file digest leaves the link to the
   typed and weak rules, as do duplicate Finding or Use IDs. An operation
   whose IDs and text change stays `missing` and its successor stays `new`.
   Two identical complete operations in unchanged source each match their
   own ID. A file cited only through a related entry or a grouped or linked
   use, a change on either side, and empty IDs also block the link. A
   repair-to-preserve or preserve-to-repair flip over unchanged cited source
   yields `candidate_resolved` or `regressed` with `cited_source_unchanged`.
6. **AC6 — Parent diff.** Only the scope above may change. Run
   `git diff --exit-code agent-scan-intake...HEAD -- scan audit agent/internal/codescan/intake.go agent/internal/control` and inspect
   `git diff --name-status agent-scan-intake...HEAD` against the allowlist.
   Use the [post-merge rule](README.md#cross-branch-acceptance) after the parent lands.

## Test strategy and execution sequence

1. Start `TestScanPartialRepair` red on the omitted second caller. Extend the 05 fixture in temporary
   history with moved, split, merged and deliberately removed operations. Hand-label
   the relationship graph and compare sets in both directions.
2. Implement `Compare(RequestPair) (Comparison, error)`, `relate(before, after []Item) []Relation`
   and `coverageDelta(original Item, after Intake) []Hold`. Index once by identity
   and retain collisions. Keep separate relation, outcome and evidence fields.
3. Add CLI fixtures for exit behavior, deterministic receipts and invalid references.
   Validate requests, diagnostics and computed results offline against the published
   schema. Document how to resolve each hold and when to take a new baseline.

## Agent implementation rules

Apply the [shared reading](README.md#required-reading), [open questions](README.md#halt-conditions-and-open-questions)
and [log protocol](README.md#agent-implementation-rules) before editing. The AC tests are proposed.

Build `agent-scan-comparison` on `agent-scan-intake` in the assigned checkout.
Follow the [shared rules and halt conditions](README.md#agent-implementation-rules).
Keep the baseline immutable. A smaller report never substitutes for verified resolution.

## Definition of done

- [ ] Reading and standards checked, no unresolved scope decisions.
- [ ] AC1–AC6 demonstrated, including `go test ./agent/internal/codescan ./agent/cli -count=1` and the shared gates.
- [ ] Evidence, review notes and parent diff recorded for the draft PR.

## Agent implementation prompt

```text
In code-scan-updates-for-remediation open AGENTS.md and
.zazz/specifications/scan/remediation-reporting/07-revision-comparison.md.
Read README.md in that directory, its branch table and the prior contract if present.
Act as the sole writer on agent-scan-comparison. Use spec-driven, gh-stack and
doc-check. Check scope, standards and halt rules. Start with the failing test.
Append evidence to .zazz/ephemeral/code-scan-updates-for-remediation-run-log.md.
Prepare the parent-relative draft PR and use the README independent review prompt.
```

## Implementation and review change log

2026-12-13 · Specification review · [Revised requirements](#acceptance-criteria). A hash hit may mask a collision or split. Retest full reciprocal inventory, scope union and 08 recurrence.

2026-12-13 · Implementation · [Comparison contract](#comparison-contract) and
[Matching and outcome rules](#matching-and-outcome-rules). A reviewed one-to-one
move carries exact evidence for both operand shapes, so changes to the SQL
argument role can be assessed with the caller and both runs still bound.
Record the complete independent edge set and hold unresolved competing
relationships. Carry origin evidence through the receipt, and compare policy
separately from execution workload. The [file splits](#scope-and-review-shape)
keep the saved baseline reader outside this review and give the bounded
graph, coverage and serialization separate test entry points. The CLI request
tests repeat strict parsing, carry and reversed history independently of the
comparison acceptance fixtures. Retest request and receipt schema parity,
partial repair, preserved original and candidate inventories, same-tree
evaluator drift, zero-use scope and regression reporting outside the selected
work. Repeat the retained-capture binding replay and verify exact run ordering,
review digest and invalid-input atomicity.

2026-12-13 · Independent contract and engineering review ·
[Comparison contract](#comparison-contract), [matching and outcomes](#matching-and-outcome-rules)
and [acceptance criteria](#acceptance-criteria). Apply configured cap and
discovery drift before classifying completed successors because the evaluator
changed. Keep actionable successors open with the hold. Preserve the
informational judgment workload and compare repair and regression counts
across unchanged and changed evaluator settings. Keep a natural edge possible
when an unreviewed proposal overlaps it. Check mixed invalid review groups
and dual binding holds in deterministic order. Reuse invocation facts across
claims and charge shared evidence before expansion. Use compact ingress and
caller digests in the private index to bound the hashing work per claim.
Retain typed equality across hash collisions and distinct receivers. The
[file splits](#scope-and-review-shape) isolate identity construction and limit
tests. Retest forced collisions, receiver distinctions, shared invocation
reuse, exact and one-over limits, reviewed and unresolved edges, matching on
the same and different trees, whole and selected counts, and atomic diagnostic
ordering. Repeat the scoped Agent gates, receipt checks and both independent
reviews.

2026-12-13 · Receiver provenance correction · Contract and standards review
found that equal receiver roles could hide different invocation origin
evidence and exact opaque instance IDs could hide different per-use
receivers. Retain both sources, including closure and input origins and
the anchored identity of related entries. Unknown, missing or unbacked
evidence keeps possible links uncertain. Retest distinct and position-only
origins in ordinary and forced buckets, opaque and source-derived
instances, exact and one-over origin budgets and the portable comparisons.

2026-12-13 · Instance namespace and canonical encoding correction ·
The contract and standards reviews found unwitnessed digest-shaped
instance IDs could collapse. Coverage could also conflate a source-derived
instance with an opaque ID after removing its file digest. Require both
parts to match the entry's bound location and retain the namespace tag
through matching and checked-zero coverage. Retest source moves, opaque
and mixed namespaces, wrong or missing witnesses, and forced collisions.
Apply the inherited canonical encoding to bounded receipt streaming and
omit the LF from nested JSON hash inputs. Retest computed, held and
diagnostic bytes, independent digests, and exact and one-over limits.

2026-12-13 · Weak edges and request validation correction · Contract review
found that an incomplete candidate could contradict known component or
operation evidence, obscure a valid successor and suppress an actionable
addition. Apply known compatibility in both directions, including the weak
snapshot lookup. Retest both graph directions, forced collisions, outcome
and whole additions, and compatible unknown operands. Keep strict wire
validation and validate request semantics once before either capture is
opened. Retest malformed CLI and direct inputs and verify an invalid
request consumes no capture budget.

2026-12-13 · Partial ingress and caller evidence correction · Contract and
standards review found that exact ingress buckets could omit compatible
changed-ID claims and that unknown invocation facts could erase observed
receiver or dispatch evidence. Index possible links by known ingress anchors
with bounded unknown fallbacks. Compare each available caller fact
independently. Retest both edge directions, complementary partial ingress,
known contradictions, whole additions and the exact weak-candidate limit.
Compare the bounded lookup to an independent all-pairs fixture and repeat
the portable comparisons and race checks. The scope inventory now names
`comparison_weak.go` and `comparison_weak_test.go` explicitly and accounts
for all 23 paths in the R6 review.

2026-12-13 · Partial proof collection correction · Contract and standards
review found that repeated known proofs within one argument slot could
be discarded when another slot was unknown. Blank source evidence could
also erase a contradiction or block a compatible subset. Retain proved
members and unknown slots in receivers, dispatch conditions and invocation
origins. Match repeated arguments within their role and parameter with
a bounded assignment when atomic origins are incomplete. Keep complete
receipt semantics and deduplication. Retest both graph directions, forced
collisions, compatible subsets, known contradictions, whole additions,
related origins, and exact and one-over proof budgets.

2026-12-13 · Related-entry evidence and blank proof capacity correction ·
Contract review found that a missing related ingress field could erase a
known instance or source mismatch. Keep related ingress, instance and source
facts independently. Distinguish a recorded blank member from an absent
collection and apply the one-to-one proof capacity to all-blank groups.
Whitespace-only source text also supplies a missing proof, including for
dispatch conditions, registration and a named callable definition. Retest
fieldwise related evidence, one or two recorded blanks, absent collections,
known callable names, both graph directions, forced collisions and whole
additions. Repeat the portable comparison and scoped race checks.

2026-12-14 · Unchanged identity · [Matching and outcome rules](#matching-and-outcome-rules)
and [acceptance criteria](#acceptance-criteria). A real full-scope comparison
of a descendant commit that edited three files held 432 of 435 claims as
`ambiguous`. Their Finding and Use IDs were unchanged, but incomplete operand
evidence kept them out of the typed buckets and the weak path only adds
possible links. Relate an unchanged identity first and let it remove the
competing edges of both endpoints. The scanner IDs omit the sink file digest,
so require equal inventory digests for every file the saved records cite.
Keep the outcome and every coverage and judgment hold unchanged. Retest
incomplete claims, weak decoys on both sides, changed or unstable cited
digests, duplicate IDs, a changed operation and identical complete
operations. Repeat the existing comparison suite, the race check and the
portable comparison. The new code and tests live in
`comparison_citations.go` and `comparison_unchanged_test.go`.

2026-12-14 · Unchanged identity review notes · [Matching and outcome rules](#matching-and-outcome-rules)
and [acceptance criteria](#acceptance-criteria). An independent review asked
to mark status changes over unchanged cited source, to cite file names held
in plain fields and check matches, and to state the walk's limits. Add the
informational `cited_source_unchanged` reason and keep it out of holds and
history recovery holds. Cite registration files, source paths that name an
inventoried file and check matches for the caller or use. Dependency
transforms are not decoded by the reader and stay outside the comparison.
Retest related-entry, grouped and linked citations, changes on either side,
empty IDs and both status flips.
