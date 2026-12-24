# Check commands for the team, and advisories that a release only warns about

## 1. Capability

Two gaps showed in drafts of earlier remediation runs, and the reviews had to catch both.

- A draft can give the team a command, or keep a project command, that does more with the new version,
  such as deleting data. Nothing asked the agent to read what changed about the command.
- A release can answer an advisory with a warning or documentation only. The upgrade then clears the
  advisory in Audit, but the application still does the unsafe thing.

The installed `remediate` skill gets a written guard for the agent and for the reviewer. No Go code
changes.

## 2. Rules

**Commands.** For each command, update step and undo step that the agent gives the team, and for each
command that the project documents or runs and that uses an upgraded package:

1. Leave it out if it is not needed. If it is, choose the one that changes the least.
2. Read in full, not only the headings, what the new version changed about that command.
3. If it can delete or change data, put a clear warning first, with a backup and a preview step.
4. Write "not tried" if the command was not run.

The reviewer checks the same four points.

A command of the project stays where it is. Its warning and "not tried" stand with the things that the
team must know in the pull request's overview. It is changed only when the upgrade needs it.

**Warning only.** If the new version only adds a warning or documentation for a critical or high
advisory, the agent checks whether the application still does the unsafe thing. If it does, the
advisory is not fixed and becomes a required follow-up. The reviewer checks the same point.

## 3. Decisions

- **A written guard, no new run of commands** (owner, 2026-12-23). Running each command in a separate
  environment does not scale to automated runs. A reviewer may try a command when in doubt. The tests
  after an upgrade stay as they are.
- **Critical and high advisories only,** as the existing rule, and by reading only.
- The full text stands once, in `references/behavior.md`; the review checklist and the user guide lead
  to it.

## 4. Acceptance criteria

1. Both installed copies hold the four points, the added case, the reminder where results are counted
   and both reviewer checks. `TestInstallCommandAndWarningRules`.
2. The user guide explains both rules. `TestGuideNamesCommandAndWarningRules`,
   `TestRemediationRulePages`.

Not proved here: that agents follow the rules. The next run shows it on two cases. An upgrade whose
new version changes a documented project command that can change data: the draft's overview warns
about it, with a backup and a preview step. A command that only the draft would give has that warning
first, or is left out. An advisory that a release only documents: the draft lists it as a required
follow-up while the application still does the unsafe thing.

## 5. Out of scope

Running the commands, a separate environment for them, and any check in Audit.
