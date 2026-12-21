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
failed with an exception and left `yarn.lock` unchanged. Yarn 4 in a v1 project ignored the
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

---

## 2. Invariants

1. **A command is written only from a confirmation.** A Yarn template has a command only for a
   Yarn line whose committed record says real Yarn moved exactly the named package to the target
   ([D-4](#d-4--the-confirmation-record-and-the-delta-rule)). A template without one gives
   `template_not_implemented`; a template whose line Audit cannot tell, or whose Yarn major was
   not run, gives `template_unverified` ([D-7](#d-7--what-stays-without-a-command)).
2. **Yarn never runs by default.** No test, CI job or Audit command starts Yarn unless
   `ZAZZLES_YARN_HARNESS=1` is set. Audit itself never runs Yarn ([06 invariant 1](06-yarn.md#2-invariants)).
3. **The harness reaches only its stub.** Every request goes to a local `httptest` registry; any
   other host fails the run; scripts never run; no file outside the test's temporary directories
   is written ([D-2](#d-2--isolation)).
4. **Committed results, not binaries.** The repository holds the records and the fixture files,
   never Yarn, Corepack's cache or a tarball.
5. **Existing output keeps its bytes.** Every npm, pnpm, Python and PHP golden and sample stays
   as it is. No saved field is added; no schema version changes.
6. **The signed objective is not narrowed** (owner decision 1, 2026-12-21). A held Yarn project's
   affected copies stay in it, and `finish` keeps meaning that nothing in the objective is still
   affected.
7. Invented package names only (`zz-` and `@zz-scope/`), no sample-application name and no
   absolute path in code, fixtures or tracked documents.

---

## 3. Scope

### Review shape

Four stacked draft PRs. Slice 0 is this specification, reviewed by Fable before any code. Each
later slice has one review concern: what Yarn does (data), what Audit prints, what the Agent does.

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary checks |
| --- | --- | --- | ---: | --- | --- |
| 0. Specification | `audit-yarn-commands-spec` | `audit-yarn-default-age` (PR #410) until it merges, then `stage` | 2 | none | `mdlint` and the docguard tests pass; reviewed before slice 1 starts |
| 1. Harness and recorded confirmations | `audit-yarn-commands-harness` | `audit-yarn-commands-spec` | 5 | Slice 0 reviewed | `TestYarnConfirmations` passes offline without Yarn; the recorded file covers every case of D-6 for both lines; no Audit output changes |
| 2. Audit templates | `audit-yarn-commands-audit` | `audit-yarn-commands-harness` | 18 | The records of slice 1 | Every confirmed record's command is printed exactly; every other Yarn case has its reason; npm and pnpm goldens unchanged |
| 3. Agent gate, plans and journey | `audit-yarn-commands-agent` | `audit-yarn-commands-audit` | 14 | The commands of slice 2 | A Yarn project on a confirmed line is admitted; `TestSignedYarnJourney` reaches `finish`; held cases keep `yarn_commands_unverified` |

Fixtures under `audit/testdata/yarn-commands/` are counted apart (about 25 files, all written in
slice 1). Slice 1 owns the record format and the fixtures; slices 2 and 3 only read them. Slice 2
owns the one shared function both modules use, `yarnlock.Line` ([D-5](#d-5--the-yarn-line-from-saved-evidence)).

**While only part of the stack is on `stage`:**

| Merged through | A Yarn project on `stage` |
| --- | --- |
| Slice 0 or 1 | As today: no command (`template_not_implemented`); the Agent holds it. Slice 1 adds data and a test only |
| Slice 2 | Audit prints the confirmed commands and the line they are for. The Agent still holds the project, so no Agent work follows from them yet |
| Slice 3 | The Agent admits a project on a confirmed line, plans and applies Yarn work, and can reach `finish` |

Each state is consistent and reports no less than `stage` does now. Each branch gets one
independent review and its fixes before the next branch is opened
([PR process](../../standards/pr-process.md#review-before-stacking)).

### Strict scope constraint

Code under `internal/yarnlock/`, `audit/internal/digest/`, `audit/cli/`,
`agent/internal/intake/`, `agent/internal/control/` and `agent/cli/` (tests only); data under
`audit/testdata/yarn-commands/`; documentation in the files below. Nothing under `scan/`.

### In scope

**Slice 0 — specification (2 counted)**

| Path | New / Modified | Counted | Reason |
| --- | --- | ---: | --- |
| `.zazz/specifications/audit/22-yarn-commands.md` | New | 1 | This contract |
| `.zazz/specifications/audit/README.md` | Modified | 1 | Its row in the series index |

**Slice 1 — harness and recorded confirmations (5 counted)**

| Path | New / Modified | Counted | Reason |
| --- | --- | ---: | --- |
| `audit/internal/digest/registry_stub_test.go` | New | 1 | `stubRegistry`, the tarball packer and the canary, moved out of the tagged file so both checks use them (no build tag) |
| `audit/internal/digest/commands_integration_test.go` | Modified | 1 | Uses the moved helpers; its behavior and tag stay as they are |
| `audit/internal/digest/yarn_harness_test.go` | New | 1 | `TestYarnHarness` (opt-in), `TestYarnConfirmations` (always), the delta rule, `TestYarnLockDelta` |
| This specification's change log; the series index state | Modified | 2 | State |
| `audit/testdata/yarn-commands/` (`README.md`, `confirmations.json`, one folder per fixture of D-3) | New | fixtures | The recorded data |

**Slice 2 — Audit templates (18 counted)**

| Path | New / Modified | Counted | Reason |
| --- | --- | ---: | --- |
| `internal/yarnlock/line.go`, test | New | 2 | `Line` and `CommandLines` (D-5), shared by Audit and the Agent |
| `audit/internal/digest/commands.go`, `commands_plan.go`, `input.go`, `header.go` | Modified | 4 | The Yarn templates, keyed on the tool `yarn` and the line (D-6 to D-10) |
| `audit/internal/digest/commands_yarn_test.go` | New | 1 | `TestYarnCommandsMatchConfirmations`, `TestYarnCommandReasons` |
| `audit/cli/digest_output.go`, `audit/cli/yarn_test.go` | Modified | 2 | `ProjectInput.YarnLine` from the saved lockfile and pin; `TestYarnDigestCommands` |
| `audit/schema/zazzles.audit.dependency.v1.schema.json` | Modified | 1 | Descriptions of `commands` and `command_reason` name Yarn. Its copy in `docs/audit/schema/` is a mirror |
| `docs/audit/reference/rules/planning.md`, `reference/rules/reasons.md`, `reference/records.md`, `reference/rules/ecosystems.md`, `rules.md` | Modified | 5 | [D-14](#d-14--user-and-agent-pages) |
| `docs/samples/dependency-audit/capital/report.html` | Modified, if it changes | 1 | The gallery replays without the raw lockfile, so the Yarn reason there may change (D-10) |
| This specification's change log; the series index state | Modified | 2 | State |

**Slice 3 — Agent gate, plans and journey (14 counted)**

| Path | New / Modified | Counted | Reason |
| --- | --- | ---: | --- |
| `agent/internal/intake/recommendations.go`, `associations.go`, `yarn_test.go` | Modified | 3 | The gate by line and the two held reasons (D-11) |
| `agent/internal/control/work.go`, `work_test.go` | Modified | 2 | `yarn.lock` joins the plan list (D-12) |
| `agent/cli/yarn_journey_test.go` | New | 1 | `TestSignedYarnJourney` (AC15) |
| `agent/assets/remediate/references/recommendations.md`, `dependencies.md` | Modified | 2 | How the Agent applies and verifies Yarn work (D-13) |
| `docs/agent/running-a-remediation.md`, `docs/agent/how-it-works.md` | Modified | 2 | The hold becomes the admission rule |
| `.zazz/specifications/audit/06-yarn.md` (D-10, D-11 status), this change log, the series index, `.zazz/project/implementation-plan.md` | Modified | 4 | State |

A file the slice needs and that is not listed MAY be added when it serves the slice's own
concern; the run log names it. A slice that such additions bring to `warn_files_per_pr` is
re-planned (halt condition 7).

### Out of scope

- **Bun** (#398), and **local and git Yarn dependencies** (#400, stacked after this).
- **Yarn 2, Yarn 3 and Yarn 5 or later.** Their projects get `template_unverified` and stay held.
  A later run of the harness with another Yarn major adds it.
- **A version-scoped `resolutions` key.** Yarn matches a key against the declared range, not the
  installed version, so npm's `overrides[<name>@<from>]` has no Yarn equivalent (D-7).
- **Plug'n'Play and zero-install files in a plan** (`.pnp.cjs`, `.pnp.loader.mjs`, `.yarn/cache/`,
  `.yarn/install-state.gz`, `.yarn/unplugged/`) and `.yarnrc.yml` changes (D-12).
- **Republishing the `capital` sample** and the sentence in `docs/audit/README.md` that its Yarn
  frontend has no fix commands. The Yarn samples of #407 and the evaluator raise to 12 regenerate
  the samples.
- **The Yarn samples of #407.** They follow this stack.
- **Running Yarn in CI**, and any download of a Yarn release.

---

## 4. Decisions

Decisions are lead defaults by the documented rules unless marked **(owner)**, open to the
owner's revision. [§10](#10-open-questions-for-the-owner) lists the three most likely to be
revised.

### D-1 — An opt-in harness, committed results, and a check that always runs (owner: opt-in)

**Decision.** The harness is `TestYarnHarness` in `audit/internal/digest/yarn_harness_test.go`,
an ordinary test (no build tag) that does nothing unless `ZAZZLES_YARN_HARNESS=1` is set:

```sh
ZAZZLES_YARN_HARNESS=1 go test -count=1 -run TestYarnHarness -v ./audit/internal/digest/
ZAZZLES_YARN_HARNESS=1 ZAZZLES_UPDATE_YARN_CONFIRMATIONS=1 go test -count=1 -run TestYarnHarness ./audit/internal/digest/
```

With the first variable it runs every case of D-6 on both lines and compares its outcome with
the committed record, ignoring only the date; a difference fails the test. With the second it
rewrites `audit/testdata/yarn-commands/confirmations.json` and the recorded lockfiles. Both Yarn
lines must be present: a missing line fails the test with its name, so a record is never written
from half a run. Yarn 1 is the `yarn` on the path; Yarn 4 is
`corepack yarn@4` with `COREPACK_ENABLE_NETWORK=0`, so a Yarn not already in Corepack's cache is
reported missing, never downloaded.

`TestYarnConfirmations` always runs, needs no Yarn and no network, and checks the committed data
(AC3). This mirrors `TestSBOMGallery`: one variable runs the costly part, one rewrites the file,
and the check of the saved file runs every time.

**Why.** The owner asked for an opt-in run like `ZAZZLES_UPDATE_SBOMS=1` and no CI dependency on
Yarn (#397). A plain test with a variable, unlike the `pmintegration` tag of the npm and pnpm
check, keeps the always-on check of the data in the same file and compiled in CI.
**Rejected alternative.** A second build-tagged file: lost because the consistency check would
then never run in CI.

### D-2 — Isolation

**Decision.** Each case runs in a fresh copy of its fixture in `t.TempDir()`, with an environment
built from nothing but `PATH`:

| Setting | Yarn 1 | Yarn 4 |
| --- | --- | --- |
| Home, caches, global folder | `HOME`, `XDG_*`, `YARN_CACHE_FOLDER` in the temporary home | `HOME`, `YARN_GLOBAL_FOLDER`, `YARN_CACHE_FOLDER`, `YARN_ENABLE_GLOBAL_CACHE=0` in the temporary home |
| Registry | `registry` in a scratch `.yarnrc`, and `npm_config_registry` | `YARN_NPM_REGISTRY_SERVER` (it wins over any file) and `YARN_UNSAFE_HTTP_WHITELIST=127.0.0.1` |
| Proxy (the guard) | `https-proxy` and `proxy` in the scratch `.yarnrc` | `YARN_HTTPS_PROXY`, `YARN_HTTP_PROXY` |
| Scripts | `--ignore-scripts` on every command | `YARN_ENABLE_SCRIPTS=0`, and `--mode=update-lockfile`, which links nothing |
| Other | `disable-self-update-check true`, `--non-interactive`, `CI=true` | `YARN_ENABLE_TELEMETRY=0`, `COREPACK_ENABLE_NETWORK=0`, `COREPACK_ENABLE_DOWNLOAD_PROMPT=0`, `COREPACK_ENABLE_AUTO_PIN=0`, `COREPACK_HOME` read-only from the user's cache |

The `.yarnrc` is written into the scratch copy only, never into a recorded fixture. The registry is
`httptest.NewServer` on `127.0.0.1`, serving packuments with publish times in 2020 and tarballs
packed in the test, as `stubRegistry` does now. Any request for another host, a `CONNECT`
included, is refused and recorded, and a recorded one fails the run.

Before any case, each line runs one **canary**: a command whose registry is
`https://registry.example.invalid/`. It must show up at the stub as a refused `CONNECT`. If it
does not, the proxy guard is not in force and the harness stops (halt condition 1). Yarn's own
release-age gate stays at its default, so the runs show the commands work under it.

**Why.** Yarn 4 ignores `HTTPS_PROXY`, and a run without a registry of its own reached the public
registry during drafting ([§1.c](#1c-measured-before-drafting-2026-12-21)). Setting the registry
alone protects only what is configured; the canary proves the second guard before it is relied on.

### D-3 — Fixtures

**Decision.** `audit/testdata/yarn-commands/` holds, per fixture, the input manifests and the
before lockfile of each line, and per case the after lockfile, all written by real Yarn:

| Fixture | Holds | Used by |
| --- | --- | --- |
| `app` | One package: `zz-parent@^1.0.0` (which needs `zz-child@^1.0.0`), `zz-other@^1.0.0` (`zz-child@~1.0.0`, `zz-leaf@^1.0.0`), `@zz-scope/pkg@^1.0.0`, `zz-dot.js@1.0.0` (exact), `zz-opt@^1.0.0` optional, `zz-tool@^1.0.0` development; `zz-second@1.0.0` (declared), which pins `zz-child@0.9.0`, so two `zz-child` versions are locked | Every root case |
| `workspaces` | Root `zz-root` with `packages/*`: `zz-a` and `zz-b` both declare `zz-parent@^1.0.0`; `zz-b` declares `zz-tool` for development; the root declares `zz-leaf` | Every member and root-of-workspace case |
| `journey` | One package with one vulnerable transitive copy that a refresh clears, and one direct copy an install clears | AC15 |

Two registry phases, as measured: the 1.0.0 releases (and `zz-child` 0.9.0) for the before
lockfile, then 1.0.1, 1.1.0 and 2.0.0 releases for the cases. Manifests are written indented,
two spaces, so a manifest check compares parsed JSON and an unchanged file stays byte-equal. In a
recorded v1 lockfile the stub's origin (`http://127.0.0.1:<port>`) is replaced with
`https://registry.yarnpkg.com`, so the journey's copies are public to Audit; the README says so,
as the [06 fixtures rule](06-yarn.md#5-agent-implementation-rules) asks for any hand edit. A Berry
lockfile names no registry and is recorded as written.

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
      "npm_version": "12.2.0",
      "template": "refresh",
      "case": "refresh-transitive",
      "fixture": "app",
      "member": "",
      "commands": ["yarn up -R --mode=update-lockfile zz-child"],
      "named": "zz-child",
      "target": "1.0.1",
      "result": "confirmed",
      "failures": [],
      "lockfile_delta": [{"name": "zz-child", "from": "1.0.0", "to": "1.0.1"}],
      "manifest_delta": [],
      "date": "2026-12-22"
    }
  ]
}
```

`npm_version` is present only on a case that runs npm. `member` is the member directory, empty at
the root. `result` is `confirmed` or `failed`; `failures` lists each broken rule in words. A case
that tests a subject the digest refuses a command for carries `"guard": "<reason>"` (only
`override-declared` on Yarn 1, D-7); it is expected to fail and does not count against its
template. A procedure the Agent follows and the digest never prints carries `"procedure": true`
(only `refresh-entry-delete`, D-13). A template is confirmed for a line when every case of it on
that line, guard and procedure cases aside, is `confirmed`. A
recorded after lockfile sits at `<fixture>/<line>/<case>/yarn.lock` beside it.

**The delta** is computed by reading both lockfiles with `internal/yarnlock`: for every
dependency edge (a member's declaration or an entry's dependency), the locked `name@version` it
resolves to, before and after; and the set of locked `name@version` pairs. A case is confirmed
when every command exits 0, no foreign request was seen, and:

- **install**: the named package's edge from the subject manifest moves to the target; no other
  edge changes; the manifest changes only in that declaration, in its own section, to the range
  the template wrote;
- **refresh**: every edge of the named packages moves to the highest published version inside its
  own range; no other edge changes; no manifest changes;
- **remove**: the declaration is gone from the subject manifest (an empty section left behind is
  allowed); the locked pairs removed are the package and pairs reachable only through it; no
  other edge changes;
- **override**: every edge of the named package resolves to the target; no other edge changes;
  the root manifest gains exactly that `resolutions` key.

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

// CommandLines are the Yarn majors with confirmed command templates.
var CommandLines = []int{1, 4}
```

The lockfile gives 1 for the v1 format and 4 for Berry at metadata 8 to 10, which only Yarn 4
writes ([06 §1.c](06-yarn.md#1c-measured-before-drafting-2026-12-20)); Berry below 8 gives
nothing (Yarn 2 or 3). A `packageManager` of the form `yarn@X.Y.Z`, with or without Corepack's
`+<hash>`, gives X. When both give a major and they differ, or the pin names Yarn without an exact
version, `Line` is 0. A pin alone (Berry below 8) gives its own major, which is then 2 or 3 and
has no command. Audit reads the saved `yarn.lock` and `project.tool.pinned`; the Agent reads the
committed `yarn.lock` and `package.json` it already binds. `yarnPath` is not read: it is not
saved, and the lockfile already fixes the line in every case a command is confirmed for.

**Why.** A Yarn project's tool is `osv-scanner` (06 D-2), so the table cannot key on the tool's
version as npm's does. The two pieces of saved evidence decide the line without a new saved
field, and one function keeps Audit and the Agent agreeing.

### D-6 — The templates

**Decision.** For a Yarn project `commandContext` sets the tool to `yarn` and the version to
`Line`. The table gains:

```go
"yarn": {TemplateInstall: {1, 4}, TemplateRemove: {1, 4}, TemplateOverride: {1, 4}, TemplateRefresh: {4}},
```

— or what the slice 1 records support, whichever is smaller. The command text, with `<dir>` the
member directory and `<range>` the target written as D-8 says:

| Template | Yarn 1 | Yarn 4 |
| --- | --- | --- |
| install, root | `yarn add --ignore-scripts [--dev\|--optional] [--exact] <name>@<range>` | `yarn add --mode=update-lockfile [-D\|-O] [-E] <name>@<range>` |
| install, root of a workspace project | the same with `-W` | the same (Yarn 4 refuses `-W`) |
| install, member | `yarn --cwd <dir> add --ignore-scripts …` | `yarn --cwd <dir> add --mode=update-lockfile …` |
| refresh | none (D-7) | `yarn up -R --mode=update-lockfile <names…>`, sorted, once each |
| remove, root | `yarn remove --ignore-scripts [-W] <name>` | `yarn remove --mode=update-lockfile <name>` |
| remove, member | `yarn --cwd <dir> remove --ignore-scripts <name>` | `yarn --cwd <dir> remove --mode=update-lockfile <name>` |
| override | `npm pkg set 'resolutions[<name>]=<to>'` per member, then `yarn install --ignore-scripts` | the same `npm pkg set`, then `yarn install --mode=update-lockfile` |

Yarn 4 uses `yarn add` for an install, not `yarn up`: `yarn up` changes every workspace that
declares the package ([§1.c](#1c-measured-before-drafting-2026-12-21)), while a digest row names
one manifest. Refresh in Yarn 4 is project-wide, as npm's `update` and pnpm's `update -r` are.
Every template runs from the project directory (`cwd` as today).

**Why.** Each form is the one measured to move only what the row names. The flags that keep
scripts off are part of the command, so a pasted command never runs a package's script, and Yarn
4's commands change only the manifest and the lockfile; the project's own install follows under
its own rules. `--no-time-gate` is never written: Audit's targets already respect the project's
release age ([06 D-9](06-yarn.md#d-9--registry-and-release-age-settings)).

### D-7 — What stays without a command

**Decision.**

| Case | Reason | Why |
| --- | --- | --- |
| Refresh on Yarn 1 | `template_not_implemented` | Measured: `yarn upgrade` of a transitive package changes nothing, and of a declared one also moves its dependencies; no Yarn 1 command refreshes one package in range |
| Version-scoped override on either line | Not offered; the override member falls back to the flat key under its existing guards | Yarn matches a `resolutions` key against the declared range, not the installed version |
| Any template with a `failed` case on a line, guard cases aside (D-4) | `template_not_implemented` | Invariant 1; the issue's acceptance |
| A template Audit has for the line, on a Yarn major not in `CommandLines` (2, 3, 5 or later) | `template_unverified` | As npm: confirmed for a major only when that major was run |
| `Line` is 0 (pin and lockfile disagree, a pin without an exact version, Berry below metadata 8 without a pin, or no lockfile in the input) | `template_unverified` | The Yarn that will run is not known |
| Override on Yarn 1 when any member copy is a dependency a workspace member declares | `template_unverified` | Measured: a Yarn 1 resolution leaves a declared dependency's entry where it was |
| An install subject in `peerDependencies` | `template_unverified` | Neither line was measured adding to a peer section |
| An opaque declaration | `opaque_declaration`, as npm | Unchanged |

The rows that keep no command keep their class, target, selectors and prose next step, as today.

**Why.** `template_not_implemented` keeps the meaning it has: Audit has no command for this action
in this package manager line. `template_unverified` keeps its npm meaning: Audit has the command
but not for this version.

### D-8 — Scopes, flags and ranges

**Decision.** `dependencies` gets no section flag; `devDependencies` gets `--dev` (1) or `-D` (4);
`optionalDependencies` gets `--optional` (1) or `-O` (4); `peerDependencies` gets no command
(D-7). A declared exact pin (as `exactPin` decides) is written `<name>@<target>` with `--exact`
(1) or `-E` (4); any other declared range is written `<name>@^<target>`, the range npm's install
template writes.

**Why.** Both lines write the given range verbatim ([§1.c](#1c-measured-before-drafting-2026-12-21));
the flags state the section and the pin so the outcome does not depend on Yarn's defaults. The
harness confirms each form (D-6 cases `install-dev`, `install-optional`, `install-exact-scoped`).

### D-9 — Workspace members

**Decision.** A row's manifest decides the target, through `memberDir` as for pnpm: a member gets
`yarn --cwd <dir>`; the root of a Yarn 1 workspace project gets `-W`; refresh and override are
project-wide and run at the root. The harness records, for each line, `install-member`,
`install-workspace-root`, `remove-member` and `refresh-workspaces`, and the record's `member`
field names the directory. The digest prints the commands as for any row; the row's own manifest
already says which member it changes.

**Why.** `--cwd` works on both lines and needs only the directory the digest already has, where
`yarn workspace <name>` would need each member's package name. The measured `-W` rule of Yarn 1
and its refusal in Yarn 4 make the root a separate case.

### D-10 — Digest output

**Decision.** No new saved field and no new reason value. `dependencies.jsonl` rows of a Yarn
project gain `commands` where D-6 applies and keep `command_reason` otherwise. The project header
of `digest.md` gains one line for a Yarn project: `Commands: Yarn <n>` when `Line` is in
`CommandLines`, else `Commands: none; the Yarn version is not known` or
`Commands: none; Yarn <n> is not confirmed`. `ProjectInput` gains `YarnLine int`, set by the CLI
from the saved lockfile and pin; it is not saved. The published description of `commands` and
`command_reason` in `zazzles.audit.dependency.v1.schema.json` names Yarn.

A replay without the raw lockfile, which only the offline sample gallery does, has `YarnLine` 0
and so `template_unverified`. If the `capital` gallery page changes for that reason, slice 2
regenerates it and the PR lists the changed reasons.

**Why.** A user pasting a command, and the Agent applying one, must know which Yarn it was
confirmed for ([§1.c](#1c-measured-before-drafting-2026-12-21): the wrong line fails or migrates
the lockfile). One header line says it without a field.

### D-11 — The Agent's recommendation gate

**Decision.** `heldEcosystem` becomes a per-project decision. A Yarn project is admitted, and its
recommendations are read as an npm project's are, when `yarnlock.Line` of its committed lockfile
and `package.json` is in `CommandLines` and it is not a zero-install project. Otherwise it stays
held as today (status `unsupported`, recovery `review_capability`, first reason
`yarn_commands_unverified`), with a second reason that says why:

| Second reason | When |
| --- | --- |
| `yarn_line_unconfirmed` | `Line` is 0 or not in `CommandLines` |
| `yarn_zero_installs` | The committed tree has `.pnp.cjs` or any file under `.yarn/cache/` in the project directory |

The assessment's own reasons follow, as today. An admitted project's recommendations whose rows
have no command (a Yarn 1 refresh) are admitted with the rest, as pnpm's refresh rows are today;
the Agent applies them by the procedure of D-13 and proves them by trial and verification.
The strategy withholds a held project's candidates as today (`associations.go`); an admitted
project's candidates join the strategy.

Held or admitted, every Yarn project's affected copies stay in the signed objective (owner
decision 1). A held project still blocks `finish` until its copies are cleared.

**Why.** The Agent's safety comes from its trials, verification and comparison, not from the
command text: pnpm's refresh has no confirmed template and its rows are admitted. The line and
the install layout are what make Yarn work unsafe, so they are what the gate checks.
**Rejected alternative.** Holding each recommendation whose template has no command: it would
need the template table inside the Agent, which cannot import `audit/internal`, and it would hold
most fixes of a Yarn 1 project, whose transitive fixes are refreshes. [§10](#10-open-questions-for-the-owner)
Q3 keeps this open for the owner.

### D-12 — What a plan may change

**Decision.** `validatePlan` adds `yarn.lock` to its list of files a plan may change without a
design: `package.json`, `package-lock.json`, `pnpm-lock.yaml`, `yarn.lock`, matched by base name
as now. `.yarnrc.yml`, `.yarnrc`, `.pnp.cjs`, `.pnp.loader.mjs`, anything under `.yarn/` (cache,
releases, plugins, `install-state.gz`) still need a design.

**Why.** The commands of D-6 change only the manifest and the lockfile. `.yarnrc.yml` is the
project's registry and release-age policy (06 D-9; 06 D-11 binds it as `registry_policy`), so a change to
it is a policy change. Plug'n'Play's `.pnp.cjs` is generated code and `.yarn/cache` holds package
archives: admitting them without a design would let a plan commit code nobody reviewed, which is
why zero-install projects are held (D-11) rather than admitted with those paths.

### D-13 — How the Agent applies and verifies Yarn work

**Decision.** The Agent's reference pages state, for an admitted Yarn project:

1. In the trial checkout, run `yarn --version` in the project directory; its major must equal the
   line in the digest's `Commands: Yarn <n>` line. If it does not, do not run the commands;
   record the mismatch and hold the row.
2. Run the row's commands as printed, from the row's `cwd`, with `YARN_ENABLE_SCRIPTS=0` in the
   environment as well. The commands themselves keep scripts off.
3. For a Yarn 1 refresh row (no command): delete the `yarn.lock` entry blocks whose descriptors
   name the package, then run `yarn install --ignore-scripts`. The harness confirms this
   procedure on Yarn 1 as the record `refresh-entry-delete` (a procedure record: it gives no
   digest command).
4. Commit only `package.json` and `yarn.lock` files; any other changed file (for example
   `.yarn/install-state.gz`) is left out of the trial commit.
5. Verify as for npm: capture Audit on the trial commit, run `outcome` on both inventory
   requests, reconcile with `audit compare`, and check that only the row's package moved.
   Then `verify` and, when every association is cleared, `finish`.

**Why.** Steps 1 and 2 carry the harness's two conditions (the confirmed line, scripts off) into
the Agent's own run. Step 3 gives Yarn 1 refreshes a measured method instead of a guess. Step 5
is unchanged: the Agent's evidence, not the command, proves the fix.

### D-14 — User and Agent pages

**Decision.**

- **Slice 2** rewrites [Yarn commands](../../../docs/audit/reference/rules/planning.md#yarn-commands)
  (which commands are written, for which lines, scripts off, the header line, what has none and
  why), the `template_not_implemented` and `template_unverified` rows of
  `reference/rules/reasons.md`, the Yarn sentence of `reference/records.md`, the
  "no command" cell of `rules.md` and the Yarn candidates section of
  `reference/rules/ecosystems.md`.
- **Slice 3** rewrites the hold paragraphs of the Agent's `recommendations.md` and of
  `docs/agent/running-a-remediation.md` and `docs/agent/how-it-works.md` into the admission rule,
  the two held reasons and D-13, and adds the Yarn steps to `dependencies.md`. It marks 06 D-10
  and D-11 as superseded by this specification for commands and the gate.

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
  its log stays in the run log.
- **Hard constraints:** the invariants, the isolation of D-2, the delta rule of D-4, the reasons of
  D-7, the paths of D-12 and the acceptance criteria. **Adaptive:** helper and type names, file
  splits inside a package, the record's field order, the skeleton bodies.

**Halt conditions**, beyond those of 06:

1. A line's canary does not reach the stub (D-2). Stop the harness; run no case on that line.
2. Any request for a host other than the stub during a case.
3. Yarn 4 is not in Corepack's cache, or Yarn 1 is not on the path. Report it; download nothing.
4. The install template fails its record on either line. Every other decision depends on it;
   report the failure and the measured behavior.
5. An npm, pnpm, Python or PHP golden or sample changes.
6. `finish` cannot succeed in `TestSignedYarnJourney` for a reason other than the gate and
   `validatePlan` (for example the qualification of an OSV-Scanner capture). Report the reason;
   do not loosen the control check.
7. A slice cannot stay under `warn_files_per_pr` without cutting a cohesive change.
8. The `journey` fixture gives no refresh row offline; report the class Audit chose.

---

## 6. Acceptance criteria

**Slice 1**

- **AC1 — Opt-in.** Without `ZAZZLES_YARN_HARNESS=1`, `go test ./audit/internal/digest/` starts no
  Yarn, npm or Corepack process and passes with a `PATH` that has none of them. With it, a
  missing line fails the test with the line's name. (`TestYarnHarness`, run both ways; the
  always-on part also runs in CI.)
- **AC2 — Isolation.** With the variable set, each line's canary is recorded at the stub as a
  refused `CONNECT` to `registry.example.invalid` before the first case; a forced request for
  another host in a case fails that case; no file outside the test's temporary directories
  changes. (`TestYarnHarness/canary`, and a run log entry with `git status` before and after.)
- **AC3 — Recorded data checked offline.** `TestYarnConfirmations` reads `confirmations.json` and
  fails when: a case of the D-6 case table is missing for a line; a field of D-4 is missing; a
  name is not invented (`zz-` or `@zz-scope/`); a path is absolute or a URL names the stub's port;
  a date is not `YYYY-MM-DD`; or a record's `result` disagrees with the delta rule recomputed from
  its fixture's before lockfile and its recorded after lockfile.
- **AC4 — The delta rule.** `TestYarnLockDelta`, a table over small hand-written lockfile pairs
  of both formats: a correct install, refresh, remove and override pass; each of these fails —
  another package moved, the refresh moved a dependency of the named package (the measured
  `yarn upgrade` shape), the target missed, a manifest changed beyond the declaration, a remove
  left an orphan or dropped a shared entry.
- **AC5 — The measured outcomes stand.** The records reproduce [§1.c](#1c-measured-before-drafting-2026-12-21):
  install, remove and override confirmed on both lines, refresh confirmed on Yarn 4 and failed on
  Yarn 1 (`yarn upgrade <name>` recorded with its failures), `refresh-entry-delete` confirmed on
  Yarn 1, and the Yarn 1 override of a declared dependency failed. A different outcome is recorded
  as measured, the change log says so, and D-6 and D-7 follow the record.

**Slice 2**

- **AC6 — The line.** `TestLine` in `internal/yarnlock`, one table: v1 with no pin gives 1; Berry
  metadata 8, 9 and 10 with no pin give 4; Berry metadata 6 with no pin gives 0;
  `yarn@1.22.22` with v1 gives 1; `yarn@4.19.0+sha512.<hex>` with metadata 10 gives 4;
  `yarn@3.6.4` with metadata 6 gives 3; `yarn@4.19.0` with v1, `yarn@1.22.22` with Berry and
  `yarn@4.19.0` with metadata 6 give 0; `yarn@4`, `yarn@^4.0.0` and a URL give 0; an npm or empty
  pin is ignored.
- **AC7 — Printed exactly as confirmed.** `TestYarnCommandsMatchConfirmations`: for every
  `confirmed` record of a template (not a procedure), the digest's template function, given the
  case's subject, target, member and line, returns the record's `commands` byte for byte; for
  every template with a `failed` case on a line it returns no command and
  `template_not_implemented`, and for a guard case the guard's reason.
- **AC8 — Reasons.** `TestYarnCommandReasons`, one table over D-7: Yarn 1 refresh,
  `template_not_implemented`; an override member on either line, the flat key and never the
  version-scoped one; Yarn 3 and Yarn 5, `template_unverified`; `YarnLine` 0,
  `template_unverified`; Yarn 1 override with a declared member copy, `template_unverified`; a
  peer subject, `template_unverified`; an opaque declaration, `opaque_declaration`.
- **AC9 — Members and flags.** In the same table: a member row gets `--cwd <dir>`; the root of a
  Yarn 1 workspace project gets `-W` and of a Yarn 4 one does not; development, optional and
  exact subjects get their flags; refresh lists each name once, sorted.
- **AC10 — End to end.** `TestYarnDigestCommands` in `audit/cli`: `audit run --remediation-facts`
  (offline, fake OSV-Scanner) on the `journey` fixture in both lines writes a digest whose header
  says `Commands: Yarn 1` or `Commands: Yarn 4`, whose rows carry the D-6 commands, and whose
  `dependencies.jsonl` validates against its schema; the same bundle replayed with
  `audit ingest --raw` gives the same bytes; a Berry metadata 6 project gets
  `Commands: none; the Yarn version is not known` and no command.
- **AC11 — Nothing else moves.** `nice -n 15 go test -p 2 -count=1 ./audit/... ./internal/...`
  passes with every npm, pnpm, Python and PHP golden and sample unchanged; only the `capital`
  gallery page may change, and only in Yarn rows.

**Slice 3**

- **AC12 — Admitted.** `TestIntakeYarnAdmitted`: for a v1 and a Berry metadata 10 project, the
  recommendation evidence is `available` or `partial` for the assessment's own reasons, has no
  `yarn_commands_unverified`, carries the bundle's recommendations and plan, and the strategy has
  the project's candidates; the npm project of the same bundle is unchanged.
- **AC13 — Still held.** `TestIntakeYarnHeld` becomes a table: Berry metadata 6 with no pin, a
  pin that disagrees with the lockfile, and a committed `.pnp.cjs` or `.yarn/cache/` file each
  give `unsupported`, `review_capability` and the reasons `yarn_commands_unverified`, then
  `yarn_line_unconfirmed` or `yarn_zero_installs`, then the assessment's own; no recommendation
  is passed on.
- **AC14 — Plan paths.** `TestValidatePlan` rows: `yarn.lock` and `web/yarn.lock` pass;
  `.yarnrc.yml`, `.pnp.cjs`, `.yarn/cache/zz-child-npm-1.0.1-0.zip` and
  `.yarn/install-state.gz` give `source changes require design`.
- **AC15 — The journey (#397).** `TestSignedYarnJourney` in `agent/cli`, one case per line on the
  `journey` fixture: the baseline capture has an affected copy; inspect admits the project; a
  plan with route `refresh` (Yarn 4) or `minor` (Yarn 1 install) and paths `yarn.lock` (and
  `package.json` for the install) is proposed, reviewed, dispatched and observed; the trial
  commit holds the after lockfile the harness recorded for that case; `verify` accepts the fresh
  capture; `finish` succeeds with `Final.Cleared` equal to the original keys.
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
- **Tables, not copies.** The line (AC6), the delta rule (AC4), the reasons and flags (AC8, AC9),
  the held cases (AC13) and the plan paths (AC14) are one table each; a new case is a row.
- **One end-to-end test per module**: `TestYarnDigestCommands` for Audit and
  `TestSignedYarnJourney` for the Agent, with fake OSV-Scanner outputs as 06's tests use.
- **Not tested apart:** each flag inside the harness (the record covers it), the npm and pnpm
  templates (the full test run and their goldens cover them, AC11), and `yarn --version` in the
  Agent's procedure (it is a reference-page instruction, checked by review).

**Case table** (the harness runs each on both lines unless the line is named):

| Case | Template | Fixture and subject |
| --- | --- | --- |
| `install` | install | `app`, `zz-parent` to 1.1.0 |
| `install-dev` | install | `app`, `zz-tool` to 1.1.0 |
| `install-optional` | install | `app`, `zz-opt` to 1.0.1 |
| `install-exact-scoped` | install | `app`, `@zz-scope/pkg` 1.0.0 pinned exactly, to 1.0.1; and `zz-dot.js` to 1.0.1 |
| `install-member` | install | `workspaces`, `zz-a`'s `zz-parent` to 1.1.0; `zz-b` must keep 1.0.0 |
| `install-workspace-root` | install | `workspaces`, the root's `zz-leaf` to 1.0.1 |
| `refresh-transitive` | refresh | `app`, `zz-child` (both descriptors) |
| `refresh-declared` | refresh | `app`, `zz-parent` within `^1.0.0`; its `zz-child` must not move |
| `refresh-two-majors` | refresh | `app`, `zz-child` where 0.9.0 and 1.0.0 are both locked; each stays in its range |
| `refresh-workspaces` | refresh | `workspaces`, `zz-child` |
| `refresh-entry-delete` (Yarn 1 only, procedure) | refresh | `app`, `zz-child` |
| `remove` | remove | `app`, `zz-tool` |
| `remove-member` | remove | `workspaces`, `zz-b`'s `zz-tool` |
| `override` | override | `app`, `zz-child` to 1.0.1 and `zz-dot.js` to 1.0.1 |
| `override-declared` | override | `app`, `@zz-scope/pkg` (declared) to 1.0.1; a guard case on Yarn 1 |

On Yarn 1 the refresh cases run `yarn upgrade --ignore-scripts <names…>`, the nearest Yarn 1
command, and are expected to fail ([§1.c](#1c-measured-before-drafting-2026-12-21)); the record
keeps what it did.

---

## 8. TDD entry point and execution sequence

**First failing test (slice 1):** `TestYarnConfirmations` against an absent
`confirmations.json`. **Slice 2:** `TestYarnCommandsMatchConfirmations`. **Slice 3:**
`TestIntakeYarnAdmitted`.

| Phase | Slice | Work | Green when |
| --- | --- | --- | --- |
| 1 | 1 | Move the stub helpers; the delta rule | AC4; `pmintegration` still builds (`go vet -tags pmintegration ./audit/internal/digest/`) |
| 2 | 1 | Harness, canary, fixtures; one run with both variables | AC1, AC2, AC3, AC5; review; draft PR |
| 3 | 2 | `yarnlock.Line`; `YarnLine` in the input; templates and reasons | AC6 to AC9 |
| 4 | 2 | Header line, CLI test, schema descriptions, pages | AC10, AC11; review; draft PR |
| 5 | 3 | Gate, held reasons, strategy, `validatePlan` | AC12 to AC14 |
| 6 | 3 | Journey; reference and user pages; 06 status | AC15 to AC17; review; draft PR |

```mermaid
sequenceDiagram
    participant H as TestYarnHarness (opt-in)
    participant S as stub registry (httptest)
    participant Y as Yarn 1.22 / Yarn 4.19
    participant D as confirmations.json
    participant A as audit digest
    participant G as Agent (intake, control)
    H->>Y: canary with registry.example.invalid
    Y->>S: CONNECT (refused, recorded)
    H->>Y: case commands, scripts off
    Y->>S: packuments and tarballs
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
	Template, Case, Fixture, Member            string
	Commands                                   []string
	Named, Target, Result                      string
	Failures                                   []string
	LockfileDelta                              []versionMove
	ManifestDelta                              []manifestMove
	Date                                       string
}

// yarnDelta compares two lockfiles of one line by resolved edges and locked pairs (D-4).
func yarnDelta(before, after []byte, manifests map[string][]byte) (edges []edgeMove, pairs pairDiff, err error)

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
		cc.tool, cc.version = "yarn", ""
		if line := b.in.Projects[b.index].YarnLine; line > 0 {
			cc.version = strconv.Itoa(line)
		}
	}
	return cc
}
```

---

## 9. Definition of done

- [ ] Slice 1's harness run is in the run log with both Yarn versions, the canary result and
      `git status` before and after.
- [ ] AC1 to AC17 each have their test or command and its result in the acceptance record.
- [ ] `go vet`, `CGO_ENABLED=0 go build ./audit/...` and the test runs of AC11 and AC17 pass on
      each branch; `go vet -tags pmintegration ./audit/internal/digest/` builds.
- [ ] Only changed Go files are formatted; `doc-check` passes on changed pages.
- [ ] `tools/prsize` reports each slice under `warn_files_per_pr` against its pinned base.
- [ ] Each draft PR has its independent review and the fixes as comments.
- [ ] Every limit named here and not fixed (Yarn 2, 3 and 5; version-scoped resolutions;
      zero-install projects) has a Feature issue linked from its PR.

## 10. Open questions for the owner

None blocks slice 1. The lead defaults below stand unless the owner revises them; each is a
policy choice with two valid answers.

- **Q1 — The `resolutions` template runs `npm pkg set`** (D-6). Yarn has no command that writes
  `package.json` fields. **Default:** use `npm pkg set 'resolutions[<name>]=<to>'`: npm comes with
  every Node.js install Yarn runs on, `pkg set` only edits the manifest, its bracket form is
  already confirmed for npm 12, and the record names the npm version it ran with.
  **Alternative:** no command for a Yarn override (`template_not_implemented`) and a prose step
  to edit `resolutions` by hand.
- **Q2 — Zero-install projects are held** (D-11, D-12). **Default:** hold a project that commits
  `.pnp.cjs` or `.yarn/cache/` with `yarn_zero_installs`, because a plan would have to commit
  generated code and package archives nobody reviews. **Alternative:** admit those paths in a plan
  without a design and have the Agent run a full `yarn install` with scripts off to regenerate
  them.
- **Q3 — The gate admits a project, not each recommendation** (D-11). **Default:** a project on a
  confirmed line is admitted whole, as pnpm's is, and a Yarn 1 refresh row without a command is
  applied by the confirmed `refresh-entry-delete` procedure (D-13). **Alternative:** hold each
  recommendation whose row has no command with a reason of its own; its targets stay in the
  objective, so a Yarn 1 project with refresh fixes still cannot reach `finish`.

## 11. Run log protocol

`.zazz/ephemeral/audit-yarn-run-log.md`, local and append-only: the harness runs with the exact
Yarn, Node and npm versions, the canary results, deviations from §1.c, phase completions with
commit and test result, and the model of each agent.

## 12. Agent implementation prompt

```text
You are the Opus lead for Dependency Audit 22 (Yarn commands, issue #397).
Checkout: the assigned audit-reports-refined worktree. Verify pwd, branch, status and
`git worktree list` first. Slice 1's branch is audit-yarn-commands-harness, cut from
audit-yarn-commands-spec.

Read .zazz/specifications/audit/22-yarn-commands.md end to end, then its §1 reading for the slice
at hand. Load the skill spec-driven. Keep the run log named in §11.

Order: the phases of §8, test-first. Slice 1 ends with one harness run on both Yarn lines
(halt conditions 1 to 4 apply), then the scope count, an independent Fable review with fixes, and
a draft PR. Only then cut audit-yarn-commands-audit, then audit-yarn-commands-agent.

Rules that do not bend: the invariants of §2; the harness reaches only its stub and runs only with
ZAZZLES_YARN_HARNESS=1; no command without a confirmed record; no new saved field and no schema
version change; held targets stay in the objective; candidate_evaluation_version stays 11; no
golden of another ecosystem changes; invented names only; no merge, no push to stage.

Pass an explicit model to every agent, begin its description with the model, and show an agent,
role and model table when you start agents and in every report.

Verifier (fresh context, Fable): "Check branch <name> against
.zazz/specifications/audit/22-yarn-commands.md. For each acceptance criterion of its slice, run
the named test and say pass or fail with the output. Then look for: a Yarn command the records do
not confirm, a record whose result its own lockfiles contradict, a harness setting that lets a
request leave the stub or a script run, a Yarn reason that differs from D-7, a path a plan may now
change beyond yarn.lock, a held project whose copies left the objective, and any npm or pnpm
output that changed. Report findings with file and line."

Deliver: three draft PRs with passing tests, the acceptance record in this specification's change
log, and the run log.
```

## 13. Implementation and review change log

2026-12-21 — Drafted, with the measurements of [§1.c](#1c-measured-before-drafting-2026-12-21).
No changes recorded yet.
