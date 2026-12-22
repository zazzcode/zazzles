# 03 Audit intake and capability

## Capability and scope

Requires 02.

## Implementation contract

Declare expected project and scope pairs before consuming reports. Bind scope, source revision, tool evidence, raw inputs and lock identity. Preserve audited projects when peers fail. Preserve precision and advisory associations.

When the saved candidate evaluator differs, require offline reproduction of the findings and
detector-derived companion projects, including installed copies and member attribution.
Withhold candidate assessments from both recommendation evidence and Inspect strategy until
the evaluator matches.

## Acceptance

An omitted project, duplicate scope, unknown schema and failed report all remain coverage holds. An independently complete project remains eligible.

Evaluator recovery preserves exact association keys and independent coverage holds. Intake
holds the capture when the companion's detector projects differ from the offline replay.

## Explain pnpm inventory holds

A pnpm lock can begin with an explicit YAML document marker. A second
document makes the lock unsupported for automatic inventory. Report that
reason without including document contents or raw parser errors. Keep
missing or malformed importers, mismatched workspace membership and
altered capture evidence on hold. Preserve the existing lock digest and
selector checks. Never select one document or rewrite a lock for intake.

Start with a failing inventory diagnostic test. Exercise a marked single
document, a second document, absent members and changed evidence. Rehearse
the distinction through an installed launcher. Require Agent race tests,
vet, Markdown, formatting and independent review on the exact stacked
revision. Leave detectors and their documentation unchanged.

## Bind the comparison capture at intake

`inspect REQUEST REPOSITORY` also binds a saved comparison context to the
committed inventory, with the checks `outcome`, `trials` and `init` run
later. It uses the baseline the capture declares, because only those later
commands know which baseline was pinned. A capture that does not bind adds a
`comparison binding:` reason, so the result is not qualified and strict
inspection exits 2; the objective and coverage stay readable. A difference
in project roots names the declared and the inventory directories. A
repository that cannot be read, or that does not hold the request's tree and
inventory, stays a command error. A bundle without a comparison context, and
`inspect` without a repository, behave as before. Verified by
`TestInspectRepositoryBindsTheCapture`,
`TestInspectRepositoryClearsAvailableRecommendations` and
`TestSignedAuditJourney`.

## Say how to declare a capture and when to stop recapturing

The skill shows a complete comparison context declaration and names the
command that prints its format. It says which `review_gaps` reasons better
inputs can clear. For any other reason the agent records the gap and plans
from the evidence, because a new capture of the same inputs reports the same
reasons.
Strict inspection still exits 2. Verified by
`TestInstallRecommendationEvidenceGuidance` and
`TestSkillShowsAuditsContextDeclaration`.

## Implementation and review change log

- December 22, 2026. In the second unattended pnpm run the agent had to find
  the declaration format in the tool, and strict inspection exited 2 for every
  capture although the digest plan cleared every finding.
- December 22, 2026. A declaration that listed a workspace member as a
  project root passed `inspect` and failed only at `outcome`, after the trial
  had been captured. Bind the capture when `inspect` reads the repository.

- December 13, 2026. Sharded Audit 19 review tightened detector evidence checks on evaluator
  fallback and withheld candidate assessments from Inspect strategy during recovery.

- December 12, 2026. Runtime advice conflicted with a locked package
  minimum even on a plan with no actions. Check the evaluated line
  against the actual target before adopting advice.

- December 12, 2026. An application with complete workspace membership
  received a generic importer error because its manager wrote two YAML
  documents. Distinguish this condition while retaining the coverage hold.

- December 13, 2026. Audit 19 ([19G](../../audit/19g-agent-integration.md)):
  recommendation evidence gains the project's `findings.runtimes` rows as
  `lifecycle`, a `runtime_layer` state, plan action layers and the kept
  companion fields. `runtime_evidence_missing` needs both the companion
  runtime and the lifecycle rows absent. A differing lifecycle replay fails
  intake with `lifecycle_replay_mismatch`. A bundle from an older candidate
  evaluator is verified through an offline reevaluated replay and reports
  `candidate_evaluator_outdated:<version>` with recovery `reevaluate_copy`.
  The copier skips a project's target-relative `lockfile` and the top-level
  `excluded_locks`. Qualification, coverage and the signed objective are
  unchanged.

- December 13, 2026. 19G review: `runtime_layer.state` is `required` for
  an end-of-life pin in any environment and for a baseline evaluated on
  another line, even without a plan. A bundle from a newer candidate
  evaluator reports `candidate_evaluator_newer:<version>` with recovery
  `recapture`. `recommended_below_locked_minimum` alone keeps a row
  `partial` but no longer clears `recommendations_available`.

- December 22, 2026. Inventory claims the local packages an owner's lockfile installs, with
  Audit's shared rule in `internal/nodelocal`, and visits the root first, so it binds to the
  run's project roots. Contract, tests and known limits:
  [Audit 23 amendment](../../audit/23-yarn-local-deps.md#amendment-2026-12-22-the-agents-inventory-shares-the-local-package-rule).

## Consume Audit recommendations before planning

At each [required checkpoint](../../../../agent/assets/remediate/references/recommendations.md),
require the authorized, supported Audit recommendation assessment. This
includes zero-finding baselines and a fresh assessment on the selected
runtime. Read the ordered plan, alternatives, targets and unresolved work.
Compare with native and targeted trials. Record how each action informed
the decision, including a reason for divergence. Keep this evidence separate
from signed eligibility, installed coverage and deployment claims.

For every expected project and scope, derive recommendation status and
recovery from the same pinned, replayed Audit evidence used by intake.
Expose these through inspect and source coverage, including missing and
failed peers. Distinguish a computed empty assessment from copy-only,
partial, legacy, unsupported or absent evidence. Preserve usable actions
on a partial result. Require matching companion identity and offline
reproduction before accepting candidate facts. A combined capture must
identify its actual scope. Never count it as two independent evaluations.

Reconcile Python inputs against committed siblings, lock precedence, included
sources and scope omissions. Require fresh capture for missing inputs and
keep sanitized declarations held unless their binding can be verified.

Test missing and empty evidence first. Exercise wrong pins, swapped or
altered evidence, combined scopes, independent projects, incomplete
discovery and unsupported inputs. Verify the installed instructions,
replay before and after authorized recovery on private copies, and rerun
the signed journey without changing its evidence contract. The agent
handles authorized collection. Intake never issues a registry request
or modifies captures. Missing evidence holds the planning assessment,
while unrelated work and explicit signed decisions retain their own rules.

## Reconcile runtime recommendations with the target

The installed recommendation procedure must check the evaluated line
even when the plan contains no actions. Compare the runtime source and
evaluated version with the independently verified environments, support
promises and requirements of locked and proposed packages. Separate a
compatibility floor from a measured release. Keep incompatible actions
held and preserve usable independent recommendations. Retain the evidence
of conflicts and the resolver outcome. The Agent does not change the
Audit evaluator or authorize a signed decision.

Start with a
failing installed guidance test in both reference trees. Verify the
instructions against an unbound runtime below a package minimum and a
minimum that differs from the measured version. Repeat with an empty
plan. Recheck the installed diagnostics, signed journey and Agent gates
before independent review.
