# Dependency Audit 22: Yarn fix commands and lifting the Agent's Yarn hold — Deliverable Specification

**Worktree / branch:** `audit-reports-refined`; slice 0 on `audit-yarn-commands-spec`, slices 1 to 3
on the stacked branches `audit-yarn-commands-harness`, `audit-yarn-commands-audit` and
`audit-yarn-commands-agent`
**Feature:** Dependency Audit (`audit/`) and Zazzles Agent (`agent/internal/intake/`,
`agent/internal/control/`)
**Milestone:** [Dependency Audit series](README.md), specification 22; issue #397
**Deliverable:** Yarn fix commands for Yarn 1 and Yarn 4, each confirmed by a recorded run of real
Yarn, and the Agent planning, applying and verifying Yarn work
**Deliverable Owner:** zazzles owner
**Delivery topology:** single-lane stack of four branches, one draft PR each ([§3](#3-scope))
**Integration branch:** `stage`
**Merge policy:** PR review required. Agents commit and push feature branches only
**Drafted:** 2026-12-21, from #397 and [06 §10](06-yarn.md#10-open-questions) (owner decision 1 of
2026-12-21)
**Run log:** `.zazz/ephemeral/audit-yarn-run-log.md` (local, not committed)
**Execution tracking:** local run log and the PR evidence
**Companion skills for implementation:** `spec-driven`, `doc-check`, `pr-builder`
**Evaluator change:** none. `candidate_evaluation_version` stays 11; one later PR raises it to 12
(owner decision 3, 2026-12-21). npm, pnpm, Python and PHP results and goldens keep their bytes.

---

## 0. Capability

Audit prints fix commands for a Yarn project, as it does for npm and pnpm, but only the commands
that real Yarn was seen to carry out exactly. An opt-in harness runs each candidate command with
Yarn 1.22 and Yarn 4.19 on small projects served by a local test registry, with scripts off and
no other network. It records what each command did to `yarn.lock` and `package.json`. The
recorded results are committed as data, and an ordinary test checks them on every run without
Yarn. A command is written only where its record says Yarn moved exactly the named package to the
target and nothing else.

The Agent then admits Yarn at its recommendation gate. A plan may change `yarn.lock`, the Agent
applies the printed commands with scripts off and verifies the result as it does for npm, and
`finish` can succeed for a repository with a Yarn project. Held targets stay in the signed
objective, as the owner decided on 2026-12-21: the hold is lifted, the objective is not narrowed.

---

## 1. Required reading

### 1.a Series and standards

- [Series index](README.md) and [06 Yarn](06-yarn.md): D-2 (helpers), D-4 (the reader), D-7
  (members), D-8 (`resolutions`), D-9 (release age), D-10 (no commands; the verification this
  specification does), D-11 (the hold) and [§10](06-yarn.md#10-open-questions) (owner decision 1).
- [13 per-dependency digest §7](13-agent-ready-output/03-per-dependency-digest.md#7-verification-scenarios-and-the-template-integration-check):
  the npm and pnpm template check this harness follows.
- [Spec hygiene](../../standards/spec-hygiene.md), [PR slices](../../standards/pr-slices.md#plan-the-slices-before-implementation),
  [testing](../../standards/testing.md), [project preferences](../../standards/project-preferences.md)
  and [AGENTS.md](../../../AGENTS.md), including its rule on live calls and credentials.

### 1.b Code to trace

Function names are the stable reference; line numbers move.

| Topic | Where |
| --- | --- |
| Template table | `Confirmations`, `confirmed` and `allows` in `audit/internal/digest/commands.go` (`confirmed` at line 48) |
| Templates | `installCommand`, `removeCommand`, `refreshCommand`, `overrideCommands`, `scopedOverrideCommands`, `memberDir`, `exactPin` in `digest/commands.go`; each opens with `cc.tool != "npm" && cc.tool != "pnpm"` and returns `commandNotImpl` |
| Override members | `overrideMember` in `digest/commands_plan.go` (the same tool check at line 93), `assignCommands` |
| Reasons | `commandNotImpl` (`template_not_implemented`) and `commandUnverified` (`template_unverified`) in `digest/ids.go` |
| Project context | `commandContext` in `digest/commands.go` (tool name and version from `project.Tool`, so a Yarn project gets `osv-scanner` today) |
| Digest input | `ProjectInput` in `digest/input.go`; built in `digest_output.go` of `audit/cli` (lines 80 to 85) |
| npm and pnpm check | `commands_integration_test.go` (build tag `pmintegration`): `stubRegistry`, `isolated`, `runIn`, `TestTemplatesIntegration` |
| Opt-in pattern | `TestSBOMGallery` in `audit/internal/sbom/gallery_test.go`: an input variable runs the expensive part, `ZAZZLES_UPDATE_SBOMS=1` rewrites the saved file, and the cheap check of the saved file always runs |
| Yarn line evidence | `project.tool.pinned` (the `packageManager` value, `detect.go`); the saved `yarn.lock` (`yarnlock.Read`: `Format`, `Version`); `yarnPackageManager` in `audit/cli/yarn.go` |
| Yarn version order of #410 | `yarnDefaultSource` in `audit/cli/recommendation_release_age.go`: `yarnPath` first, then the `packageManager` pin, then lockfile metadata 10 (PR #410, not merged) |
| Protocol declarations | `CopySelector` in `audit/internal/parse/pnpm/copies.go` keeps `npm:` and `workspace:` selectors and empties every other protocol; `subjectFor` in `digest/project.go` makes a subject with an empty range opaque (`opaqueAt`, line 329) |
| Committed Yarn settings | The `registry_policy` roles for `.yarnrc.yml` and `.yarnrc` in `intake/binding.go` (line 278) |
| Agent gate | `heldEcosystem` (`intake/recommendations.go:129`), its case at line 150 and the admitted list at line 166; the strategy hold in `intake/associations.go:97` |
| Plan paths | `validatePlan` in `agent/internal/control/work.go` (the list at line 40) and `TestValidatePlan` |
| Agent journey | `TestSignedAuditJourney` and `frozenFixture` in `agent/cli/journey_test.go`; `yarnRequestWith` and `fakeYarnScanner` in `agent/internal/intake/yarn_test.go` |

### 1.c Measured before drafting (2026-12-21)

On this machine: Yarn `1.22.22` (`yarn` on the path), Yarn `4.19.0`
(`COREPACK_ENABLE_DOWNLOAD_PROMPT=0 COREPACK_ENABLE_NETWORK=0 corepack yarn@4`, from Corepack's
cache with network off), Node `24.21.0`, npm `12.2.0`. A throwaway Go stub registry on
`127.0.0.1` served invented packages (`zz-parent` depends on `zz-child@^1.0.0`; `zz-other` on
`zz-child@~1.0.0` and `zz-leaf@^1.0.0`; `zz-tool`; `@zz-scope/pkg`) in two phases: the 1.0.0
releases, then newer ones (`zz-child` 1.0.1 and 2.0.0, `zz-parent` 1.1.0, `zz-leaf` 1.0.1 and
others). Every run used a scratch home, cache and global folder, scripts off, and the stub as the
only registry. Each command ran on a copy of the phase-one project after phase two was published.

**Yarn 1.22.22** (`--ignore-scripts --non-interactive`):

| Command | Lockfile | Manifest |
| --- | --- | --- |
| `yarn add zz-parent@^1.1.0` | Only `zz-parent` moved, to 1.1.0 | Range `^1.1.0` |
| `yarn add --dev zz-tool@^1.1.0`, and the same without `--dev` | Only `zz-tool` moved | Stays in `devDependencies` either way |
| `yarn add --exact @zz-scope/pkg@1.0.1` | Only that package moved | `1.0.1` |
| `yarn upgrade zz-parent@1.1.0` | Only `zz-parent` moved | Range rewritten to `1.1.0` |
| `yarn upgrade zz-parent` (a declared dependency, no version) | `zz-parent` moved, **and** the entry `zz-child@^1.0.0` split off and moved to 1.0.1 | Unchanged |
| `yarn upgrade zz-child` (transitive, not declared) | Unchanged (exit 0) | Unchanged |
| `yarn upgrade --pattern zz-child` | Unchanged | Unchanged |
| `yarn add zz-child@^1.0.0` then `yarn remove zz-child` | Unchanged: the add reused the locked 1.0.0 | Back as it was |
| Delete the `zz-child@^1.0.0, zz-child@~1.0.0` block, then `yarn install` | Only that block moved, to 1.0.1; `zz-leaf` stayed 1.0.0 | Unchanged |
| `yarn remove zz-tool` | Only the `zz-tool` entry removed | Declaration removed |
| `npm pkg set 'resolutions.zz-child=1.0.1'`, then `yarn install` | The `zz-child` block became `zz-child@1.0.1, zz-child@^1.0.0, zz-child@~1.0.0` at 1.0.1 | `resolutions` added |
| The same with `resolutions[@zz-scope/pkg]=1.0.1` for a **declared** dependency | A dangling `@zz-scope/pkg@1.0.1` entry was added; the declared `@zz-scope/pkg@^1.0.0` stayed at 1.0.0 | `resolutions` added |

**Yarn 4.19.0** (`--mode=update-lockfile`; Yarn writes `__metadata.version: 10`):

| Command | Lockfile | Manifest |
| --- | --- | --- |
| `yarn up -R zz-child` | Only `zz-child` moved, both descriptors (`^1.0.0`, `~1.0.0`) to 1.0.1 | Unchanged |
| `yarn up -R zz-child zz-leaf` | Only those two moved | Unchanged |
| `yarn up -R zz-parent` (declared) | Only `zz-parent` moved, within `^1.0.0` | Unchanged |
| `yarn up -R 'zz-child@^1.0.0'` | Refused: "Ranges aren't allowed when using --recursive" | — |
| `yarn up 'zz-child@^1.0.0'` (transitive) | Refused: the pattern matches no workspace dependency | — |
| `yarn up zz-parent@^1.1.0`, `yarn up zz-parent@1.1.0`, `yarn up zz-parent` | Only `zz-parent` moved | Range written as given (`^1.1.0`, `1.1.0`); the bare form wrote `^1.1.0` |
| `yarn add zz-tool@^1.1.0` without `-D` on a development dependency | Only `zz-tool` moved | Stays in `devDependencies` |
| `yarn set resolution 'zz-child@npm:^1.0.0' npm:1.0.1` | The block split; only the `^1.0.0` descriptor moved | Unchanged (lockfile only) |
| `yarn remove zz-tool` | Only the `zz-tool` entry removed | Declaration removed |
| `npm pkg set 'resolutions[zz-child]=1.0.1' 'resolutions[@zz-scope/pkg]=1.0.1'`, then `yarn install` | Both moved, the declared `@zz-scope/pkg` included; block keys became `zz-child@npm:1.0.1` and `@zz-scope/pkg@npm:1.0.1` | `resolutions` added |

`--mode=update-lockfile` links nothing and so runs no script, but still writes
`.yarn/install-state.gz`. `yarn up` in 4.19.0 lists `--no-time-gate`, the switch that skips the
release-age gate.

**Workspace members** (root `zz-root` with `workspaces: ["packages/*"]`; members `zz-a` and `zz-b`
each declare `zz-parent@^1.0.0`; `zz-b` also `zz-tool` for development):

| Command | Yarn 1.22.22 | Yarn 4.19.0 |
| --- | --- | --- |
| `yarn --cwd packages/a add zz-parent@^1.1.0` | Only `zz-a`'s manifest changed; a new `zz-parent@^1.1.0` entry, `zz-b` kept 1.0.0 | Same |
| `yarn workspace zz-a add zz-parent@^1.1.0` | Same as `--cwd` | Same as `--cwd` |
| `yarn add zz-leaf@^1.0.1` at the root | Refused: needs `-W` | Root changed |
| `yarn add -W zz-leaf@^1.0.1` | Root changed (and the `workspaces` array reformatted) | Refused: `-W` is not an option |
| `yarn workspace zz-b remove zz-tool` | Removed; `zz-b` keeps `"devDependencies": {}` | Removed |
| `yarn up zz-parent@^1.1.0`, at the root or as `yarn workspace zz-a up` | — | **Both** members' manifests changed |
| `yarn up -R zz-child` | — | Only `zz-child` moved, project-wide |

**Running the wrong line.** Yarn 1 in a Berry project with no `packageManager` and no `yarnPath`
failed with an exception and left `yarn.lock` unchanged (superseded, see
[§13](#13-implementation-and-review-change-log) slice 1: with Yarn 4's command text it exited 0
and rewrote the lockfile as v1). Yarn 4 in a v1 project ignored the
project's `.yarnrc`, used its own default registry, failed there and left the lockfile as it was.
What a successful Yarn 4 run does to a v1 lockfile was not measured.

**Isolation, measured with a canary** (a registry of `https://registry.example.invalid`, a name
that cannot resolve, with the stub as proxy, so a request routed through the stub shows as a
refused `CONNECT`):

- Yarn 4.19.0 ignores `HTTPS_PROXY`. During drafting one Yarn 4 run in a v1 copy with no
  `.yarnrc.yml` sent its requests straight to the public Yarn registry and got 404 for the
  invented names; nothing else was sent. With `YARN_HTTPS_PROXY` and `YARN_HTTP_PROXY` set to the
  stub, the canary reached the stub as a refused `CONNECT`.
- Yarn 1.22.22 does not route through `HTTPS_PROXY` either. With `https-proxy` and `proxy` in the
  scratch `.yarnrc`, the canary reached the stub as a refused `CONNECT`.
- With the stub as the registry, no run of either line asked for another host.

During drafting Corepack ran from the user's own cache, read-only, with network off. **Not
measured, and confirmed by the harness before any template relies on it:** that Yarn 1 reads
`registry`, `https-proxy` and `proxy` from a `.yarnrc` in `HOME`; that Yarn 1 honors
non-interactivity from the environment alone; that Yarn 4's `add`, `up -R` and `remove` succeed
under `CI=true`, which turns on immutable installs; that `yarn install --mode=update-lockfile
--no-immutable` applies a new `resolutions` entry under `CI=true`; the remove of a root
dependency in a Yarn 1 workspace project; the override in a workspace project; what a Yarn 4 run
does to a v1 lockfile when it reaches the registry; that Yarn 4 and npm, with a proxy set, send
their plain-HTTP requests for the stub in proxy form (an absolute URI) and accept the stub's
answer to it.

---

## 2. Invariants

1. **A command is written only from a confirmation.** A Yarn template has a command only for a
   Yarn line whose committed records say real Yarn moved exactly the named package to the target
   ([D-4](#d-4--the-confirmation-record-and-the-delta-rule)). A template with a failed case on a
   line gives `template_not_implemented` there; a template Audit has, on a Yarn major that was
   not run or a line Audit cannot tell, gives `template_unverified` ([D-7](#d-7--what-stays-without-a-command)).
2. **Yarn never runs by default.** No test, CI job or Audit command starts Yarn, Corepack or npm
   unless `ZAZZLES_YARN_HARNESS=1` is set. Audit itself never runs Yarn
   ([06 invariant 1](06-yarn.md#2-invariants)).
3. **The harness reaches only its stub.** Every request of every process goes to a local
   `httptest` registry; any other host fails the line; scripts never run; no file is written
   outside the test's temporary directories, except `audit/testdata/yarn-commands/` when
   `ZAZZLES_UPDATE_YARN_CONFIRMATIONS=1` is set; the user's Corepack cache is not changed
   ([D-2](#d-2--isolation)).
4. **Committed results, not binaries.** The repository holds the records and the fixture files,
   never Yarn, Corepack's cache or a tarball.
5. **Existing output keeps its bytes.** Every npm, pnpm, Python and PHP golden and sample stays
   as it is, and so does every published sample, `capital` included. No saved field is added; no
   schema version changes.
6. **The signed objective is not narrowed** (owner decision 1, 2026-12-21). A held Yarn project's
   affected copies stay in it, and `finish` keeps meaning that nothing in the objective is still
   affected.
7. **Invented names, no machine paths.** Code, fixtures, tests and the rules pages use invented
   package names only (`zz-` and `@zz-scope/`), no sample-application name and no absolute path.

---

## 3. Scope

### Review shape

Four stacked draft PRs. Slice 0 is this specification, reviewed by Fable before any code. Each
later slice has one review concern: what Yarn does (data), what Audit prints, what the Agent does.

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary checks |
| --- | --- | --- | ---: | --- | --- |
| 0. Specification | `audit-yarn-commands-spec` | `audit-yarn-default-age` (PR #410) until it merges, then `stage` | 2 | none | `mdlint` and the docguard tests pass; reviewed before slice 1 starts |
| 1. Harness and recorded confirmations | `audit-yarn-commands-harness` | `audit-yarn-commands-spec` | 11 | Slice 0 reviewed | `TestYarnConfirmations` passes offline without Yarn; the records cover every case of the [case table](#7-test-strategy) for both lines; no Audit output changes |
| 2. Audit templates | `audit-yarn-commands-audit` | `audit-yarn-commands-harness` | 19 | The records of slice 1 | Every confirmed case's command is printed byte for byte; every other Yarn case has its reason; npm, pnpm and sample outputs unchanged |
| 3. Agent gate, plans and journey | `audit-yarn-commands-agent` | `audit-yarn-commands-audit` | 15 | The commands of slice 2 | A Yarn project on a confirmed line is admitted; `TestSignedYarnJourney` reaches `finish` on both lines; held cases keep `yarn_commands_unverified` |

Counts follow `tools/prsize` and `.zazz/settings.yaml`: files under a `testdata` directory are
fixtures, counted apart (slice 1 writes about 40: manifests, before and after lockfiles, the
records and a README; slice 2 may change Yarn goldens under `audit/testdata/`), and the copy of a
schema in `docs/audit/schema/` is a mirror of `audit/schema/`, not counted while identical.
Slice 1 owns the record format and the fixtures; slices 2 and 3 only read them. Slice 2 owns the
one shared function both modules use, `yarnlock.Line` ([D-5](#d-5--the-yarn-line-from-saved-evidence)).

**While only part of the stack is on `stage`:**

| Merged through | A Yarn project on `stage` |
| --- | --- |
| Slice 0 or 1 | As today: no command (`template_not_implemented`); the Agent holds it. Slice 1 adds data and tests only |
| Slice 2 | Audit prints the confirmed commands and the line they are for. The Agent still holds the project, so no Agent work follows from them yet |
| Slice 3 | The Agent admits a project on a confirmed line, plans and applies Yarn work, and can reach `finish` |

Each state is consistent and reports no less than `stage` does now. Each branch gets one
independent review and its fixes before the next branch is opened
([PR process](../../standards/pr-process.md#review-before-stacking)).

### Strict scope constraint

Code under `internal/yarnlock/`, `audit/internal/digest/`, `audit/cli/`,
`agent/internal/intake/`, `agent/internal/control/` and `agent/cli/` (tests only); data under
`audit/testdata/`; documentation in the files below. Nothing under `scan/`.

### In scope

**Slice 0 — specification (2 counted)**

| Path | New / Modified | Counted | Reason |
| --- | --- | ---: | --- |
| `.zazz/specifications/audit/22-yarn-commands.md` | New | 1 | This contract |
| `.zazz/specifications/audit/README.md` | Modified | 1 | Its row in the series index |

**Slice 1 — harness and recorded confirmations (11 counted)**

| Path | New / Modified | Counted | Reason |
| --- | --- | ---: | --- |
| `audit/internal/digest/registry_stub_test.go` | New | 1 | `stubRegistry` with reproducible archives and its own-origin tunnel, `isolated` and `npmSettings`, moved out of the tagged file so both checks use them (no build tag) |
| `audit/internal/digest/commands_integration_test.go` | Modified | 1 | Uses the moved helpers; its behavior and tag stay as they are |
| `audit/internal/digest/yarn_harness_test.go` | New | 1 | `TestYarnHarness` (opt-in): its steps, the canaries, the runner and the record writer; built on Unix only (`//go:build unix`) for process groups |
| `audit/internal/digest/yarn_harness_other_test.go` | New | 1 | `TestYarnHarness` on every other system: it fails when `ZAZZLES_YARN_HARNESS` is set, because nothing can run there (`//go:build !unix`) |
| `audit/internal/digest/yarn_env_test.go` | New | 1 | `yarnEnv`, the sandbox profile, the tools and the preconditions; `TestYarnEnv` and `TestYarnStubRefuses` (always; Unix only) |
| `audit/internal/digest/yarn_cases_test.go` | New | 1 | The two registry phases, the fixtures and the case table (no build tag) |
| `audit/internal/digest/yarn_delta_test.go` | New | 1 | The delta and entry-delete rules; `TestYarnLockDelta` and `TestYarnEntryDelete` (always, no build tag) |
| `audit/internal/digest/yarn_manifests_test.go` | New | 1 | The manifests' declarations and layout; `TestYarnManifestLayout` (always, no build tag) |
| `audit/internal/digest/yarn_confirmations_test.go` | New | 1 | The record and its encoding; `TestYarnConfirmations` (always, no build tag) |
| This specification's change log; the series index state | Modified | 2 | State |
| `audit/testdata/yarn-commands/` (`README.md`, `confirmations.json`, one folder per fixture of D-3) | New | fixtures | The recorded data |

**Slice 2 — Audit templates (19 counted)**

| Path | New / Modified | Counted | Reason |
| --- | --- | ---: | --- |
| `internal/yarnlock/line.go`, test | New | 2 | `Line`, `LineConflict`, `CommandLines`, `PinVersion` and `ReleaseVersion` (D-5), shared by Audit and the Agent |
| `audit/cli/recommendation_release_age.go` | Modified | 1 | `yarnDefaultSource` reads the pin and the release name through `internal/yarnlock`; its patterns move there unchanged |
| `audit/internal/digest/commands.go`, `commands_plan.go`, `input.go`, `header.go` | Modified | 4 | The Yarn templates, keyed on the tool `yarn` and the line (D-6 to D-10) |
| `audit/internal/digest/commands_yarn_test.go` | New | 1 | `TestYarnCommandsMatchConfirmations`, `TestYarnCommandReasons` |
| `audit/cli/digest_output.go`, `audit/cli/yarn.go`, `audit/cli/yarn_test.go` | Modified | 3 | `ProjectInput.YarnLine` from the saved lockfile and pin; `yarnPackageManager` uses `LineConflict`; `TestYarnDigestCommands` |
| `audit/schema/zazzles.audit.dependency.v1.schema.json` | Modified | 1 | Descriptions of `commands` and `command_reason` name Yarn; its `docs/audit/schema/` copy is a mirror |
| `docs/audit/reference/rules/planning.md`, `reference/rules/reasons.md`, `reference/records.md`, `reference/rules/ecosystems.md`, `rules.md` | Modified | 5 | [D-14](#d-14--user-and-agent-pages) |
| This specification's change log; the series index state | Modified | 2 | State |

**Slice 3 — Agent gate, plans and journey (15 counted)**

| Path | New / Modified | Counted | Reason |
| --- | --- | ---: | --- |
| `agent/internal/intake/recommendations.go`, `associations.go`, `binding.go`, `yarn_test.go` | Modified | 4 | The gate by line, `yarnPath`, zero-install and offline-mirror checks, the two held reasons (D-11) |
| `agent/internal/control/work.go`, `work_test.go` | Modified | 2 | `yarn.lock` joins the plan list (D-12) |
| `agent/cli/yarn_journey_test.go` | New | 1 | `TestSignedYarnJourney` (AC15) |
| `agent/assets/remediate/references/recommendations.md`, `dependencies.md` | Modified | 2 | How the Agent applies and verifies Yarn work (D-13) |
| `docs/agent/running-a-remediation.md`, `docs/agent/how-it-works.md` | Modified | 2 | The hold becomes the admission rule |
| `.zazz/specifications/audit/06-yarn.md` (D-10, D-11 status), this change log, the series index, `.zazz/project/implementation-plan.md` | Modified | 4 | State |

A file the slice needs and that is not listed MAY be added when it serves the slice's own
concern (in slice 3, for example, `selectors.go` or `versions.go` of the intake if the
committed-file reads of D-11 need them); the run log names it. A slice that such additions bring
to `warn_files_per_pr` is re-planned (halt condition 9).

### Out of scope

- **Bun** (#398), and **local and git Yarn dependencies** (#400, stacked after this).
- **Yarn 2, Yarn 3 and Yarn 5 or later.** Their projects get `template_unverified` and stay held.
  A later run of the harness with another Yarn major adds it.
- **A version-scoped `resolutions` key.** Yarn matches a key against the declared range, not the
  installed version, so npm's `overrides[<name>@<from>]` has no Yarn equivalent (D-7). Amended
  2026-12-22: npm matches its key the same way, and that template is removed for npm too
  ([13/03](13-agent-ready-output/03-per-dependency-digest.md#command-templates)).
- **Plug'n'Play and zero-install files in a plan** (`.pnp.cjs`, `.pnp.loader.mjs`, `.yarn/cache/`,
  `.yarn/install-state.gz`, `.yarn/unplugged/`) and `.yarnrc.yml` or `.yarnrc` changes (D-12).
- **Republishing the `capital` sample** and the sentence in `docs/audit/README.md` that its Yarn
  frontend has no fix commands. The gallery keeps its bytes (D-10); the Yarn samples of #407 and
  the evaluator raise to 12 regenerate the samples.
- **The Yarn samples of #407.** They follow this stack.
- **Running Yarn in CI**, and any download of a Yarn release.

---

## 4. Decisions

Decisions are lead defaults by the documented rules unless marked **(owner)**, open to the
owner's revision. The three the first draft left as questions were decided in review r1
([§10](#10-open-questions)).

### D-1 — An opt-in harness, committed results, and a check that always runs (owner: opt-in)

**Decision.** The harness is `TestYarnHarness` in `audit/internal/digest/yarn_harness_test.go`,
an ordinary test (no build tag) that does nothing unless `ZAZZLES_YARN_HARNESS=1` is set:

```sh
ZAZZLES_YARN_HARNESS=1 go test -count=1 -run TestYarnHarness -v ./audit/internal/digest/
ZAZZLES_YARN_HARNESS=1 ZAZZLES_UPDATE_YARN_CONFIRMATIONS=1 go test -count=1 -run TestYarnHarness ./audit/internal/digest/
```

With the first variable it runs every case of the [case table](#7-test-strategy) on both lines
and compares each outcome with the committed record. In both modes every case runs on a
before-lockfile built in the same run (phase one of [D-3](#d-3--fixtures)), never on a committed
one: the committed v1 lockfiles name the public registry, and the stub's port changes per run. The comparison ignores `date`,
`yarn_version`, `node_version` and `npm_version`, and logs any version that differs from the
record so a run on another release is visible; any other difference fails the test. With the
second variable it rewrites `audit/testdata/yarn-commands/confirmations.json` and the recorded
lockfiles. Both Yarn lines must be present: a missing line fails the test with its name, so a
record is never written from half a run.

**The record's text is what runs.** Each case's `commands` are run verbatim through `sh -c`, one
line at a time, with stdin closed. The only substitution is the executable: a `bin/` directory
first on `PATH` holds `yarn` and `npm` shims that start the line's Yarn and the found npm. A
command the digest would print is therefore exactly the command that was confirmed. Flags that
exist only to make the harness run unattended do not appear in a recorded command; they come from
the environment (D-2).

`TestYarnConfirmations` always runs, needs no Yarn and no network, and checks the committed data
(AC3). This mirrors `TestSBOMGallery`: one variable runs the costly part, one rewrites the file,
and the check of the saved file runs every time.

**Why.** The owner asked for an opt-in run like `ZAZZLES_UPDATE_SBOMS=1` and no CI dependency on
Yarn (#397). A plain test with a variable, unlike the `pmintegration` tag of the npm and pnpm
check, keeps the always-on check of the data in the same file and compiled in CI.
**Rejected alternative.** A second build-tagged file: lost because the consistency check would
then never run in CI.

### D-2 — Isolation

**Decision.** One function, `yarnEnv(t, line, registry)`, builds the whole environment and the
temporary `HOME` for every Yarn, Corepack and npm process of a line: the canaries and every case.
Nothing is inherited but `PATH`, and the shim directory comes first on it. Each case runs in a
fresh copy of its fixture in `t.TempDir()`.

| Setting | Yarn 1 | Yarn 4 | npm |
| --- | --- | --- | --- |
| Home, caches, global folder | `HOME`, `XDG_*`, `YARN_CACHE_FOLDER` in the temporary home | `HOME`, `YARN_GLOBAL_FOLDER`, `YARN_CACHE_FOLDER`, `YARN_ENABLE_GLOBAL_CACHE=0` in the temporary home | As `isolated` in `commands_integration_test.go`: empty user and global configs, scratch cache |
| Temporary files | `TMPDIR`, `TMP` and `TEMP` in the temporary home | The same | The same |
| Registry | `registry` in `$HOME/.yarnrc`, and `npm_config_registry` | `YARN_NPM_REGISTRY_SERVER` (it wins over any file) and `YARN_UNSAFE_HTTP_WHITELIST=127.0.0.1` | `npm_config_registry` |
| Proxy (the guard) | `https-proxy` and `proxy` in `$HOME/.yarnrc` | `YARN_HTTPS_PROXY`, `YARN_HTTP_PROXY` | `npm_config_https_proxy`, `npm_config_proxy`, `HTTPS_PROXY` |
| npm configuration | `npm_config_userconfig` and `npm_config_globalconfig` set to empty files | The same | The same |
| Scripts | `--ignore-scripts` in the command | `YARN_ENABLE_SCRIPTS=0`; `--mode=update-lockfile` in the command, which links nothing | `pkg set` runs none |
| Unattended | `CI=true`, stdin closed (to confirm in the harness that Yarn 1 then never prompts); `disable-self-update-check true` in `$HOME/.yarnrc` | `CI=true`, `YARN_ENABLE_TELEMETRY=0`, stdin closed | `npm_config_update_notifier=false`, stdin closed |
| Corepack | `COREPACK_ENABLE_NETWORK=0`, `COREPACK_ENABLE_DOWNLOAD_PROMPT=0`, `COREPACK_ENABLE_AUTO_PIN=0`, `COREPACK_ENABLE_STRICT=0`, `COREPACK_DEFAULT_TO_LATEST=0`, and the private `COREPACK_HOME` | The same | The same |

`yarnEnv` takes from `isolated` only its npm settings and never its `COREPACK_HOME`, which
points at the user's cache (`commands_integration_test.go`, line 182): every process of both
lines and every npm process gets the private `COREPACK_HOME` below.

**Yarn from a private Corepack home.** The harness copies the newest cached `1.x` and `4.x`
releases from the user's Corepack cache (`COREPACK_HOME` when set, else Corepack's default folder)
into a `COREPACK_HOME` inside the temporary home and runs `corepack yarn@<that version>` for each
line; the `yarn` on the path is itself Corepack's shim. The user's cache is only read: AC2 lists
it before and after. No release is ever downloaded.

**Guards beyond the table.** The harness runs only on macOS, where every process, `node --version`
included, runs under `sandbox-exec` with a profile that denies network connections other than to
the stub's port on the loopback address, file writes outside the harness's temporary folder, and
writes to the shims and the profile itself. It fails closed: on macOS without
`/usr/bin/sandbox-exec`, and on any other system, `TestYarnHarness` fails when
`ZAZZLES_YARN_HARNESS` is set and runs nothing, and a path that would need quoting in a shim or the
profile fails it too. The records are measured on macOS under `sandbox-exec` only. Yarn 1's home `.yarnrc` also sets `ignore-scripts true`, and npm gets
`npm_config_ignore_scripts=true`, so a command without the flag (the `wrong-line` case that runs
Yarn 4's text with Yarn 1, which then links) runs no script either. `ZAZZLES_YARN_HARNESS=canary`
runs only the preconditions and the first canaries.

**Preconditions, in order, before the first canary of a line:**

1. No ancestor of the scratch directory holds `.yarnrc`, `.yarnrc.yml`, `.npmrc`,
   `package.json` or `yarn.lock`, and neither `/etc/yarnrc` nor `/etc/yarn/config` exists; one
   that does fails the run before the canary, because Yarn and npm read upward and Yarn 1 reads
   both system files.
2. `yarn --version` through the shim starts with `1.` for Yarn 1, and with `4.` for Yarn 4;
   otherwise the harness halts (halt condition 3).

**Canaries.** Each line runs a canary first and last: in its own scratch project with its own
`package.json` and `yarn.lock`, built by `yarnEnv` with the registry
`https://registry.example.invalid/` instead of the stub, one `yarn add 'zz-canary@^1.0.0'`. It
must reach the stub as a refused `CONNECT` to `registry.example.invalid`. If the first canary is
not recorded, no case of that line runs; if the last is not, every record of that line is
discarded and the line fails (halt condition 1).

**The stub.** `httptest.NewServer` on `127.0.0.1`, serving packuments with publish times in 2020
and tarballs packed in the test. Archives are reproducible: entries in a fixed order with a fixed
modification time, mode and owner, and a gzip header with no name, a zero time and a fixed
operating-system byte, so integrity hashes and Yarn 4 checksums are the same on every run. The
stub answers a proxy-form request (an absolute URI) for its own origin as it answers the plain
one, and tunnels a `CONNECT` to its own origin back to itself, because the proxy settings above
also send the stub's own plain-HTTP requests through it: measured in slice 1, Yarn 1 sends them in
proxy form and Yarn 4 through a `CONNECT`. Any request for another host, a `CONNECT` included,
is refused and recorded; a recorded one other than a canary fails the line. Yarn's own release-age gate stays at its default, so the runs show
the commands work under it.

**Why.** Yarn 4 ignores `HTTPS_PROXY`, and a run without a registry of its own reached the public
registry during drafting ([§1.c](#1c-measured-before-drafting-2026-12-21)). Putting the Yarn 1
settings in `$HOME/.yarnrc`, built by the same function for every process, means a case cannot run
with a guard the canary did not prove; the last canary proves the guard still held at the end.

### D-3 — Fixtures

**Decision.** `audit/testdata/yarn-commands/` holds, per fixture, the input manifests and the
before lockfile of each line, and per case the after lockfile, all written by real Yarn.
The committed before lockfile is a record, not an input: in both modes the harness rebuilds it
each run (phase one, below) and runs the cases on that fresh file.

| Fixture | Holds | Used by |
| --- | --- | --- |
| `app` | One package declaring `zz-parent@^1.0.0` (needs `zz-child@^1.0.0`), `zz-other@^1.0.0` (needs `zz-child@~1.0.0`, `zz-leaf@^1.0.0`, `zz-dot.js@^1.0.0`), `@zz-scope/pkg@1.0.0` (exact), `zz-second@1.0.0` (needs `zz-child@0.9.0`), `zz-opt@^1.0.0` optional and `zz-tool@^1.0.0` for development | Every root case |
| `workspaces` | Root `zz-root` with `packages/*`, declaring `zz-leaf@^1.0.0` and `zz-tool@^1.0.0` for development; members `zz-a` and `zz-b` both declare `zz-parent@^1.0.0`; `zz-b` also `zz-tool@^1.0.0` for development | Every member and root-of-workspace case |
| `journey` | One package with one vulnerable transitive copy (`zz-child@1.0.0` through `zz-parent@^1.0.0`) that a refresh clears and one vulnerable direct copy (`zz-tool@1.0.0`, declared `~1.0.0` so its fix 1.1.0 is outside the range) that an install clears | AC10, AC15 |

So `zz-child` has two locked versions in `app` (0.9.0 and 1.0.0), and `zz-leaf` and `zz-dot.js`
one each. Two registry phases, as measured: in phase one the stub serves the 1.0.0 releases (and
`zz-child` 0.9.0), and the line's Yarn writes each fixture's before lockfile from its manifests
(`yarn install`, scripts off); in phase two it adds the 1.0.1, 1.1.0 and 2.0.0 releases and the
cases run on copies of the phase-one project. Manifests are written
indented, two spaces, so a manifest check compares parsed JSON and an unchanged file stays
byte-equal.

Only what is written to `audit/testdata/` or compared with it has the stub's origin
(`http://127.0.0.1:<port>`) replaced: in a v1 lockfile it becomes
`https://registry.yarnpkg.com`, both in the files the update mode writes and in the fresh files
the compare mode compares; no Yarn ever runs on a rewritten file. This keeps the journey's copies
public to Audit. The README says so, as the [06 fixtures rule](06-yarn.md#5-agent-implementation-rules) asks for any hand edit, and
warns that these lockfiles must never be installed: their integrity hashes belong to the stub's
archives, not to anything that registry serves. A Berry lockfile names no registry and is
recorded as written.

**Why.** Three small projects cover every template, scope and member form. Invented names keep
the stub the only place they exist.

### D-4 — The confirmation record and the delta rule

**Decision.** `confirmations.json` is canonical JSON, sorted by line, template and case:

```json
{
  "schema": 1,
  "records": [
    {
      "tool": "yarn",
      "line": 4,
      "yarn_version": "4.19.0",
      "node_version": "24.21.0",
      "npm_version": "",
      "kind": "template",
      "template": "refresh",
      "case": "refresh-transitive",
      "fixture": "app",
      "member": "",
      "commands": ["yarn up -R --mode=update-lockfile 'zz-child'"],
      "named": ["zz-child"],
      "target": "",
      "result": "confirmed",
      "failures": [],
      "lockfile_delta": [{"name": "zz-child", "from": "1.0.0", "to": "1.0.1"}],
      "manifest_delta": [],
      "date": "2026-12-22"
    }
  ]
}
```

- `kind` is `template` (a digest template case), `guard` (a subject the digest refuses a command
  for; expected to fail, so the guard is justified), `procedure` (a method the Agent follows and
  the digest never prints: `refresh-entry-delete`) or `wrong-line` (an observation of the other
  line's Yarn on a project; never a confirmation).
- `line` is the major of the Yarn that ran. For a `wrong-line` record that is not the line of the
  project's lockfile; the case name says which lockfile it ran on.
- `result` is one of `confirmed` (every rule of the template held), `failed` (a rule broke;
  `failures` lists each in words) or `observed` (a `wrong-line` record only: what Yarn did, its
  exit code and lockfile delta, judged by no rule).
- `npm_version` is set only on a case that runs npm. `member` is the member directory, empty at
  the root. `target` is empty for a refresh, whose target is each range's highest release.
- `manifest_delta` lists each changed declaration by file, section, name, from and to, and a
  `{"file": …, "reformatted": true}` entry when Yarn rewrote the file's layout beyond the
  declaration (measured for `yarn add -W` in Yarn 1, which reformatted the `workspaces` array).
- A recorded after lockfile sits at `<fixture>/<line>/<case>/yarn.lock`.

A template is **confirmed for a line** when every `template` case of it on that line is
`confirmed`. Guard, procedure and wrong-line records do not count for or against a template.

**The delta** is computed by reading both lockfiles with `internal/yarnlock`, and the
declarations before and after. The after declarations are derived, not recorded: they are the
before manifests with the record's `manifest_delta` applied (a `reformatted` entry changes no
declaration), so the offline check of AC3 needs only the committed before manifests, the before
lockfile and the after lockfile.

- An **edge** is a dependency from a source to a dependency name. A source is a manifest, by its
  directory, or a locked package, by its name; the edge's identity is the source and the
  dependency name, so an edge keeps its identity when its source moves to another version and
  when Yarn regroups or rewrites lockfile keys. When a source name is locked at several versions,
  its edges to one dependency name are compared as the set of pairs they resolve to.
- A **pair** is a locked `name@version`. A pair is added only when an edge resolves to it, and
  is removed only when no remaining edge resolves to it.
- An edge of a named package's new version may resolve only to a pair that was locked before or
  to an added pair listed in `lockfile_delta`.

A case is confirmed when every command exits 0, no foreign request was seen, and:

- **install**: the named package's edge from the subject manifest moves to the target; the edges
  of its new version follow the rule above; no other edge changes, and a pair is removed only
  when no remaining edge resolves to it; the manifest changes only in that declaration, in its own section, to the range
  the template wrote (a recorded reformat is allowed and stated);
- **refresh**: every edge of the named packages moves to the highest published version inside its
  own range; no other edge changes; no manifest changes;
- **remove**: the declaration and its edge are gone from the subject manifest (an empty section
  left behind is allowed); exactly the pairs no remaining edge resolves to are removed, so a
  package another manifest still declares keeps its pair (`remove-workspace-root`: `zz-b` keeps
  `zz-tool`); no other edge changes;
- **override**: every edge of the named packages resolves to its target; no other edge changes;
  the root manifest gains exactly those `resolutions` keys.

A refresh that also moves a dependency of the named package fails the rule, as measured for
`yarn upgrade zz-parent` in Yarn 1.

**Why.** Comparing resolved edges, not lockfile keys, survives Yarn's own regrouping of
descriptors (Berry rewrote `zz-child@npm:^1.0.0, zz-child@npm:~1.0.0` to `zz-child@npm:1.0.1` for
a resolution) while still catching any other package that moves. The record carries everything
#397 asks for: tool, Yarn version, template, command text, fixture, the observed delta and the
date.

### D-5 — The Yarn line from saved evidence

**Decision.** `internal/yarnlock` gains:

```go
// Line is the major version of Yarn that installs the project, from its packageManager value
// and its lockfile, or 0 when they disagree or neither tells it.
func Line(l Lock, packageManager string) int

// LineConflict reports a packageManager pin of Yarn whose major the lockfile's format rules out
// (a v1 lockfile and a pin of 2 or later, a Berry lockfile and a pin of 1), and the pin's major;
// yarnPackageManager in audit/cli writes its limit from it.
func LineConflict(l Lock, packageManager string) (major int, conflict bool)

// PinVersion is the version of a packageManager pin of Yarn (yarn@4.19.0, with or without
// Corepack's +hash); ReleaseVersion is the version in a yarnPath release file name
// (yarn-4.19.0.cjs). Both are the patterns of yarnDefaultSource (#410), moved here.
func PinVersion(packageManager string) (string, bool)
func ReleaseVersion(yarnPath string) (string, bool)

// CommandLines are the Yarn majors with confirmed command templates.
var CommandLines = []int{1, 4}
```

The lockfile gives 1 for the v1 format and 4 for Berry at metadata 8 to 10, which only Yarn 4
writes ([06 §1.c](06-yarn.md#1c-measured-before-drafting-2026-12-20)); Berry below 8 gives
nothing (Yarn 2 or 3). A `packageManager` of the form `yarn@X.Y.Z`, with or without Corepack's
`+<hash>` and read by `PinVersion`, gives X. When both give a
major and they differ, or the pin names Yarn without an exact version, `Line` is 0. A pin alone
(Berry below 8) gives its own major, which is then 2 or 3 and has no command.
`LineConflict` is only the format test that `yarnPackageManager` makes today, and
`yarnPackageManager` keeps its limit texts byte for byte, its unreadable-pin limit included. A
metadata-6 Berry lockfile is no format conflict for any pin of 2 or later (today `yarn@4.19.0`
with metadata 6 gives no limit): `Line` is 0 for that pair, through the metadata rule, while
`LineConflict` reports none.

**`yarnPath` and #410.** `yarnDefaultSource` ranks `yarnPath` first because Yarn runs that file.
Audit reads `yarnPath` at capture time only and does not save its version, so the digest's line
comes from the pin and the lockfile. The Agent reads the committed `.yarnrc.yml` it already binds:
a `yarnPath` whose release file names a major other than `Line`, or whose file name gives no
version, holds the project (D-11). Yarn 1's `yarn-path` in a committed `.yarnrc` counts as a
`yarnPath`. The two rules agree whenever `yarnPath`, the pin and the lockfile agree; where they do
not, Audit may print commands for `Line` and the Agent holds. That gap is a known limit with a
Feature issue (§9).

**Why.** A Yarn project's tool is `osv-scanner` (06 D-2), so the table cannot key on the tool's
version as npm's does. The two pieces of saved evidence decide the line without a new saved
field, and one function keeps Audit and the Agent agreeing.

### D-6 — The templates

**Decision.** For a Yarn project `commandContext` sets the tool to `yarn` and the version to
`Line`. The table gains

```go
"yarn": {TemplateInstall: {1, 4}, TemplateRemove: {1, 4}, TemplateOverride: {1, 4}, TemplateRefresh: {4}},
```

or less, as the slice 1 records decide. `<spec>` is the quoted package and range of D-8, and
every package name in a Yarn command is single-quoted, as the existing `pkg set` commands are
(`commands.go`, the override templates):

| Template | Yarn 1 | Yarn 4 |
| --- | --- | --- |
| install, root | `yarn add --ignore-scripts [--dev\|--optional] [--exact] <spec>` | `yarn add --mode=update-lockfile [-D\|-O] [-E] <spec>` |
| install, root of a workspace project | the same with `-W` | the same (Yarn 4 refuses `-W`) |
| install, member | `yarn --cwd <dir> add --ignore-scripts … <spec>` | `yarn --cwd <dir> add --mode=update-lockfile … <spec>` |
| refresh | none (D-7) | `yarn up -R --mode=update-lockfile '<name>'…`, names sorted, once each |
| remove, root | `yarn remove --ignore-scripts [-W] '<name>'` (`-W` at the root of a workspace project, to confirm in the harness) | `yarn remove --mode=update-lockfile '<name>'` |
| remove, member | `yarn --cwd <dir> remove --ignore-scripts '<name>'` | `yarn --cwd <dir> remove --mode=update-lockfile '<name>'` |
| override | `npm pkg set 'resolutions[<name>]=<to>'` for each package in the override group, written to the root `package.json`, then `yarn install --ignore-scripts` | the same `npm pkg set` commands, then `yarn install --mode=update-lockfile --no-immutable` (to confirm in the harness) |

A row that needs two flags (`--dev --exact`, `-D -E`, a section flag with `-W` or `--cwd`)
joins forms each confirmed in its own record, in the order of the table; the composed bytes are
pinned by `TestYarnCommandReasons`, and no record runs the combination (accepted in review r1 of
slice 2).

Yarn 4 uses `yarn add` for an install, not `yarn up`: `yarn up` changes every workspace that
declares the package ([§1.c](#1c-measured-before-drafting-2026-12-21)), while a digest row names
one manifest. Refresh and override run at the project root and are project-wide, as npm's
`update` and pnpm's `update -r` are. Every template runs from the project directory (`cwd` as
today). Yarn 4 cases run with `CI=true`, which turns on immutable installs; `--no-immutable` on
the override's closing install is the measured need to confirm, and a command that fails only for
immutability fails its case (to confirm in the harness for `add`, `up -R` and `remove`).

**Why.** Each form is the one measured to move only what the row names. The flags that keep
scripts off are part of the command, so a pasted command never runs a package's script, and Yarn
4's commands change only the manifest and the lockfile; the project's own install follows under
its own rules. `--no-time-gate` is never written: Audit's targets already respect the project's
release age ([06 D-9](06-yarn.md#d-9--registry-and-release-age-settings)). The override uses
`npm pkg set` because Yarn has no command that writes a `package.json` field
([D-15](#d-15--decided-in-review-r1)).

### D-7 — What stays without a command

**Decision.** Checked in this order; the first that applies decides:

| Case | Reason | Why |
| --- | --- | --- |
| No lockfile in the digest input (only the offline sample gallery replays so) | `template_not_implemented`, and no `Commands:` header line | The gallery keeps its bytes; nothing is known about the line, and the reason it had stays |
| An opaque declaration: a range emptied by `CopySelector` (`patch:`, `portal:`, `file:`, `link:`, `exec:`, git and URL forms) | `opaque_declaration`, as npm | Unchanged: `subjectFor` already marks it |
| A declared range with a protocol that `CopySelector` keeps (`npm:` with or without an alias name, `workspace:`) | `template_unverified` | The template writes a plain range and would replace an alias or a workspace link; neither line was measured on them |
| An install subject in `peerDependencies` | `template_unverified` | Neither line was measured adding to a peer section |
| `Line` is 0 (pin and lockfile disagree, a pin without an exact version, Berry below metadata 8 without a pin) | `template_unverified` | The Yarn that will run is not known |
| A template Audit has for the line, on a Yarn major not in `CommandLines` (2, 3, 5 or later) | `template_unverified` | As npm: confirmed for a major only when that major was run |
| Refresh on Yarn 1 | `template_not_implemented` | Measured: `yarn upgrade` of a transitive package changes nothing, and of a declared one also moves its dependencies; no Yarn 1 command refreshes one package in range |
| Any template with a failed `template` case on the line | `template_not_implemented` | Invariant 1; the issue's acceptance. `reasons.md` says so (D-14) |
| Override on Yarn 1 when any package of the group is a dependency the root or a member declares | `template_unverified` | Measured: a Yarn 1 resolution leaves a declared dependency's entry where it was; the guard case `override-declared` records it |
| Version-scoped override on either line | Not offered; the override member falls back to the flat key under its existing guards | Yarn matches a `resolutions` key against the declared range, not the installed version |

The rows that keep no command keep their class, target, selectors and prose next step, as today.

**Why.** `template_not_implemented` keeps the meaning it has: Audit has no command for this action
in this package manager line. `template_unverified` keeps its npm meaning: Audit has the command
but not for this version or this declaration.

### D-8 — Scopes, flags and ranges

**Decision.** `dependencies` gets no section flag; `devDependencies` gets `--dev` (1) or `-D` (4);
`optionalDependencies` gets `--optional` (1) or `-O` (4); `peerDependencies` gets no command
(D-7). A declared exact pin (as `exactPin` decides) is written `'<name>@<target>'` with
`--exact` (1) or `-E` (4); any other declared range is written `'<name>@^<target>'`, the range
npm ends up saving for `npm install <name>@<target>` with its default save prefix.

**Why.** Both lines write the given range verbatim ([§1.c](#1c-measured-before-drafting-2026-12-21));
the flags state the section and the pin so the outcome does not depend on Yarn's defaults, and the
quotes keep `^` from any shell's pattern rules. The harness confirms each form (cases
`install-dev`, `install-optional`, `install-exact-scoped`); AC7 compares the quoted bytes.

### D-9 — Workspace members

**Decision.** A row's manifest decides the target, through `memberDir` as for pnpm: a member gets
`yarn --cwd <dir>`; the root of a Yarn 1 workspace project gets `-W`; refresh and override are
project-wide and run at the root. The harness records `install-member`,
`install-workspace-root`, `remove-member`, `remove-workspace-root`, `refresh-workspaces` and
`override-workspaces` for each line, and the record's `member` field names the directory. The
digest prints the commands as for any row; the row's own manifest already says which member it
changes.

**Why.** `--cwd` works on both lines and needs only the directory the digest already has, where
`yarn workspace <name>` would need each member's package name. The measured `-W` rule of Yarn 1
and its refusal in Yarn 4 make the root a separate case.

### D-10 — Digest output

**Decision.** No new saved field and no new reason value. `dependencies.jsonl` rows of a Yarn
project gain `commands` where D-6 applies and keep `command_reason` otherwise. When the input has
the project's lockfile, the project header of `digest.md` gains one line for a Yarn project:
`Commands: Yarn <n>` when `Line` is in `CommandLines`, else
`Commands: none; the Yarn version is not known` or `Commands: none; Yarn <n> is not confirmed`.
`ProjectInput` gains `YarnLine int` and `YarnLock bool`, set by the CLI from the saved lockfile
and pin; neither is saved. The published description of `commands` and `command_reason` in
`zazzles.audit.dependency.v1.schema.json` names Yarn.

The offline sample gallery replays without the raw lockfile, so its Yarn rows keep
`template_not_implemented` and no header line: the `capital` page keeps its bytes. Yarn goldens
under `audit/testdata/` that hold a digest of a Yarn fixture change in slice 2; they are fixtures.

**Why.** A user pasting a command, and the Agent applying one, must know which Yarn it was
confirmed for ([§1.c](#1c-measured-before-drafting-2026-12-21): the wrong line fails or reaches
another registry; in slice 1, Yarn 1 on a Berry project rewrote the whole lockfile). One header
line says it without a field.

### D-11 — The Agent's recommendation gate

**Decision.** `heldEcosystem` becomes a per-project decision. A Yarn project is admitted, and its
recommendations are read as an npm project's are, when all of these hold for its committed files:
`yarnlock.Line` of `yarn.lock` and `package.json` is in `CommandLines`; there is no `yarnPath`
in the project's `.yarnrc.yml` and no `yarn-path` in its `.yarnrc`, or the one there is names,
through `yarnlock.ReleaseVersion`, a release of the same major and resolves, from its settings
file's directory, to a committed regular file inside the tree; and it is not a zero-install or
offline-mirror project. Settings apply from the project directory and its ancestors (Yarn reads
them upward) and from each member's own directory; a hold from any of them holds the project.
Otherwise it stays held as today (status `unsupported`,
recovery `review_capability`, first reason `yarn_commands_unverified`), with a second reason:

| Second reason | When |
| --- | --- |
| `yarn_line_unconfirmed` | `Line` is 0 or not in `CommandLines`; or a `yarnPath` (or Yarn 1 `yarn-path`) names another major, its file name gives no version, or it is not a committed regular file inside the tree, so the Yarn that runs is not known; or a manifest or settings file cannot be read (larger than 1 MiB, not a regular file, not valid) (fail closed) |
| `yarn_zero_installs` | The committed tree has `.pnp.cjs` in the project directory; or anything committed at the folder a `.yarnrc.yml` `cacheFolder`, `pnpDataPath`, `pnpUnpluggedFolder` or `virtualFolder` names, or at their defaults in the project directory (`.yarn/cache`, `.pnp.data.json`, `.yarn/unplugged`, `.yarn/__virtual__`), including a file or symlink in place of the folder or a parent; or one of those settings is absolute, interpolated or outside the tree; or a committed `.yarnrc` or `.npmrc` sets `yarn-offline-mirror` |

The assessment's own reasons follow, as today. An admitted project's recommendations whose rows
have no command (a Yarn 1 refresh) are admitted with the rest; the Agent applies them by the
procedure of D-13 and proves them by trial and verification. The strategy withholds a held
project's candidates as today (`associations.go`); an admitted project's candidates join the
strategy.

Held or admitted, every Yarn project's affected copies stay in the signed objective (owner
decision 1). A held project still blocks `finish` until its copies are cleared.

**Why.** The Agent's safety comes from its trials, verification and comparison, not from the
command text: pnpm's refresh has no confirmed template and its rows are admitted. The line, the
Yarn that will really run and the install layout are what make Yarn work unsafe, so they are what
the gate checks. An offline mirror, like a committed cache, holds package archives a plan would
have to change ([D-15](#d-15--decided-in-review-r1)).

### D-12 — What a plan may change

**Decision.** `validatePlan` adds `yarn.lock` to its list of files a plan may change without a
design: `package.json`, `package-lock.json`, `pnpm-lock.yaml`, `yarn.lock`, matched by base name
as now. A `yarn.lock` qualifies only as the lock of a Yarn project the gate of D-11 admitted:
`propose`, `dispatch`, `observe` and `verify` read the admitted projects again from the signed
baseline inventory at the pinned base (`checkYarnLocks` in `agent/internal/control`, through
`intake.AdmittedYarnLocks`), never from the plan, so a held project's `yarn.lock`, or one of no
Yarn project, still needs a design. `.yarnrc.yml`, `.yarnrc`, `.pnp.cjs`, `.pnp.loader.mjs`,
anything under `.yarn/` (cache, releases, plugins, `install-state.gz`) still need a design.

**Why.** The commands of D-6 change only the manifest and the lockfile. `.yarnrc.yml` and
`.yarnrc` are the project's registry and release-age policy (06 D-9; 06 D-11 binds them as
`registry_policy`), so a change to them is a policy change. Plug'n'Play's `.pnp.cjs` is generated
code and `.yarn/cache` holds package archives: admitting them without a design would let a plan
commit code nobody reviewed, which is why zero-install projects are held (D-11).

### D-13 — How the Agent applies and verifies Yarn work

**Decision.** The Agent's reference pages state, for an admitted Yarn project:

1. In the trial checkout, run `yarn --version` in the project directory; its major must equal the
   line in the digest's `Commands: Yarn <n>` line. If it does not, run nothing; record the
   mismatch and hold the row.
2. Run the row's commands as printed, from the row's `cwd`, with `YARN_ENABLE_SCRIPTS=0` and
   `YARN_ENABLE_IMMUTABLE_INSTALLS=false` in the environment, stdin closed, and, for any Yarn 1
   command the Agent runs itself, `--non-interactive`. The printed commands keep scripts off on
   their own.
3. For a Yarn 1 refresh row (no command): delete from `yarn.lock` each entry block whose key
   descriptors all name the package (every descriptor's name, the text before its last `@`,
   equals it); a block with any alias descriptor is never deleted. Then run
   `yarn install --ignore-scripts --non-interactive`. The harness deletes blocks by the same rule
   and records the procedure as `refresh-entry-delete`.
4. Commit only `package.json` and `yarn.lock` files; any other changed file (for example
   `.yarn/install-state.gz`) is left out of the trial commit.
5. Verify as for npm: capture Audit on the trial commit, run `outcome` on both inventory
   requests, reconcile with `audit compare`, and check that only the row's package moved. Check
   the landed version against the row's target and the project's release-age policy, as for an
   npm refresh row. Then `verify` and, when every association is cleared, `finish`.

**Why.** Steps 1 and 2 carry the harness's conditions (the confirmed line, scripts off, no prompt)
into the Agent's own run. Step 3 gives Yarn 1 refreshes a measured method with one precise rule.
Step 5 is unchanged: the Agent's evidence, not the command, proves the fix.

### D-14 — User and Agent pages

**Decision.**

- **Slice 2** rewrites [Yarn commands](../../../docs/audit/reference/rules/planning.md#yarn-commands)
  (which commands are written, for which lines, scripts off, the quoting, the header line, the
  `-W` reformat of Yarn 1, what has none and why), the `template_not_implemented` and
  `template_unverified` rows of `reference/rules/reasons.md` (a failed Yarn case keeps
  `template_not_implemented`), the Yarn sentence of `reference/records.md`, the "no command" cell
  of `rules.md` and the Yarn candidates section of `reference/rules/ecosystems.md`.
- **Slice 3** rewrites the hold paragraphs of the Agent's `recommendations.md` and of
  `docs/agent/running-a-remediation.md` and `docs/agent/how-it-works.md` into the admission rule,
  the two held reasons and D-13, and adds the Yarn steps to `dependencies.md`. It marks 06 D-10
  and D-11 as superseded by this specification for commands and the gate.

### D-15 — Decided in review r1

The first draft left three choices open. Review r1 found each decided by #397, owner decision 1
and the documented defaults (lead, 2026-12-21):

- **The `resolutions` template runs `npm pkg set`.** #397 asks for a `resolutions` entry
  template; Yarn has no command that writes a `package.json` field; `npm pkg set` only edits the
  manifest, its bracket form is already confirmed for npm 12, npm ships with every Node.js that
  runs Yarn, and the record names the npm version. A failed case would make it
  `template_not_implemented` like any other.
- **Zero-install and offline-mirror projects are held.** 06 D-11 and `validatePlan` let a plan
  without a design change only manifests and lockfiles; committing generated `.pnp.cjs` code or
  package archives is a source change by that rule. The hold is enforced, not advisory: control
  admits a `yarn.lock` without a design only for a project the gate admitted, read from the
  signed baseline (D-12, slice 3 review r1), and no saved field carries the admission.
- **The gate admits a project, not each recommendation.** That is how pnpm's rows without a
  confirmed refresh are admitted today; held targets stay in the objective either way (owner
  decision 1); and holding each recommendation would put the template table inside the Agent,
  which cannot import `audit/internal`.

**Owner decision, 2026-12-21 (halt condition 10).** The `journey` fixture first declared
`zz-tool` `^1.0.0`, which admits its fix 1.1.0, so Audit planned it as a refresh in range and the
digest had no install row. The owner chose to re-record the journey: `zz-tool` is declared
`~1.0.0`, so 1.1.0 is outside the range and the row is an install, written as the ordinary
caret range `'zz-tool@^1.1.0'`. The journey keeps one install and one refresh.

**Owner decision, 2026-12-21 (halt condition 8), option A.** The Agent's signed comparison asks
every project for an `all` and a `prod` detector pass (`scopeHolds` in
`agent/internal/comparison/snapshot.go`), while Audit saves one OSV-Scanner pass for a Yarn
project, with scope `all`, and assigns each copy's scope from the manifests and the lockfile
graph (06 D-6). The comparison now treats one successful `all` pass as covering both scopes for a
manager whose detector saves one pass for every scope, read from intake's manager table
(`intake.OnePassScope`, today Yarn only), never by naming Yarn. npm and pnpm still need both
passes; a Yarn project whose `all` pass failed, has a reason or is missing still holds, and its
`prod` pass is not required.

**Departure accepted pending review (lead, 2026-12-21).** The gate of D-11 reads committed files
the saved bundle does not hold, and no saved field may carry them. `inspect` takes an optional
`REPOSITORY` (`agent/cli/cli.go`), and every signed check inspects with the repository
(`inspectBound` in `agent/cli/dependency.go`); `inspect` without it holds every Yarn project with
`yarn_line_unconfirmed`. This departs from the strict scope's "`agent/cli/` tests only".

---

## 5. Agent implementation rules

As [06 §5](06-yarn.md#5-agent-implementation-rules), with these changes:

- **Branches.** `audit-yarn-commands-harness`, `audit-yarn-commands-audit`,
  `audit-yarn-commands-agent`, stacked on `audit-yarn-commands-spec`, in the assigned checkout.
  No other worktree. Draft PRs; the bottom one targets `audit-yarn-default-age` while PR #410 is
  open and `stage` once it has merged.
- **Scope check.** `go run ./tools/prsize -base <parent-tip>` before each draft is opened and after
  each push.
- **Coordination.** An Opus lead implements; a Fable verifier reviews each branch; every agent's
  model is shown. The harness run (slice 1) is done by the lead on a machine with both Yarn lines;
  its log stays in the run log. Anything the run starts (the stub, Yarn) ends with the test; the
  lead checks that no process is left behind.
- **Hard constraints:** the invariants, the isolation of D-2, the delta rule of D-4, the reasons of
  D-7, the paths of D-12 and the acceptance criteria. **Adaptive:** helper and type names, file
  splits inside a package, the record's field order, the skeleton bodies.

**Halt conditions**, beyond those of 06:

1. A line's first or last canary does not reach the stub (D-2). Run no further case on that line
   and keep none of its records.
2. Any request for a host other than the stub during a case.
3. Yarn 1 or Yarn 4 is not in the user's Corepack cache, or a `--version` does not start with the
   line's major. Report it; download nothing.
4. An ancestor of the scratch directory holds a Yarn or npm settings file, a `package.json` or a
   `yarn.lock`, or `/etc/yarnrc` or `/etc/yarn/config` exists (D-2).
5. The install template fails a `template` case on either line. Every other decision depends on
   it; report the failure and the measured behavior.
6. A Yarn 4 case fails only because `CI=true` made the install immutable, and no flag or setting
   inside the recorded command fixes it. Report it before changing a template's text.
7. An npm, pnpm, Python or PHP golden or any published sample changes.
8. `finish` cannot succeed in `TestSignedYarnJourney` for a reason other than the gate and
   `validatePlan` (for example the qualification of an OSV-Scanner capture). Report the reason;
   do not loosen the control check.
9. A slice cannot stay under `warn_files_per_pr` without cutting a cohesive change.
10. The `journey` fixture gives no refresh row or no install row offline; report the classes Audit
    chose.

---

## 6. Acceptance criteria

**Slice 1**

- **AC1 — Opt-in.** Without `ZAZZLES_YARN_HARNESS=1`, `go test ./audit/internal/digest/` starts no
  Yarn, npm or Corepack process and passes with a `PATH` that has none of them. With it, a
  missing line fails the test with the line's name. (`TestYarnHarness`, run both ways; the
  always-on part also runs in CI.)
- **AC2 — Isolation.** With the variable set: the ancestor and system-file check and both
  `--version` checks run before the first canary; every process's environment has `HOME`,
  `TMPDIR`, `TMP`, `TEMP` and `COREPACK_HOME` inside the temporary home; each line's first and last canary are recorded at the stub as refused
  `CONNECT`s to `registry.example.invalid`; a forced request for another host in a case fails the
  line; the listing of the user's Corepack cache (names, sizes, modification times) is the same
  before and after; and `git status --short` before and after shows changes only under
  `audit/testdata/yarn-commands/`, and only in update mode. (`TestYarnHarness/canary`, and the run
  log entry with both listings.)
- **AC3 — Recorded data checked offline.** `TestYarnConfirmations` reads `confirmations.json` and
  fails when: a case of the case table is missing for a line; a field of D-4 is missing; a name is
  not invented (`zz-` or `@zz-scope/`); a path is absolute or a URL names the stub's port; a date
  is not `YYYY-MM-DD`; a `result` is not one of D-4's three values, or `observed` is on a record
  that is not `wrong-line`; a record's `result` disagrees with the delta rule recomputed from its
  fixture's before manifests and lockfile, its recorded after lockfile and the after declarations
  derived from `manifest_delta` (D-4; `wrong-line` records are exempt from the recompute); a line in `yarnlock.CommandLines`
  (slice 2 on) lacks a confirmed install; or a template the digest implements for a line has a
  failed `template` case there.
- **AC4 — The delta and entry-delete rules.** `TestYarnLockDelta`, a table over small
  hand-written lockfile pairs of both formats: a correct install, refresh, remove and override
  pass; each of these fails — another package moved, the refresh moved a dependency of the named
  package (the measured `yarn upgrade` shape), the target missed, a manifest changed beyond the
  declaration without a recorded reformat, a remove left an orphan or dropped a shared entry.
  The entry-delete rule deletes a block whose descriptors all name the package and keeps a block
  with an alias descriptor.
- **AC5 — The measured outcomes stand.** The records reproduce [§1.c](#1c-measured-before-drafting-2026-12-21):
  install, remove and override confirmed on both lines, refresh confirmed on Yarn 4 and failed on
  Yarn 1 (`yarn upgrade` recorded with its failures), `refresh-entry-delete` confirmed on Yarn 1,
  the guard `override-declared` failed on Yarn 1 and confirmed on Yarn 4, and the two
  `wrong-line` cases recorded as observed. A different outcome, or an item of §1.c marked to
  confirm that turns out otherwise, is recorded as measured; the change log says so, and D-6 and
  D-7 follow the record.

**Slice 2**

- **AC6 — The line.** `TestLine` in `internal/yarnlock`, one table: v1 with no pin gives 1; Berry
  metadata 8, 9 and 10 with no pin give 4; Berry metadata 6 with no pin gives 0;
  `yarn@1.22.22` with v1 gives 1; `yarn@4.19.0+sha512.<hex>` with metadata 10 gives 4;
  `yarn@3.6.4` with metadata 6 gives 3; `yarn@4.19.0` with v1, `yarn@1.22.22` with Berry and
  `yarn@4.19.0` with metadata 6 give 0; `yarn@4`, `yarn@^4.0.0` and a URL give 0; an npm or empty
  pin is ignored. A second column gives `LineConflict`: true (with the pin's major) only for
  `yarn@4.19.0` with v1 and `yarn@1.22.22` with Berry, a Berry metadata-6 lockfile included (the
  format test `yarnPackageManager` makes today); false for every metadata-6 row with a pin of 2
  or later, `yarn@4.19.0` with metadata 6 included. The existing `yarnPackageManager` tests keep their
  limit texts, and `PinVersion` and `ReleaseVersion` keep the `yarnDefaultSource` tests green.
- **AC7 — Printed exactly as confirmed.** `TestYarnCommandsMatchConfirmations`: for every
  `template` record that is `confirmed`, the digest's template function, given the case's
  subject, target, member and line, returns the record's `commands` byte for byte, quotes
  included; for every template with a failed `template` case on a line it returns no command and
  `template_not_implemented`; for each guard case it returns the guard's reason.
- **AC8 — Reasons.** `TestYarnCommandReasons`, one table over D-7 in its order: no lockfile in the
  input, `template_not_implemented` and no header line; a `patch:` declaration,
  `opaque_declaration`; an alias declaration (`'zz-alias': 'npm:zz-child@^1.0.0'`) and a
  `workspace:^` declaration, `template_unverified`; a peer subject, `template_unverified`;
  `YarnLine` 0, `template_unverified`; Yarn 3 and Yarn 5, `template_unverified`; Yarn 1 refresh,
  `template_not_implemented`; a template with a failed case, `template_not_implemented`; Yarn 1
  override of a group with a declared package, `template_unverified`; an override member on either
  line, the flat key and never the version-scoped one.
- **AC9 — Members and flags.** In the same table: a member row gets `--cwd <dir>`; the root of a
  Yarn 1 workspace project gets `-W` and of a Yarn 4 one does not; development, optional and
  exact subjects get their flags; refresh lists each name once, sorted; every package spec is
  single-quoted.
- **AC10 — End to end.** `TestYarnDigestCommands` in `audit/cli`: `audit run --remediation-facts`
  (offline, with a fake OSV-Scanner output of its own that flags both `zz-child` and `zz-tool`,
  so the digest has a refresh row and an install row: `zz-tool` is declared `~1.0.0`, which
  excludes its fix 1.1.0) on the `journey` fixture in both lines writes a digest whose header
  says `Commands: Yarn 1` or `Commands: Yarn 4`, whose rows carry the commands of the
  `journey-install` and `journey-refresh` records byte for byte (except the Yarn 1 refresh row,
  which has `template_not_implemented`), and whose
  `dependencies.jsonl` validates against its schema; the same bundle replayed with
  `audit ingest --raw` gives the same bytes; a Berry metadata 6 project gets
  `Commands: none; the Yarn version is not known` and no command.
- **AC11 — Nothing else moves.** `nice -n 15 go test -p 2 -count=1 ./audit/... ./internal/...`
  passes with every npm, pnpm, Python and PHP golden and every published sample unchanged, the
  `capital` gallery page included (`TestAuditPlanningGallery` without `-update`). Only Yarn goldens
  under `audit/testdata/` may change; the PR lists them, and `tools/prsize` counts them as
  fixtures.

**Slice 3**

- **AC12 — Admitted.** `TestIntakeYarnAdmitted`: for a v1 and a Berry metadata 10 project, the
  recommendation evidence is `available` or `partial` for the assessment's own reasons, has no
  `yarn_commands_unverified`, carries the bundle's recommendations and plan, and the strategy has
  the project's candidates; the npm project of the same bundle is unchanged.
- **AC13 — Still held.** `TestIntakeYarnHeld` becomes a table: Berry metadata 6 with no pin, a pin
  that disagrees with the lockfile, a `yarnPath` naming a Yarn 3 release, a `yarnPath` whose file
  name gives no version (`.yarn/releases/yarn.cjs`) and a Yarn 1 `.yarnrc` whose `yarn-path`
  names a Yarn 4 release each give `yarn_line_unconfirmed`; a committed `.pnp.cjs`, a committed `.yarn/cache/` file and a committed
  `.yarnrc` with `yarn-offline-mirror` each give `yarn_zero_installs`. Every row has `unsupported`,
  `review_capability`, first reason `yarn_commands_unverified`, the second reason, then the
  assessment's own, and passes no recommendation on.
- **AC14 — Plan paths.** `TestValidatePlan` rows: `yarn.lock` and `web/yarn.lock` pass;
  `.yarnrc.yml`, `.yarnrc`, `.pnp.cjs`, `.yarn/cache/zz-child-npm-1.0.1-0.zip` and
  `.yarn/install-state.gz` give `source changes require design`.
- **AC15 — The journey (#397).** `TestSignedYarnJourney` in `agent/cli`, a table on the `journey`
  fixture: Yarn 4 refresh (`journey-refresh`), Yarn 1 refresh by the procedure
  (`journey-refresh-entry-delete`), and the install on both lines (`journey-install`: `zz-tool`
  from `~1.0.0` to `'zz-tool@^1.1.0'`). Each row's
  fake OSV-Scanner output flags only that row's package (`zz-child` for a refresh, `zz-tool` for
  the install), unlike AC10's, so one plan clears the objective. In each row the baseline capture
  has an affected copy; inspect admits the project; a plan with the
  row's route and the paths `yarn.lock` (and `package.json` for the install) is proposed,
  reviewed, dispatched and observed; the trial commit holds the after lockfile the harness
  recorded for that case; `verify` accepts the fresh capture; `finish` succeeds with
  `Final.Cleared` equal to the original keys.
- **AC16 — Pages.** `doc-check` passes on the pages of D-14; `grep -rn "yarn_commands_unverified" docs agent/assets`
  finds only the held-case text.
- **AC17 — Nothing else moves.** `nice -n 15 go test -p 2 -count=1 ./audit/... ./agent/... ./internal/... ./tools/...`
  passes.

---

## 7. Test strategy

- **The record is the reference data.** Slice 1 creates it from real Yarn; slices 2 and 3 test
  against it, so the digest can never print a command the record does not hold (AC7), and the
  journey uses the exact lockfile Yarn wrote (AC15).
- **CI recomputes the delta** from committed lockfiles (AC3), so a record cannot claim a
  confirmation its own files contradict, even though CI never runs Yarn.
- **Tables, not copies.** The line (AC6), the delta and entry-delete rules (AC4), the reasons and
  flags (AC8, AC9), the held cases (AC13), the plan paths (AC14) and the journey (AC15) are one
  table each; a new case is a row.
- **One end-to-end test per module**: `TestYarnDigestCommands` for Audit and
  `TestSignedYarnJourney` for the Agent, with fake OSV-Scanner outputs as 06's tests use.
- **Not tested apart:** each flag inside the harness (the record covers it), the npm and pnpm
  templates (the full test run and their goldens cover them, AC11), and `yarn --version` in the
  Agent's procedure (a reference-page instruction, checked by review).

**Case table** (both lines unless a line is named; kind `template` unless named):

| Case | Template | Fixture and subject |
| --- | --- | --- |
| `install` | install | `app`, `zz-parent` to 1.1.0 |
| `install-dev` | install | `app`, `zz-tool` to 1.1.0 |
| `install-optional` | install | `app`, `zz-opt` to 1.0.1 |
| `install-exact-scoped` | install | `app`, `@zz-scope/pkg` 1.0.0, pinned exactly, to 1.0.1 |
| `install-member` | install | `workspaces`, `zz-a`'s `zz-parent` to 1.1.0; `zz-b` must keep 1.0.0 |
| `install-workspace-root` | install | `workspaces`, the root's `zz-leaf` to 1.0.1 |
| `refresh-transitive` | refresh | `app`, `zz-child`: the `^1.0.0` and `~1.0.0` copies move to 1.0.1, the `0.9.0` copy stays |
| `refresh-declared` | refresh | `app`, `zz-parent` within `^1.0.0`; its `zz-child` must not move |
| `refresh-workspaces` | refresh | `workspaces`, `zz-child` |
| `refresh-entry-delete` | refresh | Yarn 1 only, kind `procedure`: `app`, `zz-child` |
| `remove` | remove | `app`, `zz-tool` |
| `remove-member` | remove | `workspaces`, `zz-b`'s `zz-tool` |
| `remove-workspace-root` | remove | `workspaces`, the root's `zz-tool`; `zz-b` keeps its own |
| `override` | override | `app`, `zz-leaf` and the dotted `zz-dot.js` to 1.0.1, each with one locked version |
| `override-workspaces` | override | `workspaces`, `zz-child` to 1.0.1, written to the root manifest |
| `override-declared` | override | `app`, `@zz-scope/pkg` (declared) to 1.0.1; kind `guard` on Yarn 1, `template` on Yarn 4 |
| `wrong-line-1-on-berry` | install | Kind `wrong-line`, `line` 1: Yarn 1 runs the Yarn 4 install text, unchanged, on the Berry `app` built in the same run |
| `wrong-line-4-on-v1` | install | Kind `wrong-line`, `line` 4: Yarn 4 runs the Yarn 1 install text, unchanged, on the v1 `app` built in the same run, with the stub as registry |
| `journey-refresh` | refresh | Yarn 4 only: `journey`, `zz-child` |
| `journey-refresh-entry-delete` | refresh | Yarn 1 only, kind `procedure`: `journey`, `zz-child` |
| `journey-install` | install | `journey`, `zz-tool` (`~1.0.0`) to 1.1.0, written `'zz-tool@^1.1.0'` |

A `wrong-line` case runs the other line's recorded text unchanged, flags included, because that
is what a user pasting a command into the wrong project does. Whatever follows is the
observation: a usage refusal of an unknown flag, a failure, or a changed lockfile. The record is
`observed` with its exit code, `failures` holding Yarn's error codes, and the lockfile delta.
Both lines' phase-one projects are built before any `wrong-line` case runs; each runs in the
line of the Yarn that runs it, before that line's last canary.

On Yarn 1 the refresh `template` cases run `yarn upgrade --ignore-scripts '<name>'…`, the nearest
Yarn 1 command, and are expected to fail ([§1.c](#1c-measured-before-drafting-2026-12-21)); the
record keeps what it did.

---

## 8. TDD entry point and execution sequence

**First failing test (slice 1):** `TestYarnConfirmations` against an absent
`confirmations.json`. **Slice 2:** `TestYarnCommandsMatchConfirmations`. **Slice 3:**
`TestIntakeYarnAdmitted`.

| Phase | Slice | Work | Green when |
| --- | --- | --- | --- |
| 1 | 1 | Move the stub helpers; reproducible archives; the delta and entry-delete rules | AC4; `pmintegration` still builds (`go vet -tags pmintegration ./audit/internal/digest/`) |
| 2 | 1 | `yarnEnv`, preconditions, canaries, fixtures; one run with both variables | AC1, AC2, AC3, AC5; review; draft PR |
| 3 | 2 | `yarnlock.Line`, `LineConflict`, `PinVersion` and `ReleaseVersion`; `YarnLine` in the input; templates and reasons | AC6 to AC9 |
| 4 | 2 | Header line, CLI test, schema descriptions, pages | AC10, AC11; review; draft PR |
| 5 | 3 | Gate, `yarnPath` and layout checks, held reasons, strategy, `validatePlan` | AC12 to AC14 |
| 6 | 3 | Journey; reference and user pages; 06 status | AC15 to AC17; review; draft PR |

```mermaid
sequenceDiagram
    participant H as TestYarnHarness (opt-in)
    participant S as stub registry (httptest)
    participant Y as Yarn 1.22 / Yarn 4.19
    participant D as confirmations.json
    participant A as audit digest
    participant G as Agent (intake, control)
    H->>H: ancestor check, yarn --version
    H->>Y: first canary (registry.example.invalid)
    Y->>S: CONNECT (refused, recorded)
    H->>Y: each case's recorded text through sh, scripts off
    Y->>S: packuments and tarballs
    H->>Y: last canary
    Y->>S: CONNECT (refused, recorded)
    H->>D: delta from yarnlock, before and after
    A->>D: AC7: commands equal the confirmed text
    G->>A: inspect admits a confirmed line
    G->>G: propose, verify, finish on the recorded after lockfile
```

### Skeleton: `audit/internal/digest/yarn_harness_test.go`

```go
// yarnRecord is one entry of confirmations.json (D-4).
type yarnRecord struct {
	Tool, YarnVersion, NodeVersion, NPMVersion string
	Line                                       int
	Kind, Template, Case, Fixture, Member      string
	Commands, Named                            []string
	Target, Result                             string
	Failures                                   []string
	LockfileDelta                              []versionMove
	ManifestDelta                              []manifestMove
	Date                                       string
}

// yarnEnv builds the environment and temporary HOME of every process of a line (D-2).
func yarnEnv(t *testing.T, line int, registry string) (env []string, home string)

// yarnDelta compares two lockfiles of one line by resolved edges and locked pairs (D-4).
func yarnDelta(before, after []byte, manifests map[string][]byte) (delta, error)

// deleteEntries removes the v1 blocks whose descriptors all name the package (D-13).
func deleteEntries(lock []byte, name string) []byte

// judge applies the rule of the case's template and returns the broken rules.
func judge(c yarnCase, d delta, manifestBefore, manifestAfter map[string][]byte) []string

func TestYarnHarness(t *testing.T)       // opt-in: ZAZZLES_YARN_HARNESS=1
func TestYarnConfirmations(t *testing.T) // always
func TestYarnLockDelta(t *testing.T)     // always
```

### Skeleton: the Yarn branch of `commandContext`

```go
func (b *projectBuilder) commandContext() commandContext {
	// ... as today, then for a Yarn project:
	if b.project.Ecosystem == model.EcosystemYarn {
		in := b.in.Projects[b.index]
		cc.tool, cc.version, cc.yarnLock = "yarn", "", in.YarnLock
		if in.YarnLine > 0 {
			cc.version = strconv.Itoa(in.YarnLine)
		}
	}
	return cc
}
```

---

## 9. Definition of done

- [ ] Slice 1's harness run is in the run log with both Yarn versions, the canary results, the
      Corepack cache listings and `git status` before and after.
- [ ] AC1 to AC17 each have their test or command and its result in the acceptance record.
- [ ] `go vet`, `CGO_ENABLED=0 go build ./audit/...` and the test runs of AC11 and AC17 pass on
      each branch; `go vet -tags pmintegration ./audit/internal/digest/` builds.
- [ ] Only changed Go files are formatted; `doc-check` passes on changed pages.
- [ ] `tools/prsize` reports each slice under `warn_files_per_pr` against its pinned base.
- [ ] Each draft PR has its independent review and the fixes as comments.
- [ ] Every limit named here and not fixed (Yarn 2, 3 and 5; version-scoped resolutions;
      zero-install and offline-mirror projects; Audit not seeing `yarnPath` at replay) has a
      Feature issue linked from its PR.

## 10. Open questions

None. The three choices the first draft left open are decided in [D-15](#d-15--decided-in-review-r1).

## 11. Run log protocol

`.zazz/ephemeral/audit-yarn-run-log.md`, local and append-only: the harness runs with the exact
Yarn, Node and npm versions, the canary results and Corepack cache listings, deviations from
§1.c, phase completions with commit and test result, and the model of each agent.

## 12. Agent implementation prompt

```text
You are the Opus lead for Dependency Audit 22 (Yarn commands, issue #397).
Checkout: the assigned audit-reports-refined worktree. Verify pwd, branch, status and
`git worktree list` first. Slice 1's branch is audit-yarn-commands-harness, cut from
audit-yarn-commands-spec.

Read .zazz/specifications/audit/22-yarn-commands.md end to end, then its §1 reading for the slice
at hand. Load the skill spec-driven. Keep the run log named in §11.

Order: the phases of §8, test-first. Slice 1 ends with one harness run on both Yarn lines
(halt conditions 1 to 6 apply), then the scope count, an independent Fable review with fixes, and
a draft PR. Only then cut audit-yarn-commands-audit, then audit-yarn-commands-agent. Leave no
process running after a harness run.

Rules that do not bend: the invariants of §2; the harness reaches only its stub and runs only with
ZAZZLES_YARN_HARNESS=1; the recorded text is the text that runs; no command without a confirmed
record; no new saved field and no schema version change; held targets stay in the objective;
candidate_evaluation_version stays 11; no golden of another ecosystem and no published sample
changes; invented names only; no merge, no push to stage.

Pass an explicit model to every agent, begin its description with the model, and show an agent,
role and model table when you start agents and in every report.

Verifier (fresh context, Fable): "Check branch <name> against
.zazz/specifications/audit/22-yarn-commands.md. For each acceptance criterion of its slice, run
the named test and say pass or fail with the output. Then look for: a Yarn command the records do
not confirm, a record whose result its own lockfiles contradict, a process of the harness built
outside yarnEnv, a setting that lets a request leave the stub or a script run, a Yarn reason that
differs from D-7, a path a plan may now change beyond yarn.lock, a held project whose copies left
the objective, and any npm, pnpm or sample output that changed. Report findings with file and
line."

Deliver: three draft PRs with passing tests, the acceptance record in this specification's change
log, and the run log.
```

## 13. Implementation and review change log

2026-12-21 — Drafted, with the measurements of [§1.c](#1c-measured-before-drafting-2026-12-21).

2026-12-21 — Review r1 (Fable), no blocker. Changed, with no Yarn, npm or network run for the
revision; behavior not measured in the first pass is marked to confirm in the harness (§1.c) and
has its case or halt condition:

- **Isolation (D-2).** One `yarnEnv` builds every process of a line, the Yarn 1 settings in
  `$HOME/.yarnrc`; a canary first and last in its own scratch project; ancestor-file and
  `--version` checks before it; all Corepack switches on every process; Yarn 4 from a private
  `COREPACK_HOME` copy; npm under the `isolated` environment; reproducible archives. Halt
  conditions 1, 3, 4 and 6 and AC2 follow.
- **The record's text runs (D-1).** Executables replaced through shims only, non-interactivity
  from the environment and closed stdin; the comparison ignores the date and the three version
  fields and logs a version difference.
- **Cases (§7).** `refresh-two-majors` folded into `refresh-transitive`, which asserts that the
  0.9.0 copy stays; `@zz-scope/pkg` is the exact pin and `zz-dot.js` a transitive copy, so the
  override names have one locked version and are declared by nobody. Journey cases for both lines, the Yarn 1 journey refreshing by the procedure;
  `remove-workspace-root`, `override-workspaces`, two `wrong-line` cases; the override on names
  with one locked version; record kinds `template`, `guard`, `procedure`, `wrong-line` (D-4).
- **Templates (D-6, D-8).** Package specs single-quoted; the override row names the override
  group and the root manifest; Yarn 4's override closes with `--no-immutable`; Yarn 4 cases run
  with `CI=true`.
- **Reasons (D-7).** No lockfile in the input keeps `template_not_implemented` and no header, so
  the `capital` gallery keeps its bytes and leaves slice 2; protocol declarations ruled
  (`opaque_declaration` for an emptied range, `template_unverified` for `npm:` and `workspace:`);
  the override guard covers root and member declarations.
- **The line (D-5).** `LineConflict` replaces `yarnPackageManager`'s own test; the `yarnPath`
  order of #410 reconciled: the Agent holds a project whose `yarnPath` names another major.
- **The Agent (D-11, D-13).** Offline mirrors held as zero-install; the entry-delete rule made
  precise; immutable installs off and `--non-interactive`; the landed version checked against the
  target and release age.
- **Decided (D-15).** Q1 to Q3 recorded as decided; §10 has no open question.
- **Counts (§3).** The schema copy is a mirror under `.zazz/settings.yaml`; slice 2 is 18 with
  `audit/cli/yarn.go` and without the gallery page; slice 3 is 15 with `intake/binding.go`.

2026-12-21 — Review r2 (Fable): every r1 finding resolved, no blocker; N1 to N10 fixed, again with
no Yarn, npm or network run:

- **Fresh before-lockfiles (D-1, D-3).** Both modes rebuild each before-lockfile in phase one and
  run cases on it; the registry rewrite applies only to what is written or compared.
- **Isolation (D-2).** `TMPDIR`, `TMP` and `TEMP` in the temporary home; the private
  `COREPACK_HOME` on every process, never `isolated`'s; `npm_config_proxy`; the stub answers
  proxy-form requests for its own origin (to confirm, §1.c); `/etc/yarnrc` and
  `/etc/yarn/config` checked before the canary (halt condition 4, AC2).
- **The delta (D-4, AC3).** After declarations derived from `manifest_delta`; edges keyed by
  source and dependency name; pairs added or removed only by edges; `remove-workspace-root`
  keeps `zz-b`'s pair; `result` is `confirmed`, `failed` or `observed`, and `line` is the Yarn
  that ran.
- **Wrong line (§7).** The other line's text runs unchanged and any outcome, a usage refusal
  included, is the `observed` record; exempt from AC3's recompute.
- **The line (D-5, AC6).** `LineConflict` is the format test only, false for metadata-6 rows;
  `PinVersion` and `ReleaseVersion` move to `internal/yarnlock` in slice 2, which is now 19.
- **The gate (D-11, AC13).** A `yarnPath` without a version in its name, and Yarn 1's
  `yarn-path`, hold with `yarn_line_unconfirmed`.
- **Fake scanner outputs (AC10, AC15).** AC10 flags both packages and excepts the Yarn 1 refresh
  row from carrying commands; each AC15 row flags only its own package.

2026-12-21 — Slice 1 implemented and measured (harness run with Yarn 1.22.22 and Yarn 4.19.0
from the Corepack cache, Node 24.21.0, npm 12.2.0, on macOS under `sandbox-exec`). Every case of
§7 is recorded on its lines; the outcomes of AC5 stand:

- **Confirmed** on both lines: every `install` case (root, development, optional, exact scoped,
  member, root of a workspace project), every `remove` case and every `override` case; `refresh`
  (`refresh-transitive`, `refresh-declared`, `refresh-workspaces`, `journey-refresh`) on Yarn 4;
  `refresh-entry-delete` and `journey-refresh-entry-delete` on Yarn 1; the `override-declared`
  template on Yarn 4.
- **Failed** on Yarn 1: the three `refresh` template cases (`yarn upgrade` of a transitive package
  changed nothing; of `zz-parent` it also split `zz-child@^1.0.0` off to 1.0.1, as in §1.c); the
  guard `override-declared` (a dangling `@zz-scope/pkg@1.0.1` entry, the declared copy left at
  1.0.0, as in §1.c). D-6 and D-7 stand.
- **Confirmed in the harness**, from the "to confirm" list of §1.c: Yarn 1 reads `registry`,
  `https-proxy` and `proxy` from the home `.yarnrc` (both canaries and every case reached only
  the stub); Yarn 1 never prompted with `CI=true` and stdin closed; Yarn 4's `add`, `up -R` and
  `remove` succeed under `CI=true`; `yarn install --mode=update-lockfile --no-immutable` applies
  a new `resolutions` entry under `CI=true`; Yarn 1's `remove -W` at the root of a workspace
  project and the override in a workspace project are confirmed on both lines. No manifest was
  reformatted: the fixtures are already in the two-space layout Yarn writes.
- **Measured otherwise:** Yarn 4 sends its plain-HTTP requests for the stub through a `CONNECT`
  to the stub's own origin, not in proxy form (Yarn 1 uses proxy form; `npm pkg set` sends
  none). The first update run halted on those `CONNECT`s (halt condition 2, before any case);
  they named the stub itself and reached it, so D-2 now tunnels a `CONNECT` to the stub's own
  origin back to it, and any other host is still refused. `wrong-line-1-on-berry`: Yarn 1 on the
  Berry `app` (manifest and lockfile only) exited 0, ignored `--mode=update-lockfile` and the
  Berry lockfile, and wrote a v1 lockfile with six packages moved to their newest releases, not
  the exception of §1.c; D-10's reason now says so. `wrong-line-4-on-v1`: Yarn 4 refused Yarn
  1's text (`Unsupported option name ("--ignore-scripts")`) and left the lockfile unchanged, so
  the case cannot measure what a Yarn 4 run does to a v1 lockfile when it reaches the registry;
  that stays unmeasured. Slice 3 does not rely on it: D-11 admits a project only when its
  lockfile's line is confirmed and any `yarnPath` or `yarn-path` names a release of the same
  major (otherwise `yarn_line_unconfirmed`), and D-13 step 1 runs nothing when `yarn --version`
  in the trial checkout gives another major, so the Agent never runs Yarn 4 on a v1 lockfile.
- **Adaptive changes:** Yarn 1 runs from the Corepack cache like Yarn 4 (the `yarn` on the path
  is Corepack's shim), and halt condition 3 says so; `sandbox-exec` and the scripts-off settings in
  the environment added to D-2; the harness and the always-on checks split into
  `yarn_harness_test.go` (Unix only, for process groups) and `yarn_confirmations_test.go`, so
  slice 1 counted 6 (11 after review r1, below); `ZAZZLES_YARN_HARNESS=canary` added; archives stored uncompressed in gzip, so
  their hashes do not depend on the compressor.
- **Isolation (AC2):** the Corepack cache listing (1,198 entries) was the same before and after
  every run; `git status --short` showed changes only under `audit/internal/digest/` (the code)
  and `audit/testdata/yarn-commands/`, written in update mode; no process was left. A compare run
  after the update reproduced every record and every lockfile byte for byte.

2026-12-21 — Slice 1 review r1 (no blocker; every finding fixed):

- **Structure.** The test files split by concern under the size limits of the code-structure
  standard: `yarn_cases_test.go`, `yarn_delta_test.go`, `yarn_manifests_test.go`,
  `yarn_confirmations_test.go`, `yarn_env_test.go` (Unix only) and `yarn_harness_test.go` (Unix
  only), whose `TestYarnHarness` runs named steps; `yarn_harness_other_test.go` makes the harness
  fail where it cannot sandbox. Slice 1 counts 11.
- **Fail closed (D-2).** The harness runs only on macOS under `sandbox-exec`, `node --version`
  included; the profile allows only the stub's loopback port and denies writes to the shims and
  itself; a path that would need quoting stops the run. Halt condition 5 now fails the run.
- **The stub.** A `CONNECT` is tunneled only when its request target is exactly the stub's host
  and port; `localhost`, `[::1]`, `0.0.0.0`, another port, or another target with the stub in
  `Host` is refused and recorded, and a request through a tunnel whose `Host` is another host is
  refused and recorded. Closed tunnels leave the stub's list. With `latest` as the highest
  version, the npm and pnpm check gives the same results as with the last published one.
- **The delta (D-4).** For install, the named package's ranges kept from before keep their pairs,
  a range of a package that kept every locked version may not vanish, and a new range resolves
  only to a locked pair; `TestYarnLockDelta` has the named package locked at two versions. The
  committed records keep their results under the stricter rule.
- **Wrong line.** Every `wrong-line` record starts with its command's exit status, 0 included,
  and `TestYarnConfirmations` checks it; `wrong-line-1-on-berry` was re-recorded with
  `run: command 1 exited with status 0`. A compare run then reproduced every record and lockfile.

2026-12-21 — Slice 2 implemented on `audit-yarn-commands-audit`; halt condition 10 stopped
AC10's install row until the owner's decision to re-record the journey (below):

- **Done.** D-5 in `internal/yarnlock/line.go` (`Line`, `LineConflict`, `PinVersion`,
  `ReleaseVersion`, `CommandLines`); `yarnPackageManager` and `yarnDefaultSource` read through
  them with their limit texts and sources unchanged. D-6 to D-9 in `digest/commands_yarn.go`,
  keyed on the tool `yarn` and the line, which `commandContext` sets only when the saved lockfile
  is in the input; the `yarn` row of the template table is checked against the records in both
  directions by `TestYarnConfirmations`. D-10's `Commands:` sentence in the project's run
  condition; the schema descriptions; the D-14 slice 2 pages. AC6 to AC9 and AC11 pass; the
  `capital` gallery and every npm, pnpm, Python and PHP golden keep their bytes, and no Yarn
  golden under `audit/testdata/` holds a digest. `TestYarnRecommendations` now expects the
  `yarn add` command, and `TestYarnNoCommand`, whose premise is gone, is removed.
- **Interpretations.** Remove follows the D-7 rows in order too: an opaque declaration gives
  `opaque_declaration` and an `npm:` or `workspace:` declaration `template_unverified`, because
  no remove case ran on them (invariant 1); npm's remove is unchanged. The peer row is checked for
  install only, as D-7 states it. `-W` is written after the section and exact flags; only the
  bare `-W` form is recorded, so that combination is not confirmed. A member directory that a
  shell would split or that starts with `-` gives `template_unverified`. The Yarn 1 override
  guard applies to the whole override group, every member included. AC6's wording now states that
  a Yarn 1 pin conflicts with a metadata-6 lockfile, as `yarnPackageManager` always reported.
  `TestYarnBundleRenders` allows the recorded `npm pkg set 'resolutions[…]'` text in Yarn pages.
- **Halt condition 10, resolved.** On the first `journey` fixture Audit planned zz-tool as
  refresh-in-range, not an install: its declared `^1.0.0` admitted the fixing 1.1.0. The owner
  decided on 2026-12-21 to re-record the journey with `zz-tool` declared `~1.0.0`
  ([D-15](#d-15--decided-in-review-r1)).
- **Journey re-recorded** with the sandboxed harness (Yarn 1.22.22 and Yarn 4.19.0 from the
  Corepack cache, on macOS under `sandbox-exec`): one update run, then one compare run, both
  passing; every canary was refused at the stub as a `CONNECT` to `registry.example.invalid`, no
  case asked for another host, the Corepack cache listing (1,198 entries) was the same before and
  after, and no process was left. Every record keeps its result. Changed: the `journey-install`
  records' `manifest_delta` now moves `zz-tool` from `~1.0.0` (was `^1.0.0`) to `^1.1.0`, with the
  same commands, lockfile delta and after lockfile; the journey's before lockfiles and the
  `journey-refresh` and `journey-refresh-entry-delete` after lockfiles key `zz-tool` by `~1.0.0`.
  No other record or file changed.
- **AC10 passes.** `TestYarnDigestCommands` finds `zz-tool` as a `bump` to 1.1.0 whose commands
  equal the `journey-install` record on both lines, the `journey-refresh` command on Yarn 4, and
  `template_unverified` for both rows on a metadata-6 lockfile. Slice 2 is complete.

2026-12-21 — Slice 2 review r1 (Fable), no blocker; fixed:

- **The line (D-5).** `lockLine` gives 4 only for Berry metadata 8 to 10, so a metadata a later
  Yarn writes gives line 0; `TestLine` has metadata-11 rows.
- **Run condition (D-10).** The `Commands:` sentence is written only for a project whose copies
  were computed; a project without copies has no rows and states none.
- **Flag combinations (D-6, D-8).** Rows needing two flags join separately confirmed forms;
  accepted and stated in D-6 and the Yarn commands page.
- **Known limit (D-9).** `-W` follows the members Audit found (`workspaces` of the project): a
  Yarn 1 root whose `workspaces` field matches no member gets no `-W`, and Yarn 1 refuses the
  command without changing anything (not measured). Stated in the Yarn commands page.
- **Pages and tests.** The Yarn commands page says `opaque_declaration` applies to install and
  remove for Yarn; `TestYarnRecommendations` checks the whole command and that an action without
  a target has a reason and no command.

2026-12-21 — Slice 3 started on `audit-yarn-commands-agent`; halt condition 8 holds AC15:

- **Done.** D-11 in `agent/internal/intake/yarn_gate.go`: `InspectCommitted` reads, at the
  request's revision, each Yarn project's `yarn.lock`, `package.json` pin, the nearest
  `.yarnrc.yml` `yarnPath` and `.yarnrc` `yarn-path` in the project directory or an ancestor
  (Yarn reads its settings upward), any `.yarnrc` `yarn-offline-mirror`, `.pnp.cjs` and
  `.yarn/cache/` files, and gives the two held reasons in that order. The intake's `Inspect`
  reads no committed file, so it holds every Yarn project with `yarn_line_unconfirmed` (fail
  closed). D-12 in `validatePlan`. AC12 to AC14 pass (`TestIntakeYarnAdmitted`,
  `TestIntakeYarnHeld`, `TestYarnGateSettings`, `TestValidatePlan`).
- **Departure from the strict scope.** The gate needs the committed tree, which the saved
  bundle does not hold, and no saved field may carry it. `agent/cli/cli.go` gives `inspect` an
  optional `REPOSITORY` argument, and `inspectBound` in `agent/cli/dependency.go` inspects with
  the repository, so every signed check (init, verify, finish, outcome, trials) reads it.
- **Halt condition 8.** `TestSignedYarnJourney` cannot reach `finish` for two reasons outside the
  gate and `validatePlan`, both in `agent/internal/comparison`: its bundle snapshot
  (`runManifest` in `snapshot_manifest.go`) does not copy a Yarn project's
  `yarn_declarations`, so Audit's validation of the copied bundle fails at `init` with
  `raw/projects/1/yarn-declarations.json` missing; and `scopeHolds` in `snapshot.go` asks every
  project for an `all` and a `prod` detector pass, while Audit saves one OSV-Scanner pass for a
  Yarn project, with scope `all` (06 D-6), so `verify` holds
  `before_scope_pair_unproven:yarn:.` and `after_scope_pair_unproven:yarn:.`. With both
  changed in a trial (not committed), every row of AC15 reached `finish`. The second is a
  control check; it waits for a decision. D-13 and the D-14 slice 3 pages wait with it.

2026-12-21 — Slice 3 complete after the owner's decision on halt condition 8 (option A,
[D-15](#d-15--decided-in-review-r1)):

- **The comparison.** `runManifest` in `agent/internal/comparison/snapshot_manifest.go` copies a
  Yarn project's `yarn_declarations` into the snapshot, which Audit needs to validate the copied
  bundle (a copy bug, `TestSnapshotCopiesYarnDeclarations`). `scopeHolds` accepts one successful
  `all` pass for a manager whose intake one-pass scope is `all` (`TestScopeHoldsOnePass`: Yarn
  with one `all` pass passes; a failed, flagged or missing one, or a `prod` pass alone, holds;
  npm and pnpm with only `all` hold).
- **AC15 passes.** `TestSignedYarnJourney` reaches `finish` on all four rows with the recorded
  lockfiles; `inspect` with the repository admits the project and without it holds it with
  `yarn_line_unconfirmed`.
- **D-13 and D-14.** The Agent's `recommendations.md` (Yarn projects: the admission rule and the
  two held reasons), `dependencies.md` (Apply and verify Yarn work: D-13's five steps) and
  `control.md` (`inspect … [REPO]`); `docs/agent/running-a-remediation.md` and
  `how-it-works.md`, including the one-pass scope rule; 06 D-10 and D-11 marked superseded; the
  series index and the implementation plan. AC16: `yarn_commands_unverified` appears in `docs`
  and `agent/assets` only in held-case text.
- **Files beyond the slice 3 list:** `agent/internal/intake/yarn_gate.go`, `inventory.go`
  (`OnePassScope`), `intake.go`, `intake_test.go`, `agent/internal/comparison/snapshot.go`,
  `snapshot_manifest.go`, `snapshot_test.go`, `agent/cli/cli.go`, `dependency.go` and the
  Agent's `control.md`. The slice stays under `warn_files_per_pr`.

2026-12-21 — Slice 3 review r1 (verifier findings, each closed in the fail-closed direction):

- **The hold is enforced (should-fix).** `checkYarnLocks` in
  `agent/internal/control/dependency.go`, called by `precheck` (`git.go`) for `propose`,
  `dispatch`, `observe` and `verify`, admits a `yarn.lock` without a design only when it is the
  lock of a project `intake.AdmittedYarnLocks` admits, read from the signed baseline inventory
  at the pinned base; no saved field was added (`TestYarnLockNeedsAdmittedProject`). D-12 and
  D-15 updated.
- **Limits.** The gate reads `yarn.lock` with `largeLimit`, as `Bind` does; a manifest or settings
  file over 1 MiB, or one that is not a regular file, holds only its project with
  `yarn_line_unconfirmed` instead of failing the inspection (`TestYarnGateSettings`: oversized
  settings, oversized manifest, settings a symlink).
- **Zero-install folders.** `cacheFolder`, `pnpDataPath`, `pnpUnpluggedFolder` and `virtualFolder`
  resolve from their settings file; anything committed there, a file or symlink in place of the
  folder or a parent (also for the default `.yarn/cache`), or a value that is absolute,
  interpolated or outside the tree holds with `yarn_zero_installs`; the defaults are checked in
  the project directory (`TestYarnGateSettings`: the cacheFolder, pnpDataPath, virtualFolder,
  cache and `.yarn` rows).
- **Member settings.** Each member directory's own `.yarnrc.yml`, `.yarnrc` and `.npmrc` get the
  same checks; any hold from a member holds the project (the member rows).
- **`.npmrc` offline mirror.** `yarn-offline-mirror` in a committed `.npmrc` of the project, an
  ancestor or a member holds with `yarn_zero_installs`; comments are ignored.
- **Committed release.** A `yarnPath` or `yarn-path` must resolve to a committed regular blob
  inside the tree and name the same major; otherwise `yarn_line_unconfirmed` (yarnPath rows;
  `TestIntakeYarnAdmitted` commits the release files of its release variants).
- **Pages.** `README.md` states the admission rule; `docs/audit/how-it-works.md` no longer says
  Audit writes no Yarn command; the Agent's `recommendations.md`, `dependencies.md`,
  `docs/agent/running-a-remediation.md` and `how-it-works.md` state the committed release, the
  zero-install folders, member settings and the `propose` refusal.
- **Journey exit code.** `yarnAdmitted` now requires `inspect --require-recommendations` with the
  repository to exit 0 exactly when recommendations are available. On the recorded journey the
  admitted evidence is `partial` (`action_evidence_incomplete`, `metadata_missing`: offline, no
  package metadata), so that call exits 2 for the assessment's own reasons, not a Yarn hold.
- **2026-12-22 — capital republished.** A fresh capture on `c625adb` gives 97 / 235 / 286 and
  Yarn 1 commands in the run's own report. The gallery page shows no Yarn commands, because the
  lockfile is not published; Feature #448 saves the Yarn line.
