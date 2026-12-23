# Plan upgrades in Python and PHP, and remove unused packages

## 1. Capability

Audit has no plan rows for Python and Composer, so an agent must plan these upgrades itself. In the first runs it treated each
proposed version as a change that installs alone, upgraded packages that nothing used, and missed packages that the project's
list does not name. The owner accepted the rules below on 2026-12-23. This deliverable changes the installed `remediate` skill
and the user pages.

## 2. Required reading

- [Prove a fix in Python and PHP](python-php-proof.md).
- [Working tests before the first upgrade](tests-before-remediation.md).

## 3. Rules

- Before an agent upgrades, replaces or overrides a package, in any language, it finds out whether anything uses it. If nothing
  does, it removes the package and what only that package needs, in a draft of its own before the upgrades, also before a
  runtime upgrade. Every later draft is based on it.
- A package can act without being named. The agent compares what the package registers, and tests a normal and a refused request.
- A proposed target is not a change that installs alone. Only packages that block each other move together, each with its
  reason. The agent never upgrades everything at once.
- A Python runtime upgrade starts with the old packages. Only what fails there moves with it.
- When Audit covered only listed packages, the full installed list is made in a throwaway container without secrets, audited
  before and after, and saved as a separate generated file. Production and development each get their own.

## 4. Decisions

**Decision.** The search for uses is one section in `dependencies.md` for every package manager; `python.md` adds its four places.
**Why.** One place per rule.

**Decision.** A removed package is fixed when no copy in an affected version is left and the feature still works. **Why.** The
owner extended the proof by version to removed packages. The comparison says `binding_unbound` there, because no new version
exists.

**Decision.** In a project where production does not use the package, the full project is enough as proof. **Why.** A
production run has nothing to check there and can end as incomplete.

## 5. Acceptance criteria

1. Both installed copies hold the search for uses, its place before the upgrades and the check of what a package registers.
   `TestInstallFindUnusedPackages`. Every card and guide that names the base for later drafts names this draft too.
   `TestInstallTestsFirst`, `TestGuidesPutTestsFirst`.
2. Both copies hold the rule for packages that block each other, for Python and Composer. `TestInstallJointMoves`.
3. Both copies hold the order of a Python upgrade, the full installed list and its two conditions. `TestInstallPythonOrder`.
4. The user pages describe each rule. `TestRemediationRulePages`.

Tried: Flask next to an old blinker, Guzzle next to an old promises package, and which file names Audit reads for a full list.
Not proved here: that an agent follows the cards.

## 6. Out of scope

Audit's own hints about unused packages and packages that must move together. Forced versions and replaced libraries.
