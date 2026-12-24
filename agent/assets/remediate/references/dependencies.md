# Unattended dependency loop

Finish [step 0](prepare-text.md) first. Then run Audit and follow the loop.

## Run Audit

First run `./.zazzles/bin/audit tools`. It shows which package tools Audit accepts. You
need those of this project's package managers. It ends with exit 3 also when only another
tool is missing.

- **Installed, but not used:** other accounts can change its folder. If the message names a
  folder that Audit accepts, put that one at the front of `PATH`. Otherwise make a private
  folder, as [trusted folders](https://github.com/zazzcode/zazzles/blob/stage/docs/audit/install-tools.md#trusted-folders)
  shows.
- **Missing:** install it in a private folder outside the project, as the same guide says:
  `pip-audit` in a virtual environment, Composer in a folder of its own.

Your permission includes this. Change nothing in the system, also when a message proposes
`brew install`, and do not change the rights of installed tools or folders. Use the same
`PATH` for every audit of this run, and write the tool and its version in the work record.

Then run this from the project's root on the clean commit of step 0. When step 0 changed
nothing, use the commit that it read:

```sh
./.zazzles/bin/audit run --target . --out .zazzles/runs/audit-before \
  --scope all --remediation-facts --package-freshness --no-input
```

Add `--publisher-advisories` when `./.zazzles/bin/audit run --help` shows it, and
[use its result](publisher-advisories.md#let-audit-look-first). For a Python or
Composer project, repeat the command with `--scope prod` and another folder.

Open `digest.md` in the output folder first: it has the verdict, the actions in order and
what is left open. Then read `findings.json` for the advisories and `dependencies.jsonl` for
one package at a time. Keep the whole folder unchanged: it is the evidence from before
the repairs. After a change, run the same command on the new commit with a new folder, such
as `.zazzles/runs/audit-after-1`, and compare the two as step 5 of the loop says.

Exit 3, "not audited" or "not fully audited" means that the network, a package manager or a
source failed, or that Audit left something out, such as a line without an exact version.
That is never a clean result, also when no package is listed. Solve the cause
and run again into a new folder. If you cannot, name the project and the failure under "Not fixed,
and why".

If Audit says that the lockfile is missing, run the command that it names, or for Composer
`composer --no-plugins --no-scripts --no-interaction update --no-install`. Set the
[cooldown period](cooldown.md) for it. Commit the new lockfile in a draft of its own on
step 0, and audit that commit: it is the baseline and the base of the later drafts. Say in
the overview that the project had no lockfile, so its real installations can have other
versions.

## The loop

1. Finish [step 0](prepare-text.md). Its commit, if there is one, is the Git base.
   Read the repository rules and grant. Identify the exact Git base, expected projects,
   lockfiles, workspaces, deployment environments and available independent reviewers.
   Check [runtime lifecycle](runtimes.md) against that revision even with zero package findings.
   [Run Audit](#run-audit) at that clean revision in isolation, and read its
   [recommendation evidence](recommendations.md). Retain the original runtime evidence and the dependency
   baselines for all and production scopes. Require both native detector passes for package
   coverage. For npm, pnpm and Yarn, use the [control interface](control.md) to run inventory and
   inspect, passing the repository so a Yarn project's committed settings are read.
   Read the recommendation evidence at baseline intake, even with zero package findings.
   Record any gaps for the affected project and scope.
   Then [look up the publishers' own advisories](publisher-advisories.md) for every
   installed package.
   A missing project, unsupported source or failed detector is an open coverage gap.
2. Make the [tests work](tests.md) before the first upgrade. Then
   [remove what nothing uses](#find-out-whether-anything-uses-a-package), for every
   package manager. Then, for confirmed end of
   life, make the runtime upgrade the first implementation layer for affected work. Use
   the Audit target by default and the fallback only for a recorded reason. Follow
   `runtime_layer.state`: put the `runtime` layer first for `required` or
   `floor_only`, and measure the release first for `unverified`. Stack
   only `dependent` actions on that layer and hold them until it is verified. Plan
   `independent` actions on the base revision, or on the last of the
   [tests and removals drafts](stack.md#choose-review-units) when there is one.
   After a runtime change, verify the upgrade
   and capture and read recommendation evidence before selecting the `dependent` actions.
   Then select and resolve the dependent package changes on the new runtime; independent
   actions proceed where you planned them. Use the [strategy](strategy.md) and
   [branch management](stack.md) guides for subsequent package choices and dependent layers.
   Apply Audit's plan rows as [Apply a plan row](#apply-a-plan-row) says, including
   `remove-unused` rows. For a change of library, or a removal that needs code
   changes, use the [replacement strategy](substitution.md).
   Check each target against its [publisher's advisories](publisher-advisories.md).
   Check every association against the grant. Prioritize production exposure, severity,
   prerequisites unlocked and shared fixes. Explain exceptions and reserve disjoint work
   for independent workers. Preserve original advisory IDs and track runtime evidence
   separately from signed package findings. Before implementing, plan the review units
   and their parents from Audit's runtime layer, `dependent` and `independent` actions
   and `relations`, and record the unit table described in
   [branch management](stack.md#choose-review-units).
3. Have an authorized worker prepare the smallest isolated trial commit on the appropriate
   pinned base. Refine each unit's estimate from the trial's changed paths. A trial
   larger than its unit is a signal to re-plan and re-trial smaller groups, not a
   branch to cut up. Collect exact resolver, runtime, source and test evidence. Never run untrusted
   lifecycle scripts in a privileged workspace. If callers change, open
   [migration work](migration.md). Keep the original IDs.
4. Implement and test authorized branch proposals without waiting for owner
   approval unless stricter instructions apply. Preserve signed gates. Keep all PRs
   in draft through fixes and passing independent agent review of the final
   head. Only the owner marks a PR ready when satisfied. Before opening a
   draft and before requesting review, reflect on whether a draft with 100 or
   more counted files can be sliced ([branch management](stack.md#publish-and-maintain)).
   The draft PR is the owner review gate. Obtain independent review of the exact group,
   changes and assertions. For signed dispatch, use the controller and collect any
   approvals it requires. Have the verifier
   observe the result and run fresh checks. Recheck every affected copy and advisory.
   Lead, worker and reviewer all follow steps 2 and 4 of
   [behavior and delivery](behavior.md): what proves that an attack is stopped, what
   to do when it cannot be tested, new limits, and the start of the application.
   For each upgrade, also
   [compare the old and the new version](behavior.md#compare-the-old-and-the-new-version),
   and check the [commands for the team](behavior.md#commands-that-you-give-the-team),
   those of the project too.
5. For Python and Composer, use the steps in
   [prove a fix](ecosystems/supervised-trials.md#prove-a-fix) in place of `outcome`.
   For npm, pnpm and Yarn, run `outcome REPO BEFORE.json AFTER.json` on both inventory
   requests. Check
   changed lock versions, distinct affected instances, all original associations,
   new findings and source holds. A control or a missing advisory cannot prove
   replacement. Compare both scopes to the original baseline and to the immediate parent
   for stacked layers. Reconcile a stacked layer with
   `audit compare --before BASE --after HEAD --parent PARENT --format evidence` and one
   original advisory with `--advisory ID`, or one library with `--library NAME`.
   A zero registry result remains an observation: repeat the
   [lookup at the publishers](publisher-advisories.md) on the final head, and report
   which sources show zero on which date. Verify the runtime pins and lifecycle
   evidence at the final candidate revision. Capture and read its
   recommendation evidence and record any remaining recommendation gaps.
6. Repeat on each exact published head and the exact integrated commit. Report in
   the PR's [overview](behavior.md#start-with-the-overview) the original total, open
   [required follow-ups](behavior.md#required-follow-up), verified IDs, regressions,
   residuals, unknowns, unresolved runtime work, recommendation gaps and pending
   decisions.
   Before you count a critical or high advisory as fixed,
   [read what it is about](strategy.md#choose-a-dependency-upgrade): a new version
   that only adds a warning can leave the weakness in place.
   Package-only clearance or a partial result cannot establish closure. Follow
   [recovery](recovery.md) for interrupted or blocked work.

A Composer lock needs platform, plugin and advisory matcher proof. A Python environment
needs exact resolved groups and immutable origins. Without that proof the result of these
projects cannot be signed. Do the work and open the drafts as usual, as the
[trial guidance](ecosystems/supervised-trials.md) says. A lockfile result alone cannot certify an image or runtime.

## Signed steps and a real capture

The signed steps (`init`, `act` and `check`, so `verify` and `finish`) cannot
bind a real capture today. They need a frozen advisory feed and detector
receipts, which Audit does not produce for a live capture. On a real
application, use the unsigned path: `inventory`, `inspect`, trial commits,
recapture of each trial, `discover`, `objective`, `pin`, `relations`,
`outcome`, `trials`, `stack` and `audit compare`. Report the result as unsigned
and name the open signed steps. Python and Composer projects have
[their own commands](ecosystems/supervised-trials.md#prove-a-fix).

## Look up a package that Audit does not check

Audit can list a line or a package as not audited, for example one that comes from a
Git address. Do these steps for each such package:

1. Find its source repository and the full commit that the project
   [installs](#pin-a-package-from-git-to-a-commit). For a package from a registry,
   use its exact version in place of the commit.
2. Read which packages it needs from its own files, such as `pyproject.toml`,
   `setup.py`, `package.json` or `composer.json`. Do not run its code.
3. Look up published advisories for the package and for each package it needs that
   Audit did not check: in the source repository's security advisories, as the
   [lookup card](publisher-advisories.md) says, and in OSV. The rule for private
   packages there applies here too.
4. Report the package in the PR's [overview](behavior.md#start-with-the-overview),
   under "Not fixed, and why", as "not audited by Audit", with the commit, the sources that you searched, the
   date and what you found. If you found nothing, write "no advisory found in these
   sources", not "clean".

## Pin a package from Git to a commit

When a requirement follows a branch or a tag of a Git repository, replace the branch
or tag with the full commit, without asking. Use the commit that the application has
now. Newer code is an upgrade and gets the checks of an upgrade. The pin gets a draft of
its own, after the tests and the removals.

| Manager | Where the commit is | How to write it |
|---|---|---|
| npm | `resolved` in `package-lock.json`, after `#` | `github:OWNER/NAME#COMMIT` |
| pnpm | the package's `resolution` in `pnpm-lock.yaml` | the same |
| Yarn 1 | `resolved` in `yarn.lock`, at the end of the address | the same |
| Yarn 4 | `resolution` in `yarn.lock`, after `#commit=` | the same |
| Composer | `source.reference` in `composer.lock` | `dev-BRANCH#COMMIT` or `1.x-dev#COMMIT` |
| Python lockfile | the package's `source`, `resolved_reference`, `revision` or `ref` | the manager's own setting for a revision |
| Python requirements | `pip freeze` in the environment that the baseline installed, or `vcs_info.commit_id` in the package's `direct_url.json` | `NAME @ git+https://HOST/OWNER/NAME@COMMIT` |

- Keep the address that the project uses and change only the part that names the
  branch or tag.
- Refresh the lockfile and check that the commit in it did not change.
- In Composer, do this only for a branch. A version such as `^1.2` stays, also when it
  comes from a Git tag: the lockfile holds its commit, and Audit needs the version.
- npm 12 refuses packages from Git. Add `--allow-git=root` to the command that refreshes
  the lockfile and to `npm ci`, not to the project's settings.
- `composer validate --strict --no-check-publish` then fails with a warning about the commit. That is
  expected: check that it is the only new message. If the project's own checks run this
  command and now fail, keep the pin, change no check, and say so in the overview: the team
  chooses between the pin and the strict check.
- If the commit cannot be found, change nothing. Record that, and do not take the
  newest commit in its place without the checks of an upgrade.
- Say in the PR's [overview](behavior.md#start-with-the-overview) that changes from
  that branch, also security fixes, no longer arrive by themselves.

## Find out whether anything uses a package

Do this for every package that you are about to upgrade, replace or override, also
when its row says `replace` or that its use is inconclusive, or when it has no row.

1. Search code, scripts, configuration, CI and container files for it. A mention in
   a comment, a page or a document is not a use. A command in a document that people
   follow is one.
2. Check what the other packages need. A package that a used package needs is used.
3. A package can act without being named, such as a bundle, a plugin or a middleware.
   List what it registers in the application before and after the removal. Test one
   normal and one refused request through what takes over.
4. If nothing uses it, remove it and every package that only it needs. If something
   does, or the removal breaks the install or the tests, keep it and go on with the
   upgrade.

Put the removals into their own draft, before the upgrades, also before a runtime
upgrade. List each removed package there with the reason. The tests must pass before and
after. When the tests cannot run yet, make them [work](tests.md) first.

Base every later draft on this one. Where another card names the base or the tests
draft, use this draft. Compare Audit results with the original baseline as before.

## Apply a plan row

Audit's plan for an npm, pnpm or Yarn project is one row per declared direct
dependency, plus a runtime row and the refresh, parent and override sets. Read
the rows in `digest.md` (`Actions in order`, `Commands and notes` and
`Left open`), their records in `dependencies.jsonl`, or with
`audit query deps --decision`, `audit query dep ID`, `audit query copy ID` and
`audit query residual` on the bundle. `inspect` and `coverage` show only the
candidate plan's actions; override, `replace` and usage-based rows exist only
in these rows. Composer and Python projects have no rows; their plan is in
`remediation.json` ([recommendation evidence](recommendations.md)).

Apply rows in their order, under [one plan for the stack](#keep-one-plan-for-the-stack).
Apply the runtime row (class `runtime-prerequisite`,
the plan's `runtime-upgrade` action) first, as [runtime lifecycle](runtimes.md)
says, and the rows in a row's `action.requires` before it. Before all of them,
[find out whether anything uses the packages](#find-out-whether-anything-uses-a-package):
removals come first.
Apply the members of
a joint row (`action.with`, flag `joint:#n`) together. Run a row's commands in
order from its `cwd`, relative to the repository root. When
`action.commands_more` is above zero, take the full command from `digest.md`
or from the member `package` records. A row that another row or a set clears
shows `in #n` in `digest.md`, and the row or set ID in `clears.via`. Use each
class this way:

- **`none` with `in #n`**: no action. Row n clears its copies. A `none` row
  without it leaves its copies open; read its `## Left open` line.
- **Owner rows** (`bump`, `major`, `parent-led`): run every command. With no
  command and an `Also edit` list (`action.edits`), move the row's own
  declaration to the target, edit each listed declaration so it admits what the
  row installs, then update the lock with the project's manager. For pnpm, set every
  listed declaration to the target, also when its range already admits it: otherwise
  the old copy stays. With `action.edits_more` the list was cut: find the other
  manifests that declare the package. A row without a command never means that there
  is nothing to do. The changed
  paths and the review unit include every declaring manifest the row edits.
- **Sets**: the override, refresh and parent sets (`set:<dir>:override`,
  `set:<dir>:refresh`, `set:<dir>:parent`; the parent set has class
  `parent-led`). Rows of class `override` or `refresh-in-range` name their set
  in `clears.via`. Apply the set row once and leave those rows' declarations
  unchanged. The override set writes the manager's override setting in the file
  where the installed version reads it, then refreshes the lock. Take the file
  and the key from the [manager's card](ecosystems/index.md) and follow
  [prove an override](#prove-an-override). Before you apply it, take out every
  package that an [upgrade or removal of its parent](#prove-an-override) clears. The
  rest applies without an owner
  decision, but an override can conceal an incompatible parent pin: its trial
  must exercise the callers of each dependent whose range it replaces and
  confirm clearance by recapture, as [strategy](strategy.md) says. The refresh set is project-wide and runs from
  the project root. Member `package` records repeat the set's commands per
  package; do not run them again.
- **`remove-unused`**: the usage scan found no reference, which is a hint.
  [Find out whether anything uses it](#find-out-whether-anything-uses-a-package),
  then run the remove command. If the record has the note `install_script_unknown`,
  first read `scripts` in the package's published `package.json`: a `preinstall`,
  `install` or `postinstall` script can do work that the project needs. If you find a use, or the removal breaks the
  install or tests, apply the record's `fallback` action instead (`digest.md`:
  "If a reference is found").
- **`replace`**: no release clears the copies.
  [Choose the replacement](substitution.md#choose-the-replacement).
- **After every command that changes versions**, with every manager, read the
  lockfile. The target must be there, and nothing else may have moved without a
  reason. A command that ends with exit 0 proves nothing. Set the
  [cooldown period](cooldown.md) for each command.
- **No command** (`command_reason`): `no_command_for_class` means the class
  has no command of its own (`none`, `replace`, the runtime row, a row a set
  clears); follow that class's bullet. For `template_not_implemented`,
  `template_unverified`, `opaque_declaration` or
  `command_conflicts_earlier_row`, read the reason and either apply the row's
  class and target by a targeted trial, or hold the row. The
  [manager's card](ecosystems/index.md) has the steps for some of these cases;
  without them, build the trial from the installed manager's own help.
  Never borrow another row's command, or a command for another manager or line.

An override is still the [exception](#prove-an-override). Unless stricter project instructions apply, override rows and sets and the
removal of a dependency that nothing in code, scripts, configuration or CI
references apply without an owner decision. A trial and review still check
each; an override's trial exercises the dependents' callers and recaptures, as
the Sets bullet says. Only the size of a refactor is a question for the owner,
in the PR's [overview](behavior.md#start-with-the-overview) (`major` rows and
`code_change.hint: likely` follow [migration](migration.md)). Ecosystem
specifics stay in the [manager's card](ecosystems/index.md), such as the
[Yarn steps](ecosystems/yarn.md#apply-and-verify-yarn-work).

## Prove an override

An override forces a version that the parent did not ask for. It is the exception:

1. Always upgrade the parent when a release of it brings in a safe version.
2. If nothing uses the parent, [remove it](#find-out-whether-anything-uses-a-package).
3. Force a version only when no release of the parent fixes it, or when that release
   cannot be used now, for example because it breaks the application or needs a newer
   runtime. Write down why, and what lets the forced version go away.
4. Check that the application really loads the forced package, for example with a trace
   of the loaded files. A parent can carry an old copy inside its own files, which no
   override changes. Then the finding is not fixed:
   [replace the parent](substitution.md).

Name each one in the PR under [Forced versions](behavior.md#start-with-the-overview).

If the row has a command, use its key. When you write the override yourself, use
the narrowest key that the manager allows. A successful install is no
proof. Check in the lockfile or, for a manager without one, in its resolved
dependency list that the affected version is gone and that every copy which was
not affected kept its version. Explain any that moved.

Find where the dependent uses the package, and show that your test runs that
code. If nothing in the application, its tests or its tools reaches it:

1. Check again whether the parent is needed at all.
2. If it is, run the dependent's code directly with the old and the new
   version. Ordinary cases must give the same result. Where practical, the
   advisory's attack must work on the old version only.
3. Say in the PR that the application does not reach this code, and name
   everything you replaced with a stand-in.

A passing suite that never runs the dependent's code is not evidence. If you
cannot run it at all, hold the row and report the override as not proven.

## Keep one plan for the stack

Keep one plan for the whole stack: the rows of the baseline capture, with the
major versions chosen in the
[upgrade strategy](strategy.md#choose-the-major-version-before-you-build-the-stack).
Use each layer's own capture to check what it cleared and to find what is new.

- **Same copy, another class or target:** keep the plan. Change it only if the
  row's trial fails, leaves a copy affected, or the capture shows a fact that
  the choice did not consider. Record both proposals and the reason.
- **A later small fix of the planned line** that
  [the comparison](behavior.md#compare-the-old-and-the-new-version) tells you to
  take: use that version as the target and record the reason.
- **A copy or advisory that the baseline did not have:** add it to the plan
  from the newest capture.
- **The planned target is now affected itself,** also when only its publisher says
  so: take the newest capture's target, or the publisher's fixed version.
- **After a runtime layer:** take the `dependent` rows from the capture on the
  new runtime, as step 2 of the [loop](#unattended-dependency-loop) says.
