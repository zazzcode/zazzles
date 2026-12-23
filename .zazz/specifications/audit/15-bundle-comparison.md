# Audit 15 — Compare two audited dependency states

## Deliverable and review boundary

Given independently produced before and after bundles, a reviewer can reproduce a dependency delta, inspect the evidence for one row, and determine how much of a stated objective the candidate covers. The output describes two **observed dependency states**. Application behavior and delivery verification belong to the Framework. The Deliverable Owner owns scope and integration. One implementer can execute this entire contract.

Lower branch `audit-15-bundle-comparison` targets `stage`. The upper branch `agent-11-native-candidate-planning` consumes the published v1 contract. Each has one separately reviewable draft PR when authorized. Use the existing `remediation-agent-sca-mvp` worktree for both. Keep binding, comparison and replay in this lower unit because an independently usable claim needs all three. Section “Implementation plan” defines independently testable checkpoints within the unit.

## Read before changing code

- [Orientation, documentation map](../../docs/zazzles-agent-orientation.md#documentation-map), [implementation priorities](../../project/implementation-plan.md#next-up), [Audit adapter boundary and run folder](../../architecture/sca-design.md#adapter-boundary), [query](../../../docs/audit/query.md), [workspace rules](../../../docs/audit/rules.md#projects-and-workspaces).
- [Copy evidence](08b-installed-copies.md), [release-age settings](12-npm-release-age-settings.md), [counting unit and query contract](13-agent-ready-output/README.md#4-the-counting-unit), [Audit 14 record at the merged revision](https://github.com/zazzcode/zazzles/blob/acc6186a1d776ce66efeefe66bfaa8149ed7fd4c/.zazz/specifications/audit/14-workspace-members.md#8-record), and [Part A measures](../../learnings/remediation-framework/plan-review-gate-validation-2026-12-10.md#measures).
- [Spec hygiene](../../standards/spec-hygiene.md), [determinism and package layout](../../standards/code-structure.md#6-determinism), [test evidence](../../standards/testing.md#9-evidence-expected-on-a-pr), [verification commands](../../../docs/contributing.md#verification), [stack operations](../../docs/using-gh-stack.md).

## Design evidence and choices

Design base is the local remote-tracking merge `acc6186a1d776ce66efeefe66bfaa8149ed7fd4c` (PR #107). The design checkout stayed on `plan-review-gate-validation@c8f92d34`. Inspect the former with `git show` until implementation starts. At that merge, `openQuery` chooses current or legacy validation, verifies recorded hashes on demand, and can rebuild missing detail records. `schema.CheckBundle` checks bundle documents. `queryBundle.rawBundle` reads bounded raw inputs. A successful schema check alone does not establish cross-file or cross-run identity.

`assessProjectCopies` exposes installed-copy evidence for npm and pnpm. `facts.assignCopyIDs` hashes a shortest-path anchor, with locator fallback and collision handling. A new path can rename a surviving copy. The companion describes copies of packages with finding evidence. A cleared package can vanish from the companion while its fixed version remains in the full lock graph. Use the saved lock graphs on **both** sides for matching and collateral. Python and Composer have useful recommendation graph readers but the copy companion reports unsupported. Preserve their record precision. A digest can include projected clears, shared groups and truncated paths. It supplies references only.

Audit 14's 23 affected copies across 11 importers included five production copies for accounts, one shared. Three proposed clears and two residuals were projections. The two authorized runs validated the same source revision. They do not form a before/after fix pair. pnpm returned no CVE IDs, so the NVD selection produced no NVD requests.

**Model decision.** Defer even the stubbed ranking experiment to a later spec. Ranking needs competing mechanically eligible candidates and held-out compatibility labels, neither produced by Audit comparison alone. No provider field, transport, prompt, configuration or cost in v1. Ordinary run, query, replay and severity exits remain deterministic. A later experiment can key a separate annotation to exported comparison and candidate digests.

## Public contract

### Commands and artifact identity

- `audit compare --before DIR --after DIR [--objective FILE] [--format summary|jsonl] [--row ID]`. Default is one compact JSON summary on stdout. JSONL emits that header, followed by every ordered detail row. Row lookup emits one detail object or a typed unknown-ID usage error. The caller can redirect output outside the bundles. No target checkout, package manager, network, cache update, model or clock needed.
- `audit query schema comparison` exposes the schema for each tagged header/detail record with identifier `zazzles.audit.comparison/v1`. Add `comparison-objective` and `comparison-context` to the existing short-kind lookup. Malformed arguments/unknown objective syntax exit 2. Invalid, tampered, unsafe, over-limit or unsupported input schema exits 3 with a bounded diagnostic and empty stdout. A successfully computed partial or incomparable result exits 0 with reasons. A consumer MUST inspect status, precision and coverage. An ordinary `audit run --fail-on` remains a separate whole-project gate.
- Canonical bytes are UTF-8 compact Go JSON of ordered structs, sorted unique set fields, bytewise order on project key, row kind and row ID, and one LF per record. Use SHA-256 with domain tags and length-prefixed component bytes. Publish test vectors for bundle, objective, row and result identities. Hash the validated run manifest bytes and sorted relative path/digest pairs for consumed evidence. With no manifest, hash the actual named files and mark that weaker provenance. Ignore UI files and host paths. Identical bytes in a relocated bundle give identical results. Times already in source evidence may change its binding. Never insert the current time.
- A side ID identifies that bundle. A row ID hashes its kind, project and sorted, **side-qualified** evidence keys on both sides. A comparison ID hashes the schema major, comparison algorithm revision, both side IDs, canonical objective and sorted detail row digests. Compute before rendering. The header includes this ID, ordered detail-stream SHA-256, row count and algorithm revision. Recompute IDs when validating references. A saved output can be reproduced from its two bound bundles and objective using the recorded comparator build. Reject unknown major versions. Changes to claims, identity or counting require a new semantic version and published migration fixture. Additive optional metadata requires reader compatibility tests.

### Consumer example

```sh
audit query validate --bundle before
audit query validate --bundle after
audit compare --before before --after after
audit compare --before before --after after --objective objective.json --format jsonl
audit compare --before before --after after --objective objective.json --row "$row_id"
```

Publish these wire keys as required fields on the header: `schema`, `kind=summary`, `algorithm`, `before_id`, `after_id`, `objective_id` (nullable for descriptive comparisons), `comparison_id`, `status` (complete, partial, incomparable), `objective_result` (nullable), `counts`, `coverage`, `movement_counts`, `example_row_ids`, `detail_count`, `detail_sha256`. Distinct counts include before/after affected totals and units whose status is unknown, with separate copy/record and whole/selected breakdowns. Unknown quantities are null with reason, zero is measured. Full detail rows require `schema`, `kind`, `id`, `project`, `precision`, `association`, `before`, `after`, `reasons`, `refs`; advisory rows also require `outcome` and `match_basis`. For each baseline target mark association as objective, collateral or unknown with the qualified objective keys it satisfies. A move can have objective and outside effects simultaneously. An unbound after-only observation earns no credit toward a bounded target. For descriptive mode hash the canonical whole-scope sentinel into the ID.

A minimal member objective has `schema=zazzles.audit.comparison-objective/v1`, `kind=all`, `before_id` from the descriptive header, `projects=[{dir: ".", ecosystem: "pnpm", members: ["apps/accounts"]}]`, `scope=all`. Whole-scope complete results meet an all objective only with no in-objective affected units after the change. An unresolved dimension capable of changing that conclusion yields inconclusive. Report definite residuals as open even with partial coverage.

### Binding two states

**New capture.** Add opt-in `audit run --comparison-context FILE`. A strict v1 input names an opaque project lineage ID, immutable baseline revision/content reference, expected project root(s), resolver executable/version or image digest, runtime/platform matrix, and evidence origin (including any frozen feed fixture ID and digest). It cannot supply counts, aliases, matches, success or coverage. Audit captures actual tool/version, pass results, Audit build/evaluator, selection, discovery filters, scopes, threshold, release-age floor/exclusions and assessment time, source coverage and limitations. Hash the **actual regular inputs** used at capture, including root/member manifests, authoritative locks or generated pins, constraints/includes, workspace/config, source/registry policy and runtime pins. Use path/role/size/SHA-256 inventory, explicit absent/unsupported states, and verify pre/post inputs are identical around the audit. Preserve declared versus independently observed fields. Never store a raw config containing credentials. Bind the sanitized snapshot in a new optional digest reference in `raw/run.json`. Validate, ingest and replay it from saved bytes. Without opt-in retain existing writer behavior.

For a requirements project, capture typed observations of the complete pinned list and, when available, dependencies from hash-verified wheel metadata for each declared environment. For Composer use the locked require graph and selected provider/platform. Persist enough facts for an independent reader to verify closure or emit unknown. Derived facts can support movement coverage without promoting Python/PHP advisory records to physical copies.

A frozen-source assertion needs a content-addressed, verifiable snapshot used by the detector (e.g. read-only fixture service receipts linking request, response and fixture digest). Supplied text, identical endpoints, cache directories or timestamps do not verify a feed. Capture raw response digests per pass separately from the feed revision. Different queried package sets naturally produce different response bytes. Use the existing saved native passes and normalized advisory evidence to explain the distinction. Absence of a comparable snapshot limits claims as described below.

**Pairing.** Join by proven project lineage plus normalized target-relative project directory, ecosystem and authoritative input roles. Reject duplicate/ambiguous keys and unsafe paths. Record before and after revision, per-file digest, tool/build, runtime including groups/markers/PHP extensions and platform, actual detector passes, requested/actual enrichment sources, registry origin class, policy, member universe and selection. Changed lock bytes are the subject of comparison. Manifest additions, removals, range or source changes are findings in the delta. Same path, basename or Git commit alone does not bind an independently supplied dirty trial. A lineage conflict, missing project, changed root, filtered pass, failed discovery or unbound environment is a visible reason. Keep observed side counts and explicit unknowns. Never pair a missing project with an empty clean project.

**Objective.** The optional v1 JSON contains `kind` (`all`, `threshold`, `bounded`), baseline side ID, project keys, requested member paths, scope, severity floor and, for bounded objectives, explicit baseline copy+advisory or record+advisory keys. Resolve keys exactly once against the validated baseline. Reject unknown/duplicate/conflicting keys, wrong baseline, and a member not owned by that project. Derive a canonical objective digest. With no objective compare all observed projects with whole scope, mark association `descriptive`, and give no owner-authorized objective verdict. For a supplied objective output `met_in_compared_state|open|inconclusive` and per-target row IDs, plus separate regression/collateral counts. A copy objective needs exact copy proof. A record objective can accept record-level clearance if its coverage is complete. A threshold objective rechecks severity on the after state, including newly affected rows. No interpretation of natural-language goals and no implied approval of changed files.

**Member accounting.** Compute the entire authoritative lock and every importer first, across production and development. Apply the objective as a second projection from the requested members' reach on each side. Use Audit 14's member closure to label exclusive/shared, enumerate outside reach, and show reach gained/lost including shared-to-exclusive transitions and packages without findings. Deduplicate the physical unit in whole totals. A copy shared with three members counts once in the whole set. Keep selected scope and full scope distinct. Different presentation selections can be reprojected only with complete underlying attribution. A prod-only bundle cannot establish whole-lockfile finding coverage. Boot-document package-manager inventory stays separately labeled with Audit 14's exclusion.

### Comparison rules

| Step | Required deterministic decision |
| --- | --- |
| Inventory | Reconstruct all supported nodes, resolved edges, importers, root selectors, integrity/origin changes and scope on each side. Show adds, removals, version/peer/selector changes, zero-semantic byte changes, changed input paths and unknown dimensions. Distinguish objective-related, collateral and unattributed movement. A graph parse gap prevents a zero-collateral claim. Use existing Python and Composer parsers for the qualified fixture subset. For flat pins, report package movements and mark edges unavailable unless complete static dependency metadata is captured. |
| Advisory identity | Key by authority, native ID and ecosystem/package. Link differing IDs only via an unambiguous authoritative alias relation captured in comparable evidence. Preserve all source IDs and aliases. Conflicting alias components, withdrawn ranges, renumbering without evidence, or same title/URL alone yield ambiguity. Separate advisory predicate drift from enrichment-only changes (e.g. severity). Store both severities, bands, affected ranges and their sources. |
| Installed identity | Start with matching non-fallback anchor corroborated by real package, importer/parent edge and placement/peer context. Resolve alias selector to the underlying package. For changed anchors, enumerate counterparts within the same project/real package using stable declaring edge lineage and full graph reach. Accept only a unique, reciprocally supported mapping with consistent peer/bundle context. Location/short ID alone never proves lineage. Persist both anchors/IDs and match basis. No greedy zip, version-nearest or counts subtraction. |
| Cleared | An affected before unit plus either a unique after successor outside the supported before affected predicate, or proved removal of its dependency route with complete after graph and no ambiguous replacement. Require complete comparable detection for the claim and no after evidence that contradicts it. Re-evaluate against a common frozen source or an unchanged, independently evidenced applicable advisory predicate on both sides; on a live feed, the owner's weaker `+before_predicate` basis (change log) also needs a changed, non-prerelease version, the same detector version on both sides and no contradicting range reported after. Preserve observed after versions and paths. A fixed version moving to another vulnerable placement, a feed omission at the same version or a projection cannot earn clearance. |
| Remaining/new/ambiguous | A matched still-affected unit remains even if version or scope changed. A previously clean successor becoming affected, or an unmatched newly installed affected unit with complete comparable baseline, is new. Distinguish newly reported feed facts from remediation-induced regressions. Group splits, merges, fallback collisions and ambiguous reparentings with sorted before/after sets. Keep known affected survivors visible, with no guessed one-to-one clears. Record-only joins use normalized package/version, advisory, project and comparable environment slice. Report exact recorded tuple disappearance and only credit a **record** clear with corroborating removal or safe replacement plus comparable detector evidence. |
| Unknown coverage | Status per dimension is complete, partial, unavailable or changed, with reason and evidence. Separate detection, enrichment, graph, member reach, release evidence and candidate evaluation. An unqueried CVE source cannot prove an alias. A missing optional score need not erase an independently proved lock movement. Missing effective conditions, ignored advisories, changed feed without a common predicate, unsupported range syntax, truncated graph or inconsistent native passes limit the affected row. Retain unaffected comparable projects. |

The detail outcome vocabulary is `cleared|remaining|new|inconclusive` for advisory transitions, with `precision=copy|record|inconclusive`, and separate `movement|scope|policy|source|coverage` rows. Detail fields include project, subject, before/after sets, affected advisory keys, evidence references (side, validated file digest and stable logical key), association, reason codes and match basis. Include both previously affected and currently affected ambiguous counts. Report advisory transitions separately from distinct copies/records. A copy affected by A and B with only A cleared is still affected. Reconcile both sides to distinct totals, separately by ecosystem, unit, scope, band and member. Never add record totals to copy totals.

Example oracle: two nested copies have advisory A. The candidate fixes one, leaves one affected and introduces advisory B on a previously clean package outside the selected member. Whole-copy counts are one clear, one remaining, one new. The selected view can show one clear and zero new while the header still exposes the outside regression. A replay on unchanged bytes with A removed only from the feed shows zero remediation clears.

### Size, replay and disclosure

The summary contains schema/algorithm, side/objective/comparison IDs, status, totals, scope, coverage reasons, movement counts, and at most eight example row IDs per category. Cap at 16 KiB. If project/cardinality exceeds the budget, retain reconciled whole totals, group detail counts and exact retrieval by JSONL. Keep full detail bounded (v1 maximum 64 MiB stream, 1 MiB per row, 100,000 rows). Preflight limits before stdout. An exceeded full-detail limit yields exit 3, reason `comparison_limit`, no successful subset. Reuse bundle input limits, root confinement, bounded decompression, unique keys and referential checks. Keep presentation caps out of the matching algorithm.

Older manifests, older evaluator companions, findings-only bundles and missing optional facts are valid legacy cases where current query accepts them. Compare available records, identify unavailable bindings and keep raw observed differences. Rebuild only from validated saved material. Older clients keep reading ordinary v1 bundles. Never silently rewrite a saved bundle, infer a supplied lineage or read the checkout to repair missing evidence. Input-integrity failure is an error, not a lower-precision success.

The local review output may contain project-relative names and public advisory IDs. It is local by default. The publishable fixture example uses synthetic paths, package names, source classes and SHA-256 references. Publish counts, precision, reasons, sanitized IDs and the public schemas. Real package/member names, private paths, registry URLs, logs, manifests, lockfiles, patches, response bodies, model data and keys stay in local evidence absent a scoped disclosure grant. Allowlist exported fields and test leakage using sentinels, including hostile advisory text. A checksum is a binding, not permission to publish its source.

## Permitted files for the lower branch

Paths below are repository-relative. New sibling test files may be named for the production file under test.

| Files | Change and ownership |
| --- | --- |
| `audit/cli/{main,run,manifest,ingest,replay,query,query_bundle}.go`, new `audit/cli/compare*.go` | Route flags, opt-in capture, file validation and glue. Keep side reads in the existing validated bundle implementation. |
| New `audit/internal/compare/*.go`; existing `audit/internal/{facts,parse/{npm,pnpm,python,composer},model,run}/*.go` only for evidence capture or exposing existing inventory readers | Pure types and deterministic binding, graph projection, comparison and rendering. Restrict changes to functions exercised by this contract. |
| `audit/internal/schema/*.go`, `audit/schema/*.schema.json`, corresponding `docs/audit/schema/*.schema.json` | Extend run schema additively, publish capture/objective and tagged comparison schemas and mirrors. |
| New `audit/testdata/compare/**`, adjacent Audit tests, `docs/audit/{query,findings-schema,README}.md`, `.zazz/architecture/sca-design.md`, this spec and its series index | Offline answer keys, command examples, consumer limits and acceptance record. Preserve frozen legacy goldens. |

Native remediation, app trials, delivery branches in other checkouts, Framework changes, online source/alias discovery, broad parser replacements, paid calls and integration operations are outside this diff.

## Acceptance and offline answer keys

Write expected transitions, distinct counts and refusal reasons by hand before generating output. Each named test is required in this run. Drive at least one positive and each CLI exit through the built command.

| Test | Fixture and passing observation |
| --- | --- |
| `TestCompareBoundReplay` | Two independent bundles from a small saved npm project, identical locks in different directories, then a changed lock. Empty movement in first pair, distinct side hashes in second. Strict schemas, repeat and relocated runs byte-identical, summary/row lookup agree with full stream. No subprocess, network or input writes during compare. |
| `TestCompareCopyLineage` | npm nested same-version copies, alias selector, one parent upgrade, changed shortest anchor, fallback collision, split/merge and same-name peer variants. Exact proof only for reciprocal matches/removal. Test disappearing companion entry with a surviving affected copy, and one of two advisories fixed. |
| `TestCompareWorkspaceObjective` | Extend Audit 14 workspace-services, including dual-document pnpm, zero-hit importer, link closure, peer reparent, shared/exclusive and outside-only movement. Frozen objective tested whole, selected, bounded and threshold. Unknown baseline key, mismatched side or invented member fails. Whole totals invariant under projection. |
| `TestCompareCoverageAndDrift` | New vulnerable edge, changed feed on identical lock, alias addition/conflict, missing CVE/NVD, altered ignore/floor/runtime, new severity band, missing prod pass, project absent, truncated graph. Distinguish regression/source change. No credited clear for any negative control. |
| `TestCompareRecordPrecision` | Fully pinned Python requirements (fix preview alone, then actual pin change), generated pins with hash changes, uv/Poetry marker/group difference, Composer packages/dev and platform/replace/provide. Comparable changed tuples may clear at record precision. Unsupported or changed environment stays inconclusive. No invented copy/member counts. |
| `TestCompareLegacyAndIntegrity` | Frozen legacy bundle, findings-only, legacy evaluator, missing optional capture and current full bundles. Check exact downgrade reason. Swapped companion, digest mismatch, duplicate identity, unsafe path, symlink, oversize/truncated input and unknown major exit 3. Existing query/ingest/report fixtures keep their established behavior. |
| `TestComparePlannerPacket` | Mixed positive/negative oracle at small and large cardinality. Compact summary within cap, each reference retrievable, full output reconciles; exceed a hard detail limit without partial publication. Sanitized packet passes sentinel checks. |

**Paired evaluation.** Freeze fixture revision, objective, detector data, full/selected scopes, release clock, policy and expected answer key. For each case, compare the current two-digest-plus-necessary-query workflow with summary plus actually retrieved detail rows. Include packet construction and every follow-up read. Report correct/false/missed clears, residuals, regressions caught/missed, unknowns, touched inputs, edges and outside members. Use separate planner, independent reviewer and apply/verify input/output columns, bytes and wall time per stage, actual token/cached-input counts only where measured. No agent or execution in a case means unmeasured, never zero savings. Report per-pair differences and median, with packet bytes or named tokenizer/version labeled proxy. Require zero false clears, zero missed known fixture regressions/policy bypasses, and no loss of proved positive closure at the promised precision. Target 30% lower median planning input as a hypothesis. Record a miss and its cause. Part A time/tokens provide context only.

## Implementation plan and continuation

1. **Preflight and red test.** Verify physical path, current branch/status, common Git dir and worktree list. Resolve a fresh authorized `origin/stage`, require Audit 14 ancestry and inspect intervening changes. Protect the proposal, both design specs, ignored handoffs and completed branch. Before branch preparation require a clean index and worktree, including untracked files, and a durable, lossless disposition for design inputs. For the observed three untracked design files, use the scoped custody procedure below when granted by the bootstrap. Never clean, reset, sweep unrelated files into a stash or commit on the completed branch. Reuse a matching existing authorized branch on resume. Start the lower branch at the exact verified integration SHA. Record both parents, branch tips and input hashes. First red test: unchanged vulnerable lock plus disappeared advisory yields **zero** clears.
2. **Bind.** Implement `loadSide(dir) (Side, error)` in CLI glue over the bundle validator. Keep filesystem-independent `Bind(before, after Side, objective Objective) (Pair, error)` in compare. Capture opt-in input manifest, read/replay it, validate semantic references and legacy fallback. Checkpoint on integrity/legacy tests before matching.
3. **Inventory and identity.** Implement `Compare(pair Pair) (Delta, error)` using complete node/edge and record inventories, source comparison and unique correspondence. Record sorted evidence references. Finish node, Python and Composer answer keys, including ambiguous groups. Checkpoint on both sides' reconciliation and negative controls.
4. **Objective and wire format.** Project the already-computed delta through Audit 14 reach. Add deterministic summary/detail/schema and row lookup. Freeze canonical IDs/test vectors, demonstrate a fresh terminal invocation on independently produced bundles. Run cap, leak and no-network cases.
5. **Review evidence and lower-layer handoff.** Run scoped race tests and vet (`go test -race ./audit/... -count=1`, `go vet ./audit/...`), `CGO_ENABLED=0 go build ./audit/...`, format only changed Go files, mirror/validate schemas and run repository Markdown lint. Record resolved Go and Audit versions, binary SHA-256, base/head, commands/exits, fixture and golden hashes, paired results, failures and recoveries. From a clean consumer location prove summary, row and full replay with public docs alone.

**Lossless handoff of the current design files.** The bootstrap grants a local transfer for these exact untracked paths only: this spec, `.zazz/specifications/agent/11-native-candidate-planning.md` and `.zazz/project/native-tool-assisted-dependency-remediation-proposal.md`. If those are the only pending files and the index is clean, first make byte-identical copies under an ignored, private, uniquely named design-input directory in `.zazz/ephemeral/`. Verify all SHA-256s, save the manifest and recovery paths in the stack log. Use a pathspec-limited `git stash push --include-untracked` naming only the observed untracked files. Record the resulting object ID, verify the untracked-tree blobs at that ID against every hash, and retain the stash by ID throughout both runs. Check status is clean before switching. Bring only the Audit spec from the verified copy to its feature branch and commit it with that layer. Leave the upper spec and proposal accessible in custody. Restore the upper spec to its own layer at its start. Restore the original untracked proposal to its original path after the last required clean branch transition, or earlier on owner request. Never pop/drop shared stashes, overwrite a divergent file or force a checkout. If any designed input is already tracked, use its verified committed version instead. Different pending work without an authorized disposition is a genuine ownership blocker.

Use a single local append-only stack log `.zazz/ephemeral/native-remediation-stack-run.md` with separate Audit and Framework sections. On resume read this spec, log and Git diff/log, rerun the last relevant check and continue. Correct a failing fixture, parser bug or excessive packet within scope without confirmation. A legacy limitation or held case is a result, not a reason to stop other cases. Stop only for actual loss risk, incompatible public contract, unavailable essential evidence after local recovery, owner scope expansion, or authority required for external work. An unresolved mandatory test stays open. Put accepted contract changes in the affected section and dated change log.

A fresh implementer should be able to start with the red fixture and Go signatures above. Keep the comparison package pure, put each schema in its own mirrored file, and perform cross-record constraints in Go where the existing JSON Schema validator does not express them.

## Definition of done and handoff

- [ ] All named checks pass offline and the lower diff contains only the allowed paths. Existing gate, ordinary query, report and replay pass their regression suites.
- [ ] A reviewer can reproduce one exact Node clear, one Python or Composer record clear, and one ambiguous result from the public fixture corpus. Publishable evidence contains the schemas, sanitized fixtures, expected rows, command examples, limits and paired result with measurement units.
- [ ] Hand Framework the exact tested branch/base and commit, Go build command and binary hash, schema/algorithm revision and digests, fixture/answer-key paths and digests, compact/full/row command transcripts and known precision limits. “Published and usable” means versioned artifacts and reproducer available to the upper run from a pinned reviewable lower commit. A design draft or a private sample transcript cannot satisfy this gate.
- [ ] Record review disposition and any unmeasured outcomes. Open a lower draft only under a separate delivery grant. Human review/merge is a distinct milestone. On lower revisions, rebase the upper layer on the new lower tip and repeat compatibility tests. On lower merge, verify its reviewed contract on refreshed `origin/stage`, restack only upper commits, verify upper-only diff before retargeting any authorized draft.

**Owner decisions.** No algorithm or package-manager decision is outstanding for the offline implementation as specified. The bootstrap covers the known design inputs. The owner controls any other dirty work without an existing disposition, material contract changes, external delivery and later live access. Part B and model experiments have no authority from this spec.

## Acceptance record (2026-12-10)

Go 1.27.3; base `acc6186a`; algorithm `audit-compare-1`; schemas `zazzles.audit.comparison/v1`,
`comparison-objective/v1`, `comparison-context/v1`. Answer keys, goldens and identity vectors are
in [`audit/testdata/compare`](../../../audit/testdata/compare/README.md).

- **Named tests.** `TestCompareBoundReplay`, `TestCompareCopyLineage`,
  `TestCompareWorkspaceObjective`, `TestCompareCoverageAndDrift`, `TestCompareRecordPrecision`,
  `TestCompareLegacyAndIntegrity` and `TestComparePlannerPacket` pass, with
  `TestCompareFeedOmission` (red first: a mutation that credits a same-version omission gives two
  false clears), `TestCompareNestedCopyClear`, `TestCompareFrozenSource`,
  `TestCompareComposerRecord`, `TestCompareReviewerGoldens`, `TestCompareIDVectors`,
  `TestBindRejectsProjectIdentity`, `TestCompareLiveFeedFullFix`, and the review-driven
  `TestCompareThresholdUnknownSeverity`, `TestCompareReparentedCopy`,
  `TestCompareConflictEarnsNoClear`, `TestBoundedTargetRowsDisagree` and
  `TestCompareBuiltCommand` (exits 0, 2 and 3 through the built binary). `go test -race ./audit/...`,
  `go vet ./audit/...` and `CGO_ENABLED=0 go build ./audit/...` pass.
- **Owner target apps.** Live native audits (enrichment offline) of three remediation histories:
  zazz-board (18 affected → 0), vuln-nextjs (12 → 0) and vulnerable-node (6 → 1). Every total
  equals `audit query summary`; seven route-removal clears were checked against the after lock;
  zero false clears; same-state controls give zero clears. On a live registry a complete fix
  removes the advisory from the after report, so 28 copies whose successors lie outside the
  baseline range were `inconclusive` (`source_not_comparable`,
  `successor_outside_before_predicate`); after the owner's live-feed decision (change log) they
  clear on `+before_predicate`, and a frozen feed fixture still gives the stronger basis. A run
  without `--comparison-context` writes the same findings, companion, digest and records as before.
- **Paired evaluation.** Seven pairs (three fixtures, four owner pairs). Comparison: 0 false
  clears, 0 missed regressions. Count subtraction: 2 false clears (feed omission) and 1 missed
  clear (nested fix with unchanged totals). Planning input (bytes, ÷4 token proxy) against two
  digests plus summary and advisory queries: the summary alone is a median 75.5 % smaller
  (46–93 %), meeting the 30 % hypothesis; the summary plus every example row is a median 14.7 %
  larger, so consumers should fetch rows by ID only when a decision needs them. Planner, reviewer
  and apply token counts are unmeasured.
- **Spec review (PR #108).** Nine findings, all verified and fixed: unknown severity can no longer
  meet a threshold; a removed copy whose package reappears at a still-vulnerable version under
  another parent is `ambiguous_replacement`, not a clear; record upgrades need the same frozen
  source or two-sided predicate as copies; multi-line fix versions need the successor's own
  release line; a lineage conflict earns no clear; a frozen source needs the fixture digest Audit
  observed from the fixture file; the replay check covers whole projects (release-age policy is
  not derived by replay); bounded targets with disagreeing rows never take the favourable one;
  records with no captured environment stay inconclusive; an objective for another schema major
  exits 3. Owner-app results are unchanged by these fixes.
- **Precision limits.** Copy precision for npm and pnpm lock graphs; record precision for Python
  and Composer. Audit has no advisory-ignore setting, so ignore drift is covered by release-age
  and advisory-source policy rows. `audit query validate` still accepts a findings file without a
  recorded digest; `audit compare` derives such findings again from the raw evidence and refuses a
  mismatch. Frozen-source receipts remain declared: Audit checks that they name the saved
  responses and the fixture digest it observed, but it does not run the fixture service.

## Implementation prompt

```text
Implement only .zazz/specifications/audit/15-bundle-comparison.md as the lower layer in the existing remediation-agent-sca-mvp worktree. Run unattended within its offline limits. Start with AGENTS.md, orientation, spec-driven, gh-stack, doc-check and matched standards. Verify pwd, branch, status (including untracked), common Git dir, worktree list, fresh integration SHA and Audit 14 ancestry. Preserve the completed plan-review-gate-validation branch and all local inputs. I authorize the lossless local transfer of the three named untracked design inputs exactly as specified in the handoff procedure. Enforce its clean-checkout and recovery checks before creating audit-15-bundle-comparison. Never create another checkout.
Read the entire contract, inspect the actual merged code and resume from the Audit section of .zazz/ephemeral/native-remediation-stack-run.md. Work through the failing test, binding, graph and record matching, objective projection, wire/replay, packet evaluation and clean consumer check in order. Build and test using the repo's Go toolchain. Use only offline fixtures and saved or stub evidence. Keep ordinary Audit deterministic. Record red/green checks, digests, true and false clears, regressions, scope movement, time, bytes and measured versus proxy tokens. Fix recoverable failures, carry partial cases honestly, and continue independent work. At completion give the pinned contract handoff specified in Definition of done. Keep all work local unless this request separately grants a scoped draft delivery. Do not merge, publish to integration, run Part B, or start the Framework implementation.
```

## Implementation and review change log

2026-12-10 — Initial contract. Two dependent branches in one worktree. Deferred decision ranking to a separately measured experiment.

2026-12-10 — Implemented on `audit-15-bundle-comparison`. Contract refinements found by real data:
an unbound pair earns no clear from a unit that is merely absent afterwards; bounded targets
accept the row's qualified advisory key; an objective over its size limit exits 3; a current
bundle without candidate evaluation is not legacy; findings without a recorded digest are
derived again from raw evidence; live-feed rows outside the baseline range carry
`successor_outside_before_predicate`.

2026-12-10 — Spec-axis review fixes (PR #108): threshold `severity_unknown`, reparenting as
`ambiguous_replacement`, record clears without `safe_replacement`, release-line fix versions,
conflict pairs without clears, observed `feed_fixture_file` digest, whole-project replay check,
disagreeing bounded rows, `environment_unobserved`, unsupported objective major exits 3.

2026-12-10 — Standards review fixes (PR #108): split the comparison package by concern, removed
dead code and unused fields, kept the planner packet internal without a schema claim, shared one
bounded regular-file reader with a same-file check, rejected repeated declaration keys, failed
capture when the target cannot be opened, and banded advisories by Audit's ordering band so a
threshold objective agrees with the digest (found on VCX-nestjs).

2026-12-10 — Owner decision: on a live feed an upgrade clears on a separate, weaker basis,
`+before_predicate` (reason `successor_outside_before_predicate`), when the version changed, the
successor is outside the range the baseline recorded, detection is complete and comparable on both
sides, the advisory identity is not ambiguous, and the changed state no longer reports it. An
unchanged version stays `feed_omission_same_version`. On the owner apps the 28 previously
inconclusive copies clear (zazz-board 18, vuln-nextjs 5, vulnerable-node 5; 98 advisory rows);
npm's own semver confirms every successor lies outside its recorded range, so no false clear. The
paired feed-omission fixtures are unchanged.

2026-12-10 — Focused review of the live-feed basis (PR #108, review 3): `+before_predicate` now
also requires the same detector version (`detector_version_changed`), a non-prerelease successor
(`prerelease_successor`) and no range reported after that covers or cannot evaluate the successor
(`predicate_changed`); a met objective resting on it carries `before_predicate_clears`; a matched
successor still affected by any advisory keeps its predecessor remaining. Added the live Composer
CLI case; the long-function split was confirmed a pure refactor. Owner-app results are unchanged.

2026-12-23 — Composer ranges by Composer's rules, branch `audit-compare-composer-ranges` into `stage`. The comparator
asked for the project ecosystem `composer`, but a captured project has `php`, so Python's rules judged every PHP
range. A Packagist range that joins release lines with `|` was `predicate_unsupported`, and a prerelease of a range's
lower bound, which Composer counts as affected, could clear on a frozen source. Now the comparison rules use
`model.ComposerEcosystem` to recognize a Composer project. `composer` stays the ecosystem of lockfile graph nodes and
registry lookups; no producer writes it for a project.

- For `>=1.0.0,<1.2.0|>=2.0.0,<2.3.0`, 1.1.0 to 1.2.0 clears and 1.1.0 to 2.1.0 does not.
- An upgrade to a Composer version with a suffix such as `-beta1` or `-p3`, or to a branch, never clears by range. It is
  `predicate_unsupported`, because Audit reads only plain releases. An upgrade from such a version to a plain release can
  clear by range. A comparison with fix versions needs a plain release on both sides.
- A range bound may have a suffix, as in `>=5.0.0-RC1,<5.11.0` or `<2.4.8-p3`. `model.MatchComposerAdvisory` reads it for
  this comparison only. The recommendation evaluator keeps its matcher, because its saved results are replayed.
- Evidence: `TestCompareComposerRanges`, which fails with the earlier code, and `TestMatchComposerAdvisory`.
- The comparison rules above are unchanged and the code now follows them, so the algorithm stays `audit-compare-1`.
