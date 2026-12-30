# Audit remediation planner 14 — Fixed releases that do not fit today

**Feature:** [Audit remediation planner](index.md) · **Integration branch:** `stage`, merged by a person
**Drafted and built:** 2026-12-30 (model: Claude Opus 5.6) · **State:** built, not reviewed
**Follows:** [publisher advisories](../../audit/30-publisher-advisories.md), [03d](03d-audit-data.md)

[Decisions](#decisions) · [Language-specific conditions](#language-specific-conditions) · [The five questions](#the-five-questions) ·
[Proof](#proof) · [Not built](#not-built)

## Capability

The page of the PHP sample vuln-symfony said "The package has no release with a fix. Replace symfony/http-kernel." That was false. The fix
exists, and Composer installs it when a few other packages move too. After this slice:

1. "No release with a fix" is said only when it is true. Otherwise the plan names the release and what stands in the way.
2. Packages whose fixed releases refuse each other's versions of today move together, in one step.

## Decisions

### D-1 — What counts as "no release with a fix"

`replace` with `no_clearing_release` is said only when the copy's own advisories name every newer stable release. When a release fixes the copy
and another advisory names that release, the step is `upgrade-blocked` with that release and `affected_release:<advisories>`. When an
advisory only leaves the release undecided, the reason is `advisory_range_unknown:<advisories>`. The plan still never installs a release
that an advisory names.

**Why:** "replace the package" is the most expensive advice there is. It was given because of a doubt, or because of another advisory.

### D-2 — A doubt that no release ends does not hold a release

A version that a publisher's advisory leaves undecided is no target, as before. The exception: every installed copy is undecided today for that
advisory, and so is the newest release. Then the doubt is the same before and after, and it does not hold the release. The report still lists
the advisory as undecided.

The same holds for the fix that a finding names. An advisory of 2021 with the range "all" and the fixes 1.8.2, 1.7.4 and 1.6.2 leaves
pydantic 2.10.4 and every later version undecided. It no longer takes away 2.14.2, which the advisories of 2026 name.

### D-3 — An advisory with several names and several ranges

Which range is for which name stays open. But a version past every range, and past the fix that follows each one, is not affected whichever
range is meant. It is clear.

### D-4 — Packages that refuse each other move together

[The rule](../../../../docs/audit/reference/rules/planning.md#packages-that-refuse-each-other). It runs after the joint sets of two and three, which start
from declarations that share a copy and do not read conflicts. It reads the saved releases only, so a replay gives the same plan.

### D-5 — What the project meets today

A release is not held for a requirement, such as a PHP extension, that the installed release has in the same words and that the project states
no version for. The package manager refuses a lockfile whose requirements are not met. The runtime itself is left out: the plan has its own answer
for a project that does not state its version.

## Language-specific conditions

| Site | Difference | Why a shared fact is not enough |
|---|---|---|
| `VersionPolicy.NPM` in `together` | npm, pnpm and Yarn install several versions of one package | The rule judges one version of each package. The existing flag of the policy says which kind it is |
| `VersionPolicy.NPM` in `newNeeds` | These managers can install a release whose `engines` are not met | So the lockfile does not show that the requirement is met |
| `RuntimeOfEcosystem` in `newNeeds` | The name of the runtime | Read from the existing table. The rule is the same for each |

With the same facts, Composer and Python packages get the same answer.

## The five questions

1. **Pattern.** A fix exists and does not fit the versions of today.
2. **Rule and cases.** D-1 and D-4. The cases are in `no_fix_test.go` and `together_test.go`: both ways, a third package, a lower release, and four in which the copy stays open.
3. **Every language.** `audit/internal/facts` owns the rules. Nothing new is read from a file.
4. **Simplest version.** D-1 to D-3 alone. The page is then true, and 5 of the 9 packages stay open or need work by hand.
5. **How it fails.** The copy stays open, with the package that is in the way. More than 2,000 tried releases end the same way.

## Proof

vuln-symfony, live run of 2026-12-30: 30 of 30 vulnerable packages are in the plan, before 21. `composer update --dry-run -W` accepts all planned
versions exactly as they stand, with PHP 8.1.30 and with 8.3.20. Without `-W` it refuses them, because three packages have to move
that the plan has no action for: `symfony/security-http`, whose fix the new `symfony/security-bundle` brings, `myclabs/deep-copy` and `doctrine/lexer`.

In capital and vuln-nextjs, `axios` and `minimatch` no longer have the advice to replace them. Nothing else changes in their plans.
In `portal` of vulnapp-python, `pydantic` 2.14.2 is in the set: 5 of 5 packages, before 4. The plans of vuln-yarn-berry, vuln-yarn-classic,
ThreatByte and Damn-Vulnerable-GraphQL-Application are the same. A saved run whose findings change by D-2 or D-3 cannot be replayed with
this build: vuln-symfony and vulnapp-python have to be run again.

One recorded result changes, in `audit/internal/publisher/testdata/cases.txt`: `made-up-overlap-2` names 1.5.0 as the fix of 1.0.5 instead of 2.6.0, by D-3.

## Not built

- **A partial fix.** `elliptic` 6.6.1 fixes 6 of the 7 advisories of 6.5.4. The page says only that no release has a fix.
- **A release with an advisory of its own as a target.** For `axios`, 1.23.0 has one advisory and 0.21.4 has many. Whether the plan may take such
  a trade is a decision of the owner.
- **Packages that only have to follow.** The plan does not list them. The command has to allow them, as `-W` does.
