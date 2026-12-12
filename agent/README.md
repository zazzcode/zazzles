# Remediation Framework

[Zazzles modules](../README.md#modules) · [User documentation](../docs/agent/README.md) ·
[Remediation philosophy](../docs/philosophy.md)

The Remediation Framework provides the installed skills and playbooks for
npm and pnpm findings from [Dependency Audit](../audit/README.md). Use the
[worked user workflow](../docs/agent/running-a-remediation.md#worked-local-run-for-a-known-vulnerable-lab)
for installation through execution. Use the skill table below to load only the files for the
current role; each playbook opens with a short summary, its Planning card, which is all a planning session needs to read. The declared version is in [VERSION](VERSION).

[Install the skills](../docs/agent/installing.md) from this checkout. The installer proposes
where they belong and generates `.zazzles/SETUP.md` for first-time use in the target.

| Skill | What it does for you |
| --- | --- |
| [`zazzles-dependency-remediation`](assets/skills/zazzles-dependency-remediation/SKILL.md) | The entry point. Reads the audit digest, writes the plan, asks only how large a refactor to take on and coordinates the work. It loads the matching process, guides, ecosystem reference and templates. |
| [`zazzles-spec-builder`](assets/skills/zazzles-spec-builder/SKILL.md) | Writes the written specification for each change and checks it against a checklist. |
| [`zazzles-spec-driven`](assets/skills/zazzles-spec-driven/SKILL.md) | Guides the separate implementer through an approved specification, its evidence and any rework. |
| [`zazzles-pr-builder`](assets/skills/zazzles-pr-builder/SKILL.md) | Prepares local commits and a draft pull request package for the Lead. |
| [`zazzles-pr-review`](assets/skills/zazzles-pr-review/SKILL.md) | Guides the separate reviewer through the draft or local branch and its evidence, and the closeout reviewer through the whole run. |
| [`zazzles-stacked-prs`](assets/skills/zazzles-stacked-prs/SKILL.md) | Optional. Builds, restacks and publishes dependent pull requests as a stack, with the GitHub CLI stack extension or explicit base branches. |

## How a run goes

Terms are defined in the [glossary](../docs/agent/README.md#glossary).

1. **Audit.** A Dependency Audit of your checkout finds the vulnerable libraries. The planner reads
   its digest, which already routes each declared dependency to a removal, refresh, bump, major,
   parent move, override or replacement and says what each clears. The plan forms one phase per
   step, in the digest's order. A usage inventory of your calling code guides how risky each change
   is, and a dependency with no fix is left open or replaced.
2. **Two touchpoints, six recorded checkpoints.** You decide at the start request (what to fix, how to
   run, whether drafts may be opened) and at pull request review. The agent settles these checkpoints
   itself and records each decision, with its evidence, in the plan:
   1. **Scope.** After the audit, the agent records the defaults, the scope and the objective.
   2. **Plan approval.** The plan: what needs your decision, then one document per phase with its
      commands, checks and undo. A planning-only request ends here. The plan is saved under the
      target's `.zazzles/runs/`.
   3. **Implementation approval.** A written specification for a refactor you sized large, before any code is touched.
   4. **Plan change.** What happens if something fails or the approach must change.
   5. **Draft publication.** Whether a finished branch is pushed as a draft pull request; only with your grant.
   6. **Review follow-up.** What to do with the reviewer's findings.

   There are two ways to run: **just do it** (the default), or **review the plan first**, which stops once
   after the reviewed plan. See [checkpoints](../docs/agent/checkpoints.md).
3. **What you get.** The phases are applied in order on one local branch, one commit each. When you
   authorize publication, they go out as a stack of draft pull requests. The run ends with a
   [closeout](assets/skills/zazzles-dependency-remediation/process/09-closeout.md) that gives every
   original finding an outcome and checks the objective, which is every finding in production and
   development scope unless you choose otherwise. An independent reviewer checks the closeout.

Dependency phases verify their effect with a saved Audit comparison against the executed parent.
The final comparison checks promised clears and the high-severity threshold against the starting
audit. A dry-run copy list checks reproduction. Each undecided result retains its reason.

When C1 opts into native planning, follow the
[native evidence card](assets/skills/zazzles-dependency-remediation/guides/native-candidates.md).
It covers the trusted helper and Audit binary, retained holds, and digest-first
routing. The [runtime design](../.zazz/architecture/remediation-skills.md#optional-native-candidate-helper)
documents the isolation and replay boundaries. At closeout, pin the verified revision
and hand off the reviewed Audit evidence and `carry-forward.md` to the subsequent
[Code Scan phase](../docs/agent/remediation-program.md#code-scan-and-code-remediation).

A remediation request lets the Lead settle the ordinary decisions itself. Opening draft pull requests needs your grant in the request; merging stays yours.
After plan approval, a request to carry out the plan can continue with the
[Tier 1 playbook](assets/skills/zazzles-dependency-remediation/playbooks/tier-1-minor-bump.md).
[See the user workflow](../docs/agent/running-a-remediation.md).

| Playbook | Use |
| --- | --- |
| [Teaching-scenario retirement](assets/skills/zazzles-dependency-remediation/playbooks/teaching-scenario-retirement.md) | Remove the intentionally vulnerable setups of a training app while keeping its ordinary behavior |
| [Regression baseline](assets/skills/zazzles-dependency-remediation/playbooks/regression-baseline.md) | Record how your application builds and tests on the unchanged lockfile, and freeze those checks before any change |
| [Tier 1](assets/skills/zazzles-dependency-remediation/playbooks/tier-1-minor-bump.md) | Small updates inside the range you already allow |
| [Parent-led upgrades](assets/skills/zazzles-dependency-remediation/playbooks/parent-upgrade.md) | Vulnerable copies that a parent package pins, bundles or shares, which a refresh cannot clear |

[Design](../.zazz/architecture/remediation-skills.md) ·
[Delivery series](../.zazz/specifications/agent/README.md) ·
[Trial results](../.zazz/evaluation/remediation-skills-results.md)

## Dependency workflow preview

The [framework redesign](../.zazz/specifications/agent/framework-rebuild/README.md) provides an
opt-in local workflow preview. Install it alongside the existing skills.

```sh
sh agent/install/install.sh --target TARGET --detected --workflow-preview --yes
```

Provision the matching native-candidate helper separately. See the
[preview operator guide](assets/workflow-preview/skills/zazzles-remediation-workflow-preview/operator.md)
for actor setup, event replay and Audit evidence checks. Rerun the regular installer to remove
the managed preview skill while preserving local edits and run records.
