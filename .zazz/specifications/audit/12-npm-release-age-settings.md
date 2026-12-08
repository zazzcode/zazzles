# Audit 12 — Accept and report npm release-age settings

**Drafted:** 2026-12-07. **State:** draft for later implementation.

## 0. Capability

Accept a supported numeric npm `min-release-age` declaration through Audit's read-only config
gate. Show the declared setting, its source and the effective minimum at the top of the report,
before the findings. Retain the existing Audit default when there is no project setting.

## 1. Required reading

Review [the release-age rules](../../../docs/audit/rules.md#how-targets-are-chosen-on-real-graphs),
[Audit 10 evaluator 5](10-real-target-recommendations.md#evaluator-5-iteration-29-after-the-round-3-re-plan),
[testing standards](../../standards/testing.md) and [AGENTS.md](../../../AGENTS.md).
Trace `validatedConfig` and `safeRC` in `audit/internal/run/config.go`,
`readReleaseAge` in `audit/cli/recommendation_release_age.go` and the candidate report view.

**Evidence.** The December 7 NodeGoat-fixed run had no project age setting. Audit correctly
applied the 1,440-minute fallback. A separate synthetic offline fixture with
`min-release-age=1` returned exit 3 before auditing because the read-only validation rejected
the key its candidate evaluator can already read. The synthetic fixture reproduces the defect.

## 2. Invariants

- Audit's configured floor supplies the default in the absence of a project minimum. Its
  default is one day. A stricter project minimum wins under the existing rule.
- Preserve explicit zero, units, assessment time and the existing meaning of the CLI floor
  override. Do not lower the effective policy or treat an invalid declaration as absent.
- Native auditing stays read-only. Never persist npm settings in the target or retain raw
  config text, registry credentials or unrelated environment values in evidence.
- Keep the candidate forecast subject to the same effective minimum as the recommendation.

## 3. Scope and review shape

Proposed standalone future Audit change to `stage`. In scope are validated npm configuration,
normalized captured policy, top-of-report rendering and its verification under
`audit/internal/run/`, `audit/cli/` and their owning report/model paths. Update the owning
release-age rule and schema descriptions under `docs/audit/` when implementing. Preserve
pnpm policy behavior, package-manager scope protections, advisory policy and publication
rules. New npm config feature support, version discovery redesign and target changes are
outside scope.

## 4. Decisions

1. Admit the bounded numeric npm setting through a manager-specific check and reuse the same
   normalized value for candidate assessment. A broad config allowlist change would weaken
   the read-only boundary and allow the two readers to disagree.
2. Distinguish **declared** from **effective** in the overview. Show an unset declaration with
   the actual Audit default. With a declaration, retain the source and declared value even
   when Audit supplies a stricter floor. Report the values together for each project when
   projects differ. Show an explicit disabled or unknown state where it applies. The overview
   also appears on ordinary Audit reports when candidate evaluation is disabled.
3. Keep the existing forecast policy. A preview should use the reported effective minimum.
   Defaulted policy is an expected result, as the NodeGoat-fixed run demonstrated.
4. Save only normalized policy and provenance needed for offline rendering and replay.
   Advance the evaluator from the integration version if this changes emitted candidate output.

## 5. Future implementation rules

Use the assigned checkout and repository toolchain. Use a local npm stub and saved publication
times. Preserve existing guards and document which validated npm config scopes are supported.
An unsupported policy source must remain explicit and unavailable for a definite forecast.
Changes to the fallback rule or allowed config syntax outside this contract go to the
Deliverable Owner first.

## 6. Acceptance criteria

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | Supported npm config with a valid numeric minimum runs both requested native scopes. An absent declaration falls back to Audit's selected floor. A stricter declaration wins and a lower declaration preserves the floor. | `TestNPMReleaseAgeConfigAndPolicy` |
| AC2 | Native validation and candidate capture agree on units, effective source and supported config precedence. Explicit zero and disabled floor are representable. Malformed or unsafe values follow the existing explicit failure/unknown policy. Unrelated unsafe keys remain blocked. | `TestNPMReleaseAgeConfigAndPolicy` |
| AC3 | HTML and Markdown reports show release-age settings in the run overview before findings: applicable project, configured minimum and source, and effective minimum and source. This works with and without `--remediation-facts`. A report with no configured minimum shows the Audit fallback distinctly. No sensitive configuration appears. | `TestReleaseAgeReportOverview` |
| AC4 | Recommended and forecast releases use the same minimum and captured assessment time. A too-new clearing release keeps its wait disposition. Offline replay and report redraw reproduce the policy and visible summary from saved inputs. | `TestNPMReleaseAgeRawReplay` |

## 7. Test strategy

Use a synthetic npm root and runner stub to reproduce the exit 3 case, assert both native inputs,
and check unset, stricter, lower, zero and unsafe settings. Keep publish timestamps fixed.
Use two projects with different policies to verify overview placement and project labels.
Keep today’s pnpm behavior covered by its existing tests.

## 8. TDD entry point and sequence

Start with the valid project config case in `TestNPMReleaseAgeConfigAndPolicy`. Align the native
sanity check and normalized candidate policy capture, then render the saved settings in the
report overview and verify replay. Use structured policy data for both formats. Run
`go test -count=1 ./audit/...`, `go vet ./audit/...`, the Audit build and scoped documentation checks.

## 9. Definition of done

- [ ] AC1–AC4 pass and report placement is verified.
- [ ] Read-only config tests and replay prove policy consistency.
- [ ] Audit tests, vet, build and applicable Markdown checks pass.

## 10. Open questions

No unresolved product choice in this draft. Implementation awaits owner assignment.

## 11. Run log protocol

On implementation, append config acceptance, report output checks and replay results to the
assigned Audit run log under `.zazz/ephemeral/`.

## 12. Implementation prompt

After explicit authorization, fix numeric npm age config acceptance and surface policy at the
top of both report formats. Keep the existing Audit fallback and target/forecast behavior.
Use the synthetic reproducer and preserve normalized replay provenance.

## 13. Implementation and review change log

No implementation changes recorded.
