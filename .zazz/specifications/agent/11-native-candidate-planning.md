# Framework 11 — Native dependency candidates in reviewed remediation plans

## Deliverable and review boundary

A planner can ask a pinned project tool to resolve a bounded candidate in isolation, read Audit’s measured delta, and carry one verified patch through a reviewed phase. The implementer can replay it without rediscovering the dependency solution. Success requires accurate full-project accounting, preserved application checks, and a measured cost comparison through planning **and execution**.

This is the upper review unit in the existing `remediation-agent-sca-mvp` worktree. The stack is `audit-15-bundle-comparison` (draft PR #108 to `stage`), then `audit-16-member-lockfiles` (draft PR #109), then `audit-17-optional-peers` (draft PR #110), then `agent-12-compare-verification` ([Framework 12](12-compare-phase-verification.md), ordered below this contract because both edit the same installed skill files), then `agent-11-native-candidate-planning`, which holds this contract and is pushed without a PR. The upper branch starts at the published, tested tip of the nearest lower branch and targets it while that PR is open. If a lower PR already landed, rebase the upper branch onto the refreshed integration SHA containing the reviewed contract. If a lower unit is not delivered, the upper branch sits on the nearest one that is. Each unit has its own PR under separate delivery authority. Review and integrate bottom first.

## Required reading and checked assumptions

- [Audit comparison, public contract and handoff](../audit/15-bundle-comparison.md#public-contract) is the wire dependency. Read its [acceptance record](../audit/15-bundle-comparison.md#acceptance-record-2026-12-10) [Audit 16](../audit/16-member-lockfiles.md) and [Audit 17](../audit/17-optional-peers.md); the facts below summarize what they change here. [Framework 12](12-compare-phase-verification.md) owns ordinary phase verification with `audit compare`; build on its capture, objective and hold rules rather than restating them. [Audit adapter boundary](../../architecture/sca-design.md#adapter-boundary), [release-age settings](../audit/12-npm-release-age-settings.md), [Audit 13 counting unit](../audit/13-agent-ready-output/README.md#4-the-counting-unit), [Audit 14 merged acceptance record](https://github.com/zazzcode/zazzles/blob/acc6186a1d776ce66efeefe66bfaa8149ed7fd4c/.zazz/specifications/audit/14-workspace-members.md#8-record).
- [Runtime boundary](../../architecture/remediation-skills.md#runtime-boundary), [series contract](contract.md), [Python and Composer design](06-python-composer-closure.md), [digest-first plan contract](08-digest-first-phased-plans.md#plan-output-contract), [plan review gate](09-plan-review-gate.md), [weaknesses in touched code](10-code-weaknesses-in-touched-code.md), [dependency remediation flow](../../../docs/dependency-remediation-flow.md). Current [owner checkpoints](../../../docs/agent/checkpoints.md) and [installed run authority](../../../agent/assets/skills/zazzles-dependency-remediation/guides/run-authority.md) govern delegated decisions.
- [Part A measures and material findings](../../learnings/remediation-framework/plan-review-gate-validation-2026-12-10.md#measures), [orientation](../../docs/zazzles-agent-orientation.md#code-structure), [package structure](../../standards/code-structure.md), [skill structure](../../standards/agent-skills.md), [test evidence](../../standards/testing.md#9-evidence-expected-on-a-pr), [spec hygiene](../../standards/spec-hygiene.md), [stack rules](../../docs/using-gh-stack.md).

At design base `acc6186a`, `agent/` has installed Markdown/process/plan-lint assets, installer and offline Go tests. Its installed ecosystem guides cover npm and pnpm. Earlier spec 06 describes wider support than those assets ship. The Audit CLI already runs pip-audit for pinned requirements, OSV-Scanner for supported Python locks and Composer for PHP. The lower contract owns graph/advisory/alias matching and the distinction between copy and record. Avoid reimplementing either in a Framework adapter.

**Architecture decision.** Add one optional, first-party, standard-library Go command, `native-candidate`, under `agent/cmd/native-candidate`. Build once in a trusted Zazzles checkout with `go build -o <trusted-bin>/native-candidate ./agent/cmd/native-candidate`. Resolve that binary and the matching Audit binary from an operator-configured trusted path outside the target. The installer continues to install skills. No automatic download/build, service, package-specific programs, Go dependency for ordinary installed-skill use, or import from `audit/internal`, `scan` or provider packages. When the helper, qualified pin or isolation is unavailable, return a reason and continue the existing digest/manual route. This narrow executable is a deliberate extension of the skills-only runtime boundary. Its value is reproducible commands, immutable trial inputs and replayable patches across ecosystems.

### Audit facts this contract relies on

Synced with the implemented Audit 15, Audit 16 and Audit 17 on 2026-12-10. Where an earlier paragraph here and this list disagree, this list wins.

1. **Capture.** Bind only bundles written by `audit run --comparison-context FILE` with the same lineage, project roots, resolver and runtime declaration on both sides. A bundle without the declaration compares as legacy and earns no clear. Without the flag, Audit writes exactly what it wrote before, so the ordinary route is unaffected.
2. **Frozen feeds.** Bind the saved stdout digest of every successful detector pass on both sides to a receipt for the same corpus. A matching corpus digest with an unmatched pass leaves source coverage partial. Declare the fixture service's corpus file as `evidence_origin.feed_fixture_file`. Audit hashes it, refuses a digest mismatch as a usage error, saves only the digest as `observed.feed_fixture_sha256` and never copies the file. An upgrade clears on one of three bases, strongest first: a two-sided predicate (`+common_predicate`), the same observed fixture digest on both sides (`+frozen_source`), or, on a live feed, the owner-approved weaker `+before_predicate`. That last basis needs a changed, non-prerelease successor outside the range the baseline recorded, the same detector version and complete comparable detection on both sides, and no range reported after that covers the successor. Removal earns `route_removed` only with a complete graph of a bound pair. On the owner apps every affected copy is now decided, with zero false clears. Qualify recipes on frozen corpora, which give `+frozen_source`. Rank a `+before_predicate` clear below a frozen or two-sided clear of the same advisory, and show the basis in the work item. The guarded reasons (`detector_version_changed`, `prerelease_successor`, `predicate_changed`) stay holds.
3. **Records.** There is no `safe_replacement` basis. For a version change Audit can report any of the three supported predicate/source bases at record precision, with a captured environment: an empty runtime on both sides gives `environment_unobserved`, and an undeclared PHP platform leaves the runtime unobserved. Multi-line fix versions need the successor's own release line. Declare runtime and platform for every record candidate. An OSV-Scanner Python lock capture lacks the observed pip-audit marker environment. Keep that record upgrade held with its reason. Choose producer-generated hashed requirements audited with pip-audit for the mandatory producer-owned positive.
4. **Objectives.** A met objective that rests on a `+before_predicate` clear carries the `before_predicate_clears` reason. The work item and PR evidence must quote it. A matched successor still affected by any advisory keeps its predecessor `remaining`.
5. **Undecided cases.** A removed copy whose package reappears at a version still at risk under another parent is `ambiguous_lineage` plus `ambiguous_replacement`. A lineage conflict turns every clear into `binding_conflict`. Unknown severity under a threshold is `severity_unknown`. Disagreeing rows of a bounded target give `target_rows_disagree`. The helper carries these reasons verbatim as hold reasons and never resolves them.
6. **Bands.** Comparison bands follow Audit's ordering band (CVSS when enrichment scored it, else the tool label), the same as the digest. Rank and report by that band.
7. **Reading.** Audit publishes no planner packet. Read `audit compare --format summary` first and fetch only the rows a decision needs with `--row ID` or from the `--format jsonl` stream. Measured on seven pairs: the summary alone is a median 75.5 % smaller than two digests plus queries, and the summary plus every row is 14.7 % larger. The native index cites the comparison ID and row IDs and never inlines rows.
8. **Exits.** `audit compare` exits 0 for a computed result (including partial and inconclusive), 2 for usage or objective errors, and 3 for invalid, tampered or over-limit input or an unsupported objective schema major. A 3 fails the attempt's integrity, it is not a resolver result.
9. **Member lockfiles.** A claimed workspace member that keeps its own lockfile no longer fails its owner. The owner is audited from its own lockfile, the member lockfile is a named unaudited limit, and the run is incomplete. A candidate that writes or depends on such a member lockfile holds with `member_lockfile_unaudited`; the owner's lockfile stays eligible. npm propagation-only entries with an empty range now parse and add no record of their own.
10. **Controls.** A bundle compared with itself gives zero clears, and a format-only lock rewrite earns no clear. Use the self-compare as the unchanged-attempt check.
11. **Optional npm peers.** A peer the declaring package marks optional in `peerDependenciesMeta` and that nothing installs is an excluded edge (`optional_peer_absent`, `excluded_by: npm-optional-peer`), not a graph gap. Complete npm locks that use vite, vitest or drizzle-orm now compare with a complete graph, so a removal can earn `route_removed` and a new vulnerable install is `new`, not `baseline_incomplete`. A candidate that installs such a peer gets an ordinary edge that must be routed. The skipped-edge limit counts each missing edge once.
12. **Phase verification.** Framework 12 makes every ordinary phase prove its clears with `audit compare` under a bounded objective and keeps the dry-run copy list only as the reproduction check. A native candidate phase uses the same effect check and capture declaration; its receipt adds the candidate evidence, never a second comparison rule.

## Interface and invariants

### Request and result

- `native-candidate propose --request FILE --out NEW_DIR` reads a strict `zazzles.native.request/v1` document. `native-candidate inspect --result DIR [--candidate ID]` validates hashes and emits a compact packet. `native-candidate apply --item FILE --target DIR` accepts an approved item on its exact parent, then applies the recorded bytes. A standalone fixture client must be able to perform all three operations without an agent runtime. A request or item file carries scope and binds evidence. It cannot grant external authority.
- Request fields: objective file/digest and its bound Audit baseline side ID, local baseline bundle and input-root handles, allowed lineage/projects/lock roots/members, parent revision and preimage inventory, target Audit row or declaration IDs, requested recipe IDs, permitted changed paths/kinds, tool name/version/executable or image checksum, fixed assessment time and effective runtime/groups/platform, capture/source policy ID, isolation profile, permitted collateral, per-attempt and total resource budgets. Validate strictly before dispatch. No raw command, flag, shell fragment, arbitrary executable, repository credential, arbitrary URL or advisory prose in a recipe input. Version/range and package selector grammars are ecosystem-specific, reject path/protocol/flag/glob injection. A project config can narrow privileges only.
- Store private local artifacts under a new run-scoped directory: strict request and request digest, per-attempt manifest, tool and isolation identity, canonical argv (redacted path handles), before/after path and byte hashes, exact replayable replacement bytes or patch digest, both bundles, Audit comparison ID/algorithm and stream digest, status, reasons and citations. Include measured elapsed time, resource use, status/exit, invocation count, attempts consumed, holds and residual targets. Store stdout/stderr bounded and protected locally. Derived planning packets contain IDs, path classes, counts, timing and reason codes only, with local drill-down handles. Owner-authorized PR material uses the Audit publishable boundary. Synthetic goldens may carry readable names.
- Result schema `zazzles.native.result/v1`: request ID, ordered attempts, candidate IDs, recipe revision, changed input set, Audit references, eligible/held/inconclusive disposition, supported precision and limitations, ranked eligible IDs or empty list. Failed execution and unchanged results retain attempt records. IDs bind objective, base, recipe/tool, effective policy, exact pre/post hashes and comparison ID. Timing, host scratch paths and invocation nonce live in provenance, outside semantic IDs. Identical retained evidence gives the same candidate ID on replay or relocation. A fresh capture can change Audit side IDs through recorded times and therefore gets a new evidence-bound ID. Verify references by invoking the published Audit compare command on the bound bundles and comparing header/digests, not by trusting free-form candidate JSON. Keep Audit evidence references useful in the installed path without requiring the Zazzles source tree.
- Exit 0 for a valid result, including held, skipped and exhausted attempts. Exit 2 for invalid usage/request. Exit 3 for bad integrity, capability failure preventing a valid result, or unsafe/failed apply. Emit one bounded structured error. A missing optional recipe tool can be a held attempt. A zero process exit cannot qualify a candidate. Publish a complete result directory atomically under a new name. An identical retry verifies and reuses a complete identical result; an incomplete or conflicting result is quarantined/rejected. Concurrent attempts have distinct scratch and do not overwrite one another.

### Trusted orchestration and isolation

Use a small orchestration layer: `PlanAttempts(Request) []Attempt`, `Adapter.Prepare(Snapshot, Target) (Recipe, Hold)`, `Executor.Run(Context, Trial, Recipe) Observation`, `AuditClient.Compare(Before, After, Objective) ComparisonRef`, `Qualify(Observation, ComparisonRef, Policy) Decision`. CLI glue handles files, strict JSON and exit codes. Each adapter owns identification of authoritative inputs, supported formats, fixed argv construction, diff/policy assertions and test fixtures. The common layer owns limits, isolation, evidence integrity, ranking, carryover and app-independent status. Application-specific permissions, test commands, pins and teaching scenarios belong in the run/profile. Keep test doubles behind the same boundaries.

1. Materialize only declared, bounded regular inputs in a fresh scratch root per attempt. Recheck each component at open, reject links/traversal, devices, invalid encodings and overlapping input/output/trial roots. Hash a private copy, then seal the snapshot. Preserve the baseline checkout and whole workspace manifests, member links expressed as declarations, runtime pins, config and lockfiles. Preflight rejects executable config, lifecycle/plugin requirements or sources the isolation policy cannot represent. Audit-only evidence may still describe unsupported projects.
2. Provide one concrete enforceable executor before enabling native execution. Reference profile: locally provisioned, pinned Linux OCI image invoked through a trusted runtime with pull disabled, unprivileged UID, read-only root, all capabilities dropped, no new privileges, no host network, no runtime socket, devices, target/Git directory or writable host cache exposed. Only copied inputs and disposable trial resources accessible; export permitted regular result files through the supervisor. A fixture metadata/advisory server may run on loopback **inside that namespace** using a hashed immutable corpus. Assert enforcement with write/read/network canaries. A temp directory or cleaned environment alone cannot enable the recipe. On another host, use that verified backend or hold. No image pull or fallback to ordinary host execution.
3. Use a clean HOME, private temp/cache and explicit environment allowlist. Pin runtime, package manager, detector, registry class, registry/advisory fixture, time reference and isolation profile by digest. Reject inherited config proxies, credential helpers, Git/SSH agents, dotenv, hooks, unscoped registries, install-time builds, source packages, dynamic metadata, remote/VCS/local references and package-manager auto-fetch. Explicitly permit internal workspace references only when their complete static graph is in the sealed snapshot. Restrict subprocesses to required trusted binaries and isolate the whole process tree. No force/ignore-security controls. Validate complete diff of every trial input, unexpected filesystem outputs and policy before accepting. Keep generated cache/temp outputs in separate volumes. Disallowed or unexplained trial writes result in a hold.
4. Defaults per project/objective: one qualified bulk attempt plus at most two independent named targets, sorted highest severity first then stable Audit ID. For targeted-only families use at most two. One dry observation plus one materialization may constitute one attempt, in separate clean copies. Log native, Audit and comparison commands individually. Reference budget: 120 seconds per native command, 10 minutes total per project, 2 CPUs, 1 GiB RAM, 128 processes, 512 MiB writable scratch, 1 MiB per log stream. Validate and enforce stricter request limits. Hard stop process tree on timeout/cancel. Bound audit output with its published limits and budget. No repeat of a deterministic resolver conflict. A documented transient fixture/executor failure may retry once on a new copy within the same total attempt/time allowance.
5. Re-audit the **actual materialized bytes** through the qualified Audit CLI using the same comparison-context declaration (including the feed fixture file), observed capture conditions, all/prod passes and appropriate detector. Compare independent bundles at full scope, project objectives second. Saved/native-stub bundles in unit tests must carry the exact trial input hashes. A mismatch fails closed. Retain every alternative and conflict. An empty/format-only lock rewrite earns zero clearance.

### Frozen service and packet examples

Use documented fixture protocols for the real native runs. Serve only the enumerated package/version metadata, release dates, wheel or package hashes and audit responses from the frozen corpus. When a stock detector requires an official hostname, map it to the in-namespace fixture service and trust only the fixture CA inside that test image. Record the mapping, certificate and corpus hashes and actual served request/response digests. Reject unknown requests. Identify these results as synthetic. Never weaken production Audit registry checks to make a test pass. A stub process can exercise failure handling on a machine without the native pin, but cannot produce its qualification receipt.

The planner reads an index with one row per candidate: ID, recipe, parent, precision, true objective clears by severity, new findings, residual high/critical, changed files/edges, affected outside members, decision/reason and comparison ID. Bound the default index at 8 KiB, with total/omitted counts and candidate-ID retrieval. Omit raw outputs and Audit rows; cite row IDs that `audit compare --row` retrieves. Cite facts by ID once in the phase and reuse the same evidence references in the implementation and PR packet. At execution, read the selected item, patch and deciding checks first. Expand only on discrepancy or for independent reviewer spot checks; count every expansion.

For example, a pnpm bulk candidate clears two accounts copies but moves billing’s peer graph. A target-only candidate clears one accounts copy without outside movement. Under an accounts-only objective the index holds the bulk change and proposes the target-only patch, with a remaining route for the second copy. The discovery objective stays open. Before proposing a phase for the one-copy patch, bind a narrower objective to its actual parent, rerun compare and require the installed Framework 12 effect check to pass. The work item carries that met objective, one patch digest and the lower comparison rows. A later phase that needs the second copy starts from the first patch’s postimage and earns its own comparison. If the owner later grants the shared change, rebind the objective and test billing’s affected behavior.

## Recipe qualification matrix

A row below defines a recipe to test, not a claim of qualification. Freeze the exact binary/image hash, command vector, supported lock versions, config allowlist, expected write set and observed results in its fixture receipt. Disable an unproved version. Every prerequisite check and materialization runs inside isolation. The usual audit/manual workflow remains available for every hold.

| Family and authority | Initial recipe and positive fixture | Hold or separate decision |
| --- | --- | --- |
| npm 12.2.0, Node 24.21.0; root package-lock v2/v3 with complete workspace manifests | Observe `npm audit fix --dry-run --json --package-lock-only --ignore-scripts`; materialize `npm audit fix --package-lock-only --ignore-scripts --json` from the same clean baseline against a frozen registry. Also qualify `npm update <name> --package-lock-only --ignore-scripts` as a separate in-range targeted recipe only if it writes solely the lock. Compare a bulk result with a narrower one on the same objective. Fixture includes one nested clear plus peer/collateral movement. | Reject manifest edits, force, script activation, range/pin/major change, origin switch, unknown peer placement, unsupported lock or weakened age settings. Dry JSON is an observation. A nonzero exit reporting residual advisories requires valid structured reports, a valid diff and comparable re-audit. Resolver or audit service errors hold. [npm audit](https://docs.npmjs.com/cli/v12/commands/npm-audit/) |
| pnpm 12.23.0, Node 24.21.0; whole workspace/project document | Test `pnpm audit --fix=update --no-add-release-age-exclusions --ignore-scripts` with fixed policy and two-document project fixtures. Alternate `pnpm update <name> --lockfile-only --ignore-scripts --no-save` for an in-range target. Registry, time reference, actual effective minimum age and sorted exceptions must agree before/after. Verify all member manifests, both lock documents, boot pin and workspace YAML. | Bare `--fix` defaults to overrides. Exclude it from automatic lock-only recipes. New override needs a separate named selector trial and normal planner review. Reject age exclusions added/changed, lowered floors, changed trust/ignore settings, changed boot graph or outside-member change without scope. Withhold bulk recipe if it installs unsupported artifacts or cannot suppress hooks under this pin. [pnpm 11 behavior](https://pnpm.io/blog/releases/11.0) · [12.23.0 release-age options](https://pnpm.io/blog/releases/12.23.0) |
| Python, authoritative fully pinned handwritten requirements; pip-audit 2.10.1 | The separately installed PyPA tool offers a genuine fix route. Preview `pip-audit -r requirements.txt --no-deps --disable-pip --strict --fix --dry-run -f json`, then separately materialize the same argv without `--dry-run` on an isolated copy. Qualify a single, marker-free, explicitly listed package update in one authoritative pin file. Fixture uses synthetic frozen service responses for installed and candidate versions, includes an unfixed advisory, and admits only the named in-scope stable pin change. Prove complete installed dependency set against frozen distribution metadata and the interpreter. Re-audit the resulting pins with Audit’s requirements adapter. | No environment-wide `pip-audit --fix`. Plain `--dry-run` skips auditing. The v2.10.1 requirements fixer rewrites supplied files and can append a transitive dependency. Reject appended or collateral pins, hash loss/stale hashes, unexpected rewrite, markers or unsupported includes, unresolved transitives, implicit range widening and skipped packages. A retained intentional pin holds. Use generated-file route for managed outputs. [PyPA documentation](https://pypi.org/project/pip-audit/) · [pinned fixer source](https://github.com/pypa/pip-audit/blob/v2.10.1/pip_audit/_dependency_source/requirement.py#L170-L256) |
| Python, authoritative project locks or generated requirements | Qualify at least one producer-owned positive case: candidate pin uv 0.8.22, `uv lock --upgrade-package <name> --offline --no-build`, existing `pyproject.toml`, matching trusted wheel metadata and `uv.lock`. Check exact pin help in the fixture. For Poetry, candidate pin 2.2.1, `poetry --no-plugins update <name> --lock`; for a known requirements.in producer, bind its exact pip-tools/Python/pip versions and original safe arguments, then `pip-compile --upgrade-package <name> --generate-hashes --output-file requirements.txt requirements.in` for the hashed fixture. Compare every supported marker/platform/interpreter/group slice. Lockfile detection uses the Audit OSV-Scanner path; generated pins use the Audit requirements path. | pip-audit can seed a target for the producer. It cannot author a uv/Poetry lock or substitute direct edits to generated pins. Verify all required artifact hashes, source constraints, extras/groups and generator header/input lineage. Unqualified Poetry/pip-tools pins return unsupported. Editable, sdist/build-dependent, dynamic metadata, unknown generator, missing wheels, unsupported marker/matrix or abandoned environment coverage hold. [uv locking](https://docs.astral.sh/uv/concepts/projects/sync/#upgrading-locked-package-versions) · [Poetry update](https://python-poetry.org/docs/cli/#update) · [pip-tools](https://pip-tools.pypa.io/en/latest/) |
| PHP, composer.json and composer.lock | First qualification pin Composer 2.11.4, on a pinned PHP image with an explicit extension/platform matrix. Test `composer --no-interaction --no-plugins --no-scripts update vendor/name --no-install --minimal-changes --no-audit` for one named package on a frozen repository, then capture `composer --no-plugins --no-scripts audit --locked --format=json` through the Audit adapter’s equivalent structured passes. Show a locked safe record, preserved root constraints, unchanged platform and required/dev split. | Refuse 2.11.3 for candidate trials. Block broadened root updates, ignored platform requirements, changing replacements/providers without accounted edges, lock-hash-only refresh, abandoned/unfixed packages as clears, new repositories or installer plugins. Flags do not replace process isolation. [Composer CLI](https://getcomposer.org/doc/03-cli.md) · [2.11.4 fix](https://getcomposer.org/changelog/2.11.4) |
| Symfony with Composer | Apply the PHP adapter with a Symfony policy. Compare maintained-line evidence at fixed date, `extra.symfony.require`, all impacted components, PHP constraints and deprecation-test requirements. Positive fixture with ordinary static component requirements and no Flex dependency. | Hold a Flex-dependent resolution by default. Admission requires static proof across the **whole** allowed solution that root/component constraints enforce the same maintained line without Flex, and a trusted paired reference lock/metadata showing equivalent selected versions, recipes and platform. Without that evidence report `flex_equivalence_unknown`. Hold changed `symfony.lock`, recipes, app config, deprecation work or major line for the existing reviewed work path. Never turn on Flex or run recipes to escape a hold. [Symfony Flex](https://symfony.com/doc/current/setup.html#symfony-flex) · [upgrade and deprecation guidance](https://symfony.com/doc/current/setup/upgrade_major.html) |

**Design checks, 2026-12-10.** Installed npm 12.2.0 and pnpm 12.23.0 matched the Node pins in Audit’s `tools.go`. On a throwaway empty npm v3 fixture, fix preview exited 0 and changed no input. Materialization exited 0 and rewrote package-lock.json with zero advisories. pnpm help advertised the update/override distinction and the exclusion-suppression flag. The proposed bulk argv reached the missing-lockfile diagnostic, and the targeted offline argv created only pnpm-lock.yaml on an empty fixture. These are CLI and write-behavior probes, not clearance or policy-equivalence qualification. Audit tests pip-audit 2.10.1 and OSV-Scanner 2.7.1 for detection. The Python fix behavior above was checked against the tagged source; pip-audit, uv, Poetry and pip-compile were unavailable on the design PATH. Local Composer 2.11.3/PHP 8.6.0 exposed the update flags but predates the fix for project code loading with plugins/scripts disabled. No application trial or tool download was used.

## Selection, planning and exact apply

**Eligibility.** Bind the exact objective/baseline; require valid result and supported precision, a real objective clear, complete relevant detector coverage and an explicitly permitted clearance basis, in-range stable policy, accounted movement/edges, and adequate runtime, release age and collateral evidence. Handwritten Python pin changes can qualify only under the named pin-edit recipe and scope. A copy objective cannot use record disappearance. A record objective can use a record clear only on a `+common_predicate` or `+frozen_source` basis with a captured environment, and when the objective, full dependency set, platform, hash and scope checks are satisfied. A flat requirements file with unknown transitive effects remains useful evidence and stays held for automatic selection. A qualified frozen recipe can produce an eligible result on an authorized live source only for a copy with a guarded +before_predicate clearance. Report partial source coverage and before_predicate_clears. Return a measured live record clearance with its basis and keep that work item held under the default record policy. Require a met phase objective, zero advisory regressions including on already affected units, zero whole-project inconclusive transitions, zero defeated policy checks and zero unauthorized paths or outside-member changes. A qualified recipe is distinct from an eligible result.

Default collateral budget is zero unrelated changed resolved edges and zero changes outside the allowed member graph, including shared copies. A requester may explicitly bound named collateral moves with tests. Classify unknown collateral as inconclusive. Keep existing Audit joint groups, runtime prerequisites, intentional pins and residual routes. Only rank eligible alternatives for the **same** objective and base. Order by lexicographically greatest true clears by severity (critical down through unknown), then stronger clearance basis for the same targets (common predicate, frozen source, guarded baseline predicate), then fewest outside/other changed edges, changed manifests and changed bytes, then stable candidate ID. Preserve incomparable precision as separate choices. Never sum alternative clear counts or compose patches from sibling trials. A resolver conflict/unchanged attempt is a result, not a new reason to seek authority.

**Skill path.**

1. Intake recognizes Python and Composer alongside npm/pnpm. Intake/triage binds C1 objective, owner scope, reference revision, selection and fixture/live authority. Verify helper/Audit versions and hashes. With no matching support follow the digest-first route. Begin with the comparison summary, consult details only for affected targets, conflicts, regressions, held alternatives or reviewer challenges. Keep retrieval IDs in the phase.
2. Create one work item per smallest **independently evidenced** patch on its exact parent. Combine multiple clears from one inseparable parent/peer group in one item with citations. To split or combine a patch, rerun a named recipe on the correct parent and obtain a new comparison for each proposed unit. Use one target and its prerequisites when that achieves the objective with less collateral. Assign every unresolved high/critical or known-exploited finding a phase, explicit prerequisite or justified owner question. Show other open findings in closeout accounting. Include alternatives held, reason IDs and affected outside members, with test implications.
3. C2 records candidate ID, parent, objective, Audit result and chosen route, use-site/readiness evidence, separate test or refactor prerequisite, deciding checks and undo. Keep the existing phase order logic, target-line rules, installed self-check, plan lint and fresh independent reviewer (`ready` bound to exact plan SHA, up to three rounds). Preserve review-plan-first stop, planning-only endpoint, and the source-edit weakness section required by Framework 10. Compatibility, API use and adequate tests still require judgment. A held automatic route may become a manual reviewed plan item; never recast an inconclusive result as clearance.
4. An approved item is `zazzles.native.item/v1` with run/item and candidate IDs, approved plan/spec hashes, objective and allowed scope, expected parent tree/commit, complete preimage inventory, per-path pre/post hashes and kinds, ordered prerequisite digests, bound Audit sides/comparison, deciding tests and rollback reference. Bind to the **actual** phase parent after prerequisites. An isolated candidate may be all or part of a phase only when its complete patch is applied as one indivisible step. Review the item/spec under C3 when the installed policy requires it. Record delegated decision-maker or explicit owner decision and evidence.
5. At apply, verify scope, approval references, clean target, exact parent and every preimage before first write. Prestage new regular bytes, validate all postimages, journal original bytes locally, lock the transaction, then apply the exact path set. Roll back any partial failure. Interrupted retry completes or rolls back only after verifying each intermediate path. Refuse a conflicting edit. An already applied matching postimage with the same receipt is idempotent. Never rerun a resolver implicitly at apply. Verify resolved tree, release and policy, deciding behavior tests/build on the exact application state, and fresh whole-project Audit/compare including prod/dev and outside changes. Reconcile planned and observed results, residuals, new advisories and scope. A fixture trial, clean lock or partial checks alone cannot produce an application “verified” claim.
6. **Refresh rule.** Resolver, arguments, tool/advisory source, policy, runtime, registry/config, parent commit/inputs, scope, target, patches, order, grouped items or prerequisites that change the candidate basis invalidate carryover. Rebuild the applicable baseline audit, materialize a clean new candidate, re-audit actual bytes and compare, issue new IDs, and refresh dependent phases on their actual parents. A text-only correction can reuse verified artifacts when hashes and conditions still match, but review the new plan SHA. Newly introduced failure, out-of-scope effects or unachievable objective go through C4. Keep C5/C6 publication/review follow-up, independent PR/closeout checks and human merge. A resolver-driven replan cannot inherit old approvals for a different patch.

## Permitted upper-branch changes

| Files | Purpose |
| --- | --- |
| New `agent/cmd/native-candidate/main.go`, `agent/internal/nativecandidate/*.go`, focused adapter/executor subpackages there and tests, `agent/schema/zazzles.native.*.v1.schema.json` | Typed CLI, input/output validation, isolation and adapters, exact apply and compatibility checks. Use stdlib. |
| New `agent/testdata/native-candidate/**`, related assertions in `agent/{assets,plan_contract}_test.go` and `agent/install/install_test.go` | Fixture corpus, refusal and replay oracles, installer-to-plan smoke, leakage, paired packets. Consume lower fixtures read-only. |
| `agent/assets/skills/zazzles-dependency-remediation/{SKILL.md,process/0[1-9]-*.md,ecosystems/{npm,pnpm,python,composer}.md,guides/{native-candidates,audit-digest,phase-writing,gate-evidence}.md,templates/{plan,plan-phase}.md,scripts/plan-lint.sh}` | Add on-demand router/card, candidate receipt/phase fields and evidence checks. Create the missing Python/Composer cards. Keep existing no-helper plans valid. |
| `agent/assets/skills/zazzles-{remediation-plan-review,spec-builder,spec-driven,pr-builder,pr-review}/` existing entry points/templates affected by candidate phases only, `agent/README.md`, `agent/VERSION`, `docs/agent/{README,installing,running-a-remediation}.md`, `.zazz/architecture/remediation-skills.md`, this spec and series index | Carry evidence by reference through review/apply/PR, document trusted local tool setup and manual fallback. |

Audit fixes belong on the lower layer before merge or in a separately reviewed Audit change after merge. No application changes other than synthetic test fixtures, alterations to the owner's authority model, remote installation, CI deployment service or decision-model integration.

## Acceptance and fixtures

All fixtures use invented package data, frozen releases/advisories, exact file hashes, explicit expected changed paths and an independent hand-written outcome ledger. Distinguish `stub-tested`, `pin-qualified` and `unsupported` in evidence. Only an actual pinned tool in the enforced backend plus a comparable Audit result enables a recipe. Unit tests with fake executables may run on every host.

| Named test | Fixture and oracle |
| --- | --- |
| `TestCandidateAuditContract` | Build consumer against the handoff, replay lower exact, record, ambiguous, partial-source and outside-member fixtures. Corrupt side ID, pointer, row digest or schema major fails closed. A matching corpus digest with an unmatched saved detector pass leaves source coverage partial. A frozen-corpus upgrade clears with `+frozen_source`; the same upgrade on a live feed clears with `+before_predicate`, ranks below it and is shown as weaker. A prerelease successor, a detector version change or a contradicting after range holds. `binding_conflict`, `ambiguous_replacement`, `environment_unobserved`, `severity_unknown` and a member-lockfile limit each hold with that reason. No Audit Go imports, private-reader clone or provider call. |
| `TestCandidateIsolation` | Sentinel outside trial, linked input/output, hostile config or plugin, alternate source, ambient env secret, disallowed writes, private cache/registry, hook canary, timeout, child cleanup, resource limit and backend unavailable. Enforce read/write and egress boundaries. After every attempt the baseline and canaries have identical hashes. |
| `TestNativeNodeRecipes` | Frozen npm nested clear/format-only/dry-only/force-required and pnpm two-document workspace shared/exclusive, annotated peer variation, named existing release-age exclusion, automatic exclusion and YAML/manifest writes. Use real pins with local registry/advisory fixtures for each enabled route. Test narrower targeted result after collateral bulk result, highest-severity residual and a conflict. Never count a projection or shared fix twice. |
| `TestNativePythonRecipes` | Hand-maintained simple pin with pip-audit preview, isolated actual fix and independently audited result. A skipped dependency, appended transitive pin, unsupported environment-wide fix, stale hash or generated-output direct fix holds. Match a producer-owned positive lock or hashed requirements fixture, with preserved complete matrix. Test uv, Poetry, generated requirements detection and unknown generator/marker/editable/build-dependent holds. Frozen package metadata proves or disproves complete dependency closure. |
| `TestNativeComposerPolicy` | Synthetic named partial update, separate dev finding, unchanged PHP/extension constraints; altered platform, broadened root deps, provider ambiguity, plugin and unpatched tool holds. Include one Symfony line-constrained fixture and one Flex-dependent fixture whose disabled-plugin resolution differs. No automatic major/recipe change. |
| `TestCandidateBudgetAndReplay` | Deterministic order/tie, exhausted budget, timeout, no eligible route, independent targeted retry, same ID on replay of the same retained bundles, fresh capture provenance, partial result and concurrent publication. Result records each attempt, bounded logs and no secret leak. Stable semantic output across relocated copies of identical retained evidence. |
| `TestCandidateExactApply` | Synthetic target, full plan/spec receipts, exact patch/retry, partial-write injection and recovery, stale manifest/parent, changed policy/tool, reordered prerequisite, two candidates sharing a base. No partial dirty state on recoverable failure and no double credit. Changed resolver triggers new evidence and review. |
| `TestInstalledCandidatePlanning` | Install skills in fresh **synthetic** target. Use only installed entry points with a scripted evidence reader. Check C1–C6, grouped patches, residual high, selective row retrieval, exact source-edit weakness section, independent review/ready SHA, stale SHA refusal, authorized scope vs hold, manual route with no helper. Run plan-lint on good/bad phase sets. Exercise a fixture apply/build/deciding-test/re-audit and negative regression through closeout and local PR-body review. Never simulate an independent human/agent verdict as an observed review. |

### Paired measures and promotion

Pair current digest-first and native-assisted workflows on identical parent bytes, policy, objective, evidence date, release and advisory corpus, pins, test/behavior oracles, and full/selected scopes. Include npm, pnpm workspace, Python and Composer, Flex hold and at least one unchanged/noisy case. Predeclare the expected advisory transitions, unique units, affected outsiders, allowable movements and deciding tests. Use matched opportunities: where both arms can achieve the objective, measure both, and record holds/failures in both denominators.

Record one row per fixture × arm × stage (resolve, plan, independent review, revision, apply/verify, PR review). Include true/false/missed clears, new or missed regressions by scope/severity/precision, ambiguous/remaining, manifest and edge movement, changed pins/policy and outside members, deciding-test outcome, expected versus actual collateral, attempts, elapsed time, review rounds/findings and rework category. Record actual inputs **and** outputs including retrieved detail and retries per planner, reviewer and implementer, cached tokens where available, tool elapsed time and packet/log bytes. Keep measured tokens separate from fixed-tokenizer estimates (name/version) or UTF-8 bytes. A deterministic trace of what a scripted reader consumed is a packet proxy. Unrun agent/PR review, monetary cost, CI or live verification stays unmeasured. Historical 154/176-minute plans and their token totals are motivation, never paired control data.

Require zero false clears, zero hidden known regressions or policy bypasses, no loss of true positive closure in supported fixtures, and no undisclosed collateral. Report within-pair differences and median input with dispersion and sample count. Test the 30% median planning-input reduction hypothesis, and compare total planning + review + implementation input/time to detect cost shifting. Missing the target is a recorded finding. Keep recipes opt-in if savings or quality gates lack evidence; do not manufacture measured savings or silently narrow the corpus.

## Implementation plan and gates

1. **Preflight and consumer test.** Verify current worktree, shared Git directory, clean index/status including untracked inputs and durable disposition of both specs/proposal. Preserve completed branches and ignored scratch. Require a refreshed verified `origin/stage` with Audit 14, plus the lower branch's actual published artifacts/reproducer. Record exact lower tip/merge, compatibility hashes and binary identity. On an open lower draft branch from its verified tip; after merge verify semantic/hash equivalence on refreshed integration even after squash. Use Audit 15's recorded custody manifest and stash object ID if the drafts were untracked. Verify the upper spec digest before restoring it on its own branch. Restore the parked proposal to its original untracked path after the last clean branch transition, verify its digest and retain the backup. With an unresolved dirty checkout, missing essential handoff, or unknown parent, do not switch refs. Start with failing `TestCandidateAuditContract` using **the actual lower CLI** and frozen positive/negative output.
2. **Contracts and isolation.** Land strict request/result/item codecs, typed interfaces, stub executor/Audit process seam and negative isolation tests. Implement the reference backend, output validation, budgets and crash-safe result publication. Pin or reject tools before invoking them. Record receipts for real and fake runs separately. Continue independent code/tests if a specific image or tool is missing; keep its native qualification visibly pending.
3. **npm then pnpm.** Use per-pin neutral fixtures to qualify observation, materialization, policy preservation, full coverage and exact apply. Complete a comparison-to-work-item round trip before adding another family. On bulk side effects, test the targeted recipe in a fresh trial. If an adapter cannot meet isolation or scope, hold that recipe and exercise the documented manual fallback.
4. **Python, Composer and Symfony.** Implement and run the pip-audit requirements route, at least one producer-owned Python positive, one patched Composer positive and the explicit Flex hold. Extra producer/format variants need checked flags and equivalent fixtures to become enabled. Missing offline toolchain is a qualification blocker for that positive, never permission to download software or run an unpatched Composer. Finish available policy, parser-boundary and negative tests while waiting for offline provision.
5. **Installed workflow and carryover.** Wire intake/triage/plan/review/spec/apply/verify/closeout through lazy cards, plan references and exact-item checks. Preserve the fallback. Prove replay and refusal on stale parent, comparison, artifacts and approval. Exercise installed assets and installer update/verify with a synthetic target.
6. **Paired evaluation and review.** Run above matrix, review all negative classifications and golden changes, record skipped dimensions. Use repo-declared toolchain, changed-Go formatting, `go test -race ./agent/... -count=1`, `go vet ./agent/...`, `go build ./agent/...`, installed asset lint `go run ./tools/mdlint -all agent/assets`, diff Markdown lint, and the checked-in installer/plan-lint tests. Verify parent-to-head diff contains only this upper layer. A lower correction invalidates its consumer receipt: restack locally, replay contract and affected cases. Verify actual post-merge base and upper-only diff before any authorized retarget or sync that can push.

Use the Framework section of `.zazz/ephemeral/native-remediation-stack-run.md`. Append base/head, tools/hashes, standards check, red/green commands, receipts, deviations, failed attempts, approvals, review findings and outstanding evidence. On recovery read the spec, log and diff; rerun the last relevant checkpoint. One implementer owns this layer. Continue local authorized work through all recoverable failures. Early hard blockers are loss of unrelated work, unavailable/incompatible published Audit contract or a material change to scope/authority. A missing offline pin/backend leaves the specific native qualification pending while other acceptance work continues. An unsupported target in the negative matrix is a passing hold. Separate implementation completion, native qualification, promotion and owner integration in the report.

## Definition of done and owner authority

- [ ] All required names in the acceptance table pass, including real pinned offline npm/pnpm materializations, pip-audit pin-file and producer-owned Python positive, patched Composer positive, and a Flex hold. Hashes, commands, coverage/precision and limitations are recorded. Required real-pin cases that ran only as stubs remain pending.
- [ ] A fresh installed skill set can consume the public Audit contract, plan a smaller evidenced item, carry its exact patch into a verified synthetic result and surface out-of-scope regressions on review. No cross-module matching, implicit network access or silent widening of owner scope.
- [ ] Paired evidence, technical checks and publishable/redacted local review packet pass. Each enabled recipe has its own qualification receipt. Ordinary users without the helper keep their existing path. Report missed metrics, unresolved validations, and a branch handoff.
- [ ] A separately granted delivery uses a draft upper PR with the correct base. Human review and merge remain separate. No fresh application clone, registry access, keyed audit, paid call, application candidate trial or delivery PR is implied by implementation or fixture qualification.

**Tradeoffs against the proposal.** A real PyPA pin-file fix is in scope because the tagged fixer supports that input. Generated pins still go through their producer. First qualify one producer-owned Python route; a documented unsupported Poetry or pip-tools recipe is an explicit outcome, not an enabled adapter. The patched Composer pin requires fresh qualification. The optional model experiment remains outside both deliveries until real competing candidate choices and a held-out evaluation exist.

**Owner choices.** The requested offline implementation needs no per-ecosystem sign-off or routine checkpoint confirmation. This contract recommends one trusted helper and an opt-in qualified recipe set. Changing that to automatic live resolution, enabling plugins/builds or relaxing scope or evidence precision materially changes authority. Request a specific grant for an unavailable tool/image acquisition only if offline provision cannot satisfy a required positive. The future Part B request must name public/key source and revision, delivery repository, authorized accounts/shared-copy scope and intentional pins, fresh clones, candidate tool/registry and key use, budgets, test facilities and permitted branches/draft PRs including any Zazzles records PR. Audit 14's grant was exhausted. **Owner decision (2026-12-10):** a live-feed upgrade outside the baseline's recorded range clears on the separate, weaker `+before_predicate` basis; see the Audit 15 change log. Review-plan-first, explicit exceptions and publication remain governed by the owner's actual start request.

## Implementation prompt

```text
Implement only .zazz/specifications/agent/11-native-candidate-planning.md in the existing remediation-agent-sca-mvp worktree. This is the upper layer of the Audit 15, Audit 16, Audit 17, Framework 12, Agent 11 stack. Load AGENTS.md, orientation, spec-driven, gh-stack, doc-check and matched standards. Verify physical path, common Git dir, branch, clean status (including untracked), worktree list, refreshed stage and each lower branch's published tip and handoff. This contract is committed on the pushed agent-11-native-candidate-planning branch; verify that commit and that the branch sits on the implemented, reviewed agent-12-compare-verification tip (or the integration SHA if lower units merged); rebase onto it if not. Preserve completed branches, the custody stash and all local inputs, and return the parked proposal as recorded in the run log. Never create another checkout.
Read "Audit facts this contract relies on" before any code: bind only bundles captured with --comparison-context, declare the frozen corpus as feed_fixture_file, treat every inconclusive comparison as a hold, reuse Framework 12's phase effect check and capture declaration, rank +before_predicate clears below frozen or two-sided ones and quote before_predicate_clears when an objective rests on them, and read the comparison summary before fetching rows by ID.
Use the Framework section of .zazz/ephemeral/native-remediation-stack-run.md. Read the entire contract and prove the real Audit CLI/fixtures first. Build one stdlib Go helper, qualified adapters and an enforceable isolation backend, then connect the installed skills. Qualify npm and pnpm first, then pip-audit on authoritative pins, a Python generator, Composer and the Symfony hold. A stub proves routing only. Continue on other cases if an offline dependency is missing, recording the precise outstanding qualification. Never fetch a missing tool implicitly. Test the exact patch through plan review, synthetic apply, re-audit and PR evidence, and reject stale or widened changes. Run the named matrix, scoped repo checks and paired planning/review/execution measures. Label bytes or tokenizer estimates as proxies. Record failures and fixes, and give the exact upper-only diff, validation record and unresolved authority decisions at handoff. Keep the run offline and local absent a separate grant. Do not merge, push to integration, run Part B or open delivery PRs under this prompt.
```

## Implementation and review change log

2026-12-10 — Initial upper contract. Added an explicit PyPA pip-audit requirements recipe and qualification boundary. Pin-file writes, generator-owned lock changes and installed-environment changes have separate evidence requirements.

2026-12-10 — Synced with the implemented Audit 15 and Audit 16. Added the Audit facts list (capture, frozen feeds, record bases, undecided reasons, ordering bands, summary-first reading, exits, member lockfiles, controls), required the comparison-context declaration and feed fixture on every re-audit, limited record clears to the two implemented bases, extended `TestCandidateAuditContract` with the hold reasons, recorded the pending live-feed one-sided-predicate decision, and updated the stack, branch setup and implementation prompt. The verbatim custody copy is the previous commit.

2026-12-10 — Synced with the owner's live-feed decision in Audit 15: added the `+before_predicate` basis, its guards and objective reason to the Audit facts, the contract test and the prompt.

2026-12-10 — Synced with Audit 17 and Framework 12. Added facts 11 (uninstalled optional npm peers are excluded edges, so complete npm locks compare complete) and 12 (Framework 12 owns ordinary phase verification; a candidate phase reuses its effect check). Restacked the branch onto `agent-12-compare-verification`, which this contract now builds on, and updated the stack text and implementation prompt.


2026-12-11 — Resolved the fresh contract review. Audit 17 qualifies real Composer 2.11.4
bound capture; native candidate execution still needs isolation and its own receipt.
The contract binds successful detector responses to its frozen corpus, distinguishes
fresh captures from replay, and gives a narrower phase a met actual-parent objective.
It specifies record holds and live-copy precedence, the observed Python marker constraint,
the producer-owned requirements path and the installed known-exploited routing rule.

### Implementation checkpoint, 2026-12-11

[Draft PR #113](https://github.com/zazzcode/zazzles/pull/113) contains a partial implementation.
The public Audit CLI consumer reproduced unchanged, cleared-with-regression and feed-omission
outcomes. A local unprivileged OCI canary checked write and network boundaries and exposed
an output-budget bypass, which has a passing regression check. Recorded tests also cover
strict request decoding, bounded deterministic ordering, input preimages and capture binding.
No recipe has a pin qualification. The promotion and definition-of-done checks remain open.

The cached neutral Node image reported Node 24.23.0 and npm 11.21.3. The npm/pnpm positives
require Node 24.21.0, npm 12.2.0 and pnpm 12.23.0 in isolation with frozen metadata.
Python requires a matching isolated interpreter and wheel corpus, pip-audit 2.10.1 and a
qualified producer for the lock or generated-pin case. The Composer 2.11.4 PHAR passed
Audit’s bound detector qualification. The native PHP update still requires a pinned PHP
and extension image, a frozen repository, a named update and a comparison of actual output.

**Lessons for remediation.** Keep the standalone install model of an independently locked
workspace member separate. Tie phase credit to observed locks and deciding tests. The
historical Board phase went from 45 to 34 affected copies and cleared 53 advisory targets.
Scope coverage and a fixed assessment time matter when comparing plans. The refreshed
sample gallery gained one projected clear for Symfony, while Juice Shop now holds an
additional nested copy at the root. Compare implementation effort and residuals only
after a matched new run. The hypothesized 30% input saving remains unmeasured.

The CLI now validates proposals and inspects held results. A proposal self-compares the
captured baseline with the real Audit CLI, checks the parent and preimages, and retrieves
each requested advisory row to bind its package, project and severity. An unrelated package
paired with a valid row ID and a changed preimage on retry are both rejected. The current
result schema covers held attempts; eligible result records and exact writes remain pending.
The item codec checks the internal consistency of proposed changes and review references.
A well-formed item alone confers no authority to modify a target.

The first correctness review identified five issues in the partial implementation. Proposal
now rejects target-controlled Audit executables and linked output directories, verifies
selected project writes, objective members and captured groups, and preserves inconclusive
results from a valid Audit comparison. It retains the approved objective and manifest-bound
baseline files privately. Inspection reruns Audit from those files and verifies the original
comparison reference. Tests exercise relocation, missing or substituted evidence, and a real
lower-CLI self-comparison with conflicting advisory aliases. Registry and detector access
are unnecessary for inspection.

Private preparation manifests now record the considered npm, pnpm, pip-audit, uv, Poetry
and Composer argument vectors with `executed: false`. The Node tests check targeted and bulk
flags; Python controls reject a direct pin fix on a producer lock and hold an unqualified
pip-tools chain. Composer tests reject the older pin and flag-shaped target. These are
command construction checks. Frozen resolver behavior and PHP/Symfony policy qualifications
remain pending.

The second review found five correctness and publication issues and one redundant lookup.
The request now accepts Python detector-qualified source scopes, binds the captured
assessment instant and rejects duplicate row IDs. A mixed ecosystem capture binds the
selected project's sealed inventory while Audit continues to compare the complete bundle.
Current results identify and hash their private attempt manifest. The original publisher
returns the verified result after its successful rename. A retry verifies the persisted
winner. Tests cover a real offline Audit Python requirements capture with a fixture
detector, a missing manifest, a legacy result, and the exact replay count on publication
and retry. These checks exercise held proposals. The positive resolver matrix, eligible
items, exact application and paired evaluation remain pending.

### Offline resume acceptance record, 2026-12-11

Draft #113 began above Framework 12 tip `bda3327d376f2f74f63a7cdbc7ee780a719659e6`.
When #111 merged, GitHub retargeted #113 to `stage`. Integration commit
`b0c5de57a6fca246d859612443e4d7b751758ce8` contains identical Agent and Audit trees.
The run checked the integrated batching and effect behavior before restacking.
The assigned checkout, custody object and local proposal were preserved. The Audit CLI
was built from the stacked source. Local receipts carry its SHA-256 and the tool,
image, flag and fixture inventory.

| Suite | Offline oracle and observed coverage | Pending |
| --- | --- | --- |
| `TestCandidateAuditContract` | Real CLI with fixture detector responses. An unchanged nested copy stays open. A met objective with an unrelated regression retains the regression. Feed omission stays inconclusive. Two-sided frozen receipts give a frozen copy clear. Omitting a distinct production-pass receipt leaves source coverage partial. The live-basis control reports the weaker basis. Replay refuses a rewritten parent, requested side or selector even when the result and manifest hashes agree with the rewritten request. | Full public CLI controls for ambiguous replacement, unknown severity, prerelease and detector drift, and member-lockfile holds. |
| `TestCandidateIsolation` | Local Linux arm64 OCI canary and stub input/export checks. The unprivileged trial has a read-only root, only loopback networking, no host sentinel or ambient test variable, and bounded output. A deadline or log overflow stops the whole trial and cleanup removes it. Linked input paths and unauthorized output files fail. | Recipe-specific config, hook and private registry canaries on each qualified image. |
| `TestNativeNodeRecipes` | Stub-tested argv and version refusal. The offline npm detector fixture exercises observed copy movement and source precision. | Pinned v2/v3 npm materialization, pnpm workspace document and peer/age policy matrix, bulk versus independent named trial, collateral and no double counting. |
| `TestNativePythonRecipes` | Stub-tested arguments, producer-owned lock refusal and unqualified producer hold. The real Audit CLI consumes a synthetic requirements detector response. | Named pip-audit pin-file fix, skipped and appended pins, marker/hash matrix, generated hashed requirements and independent producer-retention proof. uv and Poetry have no qualification. |
| `TestNativeComposerPolicy` | Stub-tested patched named argv, refusal of 2.11.3 and bad selector. Audit 17's retained PHAR receipt covers locked detection. | Isolated named update and independent locked re-audit with stable platform and dev split, static Symfony positive and executable Flex-dependent fixture hold. |
| `TestCandidateBudgetAndReplay` | Stub-tested deterministic scheduling, concurrent result publication, conflict and incomplete-result refusal. Real Audit evidence replays on relocation, including the legacy held format. | Actual resolver conflict, unchanged, retry and per-attempt usage receipts. |
| `TestCandidateExactApply` | Receipt preflight rejects stale plan, spec, approval, objective, rollback and prerequisite bytes, including linked files. Valid matching artifacts still receive `qualified_item_unavailable`. Refusals leave the synthetic target intact. | Candidate and approval semantics, ordered prerequisites, exact parent/tree, staged writes, transactional rollback, crash recovery and idempotent/concurrent apply. |
| `TestInstalledCandidatePlanning` | Real installation and manifest verification confirm the guide and manual path. A synthetic committed target runs the documented commands through both built executables, publishes zero native invocations and replays a byte-identical held index. | A real reviewed candidate carried through C1–C6, exact write, behavior tests, re-audit and local PR review. |

| Missing offline provision | Qualification it blocks |
| --- | --- |
| A pinned Linux Node 24.21.0 image containing npm 12.2.0 and pnpm 12.23.0, plus a frozen npm/pnpm package metadata, archive, release-date and advisory corpus with per-pass receipts. The local canary is Linux arm64 with Node 24.23.0 and npm 11.21.3 and has no pnpm. | npm lock v2/v3 and pnpm workspace, peer and release-age positives, bulk/targeted comparison and the first eligible-item round trip. |
| A pinned Linux Python 3.12 patch image and platform, pip-audit 2.10.1, complete trusted wheels and dependency metadata, frozen advisories, plus the fixture's pinned pip-tools/Python/pip chain and original generation argv. | Handwritten requirements fix and producer-generated hashed requirements. Lock-only evidence with no observed interpreter remains held. uv 0.8.22 and Poetry 2.2.1 require separate receipts. |
| A pinned Linux PHP image and extension/platform matrix with a frozen Composer repository, package metadata and pass receipts for a named update and locked re-audit. Composer 2.11.4 PHAR is already available. | Composer native candidate qualification and both real Symfony paths. |

The resulting CLI still issues held proposals. The checkout has no eligible positive for an
installed exact apply or a matched native-versus-digest evaluation. Sample size for completed
promotion pairs is zero. Planning inputs, dispersion, implementation effort, retries and total
time for such pairs remain unmeasured. The 30% median planning-input hypothesis remains open.

**Change log.** Replay now rebinds the request to the retained parent, baseline side and requested
advisory rows. Apply validates item and local receipt bytes before it reports an unavailable
qualified item. The OCI backend stops an interrupted resource-bounded trial before reuse.
Installed intake routes opted-in native holds through the digest-first planning path.
Standalone inspection uses the retained request deadline for summary and row replay.

The [architecture](../../architecture/remediation-skills.md#optional-native-candidate-helper)
documents the installed skills and helper boundary. The
[user workflow](../../../docs/agent/running-a-remediation.md#optional-native-planning-evidence)
shows setup, proposal, inspection, hold routing and the handoff to Code Scan.

### Provisioned offline verification, 2026-12-11

The owner authorized acquisition of the required pins. Provisioning used the
official Node release archives, npm package integrity metadata, immutable
linux/arm64 Python and PHP images, and hash-checked binary PyPI wheels.
The PHP fixture uses the verified 2.11.4 PHAR. After acquisition the fixture
images build with networking disabled, and the trials run with pull disabled,
an unprivileged user, a read-only root and no external network. No application
checkout or credential supplied the fixture inputs.

| Fixture | Observed outcome | Remaining coverage |
| --- | --- | --- |
| npm 12.2.0 and Node 24.21.0 | Real lock-only preview, bulk changes on v2 and v3, and independent targeted update on v3. Both v3 routes reached the same bytes. Independent frozen all/prod captures show one copy clear, one retained critical dev finding and zero new or inconclusive transitions. | Nested, wider collateral, force-required and conflicting cases. |
| pnpm 12.23.0 and Node 24.21.0 | Named update on a two-document workspace lock. The boot document and release-age policy are byte-identical, and a separate dev finding remains open. The peer fixture changes the annotated peer snapshot as expected. Repeated detector passes on the sealed peer case produced different raw bytes, so the peer case stays held. The bulk probe installed packages into the project and failed the lock-only policy. | Stable, frozen pass binding for the annotated peer graph and the outside-member matrix. |
| Python 3.12.12 and pip-audit 2.10.1 | Real handwritten preview and fix, and a producer-owned hashed requirements fix using pip 25.3 and pip-tools 7.5.2. Both retained saved Audit comparisons verify record precision and frozen-source evidence. The generated fixture uses `pins.in`. The name `requirements.in` was discovered as a second, unpinned Audit input and produced incomplete coverage. | Full generated/marker/hash refusal matrix. uv and Poetry remain opt-in pending their own receipts. |
| PHP 8.6.0 and Composer 2.11.4 | Real named partial update and static Symfony 7.4 update. Independent locked all/prod re-audits show one frozen record clear, one remaining dev advisory and no new or inconclusive transitions. Manifest, PHP/extension constraints and dev versions are preserved. The guarded apply path holds Flex-declared and Flex-locked inputs. | Full Symfony Flex disabled-plugin fixture and provider/platform negative matrices. |
| Reviewed exact apply | The public CLI applied a real npm v3 postimage on a fresh synthetic Git parent and verified the matching repeat. Tests cover rollback after the first write, child-process termination and recovery, concurrent callers, conflicting edits and sibling items. The correctness review added independent execution receipt trust, refusal of Git filters and hidden index entries, and retirement of restored journals. | Automated eligible issuance and ranking, installed C1–C6 application closeout, and paired planning/review/apply measurement. |

The automatic proposal path still publishes held attempts. The reviewed apply path
requires separate trusted SHA-256 anchors for isolation execution and the approved
item. Promotion remains pending. The owner-requested VCX comparison follows
Framework 11 acceptance.

The standards review added explicit zero movement checks for exact apply and
recovery tests for a conflict discovered after the first write. Reprovision the
three fixture images and the matched npm Git parent from pinned inputs with the
fixture builder. The pnpm peer probe saves same-state repeat passes. It retains
a qualification hold when a repeat fails to reproduce the previously observed
raw response drift.

[Qualification fixture layout](../../../agent/testdata/native-candidate/README.md) ·
[Exact apply architecture](../../architecture/remediation-skills.md#optional-native-candidate-helper)

### Retained issuance and installed effect verification, 2026-12-11

Proposal accepts a retained trial manifest independently pinned by the operator.
It verifies exact preimages, materialized postimages, the frozen Audit pair and
the deciding policy and movement rows. It preserves a failed resolver attempt
while evaluating an independently materialized sibling. Inspection verifies the
same result and exposes only the selected candidate's private receipt handles.
The npm v3 fixture exercises distinct bulk and targeted attempts that reached
identical bytes, a stable rank tie, relocation, downgrade and tamper rejection,
and exact apply of the issued targeted candidate.

The fresh npm checkout has its installed skills committed at the fixture parent.
After exact apply, the test transfers the actual patched bytes to the isolated
image, verifies fresh installation and the expected production and residual
development package versions, and captures a new Audit. The installed Framework
12 verifier accepts the bounded effect and whole-project check and refuses the
unpatched control. This is installed post-apply verification from a controlled
test approval. A separate independent C2 exercise reached the three-round cap
with a material shell precondition finding. A failed parent test inside an AND
list can leave a prior empty status value in scope and print a passing line.
That run stopped at C2 without independent C3 approval or C5/C6 closeout.

The pinned Composer trial demonstrates Flex-dependent divergence with plugins
disabled. A static named update stays on Symfony 7.4. The Flex fixture's weaker
root declaration permits Symfony 8.0.0 when the disabled plugin cannot enforce
`extra.symfony.require`. The helper reports `flex_equivalence_unknown`.

The comparison requires whole-owner member scope until selective/shared movement
can be attributed independently. When the caller supplies no trusted trial
manifest, proposal keeps the digest-first hold. The helper consumes supervisor
output. Automatic native dispatch from a bare request still requires that
supervisor to be connected for the chosen pin and source.

In a scripted packet probe on seven matched frozen positives, the digest plus
one baseline row had a median input of 3,276 bytes and the comparison summary
plus its deciding row had a median of 4,793 bytes. The median within-pair
reduction was −43.0% (range −49.7% to 1.6%). This probe uses saved Audit evidence
and excludes independent review, plan revision, operator input, and application
CI. It does not establish the promotion target. Keep the native path opt-in.

### Fresh installed review and isolated fixture dispatch, 2026-12-11

A fresh synthetic cycle rejects the wrong parent even when the caller starts
with an empty status variable. Independent C2 approved plan SHA-256
`ec4b913577651c3da145cb27abce63135457f2b9c9ad1afbea16b532f05e9fcf`.
Independent C3 approved specification SHA-256
`a0145c8ccb384e46729908b503fc6161e2a8f23f9212fb7bd3a300f81d3ccc16`.
The explicit synthetic approval bound both. The helper installed only the
approved lockfile bytes. The isolated npm install resolved the targeted
production copy to 1.0.1 and preserved the development copy at 1.0.0.
A new frozen Audit reported one exact production clear, one known critical
development residual, zero new findings and zero inconclusive transitions.
The unchanged control stayed open. C4 corrected a receipt readback field
after verification. The approved text, exact patch and two deciding results
kept their identities. Independent C5 and C6 passed for the local draft
packet and closeout. The packet assigns the development residual to the
fixture owner when a clearing release becomes available. Runtime, service,
image and OS package coverage is unknown.

The optional public proposal can now supervise an explicitly pinned local
npm 12.2.0 fixture image on a matching clean SHA-1 Git parent. It confirms the
original Git tree and sealed inputs, matches their bytes to the frozen
fixture and launches each attempt in its own isolated container. It records
a held attempt for a rejected write set and evaluates the other attempt
independently. The retained manifest and the public Audit comparisons support
replay and candidate inspection. Other pins and project layouts continue
through independently retained trials or digest-first planning.

A digest-first control repeated the single npm fix on the same synthetic
parent with the same image, corpus and objective. It materialized an identical
lockfile. A separate installation and fresh Audit gave the same exact
production clear, known development residual and zero new or inconclusive
findings. The production threshold passed in both arms. The earlier
seven-pair planning-input proxy missed the 30% hypothesis. Independent
review, revision, PR review, elapsed end-to-end time and token use are
unmeasured for the paired workflow. Keep candidate planning opt-in.
