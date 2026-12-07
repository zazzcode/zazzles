# Remediation Framework 03.8 — Fail-closed fixture planning

**Drafted:** 2026-12-07. **State:** framework implementation authorized for draft review.

## 0. Capability

Plan and review fixture setup that proves the real seed or reset producer succeeded and propagates
its failure through the effective test runner. Route required target changes to a refactor with
explicit test dispositions before the dependency change can proceed.

## 1. Required reading

Review [regression baseline](03-1-parent-upgrades-and-closeout.md),
[the remediation contract](contract.md#33-tier-3-major-bump-with-refactoring),
[phased planning](03-4-phased-remediation-plan.md), [agent skill standards](../../standards/agent-skills.md)
and [AGENTS.md](../../../AGENTS.md). Trace the installed baseline playbook, plan phase template,
work-item routing and independent plan-review skill under `agent/assets/skills/`.

**Evidence.** The December 7 NodeGoat-fixed final C2 review found that Grunt logs the actual seed
child's failure and can report outer success. Cypress's stock reset also suppresses nonzero exit
handling. A successful wrapper status or apparently valid fixture state cannot prove the actual
seed process succeeded. An outer-child canary misses the masked inner failure path.

## 2. Invariants

- Bind producer identity, input, status and freshness to the effective fixture hook.
- The ordinary fixture check preserves its behavioral assertions and reports the actual producer status.
  Sensitive output stays out of test and evidence logs.
- Planning remains read-only. Any required tracked application, fixture-helper, runner/config or
  test integration changes that enable a dependency change are scoped as a `refactor`, even with a
  patch or minor dependency move. An independent test-only item is available for proving ordinary
  behavior before the refactor while the current dependency is still installed.

## 3. Scope and review shape

One framework draft PR to `stage`. In scope are the baseline and test-work-item playbooks, phase template, work-item
routing, independent planning review, focused agent asset checks and the relevant specification
index. The owning rules live in the framework assets. Target repositories, Audit, package-manager
policy, app-specific commands and hosted runs are outside this implementation.

## 4. Decisions

1. Trace from the initial setup and effective per-test hook to the real producer. Check any
   wrapper that skips, catches or rewrites child failures. This makes the relevant status
   observable before another layer can change it.
2. Use paired positive and negative evidence through the actual hook. A successful seed needs
   expected fresh state. A deliberately failed real producer needs a failed gate even when
   the fixture state looks valid. Retain a safe status summary and negative-control receipt.
3. A supported disposable harness may produce evidence when target files stay untouched.
   Where establishing the contract needs tracked target changes, use a scoped prerequisite
   refactor or the dependency refactor with its own reviewed specification and approval.
4. Record the affected tests, old and new assertions or runner bindings, and what proves the
   intended behavior before and after. An additive proof that runs on the original dependency
   can be scheduled first as a test item. Adaptations required by the new API or harness
   belong in the refactor with explicit approval for each changed existing assertion.
5. Hold the dependent gate on a masked, skipped or unverified seed. Preserve already satisfied
   prerequisites for independent work. The reviewer treats an executable route with an
   unresolved masking path as material and C2 approval never grants execution when the run is
   planning-only.
6. When an HTTP-facing refactor lacks sufficient regression coverage, default to a versioned
   Postman Collection v2.1 with pinned Newman in a separate runner environment. A person can run
   the same collection in Postman. The runner works independently of the target language, so the
   app does not need a test-library integration. Keep adequate existing tests and browser-only checks.

## 5. Implementation rules

Work in the assigned checkout. Put the full status propagation rule in the baseline playbook and
refer to it from the phase receipt and review checks. Keep the planning card small and retain
existing budgets. Use the documented review shape and verify the scoped diff before publishing.

## 6. Acceptance criteria

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | The plan requires exact effective runner/hook and producer bindings for initial seed and per-test resets. A successful fixture requires both true producer success and fresh expected state. The negative control fails the actual producer via the same hook, including when state appears valid. | Scoped asset checks and manual execution-chain walkthrough |
| AC2 | Plans hold masked or unbound status and name the owner, safe receipt and follow-up. The independent reviewer returns `revise` if a known masking path is treated as an executable gate. | Scoped asset checks and walkthrough |
| AC3 | Required tracked target changes use a refactor spec with test dispositions, approval and a named dependency order. In-place test changes preserve unrelated proof. A disposable-only check or an independent additive test follows its own path. | Scoped asset checks and walkthrough |
| AC4 | Installed asset discovery, planning-card budgets and phase layout remain valid. | `go test -count=1 ./agent/...`, agent asset Markdown lint |
| AC5 | A missing or insufficient HTTP baseline routes to a versioned collection with equivalent interactive and CI inputs, a checked fixture, no committed credentials and fail-on-assertion behavior. The same assertions run before and after. Existing sufficient checks and browser-only coverage retain their own routes. | `TestFixtureProducerPlanningContract` and static walkthrough |

## 7. Test strategy

Use focused structural tests for the rule, its planner entry points and reviewer enforcement.
Walk two synthetic plan scenarios against the resulting instructions: a wrapper that returns
success after producer failure, and a patch whose compatibility requires changing target code
and adapting an existing test. Check the approved disposable-harness alternative separately
in the walkthrough. Verify a synthetic HTTP coverage gap selects the same versioned collection
for both runners and leaves fixture setup accountable. No application fixture needs to run for
an asset-instruction change.

## 8. TDD entry point and sequence

Start with the missing installed planning requirements in an agent asset test. Update the baseline
producer rule and receipt contract, then route tracked changes and add independent review criteria.
Keep the rule general across browser and integration runners. Run scoped tests, the Markdown
asset check and a scope diff before opening the draft.

## 9. Definition of done

- [ ] AC1–AC5 verified against the shipped assets.
- [ ] Draft PR contains the framework contract, scoped guidance changes and verification evidence.
- [ ] Target checkout and Audit implementation are outside the staged diff.

## 10. Open questions

None for the framework change. Each target run decides the concrete refactor and test edits
through its own authority and review.

## 11. Run log protocol

Append execution and evidence to the assigned run log under `.zazz/ephemeral/`. Retain only
sanitized examples.

## 12. Implementation prompt

Implement the planner and reviewer contract in the Remediation Framework assets. Start with the
masked-status and refactor-routing regression. Capture what the asset tests and static walkthrough
prove. Publish the scoped result as a draft PR to `stage`.

## 13. Implementation and review change log

### 2026-12-07 — Portable HTTP regression baseline

**Source.** Deliverable Owner steering on Postman and Newman.

**Changed sections.** Scope, Decision 6, AC5 and test strategy.

**Rationale.** One versioned HTTP collection can exercise the same behavior in interactive and
automated runs while the application stays on its own runtime.

**Verification.** Added the collection and runner guidance to the focused planning contract test.
