# Choose a safe version and prove it is used

## 1. Capability

The first runs showed gaps in how an agent picks and proves a version: overrides where a newer parent was enough, releases
only hours old, commands that ended with exit 0 and changed nothing, and a few wrong sentences in the package manager cards.
The owner accepted the rules below on 2026-12-23. This deliverable changes the installed `remediate` skill and the user pages.

## 2. Required reading

- [Proof that an attack is stopped, and required follow-ups](proof-and-follow-up.md).
- [The pull request tells the team everything](pull-request-overview.md).
- [Plan upgrades in Python and PHP](python-php-planning.md).

## 3. Rules

- The parent is always upgraded when a release of it brings in a safe version, or removed when nothing uses it. A forced
  version is the exception. It is named near the top of the pull request with the reason, the test and what lets it go away.
- An old copy inside the parent's own files means that the finding is not fixed.
- No release younger than the cooldown period is used, 24 hours unless the project sets a longer one. A younger fix
  that is the only one gets a separate draft with a warning and conditions, or only the warning when a check looks wrong.
- The draft with a younger fix has a mark and the CVE in its title and a red box at the top, with the URL of the advisory and
  the time when the period ends. The
  merge is the last gate, with the same conditions for a person and for an agent: wait and test again, or accept the risk
  and write down why.
- When an older release fixes the weakness too, and the younger one also closes another weakness, there are two drafts:
  Option A with the older release, the default, and Option B with the younger one. Whoever merges one closes the other.
  Nothing is stacked on either. The integration of all drafts leaves out options and young releases.
- When the younger release closes no other weakness, the usual draft names it in one line. When the team asks for it, it
  gets one marked draft with the team's reason.
- After every command that changes versions the lockfile is read. For pnpm a temporary override may move a package that
  stayed; the result counts only if it holds without the override.
- For a pnpm row every listed declaration is set to the target. A row without a command still needs work.
- When the best runtime line is not possible, the next maintained line below it is taken, with the reason.
- Proof by version also counts for a removed or replaced package and for a runtime upgrade.
- A refused push is never worked around. A base that moves without a dependency change keeps the audited commit.

## 4. Decisions

**Decision.** The cooldown period has a card of its own with one table for all managers. **Why.** The rule is the same
everywhere, and the setting has another name in each manager. Everything about young releases stands there, also the texts
for the drafts. Other cards link to it and repeat nothing. The question in `project-preferences.md` keeps its default,
because the team answers it there.

**Decision.** The mark says "under 24 hours old", not "zero-day". **Why.** A young fix is often no zero-day. The box says
that attackers already use the weakness only when a source says so.

**Decision.** The box warns and does not block. **Why.** A check that stays red until the period ends needs work in the
CI of the target, which is not part of this change.

**Decision.** `composer validate --strict` runs on the unchanged base first. **Why.** It also ends with an error for a missing
license, even with `--no-check-publish`.

## 5. Acceptance criteria

1. Both installed copies hold the order parent, removal, forced version, and the section in the overview.
   `TestInstallForcedVersions`.
2. Both copies hold the cooldown card, its five steps for a young fix, the marks, the two options and a link from `SKILL.md`. `TestInstallCooldown`.
3. Both copies hold the lockfile check, the pnpm steps and the corrected sentences. `TestInstallVersionCorrections`.
4. Both copies hold the runtime line, the refused push, the moving base and the wider proof by version.
   `TestInstallVersionCorrections`.
5. The user pages describe each rule. `TestRemediationRulePages`.

Tried: the pnpm steps on 11.25.0 and 12.23.0 with a workspace in which one range already admits the target; the limit
with npm 12, pnpm 11 and 12, Yarn 4.12, Composer 2.11 and pip 26; the exception for one
version with pnpm, Yarn and Composer, and for one package with npm 12. Not proved here: that an agent follows the cards.

## 6. Out of scope

Replacing a package with own code or another package. Audit's own support dates.
