# Stage migration path inventory

Generated from Git tree `4863d1d3c7aa4f87507cdf45c86516147bc95c92`. Each path inherits
its group obligation in the [migration table](migration.md). The inventory includes all
tracked Agent and operator Agent documentation paths; Audit remains an independent consumer
contract and no Audit artifact is scheduled for deletion.

## Companion skills

- `agent/assets/skills/zazzles-pr-builder/SKILL.md`
- `agent/assets/skills/zazzles-pr-builder/templates/pr-body.md`
- `agent/assets/skills/zazzles-pr-review/SKILL.md`
- `agent/assets/skills/zazzles-pr-review/closeout-review.md`
- `agent/assets/skills/zazzles-pr-review/remediation-checks.md`
- `agent/assets/skills/zazzles-pr-review/spec-axis.md`
- `agent/assets/skills/zazzles-pr-review/standards-axis.md`
- `agent/assets/skills/zazzles-pr-review/templates/closeout-review-report.md`
- `agent/assets/skills/zazzles-pr-review/templates/review-report.md`
- `agent/assets/skills/zazzles-remediation-plan-review/SKILL.md`
- `agent/assets/skills/zazzles-spec-builder/SKILL.md`
- `agent/assets/skills/zazzles-spec-builder/review-checklist.md`
- `agent/assets/skills/zazzles-spec-builder/templates/remediation-spec.md`
- `agent/assets/skills/zazzles-spec-builder/templates/spec-review-report.md`
- `agent/assets/skills/zazzles-spec-driven/SKILL.md`
- `agent/assets/skills/zazzles-stacked-prs/SKILL.md`
- `agent/assets/skills/zazzles-stacked-prs/templates/stack-map.md`

## Compatibility tests and fixtures

- `agent/assets_test.go`
- `agent/batch_plan_test.go`
- `agent/batch_verification_test.go`
- `agent/parent_chains_test.go`
- `agent/phase_comparison_test.go`
- `agent/plan_contract_test.go`
- `agent/testdata/answer-keys/juice-shop.md`
- `agent/testdata/answer-keys/vuln-nextjs.md`
- `agent/testdata/compare-batches/test_batches.py`
- `agent/testdata/fixtures/npm-batch/.gitignore`
- `agent/testdata/fixtures/npm-batch/findings.json`
- `agent/testdata/fixtures/npm-batch/flawed-spec.md`
- `agent/testdata/fixtures/npm-batch/package-lock.json`
- `agent/testdata/fixtures/npm-batch/package.json`
- `agent/testdata/fixtures/npm-batch/src/report.cjs`
- `agent/testdata/fixtures/npm-batch/test/report.test.cjs`
- `agent/testdata/fixtures/npm-batch/vendor/ansi-regex-5.0.0.tgz`
- `agent/testdata/fixtures/npm-batch/vendor/json5-2.2.1.tgz`
- `agent/testdata/fixtures/npm-batch/vendor/minimist-1.2.5.tgz`
- `agent/testdata/fixtures/npm-batch/vendor/nanoid-3.3.7.tgz`
- `agent/testdata/fixtures/npm-batch/vendor/semver-6.3.0.tgz`
- `agent/testdata/fixtures/npm-parent-chains/expected.json`
- `agent/testdata/fixtures/npm-parent-chains/findings.json`
- `agent/testdata/fixtures/npm-parent-chains/package-lock.json`
- `agent/testdata/fixtures/npm-parent-chains/package.json`
- `agent/testdata/fixtures/npm-parent-chains/registry/fx-archive.json`
- `agent/testdata/fixtures/npm-parent-chains/registry/fx-consumer.json`
- `agent/testdata/fixtures/npm-parent-chains/registry/fx-core.json`
- `agent/testdata/fixtures/npm-parent-chains/registry/fx-driver.json`
- `agent/testdata/fixtures/npm-parent-chains/registry/fx-leaf.json`
- `agent/testdata/fixtures/npm-parent-chains/registry/fx-native.json`
- `agent/testdata/fixtures/npm-parent-chains/registry/fx-parser.json`
- `agent/testdata/fixtures/npm-parent-chains/registry/fx-serial.json`
- `agent/testdata/fixtures/npm-parent-chains/registry/fx-sibling.json`
- `agent/testdata/fixtures/npm-parent-chains/registry/fx-watcher.json`
- `agent/testdata/fixtures/npm-parent-chains/registry/fx-web.json`
- `agent/testdata/native-candidate/build.sh`
- `agent/testdata/native-candidate/composer/Dockerfile`
- `agent/testdata/native-candidate/composer/composer-wrapper`
- `agent/testdata/native-candidate/composer/make-fixture.py`
- `agent/testdata/native-candidate/composer/qualify.php`
- `agent/testdata/native-candidate/node/Dockerfile`
- `agent/testdata/native-candidate/node/SHA256SUMS`
- `agent/testdata/native-candidate/node/make-fixture.py`
- `agent/testdata/native-candidate/node/qualify.mjs`
- `agent/testdata/native-candidate/node/registry.mjs`
- `agent/testdata/native-candidate/python/Dockerfile`
- `agent/testdata/native-candidate/python/fixture-server.py`
- `agent/testdata/native-candidate/python/make-fixture.py`
- `agent/testdata/native-candidate/python/openssl.cnf`
- `agent/testdata/native-candidate/python/qualify.py`
- `agent/testdata/native-candidate/python/tools.txt`
- `agent/testdata/plan-example/evidence/comparison-context.json`
- `agent/testdata/plan-example/evidence/dry-run/alone-01/copies.txt`
- `agent/testdata/plan-example/evidence/dry-run/alone-01/dry-run.txt`
- `agent/testdata/plan-example/evidence/dry-run/alone-02/copies.txt`
- `agent/testdata/plan-example/evidence/dry-run/alone-02/dry-run.txt`
- `agent/testdata/plan-example/evidence/dry-run/alone-04/copies.txt`
- `agent/testdata/plan-example/evidence/dry-run/alone-04/dry-run.txt`
- `agent/testdata/plan-example/evidence/dry-run/alone-05/copies.txt`
- `agent/testdata/plan-example/evidence/dry-run/alone-05/dry-run.txt`
- `agent/testdata/plan-example/evidence/dry-run/copies-01.txt`
- `agent/testdata/plan-example/evidence/dry-run/copies-02.txt`
- `agent/testdata/plan-example/evidence/dry-run/copies-03.txt`
- `agent/testdata/plan-example/evidence/dry-run/copies-04.txt`
- `agent/testdata/plan-example/evidence/dry-run/copies-05.txt`
- `agent/testdata/plan-example/evidence/dry-run/copies-final.txt`
- `agent/testdata/plan-example/evidence/dry-run/digest-01.md`
- `agent/testdata/plan-example/evidence/dry-run/digest-02.md`
- `agent/testdata/plan-example/evidence/dry-run/digest-03.md`
- `agent/testdata/plan-example/evidence/dry-run/digest-04.md`
- `agent/testdata/plan-example/evidence/dry-run/digest-05.md`
- `agent/testdata/plan-example/evidence/dry-run/digest.md`
- `agent/testdata/plan-example/evidence/dry-run/dry-run-00.txt`
- `agent/testdata/plan-example/evidence/dry-run/dry-run-01.txt`
- `agent/testdata/plan-example/evidence/dry-run/dry-run-02.txt`
- `agent/testdata/plan-example/evidence/dry-run/dry-run-03.txt`
- `agent/testdata/plan-example/evidence/dry-run/dry-run-04.txt`
- `agent/testdata/plan-example/evidence/dry-run/dry-run-05.txt`
- `agent/testdata/plan-example/evidence/dry-run/merge-order/dry-run.txt`
- `agent/testdata/plan-example/evidence/dry-run/stacked-03-on-02/copies.txt`
- `agent/testdata/plan-example/evidence/dry-run/stacked-03-on-02/dry-run.txt`
- `agent/testdata/plan-example/evidence/harness/attempt.sh`
- `agent/testdata/plan-example/evidence/harness/bind-objective.sh`
- `agent/testdata/plan-example/evidence/harness/check-effect.sh`
- `agent/testdata/plan-example/evidence/harness/compare.sh`
- `agent/testdata/plan-example/evidence/harness/copies.sh`
- `agent/testdata/plan-example/evidence/search-left-pad.txt`
- `agent/testdata/plan-example/plan.md`
- `agent/testdata/plan-example/plan/phases/00-baseline.md`
- `agent/testdata/plan-example/plan/phases/01-objective.json`
- `agent/testdata/plan-example/plan/phases/01-removals.md`
- `agent/testdata/plan-example/plan/phases/02-objective.json`
- `agent/testdata/plan-example/plan/phases/02-refresh-set.md`
- `agent/testdata/plan-example/plan/phases/03-bumps.md`
- `agent/testdata/plan-example/plan/phases/03-objective.json`
- `agent/testdata/plan-example/plan/phases/04-marked-major.md`
- `agent/testdata/plan-example/plan/phases/04-objective.json`
- `agent/testdata/plan-example/plan/phases/05-objective.json`
- `agent/testdata/plan-example/plan/phases/05-overrides.md`
- `agent/testdata/plan-example/plan/phases/06-final-verification.md`
- `agent/testdata/plan-example/plan/phases/06-objective.json`
- `agent/testdata/plan-example/plan/phases/06-threshold.json`

## Existing native candidate

- `agent/cmd/native-candidate/main.go`
- `agent/internal/nativecandidate/apply_test.go`
- `agent/internal/nativecandidate/approved_apply.go`
- `agent/internal/nativecandidate/approved_apply_git.go`
- `agent/internal/nativecandidate/approved_apply_test.go`
- `agent/internal/nativecandidate/approved_apply_unsupported.go`
- `agent/internal/nativecandidate/attempts.go`
- `agent/internal/nativecandidate/attempts_test.go`
- `agent/internal/nativecandidate/capture.go`
- `agent/internal/nativecandidate/capture_test.go`
- `agent/internal/nativecandidate/cli.go`
- `agent/internal/nativecandidate/cli_test.go`
- `agent/internal/nativecandidate/compare.go`
- `agent/internal/nativecandidate/compare_test.go`
- `agent/internal/nativecandidate/composer_policy.go`
- `agent/internal/nativecandidate/evidence.go`
- `agent/internal/nativecandidate/execution_receipt.go`
- `agent/internal/nativecandidate/git_candidate.go`
- `agent/internal/nativecandidate/item.go`
- `agent/internal/nativecandidate/item_test.go`
- `agent/internal/nativecandidate/materialize.go`
- `agent/internal/nativecandidate/oci.go`
- `agent/internal/nativecandidate/oci_test.go`
- `agent/internal/nativecandidate/python_capture_test.go`
- `agent/internal/nativecandidate/qualification.go`
- `agent/internal/nativecandidate/qualification_policy.go`
- `agent/internal/nativecandidate/qualification_policy_test.go`
- `agent/internal/nativecandidate/qualification_test.go`
- `agent/internal/nativecandidate/recipe.go`
- `agent/internal/nativecandidate/recipe_test.go`
- `agent/internal/nativecandidate/replay_budget_test.go`
- `agent/internal/nativecandidate/request.go`
- `agent/internal/nativecandidate/request_test.go`
- `agent/internal/nativecandidate/result.go`
- `agent/internal/nativecandidate/result_test.go`
- `agent/internal/nativecandidate/schema_test.go`
- `agent/internal/nativecandidate/snapshot.go`
- `agent/internal/nativecandidate/snapshot_test.go`
- `agent/internal/nativecandidate/source_test.go`
- `agent/internal/nativecandidate/strict_presence_test.go`
- `agent/internal/nativecandidate/transaction.go`
- `agent/internal/nativecandidate/transaction_files.go`
- `agent/internal/nativecandidate/transaction_test.go`
- `agent/internal/nativecandidate/trial.go`
- `agent/internal/nativecandidate/trial_result.go`
- `agent/internal/nativecandidate/trial_test.go`
- `agent/internal/nativecandidate/workflow_test.go`

## Installation and ownership

- `agent/assets/zazzles/config.json`
- `agent/assets/zazzles/ephemeral.gitignore`
- `agent/assets/zazzles/runs.gitignore`
- `agent/install/SETUP.md.in`
- `agent/install/agent-rules.md.in`
- `agent/install/harnesses.conf`
- `agent/install/install.sh`
- `agent/install/install_test.go`
- `agent/install/native_candidate_test.go`
- `agent/install/pointer-SKILL.md.in`
- `agent/install/rules-section.md.in`
- `agent/install/zazzles-README.md.in`

## Lead entry

- `agent/assets/skills/zazzles-dependency-remediation/SKILL.md`

## Module and operator docs

- `agent/README.md`
- `agent/VERSION`
- `agent/doc.go`
- `agent/testdata/fixtures/npm-batch/README.md`
- `agent/testdata/fixtures/npm-parent-chains/README.md`
- `agent/testdata/native-candidate/README.md`
- `docs/agent/README.md`
- `docs/agent/agents-and-reviews.md`
- `docs/agent/checkpoints.md`
- `docs/agent/dependency-replacement.md`
- `docs/agent/installing.md`
- `docs/agent/remediation-program.md`
- `docs/agent/remediation-specs.md`
- `docs/agent/remediation-tiers.md`
- `docs/agent/running-a-remediation.md`

## Public native schemas

- `agent/schema/zazzles.native.item.v1.schema.json`
- `agent/schema/zazzles.native.request.v1.schema.json`
- `agent/schema/zazzles.native.result.v1.schema.json`

## ecosystems

- `agent/assets/skills/zazzles-dependency-remediation/ecosystems/npm.md`
- `agent/assets/skills/zazzles-dependency-remediation/ecosystems/pnpm.md`

## guides

- `agent/assets/skills/zazzles-dependency-remediation/guides/audit-digest-detail.md`
- `agent/assets/skills/zazzles-dependency-remediation/guides/audit-digest.md`
- `agent/assets/skills/zazzles-dependency-remediation/guides/audit-recommendations.md`
- `agent/assets/skills/zazzles-dependency-remediation/guides/checkpoints.md`
- `agent/assets/skills/zazzles-dependency-remediation/guides/gate-evidence.md`
- `agent/assets/skills/zazzles-dependency-remediation/guides/guardrails.md`
- `agent/assets/skills/zazzles-dependency-remediation/guides/native-candidates.md`
- `agent/assets/skills/zazzles-dependency-remediation/guides/parallel-work.md`
- `agent/assets/skills/zazzles-dependency-remediation/guides/phase-writing.md`
- `agent/assets/skills/zazzles-dependency-remediation/guides/pr-topology.md`
- `agent/assets/skills/zazzles-dependency-remediation/guides/refactor-size.md`
- `agent/assets/skills/zazzles-dependency-remediation/guides/roles.md`
- `agent/assets/skills/zazzles-dependency-remediation/guides/run-authority.md`
- `agent/assets/skills/zazzles-dependency-remediation/guides/target-line.md`
- `agent/assets/skills/zazzles-dependency-remediation/guides/untrusted-input.md`
- `agent/assets/skills/zazzles-dependency-remediation/guides/usage-inventory.md`

## playbooks

- `agent/assets/skills/zazzles-dependency-remediation/playbooks/audit-evidence.md`
- `agent/assets/skills/zazzles-dependency-remediation/playbooks/compatible-major-upgrade.md`
- `agent/assets/skills/zazzles-dependency-remediation/playbooks/no-upgrade-replacement.md`
- `agent/assets/skills/zazzles-dependency-remediation/playbooks/parent-upgrade.md`
- `agent/assets/skills/zazzles-dependency-remediation/playbooks/regression-baseline.md`
- `agent/assets/skills/zazzles-dependency-remediation/playbooks/runtime-upgrade.md`
- `agent/assets/skills/zazzles-dependency-remediation/playbooks/teaching-scenario-retirement.md`
- `agent/assets/skills/zazzles-dependency-remediation/playbooks/test-work-item.md`
- `agent/assets/skills/zazzles-dependency-remediation/playbooks/tier-1-minor-bump.md`

## process

- `agent/assets/skills/zazzles-dependency-remediation/process/01-intake.md`
- `agent/assets/skills/zazzles-dependency-remediation/process/02-triage.md`
- `agent/assets/skills/zazzles-dependency-remediation/process/03-plan.md`
- `agent/assets/skills/zazzles-dependency-remediation/process/04-specify.md`
- `agent/assets/skills/zazzles-dependency-remediation/process/05-implement.md`
- `agent/assets/skills/zazzles-dependency-remediation/process/06-verify.md`
- `agent/assets/skills/zazzles-dependency-remediation/process/07-pull-request.md`
- `agent/assets/skills/zazzles-dependency-remediation/process/08-review.md`
- `agent/assets/skills/zazzles-dependency-remediation/process/09-closeout.md`

## scripts

- `agent/assets/skills/zazzles-dependency-remediation/scripts/compare-batches.py`
- `agent/assets/skills/zazzles-dependency-remediation/scripts/plan-lint.sh`

## templates

- `agent/assets/skills/zazzles-dependency-remediation/templates/carry-forward.md`
- `agent/assets/skills/zazzles-dependency-remediation/templates/closeout-report.md`
- `agent/assets/skills/zazzles-dependency-remediation/templates/handoff-prompt.md`
- `agent/assets/skills/zazzles-dependency-remediation/templates/investigation-report.md`
- `agent/assets/skills/zazzles-dependency-remediation/templates/phase-timing.md`
- `agent/assets/skills/zazzles-dependency-remediation/templates/plan-phase.md`
- `agent/assets/skills/zazzles-dependency-remediation/templates/plan.md`
- `agent/assets/skills/zazzles-dependency-remediation/templates/run-log.md`
- `agent/assets/skills/zazzles-dependency-remediation/templates/run-state.md`
