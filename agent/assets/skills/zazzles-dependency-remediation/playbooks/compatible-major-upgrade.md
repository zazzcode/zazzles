# Compatible major upgrade

Use for a published clearing version that crosses a major, a `0.x` minor or a documented
breaking boundary while preserving the application's actual requirements.

Read this when selecting a major upgrade or validating changed framework and toolchain
defaults. Start with [entry criteria](#entry-criteria) and finish with [verification](#verification).

## Entry criteria

Confirm the supported runtime, platform, peer and service combinations. Map the breaking
changes for the versions crossed to used and unused APIs, options, defaults, config and
deployment behavior. Use verified audit or investigation facts before seeking additional
evidence. Name the evidence for every relevant compatibility claim.

For tooling and framework majors, inspect changed build defaults, configuration discovery,
entry points, and peer combinations. Compare the existing command's file coverage and active
rules when migrating a linter. Capture publisher compatibility evidence and verify an actual
install and lint. A clean lockfile audit is separate from these checks.

An ordinary boundary check must exercise the affected behavior, using the frozen baseline
or existing tests. When a required behavior has no adequate check, plan a separate test
work item before the upgrade. Route required application changes to a refactor and required
runtime or service changes to a migration with its own prerequisites.

## Specification

Use the `zazzles-spec-builder` skill's `templates/remediation-spec.md`. Record the exact
clearing published target, manifest and lockfile changes, advisory and installed paths,
breaking-change evidence, approved runtime and peer combination and matching tests. For
a parent-led change add the evidence from `playbooks/parent-upgrade.md`. Review the
specification independently and record C3 on the specific version and manifest decision.

## TDD entry point

Confirm the exact starting revision and lockfile. Repeat the selected frozen boundary
checks on the original installed dependency with the existing harness and recorded
results from `playbooks/regression-baseline.md`. Check that run conditions match and
the required assertions ran before editing dependencies.

## Change

Preview the exact package-manager command on disposable inputs outside the audited target.
Inspect every intended path and collateral resolution, and preserve the approved diff.
Apply only the reviewed resolution and manifest change. Verify the resulting lockfile
against the preview before materializing it with the project's existing install policy.

## Verification

Apply `process/06-verify.md`. Repeat the same named behavior checks and the recorded build
and suite, then compare the two native audit scopes and equivalent enriched audit. Record
cleared and residual installed paths. Retain a failed install or missing check as a gap.

## Escalation

If the preview or check shows a missing peer, different runtime or service, touched API
or changed behavior, save the evidence and stop the affected item before widening its
scope. Use C4 to decide a narrower target, prerequisite, migration or refactor. Preserve
the starting state, test assertions and rollback path.

## PR

Prepare an independent item by default, or document a genuine unmerged prerequisite in
`guides/pr-topology.md`. Include why the breaking changes do not affect supported behavior,
the chosen target and tested boundaries, and the exact advisory and lockfile comparison.
Use C5 and C6 for publication.
