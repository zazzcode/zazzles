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
  --publisher-advisories --scope all --remediation-facts --package-freshness --no-input
```

[Use the publishers' advisories](publisher-advisories.md#let-audit-look-first) that it finds. To an audit that you start in another
way, add `--publisher-advisories` when `./.zazzles/bin/audit run --help` shows it. For a Python or
Composer project, repeat the command with `--scope prod` and the folder `.zazzles/runs/audit-before-prod`.

Open `digest.md` in the output folder first: it has the verdict and what is left open. The
plan is `remediation-plan.json`, and [Apply a plan row](#apply-a-plan-row) says how to
ask for it. Then read `findings.json` for the advisories and `dependencies.jsonl` for
one package at a time. Keep the whole folder unchanged: it is the evidence from before
the repairs. After a change, run the same command on the new commit with a new folder, such
as `.zazzles/runs/audit-after-1`, and compare the two as step 5 of the loop says.

Then put the plan of this first audit into the project. The owner opens its page there, and a later
session goes on from it:

```sh
./.zazzles/bin/audit plan save --bundle .zazzles/runs/audit-before --target .
```

Run it in the checkout in which the owner started you, not in a worktree for a draft. It prints the path of
the page: tell it to the owner. Save the audit with `--scope all`, and never one of your
`audit-after` folders: the plan would change under your work. Only when you had to audit again before the
first repair, such as after a failed project or a missing lockfile, save that new audit: it takes the place of
the first one. If work on an earlier plan has begun, it carries the entries over that still fit, and lists the
others as `earlier`. Close no pull request because of that list: name it in the overview, and the owner decides.
[Resume safely](recovery.md#go-on-with-a-saved-plan) says which of them you change.
Keep these files out of your drafts. Advise the owner to put the folder into Git, because nobody can go on with the plan on
another computer without it. The owner decides.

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
   inspect, passing the repository so a Yarn project's committed settings are read. If `inventory` refuses the
   repository because it also has Python or Composer projects, use `coverage` for those. It does not read the npm, pnpm and
   Yarn projects, also when it ends with exit 0. For them, use the saved plan and `audit query runtime`, and write in the work record that
   their strict check was not possible. [Prove a fix](ecosystems/supervised-trials.md#prove-a-fix) with `audit compare` in all of them.
   Read the recommendation evidence at baseline intake, even with zero package findings.
   Record any gaps for the affected project and scope.
   Then [look up the publishers' own advisories](publisher-advisories.md) for every
   installed package.
   A missing project, unsupported source or failed detector is an open coverage gap.
2. Make the [tests work](tests.md) before the first upgrade. Then
   [remove what nothing uses](#find-out-whether-anything-uses-a-package), for every
   package manager. Then, for confirmed end of
   life, make the runtime upgrade the first implementation layer for the work that needs the new version. Use
   the Audit target by default and another supported line only for a recorded reason. Follow
   `runtime_layer.state`: `required` and `floor_only` ask for this layer, and for `unverified`
   measure the release first. Hold only `dependent` actions until the layer is verified.
   [One rule](stack.md#what-a-draft-stands-on) says what each draft stands on.
   After a runtime change, verify the upgrade
   and capture and read recommendation evidence before selecting the `dependent` actions.
   Then select and resolve the dependent package changes on the new runtime; independent
   actions proceed where you planned them. Use the [strategy](strategy.md) and
   [branch management](stack.md) guides for subsequent package choices and dependent layers.
   Take the steps, the planned pull requests and their order from Audit's plan, as
   [Apply a plan row](#apply-a-plan-row) says, including
   removals. For a change of library, or a removal that needs code
   changes, use the [replacement strategy](substitution.md).
   Check each target against its [publisher's advisories](publisher-advisories.md).
   Check every association against the grant. Prioritize production exposure, severity,
   prerequisites unlocked and shared fixes. Explain exceptions and reserve disjoint work
   for independent workers. Preserve original advisory IDs and track runtime evidence
   separately from signed package findings. Before implementing, plan the review units
   from the plan's `units`, Audit's runtime layer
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
its own ([what it stands on](stack.md#what-a-draft-stands-on)).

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
after, except for [known failures](tests.md#check-what-is-there). When the tests cannot run yet, make them [work](tests.md) first.

[One rule](stack.md#what-a-draft-stands-on) says what stands on this draft. Compare Audit results with the
original baseline as before.

## Apply a plan row

Audit's plan is `remediation-plan.json`, for every package manager. [Run Audit](#run-audit) saves it in the
project, in `.zazzles/plans/audit/` or the folder that `.zazzles/settings.yaml` names. The owner's page
`remediation-plan.html` beside it is drawn from the same file, so the owner finds each of your drafts there.
Never take the plan from the page, from `digest.md` or from another file. Ask for it from the project's root:

```sh
./.zazzles/bin/audit query plan
./.zazzles/bin/audit query plan --project FOLDER --unit ID
```

The first command lists each project, its planned pull requests in their order, and the packages that
stay open. The second gives one planned pull request with its steps, so read one at a time. In a worktree
for a draft, call the program by its full path, because Git does not copy it there, and add `--target` with the checkout that has the plan. Both refuse a plan that was
changed after it was saved. If they refuse, or a project has no order,
[see here](recommendations.md#when-there-is-no-plan-to-follow).
Each line is JSON and says in `kind` what it is:

| `kind` | What to read in it |
|---|---|
| `source` | `run` names the audit that the plan came from. `proven` is always `false` here: `audit plan save` proved the plan before it saved it |
| `project` | `plan_sha256` names this plan. `shape` is `fork` when Option A and Option B are two stacks to choose from. With any other shape there is nothing to choose: prepare every unit, and write no "Option B" and no "merge only one". `no_plan` says why there is no order |
| `unit` | One planned pull request: `id`, `parent` (the one that it [stands on](stack.md#what-a-draft-stands-on), in the project that `parent_project` names if there is one), `shared_with` (the other projects that the same runtime change is for), `place` (`common`, `option_a` or `option_b`; without a `fork`, `option_b` is the later part of the one plan) and its `steps` in order. `marks` are for the owner and change nothing in what you prepare |
| `runtime` | The new version of Node.js, Python or PHP for a unit of kind `runtime` |
| `step` | One change. `edits` has the file, the value and the release (`target`). `commands` are Audit's. `needs` are the steps without which it does not hold. `forced` is not `no` when it forces a version. `installed_after` says what must be there afterwards. `open` lists what Audit does not know, why, and where to look |
| `stays_open` | Affected packages that no step repairs, the reason and the `way` on |

`./.zazzles/bin/audit query schema remediation-plan` prints the schema with every field.

A step for a package that one of your removals took out is done. Leave it out, and name it in the draft.
If the owner closes the draft of that removal, the package is back, and so is its step.

A step's `source` names the record that it comes from. For npm, pnpm and Yarn that is
its row in `dependencies.jsonl`, and "the row" in these cards means it. It has the class,
notes, `alternatives` and `command_reason`. Read it with `audit query dep ID`, or all with
`audit query deps --decision`. A last line `{"more":n}` says that n lines are missing: ask again with a larger `--limit`. Both commands need `--bundle` with the folder of that audit. If it is gone, run Audit again for the
details, and keep the saved plan. Composer and Python projects have no rows:
`source` names an action in `remediation.json`, or for Python with flat requirements
a change of the project's `pin_set` in `findings.json`.

Take the projects in the order in which the query prints them, and a runtime that they share where [the rule](stack.md#what-a-draft-stands-on) puts it. A unit whose `parent` has no draft yet waits for that one. Make one draft for each unit, in their order, under [one plan for the stack](#keep-one-plan-for-the-stack).
Prepare every unit, also forced versions, runtimes and major upgrades: the owner decides by
merging or closing. [One rule](stack.md#what-a-draft-stands-on) says what each draft stands on. Before all of them,
[find out whether anything uses the packages](#find-out-whether-anything-uses-a-package):
removals come first. The unit `tests` never has steps: it is the place of the [working tests](tests.md).
For a unit of kind `runtime`, follow [runtime lifecycle](runtimes.md).

Apply the steps of a unit in their order, and steps that need each other together. Run a
step's commands in order from the project's folder (`dir`), relative to the repository
root. Run no command from `digest.md`: its sets move packages of several planned pull requests at once.

**When a step fails its trial** (the install, the build or the tests fail, or a copy stays affected):

1. Use the ways on that these cards have. [Change the callers](migration.md) that an upgrade breaks. Take
   [another class or target](#keep-one-plan-for-the-stack) and record both. For a removal, apply the row's
   `fallback`. After two different attempts, [call in a stronger model](recovery.md#call-in-a-stronger-model).
2. If it works only together with another draft, such as the new runtime, move it there, as
   [the rule](stack.md#what-a-draft-stands-on) says.
3. Only then hold it: take it out of its draft, and list it under "Not fixed, and why" with what failed.
   Hold with it only the steps that name it in `needs`, directly or through others, and with a runtime
   those whose `runtime.state` is `needed`. Go on with all others, and
   try those that stood above it again on their new base. Never offer a draft whose tests fail, except for [known failures](tests.md#check-what-is-there).

When a step's `open` has `command_covers_more`, do not run its row's command: it also moves versions that
belong to another step. Move only the versions in this step's `edits`, by a targeted trial, or hold the step.
Use each kind of step this way:

- **A package without a step** (row class `none`): another step clears its copies, or they stay open.
  The lines `stays_open` list the open ones with the reason and the `way` on. Try a way that is not `replace`
  as work without a unit, or list the package under "Not fixed, and why". A fix that is only too new to install gets
  [its own draft](cooldown.md#when-the-only-fix-is-younger). A project without an
  order has no such lines: [read them here](recommendations.md#when-there-is-no-plan-to-follow).
- **An edit with `removes` and `forces`,** in a step of any kind: delete that entry, also when the
  step has commands, because no command does it. Look for it where the installed version reads it, as the
  [manager's card](ecosystems/index.md) says. Then update the lock. The package itself stays.
- **A `change` step** (row class `bump`, `major` or `parent-led`): run every command. With no
  command, move the step's own
  declaration to the target, edit each other declaration in `edits` that has a `target` so it admits what the
  step installs, then update the lock with the project's manager. For pnpm, set every
  listed declaration to the target, also when its range already admits it: otherwise
  the old copy stays. When the step's `open` has `list_cut`, or its row has
  `action.edits_more`, the list was cut: find the other
  manifests that declare the package. A step without a command never means that there
  is nothing to do. The changed
  paths and the review unit include every declaring manifest the step edits.
- **A `refresh` step** (row class `refresh-in-range`, or `parent-led` in a set; its kind is `change`
  when it also removes an override): it moves only
  what is installed. Leave the declarations unchanged.
- **A forced version** (a step whose `forced` is not `no`; row class `override`): each has a
  draft of its own, and needs [new tests](tests.md#add-the-missing-tests). Run its commands. When `edits` also has the
  project's own declaration of the package, change both together.
  A forced version writes the manager's override setting in the file
  where the installed version reads it, then refreshes the lock. Take the file
  and the key from the [manager's card](ecosystems/index.md) and follow
  [prove an override](#prove-an-override). Before you apply it, take out every
  package that an [upgrade or removal of its parent](#prove-an-override) clears. The
  rest applies without an owner
  decision, but an override can conceal an incompatible parent pin: its trial
  must exercise the callers of each dependent whose range it replaces and
  confirm clearance by recapture, as [strategy](strategy.md) says.
- **A `remove` step** with a row (class `remove-unused`): the usage scan found no reference, which is a hint.
  [Find out whether anything uses it](#find-out-whether-anything-uses-a-package),
  then run the remove command. If the row has the note `install_script_unknown`,
  first read `scripts` in the package's published `package.json`: a `preinstall`,
  `install` or `postinstall` script can do work that the project needs. If you find a use, or the removal breaks the
  install or tests, apply the row's `fallback` action instead.
- **The `way` on, or the row's class, is `replace`**: no release clears the copies.
  [Choose the replacement](substitution.md#choose-the-replacement).
- **After every command that changes versions**, with every manager, read the
  lockfile. The target must be there, and nothing else may have moved without a
  reason. A command that ends with exit 0 proves nothing. Set the
  [cooldown period](cooldown.md) for each command.
- **No command:** a Composer or Python step never has one. Make its `edits` with the [manager's card](ecosystems/index.md),
  and steps that need each other in one command. For npm, pnpm and Yarn the row says why in `command_reason`: `no_command_for_class` means the class
  has no command of its own (`none`, `replace`, the runtime row, a row a set
  clears); follow that class's bullet. For `template_not_implemented`,
  `template_unverified`, `opaque_declaration` or
  `command_conflicts_earlier_row`, read the reason and either apply the row's
  class and target by a targeted trial, or hold the row. The
  [manager's card](ecosystems/index.md) has the steps for some of these cases;
  without them, build the trial from the installed manager's own help.
  Never borrow another row's command, or a command for another manager or line.

An override is still the [exception](#prove-an-override). Unless stricter project instructions apply, forced versions and the
removal of a dependency that nothing in code, scripts, configuration or CI
references apply without an owner decision. A trial and review still check
each; an override's trial exercises the dependents' callers and recaptures, as
the bullet on forced versions says. Only the size of a refactor is a question for the owner,
in the PR's [overview](behavior.md#start-with-the-overview) (`major` rows and
`code_change.hint: likely` follow [migration](migration.md)). Ecosystem
specifics stay in the [manager's card](ecosystems/index.md), such as the
[Yarn steps](ecosystems/yarn.md#apply-and-verify-yarn-work).

## Write down what became of each pull request

The owner follows your work on the page, so keep it true. `remediation-work.json` beside the plan has one
entry for each planned pull request that was begun. Write or change an entry each time something happens to it:
its draft opens, its tests or its review end, you hold it, or the owner merges or closes it. Then draw the page again:

```sh
./.zazzles/bin/audit plan draw
```

Only the lead writes this file, in the checkout that has the plan. An entry stands in `requests` of its project:

```json
{"dir": ".", "ecosystem": "npm", "requests": [
  {"unit": "option_b", "state": "open", "url": "https://github.com/OWNER/REPO/pull/12", "tests": "passed", "note": ""}]}
```

`dir`, `ecosystem` and `unit` are those of the plan. A unit with `shared_with` has one entry, in the project where the plan has the unit. Each time, set `read_at` to the time now in UTC, such as
`2027-01-01T12:00:00Z`, and read the states of your other pull requests from the host too. Change nothing else.

| `state` | When |
|---|---|
| `open` | The draft exists, and its tests or its review are not finished, or you hold it. For a held one, `note` begins with "Held:" and says why |
| `ready` | Its tests passed and its latest version passed the review. It stays a draft on the host: only the owner marks it ready there |
| `merged`, `closed` | The owner did it |
| `not_made` | There is no pull request. `note` says why in one line: what failed, "Held:" with the reason, or "Nothing to do:" with the reason. `url` is `not created yet` and `tests` is `not_run` |

- **`tests`** is `passed`, `failed` or `not_run`, for the latest version. It is `passed` too when only
  [known failures](tests.md#check-what-is-there) are left: `note` names them.
- **`note`** is one line of at most 500 characters for the owner. Use plain words and no secret.
- **One pull request for two planned ones:** give both entries the same `url`, `state` and `tests`.
- **Two pull requests for one planned one:** the entry has the last of them, and `note` names the others. It is `ready` or
  `merged` only when all of them are.
- **Drafts only as local branches:** leave the entry out. Name the branches in your final message,
  and say that the page does not show them.
- **Work that the plan does not have,** such as a removal that you found, has no entry. Name it in the overview.

If the command refuses, the page stays as it was. Correct the entry that the message names, and run it again.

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

Keep one plan for the whole stack: the one of the baseline capture, with the
major versions chosen in the
[upgrade strategy](strategy.md#choose-the-major-version-before-you-build-the-stack).
Where you choose another version than the step's `target`, the step keeps its unit, and its
draft names both versions and the reason.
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
- **After a runtime layer:** the units and their parents stay those of the baseline plan. From the
  capture on the new runtime, which step 2 of the [loop](#unattended-dependency-loop) asks for, take
  only the targets and edits of the `dependent` steps, and what is new, as the points above say.
