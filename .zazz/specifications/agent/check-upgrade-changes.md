# Find what an upgrade changed in the application

## 1. Capability

In the remediation runs of 2026-12-22, upgrades passed the tests and still changed the application: a default that no
code mentions, a page that failed for the second user, a new limit that the application answered with a crash, project
files that a tool rewrote at its start. The owner accepted four rules on 2026-12-23. This deliverable adds them to the
installed `remediate` skill and the matching user guide.

## 2. Required reading

- [Working tests before the first upgrade](tests-before-remediation.md).
- [Proof that an attack is stopped, and required follow-ups](proof-and-follow-up.md).

## 3. Rules

| Rule | Place |
|---|---|
| For an upgrade that crosses a major version: read, list, compare, report. For a smaller one: read, and the rest only when the notes mention changed behavior | `behavior.md`, "Compare the old and the new version" |
| Symfony: which commands to compare in production mode, and the schema check on a database of the old version | `ecosystems/symfony.md` |
| A security fix that refuses input or sets a limit: send input over the limit; the application handles the error and answers the next normal request | `behavior.md` step 2 |
| When the upgrade touches the framework, or a tool that builds or starts the application: start it as a developer does, look for changed project files, ignore instructions that a package writes for agents, name new warnings | `behavior.md` step 4 |
| Save the log of every test run on the old application; find the cause of a failure before comparing; run a changed test tool once on a clean setup | `tests.md`, "Check what is there" |

## 4. Decisions

**Decision.** The four steps stand in one section, and the strategy, dependency, runtime and review cards link to it.
**Why.** One text cannot contradict itself, and each reader reaches it from the card that is already open.

**Decision.** A runtime upgrade uses the same steps. **Why.** It is an upgrade too, and its defaults change as well.

## 5. Acceptance criteria

1. Both installed copies hold the four steps in order, the limit for smaller upgrades, the rule for new limits, the four
   checks at the start of the application, the Symfony commands and the rules for old test runs.
   `TestInstallUpgradeChangeRules`.
2. The strategy, dependency, runtime and review cards link to the four steps. `TestInstallUpgradeChangeRules`.
3. The user guide says that the agent compares the versions and names the differences. `TestGuideNamesUpgradeComparison`.

Not proved here: that an agent finds every difference.

## 6. Out of scope

A comparison made by Audit, and command lists for other frameworks.
