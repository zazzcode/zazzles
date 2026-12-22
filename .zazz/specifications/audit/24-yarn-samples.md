# Dependency Audit 24: Yarn sample applications, Berry and v1 with workspaces — Deliverable Specification

**Worktree / branch:** `audit-reports-refined`; slice 1 (specification, build, capture, publish) on
`audit-yarn-samples`; slice 2 (Agent runs) deferred, see
[§3](#3-scope-and-review-shape)
**Feature:** Dependency Audit sample gallery (`docs/samples/dependency-audit/`, its gallery tests)
and the Agent's first end-to-end Yarn remediation
**Milestone:** [Dependency Audit series](README.md), specification 24; issue #407
**Deliverable:** two public Yarn sample applications with recorded ground truth, an all-scope Audit
run of each published in the gallery, and an Agent run on each that reaches `finish` (deferred,
[§3](#3-scope-and-review-shape))
**Deliverable Owner:** zazzles owner
**Delivery topology:** slice 1's PR (#467, merged); slice 2's PR is deferred
**Integration branch:** `stage`
**Merge policy:** PR review required. Agents commit and push feature branches only
**Drafted:** 2026-12-21, from #407, [06](06-yarn.md), [22](22-yarn-commands.md) and
[23](23-yarn-local-deps.md)
**App choice:** confirmed by the owner on 2026-12-21: option A, build our own
([D-1](#d-1--build-two-zazzcode-sample-repositories-owner-2026-12-21); [§13](#13-implementation-and-review-change-log))
**Run log:** `.zazz/ephemeral/audit-yarn-run-log.md` (local, not committed)
**Execution tracking:** local run log and the PR evidence
**Companion skills for implementation:** `spec-driven`, `doc-check`, `pr-builder`
**Evaluator change:** none. `candidate_evaluation_version` stays as on `stage`. No golden and no
published sample other than the two new ones changes.

---

## 0. Capability

So far Yarn support is proven on small recorded fixtures and on `capital`'s frontend, which is one
Yarn v1 project with no workspaces. This deliverable adds two small sample applications that look
like real Yarn monorepos: one on Yarn 4 (Berry) and one on Yarn 1, each with workspaces and
`resolutions`, the Berry one also with a `patch:` dependency and `.yarnrc.yml` settings. Each has
planted vulnerable dependencies, one per remediation path Audit plans for Yarn, and a catalog of
the findings Audit must report. Each is audited with all scopes and published in the gallery. Then
the Agent plans, applies and verifies Yarn changes on each, and reaches `finish` (deferred,
[§3](#3-scope-and-review-shape)).

---

## 1. Required reading

- [06 Yarn](06-yarn.md): D-5 (entries; patches), D-7 (scope, roots, members), D-8 (`resolutions`,
  declarations), D-9 (registry and release age, Yarn's default), AC22 and its record (`capital`).
- [22 Yarn commands](22-yarn-commands.md): D-5 (the line), D-6 to D-9 (templates, what has none,
  members), D-11 to D-13 (the Agent's gate, what a plan may change, how it applies Yarn work), D-15
  (the comparison's one-pass rule).
- [23 Yarn local dependencies](23-yarn-local-deps.md): D-3 (which local paths are followed).
- `docs/samples/dependency-audit/README.md#provenance`, `docs/samples/README.md`; the gallery
  tests `TestAuditPlanningGallery` (`audit/cli/gallery_test.go`) and `TestSBOMGallery` with
  `galleryYarnDeclarations` (`audit/internal/sbom/gallery_test.go`); `docs/samples/format_json.py`,
  `inventory.py` (`APPS`) and `index.html`.
- `docs/agent/running-a-remediation.md` (runtime check; Yarn projects; capture and inspect the
  baseline; verify and finish); `agent/assets/remediate/references/behavior.md`;
  `docs/audit/reference/rules/planning.md#action-classes`.
- [PR slices](../../standards/pr-slices.md), [spec hygiene](../../standards/spec-hygiene.md),
  [testing](../../standards/testing.md).

### Measured before drafting (2026-12-21, lead)

A GitHub search of 133 public vulnerable-application repositories (vulnerable JavaScript and
TypeScript by stars, "vulnerable app", "damn vulnerable"), plus BrightSec/brokencrystals,
snoopysecurity/dvws-node, OWASP/DVSA, snyk-labs/nodejs-goof and lunasec-io/lunasec, found four
with a `yarn.lock`: elshadaghazade/owasp_top10_2023_vulnerable_app and ine-labs'
AWSGoat, AzureGoat and GCPGoat (module 1). All four are Yarn v1, one project, no workspaces and no
`resolutions`; none uses Berry. zazzcode's own Node samples use npm or pnpm.

---

## 2. Invariants

1. **Repositories by the lead.** Only the lead creates the two public repositories, once each is
   built and AC2 or AC3 holds. No `-fixed` repository is created.
2. **Ground truth before the run.** Each catalog is committed in zazzles before its sample's first
   capture and is not edited to match a run afterwards; a disagreement is explained or fixed,
   never absorbed.
3. **Zazzles code and fixtures stay generic.** No product code names a sample. The sample names
   appear only in the gallery test rows, `inventory.py`'s `APPS` and the sample README pages, as the
   existing seven do. No absolute path in a tracked file.
4. **Public repositories get code only.** The sample repositories hold application code,
   manifests, lockfiles, the patch file and a README that describes the cases without naming
   packages; no catalog, local path, run log, plan or zazzles specification.
5. **Guarded runs.** One Audit or Agent run at a time, at low priority (`nice -n 15`); the full
   test suite as the handoff gives it.
6. **Other samples keep their bytes.** The seven published samples and every golden stay as they
   are.

---

## 3. Scope and review shape

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary checks |
| --- | --- | --- | ---: | --- | --- |
| 1. Specification, build, capture, publish | `audit-yarn-samples` | `origin/stage` | 29 (21 hand-written, 8 generated views) | D-1 confirmed; both repositories pinned | AC1 to AC8; Fable review |
| 2. Agent runs (deferred) | `audit-yarn-samples-agent` | `origin/stage` | 5 | The owner's decision on the [local OSV database proposal](../../proposals/local-osv-database.md) | AC9, AC10 |

Slice 1's hand-written files: per sample `findings.json`, `remediation.json`, `sbom.cdx.json` and
`expected-findings.json`; the two sample README pages, `index.html`, `inventory.py`, both gallery
tests, this specification, the series README, and the sample counts and links in the root
`README.md`, `docs/README.md`, `docs/agent/README.md`, `docs/audit/guides/sbom.md` and
`docs/scan/README.md`. Its eight views are generated by `format_json.py`,
`inventory.py` and `TestAuditPlanningGallery -update` and declared as generated in the PR body.
Slice 2 writes one results page, this specification's change log and the sample sections. Work
outside zazzles (the two repositories, the Agent's trial commits) is not counted.

**Slice 2 is deferred (owner, 2026-12-22).** Its step 0 hit halt 6: Audit cannot bind a frozen
feed or write receipts for a real capture. #407 closes with slice 1. The Agent runs wait for the
owner's decision on the [local OSV database proposal](../../proposals/local-osv-database.md) and
then follow D-8, revised to match what the decision builds. When the owner decides, slice 2 moves
to a new Feature issue, which the lead files.

**While only part is on `stage`:** slice 1 is merged, so the gallery shows nine Audit samples;
after slice 2, the results page records the Agent runs.

**Out of scope:** #399 (installed peers), #401 (`npmPreapprovedPackages`), #403 (gates set in the
environment), #435 (GitHub Packages and GitLab tarballs), #436 (Yarn 1 `..` paths), #448 (Yarn
commands in reports rebuilt from public JSON), [#466](https://github.com/zazzcode/zazzles/issues/466) (the usage result in public output, so a
rebuilt report keeps `remove-unused`); Code Scan reports of the new samples; any product
change. A product bug found on the way is fixed in its own small draft PR from `origin/stage`, and
the capture is then repeated.

---

## 4. Decisions

### D-1 — Build two zazzcode sample repositories (owner, 2026-12-21)

**Decision.** Option A: two small public repositories under `zazzcode`, `vuln-yarn-berry` (Yarn 4)
and `vuln-yarn-classic` (Yarn 1). Each sample is named exactly as its repository. MIT licence; the
README says the app is vulnerable on purpose and not for deployment. Dependabot alerts may stay
on; Dependabot security-update pull requests are off, so the pinned revision stays as built. The
lead creates both repositories; no `-fixed` repository is set up, so the Agent runs finish locally.
**Why.** None of the public apps found ([§1](#measured-before-drafting-2026-12-21-lead)) has
workspaces, `resolutions`, Berry or a `patch:` entry, so #407's preference for an existing app
cannot be met; a built app also gives planted ground truth for every remediation path. Option B
(fork one of them and convert it) would let its existing dependencies set the findings; option C
(old revisions of real Yarn monorepos) means very large scans, which this Mac has crashed under,
and no ground truth.

### D-2 — Layout of both applications

**Decision.** A private workspace root with three members: `packages/api` (a small HTTP API on
Node's `http` module), `packages/web` (a build-time page renderer) and `packages/shared` (a library
both use). Member package names use one invented scope per sample. Each member has `node --test`
tests that call every planted runtime package the way the app uses it, so an upgrade that breaks
the app fails a test; `yarn test` at the root runs them all (`yarn workspaces foreach -A run test`
in Berry, `yarn workspaces run test` in v1). Tests pass with scripts off and need no network after
install. Each project stays under about 300 locked packages.

No file of the repository other than `packages/web/package.json` and `yarn.lock` names the
`no-fix` package (the README describes the cases without naming packages); the code has no
dynamic `require` or `import()`; the `no-fix` package has no install script and is declared in one
manifest only.
**Why.** Three members give direct, shared and through-workspace paths; the tests are the Agent's
behavior checks; small trees keep the scans light. The `no-fix` rules let the usage scan find no
reference, so Audit classes it `remove-unused`.

### D-3 — Yarn, Node.js and settings

**Both.** Yarn comes from Corepack with the pinned version; AC2 and AC3 record `yarn --version`.
The root `package.json` is `"private": true`, as workspaces need. Both samples pin one maintained
Node.js line exactly, the same in `.nvmrc` and `engines.node`, so the Agent's
`runtime_layer.state` is `none`.

**Berry (`vuln-yarn-berry`).** `packageManager: "yarn@4.19.0"`, the release 22's harness ran, with
no `yarnPath` and no committed release file. `.yarnrc.yml`:

- `nodeLinker: node-modules`;
- `npmMinimalAgeGate: 3d`. The setting needs Yarn 4.10.0 or later, and Yarn's own default (1 day)
  needs 4.15.0 ([06 D-9](06-yarn.md#d-9--registry-and-release-age-settings)). With the key set,
  the key wins over #410's default: Audit records 4,320 minutes, source `.yarnrc.yml`, above
  Audit's 1,440-minute floor. Without the key, the pin would give `yarn-packagemanager-default`;
  #410's tests cover that path;
- `npmScopes: { types: { npmRegistryServer: "https://registry.yarnpkg.com" } }` (keys have no
  `@`), for the scope of one declared development dependency. Audit accepts `registry.yarnpkg.com`
  as public, so `registry_public` stays true and a clean clone installs. No per-scope gate.

The root `package.json` has a `resolutions` entry in the bare-name form that pins one clean
transitive package, and one member depends on a clean package through `patch:` (made with
`yarn patch` and `yarn patch-commit`; the patch file is committed under `.yarn/patches/`).
`.gitignore` follows Yarn's guide for projects without zero-installs: `.yarn/*` except `patches`,
`plugins`, `releases`, `sdks` and `versions`, and `.pnp.*`.

**Classic (`vuln-yarn-classic`).** `packageManager: "yarn@1.22.22"`; root `workspaces` in the
array form; a root `resolutions` entry in the `**/name` form pinning one clean package; and one
root `devDependency` on a local package by `file:./tools/<name>`, with no `..` segment, so #437
follows it under [23 D-3](23-yarn-local-deps.md#d-3--which-local-paths-are-followed). The local
package reaches clean registry packages only. No `.yarnrc`.

**Why.** [22 D-11](22-yarn-commands.md#d-11--the-agents-recommendation-gate) holds a committed
`.pnp.cjs`, cache or offline mirror, and [D-12](22-yarn-commands.md#d-12--what-a-plan-may-change)
lets a plan without a design change only `package.json` and `yarn.lock`: with only patches under
`.yarn/` and a pin of a confirmed line, both projects are admitted and `finish` is reachable.
Audit reads no linker (06 D-7); `node-modules` lets the tests run with plain `node`. No `yarnPath`
keeps a release file of several megabytes out of a public repository. The patched package is
clean because a project patch makes its copy not public: a vulnerable patched copy would get no
candidate and block `finish`.

### D-4 — Planted cases

Each case uses a distinct real package. The expected class is the digest's action class
([planning rules](../../../docs/audit/reference/rules/planning.md#action-classes)).

| Case | Where | Scope | Berry | v1 | Expected class |
| --- | --- | --- | :-: | :-: | --- |
| `direct-prod` | `api` dependency; fix in a later minor or patch outside the declared range | prod | yes | yes | `bump` |
| `direct-dev` | `web` devDependency; fix outside the range | dev | yes | yes | `bump` |
| `parent-upgrade` | transitive under a dependency of `shared`, reached from `api` and `web` through the workspace; the parent's fixing release is outside `shared`'s declared range and in the same major; the parent's own copy is clean | prod | yes | yes | `parent-led` |
| `override` | transitive under a member; no release of its parent admits a fixed child | prod | yes | yes | `override` |
| `refresh` | transitive, fixed release inside its parent's range, locked older | prod | yes | no | `refresh-in-range` |
| `no-fix` | declared by `web` only, referenced by no file (D-2); no fixed release | prod | yes | yes | `remove-unused` |
| `shared` | the same package and range declared by `api` and `web`: one copy in two manifests gives two rows; the owning row has the class and a command for each manifest, the other declaring row is `none` and cleared by it (#461), and the Agent's plan applies both edits in one group | prod | yes | yes | `bump` |

**Selection rules** (the exact pins are chosen in slice 1 and recorded in the catalog):

- Real npm releases at least two years old, each with at least one GitHub advisory (`GHSA-`) in
  OSV, not withdrawn, published at least a year before capture; at least one critical or high.
- Every case but `no-fix` has a fixed release older than the Berry gate; `no-fix` has none.
- Every planted declared package except `no-fix`, development ones included, has an `import`,
  `bin` or script reference, so the usage scan does not class it `remove-unused`.
- No planted case moves across a breaking major. `major` is not planted: it would need code
  changes that an unattended `finish` should not make.
- Yarn 1 has no in-range refresh command ([22 D-7](22-yarn-commands.md#d-7--what-stays-without-a-command))
  and a fresh v1 lockfile has no honest way to keep an older in-range copy, so `refresh` is Berry
  only. In Berry the older copy is locked with Yarn's own `yarn set resolution`, and the sample
  README says so.
- The `override` package is transitive only: Yarn 1 has no confirmed override for a declared
  dependency (22 D-7).
- At capture every affected copy, planted or not, must be cleared by a row whose class is not
  `none` or `replace` (Left 0); a `none` declaration row whose `clears.via` names that row is
  allowed. Otherwise a pin is changed, because any open association blocks `finish`.

**Why.** One case per path Audit plans for Yarn, each checkable on its own; `no-fix` is unused so
the Agent can clear it by removing it, as its `remove-unused` row proposes (lead, 2026-12-21).

### D-5 — Ground truth: the catalog

**Decision.** Each catalog is committed in zazzles as
`docs/samples/dependency-audit/<app>/expected-findings.json`, in a commit before the sample's first
capture. The sample repository holds no catalog.

```json
{
  "schema": "zazzles.sample.expected-findings/v1",
  "sample": "vuln-yarn-berry",
  "revision": "<pinned commit>",
  "yarn": "4.19.0",
  "project": {"dir": ".", "workspaces": [".", "packages/api", "packages/shared", "packages/web"],
              "release_age_declared": {"minutes": 4320, "source": ".yarnrc.yml"},
              "registry_public": true,
              "limits": ["1 patched copies: advisories are matched on the unpatched version"]},
  "findings": [
    {"case": "direct-prod", "name": "<name>", "version": "<locked version>", "scope": "prod",
     "direct": true, "members": ["packages/api"], "advisories": ["GHSA-…"],
     "fixed_in": "<first fixed version, empty for no-fix>", "action": "bump"}
  ]
}
```

v1's `release_age_declared` is `{"state": "none"}`. Catalog limits are the planted ones only; any
other limit of the run is named in the sample section, as an extra finding is. `case` is
informational; `fixed_in` is checked against the row's target at capture (AC7).

**Matching rule.** Offline, for every catalog entry: one `libraries[]` record of the Yarn project
(`projects[].libraries[]` in `findings.json`) with the same `name`, `version`, `scope` and
`direct`; every catalog advisory ID among that record's `advisories[].ids`; and the
`remediation.json` copy `name@version` with `members[].dir` equal as a set to the catalog's
`members`. The project's `workspaces` equal the catalog's; `release_age_policy.declared` equals
`release_age_declared`; every catalog limit is a substring of one top-level `limits` entry, which
Audit prefixes `<dir> (yarn): `. `action`, `registry_public` and the `Commands:` line are capture
facts, checked on the raw run's `dependencies.jsonl`, `yarn-declarations.json` and `digest.md`
and recorded under AC5 and AC7. A finding the catalog does not name is allowed (new advisories
appear over time) and is explained in the sample section.

The **sample section** is the sample's section in `docs/samples/dependency-audit/README.md`.

**Why.** Planted ground truth, as `vuln-nextjs`'s `lib/catalog.json` is for Code Scan; kept in
zazzles so the public repository holds code only and an offline test can check it.

### D-6 — The Audit run

**Decision.** As the other samples: `audit run --scope all --no-input --remediation-facts
--inspect-artifacts --comparison-context <context>` (resolver `yarn` at the pinned version), built
from slice 1's branch, one run at a time under `nice -n 15`, then `audit ingest --raw` for replay.
Only `NVD_API_KEY` reaches Audit. Each capture runs on a checkout installed with scripts off
(`yarn install --immutable` with `YARN_ENABLE_SCRIPTS=0` for Berry, `yarn install
--frozen-lockfile --ignore-scripts` for v1), so bin names are known. The clone sits under a
directory with no `.yarnrc`, `.yarnrc.yml` or `.npmrc` above it, and the run records that the
home files set no registry or gate (Audit reads both, `YarnSettingsFiles` in
`audit/internal/freshness/registry_config.go`).

### D-7 — Publishing

**Decision.** Per sample, `docs/samples/dependency-audit/<app>/` gets `findings.json`,
`remediation.json`, `sbom.cdx.json` and the four views beside the catalog. The audit README gets a
row and a sample section with the provenance (build, date, revision, OSV-Scanner version) and the
extras; the samples README and `index.html` get the app with "—" for Code Scan, and "seven" becomes
the right count. `TestAuditPlanningGallery` and `TestSBOMGallery` each get a row;
`galleryYarnDeclarations` reads every member the row lists instead of one. `inventory.py` gets the
two `APPS` entries.

**Known gap (#448).** The gallery rebuilds a report without the raw lockfile, so the published
report of a Yarn sample shows its rows with no fix command, where a run on the repository prints
`Commands: Yarn 4` or `Commands: Yarn 1` and the commands. Each sample section states this and
names #448; the run log keeps the commands of the raw run's `digest.md`.

**Known gap ([#466](https://github.com/zazzcode/zazzles/issues/466)).** The usage scan is not published either, so the rebuilt report shows
the unused `no-fix` package as a decision (`replace`) where the run plans `remove-unused`. Each
sample section states this and names #466.

### D-8 — The Agent runs

**Decision.** An `[opus]` agent runs the Agent on a local clone of each sample, outside every
zazzles worktree, by `docs/agent/running-a-remediation.md`: intake with the repository, signed run,
plans, the Yarn steps of [22 D-13](22-yarn-commands.md#d-13--how-the-agent-applies-and-verifies-yarn-work),
verify and `finish`, one sample at a time. There is no delivery PR.

**Signed prerequisites** (`init` and control refuse a run without them):

- **Frozen feed.** A pinned frozen advisory feed fixture, named with its SHA-256 in the run's
  `Feed`; the detector reads that frozen source, not the live one.
- **Context.** Each capture, the baseline and every trial, declares `evidence_origin` class
  `frozen_fixture` with the fixture, its SHA-256, its file and a receipt (request, response and
  fixture SHA-256) for each detector pass; a missing receipt is `invalid_frozen_evidence`.
- **Bundles.** Every intake request lists an `all` and a `production` bundle. For a Yarn project
  both point at the one combined all-scope capture: Audit saves one OSV-Scanner pass, and the
  comparison accepts it for both scopes through intake's `OnePassScope` rule
  ([22 D-15](22-yarn-commands.md#d-15--decided-in-review-r1)).
- **Keys.** The lead generates and holds the four keys (lead, reviewer, owner, verifier); the
  results page records each run as a rehearsal on a sample, not an owner-approved remediation.
- **Paths.** A path grant at `init` for every original association: the members' `package.json`
  files and `yarn.lock`.
- **Behavior.** The `yarn test` checks as a reviewed contract with success and error cases per
  API, `Before` and `After` expectations, and a negative control with a different, nonempty result
  for every case (`behavior.md`), on the baseline, each trial and the integrated commit.

**Slice 2, step 0.** Before the first run, prove on one sample that `init` accepts a baseline built
from a real capture with a frozen feed and its receipts. If the receipts or the frozen feed need a
product change, halt (condition 6).

The evidence goes to `.zazz/evaluation/yarn-sample-remediation-results.md`: Agent build, Yarn
versions, the feed fixture and its SHA-256, each plan and its class, the commands run, the files of
each trial commit, the verify results and the final `State.Complete` and `State.Final.Cleared`.

---

## 5. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC1 | The owner's choice of D-1 is recorded in §13 before any repository is created | §13 |
| AC2 | `vuln-yarn-berry` at its pinned revision: the files of D-3; `yarn.lock` metadata 10; no `yarnPath`; nothing committed at `.pnp.cjs`, `.yarn/cache`, `.yarn/unplugged`, `.yarn/__virtual__`, `.pnp.data.json` or `.yarn/releases`; a fresh clone records `yarn --version` 4.19.0 and runs `yarn install --immutable` and `yarn test` with scripts off | Transcript in the run log; `git ls-files` |
| AC3 | `vuln-yarn-classic` likewise: D-3's files, a v1 lockfile, `yarn --version` 1.22.22, `yarn install --frozen-lockfile --ignore-scripts` and `yarn test` pass on a fresh clone | Transcript in the run log |
| AC4 | Each catalog has every case D-4 lists for its line and the schema of D-5, and its commit precedes the sample's first capture | `TestYarnSampleCatalogs`; `git log` |
| AC5 | Each run: the project is `audited` with `osv-scanner`; `remediation.json` gives it `status` `computed` and `complete` true, and its `candidates[]` entry `computed`, or `partial` only with reasons the run record explains, none caused by the sample's design; `yarn-declarations.json` has `registry_public` true; Berry: release age 4,320 minutes from `.yarnrc.yml` and the patched-copies limit; v1: no `unsupported_resolution` for the `file:` package; the home files set no registry or gate; replay gives the same `findings.json` apart from `generated_at` and a byte-identical `remediation.json` | Run record in §13 |
| AC6 | The published findings match the catalog by D-5's rule; every extra finding and extra limit is named and explained in the sample section | `TestYarnSampleCatalogs`; the sample section |
| AC7 | The raw run's `digest.md` has `Commands: Yarn 4` and `Commands: Yarn 1`; each planted case's `dependencies.jsonl` row has the catalog's `action` and a target at or above `fixed_in`, and carries commands except where a reason of [22 D-7](22-yarn-commands.md#d-7--what-stays-without-a-command) applies, recorded with its cause; the `no-fix` row carries the remove command and Berry's `refresh` row `yarn up -R --mode=update-lockfile` | Run log; §13 |
| AC8 | Both samples published by D-7; both gallery tests pass with the new rows; `TestSBOMGallery` with `ZAZZLES_SAMPLE_SOURCES` gives byte-equal SBOMs; `format_json.py --check` and `inventory.py` leave no diff; each sample section states the #448 gap; no other sample changes | The tests; `git diff --stat` |
| AC9 | Step 0 passes; `inspect --require-recommendations` with the repository admits each project (no `yarn_*` reason) and gives `runtime_layer.state` `none`; each Agent run applies at least one plan per D-4 class, each trial commit changes only `package.json` and `yarn.lock` files, and `finish` gives `State.Complete` with every original association in `State.Final.Cleared` | Results page; §13 |
| AC10 | The results page and the sample sections record AC9 as a rehearsal with lead-held keys | Results page; review |

---

## 6. Test strategy

One new offline test, `TestYarnSampleCatalogs` in `audit/cli/gallery_test.go`: for each Yarn
sample it reads the published catalog, `findings.json` and `remediation.json`, checks the
catalog's shape and the cases of its line, and checks D-5's offline matching rule entry by entry
(the table cases are the catalog entries themselves). Extras are logged, not failed; the pinned
counts of `TestAuditPlanningGallery` already catch any change. The two gallery rows and the
multi-member `galleryYarnDeclarations` are covered by the existing tests. Capture facts (AC5, AC7)
are recorded run evidence, not tests, as AC22's are. The Agent's Yarn behavior is already tested by
22's journey; AC9 is run evidence.

---

## 7. Execution sequence

**Slice 1.** (0) This specification, committed. (1) Build `vuln-yarn-berry` locally: members and
tests, then the planted packages, then `yarn set resolution` for `refresh`, the patch and the
`resolutions` entry; check AC2. (2) The same for `vuln-yarn-classic`; AC3. (3) The lead creates
the public repositories and pushes them; pin the revisions. (4) Write each catalog from the
advisories in OSV and commit it in zazzles. (5) Write `TestYarnSampleCatalogs` and the gallery rows
red. (6) Capture one sample, replay, then the other (D-6); compare with the catalogs; on a
mismatch, D-4's rules or the halt conditions decide. (7) Publish (D-7), regenerate the views, make
the tests green, run the checks of the handoff.

**Slice 2.** Step 0 (D-8); one Agent run per sample; then the results page, the sample sections and
§13.

---

## 8. Halt conditions

1. A choice D-1 to D-8 and the owner's decisions of §13 do not settle, with two or three valid
   answers.
2. Audit's class, scope or members for a planted case differ from the catalog, and the cause is
   not a pin to change under D-4's rules: a product bug goes to its own PR; anything else to the
   owner.
3. The Agent holds a project, `finish` is refused for an association that no plan can clear, or
   `inspect --require-recommendations` exits 2 for a reason the sample's design causes.
4. A run threatens the machine (memory or time guard), or needs a paid call.
5. A public repository would need anything besides code, the patch file and a README.
6. The signed run cannot bind a frozen feed for a real capture without a product change.

---

## 9. Definition of done

- [x] Slice 1: both repositories public and pinned; AC1 to AC8; the handoff's gates; Fable review
  fixed; under 50 counted files. Merged (#467).
- [ ] Slice 2 (deferred): AC9 and AC10; Fable review fixed.

---

## 10. Open questions

None. The owner's decisions of 2026-12-21 and the lead's are in §13.

---

## 11. Run log protocol

Append to `.zazz/ephemeral/audit-yarn-run-log.md`: build transcripts, captures, the raw digests'
command lines, mismatches and each Agent run. §13 and the results page are the tracked record.

---

## 12. Agent implementation prompt

```text
You are the [opus] implementer of Dependency Audit 24, slice <1|2> (issue #407), in the
audit-reports-refined worktree on branch <branch>. Verify pwd, branch, status and the worktree
list first. Read .zazz/specifications/audit/24-yarn-samples.md and its §1 reading for the slice.
Load spec-driven. Work test-first by §7 and keep §2's invariants. Never create a GitHub
repository: the lead does. Stop at a halt condition of §8 and report it. Commit with an [AUDIT]
or [DOC] prefix; never push, merge or force-push. Start no agents. Report the AC table with
evidence.
```

---

## 13. Implementation and review change log

### 2026-12-21 — owner and lead decisions

- **D-1 (owner):** option A, build our own. Names `vuln-yarn-berry` and `vuln-yarn-classic` (lead;
  the owner did not object). The lead creates the two public repositories once built; the owner
  asked for an unattended run. No `-fixed` repositories, so the Agent runs finish locally (D-8).
- **Signing (owner):** the lead generates and holds all four keys; the results page records each
  run as a rehearsal on a sample.
- **`no-fix` (lead):** an unused package, so `finish` is reachable (D-2, D-4).

### 2026-12-21 — review r1 ([fable]): 3 blockers, 8 should-fix, 6 nits; all fixed

| Finding | Fix |
| --- | --- |
| B1 signed `finish` prerequisites missing | D-8: frozen feed, `frozen_fixture` context with receipts, `all` and `production` bundles on one capture (`OnePassScope`), lead-held keys, path grants, behavior contract with negative controls, `[opus]` runner; slice 2 step 0; halt 6 |
| B2 `no-fix` could not reach `remove-unused` | D-2 rules on naming, dynamic loads and install scripts; catalog in zazzles, not the sample repo (D-5, invariants 2 and 4); D-6 installs with scripts off |
| B3 matching rule on unpublished fields | D-5 rule on `libraries[]`, `advisories[].ids`, `workspaces`, `release_age_policy.declared`, prefixed `limits`, `copies[].members[].dir`; capture facts under AC5 and AC7 |
| S1 limits example | The exact patched-copies text; extra limits named in the sample section |
| S2 D-4 precision | `parent-upgrade` and `shared` rows; reference rule for every declared package; `local-path` row dropped |
| S3 AC5 and runtime | `remediation.json` statuses in AC5; Node.js pin in D-3; halt 3 adds `inspect` exit 2 |
| S4 no spec-only PR | Slices 1 and 2; header and slice table |
| S5 "sample page" undefined | The sample section is defined in D-5 and used throughout |
| S6 Yarn origin and `private` | Corepack, `yarn --version` in AC2 and AC3; `"private": true` (D-3) |
| S7 settings above the clone | D-6: no settings file above the clone; home files recorded |
| S8 slice 2 waits for a merge | Slice 2 stacks on slice 1 until it merges |
| Nits | `npmScopes` key without `@`; §3 wording; no `yarnPath` in AC2; AC7 remove and `yarn up -R` commands; Dependabot alerts may stay on; §12: the lead creates repositories |

### 2026-12-22 — slice 1 capture and publish ([opus] implementer)

**Before this capture.** The first capture (catalogs 1fc0ad4f, red tests ee2538f8) halted on
condition 2: `cookie-parser` classed `override`, not `parent-led`, because a linked member's
repeat of its own declaration was judged as another edge (product, fixed in #459); the `api`
`json5` row had no class while the `web` row claimed both members (product, #461); the
`no-fix` package classed `replace` because both samples called `loadConfig(<non-literal>)`,
which the usage scan reads as a dynamic load (sample code); Yarn 1's `file:` package was
discovered as its own lockless npm project, exit 3 (product, #463). The sample repositories
renamed the reader `readConfig` and were re-pinned (2d0dde53, a pin change under D-4 before
the next capture); the catalogs' cases, classes and members did not change. A second Berry
capture ran at 11:23Z on build `217c0fb`, before #459, #461 and #463 reached GitHub, and was
discarded.

**Capture.** Audit build `dbbf68e` (this branch, with #459, #461 and #463; evaluator 12),
OSV-Scanner 2.7.1, Node.js 24.21.0, Go 1.27.3. Sources fresh clones at the pins, installed
from scratch with scripts off: `vuln-yarn-berry` `f2d6f1cc` by Corepack Yarn 4.19.0
(`YARN_ENABLE_SCRIPTS=0 yarn install --immutable`, exit 0), `vuln-yarn-classic` `8430e794` by
Corepack Yarn 1.22.22 (`yarn install --frozen-lockfile --ignore-scripts`, exit 0); both trees
clean apart from ignored `node_modules` and Berry's `install-state.gz`; `yarn test` passes on
both. No `.npmrc`, `.yarnrc` or `.yarnrc.yml` in the home directory or any ancestor of the
clones, and no `YARN_`, `NPM_` or `npm_config_` variable. Runs one at a time under
`nice -n 15`: Berry exit 0, "7 affected copies (6 prod): 7 planned in 7 rows, 0 left";
Yarn 1 exit 0, "6 affected copies (5 prod): 6 planned in 6 rows, 0 left".

| Fact | `vuln-yarn-berry` | `vuln-yarn-classic` |
| --- | --- | --- |
| Project (AC5) | one Yarn project `.`, `audited`, `osv-scanner 2.7.1`, pin `yarn@4.19.0`; workspaces as the catalog | the same, pin `yarn@1.22.22`; the `file:` package is part of it (no second project) |
| `remediation.json` (AC5) | project `computed`, `complete` true; every candidate entry `computed` | the same |
| `yarn-declarations.json` (AC5) | `registry_public` true; `resolutions` `undici-types` | `registry_public` true; `resolutions` `kleur`; no `unsupported_resolution` anywhere in the run |
| Release age (AC5) | declared and effective 4,320 minutes from `.yarnrc.yml` | declared `none` |
| Limits (AC5, AC6) | the planted patched-copies limit; extra: discovery skipped 2 directories (`.git`, `node_modules`) | extra: discovery skipped 4 directories (`.git`, three `node_modules`) |
| Replay (AC5) | `ingest --raw`: findings equal apart from `generated_at`; `remediation.json` byte-identical | the same |
| `digest.md` (AC7) | `Commands: Yarn 4` | `Commands: Yarn 1` |
| `direct-prod` `ws` 8.17.0 | `bump` 8.23.4 (≥ 8.23.0), `yarn --cwd packages/api add --mode=update-lockfile -E` | `bump` 8.23.4, `yarn --cwd packages/api add --ignore-scripts --exact` |
| `direct-dev` `minimist` 1.2.5 | `bump` 1.2.8 (≥ 1.2.6), `add … -D -E` in `packages/web` | `bump` 1.2.8, `add --ignore-scripts --dev --exact` |
| `parent-upgrade` `cookie` 0.4.1 | `parent-led` `cookie-parser` 1.4.7 in `packages/shared` (its `cookie` is 0.7.2 ≥ 0.7.0), clears api, shared, web; both rows of the shared member (`workspace:*` in Berry, `1.0.0` in Yarn 1) `none`, cleared by it | Yarn 1 command |
| `override` `path-to-regexp` 1.2.1 | `override` 1.9.0: `npm pkg set 'resolutions[path-to-regexp]=1.9.0'`, then `yarn install --mode=update-lockfile --no-immutable`; the `page` row is cleared by the set | the same, then `yarn install --ignore-scripts` |
| `refresh` `ansi-regex` 3.0.0 | `refresh-in-range` 3.0.1: `yarn up -R --mode=update-lockfile 'ansi-regex'`; the `strip-ansi` row is cleared by the set | not planted |
| `no-fix` `node-serialize` 0.0.4 | `remove-unused`: `yarn --cwd packages/web remove --mode=update-lockfile 'node-serialize'` | `remove-unused`, `remove --ignore-scripts` |
| `shared` `json5` 2.2.1 | `bump` 2.2.3 (≥ 2.2.2) on the `web` row with a command for `web` and for `api`; the `api` row `none`, cleared by it | the same, Yarn 1 commands |

No D-7 reason left a planted row without a command. Every affected copy is planned; the
`none` rows are declaration rows whose copies another row clears, so no association stays
open. D-5's rule passes on the raw runs and on the published files
(`TestYarnSampleCatalogs`); neither run has a finding the catalog does not name. Published
counts: Berry 7 records, 10 advisories, 10 occurrences, SBOM 15 components; Yarn 1 6, 9, 9
and 14. `TestSBOMGallery` with `ZAZZLES_SAMPLE_SOURCES` rebuilds both SBOMs byte-equal to the
runs' own.

**Published report differs from the run.** Besides #448 (no Yarn commands), the gallery's
report has no usage scan, which is not published, so `node-serialize` shows as a decision
(`replace`) instead of `remove-unused`: 6 of 7 (Berry) and 5 of 6 (Yarn 1) installations
covered. Feature [#466](https://github.com/zazzcode/zazzles/issues/466) asks to keep the usage
result in public output. The sample sections state both and name #448 and #466.

**D-4 `shared` row (implementer, following #461).** The text said the catalog records the class
of each declaring row. Since #461 one row owns the action with a command per manifest and the
other declaring row is `none`, cleared by it; the catalog's `action` is the owning row's class.
The row now says so. No catalog changed.

### 2026-12-22 — slice 1 review r1 ([fable]): 0 blockers, 5 should-fix, 4 nits; all fixed

| Finding | Fix |
| --- | --- |
| S1 "see why" links land on sections that do not state the gaps | Each sample section states both gaps and links to [Yarn samples](../../../docs/samples/dependency-audit/README.md#yarn-samples) |
| S2 usage gap had no issue | Feature #466 (lead); cited in the audit README, D-7's second known gap, §3 Out of scope and the capture record |
| S3 D-4 asked for a class on every finding, which the `none` declaration rows do not have | D-4 now asks that every affected copy be cleared by a row that is not `none` or `replace` (Left 0); a `none` row whose `clears.via` names that row is allowed |
| S4 "a command for each row" | "a command for each planned change" |
| S5 capture record | The discarded 11:23Z Berry capture on `217c0fb`; the shared-member rows are `workspace:*` in Berry and `1.0.0` in Yarn 1 |
| N1 `fixed_in` only checked for emptiness | `TestYarnSampleCatalogs` checks `fix.available` and `fix.target` against `fixed_in`; seen failing with one value changed |
| N2 table wording | "one per planted case"; "covers 6 of them", "covers 5 of them", matching the reports' "Planned: 6 cleared" and "5 cleared" |
| N3 root README double "and" | Removed |
| N4 slice 1 size | §3: 29 counted, 21 hand-written (the five pages that carry the sample count added to the list) and 8 generated, against the estimate of 24 |

### 2026-12-22 — slice 2 step 0: halt 6; slice 2 deferred (owner)

Step 0 ([opus] investigator, read-only; the lead checked the code) found that Audit only hashes a
declared feed fixture and never passes it to OSV-Scanner, which always queries the live API, and
that receipts are declared by the operator; only four Agent journey tests write them. A real
capture therefore cannot carry a frozen feed with honest receipts (halt 6). Hand-written receipts
were rejected.
The owner chose to finish #407 with slice 1 and to decide separately whether to build a local
OSV database: the measurements, placement, CI/CD and receipt options are in the
[local OSV database proposal](../../proposals/local-osv-database.md)
(`.zazz/proposals/local-osv-database.md`, added on the same PR as this entry). Slice 2 keeps AC9
to AC10, follows D-8 revised to match what the decision builds, and runs once that decision is
made.
