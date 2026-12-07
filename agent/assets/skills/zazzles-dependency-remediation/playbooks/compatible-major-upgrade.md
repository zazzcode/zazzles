# Compatible major upgrade

## Planning card

Applies when a published clearing version crosses a major, a `0.x` minor or a documented breaking
boundary and the application's actual requirements are preserved.

- **Entry criteria.** The supported runtime, platform, peer and service combination is confirmed.
  Breaking changes for the versions crossed are mapped to used and unused APIs, options, defaults,
  config and deployment behavior, each claim with named evidence (verified audit and investigation
  facts first). For a tooling or framework major, also changed build defaults, configuration
  discovery, entry points and peers. A linter migration compares file coverage and active rules and
  verifies a real install and lint. A clean lockfile audit is separate from these checks.
- **Refactor specification.** Owner rule: every major crossed to clear a vulnerability gets a
  `refactor` specification item before the upgrade item, even when the mapping finds no used
  API. Prefer a compatible bump with residual next steps when Audit offers one.
- **Prerequisites.** An ordinary boundary check that exercises the affected behavior, from the
  frozen baseline or existing tests. With none, plan a separate `test` item before the upgrade.
  Required application changes become a `refactor`; required runtime or service changes become a
  migration item with its own prerequisites.
- **Gates.** Implementation approval on the version and manifest decision. The named behavior checks, both native audit
  scopes and the enriched audit.

A planning session stops reading here; the rest is for specify and implement.

## Specification

Use the `zazzles-spec-builder` skill's `templates/remediation-spec.md`. Record the exact
clearing published target, manifest and lockfile changes, advisory and installed paths,
breaking-change evidence, approved runtime and peer combination and matching tests. For
a parent-led change add the evidence from `playbooks/parent-upgrade.md`. Review the
specification independently and record implementation approval on the specific version and manifest decision.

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
scope. Use plan change to decide a narrower target, prerequisite, migration or refactor. Preserve
the starting state, test assertions and rollback path.

## PR

Branch the item from the integration head the plan names, and record its publication form per
`guides/pr-topology.md`. Include why the breaking changes do not affect supported behavior,
the chosen target and tested boundaries, and the exact advisory and lockfile comparison.
Use draft publication and review follow-up for publication.
