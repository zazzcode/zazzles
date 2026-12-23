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
- Every place where an agent can begin leads to step 0: the skill's description and first lines, the cards for a first command,
  the spec builder and the standards. Nothing starts before the work record shows its result, and every pull request has a line
  for it. The rule itself stands only in `prepare-text.md`.
- When the work is stuck, the agent may call in a stronger model with the same permissions and limits. Model families are named
  without a version. The pull request says when and why.
- The cards work with an older and a newer `audit` and `remediate`: they use `--publisher-advisories`, `remediate installed` and
  the lists given to `outcome` when the help shows them.
- `SKILL.md` gives the order of a run and says what a request permits: own code only as far as an upgrade, a removal or a
  replacement needs it, unless the request includes the application's own code.
- A run without a merge still has one integrated commit. A run without a second agent, without a Code Scan report or with a
  review that does not close says so and goes on. Four review rounds are the limit.
- Installed texts hold no rules for evaluations of zazzles. Those stand in the
  [pilot guide](../../docs/scan-remediation-iterative-improvement-guide.md#keep-evaluation-separate).
- `.zazzles/SETUP.md` alone leads through a run, because some hosts do not load an installed skill by themselves. The
  installation guide begins with the steps for an agent that installs Zazzles itself.
- Drafts open as soon as their unit is done, only in the project's own repository. The application runs only on the same
  computer or in a closed container network. A missing package tool goes into a private folder. A missing lockfile gets a
  draft of its own on step 0, and the first Audit reads that commit.
- The lead logs each difficulty and each decision made without the team in `.zazzles/runs/remediation-log.md`.
- The support end dates of Audit are read and never taken as advice.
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

**Decision.** One complete Audit command stands in `dependencies.md`, with what to read first in its output, how to keep
it and what a failure means. Other cards link to it. **Why.** The flags stood in three cards, and an agent that knows only the
project could not put them together.

**Decision.** Without an answer, a new dependency is not added, except a test tool and a replacement for a package that has no
safe version or is no longer maintained, and a direct package that a security upgrade needs. **Why.** The owner decided on
the first two separately. Without the third, an upgrade with a new required peer would count as not fixed.

## 5. Acceptance criteria

1. All cards are reachable from `SKILL.md` and none is listed twice. `TestInstallSkillIndex`.
2. Step 0 stands in the description and before every other instruction, and each entry point leads to it.
   `TestInstallSkillIndex`, `TestInstallStepZeroPointers`.
3. Both copies hold the Audit command, and the installed tool knows every flag in it. `TestInstallAuditCommand`.
4. Both copies hold the rule for a stronger model, without a version number. `TestInstallStrongerModel`.
5. The publisher card uses Audit's result and keeps the full lookup for an older Audit. `TestInstallPublisherFlag`.
6. The preferences and the settings card agree on open answers. `TestInstallOpenPreferences`.
7. Every standard has its parts and stands in the index and the README. `TestInstallStandardsForm`.
8. The user pages describe the changes. `TestRemediationRulePages`.
9. An unattended run has a next step in each case of section 3. `TestInstallUnattendedRun`, `TestInstallSupportDates`.
10. The setup guide and the installation guide lead to the order of a run, and drafts, starts of the application and the final
    message have their rules. `TestInstallSetupEntry`, `TestInstallPublishAndRunSafely`.

Not proved here: that an agent begins with step 0 on its own. The next run on the sample applications tests that.

## 6. Out of scope

Splitting `sources.md`, and new standards.
