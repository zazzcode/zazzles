# Remediation Skills specifications: dependency remediation MVP

Remediation Skills (`agent/`) are skills, playbooks, guides and templates installed into a target
repository. The user's own coding agent follows them to fix security findings through draft pull
requests a person reviews. They run no model of their own. The [implementation plan](../../project/implementation-plan.md#next-up)
owns the roadmap position (next up, order 3).

This series is the **dependency remediation MVP**. One skill, `zazzles-dependency-remediation`, reads a
Dependency Audit `findings.json`, sorts every vulnerable library into one of three upgrade tiers, or
into a replacement item when no upgrade exists, and works through them with the committer using the
same spec-driven process this repository uses. An install script puts the skill in the target's own
skill folder and Zazzles' files under `.zazzles/`. The shared rules are in the
[cross-specification contract](contract.md); read it before any specification below.

| Tier | Work | Typical PR |
| --- | --- | --- |
| 1 | Patch or minor bump with no breaking change for this application, confirmed by the existing tests | One batch of up to 10 bumps per project |
| 2 | Major bump that needs no application change, confirmed by safety tests written first | One per library |
| 3 | Major bump that needs refactoring, safety tests first, then the refactor | One per library, always alone |
| None available | A replacement specification: refactor so the library is no longer needed | The specification first; the change after greenlight |

## Specifications

| Order | Specification | Delivers | Depends on | State |
| ---: | --- | --- | --- | --- |
| 01 | [Skill foundation and planning](01-skill-and-plan.md) | The skill's router, intake, triage, usage inventory, target resolution, provisional tiers and `plan.md`; checkpoints C1 and C2; the remediation specification template; npm and pnpm inspection; answer keys for Juice Shop and `vuln-nextjs`; asset checks | Audit 01 and 02 (merged) | Draft |
| 02 | [Install script](02-install.md) | `agent/install/install.sh`: harness detection, primary skill folder and pointers, `.zazzles/`, manifest, dry run, update, verify, uninstall; whole-file lint of shipped assets in CI | 01 | Draft |
| 03 | [Tier 1: minor bumps](03-tier-1-minor-bumps.md) | The Tier 1 playbook, the remediation spec and AC/TDD loop for batches, verification and re-audit, batch bisection, escalation, PR body, C3 to C5; npm and pnpm change commands | 01, 02 | Draft |
| 04 | [Tier 2: major bumps](04-tier-2-major-bumps.md) | The Tier 2 playbook, changelog and migration review against the usage inventory, safety tests with readiness grading and the 5-test bound, overrides for transitive majors | 03 | Draft |
| 05 | [Tier 3 and replacement](05-tier-3-and-replacement.md) | The Tier 3 playbook (approach choice, tests-first commit, refactor, deprecation warnings) and the no-upgrade playbook that writes a replacement specification | 04 | Draft |
| 06 | [Python, Composer and closure](06-python-composer-closure.md) | Python and Composer ecosystem files, user documentation in `docs/agent/`, answer keys for the Python and PHP samples, and the closing trial across every sample | 05 | Draft |

## Delivery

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
| `vuln-nextjs` at `335a717` | pnpm | Unit merging (`next` clears `postcss`, `sharp`, `zod`); the same package as a minor in one app and a major across React 18 to 19 in the other | 01 |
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
- **OQ-2 — Default order.** Recommended: Tier 1 batches first (quick, low risk, often clears critical
  advisories such as Juice Shop's `handlebars`), then Tier 2 and Tier 3 by Audit `rank`. Alternative:
  strict `rank` order across tiers.
- **OQ-3 — Plan tracking.** Recommended: `plan.md` stays in the ignored run directory; each tracked
  remediation specification carries its own decisions, so parallel PRs never conflict on one file.
  Alternative: track `plan.md` too.
- **OQ-4 — Codex and Cursor skill folders.** 02 confirms from current documentation whether Codex reads
  `.agents/skills/` and whether Cursor reads `.cursor/skills/`, before shipping those rows.
- **OQ-5 — A deterministic triage helper.** Building units from 50-plus libraries is mechanical. If the
  01 trials show unit or merge errors, a later specification adds a small command (or an `audit`
  subcommand) that emits units from `findings.json`. Not in the MVP unless the trials need it.

## Change log

### 2026-12-04 — Series drafted

Drafted from the reviewed agent MVP proposal (`agent-mvp-proposal.md`, a local planning document in
the container root, not part of the repository), narrowed by the owner to dependency remediation only, with a
replacement specification when no upgrade exists, and with the remediation following the spec-driven
process.
