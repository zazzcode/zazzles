# Organize the installed skill and standards

## 1. Capability

An agent finds its card in one step, begins with step 0 although nobody mentions it, and knows what to do when it is stuck. A
team finds a rule by topic and can answer the questions that came up in the first runs. This deliverable changes the installed
`remediate` skill, the starters in `agent/install/standards/`, and the user pages.

## 2. Required reading

- [Replace a package that has no safe version](replace-library.md).
- [The pull request tells the team everything](pull-request-overview.md).

## 3. Rules

- `SKILL.md` is the only index. Its tables have three groups, shared, Audit and Code Scan, and one for settings. Each card is
  reachable from it, and no target stands there twice. The strategy and package manager indexes are its second level.
- The skill's description and first lines name step 0, also for a task that does not mention it.
- When the work is stuck, the agent may call in a stronger model with the same permissions and limits. Model families are named
  without a version. The pull request says when and why.
- The cards work with an older and a newer `audit` and `remediate`: they use `--publisher-advisories`, `remediate installed` and
  the lists given to `outcome` when the help shows them.
- A standard says when to use it, its rules, what is desired and not desired, and how to prove it.
- Four entries of the team preferences say what holds without an answer. The settings card repeats it, because an existing
  preferences file does not get new entries.

## 4. Decisions

**Decision.** No card moves to another path. **Why.** Saved Code Scan results name card paths, and installed projects link to
them. The index gives the order without that cost.

**Decision.** `document-queries.md` keeps its eight rules and has one example instead of eight. **Why.** The strategy cards
show each repair in detail for the agent. The team needs the rules.

**Decision.** The language files for tests are found by task, not by path. **Why.** `paths` are folders. No folder is right for
every project, and a wrong one hides the file.

**Decision.** Without an answer, a new dependency is not added, except a test tool and a replacement for a package that has no
safe version or is no longer maintained. **Why.** The owner decided on both exceptions separately.

## 5. Acceptance criteria

1. All cards are reachable from `SKILL.md` and none is listed twice. `TestInstallSkillIndex`.
2. Step 0 stands in the description and before every other instruction. `TestInstallSkillIndex`.
3. Both copies hold the rule for a stronger model, without a version number. `TestInstallStrongerModel`.
4. The publisher card uses Audit's result and keeps the full lookup for an older Audit. `TestInstallPublisherFlag`.
5. The preferences and the settings card agree on open answers. `TestInstallOpenPreferences`.
6. Every standard has its parts and stands in the index and the README. `TestInstallStandardsForm`.
7. The user pages describe the changes. `TestRemediationRulePages`.

Not proved here: that an agent begins with step 0 on its own. The next run on the sample applications tests that.

## 6. Out of scope

Splitting `sources.md`, and new standards.
