# 07 — CI outcomes and unattended install

## Capability

Remediation closeout classifies why hosted CI did or did not produce evidence for an exact
PR head. The installer also chooses a documented deterministic default in detected mode
for repositories without recognized agent markers. This layer addresses G1, G3, G4 and G7.

## Required reading

- [Exact-head delivery](05-phase-delivery.md#decisions-and-behavioral-contract) and
  [deciding evidence](06-run-recovery.md#decisions-and-behavioral-contract).
- [Installer workflow](../../../../docs/agent/installing.md) and
  [closeout results](../../../../agent/assets/skills/zazzles-dependency-remediation/process/09-closeout.md#give-three-separate-results).
- [Stack review procedure](../../../docs/using-gh-stack.md) and [testing standard](../../../standards/testing.md).

## Invariants

- A missing run cannot establish that CI passed, was disabled, lacked a trigger or was absent
  without positive evidence for the classification.
- Hosted receipts name the exact repository, base, head, event and run identity.
- Local check receipts and feed drift explanations preserve hosted verdict and provenance independently.
- Unattended install never prompts or replaces a tracked or user-owned collision.

## Scope and review shape

One draft PR from `remediation-07-ci-and-install` to `remediation-06-run-recovery` in the existing
`remediation-agent-sca-mvp` worktree. This contract ships with its implementation. Scope is
restricted to this specification and the paths below.

| Paths | Change |
| --- | --- |
| Installed remediation skill `process/{01-intake,07-pull-request,09-closeout}.md`, `guides/pr-topology.md` and `templates/closeout-report.md` | Define evidence-based CI availability, trigger and results checks. |
| `agent/install/{install.sh,install_test.go}` | Add the deterministic no-marker `--detected` default and regression checks. |
| `agent/{assets,plan_contract}_test.go`, `agent/testdata/`, and `docs/agent/{installing,running-a-remediation}.md` | Add fixture evidence, documentation and migration behavior. |

Changing any repository's hosted settings, altering required checks and introducing hosting
providers beyond current GitHub support are out of scope.

## Decisions and behavioral contract

1. At intake and before choosing a PR base, record workflow definitions for the relevant
   repository and Git refs, Actions availability and enabled state when visible, registered
   workflows, applicable triggers and exact-head check runs. Request only the established
   read-only operations and preserve permission errors as unavailable evidence.
2. Use one primary classification with stored facts.
   - `not_configured` requires no applicable workflow configuration in the relevant refs and
     evidence of absent registered/supported checks.
   - `disabled_on_fork` requires evidence that Actions or expected workflows are disabled for
     the fork. A zero registered-count response alone remains an evidence observation.
   - `not_triggered` requires an available enabled workflow and an observed trigger/filter
     mismatch for the selected PR route with no matching run.
   - `ran` requires a check/run recorded for the exact head. Keep queued, in-progress,
     completed, skipped and conclusions distinct as job/run state. Never infer success from
     registration or a different SHA.
   - Use `unknown` when inputs cannot support any classification. Retain relevant missing facts.
3. Reproduce snapshot feed failures on the base with the same pinned tools and compare feed
   identity. Label a proven pre-existing drift separately without rewriting hosted outcomes.
   A snapshot refresh is a separate authorized change. Compare local and hosted runtime,
   images, dependency tooling, selected checks and feed identity before claiming equivalent
   coverage.
4. For a new no-marker `install.sh --detected` run, fall back to the installer’s existing
   generic `.agents/skills` destination and record that no tool-specific marker was detected.
   Preserve explicit harness flags, existing install manifests and detected-marker routing.
   Preview and actual install choose the same destination. Use the existing ownership and
   collision checks and keep no-marker installs noninteractive.

## Agent implementation rules

Verify the assigned branch against its immediate base. Reuse the established entry points and
match the repository standards for touched paths. The lead owns branch changes, integration,
publication and evidence. Contributors edit disjoint paths if delegated. An independent verifier
reviews the exact implementation diff without editing it. Keep target evidence and run records
local. Surface missing evidence and halt when a required invariant cannot hold.

## Acceptance criteria and test strategy

| Acceptance | Evidence |
| --- | --- |
| A7.1 | Synthetic workflow definitions and mocked GitHub responses exercise all four primary classes and unknown. Cover fork zero registrations without disabled proof, wrong-head runs, base/path mismatch and denied API reads. |
| A7.2 | A closeout fixture records feed drift at base and records local tool version differences without turning either into hosted clearance. |
| A7.3 | An empty target installs via `--detected` without a TTY, verifies and uninstalls through existing commands. Repeated installation, dry-run, existing detection, manifest reuse and collision handling remain consistent. |

Run `go test ./agent/...`, installer syntax checks and the scoped documentation lint. Keep CI
tests offline with exact-head fixture records.

## TDD entry point and execution sequence

Start with the failing empty-target test invoking the shipped installer without a TTY and a
classification case for unconfirmed fork registration. Add the no-marker default after existing
detection and before destination validation. Introduce the classification table at the one workflow
owner used by intake and closeout. Add negative fixtures and verify the installed docs and output
before integration.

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
`.zazz/ephemeral/remediation-improvements-07-run-log.md`. Read its latest entry when resuming.

## Agent implementation prompt

> Work in the existing `remediation-agent-sca-mvp` checkout on `remediation-07-ci-and-install`.
> Load the required reading, follow this contract and use the acceptance sequence. Keep a local run
> log and return changed paths, exact test results, and unresolved risks to the lead. Preserve the
> previous layer and existing user edits. Keep sample-specific policy and private evidence out of the diff.
>
> Verifier prompt. In fresh context, read this specification, pin the parent and exact head,
> reproduce the named checks from the synthetic fixtures and report evidence for every acceptance
> criterion. Report unverifiable or failing cases with paths. Make no source edits.

## Implementation and review change log

No contract changes recorded.
