# Dependency Audit 09: Candidate recommendations

## 0. Capability

Dependency Audit reports the smallest evidenced change that can clear the known affected copies under a shared parent. It compares refreshes within current declarations before evaluating parent releases, names the required child versions and consumer constraints, and shows which copies the recommendation leaves open. An unresolved dependency edge qualifies the claims it can affect. It leaves independently evidenced candidates visible. The contract applies to npm, pnpm, Python using PyPI evidence, and Composer-managed PHP, including Symfony.

## 1. Required reading

- [Dependency Audit and its sources](README.md#where-osv-is-used) and [the findings schema](../../../docs/audit/findings-schema.md#installed-copy-evidence) define the published report and companion.
- [08B companion and completeness](08b-installed-copies.md#d-1-companion-and-completeness) and [08C decisions](08c-candidate-evidence.md#4-decisions) own existing lock graph evidence, registry eligibility, cache/replay, archive inspection and exact-version groups.
- [Python input and tool rules](03-python.md#d-9--which-tool-audits-which-file) and [Composer audit rules](../../../docs/audit/rules.md#php) own current ecosystem and scope boundaries.
- [Dependency Audit architecture](../../architecture/sca-design.md), [spec hygiene](../../standards/spec-hygiene.md), and the [contributor checks](../../../docs/contributing.md#verification) govern implementation and review.

## 2. Invariants

1. Audit reads supported manifests, lockfiles, audits and registry evidence. It MUST NOT install, invoke a dependency resolver, execute package code, test an exploit, or change the target.
2. Existing vulnerability totals, native tool coverage, fail-on severity and exit behavior remain governed by the original audit. Candidate and recommendation records use separately labeled units and evidence.
3. Exact release coverage follows the candidate version, source, selected scope, workspace or input group, and every relevant incoming edge. Missing evidence cannot prove exhaustive clearance or exhaustion.
4. Offline analysis and raw replay use only eligible saved evidence, with replay bound to its captured assessment options and time. Existing archive restrictions and request bounds apply.
5. Public registry lookup requires proven provenance for the specific dependency. A name match alone never makes private, direct-URL, VCS, local or ambiguous input eligible.

## 3. Scope and review shape

One specification covers the common recommendation contract and its supported ecosystem adapters. Implement in three testable slices. The first fixes localized gaps and shared-parent recommendations for npm/pnpm. The second brings Python/PyPI and Composer/PHP to the same output contract at the level their inputs support. The third verifies parity across report formats and saved-bundle replay. Review one coherent contract and assess each adapter against the same coverage claims.

| Area | Change |
| --- | --- |
| `audit/internal/facts/graph.go`, `candidates.go`, `candidate_routes.go`, `candidate_types.go`, `candidate_groups.go` | Modify for per-edge gaps, recommendation input, affected-copy evidence and shared-parent evaluation. Put orchestration in a new `audit/internal/facts/recommendations.go`. |
| `audit/internal/parse/npm/copy_graph.go`, `audit/internal/parse/pnpm/copies.go` | Extend existing adapters where needed to preserve normalized selectors, dependency kind and evidence of optional-edge exclusion. |
| `audit/internal/parse/python/` and `audit/internal/parse/composer/` | Add a read-only Python graph adapter and extend Composer’s supported locked dependency evidence. Reuse captured project inputs and scope policy. |
| `audit/internal/freshness/` | Extend the bounded candidate evidence source for eligible PyPI and Packagist packages, identity, release ordering and field completeness. Reuse the npm/pnpm source. |
| `audit/internal/run/python.go` and Python input handling in `audit/cli/` | Capture bounded, validated, non-executable root declarations, supported format versions, marker or target bindings and sanitized registry provenance. Hash all new evidence. Do not import Python or run setup code. |
| `audit/cli/candidate_evidence.go`, `copy_evidence.go`, `python.go`, `composer.go` and bundle validation in `audit/cli/` | Wire the opt-in adapters, evaluator version selection and validated capture/replay. Bind additional normalized inputs to the existing raw manifest. |
| `audit/internal/model/remediation.go`, `audit/internal/report/` | Add derived views for the same recommendation and gap evidence in HTML and summary. |
| Tests in these Audit packages and `audit/testdata/` | Add fictional lock graphs, native input fixtures and local stub metadata for the acceptance criteria. |
| `docs/audit/findings-schema.md`, `docs/audit/rules.md`, `.zazz/specifications/audit/` | Document the additive schema, source coverage, labels and verification boundaries. |

The implementation diff is limited to the areas above. Other audit ecosystems, a new advisory feed, full release-inactivity policy, service and image upgrades, application reachability, PR planning and actual dependency changes are outside this deliverable. The vulnerable-node checkout and its saved audit are read-only reference material.

## 4. Decisions

### D-1. Attribute each unresolved dependency edge

The current candidate check exits on a scope-wide unresolved-edge flag before attempting independent candidates. Replace that gate with two questions for each proposed action. Can its known affected locations and selectors be evaluated? Can missing evidence change the full coverage claim?

Retain one sorted `edge_gaps` entry per unique unresolved declaration and scope. Include the source location or manifest, unresolved target or known location, dependency name, selector, kind, normalized scope, reason, and workspace or Python input identity when established. Avoid presenting missing values as empty observed facts. Link these entries from the affected assessment or recommendation through stable IDs. Keep existing project-level partial coverage and legacy reason summaries.

| Relationship to a proposed action | Required behavior |
| --- | --- |
| Source scope or other captured evidence rules the edge out | Keep the candidate and its existing coverage status. Record the gap at project scope if it remains relevant to that report. |
| Edge may add an unknown consumer, copy, or alternate path of the affected package | Keep an independently proved version candidate for known selectors. Mark the all-copies claim partial and link the gap. |
| Missing manifest, incoming selector, incompatible self-identification, or incomplete metadata prevents evaluation of the known action itself | Return unknown for that action with the specific reason. Preserve outcomes for other actions and affected packages. |
| Optional edge proven excluded for the captured platform or marker binding | Record the exclusion and its evidence. A missing optional dependency without evidence of exclusion is an unresolved edge. |

A different package name alone cannot prove disjointness if its unresolved subtree could select the affected package. An unrelated gap must not suppress a valid candidate for a known direct copy. This distinction preserves the candidate while protecting the stronger coverage claim.

### D-2. Evaluate a shared controller against all affected children together

Use the roots and all selecting edges in the graph, including direct declarations, separate workspace selectors and alias or peer contexts. Build the affected set under each concrete declared controller from existing copy records. Keep bundle owners, ranges and independently controlled incoming edges visible. Each known affected record/location pair appears once in that controller's set. Existing shortest routes may explain the path, but MUST NOT define completeness.

1. Evaluate whether a coordinated refresh can clear the whole set while retaining current declarations. Intersect constraints for consumers that must share a resolution. Keep distinct compatible locations separate when the evidence supports separate copies.
2. If the refresh cannot clear the set, enumerate stable eligible controller releases in increasing ecosystem version order. Re-evaluate each exact release against every affected copy in the set. Follow added, retained and removed dependency paths, applicable selectors and verified bundle contents. Consider the release together with required child and intermediate refreshes when the exact versions and incoming constraints for those steps are evidenced. Include an intermediate refresh as a distinct required action, with its parent selector and the child constraint it changes.
3. Expose the lowest eligible exact controller release that clears the whole evidenced set. Preserve proof that all smaller eligible releases were evaluated before labeling the minimum known. A later evidenced version can be shown if an earlier version remains unresolved. Any recorded engine, runtime or peer incompatibility prevents that candidate from being recommended for the declared target. Where maintainer support cannot be established, state support unknown independently from advisory clearance.
4. If evidence permits both affected and clearing child versions, require a child resolution in the recommendation. Show a concrete clearing child version and the selecting constraints that admit it. Mark it as requiring resolver confirmation. If an unchanged controller excludes that version, or an alternate path could still install an affected copy, show the affected location, controlling selector and unresolved action under remaining copies. Treat binary bundle proof separately and require existing integrity checks before stating that a bundled child moved or disappeared.
5. Keep distinct existing and proposed override effects. For example, show that normal resolution would admit a fixed child after a parent change, and mark removal of an inherited override as a proposed manifest operation gated by resolver evidence. An unverified override cannot establish candidate clearance.

Expose the complete in-range refresh as the default when it clears the same set. Otherwise default to the smallest eligible parent upgrade with complete evidenced coverage. Offer partial candidates with their uncovered copies when no complete route is established. When a higher eligible release on the same supported line is in the evaluated snapshot, expose it separately with its coverage and version distance. Unproven highest coverage stays unknown. Limit this search to the affected controller and its constrained child resolutions, using the collected registry snapshots. A compatible range gives conditional resolution evidence. Installed clearance requires a verified candidate lockfile and audit.

### D-3. Publish one contract across supported ecosystems

| Ecosystem | Finding producers in the current audit | Release and dependency evidence for recommendations | Coverage behavior |
| --- | --- | --- | --- |
| npm | `npm audit` against the saved lockfile scope | Proven public npm registry metadata plus existing npm manifest and lock graph | Keep hoisted, nested, root, optional, override and peer constraints distinct. |
| pnpm | `pnpm audit` against the saved lockfile scope | Proven public npm registry metadata plus pnpm importers, package snapshots and peer-qualified identities | Check workspace or importer scope independently. A peer variant cannot inherit evidence solely by matching name and version. |
| Python / PyPI | `pip-audit` for verified pinned requirements and OSV-Scanner for supported Python lockfiles | Eligible public PyPI release JSON through `pypi.org/pypi/{project}/json` for published versions and artifact status, with version-specific JSON when `Requires-Dist` and `Requires-Python` are needed and can be treated as complete for the candidate. Reuse captured requirements or lock inputs and recorded marker context. | Cover Poetry, uv, Pipenv, PDM and pylock inputs recognized by Audit. Apply PEP 440 ordering and specifiers, normalized project identity, extras/groups, PEP 508 markers, runtime and yanked-release policy. Flat pins can show an evidenced published fix with directness and parent unknown. Emit a shared-parent recommendation only where the captured format and environment establish roots and edges. Group or marker ambiguity remains a scoped gap. |
| Composer PHP, including Symfony | `composer audit` against the saved locked prod/all views | Proven public Packagist `repo.packagist.org/p2/{vendor}/{package}.json` evidence and the captured `composer.json` and `composer.lock`. Decode supported metadata minification and preserve absent versus omitted fields. | Use Composer constraints, root stability, `require` and `require-dev` from the appropriate root/lock contexts, aliases, and PHP and extension constraints where known. A virtual `provide` or `replace` relation with an ambiguous selected provider is a scoped gap. Symfony packages and applications use this Composer adapter. |

The Python adapters have the following minimum acceptance. Capture the matching declaration inputs alongside the original lock evidence when the format uses a separate manifest. A complete graph in these rows means evidence for the applicable groups, extras, markers and environment recorded by Audit.

| Python input | Required recommendation coverage |
| --- | --- |
| `uv.lock` with matching project or workspace declarations | Demonstrate a complete shared-parent recommendation using the declared root, exact dependency entries and marker-bound variants. Record the selected workspace and group for each edge. |
| `poetry.lock` with matching `pyproject.toml` | Demonstrate shared-parent coverage when the supported lock format contains declarations or dependency edges, markers and selected group membership. Unsupported lock versions or missing root declarations yield typed partial coverage. |
| `pdm.lock` with matching `pyproject.toml` | Demonstrate shared-parent coverage from a supported lock with recorded root, group, target and dependency information. An omitted target or ambiguous package variant holds the affected path. |
| pipenv `Pipfile.lock` | Demonstrate published candidates for eligible pinned packages, preserving default and develop scope. A flat version map without dependency edges leaves parent recommendations unknown. |
| `pylock.toml` | Demonstrate published candidate and marker/group-aware inventory evidence. Provide shared-parent coverage when supported input carries dependency references and separate captured declarations establish roots. Otherwise report the missing input as a typed gap. |
| Flat pinned requirements | Demonstrate an eligible published candidate where supported. Preserve package scope and unknown directness and parent. |

Declare and test the supported input versions in user documentation. Package metadata applies to the proven public identity and release artifact. Missing or ambiguous artifact-specific metadata yields unknown when it could change the result. Use equivalent statuses with adapter-specific version normalization, comparison, stability, advisory matching and selector validation. Keep ecosystem-specific change-size semantics independent. Do not pass Python or Composer versions through the npm comparison or range helpers. Cross-ecosystem workspaces remain separate projects for candidate coverage. Candidate scope inferred from new captured declarations does not relabel original Python vulnerability findings or alter their counts.

Use existing advisory evidence from the native audit tools and configured enrichment. OSV can contribute affected/fixed ranges and aliases for captured advisories. NIST NVD contributes CVE enrichment. CISA KEV and FIRST EPSS contribute prioritization evidence. The last three do not establish a package release or dependency selector. Carry forward source requested/available state and indicate where the candidate could only be checked against a subset. Existing providers and the no-new-feed boundary still apply. An additional captured applicable advisory can disqualify a proposed version even when the original finding had a lower fixed version. Do not silently enlarge the original advisory counts or imply that enrichment searched all advisories for every release.

### D-4. Keep the detailed report evidence digest-bound

Extend `zazzles.audit.remediation/v1` additively. Keep existing per-copy assessments and exact single-action groups with their current identity and meaning. Add `edge_gaps` and `recommendations` to a project's candidate section when evaluated. An absent field in an older bundle means it was not evaluated.

| Recommendation field | Required content |
| --- | --- |
| `id`, `controller`, `scope` | Stable ID derived from project, ecosystem, controller location/root, scope and ordered proposed actions. Include the manifest and declaration that the project controls. |
| `actions`, `minimum_known`, `requires_resolution` | Ordered action list with controller installed and proposed versions or unchanged range, manifest edit indicator, required child refreshes and target constraints. A required child target is an obligation for the planner's real preview. |
| `status`, `coverage`, `eligibility`, `advisory_scope` | Availability is `candidate-found`, `none-available` or `unknown`. Path coverage is independently `complete`, `partial` or `unknown`. Release eligibility is `eligible`, `ineligible` or `unknown`. Advisory evidence is `complete-for-snapshot`, `partial` or `unknown`. Report the reason and source behind unknowns. |
| `covered`, `remaining`, `gap_ids` | Exact copy/record, advisory IDs, applicable selecting edges and reason. Distinguish entries whose coverage requires selecting a named clearing child version. Link relevant unresolved edges. Stable ordering and unique copy counts. |
| `release_evidence`, `alternatives` | Link the exact captured release inputs, engines/peers, support/deprecation where available and assessed higher options. Include reasons for unavailable registry data, bounds and uncertainty. |

`findings.json` retains its verified companion link and per-project status. Derive HTML and summary from the same validated recommendation projection. Show the controller, target, child requirements, covered and remaining locations, exact gaps and the next evidence step. The concise summary can link to the companion for each edge, but must expose the action, target and why any completeness claim is held. Separate graph-gap reasons from cache/metadata reasons. Each typed gap has one primary follow-up outcome, such as supplying the missing manifest, resolving a platform binding, acquiring eligible metadata or running a package-manager preview. Show separate counts for evidenced copies and the subset that requires named child resolutions. Complete coverage describes the known graph under the listed requirements. Even complete recommendations require independent verification of installed clearance. A saved bundle's report uses only the recorded source evidence on replay.

Record `candidate_evaluation_version` in the raw manifest whenever candidate evaluation is captured. Absence means the 08 evaluator. Use integer `2` for the new evaluator. In `restoreCopies`, select the saved evaluator before re-deriving the companion and validating its bytes, digests and coverage metadata. Keep legacy 08 replay byte-compatible, including its original scope-wide unresolved-edge behavior, with a frozen regression bundle. Use version 2 for new candidate-enabled captures. Reject unknown markers and digest-valid semantic tamper. Explicit raw-backed enrichment may publish a new version-2 companion only from sufficient verified historical inputs. When new evidence is required, expose the missing input on the refreshed assessment. Ordinary replay neither upgrades the evaluation nor rewrites the source bundle.

### D-5. Keep the search bounded and replayable

Reuse the public source policy, existing per-run registry, archive and metadata limits, and sorted evaluation of exact versions. Key normalized evidence by ecosystem, canonical registry and canonical package identity, plus release and artifact identity where applicable. Preserve compatibility for legacy npm/pnpm caches and replay bundles. Upgrade an old record's key only when the saved schema and provenance establish its registry and ecosystem. Preserve equivalent opt-in behavior across live run, external-file ingest and raw-backed enrichment. Apply the existing 500-step candidate search bound to each shared-controller evaluation and record an explicit bound outcome for a result that cannot be reached within it. Evaluate known direct candidates first in stable order so an expensive shared controller cannot consume their opportunity. Use the same coverage conclusions and raw data order for the same evidence. A missing cache entry, a provider timeout and incomplete graph evidence produce distinct actionable reasons. An exhausted bound never establishes that no candidate exists.

## 5. Implementation rules

Use the assigned worktree and one feature branch from `stage`. Use repo-relative paths in evidence, execute tests from the working tree root and follow the existing standards and [workflow](../../docs/agent-execution-discipline.md). Keep the spec, implementation and verification evidence reviewable as one deliverable. This contract does not grant a push or PR by itself.

Never run dependency changes to prove a candidate. Use synthetic graphs, recorded audit inputs, stub HTTP metadata and safe archive inventories. Compare target file digests and scope counts in regression fixtures. Stop affected assertions and record the missing proof if an input or bound makes a case unverifiable. Keep independently evidenced cases runnable.

## 6. Acceptance criteria

| ID | Pass condition | Verification |
| --- | --- | --- |
| AC-1 | A missing required edge under a separate parent leaves the published fix for a known direct npm copy visible. Report the unknown edge and retain partial project coverage. When missing path evidence may select that same child, partial coverage remains visible. A rule-out based on a proven platform/scope exclusion keeps known complete coverage intact. | `TestCandidateGapsAreLocal` |
| AC-2 | Two affected children share a controller. The current declaration sets cannot clear both. Parent patch P1 clears only the first and P2 admits both clearing versions. Recommend P2 as the minimum with both exact child versions and selectors. A fixture variant where both refreshes are admissible under the existing declarations returns the no-manifest-edit refresh. An additional case requires a controller upgrade and an intermediate refresh because both select the same pinned child. It emits both actions and all selecting edges. Removal of an inherited broad override is an explicit resolver-gated manifest operation, with unresolved coverage if the alternative cannot be evidenced. | `TestSharedParentRecommendation` |
| AC-3 | A shared copy selected by two consumers appears once, with both constraints. A second controller retaining a vulnerable copy keeps that location in remaining coverage. A wider candidate range requiring re-resolution shows that prerequisite. Ambiguous override, missing archive integrity and an unresolved earlier candidate preserve distinct unknowns. | `TestRecommendationCoverageAndMinimum`, existing archive and override test matrices |
| AC-4 | npm and pnpm produce the same outcome for equivalent graphs. One pnpm workspace or peer-context variant retaining a vulnerable copy stays visible without suppressing the independently evidenced recommendation for the other. | `TestNodeRecommendationAdapters` |
| AC-5 | A PyPI fixture with supported lock roots and Python marker binding produces a shared-parent recommendation and exact affected child coverage. A flat pinned requirements fixture emits a published candidate with parent/directness unknown. Marker/extra ambiguity, yanked versions, private identity and incompatible `Requires-Python` cannot be converted to a clearing parent claim. One fixture per supported lock format proves the minimum coverage in D-3, including shared-parent cases for uv, Poetry and PDM and the declared fallback when evidence is absent. | `TestPythonRecommendationInputs`, `TestPyPICandidateEvidence` |
| AC-6 | A Composer Symfony-shaped fixture evaluates a public parent and its locked dependencies, separating prod and dev scopes and PHP/extension requirements. An ambiguous virtual provider cannot be marked fixed. Fixture packages use fictional names. | `TestComposerRecommendationInputs`, `TestPackagistCandidateEvidence` |
| AC-7 | One offline and one recorded-input replay show the same normalized report evidence for the same snapshot. Registry stubs receive zero requests when offline or in replay. A frozen 08 graph-gap bundle replays byte-for-byte with no version marker. Version 2 replays with the localized outcome. A companion with recomputed file digests but a false coverage claim is rejected. Unknown evaluator versions fail. Legacy npm cache entries remain valid under documented eligibility rules. A mixed-source fixture uses the same canonical name in PyPI and npm with different releases and verifies they never share evidence. Run, external-file ingest and raw-backed enrich produce the same status model. Corrupt or changed companion/evidence digests fail validation. Disabling candidate assessment leaves original findings, advisory totals and exit status stable. | `TestRecommendationBundleReplay`, existing candidate CLI tests |
| AC-8 | Companion, HTML and summary agree on action, target, child requirements, unique coverage counts and remaining reason in a mixed-project fixture. Report identifies npm audit, pnpm audit, pip-audit, OSV-Scanner and Composer audit, plus npm, PyPI and Packagist release sources as applicable. OSV, NVD, CISA KEV and FIRST EPSS availability is captured where configured, with unavailable providers and incomplete evidence marked. No fixtures depend on an active public package or live website. | `TestRecommendationReportParity` |
| AC-9 | Reversed lock and metadata input order reproduces stable recommendation IDs and order. A bounded shared search leaves direct evidence intact and reports the bound. Captured ranges that reject the first fixed release keep it out of recommendations. | `TestRecommendationOrderingAndBounds` |

## 7. Test strategy

Use table-driven graph fixtures for locality and exact shared-parent coverage. Use adapter fixtures to prove production/development scope, workspace identity, marker and provider evidence, and source eligibility. Test candidate client behavior with controlled registry transports and explicit completeness markers. Run a mixed-project replay through real CLI and report code. Assertions inspect semantic output and native counts rather than presentation-only text. Keep existing 08B/08C regression tests active.

## 8. TDD and execution sequence

1. Add the failing direct-copy and unresolved-edge case in AC-1. Carry classified edges from graph indexing into the existing evaluator and replace the early exit.
2. Add failing joint-parent cases in AC-2 and AC-3. Reuse per-release evaluation in `recommendations.go` to evaluate the full controller set at one exact release. Evaluate a no-manifest-edit action first, then ascending parent versions. Keep a result for each member and compute the recommendation summary from those results.
3. Bind npm/pnpm graph fixtures to the engine, including peer-context and mixed-scope cases. Keep the report consumer behind the existing opt-in.
4. Add Python and Composer input readers and evidence providers in separate test-first changes. Share the report model and candidate loop, with ecosystem-specific constraints supplied by the adapter. Document format and source coverage.
5. Connect version-aware CLI bundle validation, frozen 08 replay, report projection and parity checks. Run the repository's Go and Markdown gates before review.

Suggested review commands from the assigned worktree root:

```bash
go test ./audit/... -count=1
go vet ./audit/...
CGO_ENABLED=0 go build ./audit/...
go run ./tools/mdlint -base "$(git merge-base origin/stage HEAD)"
```

## 9. Definition of done

- [ ] All acceptance criteria and existing Audit regression tests pass using controlled inputs.
- [ ] The documented recommendation and proof cover every supported ecosystem at its advertised level.
- [ ] Old and new bundles validate and replay with the intended source coverage and no live requests.
- [ ] A reviewer can trace the shared-parent choice, every child requirement, an unresolved edge and a still-valid independent candidate across the three report formats.
- [ ] The target tree and original advisory counts and exit semantics remain unchanged for the regression fixtures.

## 10. Open questions

The draft proposes one reviewable deliverable across the current audited ecosystems with independently verifiable implementation slices. Broader feed discovery, registry cadence, and highest supported major migration suggestions remain separate proposal work. No open technical input is required to review this contract.

## 11. Run log

Record implementation and verification per the [execution records convention](../../docs/agent-execution-discipline.md#execution-records) under ignored `.zazz/ephemeral/`. Include per-slice acceptance evidence, contract corrections, independent review and verification results.

## 12. Implementation prompt

> Implement this specification from a feature branch based on `stage`. Start with the independently valid direct candidate next to an unresolved lock edge, then prove the shared-parent recommendation across two affected children. Extend the same contract to the declared Python/PyPI and Composer/Symfony inputs. Keep fixture evidence controlled, preserve raw replay and report coverage, and leave sample applications untouched. Submit the implementation and verification evidence for independent review.

## 13. Implementation and review change log

2026-12-06 — Draft review refined Python input coverage, separated evidence statuses, and defined versioned replay and coordinated intermediate or override actions.

2026-12-21 — Owner decision: `candidate_evaluation_version` is raised at least once before each release when any output changed since the last raise, not on every output change. Evaluator 12 covers every output change made since 11. The rule is stated in [contributing](../../../docs/contributing.md#is-it-a-rule-and-which-layer).

2026-12-22 — Evaluator 13 covers the output changes of #459 (parent-led through a linked workspace member), #461 (a shared declaration's bump carries a command for every manifest; the optional saved `action.edits`) and #464 (Yarn 1 local `file:` ranges matched after Yarn's path rewrite), made after the raise to 12 and before any release.
