# Remediation Framework specifications: dependency remediation MVP

The Remediation Framework (`agent/`) is the deliverable name (renamed from Zazzles Remediation
Agent Framework on 2026-12-07; closed contracts keep the old name). Its installed
Remediation Skills are skills, playbooks, guides and templates installed into a target
repository. The user's own coding agent follows them to fix security findings through draft pull
requests a person reviews. They run no model of their own. The [implementation plan](../../project/implementation-plan.md#next-up)
owns the roadmap position (next up, order 3).

This series is the **dependency remediation MVP**. The Lead skill, `zazzles-dependency-remediation`,
reads a Dependency Audit `findings.json`, sorts every vulnerable library into one of three upgrade
tiers, or into a replacement item when no upgrade exists, and works through them with the committer
using the same spec-driven process this repository uses. Every work item, including writing or
improving tests, gets its own specification, which a separate agent reviews (a Tier 1 batch may use
the Lead's own checklist pass instead) and the committer greenlights with an explicit yes; a separate
agent implements it; and another separate agent reviews the draft PR. Four companion skills adapted
from this repository's own (`zazzles-spec-builder`, `zazzles-spec-driven`, `zazzles-pr-builder`,
`zazzles-pr-review`) give each of those agents its instructions. An install script puts the skill set
beside the target's own skills (found by inspection, or asked) and Zazzles' files under `.zazzles/`.
The shared rules are in the [cross-specification contract](contract.md); read it before any
specification below.

| Tier | Work | Typical PR |
| --- | --- | --- |
| 1 | Patch or minor bump with no breaking change for this application, confirmed by the existing tests | Batches of up to 10 eligible units per project and ecosystem |
| 2 | Major bump that needs no application change, confirmed by safety tests written first | A test PR when tests are missing or weak, then one upgrade PR per library stacked on it |
| 3 | Major bump that needs refactoring, safety tests first, then the refactor | A test PR unless covered, then one upgrade PR per library, always alone |
| None available | A replacement specification: refactor so the library is no longer needed | Three work items: the replacement specification (no PR of its own), a test PR, then the refactor PR, which starts with the specification |

## Specifications

| Order | Specification | Delivers | Depends on | State |
| ---: | --- | --- | --- | --- |
| 01 | [Skill foundation and planning](01-skill-and-plan.md) | The Lead skill's router, intake, triage, usage inventory, target resolution, provisional tiers, readiness, work items and `plan.md`; checkpoints C1 and C2; `zazzles-spec-builder` with the remediation specification template; npm and pnpm inspection; answer keys for Juice Shop and `vuln-nextjs`; asset checks | Audit 01 and 02 (merged) | Draft |
| 02 | [Install script](02-install.md) | `agent/install/install.sh`: inspects the target for its skill folders and asks, the skill set beside the target's own skills with pointers, `.zazzles/` for everything Zazzles-specific (a setup guide for first-time users, rule-file recommendations, settings), manifest, dry run, update, verify, uninstall; whole-file lint of shipped assets in CI | 01 | Draft |
| 03 | [Tier 1 and the agent loop](03-tier-1-minor-bumps.md) | The loop with separate agents: spec review, implementer handoff, verification and re-audit, batch bisection, escalation, PR body, PR review, rework, C3 to C6; `zazzles-spec-driven`, `zazzles-pr-builder`, `zazzles-pr-review` and spec review mode; the Tier 1 playbook; npm and pnpm change commands | 01, 02 | Draft |
| 03.1 | [Regression baseline, parent-led upgrades and closeout](03-1-parent-upgrades-and-closeout.md) | Run objective and run-scoped delegation; the regression-baseline and parent-upgrade playbooks; parent groups with investigator agents; PR topology and the optional `zazzles-stacked-prs` skill; closeout with an independent review; installer fixes from the pilot; the parent-chain fixture | 03 | Draft, implemented through Phase 6, trials pending |
| 03.2 | [Fixes from measured remediation rounds](03-2-pilot-round-fixes.md) | General rules derived from each measured round's discrepancy log; the layering rule for ecosystem modules; model tier per role | 03.1 | In progress |
| 03.3 | [Known-lab and unattended remediation](03-3-known-lab-remediation.md) | User execution example, run authority, dedicated teaching-scenario retirement and artifact coverage | 03.2 | In progress |
| 03.4 | [Phased remediation plan](03-4-phased-remediation-plan.md) | Input provenance, phase acceptance, C2 readiness and scoped test dispositions | 03.3 | In progress |
| 03.6 | [Dependency remediation planning on a second target](03-6-second-target-planner.md) | Independently reviewed C2 planning from a frozen audit and reusable workflow improvements | 03.4 | In progress |
| 03.7 | [Plan from the Audit report](03-7-plan-from-audit-report.md) | Planner routes from the evaluator 3 runtime baseline, plan and next steps | 03.6, Audit 10 | In progress |
| 03.8 | [Fail-closed fixture planning](03-8-fail-closed-fixture-planning.md) | Fixture producer status, planning review and refactor routing for tracked target changes | 03.7 | Draft |
| 03.9 | [Scoped execution guidance](03-9-scoped-remediation-guidance.md) | Item prerequisites, PR topology, verified resolutions and nested-runner evidence | 03.8 | Draft |
| 04 | [Tier 2 and test work items](04-tier-2-major-bumps.md) | The Tier 2 playbook, changelog and migration review against the usage inventory; test work items with the test specification, readiness grading, the 5-test bound, test PRs and their review; overrides for transitive majors | 03 | Draft |
| 05 | [Tier 3 and replacement](05-tier-3-and-replacement.md) | The Tier 3 playbook (approach choice, test item first, refactor, deprecation warnings, review of changed calls) and the no-upgrade playbook that writes a replacement specification | 04 | Draft |
| 06 | [Python, Composer and closure](06-python-composer-closure.md) | Python and Composer ecosystem files, user documentation in `docs/agent/`, answer keys for the Python and PHP samples, and the closing trial across every sample | 05 | Draft |
| 07 | [Implementer-ready plans](07-implementer-ready-plans/README.md) | Phased restructure of the installed skills: fixed plan file tree with one work order per item, pattern cards and router, ecosystem slot contract, app profiles, fix-first workflow from the Audit digest, plan-review rubric and lint, validation loop. Absorbs parts of 04, 05 and 06 | 03.9. Faster with the Audit agent-ready output initiative; no phase waits on it | Draft for critique; independent review applied 2026-12-08 |
| 09 | [Plan review gate](09-plan-review-gate.md) | A `ready` review by a fresh reviewer as the condition of plan approval, the planner's self-check, review rounds with a cap, and three lint checks for mechanical defects found in the 2026-12-10 end-to-end test | [08](08-digest-first-phased-plans.md) (merged) | Implemented 2026-12-10, in review |
| 10 | [Code weaknesses in touched code](10-code-weaknesses-in-touched-code.md) | A required plan section naming the known code weaknesses in code a dependency phase rewrites, each left for the code scan unless the committer chooses a fix; the rows travel to the pull request and the carry-forward list; one lint check | [09](09-plan-review-gate.md) | Implemented 2026-12-10, in review |
| 11 | [Native dependency candidates](11-native-candidate-planning.md) | An optional trusted helper that resolves a bounded candidate with a pinned project tool in isolation, reads the Audit comparison of the actual bytes, and carries one verified patch through a reviewed phase and exact apply | [10](10-code-weaknesses-in-touched-code.md), [Audit 15](../audit/15-bundle-comparison.md), [Audit 16](../audit/16-member-lockfiles.md), [Audit 17](../audit/17-optional-peers.md), 12 | [Draft PR #113](https://github.com/zazzcode/zazzles/pull/113), partial implementation; native recipe qualification pending |
| 12 | [Verify phases with `audit compare`](12-compare-phase-verification.md) | Each phase proves its clears and regressions with `audit compare` and a bounded objective; final verification compares baseline and result under the severity rule; undecided rows are holds; the dry-run copy list stays only as the reproduction check; contract §8 loses the hand comparison | 10, Audit 15–17 | [Draft PR #111](https://github.com/zazzcode/zazzles/pull/111) |

## Framework redesign

The [redesign series](framework-rebuild/README.md) owns the replacement architecture and
implementation milestones. The [field findings](framework-improvements/README.md) explain
the observed failures and regression requirements.

## Delivery

The [prioritized NodeGoat pilot follow-up](../../project/nodegoat-remediation-pilot.md) assigns
service lifecycle, upgrade qualification, verification and PR topology work to the owning layers.

The series runs in the `remediation-agent-sca-mvp` worktree as one branch stack, with one draft PR per
specification. The worktree's branch, `remediation-agent-sca-mvp`, is the bottom branch: it carries
these specification documents as its first commit, then 01, and targets `stage`. Each higher branch
(`agent-02-install`, `agent-03-tier-1`, `agent-04-tier-2`, `agent-05-tier-3`, `agent-06-closure`)
starts at its predecessor's tip and targets it while the predecessor is open. Use the
[stack guide](../../docs/using-gh-stack.md) to restack after a merge. If the owner prefers one branch,
all six land on `remediation-agent-sca-mvp` in one PR, with one commit per specification; the contract
and acceptance criteria do not change ([OQ-1](#open-questions)).

Shared execution rules:

- **Run log:** `.zazz/ephemeral/remediation-skills-run-log.md`, one section per specification.
- **Evidence:** trial results go to `.zazz/evaluation/remediation-skills-results.md` (tracked), one
  section per specification, with the agent and model used, the sample revision, the transcript
  location, the checkpoint questions asked, and the outcome against the answer key.
- **Trials** are coding-agent sessions that use only the installed files, run in a disposable copy of
  a sample at a pinned revision. Sample pins are never changed in the sample's own repository, and
  trial branches are never pushed there. Each trial states its question before it runs and asks the
  owner first, because a trial session costs model usage.
- **Deterministic checks** are Go tests under `agent/` that need no network and no model: asset
  structure, front matter, internal references, template sections, and the installer.
- **Documentation** changes with each specification: `agent/README.md`, `docs/agent/`, and the design
  page `.zazz/architecture/remediation-skills.md` (created in 01). Each specification's acceptance
  criteria name the pages.
- **Pure Go, standard library only** for any Go code under `agent/`; it imports nothing from `scan/` or
  `audit/`. The installer is POSIX `sh`.

## Samples and answer keys

| Sample | Ecosystem | Why it is in the series | Answer key from |
| --- | --- | --- | --- |
| OWASP Juice Shop at `bbcf269` | npm, two projects | Every tier and the replacement case: `handlebars` 4.7.9 to 4.7.10 (patch, critical); `jsonwebtoken` 0.4.0 to 9.0.3 and `express-jwt` 0.1.3 to 8.5.1 (major, used directly); parent fixes such as `crypto-js` through `pdfkit`; no upgrade for `marsdb`, `hbs` and `notevil`; a fix target below the installed version | 01 |
| `vuln-nextjs` at `335a717` | pnpm | Unit merging (`next` clears `sharp` and `zod`), separate PostCSS units, and a minor and a major Next.js change in distinct workspaces | 01 |
| ThreatByte at `ede28f2` | pip-audit | `flask` 2.2.5 to 3.1.3 (major) and three minors | 06 |
| Capital at `70c0bfd` | pip-audit | `fastapi` 0.79.0 to 0.109.1, a `0.x` minor that the tier rules treat as major | 06 |
| VulnerableSymfony at `086f81f` | Composer | Many patches in one batch, and unresolved targets (`fix.change: unknown`) that need target resolution | 06 |

The published findings for each are in [`docs/samples/dependency-audit/`](../../../docs/samples/dependency-audit/README.md).
Answer keys live in `agent/testdata/answer-keys/<sample>.md`: each unit, its members, its expected
tier with the reason, and the expected replacement items. The owner reviews each key before a trial
is scored against it. Juice Shop and `vuln-nextjs` are deliberately vulnerable; trials run on copies.

## Open questions

- **OQ-1 — Stack or one branch.** Recommended: the six-branch stack, so each PR is reviewable on its
  own. Alternative: one branch and one PR.
- **OQ-2 — Default order (resolved).** C2 recommends critical, high, moderate, then low with
  prerequisites first and Audit `rank` within each severity. The committer can choose ready Tier 1
  upgrades first for quick wins. [Contract §3.5](contract.md#35-default-order-and-pr-grouping).
- **OQ-3 — Plan tracking.** Recommended: `plan.md` stays in the ignored run directory; each tracked
  remediation specification carries its own decisions, so parallel PRs never conflict on one file.
  Alternative: track `plan.md` too.
- **OQ-4 — Codex and Cursor skill folders.** 02 confirms from current documentation whether Codex reads
  `.agents/skills/` and whether Cursor reads `.cursor/skills/`, before shipping those rows.
- **OQ-5 — A deterministic triage helper.** Building units from 50-plus libraries is mechanical. If the
  01 trials show unit or merge errors, a later specification adds a small command (or an `audit`
  subcommand) that emits units from `findings.json`. Not in the MVP unless the trials need it.
- **OQ-6 — The target's own skills.** When a target already has its own spec or PR review skills, use
  them or always the companions? Default: always the companions, which read the target's conventions
  ([03 OQ-3](03-tier-1-minor-bumps.md#10-open-questions)).
- **OQ-7 — One PR for small test items.** Test items always get their own PR. Offer one combined PR
  for a test item of one or two tests? ([04 OQ-2](04-tier-2-major-bumps.md#10-open-questions))

## Change log

### 2026-12-04 — Series drafted

Drafted from the reviewed agent MVP proposal (`agent-mvp-proposal.md`, a local planning document in
the container root, not part of the repository), narrowed by the owner to dependency remediation only, with a
replacement specification when no upgrade exists, and with the remediation following the spec-driven
process.

### 2026-12-04 — Separate agents and test work items

Owner steer: writing or improving tests follows the same spec-driven workflow as any other work: a
specification, reviewed and improved, then implemented by a subagent or separate session, then a draft
PR reviewed by a separate review agent. The contract gains invariant 12 (separate roles), test work
items (§6), roles, spec review and PR review (§7.2 to §7.4), checkpoint C6, and the five-skill set
(§10.1) with companion skills adapted from this repository's `spec-builder`, `spec-driven`,
`pr-builder` and `pr-review`. Creating a minimal test setup is now possible as a test item the
committer chooses. 01 to 06 are updated to match; 03 and 04 are renamed.

### 2026-12-04 — Target-side folders

Owner steer: the skills and their support files install into a target repository that needs
remediation. There, Zazzles-specific config, docs, specifications (when the target has no process of
its own) and run files go in `.zazzles/`, and nothing creates a `.zazz/` folder. The installer
inspects the target for folders that already hold skills, skill folders its rule files name, and
harness markers, proposes where the skill set goes, and asks when that is not settled. Contract §7.5
and §10.2 and specification 02 are updated.

### 2026-12-04 — Setup guide and rule-file recommendations

Owner steer: the install writes a setup guide for first-time users (`.zazzles/SETUP.md`) and
recommended additions to `AGENTS.md` or `CLAUDE.md` (`.zazzles/agent-rules.md`), each marked required
or recommended. The installer still never edits rule files. 02 gains D-5a, D-10, D-11, AC16 and AC17;
06's `getting-started.md` follows `SETUP.md`.

### 2026-12-04 — Series review answers

A subagent reviewed the series for gaps and inconsistencies; the owner accepted all 15 recommended
answers:

- `.zazzles/config.json` keys are owned by contract §9 and read at intake; only C1 and C2 can be
  preset, and a greenlight is always an explicit yes.
- A run lives in one checkout; cloud and hand-started sessions exchange the prompt and result file.
- The breaking-change review moved from 04 to 01.
- Target paths are named and allowed by the reference test.
- A replacement is three work items, with the new kind `refactor`.
- A Tier 1 failure moves to Tier 2 only for a peer or configuration fix.
- The Tier 1 spec-review exception is stated everywhere.
- The installer copies `.zazzles/docs/` when present.
- Units count (record, workspace member) pairs.
- Answer keys gain fix-mechanism and escalation fields.
- Trials use pinned samples and planned sessions.
- Items are implemented one at a time, and the Lead pushes after C5 and C6.
- A non-interactive install without `--yes` writes nothing.
- `SETUP.md` puts a required rule-file step first and says where the findings go.

### 2026-12-04 — PostCSS trial scoring

The owner approved both 01 answer keys and the five Phase 4 trials. AC5 scores two separate
PostCSS units because `next@15.5.29` still pins an affected version. The cross-major root upgrade
keeps its conservative Tier 3 planning grade. The manifest accepts React 18.

### 2026-12-04 — Severity-first plans and PR grouping

C2 recommends severity-first planning and shows which units can share a PR, which need standalone
work and which tests or design decisions come first. Tier 1 first remains an option. See
[contract §3.5](contract.md#35-default-order-and-pr-grouping).

### 2026-12-04 — Evidence-backed Juice Shop scoring

The owner approved alternate Juice Shop groupings when lockfile paths and release metadata support
them, with the existing coverage, replacement, tier and test requirements. The answer key remains
the baseline. See [01 AC4](01-skill-and-plan.md#6-acceptance-criteria).

### 2026-12-05 — NodeGoat pilot follow-up: 03.1 and contract changes

Owner steer after the first NodeGoat pilot: improve planning, execution and review of completion
before a clean rerun, follow the spec-driven process, add a baseline playbook, aim at every finding
in production and development scope with draft PRs, and use stacks where appropriate.
[03.1](03-1-parent-upgrades-and-closeout.md) is added between 03 and 04. The contract gains the
path-level meaning of fixed (§2.6), the investigator, baseline implementer and closeout reviewer
roles (§7.2), the objective, run-scoped delegation of C1 to C4 and advance C5 and C6 answers (§2.3,
§9), the `pull_requests.stacking` setting, the optional sixth skill `zazzles-stacked-prs`, and the
new files and run folders (§10). Delegation amends invariant 3 and awaits the owner's confirmation
([03.1 OQ-2](03-1-parent-upgrades-and-closeout.md#10-open-questions)). The deliverable name was
Zazzles Remediation Agent Framework; skill identifiers and paths are unchanged. Service, image and
operating-system coverage is specified for Dependency Audit in
[Audit 05](../audit/05-services-images-os.md).

### 2026-12-05 — 03.2: round 1 fixes, guardrails and the audit split

[03.2](03-2-pilot-round-fixes.md) records the owner's steers during the first measured round: the
framework is general and modular by layer, a model tier is recommended per role, a run starts with
its own audit, majors are held until Dependency Audit reports what they depend on, and
deterministic remediation facts move to Dependency Audit. Contract §2.10 is amended for transitive
refreshes. The Lead skill gains `guides/guardrails.md`.

### 2026-12-10 — Framework 12: phases verified with `audit compare`

[Framework 12](12-compare-phase-verification.md) replaces the planner-made copy list as the proof
of a phase's clears with `audit compare` under a bounded objective, after Audit 15 measured list
subtraction at 2 false clears and 1 missed clear on its paired fixtures. Its implementation replaces
contract §8's hand comparison under the change rule. It is ordered below Framework 11 because both
edit the same installed skill files.
