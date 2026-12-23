# User documentation of the remediation rules

## 1. Capability

The owner asked on 2026-12-23 for the rules and the behavior of the remediation agent in documentation that people can read.
`docs/remediation/` explains them to the users of Zazzles and to the teams that review the pull requests. The installed
skill stays the source of the behavior.

## 2. Structure

| Place | Holds |
|---|---|
| `docs/remediation/README.md` | Which part to open, the order of the work, and "Rules at a glance" with one line for each rule |
| `docs/remediation/shared/` | Rules that the skill applies to both kinds of findings |
| `docs/remediation/audit/` | Rules for packages and runtimes |
| `docs/remediation/scan/` | Rules for the application's own code |
| `docs/agent/` | Installing, running, commands and schemas, as before |

## 3. Decisions

- **Two kinds of findings, two folders** (owner). The work on them differs, so no page mixes them.
- **A rule stands in one place.** It is shared only when the skill applies it to both. "Make the tests work first", proof by
  version and required follow-ups belong to upgrades in the skill, so they stand in `audit/`.
- **Every rule has the same parts:** what the agent does, why, an example, what the pull request shows, what a team can change.
- **To add a rule,** write a `##` section with these parts and add its line to the overview, in the order of the page.
- **Only current behavior is described.** A change of the skill updates its rule in the same pull request; the builder brief
  of the improvement loop says so.

## 4. Acceptance criteria

1. Every rule has the five parts in order and one line in the overview under its own title, and every link and anchor of
   the pages resolves. `TestRemediationRulePages`.
2. Every statement follows from the installed skill, its cards or the installed standards. Checked by the reviews.
3. The documentation index, the project README, the framework guides and the Audit rules lead to the new pages, and
   `docs/agent/README.md` and `docs/remediation/README.md` say which folder has what.

Planned size: about 28 counted files in one pull request.

## 5. Out of scope

Moving or renaming existing guides, new behavior of the agent, and the rule pages of Audit.
