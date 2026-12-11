# 04 — Composer and runtime verification guides

## Capability

The installed remediation skill can identify a Composer project, plan its baseline and
resolver work, and classify what the chosen runtime and platform can prove. It also records
manifest byte effects for npm and documents runtime differences when reproducing CI.
This layer addresses C1–C3 from the regression handoff.

## Required reading

- [Composer target planning](../06-python-composer-closure.md#d-3--composer-targets),
  [native trial qualification](03-frozen-candidate-inputs.md#decisions-and-behavioral-contract), and
  [Audit evidence semantics](02-audit-evidence.md#decisions-and-behavioral-contract).
- [Wave 0 workflow](../../../../agent/assets/skills/zazzles-dependency-remediation/playbooks/regression-baseline.md#planning-card)
  and [remediation baseline](../../../../docs/agent/running-a-remediation.md#4-capture-the-regression-baseline).
- [Stack review procedure](../../../docs/using-gh-stack.md) and [testing standard](../../../standards/testing.md).

## Invariants

- Resolution uses the authoritative locked inputs and the project's actual runtime and platform declarations.
- Plugin or script execution requires explicit project authority and an isolated recipe.
- A proposed recipe whose lock differs from supported project behavior remains held.
- Fit the guide to general Composer and package manager conventions. Sample-specific commands belong in evidence.

## Scope and review shape

One draft PR from `remediation-04-composer-ecosystem` to `remediation-03-frozen-candidate-inputs` in the existing
`remediation-agent-sca-mvp` worktree. This contract ships with its implementation. Scope is
restricted to this specification and the paths below.

| Paths | Change |
| --- | --- |
| `agent/assets/skills/zazzles-dependency-remediation/ecosystems/composer.md` | Add the Composer entry point for runtime, resolution, clean install and checks. |
| The same skill's `SKILL.md`, `process/{01-intake,03-plan}.md`, `ecosystems/npm.md` and `playbooks/regression-baseline.md` | Route Composer projects, reconcile npm manifest semantics, and define cross-platform evidence. |
| `docs/agent/{running-a-remediation,remediation-tiers}.md` | Explain operator-visible routing and limits. |
| `agent/{assets_test,plan_contract_test}.go`, `agent/install/`, and `agent/testdata/` | Validate installed routing and fixture scenarios. |

Changes to Audit, recipe execution engines, the version matcher and app-specific platform fixes are out of scope.

## Decisions and behavioral contract

1. Add a guide invoked for Composer manifests and lockfiles. Record package-manager version,
   required PHP and extension set, effective resolution platform, image digest, dependency
   groups, framework line and its authoritative constraints. Derive any image from the declared
   supported runtime range and record the tool and architecture. Where there is no explicit
   Composer platform override, identify the actual runtime used by resolution.
2. Prefer a locked clean-install baseline, platform requirement checks, project build and
   behavior checks for affected surfaces, with distinct pre-existing warnings, deprecations,
   failed checks and checks that ran no tests. Compare warning classes and counts on the same
   deciding command. Classify abandonment separately from CVE clearance and identify the
   replacement decision when known.
3. Use scoped update with required dependencies on the supported platform. Prove framework-line
   and manifest/lock agreement, including effect of constraint plugins and recipe locks, before
   accepting a candidate. Run required trusted plugins only where isolated execution is
   authorized. Account separately for install-time scripts, their write set and external side
   effects. A plugin-disabled trial with a materially different lock stays held.
4. Record npm manifest bytes before the command and explain the handling of formatting-only
   writes. The lockfile-only recipe requires byte-identical protected manifests. If a resolver
   rewrites formatting, either defer, use an authorized manifest-edit recipe, or restore the
   original bytes in the disposable trial and independently reverify the resulting pair with
   a clean install. Preserve any semantic change for review.
5. Under differing CPU/OS or unavailable CI image tags, first observe the committed check in
   an equivalent pinned environment if available. Then isolate the environmental difference,
   record both outcomes and identify what evidence qualifies for a verdict. Pin any fallback
   base, archived mirror and system dependencies. Do not report emulation or a nearby image as
   hosted equivalence without evidence.

## Agent implementation rules

Verify the assigned branch against its immediate base. Reuse the established entry points and
match the repository standards for touched paths. The lead owns branch changes, integration,
publication and evidence. Contributors edit disjoint paths if delegated. An independent verifier
reviews the exact implementation diff without editing it. Keep target evidence and run records
local. Surface missing evidence and halt when a required invariant cannot hold.

## Acceptance criteria and test strategy

| Acceptance | Evidence |
| --- | --- |
| A4.1 | Install the skill with fixture assets and confirm intake routes a Composer project to the guide. A mixed target can choose both the relevant Node and Composer routes. |
| A4.2 | An offline synthetic baseline inventory exercises production/dev, platform and framework-line validation. A fixture pair shows plugin-off drift stays held while a bounded, authorized plugin-aware witness holds the target line. |
| A4.3 | A locked npm fixture rewrites only a manifest newline and follows the protected-byte policy. Another fixture changes a constraint and requires review. |
| A4.4 | A single committed check with an unavailable image tag and host architecture mismatch produces distinct baseline, environment and verdict evidence. |

Use existing Composer native fixtures and synthetic routing documents. Run `go test ./agent/...`
and the repository Markdown and installed asset checks.

## TDD entry point and execution sequence

Start with a failing installed routing check. Add `ecosystems/composer.md` with sections for
authority, toolchain, baseline, scoped resolution, plugin/script evidence, and outcome dispositions.
Route from the installed skill and add the negative Composer fixture exercise. Then document protected
npm manifest handling and environment reproduction, and run the asset verification gates.

## Definition of done

- [ ] Acceptance evidence covers positive and negative outcomes using the specified fixtures.
- [ ] Existing behavior passes the scoped checks for the touched packages or installed assets.
- [ ] A fresh verifier checked the exact head and the lead opened one draft against the assigned base.
- [ ] The parent-relative diff contains only this layer and excludes private evidence.

## Open questions

None required to start this slice. Record implementation discoveries that change the contract and
return them to the lead before implementing the affected behavior.

## Run log protocol

Append commands, results, deviations and reviewer findings to
`.zazz/ephemeral/remediation-improvements-04-run-log.md`. Read its latest entry when resuming.

## Agent implementation prompt

> Work in the existing `remediation-agent-sca-mvp` checkout on `remediation-04-composer-ecosystem`.
> Load the required reading, follow this contract and use the acceptance sequence. Keep a local run
> log and return changed paths, exact test results, and unresolved risks to the lead. Preserve the
> previous layer and existing user edits. Keep sample-specific policy and private evidence out of the diff.
>
> Verifier prompt. In fresh context, read this specification, pin the parent and exact head,
> reproduce the named checks from the synthetic fixtures and report evidence for every acceptance
> criterion. Report unverifiable or failing cases with paths. Make no source edits.

## Implementation and review change log

No contract changes recorded.
