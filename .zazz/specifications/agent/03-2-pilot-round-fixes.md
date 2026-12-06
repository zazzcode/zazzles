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

### D-2 — The starting audit is the first step of a run

Owner steer, 2026-12-05, and round 1 discrepancy D02. Intake runs Dependency Audit on the current
checkout when no findings are supplied: it confirms the command is Zazzles Dependency Audit,
writes the report under the ignored `.zazzles/ephemeral/dependency-audit-<date>/`, and saves the
exact command line. Every later audit of the run reuses that command and changes only the output
directory. Supplied findings without a recorded command have their options inferred and marked as
inferred. **Why:** round 1 found four differing audit command shapes in the installed files and no
record of the options behind the supplied report, so "same scope" comparisons could not be
reproduced. A program of the same name on the search path was also not Dependency Audit.
Recording the options inside `findings.json` is proposed for Dependency Audit separately.

### D-3 — Majors are held until Dependency Audit surfaces what they depend on

Owner decision, 2026-12-05. Major upgrades, runtime changes and service or driver migrations are
not executed in these rounds. The framework keeps planning them as bounded migration items with
their controlling package, compatibility questions and next step
([03.1 D-3](03-1-parent-upgrades-and-closeout.md#d-3--the-parent-upgrade-playbook-and-the-migration-route)).
They become executable after the Dependency Audit work on service, image and runtime lifecycle and
upgrade recommendations ([audit specification](../audit/05-services-images-os.md)) ships, and the
Tier 2 and Tier 3 playbooks ([04](04-tier-2-major-bumps.md), [05](05-tier-3-and-replacement.md))
follow it. **Why:** a major's safety depends on facts the audit does not yet report, such as the
database server and runtime versions each environment declares. **Effect on scoring a round:** a
finding that only a major can clear counts as correctly handled when it is `blocked with evidence`
in a migration item. A round is judged on everything a refresh, patch, minor or parent-led
non-breaking change can clear.

### D-4 — Guardrails and pace in one guide

Owner steer, 2026-12-05: the remediating agent needs guidelines and guardrails, and the first
round took longer than expected to reach a fix. `guides/guardrails.md` gathers what always
happens, what never happens without the committer's own answer, where the agent is expected to use
judgment, and how to pace a run: plan and start the items that need no investigation while
investigators work on harder groups, spend investigation effort by severity, keep items small, stop
after two different failures, and record time per phase. `process/03-plan.md` presents the first
plan in that two-speed form. **Why:** round 1 finished all 23 investigations before its first plan
and its baseline, so the simplest fixes waited on the hardest questions.

### D-5 — Round 1 discrepancies, as general rules

Each row is a rule for any application. The round's log numbers are given for traceability.

| Log | Rule | Where |
| --- | --- | --- |
| D01 | The installer records the source revision when installing from an archive, and omits empty list lines | `agent/install/install.sh` |
| D02 | One recorded audit command per run (D-2) | `process/01-intake.md` |
| D03 | Use only counts recomputable from records, each with its unit | `process/01-intake.md` |
| D04 | Record pinned, CI and available tool versions; a preview reports any lockfile format change | `process/01-intake.md`, ecosystem files |
| D05, D11 | One investigator may take a cluster of related groups, with one report per group; every agent keeps helper files in its own directory; prompts for roles without an item have their own path | `process/02-triage.md`, `guides/roles.md` |
| D06 | The mechanism is judged at the nearest ancestor whose change clears the copy, adding `intermediate-refresh`; the agent may write a read-only lockfile walker when findings do not carry every path | `process/02-triage.md` |
| D07 | Intentional dependency choices are surfaced at C1 with their evidence | `process/01-intake.md` |
| D08 | An agent that cannot write its result file returns the text, and the Lead saves it unchanged with a provenance line | `guides/roles.md` |
| D09 | A frozen baseline check that reaches the call site and asserts behavior counts toward readiness; a new test file through a `test` item is planned work, while changing an existing test always needs the committer | `process/03-plan.md`, `guides/checkpoints.md` |
| D10 | For a transitive refresh, the package manager's in-range selection is an acceptable target under stated conditions; merged duplicates are acceptable collateral only with a consumer check (contract §2.10 amended) | `process/02-triage.md`, `playbooks/parent-upgrade.md`, `ecosystems/npm.md` |
| D12 | The Lead previews a batch's combined commands on a disposable copy before writing the expected lockfile change | `process/04-specify.md` |
| D13 | Draft specifications stay in the run directory until greenlit | `process/04-specify.md` |

### D-6 — A non-breaking objective

`guides/checkpoints.md` gains the objective "everything that needs no breaking change", which the
Lead recommends when the findings lack runtime, service and image coverage. It is how D-3 is
expressed to a remediating agent without naming any sample.

### D-7 — Audit facts replace rediscovery when present

Owner decision, 2026-12-05: facts computable from the lockfile, the registry and advisory data
belong in Dependency Audit, and judgment about the application stays with the remediating agent.
The [remediation facts plan](../audit/08-remediation-facts.md) and its 08A to 08C contracts,
merged into `stage` in PR #70, define them; the earlier
[branch draft](../audit/08-remediation-facts-draft.md) is kept as superseded. Triage uses those facts and verifies a sample when the findings carry them, and
computes them itself for older reports. No decision model is added to the audit.

### D-8 — Cheapest level first, and structured signals before prose

Owner decision, 2026-12-05. The guardrails guide tells the remediating agent to take the audit's
facts after verifying a sample, research only what is unknown, spend its effort on the application,
and not repeat work the audit did. Triage checks structured breaking-change signals (runtime and
peer requirements, module format, removed or renamed exports) before reading release notes.
**Why:** the audit is deterministic and free to rerun, and the agent is the most expensive part of
a run. No decision model is added to the audit; no gap was found that needs one.

### D-9 — A host tool stricter than the project

Round 1 discrepancy. When the run's package manager or runtime refuses the project's normal
install because of a default the project never set, the baseline prefers the project's declared
runtime in a disposable container over any policy flag, allows a narrower install the project
already uses for items in that scope, and records which tool wrote the lockfile and which tested
it. A policy change always needs the committer. **Why:** round 1's host package manager blocked a
remote source and install scripts that the project's own CI runtime allows, and the agent
correctly stopped to ask.

### D-10 — Ready compatible upgrades first, with a route for every residual

The owner asked for a fresh, application-independent pilot. Use ready compatible changes first
and batch independently verifiable upgrades only when their combined preview has a coherent
scope, shared verification and a clear rollback. Preserve advisory severity within each wave and
surface urgent work that needs a different order. Give incompatible upgrades a standalone
migration plan. Use the no-upgrade playbook for removal, supported functionality, another library,
or bounded application code. Approve the design, prove original behavior, then review the refactor
separately. Hold execution outside the run objective and preserve the next decision.

This slice updates the installed Lead, spec and review assets, the framework contract, and the
agent user guides. It covers replacement design and execution rules where the run explicitly
allows them. The separate major-upgrade workflow in [05](05-tier-3-and-replacement.md) remains a
future deliverable. The fresh npm pilot uses the supplied audit, stops at unanswered checkpoints,
and records friction for a later iteration.

### D-11 — Preserve audit evidence and verify discovery by layer

The fresh NodeGoat pilot confirmed that useful copy facts live in a digest-linked companion and
that a live coding-agent catalog can lag a verified install. Keep the companion with its
findings, validate its path, SHA-256 and schema at intake, and record raw evidence gaps. Use the
verified skill files for planning while catalog discovery is pending. Ask for targeted research
only when a recorded decision depends on missing or conflicting evidence. Apply this to the
installer setup template, Lead intake and guardrails, plan template and run guide.

### D-12 — Full remediation and reviewable delivery

The owner defined the program goal as clearing every in-scope dependency issue and delivering
draft PRs with enough evidence to explain decisions. Compatible fixes are the first delivery
wave. Each later route has an accountable work item. A draft or tracked specification explains
the remediation route, grouping, base and residual ownership. Closeout records the delivery
status of each planned PR when draft PRs are part of the objective.

### D-13 — Close gaps observed through the first draft

The first published work item exposed three general gaps. An audit can emit an extra project
input into its own output. A repeat can match totals while cases or setup errors change. A
public fork can have identical app inputs and a different framework-only base. Own audit output
placement and evidence retention in one playbook. Compare named runtime outcomes and capture
incidental formatter writes in a disposable export. Require exact app and patch parity when
moving an independent item to its integration base and verify both remote publication steps.
Measure the next fresh pilot on the same app and audit before switching projects.

### D-14 — Qualify the actual runner and track time to clearance

During the fresh pilot preflight, the same pinned service reference reported a different
architecture in image metadata than the executable startup evidence from the earlier run.
Capture requested and observed platforms separately before accepting parity. Separate
incomplete no-upgrade evidence, a supported migration and a proven replacement route. Track
elapsed phases, owner or blocker waits and actual verified clearance separately from closeout.
Keep the active comparison pinned while making these refinements for subsequent runs.

### D-15 — Route test-backed compatible majors

Keep ready patch and minor fixes first. A stable clearing major can use a standalone
dependency-only workflow after evidence shows that the used APIs and declared runtime,
peers and services are compatible. Reuse the baseline and work-item review gates. Route
behavior changes and missing prerequisites to their own items. This covers already
testable major candidates; the broader test-item deliverable remains in [04](04-tier-2-major-bumps.md).

### D-16 — Explain advisory recommendations and speed up feedback

The same native fix hint appeared on a direct production path and a separately controlled
development path. The proposed parent did not control the production path and the proposed
parent release was below installed. Require a trace from audit suggestion to installed path
and selected action. Use fast behavior checks at the relevant boundary first so agents and
reviewers can isolate failures before the broader required suite. Track the separate costs
to choose future verification improvements.

### D-17 — Make missing test proof an explicit prerequisite

Use a focused test-only work item when a dependency change needs coverage that the existing
suite and frozen harness lack. Choose unit, API or integration, or browser scope according
to the observed boundary. Prove the checks on the original dependency. Stack the subsequent
change only when it requires the still-unmerged test item.

### D-18 — Sequence unsupported platforms beside compatible upgrades

Keep quick independent package changes moving. Qualify end-of-life or incompatible runtime,
driver and service candidates early, and sequence deployment changes by verified combinations.
Treat temporary disposable service proof and persistent-data migration evidence separately.

### D-19 — Preserve decision rationale in unattended work

The active plan and tracked specification capture material scope, approach and evidence.
Drafts carry the decision trail. An unattended run records permitted actions, explicit
delegation and advance delivery instructions at dispatch. A missing authority blocks the
affected item with evidence while eligible independent items continue.

### D-20 — Schedule checks by behavior and measure earlier feedback

The fresh W00 HTTP smoke completed two fixture-backed cycles in 22 seconds. The unchanged
browser wrapper took 6 minutes 38 seconds and exercised other named behaviors. Plan focused
checks and broader suite triggers at C2. Add an early test-only item on the unchanged
dependency tree when coverage is missing or can be verified faster at the same boundary.
Require separate review of coverage, and preserve any mandatory checks and agreed integration
gates. Compare from a virgin target and record setup, verification and waiting independently.

### D-21 — The audit is step zero and its output stays under `.zazzles/ephemeral/`

Owner directives, run 2026-12-06-1: "the audit report is the zeroth step in the process to
remediate dependencies", and the starting audit's results go in `.zazzles/ephemeral/` with that
folder added to the repository's `.gitignore`. The program table now numbers Phase 0 Dependency
audit and Phase 1 Program intake. Before the first audit the Lead adds `.zazzles/ephemeral/` to
the root `.gitignore`, commits that on the local working branch and audits the clean commit. The
starting audit, its reruns and item after audits each write to a fresh directory under
`.zazzles/ephemeral/`. C1 is sent after the audit and opens with its counts. The regression
baseline moves to Phase 2, where its `W00` item already runs after C2. **Why:** the skills told
agents to write audit output outside the target while the ecosystem files wrote it under
`.zazzles/runs/`, which discovery does not skip. Dependency Audit skips `.zazzles/ephemeral/` and
its own output; on the pilot target a rerun into `.zazzles/ephemeral/` with the first run's raw
lockfile copy in place found one project and identical findings and remediation JSON. Previews
and disposable project copies stay outside the target, because a package manager run inside it
can attach them to the target's workspace and earlier rounds saw copied preview lockfiles
reported as projects.

## 6. Acceptance Criteria

- **AC18 — Audit step zero.** The Lead's program table lists Phase 0 Dependency audit before
  Phase 1 Program intake; intake places the starting audit, with the root `.gitignore` commit,
  before the C1 questions and opens C1 with the counts; no installed file sends audit output
  outside the target or under `.zazzles/runs/`. `TestAuditStepZero`.

- **AC17 — Verification schedule.** The installed baseline, plan template and verification
  steps agree on per-batch checks, preserved broader coverage and how changes are approved.
  The published workflow guide explains when to put fast checks in a separate test-only
  item. Verify the installed assets and Markdown diff, then measure coverage and check
  times in a new sample run.

- **AC16 — Plan-to-PR decision trail.** Installed plan and PR templates connect material
  changes and accompanying verification to the work item. Checkpoint guidance supports
  upfront bounded delegation and exact advance publication decisions. Verify installed assets,
  Markdown lint and the existing PR template structure test.

- **AC15 — Platform migration sequencing.** The installed triage guidance requires evidence
  for each intermediate configuration, and supports one bounded coupled migration where no
  viable intermediate exists. Compare active and waiting phases through the installed timing
  template. Verify installed asset references and Markdown lint.

- **AC14 — Focused test prerequisites.** Installed planning routes to the test work-item
  playbook. Its specification, evidence and delivery stages preserve the starting dependency
  and verify the same test on the remediation layer. Verify asset routing and structure with
  `go test ./agent/...`.

- **AC13 — Recommendations and focused verification.** Plans record which paths an audit
  candidate covers and evidence for a different target. Baseline guidance prioritizes
  applicable focused behavior checks while retaining agreed wider comparisons. Verify the
  installed asset routes and test suite with `go test ./agent/...`.

- **AC12 — Compatible major playbook.** The installed Lead routes compatible major and
  parent-led versions through the same preview, frozen checks and re-audit discipline.
  Verify installed routing and section structure with `go test ./agent/...`.

- **AC11 — Comparable evidence for hard paths.** The installed baseline requires observed
  service and runtime evidence where platform matters. The replacement playbook routes
  incomplete candidates, migration and proven no-upgrade paths distinctly. The phase ledger
  distinguishes verified clearance from completed dispositions. Verify that the assets route
  correctly with `go test ./agent/...` and the repository Markdown lint.

- **AC10 — W01 follow-up.** Installed intake and verification route to the same audit-evidence
  playbook, the baseline keeps named outcomes and comparison limits, and C5 requires
  base-equivalence evidence and separate push and draft read-back checks. Verify documentation,
  references and installer output with `go test ./agent/...` and the repository Markdown lint.
  Start a new round on the same pinned app and audit and compare like-for-like checkpoints.

- **AC9 — Reviewable draft delivery.** The generated PR guidance requires rationale for the
  route, grouping and base, plus residual ownership. The review and closeout guides carry those
  requirements through each approved item. Verify installed asset structure and references with
  `go test ./agent/...`. Review actual draft evidence after the pilot reaches C5.

- **AC8 — Reusable intake evidence.** The generated setup guide covers preserving a report and
  companion and planning from verified skill files while catalog discovery is pending.
  `TestSetupGuide` covers generated content. Check the Lead intake cases for matching, omitted
  and mismatched companion evidence and the audit-first limits against the pilot record.

- **AC7 — Ordering, batching and replacement.** Plan a ready compatible batch before heavy
  migration or replacement, show the evidence for splitting it, and give each residual a named
  decision or next step. The installer must ship the replacement playbook and link its design,
  behavior proof and refactor through the Lead, spec and reviewer stages. Verify asset structure
  and references with `go test ./agent/...`. Check the ordering and residual disposition against
  the fresh NodeGoat plan when C1 and C2 are reached.

- **AC6 — Division of work.** `guides/guardrails.md` has the section on using the audit's facts,
  and the baseline playbook has the stricter-host rule. `TestGuardrails`.

- **AC3 — Guardrails.** `guides/guardrails.md` has its four sections and the router names it;
  triage lists the six mechanisms. `TestGuardrails`.
- **AC4 — Installer provenance.** An archive install given a source revision records it in the
  manifest and the generated README, and verification prints it. Installer tests.
- **AC5 — Round 2.** A fresh run on the first sample, from a clean checkout with this build
  installed, opens its first draft PR before its last investigation finishes, holds every breaking
  change as a migration item, and logs no discrepancy that repeats one in the D-5 table. Recorded.

- **AC2 — One audit command.** `process/01-intake.md` has the starting-audit step with the
  identity check and the recorded command; `process/06-verify.md` and both ecosystem files refer
  to the recorded command and give no second command shape. `TestStartingAudit`.

- **AC1 — Model guidance.** `guides/roles.md` has the tier table and the plan template's
  **Agents** table has a **Model** column. `TestModelGuidance`.

## 13. Implementation And Review Change Log

### 2026-12-05 — Started

Opened with D-1. Round 1 discrepancies are batched after its first plan is saved.

### 2026-12-05 — Fresh pilot scope

Added D-10 and AC7 for the owner's compatible-first order, batch criteria and reusable no-upgrade
workflow. The pilot will capture an evidence-based plan before changing dependencies.

### 2026-12-06 — Run 2026-12-06-1 directives

Added D-21 and AC18: the audit is step zero, its output stays under `.zazzles/ephemeral/` behind a
committed root `.gitignore` rule, and C1 opens with the audit's counts. The installer plan now
prints each rule item's detail and names `--pointer-dir .claude/skills` when Claude Code would not
discover the skills; detection is unchanged.
