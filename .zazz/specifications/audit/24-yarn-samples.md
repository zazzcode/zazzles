# Dependency Audit 24: Yarn sample applications, Berry and v1 with workspaces — Deliverable Specification

**Worktree / branch:** `audit-reports-refined`; slice 1 on `audit-yarn-samples`; slices 2 and 3 on
their own branches from `origin/stage` ([§3](#3-scope-and-review-shape))
**Feature:** Dependency Audit sample gallery (`docs/samples/dependency-audit/`, its gallery tests)
and the Agent's first end-to-end Yarn remediation
**Milestone:** [Dependency Audit series](README.md), specification 24; issue #407
**Deliverable:** two public Yarn sample applications with recorded ground truth, an all-scope Audit
run of each published in the gallery, and an Agent run on each that reaches `finish`
**Deliverable Owner:** zazzles owner
**Delivery topology:** three sibling draft PRs, one per slice, each from `origin/stage`
**Integration branch:** `stage`
**Merge policy:** PR review required. Agents commit and push feature branches only
**Drafted:** 2026-12-21, from #407, [06](06-yarn.md), [22](22-yarn-commands.md) and
[23](23-yarn-local-deps.md)
**App choice:** **pending owner confirmation** ([D-1](#d-1--build-two-zazzcode-sample-repositories-pending-owner-confirmation)).
Nothing is built or captured before the owner confirms.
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
planted vulnerable dependencies, chosen so that every remediation path Audit plans for Yarn
appears once, and a catalog of the findings Audit must report. Each is audited with all scopes and
published in the gallery. Then the Agent plans, applies and verifies Yarn changes on each, and
reaches `finish`.

---

## 1. Required reading

- [06 Yarn](06-yarn.md): D-5 (entries; patches), D-7 (scope, roots, members), D-8 (`resolutions`,
  declarations), D-9 (registry and release age, Yarn's default), AC22 and its record (`capital`).
- [22 Yarn commands](22-yarn-commands.md): D-5 (the line), D-6 to D-9 (templates, what has none,
  members), D-11 to D-13 (the Agent's gate, what a plan may change, how it applies Yarn work).
- [23 Yarn local dependencies](23-yarn-local-deps.md): D-3 (which local paths are followed).
- `docs/samples/dependency-audit/README.md#provenance`, `docs/samples/README.md`; the gallery
  tests `TestAuditPlanningGallery` (`audit/cli/gallery_test.go`) and `TestSBOMGallery` with
  `galleryYarnDeclarations` (`audit/internal/sbom/gallery_test.go`); `docs/samples/format_json.py`,
  `inventory.py` (`APPS`) and `index.html`.
- `docs/agent/running-a-remediation.md` (Yarn projects; verify and finish; work in draft PRs);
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

1. **Owner first.** No repository is created and nothing is captured before the owner confirms
   D-1.
2. **Ground truth before the run.** Each sample's catalog is committed in the sample repository
   before its first Audit run, and is not edited to match a run afterwards; a disagreement is
   explained or fixed, never absorbed.
3. **Zazzles code and fixtures stay generic.** No product code names a sample. The sample names
   appear only in the gallery test rows, `inventory.py`'s `APPS` and the sample pages, as the
   existing seven do. No absolute path in a tracked file.
4. **Public repositories get code only.** The sample repositories and any `-fixed` repository hold
   application code, manifests, lockfiles, the catalog and a README; no local path, run log, plan
   or zazzles specification.
5. **Guarded runs.** One Audit or Agent run at a time, at low priority (`nice -n 15`); the full
   test suite as the handoff gives it.
6. **Other samples keep their bytes.** The seven published samples and every golden stay as they
   are.

---

## 3. Scope and review shape

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary checks |
| --- | --- | --- | ---: | --- | --- |
| 1. Specification | `audit-yarn-samples` | `origin/stage` | 2 | none | `mdlint`, `prsize`; Fable review; owner confirms D-1 |
| 2. Build, capture, publish | `audit-yarn-samples-publish` | `origin/stage` after slice 1 merges (stacked on slice 1 until then) | 24 | D-1 confirmed; the two repositories built and pinned | AC1 to AC8 |
| 3. Agent runs | `audit-yarn-samples-agent` | `origin/stage` after slice 2 merges | 5 | Slice 2 merged | AC9, AC10 |

Slice 2 counts about 24 files: per sample the four JSON files and four HTML views (the views are
generated by `format_json.py`, `inventory.py` and `TestAuditPlanningGallery -update`, declared as
generated in the PR body), the two sample README pages, `index.html`, `inventory.py`, both gallery
tests, this specification and the series README. Slice 3 writes one results page, this
specification's change log and the sample page sections. Work outside zazzles (building the two
repositories, the Agent's trial commits) is not counted.

**While only part is on `stage`:** after slice 1, nothing changes for users; after slice 2, the
gallery shows nine Audit samples; after slice 3, the results page records the Agent runs.

**Out of scope:** #399 (installed peers), #401 (`npmPreapprovedPackages`), #403 (gates set in the
environment), #435 (GitHub Packages and GitLab tarballs), #436 (Yarn 1 `..` paths), #448 (Yarn
commands in reports rebuilt from public JSON); Code Scan reports of the new samples; any product
change. A product bug found on the way is fixed in its own small draft PR from `origin/stage`, and
the capture is then repeated.

---

## 4. Decisions

### D-1 — Build two zazzcode sample repositories (pending owner confirmation)

**Decision.** Option A: two small public repositories under `zazzcode`, proposed names
`vuln-yarn-berry` (Yarn 4) and `vuln-yarn-classic` (Yarn 1). Each sample is named exactly as its
repository. MIT licence; the README says the app is vulnerable on purpose and not for deployment.
Dependabot security updates are off, so the pinned revision stays as built.
**Why.** None of the public apps found ([§1](#measured-before-drafting-2026-12-21-lead)) has
workspaces, `resolutions`, Berry or a `patch:` entry, so #407's preference for an existing app
cannot be met; a built app also gives planted ground truth for every remediation path.
**Option B** (fork, e.g. owasp_top10_2023_vulnerable_app, and convert it to workspaces and to
Berry): the samples would be named as the forks; their existing dependencies would set the
findings, so the catalog would describe what is there instead of planting one case per path, and
some paths of D-4 could be missing; the lockfiles would still be ours. **Option C** (old revisions
of real Yarn monorepos): very large scans, which this Mac has crashed under, and no ground truth.

### D-2 — Layout of both applications

**Decision.** A workspace root with three members: `packages/api` (a small HTTP API on Node's
`http` module), `packages/web` (a build-time page renderer) and `packages/shared` (a library both
use). Member package names use one invented scope per sample. Each member has `node --test` tests
that call every planted runtime package the way the app uses it, so an upgrade that breaks the app
fails a test; `yarn test` at the root runs them all (`yarn workspaces foreach -A run test` in
Berry, `yarn workspaces run test` in v1). Tests pass with scripts off and need no network after
install. Each project stays under about 300 locked packages.
**Why.** Three members give direct, shared and through-workspace paths; the tests are the Agent's
behavior checks; small trees keep the scans light.

### D-3 — Yarn and settings

**Berry (`vuln-yarn-berry`).** `packageManager: "yarn@4.19.0"`, the release 22's harness ran, with
no `yarnPath` and no committed release file. `.yarnrc.yml`:

- `nodeLinker: node-modules`;
- `npmMinimalAgeGate: 3d`. The setting needs Yarn 4.10.0 or later, and Yarn's own default (1 day)
  needs 4.15.0 ([06 D-9](06-yarn.md#d-9--registry-and-release-age-settings)). With the key set,
  the key wins over #410's default: Audit records 4,320 minutes, source `.yarnrc.yml`, above
  Audit's 1,440-minute floor. Without the key, the pin would give `yarn-packagemanager-default`;
  #410's tests cover that path;
- `npmScopes: { <scope>: { npmRegistryServer: "https://registry.yarnpkg.com" } }` for the scope of
  one declared dependency (for example `@types`). Audit accepts `registry.yarnpkg.com` as public, so
  `registry_public` stays true and a clean clone installs. No per-scope gate.

The root `package.json` has a `resolutions` entry in the bare-name form that pins one clean
transitive package, and one member depends on a clean package through `patch:` (made with
`yarn patch` and `yarn patch-commit`; the patch file is committed under `.yarn/patches/`).
`.gitignore` follows Yarn's guide for projects without zero-installs: `.yarn/*` except `patches`,
`plugins`, `releases`, `sdks` and `versions`, and `.pnp.*`.

**Classic (`vuln-yarn-classic`).** `packageManager: "yarn@1.22.22"`; root `workspaces` in the
array form; a root `resolutions` entry in the `**/name` form pinning one clean package; and one
root `devDependency` on a local package by `file:./tools/<name>`, with no `..` segment, so #437
follows it under [23 D-3](23-yarn-local-deps.md#d-3--which-local-paths-are-followed). No
`.yarnrc`.

**Why.** [22 D-11](22-yarn-commands.md#d-11--the-agents-recommendation-gate) holds a committed
`.pnp.cjs`, cache or offline mirror, and [D-12](22-yarn-commands.md#d-12--what-a-plan-may-change)
lets a plan without a design change only `package.json` and `yarn.lock`: with only patches under
`.yarn/` and a pin of a confirmed line, both projects are admitted and `finish` is reachable.
Audit reads no linker (06 D-7); `node-modules` lets the tests run with plain `node`, and an
uncommitted Plug'n'Play install would be admitted too. No `yarnPath` keeps a release file of
several megabytes out of a public repository. The patched package is clean because a project patch
makes its copy not public: a vulnerable patched copy would get no candidate and block `finish`.

### D-4 — Planted cases

Each case uses a distinct real package, except where the table says otherwise. The expected class
is the digest's action class ([planning rules](../../../docs/audit/reference/rules/planning.md#action-classes)).

| Case | Where | Scope | Berry | v1 | Expected class |
| --- | --- | --- | :-: | :-: | --- |
| `direct-prod` | `api` dependency; fix in a later minor or patch outside the declared range | prod | yes | yes | `bump` |
| `direct-dev` | `web` devDependency; fix outside the range | dev | yes | yes | `bump` |
| `parent-upgrade` | transitive under `shared`'s dependency, reached from `api` and `web` through the workspace; a later release of the parent brings the fixed child | prod | yes | yes | `parent-led` |
| `override` | transitive under a member; no release of its parent admits a fixed child | prod | yes | yes | `override` |
| `refresh` | transitive, fixed release inside its parent's range, locked older | prod | yes | no | `refresh-in-range` |
| `no-fix` | declared by `web`, imported by no file; no fixed release | prod | yes | yes | `remove-unused` |
| `shared` | the same package and range declared by `api` and `web`: one copy, two members | prod | yes | yes | `bump` |
| `local-path` (v1) | the `override` package, declared with the same range by the `file:` package as well: one copy with a path through the local package | prod | no | yes | `override` (same row) |

**Selection rules** (the exact pins are chosen in slice 2 and recorded in the catalog):

- Real npm releases at least two years old, each with at least one GitHub advisory (`GHSA-`) in
  OSV, not withdrawn, published at least a year before capture; at least one critical or high.
- Every case but `no-fix` has a fixed release older than the Berry gate; `no-fix` has none.
- Every planted runtime package except `no-fix` is imported by the code, so the usage scan does not
  class it `remove-unused`.
- No planted case moves across a breaking major. `major` is not planted: it would need code
  changes that an unattended `finish` should not make.
- Yarn 1 has no in-range refresh command ([22 D-7](22-yarn-commands.md#d-7--what-stays-without-a-command))
  and a fresh v1 lockfile has no honest way to keep an older in-range copy, so `refresh` is Berry
  only. In Berry the older copy is locked with Yarn's own `yarn set resolution`, and the sample
  README says so.
- The `override` package is transitive only: Yarn 1 has no confirmed override for a declared
  dependency (22 D-7).
- At capture every finding, planted or not, must have a class other than `none` or `replace`;
  otherwise a pin is changed, because any open association blocks `finish`.

**Why.** One case per path Audit plans for Yarn, each checkable on its own; `no-fix` is unused so
the Agent can clear it by removing it, as its `remove-unused` row proposes.

### D-5 — Ground truth: the catalog

**Decision.** Each sample repository holds `catalog/expected-findings.json`, written before the
first run. Its copy, byte-equal at the pinned revision, is published as
`docs/samples/dependency-audit/<app>/expected-findings.json`.

```json
{
  "schema": "zazzles.sample.expected-findings/v1",
  "sample": "vuln-yarn-berry",
  "yarn": "4.19.0",
  "project": {"dir": ".", "members": [".", "packages/api", "packages/shared", "packages/web"],
              "registry_public": true, "release_age": {"source": ".yarnrc.yml", "minutes": 4320},
              "limits": ["<each expected limit, as Audit writes it>"]},
  "findings": [
    {"case": "direct-prod", "package": "<name>", "version": "<locked version>",
     "members": ["packages/api"], "scope": "prod", "direct": true, "advisories": ["GHSA-…"],
     "fixed_in": "<first fixed version, empty for no-fix>", "action": "bump"}
  ]
}
```

`case` is a value of D-4; `action` is an action class. v1's `release_age` is
`{"source": "none", "minutes": 0}`.

**Matching rule.** Audit's findings match the catalog when every catalog entry has a finding
record with the same package, version and scope, its members as Audit attributes them
([Audit 14](14-workspace-members.md)), its advisory IDs among the record's (advisory aliases
count), and a digest row of the catalog's class; and the project shows the catalog's members,
`registry_public`, release-age policy and limits. A finding the catalog does not name is allowed
(new advisories appear over time) and must be explained on the sample page.

**Why.** The catalog in the sample repository is the ground truth, as `vuln-nextjs`'s
`lib/catalog.json` is for Code Scan; the published copy lets an offline test check it.

### D-6 — The Audit run

**Decision.** As the other samples: `audit run --scope all --no-input --remediation-facts
--inspect-artifacts --comparison-context <context>` (resolver `yarn` at the pinned version), built
from slice 2's branch, one run at a time under `nice -n 15`, then `audit ingest --raw` for replay.
Only `NVD_API_KEY` reaches Audit.

### D-7 — Publishing

**Decision.** Per sample, `docs/samples/dependency-audit/<app>/` gets `findings.json`,
`remediation.json`, `sbom.cdx.json`, `expected-findings.json` and the four views. The audit README
gets a row and a provenance sentence (build, date, revision, OSV-Scanner version); the samples
README and `index.html` get the app with "—" for Code Scan, and "seven" becomes the right count.
`TestAuditPlanningGallery` and `TestSBOMGallery` each get a row; `galleryYarnDeclarations` reads
every member the row lists instead of one. `inventory.py` gets the two `APPS` entries.

**Known gap (#448).** The gallery rebuilds a report without the raw lockfile, so the published
report of a Yarn sample shows its rows with no fix command, where a run on the repository prints
`Commands: Yarn 4` or `Commands: Yarn 1` and the commands. Both sample pages state this, name
#448, and the run log keeps the commands of the raw run's `digest.md`.

### D-8 — The Agent runs

**Decision.** On a local clone of each sample, outside every zazzles worktree, the Agent follows
`docs/agent/running-a-remediation.md`: intake with the repository, signed run, plans, the Yarn
steps of [22 D-13](22-yarn-commands.md#d-13--how-the-agent-applies-and-verifies-yarn-work), verify
and `finish`, one sample at a time. Delivery to a `-fixed` repository happens only if the owner
sets one up; then its draft PRs hold the changed `package.json` and `yarn.lock` only, with no local
path or plan document. The evidence goes to a tracked results page,
`.zazz/evaluation/yarn-sample-remediation-results.md`: Agent build, Yarn versions, each plan and
its class, the commands run, the files of each trial commit, the verify results and the final
`State.Complete` and `State.Final.Cleared`.

---

## 5. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC1 | The owner's choice of D-1 is recorded in §13 before any repository is created | §13; run log |
| AC2 | `vuln-yarn-berry` at its pinned revision: the files of D-3; `yarn.lock` metadata 10; nothing committed at `.pnp.cjs`, `.yarn/cache`, `.yarn/unplugged`, `.yarn/__virtual__`, `.pnp.data.json` or `.yarn/releases`; a fresh clone runs `yarn install --immutable` and `yarn test` with scripts off | Transcript in the run log; `git ls-files` |
| AC3 | `vuln-yarn-classic` likewise: D-3's files, a v1 lockfile, `yarn install --frozen-lockfile --ignore-scripts` and `yarn test` pass on a fresh clone | Transcript in the run log |
| AC4 | Each catalog has every case D-4 lists for its line, the schema of D-5, and is byte-equal to the published copy at the pinned revision | `TestYarnSampleCatalogs` (the byte check when `ZAZZLES_SAMPLE_SOURCES` is set) |
| AC5 | Each run: the project is `audited` with `osv-scanner`, copies `computed`, the catalog's members listed; Berry: `registry_public` true, release age 4,320 minutes from `.yarnrc.yml`, the patched-copies limit; v1: no `unsupported_resolution` for the `file:` package; replay gives the same `findings.json` apart from `generated_at` and a byte-identical `remediation.json` | Run record in §13 |
| AC6 | The published findings match the catalog by D-5's rule; every extra finding is named and explained on the sample page | `TestYarnSampleCatalogs`; the sample page |
| AC7 | The raw run's `digest.md` has `Commands: Yarn 4` and `Commands: Yarn 1`; every row of a planted case carries commands, except a reason [22 D-7](22-yarn-commands.md#d-7--what-stays-without-a-command) gives, which is recorded with its cause | Run log; §13 |
| AC8 | Both samples published by D-7; both gallery tests pass with the new rows; `TestSBOMGallery` with `ZAZZLES_SAMPLE_SOURCES` gives byte-equal SBOMs; `format_json.py --check` and `inventory.py` leave no diff; the pages state the #448 gap; no other sample changes | The tests; `git diff --stat` |
| AC9 | `inspect` with the repository admits each project (no `yarn_*` reason); each Agent run applies at least one plan per D-4 class, each trial commit changes only `package.json` and `yarn.lock` files, and `finish` gives `State.Complete` with every original association in `State.Final.Cleared` | Results page; §13 |
| AC10 | The results page and the sample pages record AC9; any `-fixed` delivery holds code only | Results page; review |

---

## 6. Test strategy

One new offline test, `TestYarnSampleCatalogs` in `audit/cli/gallery_test.go`: for each Yarn
sample row it reads the published catalog, `findings.json` and `remediation.json`, builds the
digest as `TestAuditPlanningGallery` does, and checks D-5's matching rule entry by entry (table
cases are the catalog entries themselves); with `ZAZZLES_SAMPLE_SOURCES` set it also checks the
byte equality with the repository's catalog at the pinned revision. Extras are logged, not failed;
the pinned counts of `TestAuditPlanningGallery` already catch any change. The two gallery rows and
the multi-member `galleryYarnDeclarations` are covered by the existing tests. Capture facts (AC5,
AC7) are recorded run evidence, not tests, as AC22's are. The Agent's Yarn behavior is already
tested by 22's journey; AC9 is run evidence.

---

## 7. Execution sequence

**Slice 2.** (1) Build `vuln-yarn-berry` locally: members and tests, then the planted packages,
then `yarn set resolution` for `refresh`, the patch and the `resolutions` entry; check AC2. (2) The
same for `vuln-yarn-classic`; AC3. (3) Write each catalog from the advisories in OSV; commit; the
owner creates the public repositories (or allows it) and the lead pushes them; pin the revisions.
(4) Write `TestYarnSampleCatalogs` and the gallery rows red. (5) Capture one sample, replay, then
the other (D-6); compare with the catalogs; on a mismatch, D-4's rules or halt conditions decide.
(6) Publish (D-7), regenerate the views, make the tests green, run the checks of the handoff.

**Slice 3.** One Agent run per sample (D-8), then the results page, the sample page sections and
§13.

---

## 8. Halt conditions

1. The owner has not confirmed D-1, or picks B or C: this specification is updated first.
2. Audit's class, scope or members for a planted case differ from the catalog, and the cause is
   not a pin to change under D-4's rules: a product bug goes to its own PR; anything else to the
   owner.
3. The Agent holds a project, or `finish` is refused for an association that no plan can clear.
4. A run threatens the machine (memory or time guard), or needs a paid call.
5. A public repository would need anything besides code, the catalog and a README.

---

## 9. Definition of done

- [ ] D-1 confirmed and recorded; both repositories public and pinned (AC1 to AC3).
- [ ] Slice 2: AC4 to AC8, the handoff's gates, Fable review fixed, under 50 counted files.
- [ ] Slice 3: AC9 and AC10, Fable review fixed.

---

## 10. Open questions

1. **App choice (D-1):** A, B or C, and the two repository names.
2. **`-fixed` repositories:** does the owner want `vuln-yarn-berry-fixed` and
   `vuln-yarn-classic-fixed` for the Agent's draft PRs, or a local `finish` only?
3. **`no-fix` (D-4):** an unused package lets `finish` succeed. A used package with no fix would
   show a `replace` decision but needs a design and blocks `finish`; the default is unused.

---

## 11. Run log protocol

Append to `.zazz/ephemeral/audit-yarn-run-log.md`: the owner's answers, build transcripts,
captures, the raw digests' command lines, mismatches and each Agent run. §13 and the results page
are the tracked record.

---

## 12. Agent implementation prompt

```text
You are the [opus] implementer of Dependency Audit 24, slice <2|3> (issue #407), in the
audit-reports-refined worktree on branch <branch>. Verify pwd, branch, status and the worktree
list first. Read .zazz/specifications/audit/24-yarn-samples.md and its §1 reading for the slice.
Load spec-driven. Work test-first by §7 and keep §2's invariants. Stop at a halt condition of §8
and report it. Commit with an [AUDIT] or [DOC] prefix; never push, merge or force-push. Start no
agents. Report the AC table with evidence.
```

---

## 13. Implementation and review change log

No changes recorded.
