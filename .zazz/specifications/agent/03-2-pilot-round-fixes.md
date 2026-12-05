# Zazzles Remediation Agent Framework 03.2: fixes from measured remediation rounds — Deliverable Specification

**Worktree / branch:** `remediation-agent-sca-mvp` / `agent-03-2-pilot-round-fixes`, stacked on
`agent-03-tier-1`
**Feature:** Zazzles Remediation Agent Framework (`agent/`)
**Milestone:** [Dependency remediation MVP](README.md), specification 03.2
**Deliverable:** Framework changes found by running the installed framework on a sample
application, each written as a rule that applies to any application and ecosystem
**Delivery topology:** stacked branch, one draft PR into `agent-03-tier-1` once a batch of fixes
is implemented
**Integration branch:** `stage`
**Drafted:** 2026-12-05. **State:** in progress; decisions are added as rounds report.

---

## 0. Capability

After each measured round, the discrepancies the remediating agent logged are turned into general
rules in the shared process files and playbooks, with package-manager detail kept in the ecosystem
files. [03.1](03-1-parent-upgrades-and-closeout.md) is the baseline this specification amends.

## 2. Invariants

1. **A sample is an example.** No shipped file names a sample application, its packages or its
   quirks. A discrepancy becomes a rule only if the situation can occur in another application.
2. **Modular by layer.** Process files and playbooks state what must be true in ecosystem-neutral
   terms. Each ecosystem file states how one package manager does it, to a fixed set of headings.
   Adding a language adds an ecosystem file and changes no playbook.
3. **Goal and evidence, not scripts.** Guidance states the goal and the evidence required and
   leaves variations to the remediating agent, which records what it did and why.

## 4. Decisions

### D-1 — Model tier per role

Owner steer, 2026-12-05. Planning, specification, review and closeout run on the most capable
model available. Implementation of a greenlit specification may be delegated to a lower-cost
model, moved up a tier for migrations, application changes or an unresolved C4. The Lead records
the model each agent used. The committer's instruction takes precedence. The guidance is in the
Lead skill's `guides/roles.md` and names tiers, not vendors, so it stays portable; the user page
gives current examples. **Why:** errors in the plan and specification are carried into every
later step, while a reviewed specification already bounds the implementer.

## 6. Acceptance Criteria

- **AC1 — Model guidance.** `guides/roles.md` has the tier table and the plan template's
  **Agents** table has a **Model** column. `TestModelGuidance`.

## 13. Implementation And Review Change Log

### 2026-12-05 — Started

Opened with D-1. Round 1 discrepancies are batched after its first plan is saved.
