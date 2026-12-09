# Audit 12 — Accept and report npm release-age settings

**Drafted:** 2026-12-07; revised 2026-12-08 after an independent review.
**Branch:** `audit-12-release-age`, on `audit-13-08-vendored`. **Size:** medium.
**Evaluator change:** none. The policy record is an additive field outside `candidates[]`, and
selection is unchanged.

## 0. Capability

Accept a supported numeric release-age declaration through Audit's read-only config gate: npm
`min-release-age` (days, `.npmrc`), pnpm `minimumReleaseAge` (minutes, `pnpm-workspace.yaml`)
and, before pnpm 11, `minimum-release-age` (minutes, `.npmrc`). Capture the declaration in every
run, save the normalized policy in `findings.json`, and show the declared setting, its source and
the effective minimum in the run conditions, before the first advisory or library section.
Retain the existing Audit floor when there is no project setting.

## 1. Required reading

- [The release-age rule](../../../docs/audit/rules.md#how-targets-are-chosen-on-real-graphs)
  and [`candidates[].release_age`](../../../docs/audit/findings-schema.md#candidate-evidence).
- [Audit 10 evaluator 5](10-real-target-recommendations.md#evaluator-5-iteration-29-after-the-round-3-re-plan),
  [testing standards](../../standards/testing.md) and [AGENTS.md](../../../AGENTS.md).
- [13.09](13-agent-ready-output/09-decision-first-report.md) sections 3 and 6 (AC5): 09 later
  moves this specification's overview block into the report's run-conditions section and keeps
  this specification's test passing with its assertions unchanged.
- Code to trace: `validatedConfig`, `safeProjectConfig`, `safeRC`, `approvedRC`,
  `safePNPMConfig` and `workspaceSettings` in `audit/internal/run/config.go`; `readReleaseAge`,
  `npmrcValue`, `setReleaseAge`, `effectiveReleaseAge` and `attachReleaseAge` in
  `audit/cli/recommendation_release_age.go`; `captureCopyDeclarations` in
  `audit/cli/copy_evidence.go`; `MinReleaseAge` in `audit/internal/model/run_record.go`;
  `fillHeader` in `audit/internal/digest/header.go` and `writeConditions` in
  `audit/internal/digest/markdown.go`; `releaseAgeView` in `audit/cli/recommendation_report.go`;
  `audit/internal/report/report.html` and `summary.go`.

**Cause.** The gate and the reader disagree in three ways:

- **Keys.** `safeRC` accepts only `approvedRC`, registry scopes and registry credentials, so
  `min-release-age` and `minimum-release-age` in any `.npmrc` fail the gate. `workspaceSettings`
  accepts only `packages`, `allowBuilds`, `onlyBuiltDependencies`, `saveExact`, `registry`,
  `strictSsl`, `overrides` and `minimumReleaseAgeExclude`, so `minimumReleaseAge` fails too.
  `readReleaseAge` reads all three keys, and `docs/audit/rules.md` promises they apply, but in a
  live run only the pnpm 11 default can reach the evaluator.
- **Locations.** The gate walks every ancestor `.npmrc` up to the filesystem root and reads the
  user `~/.npmrc` and the pnpm user files. The reader reads only the project directory and its
  ancestors inside the target (`os.OpenRoot(target)`), and never user configuration. The gate
  checks `pnpm-workspace.yaml` only in the project directory; the reader also reads it in
  ancestors. Environment values such as `npm_config_min_release_age` are dropped from the child
  environment.
- **Malformed values.** The reader turns an unparsable value into `source: "unknown"` with 0
  minutes, and the effective minimum then falls back to the floor in silence. `ParseFloat` also
  accepts `NaN`, `Inf` and `1e3`.

Capture is also incomplete: `captureCopyDeclarations` calls `readReleaseAge` only with
`--remediation-facts`, and the floor is recorded only with remediation facts. The digest's
release-age condition prints only the effective minimum from the companion, and the HTML report
words the floor as "Zazzles floor" while the digest writes `zazzles-floor`.

**Evidence.**

| Run | Result |
| --- | --- |
| Synthetic offline npm root, `.npmrc` `min-release-age=1`, `--remediation-facts` | Exit 3 before auditing: "unsupported package-manager configuration; audit scope and read-only execution could not be verified" |
| Synthetic offline pnpm root, `pnpm-workspace.yaml` `minimumReleaseAge: 60` | Exit 3, the same message |
| NodeGoat-fixed run, 2026-12-07, no project setting | `candidates[].release_age` is `{minutes: 1440, source: "zazzles-floor"}`: the floor applied correctly |
| Saved vuln-nextjs bundle (evaluator 4), re-evaluated | `candidates[0].release_age` is `null` and the digest prints no release-age condition, although the live run used pnpm 11.25.0 |

The two synthetic fixtures reproduce the defect.

## 2. Invariants

- Audit's configured floor supplies the default in the absence of a project minimum. Its
  default is one day. A stricter project minimum wins under the existing rule
  (`effectiveReleaseAge`).
- Preserve explicit zero, units, assessment time and the existing meaning of the CLI floor
  override. Never lower the effective policy, and never treat an invalid declaration as absent.
- Native auditing stays read-only. Never persist npm settings in the target, and never retain raw
  config text, registry credentials or unrelated environment values in evidence.
- The candidate forecast uses the same effective minimum as the recommendation.
- `candidates[].release_age` keeps its meaning and its bytes. Which recommendations are selected,
  and every field of `candidates[]`, are unchanged.
- The gate and the reader use one list of configuration locations and one grammar.
- Replay never infers a policy that was not captured.

## 3. Scope

| Path | New or modified | Reason |
| --- | --- | --- |
| `audit/internal/run/release_age.go` | New | The one list of locations and the grammar (3.1, 3.2), used by the gate and the reader |
| `audit/internal/run/config.go` | Modified | The gate admits the keys on the list with a valid value; the key elsewhere fails with `release_age_scope_unsupported` |
| `audit/internal/run/config_test.go` | Modified | Existing gate cases that expect the keys to fail are updated |
| `audit/cli/recommendation_release_age.go` | Modified | The reader uses the shared list and grammar; the policy record of 3.4 is computed here |
| `audit/cli/copy_evidence.go` | Modified | The declaration is captured in every run, with the capture marker of 3.3 |
| `audit/cli/recommendation_report.go` | Modified | `releaseAgeView` writes the source code in a code span instead of a display name |
| `audit/internal/model/findings.go` | Modified | `projects[].release_age_policy` |
| `audit/internal/report/report.html`, `html.go`, `summary.go` | Modified | The run-conditions section and its release-age lines (3.5) |
| `audit/internal/digest/header.go`, `markdown.go` | Modified | The digest's release-age condition reads the policy record; layout otherwise unchanged |
| `audit/schema/zazzles.audit.v1.schema.json` and the `docs/audit/schema/` copy | Modified | The additive findings field |
| `docs/audit/rules.md` | Modified | Supported locations, grammar, failure reasons and the overview |
| `docs/audit/findings-schema.md` | Modified | `projects[].release_age_policy`; `candidates[].release_age` points to it |
| `audit/cli/recommendation_release_age_test.go`, `audit/internal/report/report_test.go`, `audit/internal/digest` tests, `audit/cli/saved_bundles_test.go` | Modified | The tests of section 6 |
| `audit/testdata/golden/*.report.html`, `*.summary.md` | Modified | Regenerated for the run-conditions section, each difference explained |

Not changed: pnpm exclusion handling (`minimumReleaseAgeExclude`), advisory policy, the
package-manager scope protections other than the three keys, publication rules, version
discovery, targets and their selection, the companion and `candidates[]`, `agent/`, `scan/`.

### 3.1 Supported locations

The supported locations for a project are, nearest first, the project directory and each of its
ancestors inside the audited repository (the `--target` directory), and in each:

| Manager | File | Key | Unit |
| --- | --- | --- | --- |
| npm | `.npmrc` | `min-release-age` | days |
| pnpm | `pnpm-workspace.yaml` | `minimumReleaseAge` | minutes |
| pnpm before 11 | `.npmrc` | `minimum-release-age` | minutes |

Precedence is the reader's today: for pnpm, the nearest `pnpm-workspace.yaml` that sets the key,
then, before pnpm 11, the nearest `.npmrc`, then the pnpm 11 default; for npm, the nearest
`.npmrc`. Within one `.npmrc` the last assignment wins. pnpm 11 ignores `minimum-release-age`, as
the reader does now; the gate still validates it.

The gate and the reader take this list from one function in `audit/internal/run/release_age.go`.
The gate validates the key's value in every file on the list, including an ancestor
`pnpm-workspace.yaml`, which it does not read today. A key of the other manager (for example
`minimum-release-age` in an npm project) stays unsupported, as today.

The key in any other file the gate reads fails the gate with the reason
`release_age_scope_unsupported` (exit 3): an `.npmrc` above the audited repository, the user
`~/.npmrc`, the pnpm user `rc`, `.npmrc` and `config.yaml`. The project's `reason` starts with
the code. Environment values are not read, and `npm_config_*` and `pnpm_config_*` release-age
variables stay out of the child environment.

### 3.2 Grammar

A value is the text after `=` (`.npmrc`) or `:` (`pnpm-workspace.yaml`), trimmed, with one pair
of surrounding quotes removed as `npmrcValue` does. It MUST match `^[0-9]+(\.[0-9]+)?$` and be at
most 10 years once converted to minutes (`maxReleaseAgeMinutes`: 3,650 days, 5,256,000 minutes).
Minutes are rounded as `setReleaseAge` does. A malformed or out-of-range value fails the gate
with exit 3 and the existing unsupported-configuration message, the existing explicit-failure
policy. There is no silent fallback to the floor: for a file on the list the reader's `unknown`
branch for a malformed value becomes unreachable, and it is kept only as a guard.

### 3.3 Capture

The declaration is captured for every npm and pnpm project whose declarations are captured (a
project with a lockfile), in every run, with or without `--remediation-facts`.
`captureCopyDeclarations` calls `readReleaseAge` unconditionally, and `declarations.json` gains
`release_age_checked: true` whenever the reader ran. The other declaration readers keep their
current condition.

A `declarations.json` without `release_age_checked` is from an earlier bundle. Its policy is
captured only when it holds a `release_age` record; otherwise the policy is not captured. Such a
project's run-conditions line names the minimum its companion records as applied
(`candidates[].release_age`), when there is one (3.5); nothing is inferred and
`release_age_policy` stays omitted.

### 3.4 The policy record

`findings.json` gains `projects[].release_age_policy`, written for each npm or pnpm project whose
policy was captured and omitted otherwise:

| Field | Content |
| --- | --- |
| `declared` | `minutes` and `source` (`.npmrc`, `pnpm-workspace.yaml`, `pnpm-11-default`); or `state: "none"` when no file on the list sets the key and no pnpm 11 default applies; or `state: "disabled"` with `source` for an explicit zero |
| `floor_minutes` | Audit's floor in minutes (`options.min_release_age`, 0 when turned off). Present only with candidate evaluation |
| `effective` | `minutes` and `source` from `effectiveReleaseAge` (sources above plus `zazzles-floor`; 0 minutes with `zazzles-floor` when the floor is off and nothing is declared); or `state: "not_applied"` when candidate evaluation is off |

A pnpm project whose version could not be determined and that declares nothing keeps the
reader's existing `unknown` result; it is written as `declared: {state: "unknown"}`.

`candidates[].release_age` keeps its meaning and bytes; when it is present it equals
`effective`. The record is written from saved declarations and the saved floor, so `--raw`
replay and `audit report` reproduce it. In every output the sources are written as the codes
above, in code spans.

### 3.5 Rendering

The overview lists one line per npm or pnpm project, labelled by directory and ecosystem; when
every project has the same policy, one line names them all. Each line reads:

- `Release age: declared <n> minutes (<source>); effective <m> minutes (<source>).`
- `declared none` or `declared disabled (<source>)` in place of the declared value, and
  `declared unknown` for the pnpm case of 3.4.
- Without candidate evaluation, `effective: not applied (candidate evaluation off)`.
- A project without a captured policy: `Release age: declared not captured; effective <m>
  minutes (<source>).` when its companion records `candidates[].release_age`, taken from that
  record; otherwise `Release age: not captured.`

Placement:

- **HTML report.** A section with the attribute `data-section="run-conditions"`, placed after the
  repository overview and before the first advisory or library section, holds the lines. Codes
  are `<code>` elements.
- **`summary.md`.** A `## Run conditions` heading before `## Findings` holds the lines, with
  codes in code spans.
- **`digest.md`.** The release-age condition in each project's `## Run conditions` line becomes
  the same text, from `projects[].release_age_policy` instead of the companion, and is written for
  every npm or pnpm project the digest describes there, including `not captured`. The layout of
  the digest is otherwise unchanged.

The report, the summary and the digest use the same words for the same project. 13.09 moves the
HTML and Markdown blocks into its run-conditions section; this specification's tests assert by
the section marker and by the line text, not by neighbouring headings.

## 4. Decisions

1. **One manager-specific check, shared by the gate and the reader.** It admits the three bounded
   numeric keys on one list of locations and reuses the same normalized value for candidate
   assessment. A broad config allowlist change would weaken the read-only boundary and let the
   two readers disagree.
2. **Distinguish declared from effective.** An unset declaration shows `declared none` with the
   floor as effective. A declaration keeps its source and value even when Audit's floor is
   stricter. Explicit zero shows `disabled`, and a run without candidate evaluation shows
   `effective: not applied`.
3. **Keep the existing forecast policy.** A preview uses the reported effective minimum.
   Defaulted policy is an expected result, as the NodeGoat-fixed run demonstrated.
4. **Save the normalized policy in `findings.json`, not the companion.** It then exists with and
   without remediation facts and reaches the report, the summary and the digest from one record.
   Only normalized policy and provenance are saved, never raw config text.
5. **No evaluator change.** The record is additive and outside `candidates[]`; selection is
   unchanged.
6. **Fail on a malformed value.** The gate's existing explicit-failure policy applies rather than
   an `unknown` that would let the floor stand in silently.
7. **Configuration outside the repository is unsupported, not read** (section 10).

## 5. Implementation rules

Use the assigned checkout and repository toolchain. Use a local npm stub and saved publication
times. Preserve existing guards. Changes to the fallback rule, the supported locations or the
grammar outside this contract go to the project owner first.

## 6. Acceptance criteria

Each criterion names its test, package and runner. "CI" tests use synthetic fixtures with invented
names. "Lead" means run by the lead with `ZAZZLES_AUDIT_SAVED_BUNDLES` set; those tests are
skipped without it because the bundles are not in the repository. The floor arithmetic (absent,
stricter and lower declarations, floor 0) is already covered by `TestEffectiveReleaseAge` in
`audit/cli` and is not duplicated.

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | Through the runner stub, offline, with `--remediation-facts`: npm `.npmrc` `min-release-age=1`, pnpm `pnpm-workspace.yaml` `minimumReleaseAge: 60` and pnpm 10 `.npmrc` `minimum-release-age=60` each run both requested native scopes instead of exiting 3. `release_age_policy.declared` is `{1440, .npmrc}`, `{60, pnpm-workspace.yaml}` and `{60, .npmrc}`, and `effective` and `candidates[].release_age` equal `effectiveReleaseAge` for the run's floor. | `TestNPMReleaseAgeConfigAndPolicy` in `audit/cli`, CI |
| AC2 | The key in an ancestor inside the target is accepted and read, and the source the reader reports is the file the gate validated. The key in an `.npmrc` above the target, in the user `~/.npmrc` and in each pnpm user file fails with `release_age_scope_unsupported`, exit 3. `abc`, `1e3`, `NaN`, `Inf`, `-1`, `1.`, 3,651 days and 5,256,001 minutes fail with exit 3. Explicit zero gives `declared: {state: "disabled", source}`; `--min-release-age=0` gives `floor_minutes: 0`. `npm_config_min_release_age` in the parent environment is neither read nor passed to the child. The other manager's key and unrelated unsafe keys still fail. | `TestNPMReleaseAgeConfigAndPolicy` (table) in `audit/cli`, CI |
| AC3 | Two projects with different policies, and cases for `declared none`, a declaration below the floor, `disabled`, no candidate evaluation and no captured policy. In HTML each project's release-age text is inside the element with `data-section="run-conditions"`; in `summary.md` it is between `## Run conditions` and the next `## ` heading. In both it precedes every occurrence of the fixture's library names and advisory IDs outside that section. Its text equals the digest's release-age condition for the project, with sources as code. No raw config text, registry URL or credential from the fixtures appears in any output. | `TestReleaseAgeReportOverview` in `audit/internal/report`, CI |
| AC4 | Recommended and forecast releases use the same minimum and captured assessment time; a too-new clearing release keeps `upgrade-blocked` with `release_too_new`. `--raw` replay and `audit report` reproduce `release_age_policy`, `candidates[].release_age` and the overview byte for byte. A bundle whose `declarations.json` has neither `release_age_checked` nor `release_age` omits the policy, with `candidates[].release_age` unchanged; it renders `declared not captured; effective <m> minutes (<source>)` from that record, or `not captured` when the record is absent. | `TestNPMReleaseAgeRawReplay` and `TestReleaseAgeForecastMinimum` in `audit/cli`, CI |
| AC5 | The digest's release-age condition has each form of 3.5 and is written for a project without candidate evaluation and for one without a captured policy; the rest of the run-conditions line is unchanged. | `TestReleaseAgeDigestCondition` in `audit/internal/digest`, CI |
| AC6 | The findings schema accepts `projects[].release_age_policy` in both copies, and the field is documented. | `TestSchemaDocumented` and the schema tests in `audit/internal/schema`, CI |
| AC7 | The pnpm reproduction of section 1 passes the gate, and its pnpm 11 default case gives `declared: {1440, pnpm-11-default}`. | `TestNPMReleaseAgeConfigAndPolicy` in `audit/cli`, CI |
| AC8 | The saved vuln-nextjs bundle, re-evaluated offline, prints `Release age: not captured.` in the digest, the summary and the report, and `candidates[0].release_age` stays `null`. The saved NodeGoat bundle prints `Release age: declared not captured; effective 1440 minutes (`zazzles-floor`).` from its companion, and no `release_age_policy`. | Lead: `TestSavedBundleReleaseAge` in `audit/cli` |

## 7. Test strategy

A synthetic npm root and a pnpm root with the runner stub reproduce the exit 3 cases, assert both
native inputs, and check located, out-of-scope, malformed, zero and unsafe settings. Publish
timestamps are fixed. Two projects with different policies verify placement and labels. Today's
pnpm exclusion behaviour stays covered by `TestReadReleaseAge`.

## 8. TDD entry point and sequence

Start with the npm `.npmrc` case in `TestNPMReleaseAgeConfigAndPolicy`, failing. Then: the shared
list and grammar (3.1, 3.2); the gate; capture in every run (3.3); the policy record (3.4); the
digest condition, the report and the summary (3.5); replay; schema and documentation. Run
`go test -count=1 ./audit/...`, `go vet ./audit/...`, the Audit build and the scoped
documentation checks.

## 9. Definition of done

- [ ] AC1 to AC7 pass; AC8 measured by the lead and recorded in the run log and the pull request.
- [ ] Changed goldens are explained.
- [ ] `docs/audit/rules.md` states the supported locations, the grammar and the failure reasons as
  what Audit does and why, in the same pull request.
- [ ] Audit tests, vet, build and applicable Markdown checks pass.

## 10. Open questions

None blocking. One decision was taken on a default, for the owner to confirm:

- User-level and above-repository `min-release-age` (and the pnpm keys in pnpm user
  configuration) fail the gate with `release_age_scope_unsupported` instead of being read.
  Reading them would need the reader to leave the target root and a new source code such as
  `user-.npmrc`.

## 11. Run log protocol

Append config acceptance, report output checks and replay results to
`.zazz/ephemeral/audit-evaluator-run-log.md`.

## 12. Implementation prompt

Implement release-age config acceptance and reporting from this specification. Start with the
synthetic npm reproducer, share one location list and grammar between the gate and the reader,
capture the policy in every run into `projects[].release_age_policy`, and render it in the run
conditions of the report, the summary and the digest. Keep the floor and target and forecast
behaviour, and keep `candidates[]` byte-identical.

## 13. Implementation and review change log

- 2026-12-08, review before implementation (independent read against the code as built): V51
  pnpm keys in scope; V52 one location list, `release_age_scope_unsupported` elsewhere,
  environment not read; V53 capture in every run, `effective: not applied`; V54
  `projects[].release_age_policy` named; V55 grammar and exit 3 on malformed values; V56
  `not captured`, no inferred default, saved vuln-nextjs case; V57 no evaluator change; V58
  placement by section marker, digest line owned here, source codes as the one vocabulary; V59
  header, file table, criteria with package and runner, `TestEffectiveReleaseAge` cited; V60 pnpm
  reproduction added; V64 the digest release-age line moved here from 13.09; V71 branch and base
  stated. All applied.

- 2026-12-09, implementation (where the text was silent or could not be built as written):
  - **Precedence.** "The nearest `pnpm-workspace.yaml` that sets the key" contradicts "the
    reader's today": the reader stops at the nearest workspace file that exists, which is the
    workspace's own. Kept the reader's rule; the gate still validates the key in every file on
    the list. Read 3.1 as "the nearest `pnpm-workspace.yaml`".
  - **Grammar details** (corrected by the review below). One matching pair of quotes is
    removed from a value (`npmrcValue` trimmed any number), so a quoted value is accepted;
    `.npmrc` release-age keys compare exactly, as npm does; every assignment of the key in an
    `.npmrc` must be valid, not only the last. In YAML only a plain top-level
    `minimumReleaseAge: <value>` (optionally with a trailing comment) is read; a quoted key, a
    flow-style or repeated key fails the gate, a nested key is not the setting, and the reader
    keeps `unknown` only as a guard.
  - **Scope.** Any of the three keys outside the repository fails with
    `release_age_scope_unsupported`, the other manager's key included; inside the repository
    the other manager's key keeps the generic failure. When the same walk also meets an unsafe
    key, the generic failure wins. `audit tools` (no target) treats every location as outside
    a repository.
  - **Record and rendering.** `effective` and `floor_minutes` are written whenever candidate
    evaluation was requested, whatever a project's candidate status. The digest also writes
    the condition for an npm or pnpm project whose copies were not computed, after
    "copies not computed (...)". The HTML section and `## Run conditions` sit right after the
    repository overview (before maintenance, platform and summary blocks) and are omitted when
    no npm or pnpm project exists; a line reads `<dir> (<ecosystem>): Release age: ...`.
    `releaseAgeView` became `CandidateProjectSources.ReleaseAgeSource` (in
    `audit/internal/model/remediation.go`), rendered as a code span or `<code>`.
  - **Files beyond section 3.** New `audit/internal/model/release_age.go` (record and its one
    wording function) and `audit/internal/report/release_age.go`; `audit/cli/manifest.go`
    (the record is written at publish), `audit/cli/replay.go` (the saved record is left out
    when comparing enrichment evidence), `audit/internal/report/json.go` (the record is
    validated on read). Tests are in new files: `audit/cli/release_age_policy_test.go`,
    `audit/cli/release_age_replay_test.go`, `audit/internal/report/release_age_test.go`,
    `audit/internal/digest/release_age_test.go`, `audit/internal/run/release_age_test.go`.
  - **Goldens.** Regenerated: the five digest goldens under `audit/testdata/digest/` and the
    fixture bundle's `digest.md` gain the release-age condition (`not captured` for synthetic
    inputs without declarations); `golden/*.findings.json`, the enriched golden and the fixture
    bundle gain `release_age_policy`; `vuln-nextjs` report and summary, `monorepo.summary.md`
    and the enriched report and summary gain the run-conditions block; run manifests change
    only in the digests of `declarations.json` (now with `release_age_checked`), `digest.md`
    and `findings.json`.
  - **Measurement** against 13.08 (5 re-evaluated bundles, 3 live raw replays): affected,
    cleared, left, every digest row, `dependencies.jsonl` and `remediation.json` unchanged;
    `findings.json` differs only in `release_age_policy` (written for the fresh and live
    vuln-nextjs: `{1440, pnpm-11-default}`, floor 1440, effective `{1440, pnpm-11-default}`).
    The bundles saved before this change hold no capture marker, so the npm bundles (NodeGoat,
    vulnerable-node) and the saved vuln-nextjs now print `Release age: not captured.` where
    the digest printed `effective 1440 minutes (zazzles-floor)` from the companion; the floor
    still applies and `candidates[].release_age` is unchanged. This is what 3.3 and AC8
    require.
- 2026-12-09, independent review (PR 101, `.zazz/ephemeral/audit-evaluator-review/pr101-findings.md`),
  each resolved with a failing test first:
  - **Rock 1, bare CR in `.npmrc`.** Fixed: `run.ConfigLines` splits on runs of CR and LF as
    npm's ini parser does; `checkRC`, `ReleaseAgeValue`, pnpm workspace discovery
    (`pnpmManifestMembers`) and the public-registry check (`registrySettingsArePublic`) use it.
    Tests: `TestReleaseAgeGateLineEnds`, `TestReleaseAgeValue`, `TestRegistrySettingsLineEnds`,
    `TestPNPMWorkspaceMembersLineEnds`, CR rows of `TestNPMReleaseAgeConfigAndPolicy`.
  - **Rock 2, bare CR in `pnpm-workspace.yaml`.** Fixed by normalising line ends as YAML does
    (CR, LF and CRLF all end a line) in the same splitter, and by requiring the YAML decoder to
    agree with the line grammar (`WorkspaceReleaseAge`), so the gate cannot pass a key the
    decoder reads; the 3.2 `unknown` branch is unreachable again. Failing closed on every bare
    CR was rejected: it would refuse files the package managers read normally.
  - **Rock 3, gate and reader disagree.** Fixed: `run.WorkspaceReleaseAge` is the one reading
    of a workspace file, used by the gate (project and ancestor files) and the reader; a line
    that only mentions the key is not the setting. Test: `TestReleaseAgeGateReaderAgree`
    (property table: gate accepts ⇒ the reader's answer is the validated one, never
    `unknown`), and the comment row of the cli table (`{1440, pnpm-11-default}`).
  - **Pebble, key case.** Fixed: release-age keys compare exactly; `MIN-RELEASE-AGE=3` is an
    unknown key and fails the gate. The grammar departure above is corrected.
  - **Pebble, AC4.** `TestReleaseAgeForecastMinimum`: with a declared one-day minimum, a
    two-hour-old 1.2.0 leaves both the target and the refresh forecast (`resolves_to`) at
    1.1.0; without a minimum the forecast moves to 1.2.0. It passed on the code as built.
  - **Pebble, AC2.** Added pnpm ancestor `pnpm-workspace.yaml` rows (ancestor alone, and
    nearest-first with both set). The root workspace file is also discovered as a root project
    without a lockfile, so those runs exit 3 for that project; the test accepts only that.
  - **Pebble, bundles saved before this change** (lead decision, contract revised in 3.3, 3.5,
    AC4, AC8): a project without a captured policy whose companion records
    `candidates[].release_age` reads `Release age: declared not captured; effective <m> minutes
    (<source>).` in the digest, summary and report; otherwise `Release age: not captured.`
    `TestSavedBundleReleaseAge` covers the saved NodeGoat bundle.
  - **Sand.** A positive value below one minute counts as one minute (the manager does hold
    releases for it), not `disabled`; the quoted-form wording is corrected above;
    `ReleaseAgePolicy.Valid` checks effective = max(floor, declared) with the declaration
    winning a tie; `safeRC` and `safeWorkspaceSettings` removed; the maximum is defined once,
    `model.MaxReleaseAgeMinutes`, and `run.MaxReleaseAgeMinutes` refers to it.
  - **Open, not fixed here.** pnpm behaviour (pnpm 11 ignoring `.npmrc` `minimum-release-age`,
    quoted YAML values, which ancestor workspace file applies) was not checked against a real
    pnpm. (The two install-directory locations that were listed here are closed in the next
    entry.)
- 2026-12-09, configuration locations outside the repository, one list (built after PR 101):
  - **Built.** `audit/internal/run/config_locations.go` holds the one list,
    `outsideConfigFiles`: for npm `~/.npmrc` and the builtin `npmrc` in npm's package
    directory; for pnpm `~/.npmrc`, the user `rc`, `.npmrc`, `auth.ini` and `config.yaml`, and
    the global `etc/npmrc` under the Node prefix. `checkOutsideConfig` reads each with
    `checkRC` (or the YAML reader), so a release-age key anywhere on it fails with
    `release_age_scope_unsupported` and any other refused setting fails as unsupported.
    `validatedConfig` takes the resolved tool path; `projectConfig` is repository-only (the
    pnpm user-level read moved out of it, and `safePNPMConfig` is gone). npm's global file
    stays redirected to `os.DevNull`.
  - **Resolution** (path arithmetic, no tool is run before the gate passes). npm: from the
    resolved `npm`, the nearest ancestor holding `bin/npm-cli.js`, or a child `npm` of an
    ancestor that does (a Corepack shim resolves into `corepack/dist` beside the bundled
    `npm`); within six levels, else the gate fails closed. pnpm: `PREFIX` if set (relative
    fails closed), else two directories above the resolved `node` (npm-conf's rule; both the
    invoked and the resolved path are read); no `node` on the trusted `PATH` means no prefix
    file. Seam: `run.ResolveInstallConfig`, replaced in `TestMain` of `audit/internal/run` and
    `audit/cli` so no test reads the machine's own files.
  - **Tests.** `TestInstallConfigGate`, `TestInstallConfigUnresolved`,
    `TestResolveInstallConfig` (failing first: the gate accepted a release-age or unknown key
    in either location, and nothing was resolved).
  - **Departure, from a real pnpm.** pnpm 11.25.0 does not read `<prefix>/etc/npmrc`. Its
    `loadNpmrcConfig` reads the workspace and user `.npmrc`, `auth.ini` in its config directory
    and a builtin `pnpmrc` next to its own `dist/pnpm.mjs`; pnpm 12.23.0 is a native binary
    with no such path. The prefix file is kept for earlier pnpm that read it. `auth.ini` is
    added to the list. **Open:** the `pnpmrc` in pnpm's own directory is not on the list: the
    directory depends on the Corepack-selected version, which is unknown before pnpm runs.
    npm under Volta or asdf shims, whose executable does not resolve to an npm package
    directory, now fails closed.
  - **Adjacent fix, Python readers** (outside Audit 12). The requirements reader and
    `freshness.PinSourcesPublic` split on LF only. The reader now splits at CR, LF and CRLF as
    pip does (`run.LF`, keeping empty lines for numbering), and `PinSourcesPublic` uses
    `run.ConfigLines`: a bare CR no longer hides `--extra-index-url` or `--find-links` behind
    a public `--index-url`. Tests: `TestPrepareRequirementsLineEnds`,
    `TestPinSourcesPublicLineEnds` (failing first: wrong line number and a refused valid
    file; `PinSourcesPublic` returned true for both hidden directives). The pip/uv/poetry
    configuration files themselves are not read, only refused when present
    (`PublicPyPIDefaults`).
