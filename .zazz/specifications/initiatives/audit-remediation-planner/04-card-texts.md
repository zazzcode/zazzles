# Audit remediation planner 04 — The proposed text of the Agent's cards

[Specification 04](04-agent-reads-the-record.md) · [Initiative](index.md) · 2026-12-31 · Written by the lead (model: Claude Opus 5.6)

**Approved by the owner on 2026-12-31 at `489cf3a9d`. Review passes 5 and 6 then changed 14 passages, marked "Changed after the first approval". The owner
approved these on 2027-01-01, and on the same day the five passages for the [plans folder](../scan-remediation/00-plans-folder.md).** The build has these texts word for word. This page replaces the proposal of 2026-12-29, which stands in the history of the branch.

## What the Agent does differently

| # | Today | With these texts | Passages |
|---:|---|---|---|
| 1 | Takes its order from `digest.md` for npm, pnpm and Yarn, and from `remediation.json` for Python and PHP | Asks `audit query plan`, for every package manager. It is the plan that the owner sees on the page | `dependencies.md` 1, 3, 4, 7 to 14; `recommendations.md` 2 to 5 |
| 2 | Applies all refreshes and all forced versions of a project as one set each | One draft for each planned pull request, so each forced version has its own | `dependencies.md` 8, 10, 13; `strategy.md` 2, 3; `pnpm.md` 1 |
| 3 | The end-of-life runtime comes first. Independent work stands beside it | The updates come first, then the runtime, and on it only what needs it, as the owner decided on 2026-12-29 | `stack.md` 5 and the passages that point to it; `python.md` 1 to 3; `SKILL.md` 3; `substitution.md` 1 |
| 4 | Seven cards say what a draft stands on, each in its own words | One section says it: a draft stands on the draft of its `parent`. Eight short rules cover what the plan cannot know | `stack.md` 5 |
| 5 | Writes new tests for each package that changes | New tests only for a forced version and where application code changes, as the owner decided on 2026-12-29. Else the tests that exist run before and after | `tests.md` 3 |
| 6 | Says nothing on a plan that is missing, changed or old | One table with the next step for each case. None waits for a person | `recommendations.md` 7 |
| 7 | Does not raise a runtime whose support ends soon when its own state says `none` | Follows the plan, which does | `runtimes.md` 4 |
| 8 | Proves a Python or PHP fix only on top of the runtime upgrade | Also proves one below it, on its own draft | `supervised-trials.md` 1 |

**What stays word for word:** the Agent prepares everything without asking and never merges, closes or marks a pull request ready. Forced versions and
removals need no word of the owner. How an override is proven, the look at a higher major version, the cooldown period, reviews and limits stay too.

## How to read it

Each passage shows the text of today, copied from the card at `fb9db22e3`, then the proposed text, then why. Everything else in the cards stays.
52 passages in 12 cards, and one in the [start page](#the-start-page). **Read [`stack.md` 5](#stackmd-5-what-a-draft-stands-on-the-one-rule) and [`dependencies.md` 7](#dependenciesmd-7-where-the-plan-is) first.** The others mostly follow from them.

## What changed after the approval

| Passage | Change |
|---|---|
| [`SKILL.md` 3](#skillmd-3-the-order-of-a-run) | With a plan, the updates come before the runtime |
| [`dependencies.md` 7](#dependenciesmd-7-where-the-plan-is) | A second part of one plan is no choice between two options. For flat Python requirements the change stands in `findings.json` |
| [`dependencies.md` 8](#dependenciesmd-8-the-order-and-a-step-that-fails) | What needs a held runtime is held with it |
| [`dependencies.md` 9](#dependenciesmd-9-packages-without-a-step-and-changed-declarations) | What to do with a way on that is no replacement |
| [`recommendations.md` 7](#recommendationsmd-7-new-section-before-check-the-evaluated-runtime) | A next step for a wrong call, and for pins without groups |
| [`stack.md` 4](#stackmd-4-independent-migrations) | The plan has decided the order for its units, also when they change the same lockfile |
| [`stack.md` 5](#stackmd-5-what-a-draft-stands-on-the-one-rule) | **The main one.** What needs a held runtime is held with it, and no longer moves onto the old runtime. Clear places for the removals when the test tool moves with the runtime, for projects that share a runtime, and for the full list of Python. What stands on the removals |
| [`stack.md` 8](#stackmd-8-integrate-drafts-that-change-one-lockfile) | What to do when two drafts change the same lockfile |
| [`tests.md` 2](#testsmd-2-deliver-the-tests) | What the first draft has |
| [`tests.md` 3](#testsmd-3-which-changes-get-new-tests) | New tests go into the draft of the change that needs them, as the page shows |
| [`python.md` 2](#pythonmd-2-the-place-of-the-full-lists) | It points to the one rule |
| [`python.md` 3](#pythonmd-3-audit-after-the-new-python) | With a plan, the updates come before the new Python |
| [`substitution.md` 1](#substitutionmd-1-a-replacement-and-the-runtime) | It waits for a new runtime only when it needs it |
| [`SKILL.md` 4](#skillmd-4-save-the-plan), [`dependencies.md` 16](#dependenciesmd-16-save-the-plan-of-the-first-audit) | **New, for the plans folder.** The Agent saves the plan of its first audit in the project |
| [`dependencies.md` 7](#dependenciesmd-7-where-the-plan-is), [`recommendations.md` 7](#recommendationsmd-7-new-section-before-check-the-evaluated-runtime), [`stack.md` 1](#stackmd-1-the-unit-table) | **Changed again, for the plans folder.** The Agent asks for the plan without the folder of the run, and the table has the errors of that question |
| [`supervised-trials.md` 1](#supervised-trialsmd-1-a-fix-below-the-runtime) | **New.** How a Python or PHP fix is proven when the runtime stands on the updates. Without it the Agent would report such fixes as undecided |
| [`dependencies.md` 16](#dependenciesmd-16-save-the-plan-of-the-first-audit), [`recommendations.md` 7](#recommendationsmd-7-new-section-before-check-the-evaluated-runtime), [`supervised-trials.md` 1](#supervised-trialsmd-1-a-fix-below-the-runtime), [the start page](#the-start-page) | **After the first review, approved on 2027-01-01.** Save a repeated first audit too, take a changed plan from Git, `full_stack` can say `unverified`, and the start page follows the plan |
| [Changes after the trial and review pass 2](#changes-after-the-trial-and-review-pass-2) | **After the trial and the second review, 2027-01-01, not yet seen by the owner.** Thirteen short corrections |

| Card, under `agent/assets/remediate/` | Passages |
|---|---:|
| [`SKILL.md`](#skillmd) | 4 |
| [`references/dependencies.md`](#referencesdependenciesmd) | 16 |
| [`references/recommendations.md`](#referencesrecommendationsmd) | 7 |
| [`references/stack.md`](#referencesstackmd) | 8 |
| [`references/runtimes.md`](#referencesruntimesmd) | 4 |
| [`references/tests.md`](#referencestestsmd) | 3 |
| [`references/strategy.md`](#referencesstrategymd) | 3 |
| [`references/migration.md`](#referencesmigrationmd) | 1 |
| [`references/ecosystems/pnpm.md`](#referencesecosystemspnpmmd) | 1 |
| [`references/ecosystems/python.md`](#referencesecosystemspythonmd) | 3 |
| [`references/substitution.md`](#referencessubstitutionmd) | 1 |
| [`references/ecosystems/supervised-trials.md`](#referencesecosystemssupervised-trialsmd) | 1 |

## `SKILL.md`

### SKILL.md 1: The index

**Today:**

````text
| Applying Audit's plan rows: commands, sets, `none` rows, rows with no command, unused removal | [Apply a plan row](references/dependencies.md#apply-a-plan-row) |
````

**Proposed:**

````text
| Applying Audit's plan: its steps, planned pull requests and their order, commands, steps with no command, forced versions, unused removal | [Apply a plan row](references/dependencies.md#apply-a-plan-row) |
````

**Why:** The index names what the card has now.

### SKILL.md 2: The runtime

**Today:**

````text
`audit query runtime` and Audit's runtime layer, verify target pins and make a
required end-of-life upgrade the first implementation layer.
````

**Proposed:**

````text
`audit query runtime` and Audit's runtime layer, verify target pins and plan a
required end-of-life upgrade. [One rule](references/stack.md#what-a-draft-stands-on) says what its draft stands on.
````

**Why:** The plan puts the updates that do not need the new runtime below it.

### SKILL.md 3: The order of a run

**Changed after the first approval, and approved on 2027-01-01.**

**Today:**

````text
6. Upgrade an [end-of-life runtime](references/runtimes.md). Upgrades that do not depend on
   it need not wait.

````

**Proposed:**

````text
6. Upgrade an [end-of-life runtime](references/runtimes.md). Upgrades that do not depend on
   it need not wait: with a plan they come first, and the runtime stands on them.

````

**Why:** The Agent reads this list first, and it has to agree with the plan.

### SKILL.md 4: Save the plan

**New for the plans folder ([00a](../scan-remediation/00-plans-folder.md)), and approved on 2027-01-01.** The approved text has one more sentence, on work that has begun. It
points to a section that [04b-2](04b-plan-and-work-files.md#slices) adds, so it comes with that slice.

**Today:**

````text
   command there, and keep its output folder.
````

**Proposed:**

````text
   command there, keep its output folder, and save its plan in the project.
````

**Why:** The Agent reads this list first.

## `references/dependencies.md`

### dependencies.md 1: Run Audit

**Today:**

````text
Open `digest.md` in the output folder first: it has the verdict, the actions in order and
what is left open. Then read `findings.json` for the advisories and `dependencies.jsonl` for
one package at a time. Keep the whole folder unchanged: it is the evidence from before
````

**Proposed:**

````text
Open `digest.md` in the output folder first: it has the verdict and what is left open. The
plan is `remediation-plan.json`, and [Apply a plan row](#apply-a-plan-row) says how to
ask for it. Then read `findings.json` for the advisories and `dependencies.jsonl` for
one package at a time. Keep the whole folder unchanged: it is the evidence from before
````

**Why:** `digest.md` is no longer the source of the order.

### dependencies.md 2: The loop: the runtime

**Today:**

````text
   package manager. Then, for confirmed end of
   life, make the runtime upgrade the first implementation layer for affected work. Use
   the Audit target by default and the fallback only for a recorded reason. Follow
   `runtime_layer.state`: put the `runtime` layer first for `required` or
   `floor_only`, and measure the release first for `unverified`. Stack
   only `dependent` actions on that layer and hold them until it is verified. Plan
   `independent` actions on the base revision, or on the last of the
   [tests and removals drafts](stack.md#choose-review-units) when there is one.
````

**Proposed:**

````text
   package manager. Then, for confirmed end of
   life, make the runtime upgrade the first implementation layer for the work that needs the new version. Use
   the Audit target by default and the fallback only for a recorded reason. Follow
   `runtime_layer.state`: `required` and `floor_only` ask for this layer, and for `unverified`
   measure the release first. Hold only `dependent` actions until the layer is verified.
   [One rule](stack.md#what-a-draft-stands-on) says what each draft stands on.
````

**Why:** The card says what to do. The place stands in one section.

### dependencies.md 3: The loop: the steps

**Today:**

````text
   Apply Audit's plan rows as [Apply a plan row](#apply-a-plan-row) says, including
   `remove-unused` rows. For a change of library, or a removal that needs code
````

**Proposed:**

````text
   Take the steps, the planned pull requests and their order from Audit's plan, as
   [Apply a plan row](#apply-a-plan-row) says, including
   removals. For a change of library, or a removal that needs code
````

**Why:** The loop names the plan.

### dependencies.md 4: The loop: the review units

**Today:**

````text
   separately from signed package findings. Before implementing, plan the review units
   and their parents from Audit's runtime layer, `dependent` and `independent` actions
   and `relations`, and record the unit table described in
````

**Proposed:**

````text
   separately from signed package findings. Before implementing, plan the review units
   from the plan's `units`, Audit's runtime layer
   and `relations`, and record the unit table described in
````

**Why:** The planned pull requests are in the plan.

### dependencies.md 5: A package from Git

**Today:**

````text
now. Newer code is an upgrade and gets the checks of an upgrade. The pin gets a draft of
its own, after the tests and the removals.
````

**Proposed:**

````text
now. Newer code is an upgrade and gets the checks of an upgrade. The pin gets a draft of
its own ([what it stands on](stack.md#what-a-draft-stands-on)).
````

**Why:** The place stands in one section.

### dependencies.md 6: What stands on the removals

**Today:**

````text
Base every later draft on this one. Where another card names the base or the tests
draft, use this draft. Compare Audit results with the original baseline as before.
````

**Proposed:**

````text
[One rule](stack.md#what-a-draft-stands-on) says what stands on this draft. Compare Audit results with the
original baseline as before.
````

**Why:** The same.

### dependencies.md 7: Where the plan is

**Changed for the plans folder ([00a](../scan-remediation/00-plans-folder.md)), and approved on 2027-01-01.**

**Changed after the first approval, and approved on 2027-01-01.**

**Today:**

````text
Audit's plan for an npm, pnpm or Yarn project is one row per declared direct
dependency, plus a runtime row and the refresh, parent and override sets. Read
the rows in `digest.md` (`Actions in order`, `Commands and notes` and
`Left open`), their records in `dependencies.jsonl`, or with
`audit query deps --decision`, `audit query dep ID`, `audit query copy ID` and
`audit query residual` on the bundle. `inspect` and `coverage` show only the
candidate plan's actions; override, `replace` and usage-based rows exist only
in these rows. Composer and Python projects have no rows; their plan is in
`remediation.json` ([recommendation evidence](recommendations.md)).
````

**Proposed:**

````text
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
| `unit` | One planned pull request: `id`, `parent` (the one that it [stands on](stack.md#what-a-draft-stands-on)), `place` (`common`, `option_a` or `option_b`; without a `fork`, `option_b` is the later part of the one plan) and its `steps` in order. `marks` are for the owner and change nothing in what you prepare |
| `runtime` | The new version of Node.js, Python or PHP for a unit of kind `runtime` |
| `step` | One change. `edits` has the file, the value and the release (`target`). `commands` are Audit's. `needs` are the steps without which it does not hold. `forced` is not `no` when it forces a version. `installed_after` says what must be there afterwards. `open` lists what Audit does not know, why, and where to look |
| `stays_open` | Affected packages that no step repairs, the reason and the `way` on |

`./.zazzles/bin/audit query schema remediation-plan` prints the schema with every field.

A step's `source` names the record that it comes from. For npm, pnpm and Yarn that is
its row in `dependencies.jsonl`, and "the row" in these cards means it. It has the class,
notes, `alternatives` and `command_reason`. Read it with `audit query dep ID`, or all with
`audit query deps --decision`. These two need `--bundle` with the folder of that audit. If it is gone, run Audit again for the
details, and keep the saved plan. Composer and Python projects have no rows:
`source` names an action in `remediation.json`, or for Python with flat requirements
a change of the project's `pin_set` in `findings.json`.
````

**Why:** One plan for every package manager, the one that the owner sees. The tool gives one pull request at a time: about 1 KB for a major upgrade, where the file of juice-shop has 121 KB.

### dependencies.md 8: The order, and a step that fails

**Changed after the first approval, and approved on 2027-01-01.**

**Today:**

````text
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
````

**Proposed:**

````text
Take the projects in the order in which the query prints them, and a runtime that they share where [the rule](stack.md#what-a-draft-stands-on) puts it. Make one draft for each unit, in their order, under [one plan for the stack](#keep-one-plan-for-the-stack).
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
   try those that stood above it again on their new base. Never offer a draft whose tests fail.

When a step's `open` has `command_covers_more`, do not run its row's command: it also moves versions that
belong to another step. Move only the versions in this step's `edits`, by a targeted trial, or hold the step.
Use each kind of step this way:
````

**Why:** The owner decided on 2026-12-29 that work never waits for a decision, and that only a tested pull request is offered. A failure holds only what needs it.

### dependencies.md 9: Packages without a step, and changed declarations

**Changed after the first approval, and approved on 2027-01-01.**

**Today:**

````text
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
````

**Proposed:**

````text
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
````

**Why:** `none` rows are no steps. What a changed declaration asks stays.

### dependencies.md 10: Refreshes and forced versions

**Today:**

````text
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
````

**Proposed:**

````text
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
````

**Why:** Each forced version has a pull request of its own, as the page shows since 2026-12-29. How to prove one stays word for word.

### dependencies.md 11: Removals

**Today:**

````text
- **`remove-unused`**: the usage scan found no reference, which is a hint.
  [Find out whether anything uses it](#find-out-whether-anything-uses-a-package),
  then run the remove command. If the record has the note `install_script_unknown`,
  first read `scripts` in the package's published `package.json`: a `preinstall`,
  `install` or `postinstall` script can do work that the project needs. If you find a use, or the removal breaks the
  install or tests, apply the record's `fallback` action instead (`digest.md`:
  "If a reference is found").
````

**Proposed:**

````text
- **A `remove` step** with a row (class `remove-unused`): the usage scan found no reference, which is a hint.
  [Find out whether anything uses it](#find-out-whether-anything-uses-a-package),
  then run the remove command. If the row has the note `install_script_unknown`,
  first read `scripts` in the package's published `package.json`: a `preinstall`,
  `install` or `postinstall` script can do work that the project needs. If you find a use, or the removal breaks the
  install or tests, apply the row's `fallback` action instead.
````

**Why:** The same rule with the word of the plan.

### dependencies.md 12: No release clears it

**Today:**

````text
- **`replace`**: no release clears the copies.
  [Choose the replacement](substitution.md#choose-the-replacement).
````

**Proposed:**

````text
- **The `way` on, or the row's class, is `replace`**: no release clears the copies.
  [Choose the replacement](substitution.md#choose-the-replacement).
````

**Why:** The plan has no step for it and names the way on.

### dependencies.md 13: What needs no decision of the owner

**Today:**

````text
An override is still the [exception](#prove-an-override). Unless stricter project instructions apply, override rows and sets and the
removal of a dependency that nothing in code, scripts, configuration or CI
references apply without an owner decision. A trial and review still check
each; an override's trial exercises the dependents' callers and recaptures, as
the Sets bullet says. Only the size of a refactor is a question for the owner,
````

**Proposed:**

````text
An override is still the [exception](#prove-an-override). Unless stricter project instructions apply, forced versions and the
removal of a dependency that nothing in code, scripts, configuration or CI
references apply without an owner decision. A trial and review still check
each; an override's trial exercises the dependents' callers and recaptures, as
the bullet on forced versions says. Only the size of a refactor is a question for the owner,
````

**Why:** Nobody applies a set any more. The rule does not change.

### dependencies.md 14: Which plan

**Today:**

````text
Keep one plan for the whole stack: the rows of the baseline capture, with the
major versions chosen in the
[upgrade strategy](strategy.md#choose-the-major-version-before-you-build-the-stack).
Use each layer's own capture to check what it cleared and to find what is new.
````

**Proposed:**

````text
Keep one plan for the whole stack: the one of the baseline capture, with the
major versions chosen in the
[upgrade strategy](strategy.md#choose-the-major-version-before-you-build-the-stack).
Where you choose another version than the step's `target`, the step keeps its unit, and its
draft names both versions and the reason.
Use each layer's own capture to check what it cleared and to find what is new.
````

**Why:** The owner can see where a draft differs from the page.

### dependencies.md 15: After a runtime layer

**Today:**

````text
- **After a runtime layer:** take the `dependent` rows from the capture on the
  new runtime, as step 2 of the [loop](#unattended-dependency-loop) says.
````

**Proposed:**

````text
- **After a runtime layer:** the units and their parents stay those of the baseline plan. From the
  capture on the new runtime, which step 2 of the [loop](#unattended-dependency-loop) asks for, take
  only the targets and edits of the `dependent` steps, and what is new, as the points above say.
````

**Why:** The plan of a capture on the new runtime can have other units. The first plan keeps the places.

### dependencies.md 16: Save the plan of the first audit

**New for the plans folder ([00a](../scan-remediation/00-plans-folder.md)), and approved on 2027-01-01.** It stands in "Run Audit", after the paragraph on `audit-after-1`.

**Proposed:**

`````text
Then put the plan of this first audit into the project. The owner opens its page there, and a later
session goes on from it:

```sh
./.zazzles/bin/audit plan save --bundle .zazzles/runs/audit-before --target .
```

Run it in the checkout in which the owner started you, not in a worktree for a draft. It prints the path of
the page: tell it to the owner. Save the audit with `--scope all`, and never one of your
`audit-after` folders: the plan would change under your work. Only when you had to audit again before the
first repair, such as after a failed project or a missing lockfile, save that new audit: it takes the place of
the first one. If it says that the new plan is
`remediation-plan.next.json`, work on an earlier plan has begun: go on with that earlier plan.
Keep these files out of your drafts. The owner decides whether they go into Git.
`````

**Why:** The plan, its page and the progress need one place that a later session and the owner find.

## `references/recommendations.md`

### recommendations.md 1: What to keep

**Today:**

````text
- Keep `findings.json`, `remediation.json`, `digest.md` and `raw/` in private
````

**Proposed:**

````text
- Keep `findings.json`, `remediation.json`, `remediation-plan.json`, `digest.md` and `raw/` in private
````

**Why:** The plan belongs to the evidence.

### recommendations.md 2: Read the plan

**Today:**

````text
Read the actual plan in `digest.md` and bound `remediation.json` for the
projects not held. Trace the controller, ordered actions, target releases and
````

**Proposed:**

````text
Read the plan of each project not held with [`audit query plan`](dependencies.md#apply-a-plan-row),
and the details of a step in its row or in
the bound `remediation.json`. Trace the controller, ordered actions, target releases and
````

**Why:** One source for the plan.

### recommendations.md 3: Apply the steps

**Today:**

````text
locks and installs. Apply the digest rows as
````

**Proposed:**

````text
locks and installs. Apply the plan's steps as
````

**Why:** The same.

### recommendations.md 4: Single pins

**Today:**

````text
A project with no controller to recommend from, such as flat Python requirements, has an
empty `recommendations` list and no plan. Its row then carries `groups` from the companion:
````

**Proposed:**

````text
A Python project with flat requirements gets a plan when Audit finds one set of versions that fits together.
When it does not, its plan has no order (`pins_without_order`). Its row then can carry `groups` from the companion:
````

**Why:** Since slice 13 most of these projects have a plan. The old sentence says that none has one.

### recommendations.md 5: Composer and Python

**Today:**

````text
Composer and Python projects have no dependency records or digest decision set, so
`remediation.json` is the plan source. A package with an `unknown` assessment, such as
````

**Proposed:**

````text
Composer and Python projects have no dependency records or digest decision set. Their plan is
in `remediation-plan.json` too. A package with an `unknown` assessment, such as
````

**Why:** The plan covers these projects too.

### recommendations.md 6: Dependent and independent

**Today:**

````text
- Keep each recommendation's `eligibility` and `runtime_option`, and the plan's
  `conflicts` and `excluded`, as Audit wrote them. Read each action's `basis`,
  `prerequisite` and `prerequisite_reason`.
- Intake adds each action's `layer`. The `runtime-upgrade` action is `runtime`
  and comes first. An action with a `prerequisite`, including a `basis: projected`
  Python action, is `dependent`: it holds until the runtime layer is verified and
  is never eligible now. Every other action is `independent` and is planned on
  the base revision, or on the last of the [tests and removals drafts](stack.md#choose-review-units)
  when there is one. `plan_prerequisite_invalid` marks a plan intake could not
  read, so every non-runtime action is `dependent`.
````

**Proposed:**

````text
- Keep each recommendation's `eligibility` and `runtime_option`, and the
  `conflicts` and `excluded` of `candidates[].plan` in `remediation.json`, as Audit wrote them.
  Read each action's `basis`, `prerequisite` and `prerequisite_reason` there. They are evidence and give no order.
- The plan has no field `layer`. A step is `dependent` when its unit stands on a unit of kind
  `runtime`, directly or through others: it holds until the runtime layer is verified and
  is never eligible now. Every other step is `independent`.
  `plan_prerequisite_invalid` marks saved evidence that intake could not
  read: then every step is `dependent`.
- A step whose `runtime.state` is `not_verified` stays in its unit. Try it on today's runtime.
  When it needs the newer one, [move it](stack.md#what-a-draft-stands-on).
````

**Why:** `layer` leaves the output. Other cards use the two words, so they keep a meaning.

### recommendations.md 7: New section, before "Check the evaluated runtime"

**Changed for the plans folder ([00a](../scan-remediation/00-plans-folder.md)), and approved on 2027-01-01.**

**Changed after the first approval, and approved on 2027-01-01.**

**Today:**

````text
### Check the evaluated runtime
````

**Proposed:**

````text
### When there is no plan to follow

| What `audit query plan` says | Next step |
|---|---|
| `plan_absent` | The plan is not there. If the plans folder still has a `remediation-work.json` with entries, take `remediation-plan.json` from Git, or run `audit plan save` again with the audit that it came from. If you have neither, tell the owner. Without entries, [run Audit](dependencies.md#run-audit) and save its plan |
| `plan_not_usable` | `message` says what is wrong. If the plan was changed, take it from Git, or run `audit plan save` again with the audit that it came from: both keep the work file. If the work file has a mistake, correct it. Never delete it |
| `plans_folder` | The folder in the settings cannot be used. Add `--plans .zazzles/plans/audit` to each `audit plan` and `audit query plan`, and tell the owner |
| `audit plan save` says "not proven" | Run `./.zazzles/bin/audit report --out DIR` once, which writes the plan again, and save again. If it still refuses, [run Audit](dependencies.md#run-audit) into a new folder and save that one |
| `audit plan save` says that no project has an order | Ask `./.zazzles/bin/audit query plan --bundle DIR`: `no_plan` of each project has the reason, and the rows below the next step |
| `missing` | The audit folder has no saved evidence. [Run Audit](dependencies.md#run-audit) into a new folder and save that plan |
| `no_plan`: `nothing_affected` | No package to upgrade |
| `unknown_project`, `unknown_unit` or `usage` | Your call is wrong. The list has the folders and the IDs |
| `no_plan`: `pins_without_order` | Use the `groups`, as above. Without them, take `fix.target` of each package in `findings.json` as the proposed target for its pin, and go on with the same five points |
| `no_plan`: `no_step_found` or `evidence_incomplete` | Packages are affected and no step repairs them. Read them as below |
| `no_plan`: `plan_not_placed` or `digest_unbalanced` | Hold the package upgrades of this project, and name it with `look` under "Not fixed, and why". Build no order from other files |
| `no_plan`: another reason | Follow `recovery` |

In every row, go on with the tests, the removal of unused packages, the runtime and the other projects.

**Affected packages without a step:** for npm, pnpm and Yarn, `audit query residual` lists them with the
reason. For Composer and Python, read `fix.target` and `fix.unresolved` in `findings.json`. For a package that no
release repairs, [choose the replacement](substitution.md#choose-the-replacement), or list it under "Not fixed, and
why" when that card says not to start.

### Check the evaluated runtime
````

**Why:** One answer for each state, and none of them waits for a person.

## `references/stack.md`

### stack.md 1: The unit table

**Changed for the plans folder ([00a](../scan-remediation/00-plans-folder.md)), and approved on 2027-01-01.**

**Today:**

````text
what is done, also the commit of step 0, so that another session can go on. Repeat each unit's row in its draft PR body. Estimate from Audit's runtime layer, `dependent` and
`independent` actions, `relations` and the caller inventory. Aim for under
50 counted files per unit where the prerequisites allow.
````

**Proposed:**

````text
what is done, also the commit of step 0, so that another session can go on. For upgrades, begin the
table with [the plan's units](dependencies.md#apply-a-plan-row), one row for each: its project (`dir`, and the
ecosystem where one folder has two), its ID, its parent, its steps, and the audit that the plan came from.
Repeat each unit's row in its draft PR body. You may split a unit that is
too large: each part names the unit. Estimate from the steps, `relations` and the caller inventory. Aim for under
50 counted files per unit where the prerequisites allow.
````

**Why:** The owner finds each draft on the page by its project and its ID, and a later run can match them.

### stack.md 2: The tests draft and the removals

**Today:**

````text
  are more than a few files or when sibling drafts follow. That draft is then
  the base for the runtime layer and the `independent` actions.
- Put the [removal of unused packages](dependencies.md#find-out-whether-anything-uses-a-package)
  into its own draft after the tests and before the upgrades. When there is one, it takes
  the place of the tests draft as the base for the drafts below.
````

**Proposed:**

````text
  are more than a few files or when sibling drafts follow.
- Put the [removal of unused packages](dependencies.md#find-out-whether-anything-uses-a-package)
  into its own draft. [The rule below](#what-a-draft-stands-on) says what stands on both.
````

**Why:** The next section says it for both.

### stack.md 3: An end-of-life release

**Today:**

````text
- For an [end-of-life release](runtimes.md), upgrade the runtime before the
  packages. Use the Audit target by default and the fallback only for a
  recorded reason.
  Include only the dependency and caller changes required to make that
  layer testable. Stack only Audit's `dependent` actions on it and branch
  `independent` actions from the last of the tests and removals drafts, or from
  the base when there is none. If the test tool had to
  move together with the runtime, that layer is the tests draft and carries
  both kinds. If the target requires an atomic
````

**Proposed:**

````text
- For an [end-of-life release](runtimes.md), upgrade the runtime before the
  packages that need it. Use the Audit target by default and the fallback only for a
  recorded reason.
  Include only the dependency and caller changes required to make that
  layer testable. If the test tool had to
  move together with the runtime, that layer is the tests draft. If the target requires an atomic
````

**Why:** What to do stays. What stands on it is in the rule.

### stack.md 4: Independent migrations

**Changed after the first approval, and approved on 2027-01-01.**

**Today:**

````text
- Branch independent migrations from the compatible layer in parallel when
  they can be integrated in either order. Prefer sequential layers for shared
````

**Proposed:**

````text
- Split independent migrations into parallel drafts where
  [the rule below](#what-a-draft-stands-on) allows it. The plan has decided it for its
  units, also when they change the same lock. For other work, prefer sequential layers for shared
````

**Why:** The plan already gives each major upgrade its own draft.

### stack.md 5: What a draft stands on (the one rule)

**Changed after the first approval, and approved on 2027-01-01.**

**Today:**

````text
## Size review units
````

**Proposed:**

````text
### What a draft stands on

The plan says it: **a draft stands on the draft of its unit's `parent`.** Below the first one is the commit of
step 0, or the one with a first lockfile. This section adds only what the plan cannot know. Decide it in the
trial, before you publish.

- **A unit without a draft,** because there was nothing to do or it is held: what stood on it stands on its `parent`.
  What needs a held unit is held with it. For a held runtime, that is each step whose `runtime.state` is `needed`.
- **Removals that you found** go into the unit `removals`. If the plan has none, their draft comes right after the tests, and
  what stood on the tests stands on it.
- **A change that also needs another draft** stands on that one, such as an update that runs only on the new
  runtime. If only some steps of a unit need it, give those a draft of their own there. Everything that they need
  must still be below them: move that too.
- **Two drafts that need each other** become one, in the place of the lower one. Its PR names both units. An example is a
  test tool that has to move together with the runtime. Then the removals come below that draft, where the old tool
  still tests them, and what stood on the removals stands on that draft. If no test runs on the old runtime, the
  removals come right after it, and the updates on them.
- **Projects that take their runtime from one file** and move to the same version share one runtime draft. The tests of
  the second project stand on the common updates of the first, and the runtime stands on those of the last. If they move
  to different versions, there are two runtime drafts, the higher version on the lower one.
- **Work without a unit,** such as a [replaced library](substitution.md#choose-the-replacement), a pin to a commit or a
  runtime that the plan does not name, stands on the last of the tests and removals drafts, or on the draft
  whose change it needs.
- **The [full list](ecosystems/python.md#write-down-the-full-installed-list) of a Python project** stands on the last
  draft of that project.
- **Nothing stands on a draft that may not be merged as it is:** a [young release](cooldown.md#when-the-only-fix-is-younger),
  or one of two [options](#compare-mutually-exclusive-options), except the drafts of that option. What needs it waits.

Code Scan drafts, the integration branch, the installation and the prepared text have their place in their own cards.

## Size review units
````

**Why:** One place says it, and the other cards point here. In the new plans the runtime stands right on the updates, so the rule needs no list of special cases.

### stack.md 6: Changes that work on both runtimes

**Today:**

````text
- Stack a runtime prerequisite first and put only dependent changes on it,
  unless it also carries the [working tests](tests.md).
  Land dual-runtime caller changes that stand on the original base as a
  preceding slice when that makes the runtime layer smaller.
````

**Proposed:**

````text
- Land dual-runtime caller changes that also work on the old runtime as a
  preceding slice, a first part of the runtime draft, when that makes the runtime layer smaller.
````

**Why:** What stands on the runtime is in the rule.

### stack.md 7: Two options of the plan

**Today:**

````text
When two solutions have meaningful tradeoffs, create sibling branches from
the same parent commit. Test and audit each independently.
````

**Proposed:**

````text
When two solutions have meaningful tradeoffs, create sibling branches from
the same parent commit. When the plan's `shape` is `fork`, its Option A and Option B are two such
solutions, and [the rule on drafts](#what-a-draft-stands-on) holds for their units. Test and audit each independently.
````

**Why:** The two options of the plan follow the rule that the card has today.

### stack.md 8: Integrate drafts that change one lockfile

**Changed after the first approval, and approved on 2027-01-01.**

**Today:**

````text
- Some stand beside it: merge them all into a new local branch and run the checks there.

````

**Proposed:**

````text
- Some stand beside it: merge them all into a new local branch and run the checks there.
  When two change the same lockfile, keep the one on the branch and apply the steps of the other draft again.

````

**Why:** Each forced version has its own draft now, so many can change one lockfile.

## `references/runtimes.md`

### runtimes.md 1: The state `required`

**Today:**

````text
| `required` | Upgrade to the Audit target first. |
````

**Proposed:**

````text
| `required` | Upgrade to the Audit target. |
````

**Why:** Updates that do not need the new runtime stand below it.

### runtimes.md 2: The state `none`

**Today:**

````text
using the sections below. Plan package work on the base. |
````

**Proposed:**

````text
using the sections below. |
````

**Why:** The plan says where the package work stands.

### runtimes.md 3: Carry out the upgrade

**Today:**

````text
  matrices and documentation. Make the runtime upgrade the first implementation
  layer for affected work, after the [tests work](tests.md). Stack only Audit's
  `dependent` actions on it and plan `independent` actions on the base, or on the
  last of the [tests and removals drafts](stack.md#choose-review-units) when there is one. Include
````

**Proposed:**

````text
  matrices and documentation. Make the runtime upgrade the first implementation
  layer for the work that needs the new version, after the [tests work](tests.md). [One rule](stack.md#what-a-draft-stands-on)
  says what each draft stands on. Include
````

**Why:** The same as in the loop.

### runtimes.md 4: A runtime that the plan upgrades early

**Today:**

````text
- Act on `runtime_layer.state`. It reads
````

**Proposed:**

````text
- When the plan has a unit of kind `runtime`, and the state below is `none`, upgrade as for
  `required`: the plan also upgrades a runtime whose support ends soon.
- Act on `runtime_layer.state`. It reads
````

**Why:** The plan upgrades a runtime within the months of the project's setting. The state does not always know that.

## `references/tests.md`

### tests.md 1: The test tool and the runtime

**Today:**

````text
  runtime in the same draft. That draft is then the tests draft: base the
  independent units on it too. In that case the removals of unused packages come first,
  tested with the old tool on the old runtime. If no test runs there, they come directly
  after this draft, and the PR says so.
````

**Proposed:**

````text
  runtime in the same draft. That draft is then the tests draft, and
  [one rule](stack.md#what-a-draft-stands-on) places it and the removals of unused packages. Test the
  removals with the old tool on the old runtime. If no test runs there, the PR says so.
````

**Why:** How to test stays. The place is in the rule.

### tests.md 2: Deliver the tests

**Changed after the first approval, and approved on 2027-01-01.**

**Today:**

````text
- Otherwise: a draft of their own, the first one after the prepared text. It can
  be merged alone. Base the runtime layer and the independent units on it. Where
  another card says to plan, branch or trial on the base or the original base,
  use this draft. A draft that
  [removes what nothing uses](dependencies.md#find-out-whether-anything-uses-a-package)
  comes directly after this one and then takes its place as that base.
  Compare Audit results with the original baseline as before.
````

**Proposed:**

````text
- Otherwise: a draft of their own. It has what makes the tests of the project work, and the first tests of
  a project that had none. It can
  be merged alone. [One rule](stack.md#what-a-draft-stands-on) says what stands on it.
  Compare Audit results with the original baseline as before.
````

**Why:** No other card names a base any more.

### tests.md 3: Which changes get new tests

**Changed after the first approval, and approved on 2027-01-01.**

**Today:**

````text
Write and run them on the old version, before any upgrade. Cover only the code
that uses a package that will change:

````

**Proposed:**

````text
Write and run them on the old version, before any upgrade. Cover only the code
that uses a package that will change, and only when a version is forced, or when you have to change
application code for an upgrade or a new runtime. For any other update or removal the tests that exist
are enough: run them before and after, and show both results.

New tests go into the draft of that change, as its first commit: write and run them there before you
change anything else. If only the trial shows that code must change, go back to the commit below, add the
tests and start again. They cover all four points. A project without any test gets the first two in every
case, in its tests draft:

````

**Why:** The owner decided it on 2026-12-29, and the plan page says it on each pull request. Today the card asks for new tests for every package.

## `references/strategy.md`

### strategy.md 1: The base of a trial

**Today:**

````text
Trial `independent` actions on the original base, or on the last of the
[tests and removals drafts](stack.md#choose-review-units) when there is one.
````

**Proposed:**

````text
Trial each step on [what its draft stands on](stack.md#what-a-draft-stands-on).
````

**Why:** A major upgrade is tried on the updates below it.

### strategy.md 2: Forced versions, not a set

**Today:**

````text
an incompatible parent pin. Audit's override set applies without an owner
decision ([plan rows](dependencies.md#apply-a-plan-row)), but its trial must
````

**Proposed:**

````text
an incompatible parent pin. The plan's forced versions apply without an owner
decision ([the plan](dependencies.md#apply-a-plan-row)), but the trial of each must
````

**Why:** Nobody applies a set any more.

### strategy.md 3: After a native fix

**Today:**

````text
- Avoid force and the overrides that a native fix adds by itself. Use Audit's
  override set only for what is left after
````

**Proposed:**

````text
- Avoid force and the overrides that a native fix adds by itself. Use the
  plan's forced versions only for what is left after
````

**Why:** The same.

## `references/migration.md`

### migration.md 1: The example

**Today:**

````text
An independent workspace cleanup is a sibling on the original base. When
````

**Proposed:**

````text
An independent workspace cleanup is a [sibling](stack.md#what-a-draft-stands-on) of these layers. When
````

**Why:** "The original base" is wrong when there is a tests draft.

## `references/ecosystems/pnpm.md`

### pnpm.md 1: The refresh command

**Today:**

````text
2. **Refresh.** From the project root, with only the set's packages, run
````

**Proposed:**

````text
2. **Refresh.** From the project root, with only the packages of the draft's `refresh` steps, run
````

**Why:** The refreshes can stand in several planned pull requests.

## `references/ecosystems/python.md`

### python.md 1: The order of a Python run

**Today:**

````text
version, write down the full installed list, then upgrade packages. Each section below
is one of them.
````

**Proposed:**

````text
After the [tests work](../tests.md), take the steps in this order: remove what nothing uses, make the plan's updates, upgrade the
Python version, make the updates that need it, and write down the full installed list. Packages that only the list names
are upgraded on it. The plan's updates come before the Python version, because they were chosen for today's version. **Without a
plan,** upgrade the Python version and write down the list first, and then upgrade packages. If the new Python version is held, write
the list down on today's version. The sections below explain the steps.
````

**Why:** Since slice 13 the plan has an order for these projects: the updates, then Python. A trial found that the card gave the old order first and then took it back.

### python.md 2: The place of the full lists

**Changed after the first approval, and approved on 2027-01-01.**

**Today:**

````text
The full lists get a draft of their own,
   after the runtime draft, and the package upgrades build on it.
````

**Proposed:**

````text
The full lists get a draft of their own,
   after the runtime draft, and the package upgrades build on it. With a plan,
   [one rule](../stack.md#what-a-draft-stands-on) says where it stands, because each update changes what it must name.
````

**Why:** The same.

### python.md 3: Audit after the new Python

**Changed after the first approval, and approved on 2027-01-01.**

**Today:**

````text
4. [Capture Audit](supervised-trials.md#prove-a-fix) before any other package change.
````

**Proposed:**

````text
4. [Capture Audit](supervised-trials.md#prove-a-fix) on the new version before the next package change.
````

**Why:** With a plan, the updates came before.

## `references/substitution.md`

### substitution.md 1: A replacement and the runtime

**Changed after the first approval, and approved on 2027-01-01.**

**Today:**

````text
Make the [tests work](tests.md) and finish a runtime upgrade first. Then:
````

**Proposed:**

````text
Make the [tests work](tests.md) first. Finish a runtime upgrade first only when the replacement needs the
new version. Then:
````

**Why:** A replacement that does not need the new runtime stands below it.

## `references/ecosystems/supervised-trials.md`

### supervised-trials.md 1: A fix below the runtime

**Changed after the first approval, and approved on 2027-01-01.**

**Today:**

````text
If the stack has a runtime upgrade, capture that layer before you change any package

````

**Proposed:**

````text
With a plan, the updates stand below the runtime upgrade. Prove each advisory that they fix on their own draft, with the
steps above: the runtime is still the old one there. It stays fixed on every draft above when points 1 and 2 hold there too,
and the lockfile or list still has the version that you proved, or another one outside the recorded range. A package that
you removed must still be gone. Do not read `full_stack` for such an advisory. It can say `unverified`, because the packages and
the runtime both changed. Name the draft that proves the fix in the PR and in the final result.

What follows is for an advisory that is fixed above the runtime upgrade.

If the stack has a runtime upgrade, capture that layer before you change any package

````

**Why:** Today the runtime comes first, and the card can prove a fix only on top of it. With the updates first, each of their fixes would be reported as undecided.

## The start page

### The start page 1: Points 3 and 4

`.zazzles/SETUP.md`, or `.zazzles/REMEDIATION.md`, written by `agent/install/bundle.go`. Approved on 2027-01-01.

**Today:**

````text
   repository. That section also says what to do when a package tool is missing.

4. Remediate from that saved folder in the order of the guide:
   [working tests](docs/remediation/references/tests.md), unused packages,
   [end-of-life runtimes](docs/remediation/references/runtimes.md), then packages.
````

**Proposed:**

````text
   repository. That section also says what to do when a package tool is missing, and how to
   save the plan in the project.

4. Remediate from that saved folder in the order of the guide: [working tests](docs/remediation/references/tests.md),
   unused packages, then the pull requests of the [saved plan](docs/remediation/references/dependencies.md#apply-a-plan-row)
   in its order. The plan also says where an upgrade of an [end-of-life runtime](docs/remediation/references/runtimes.md) stands.
````

**Why:** With a plan the updates come before the new runtime. The page said it the other way round.

## Changes after the trial and review pass 2

On 2027-01-01 a fresh Agent (Claude Sonnet 5.6) followed the cards on copies of juice-shop, capital and vuln-symfony. It named the planned pull requests, their bases and their order as the plan has them.
These texts were unclear or contradicted each other. **Not yet seen by the owner:** the lead decided them overnight, as the owner asked. The passages above already have the new words.

### The first audit asks the publishers too

`agent/install/bundle.go`

Old:

````text
  --scope all --remediation-facts --package-freshness --no-input
````

New:

````text
  --publisher-advisories --scope all --remediation-facts --package-freshness --no-input
````

`agent/assets/remediate/references/dependencies.md`

Old:

````text
  --scope all --remediation-facts --package-freshness --no-input
````

New:

````text
  --publisher-advisories --scope all --remediation-facts --package-freshness --no-input
````

**Why:** The command left the flag out, and only a sentence below it asked for it. In the trial on juice-shop the audit then counted 74 affected copies, and 113 with the flag, and the plan was another one. The lead had started that first audit with the command of the start page. Two of the three Agents audited again because of the flag. The third, on capital, audited again because `pip-audit` had failed.

### After the command

`agent/assets/remediate/references/dependencies.md`

Old:

````text
Add `--publisher-advisories` when `./.zazzles/bin/audit run --help` shows it, and
[use its result](publisher-advisories.md#let-audit-look-first). For a Python or
Composer project, repeat the command with `--scope prod` and another folder.
````

New:

````text
[Use the publishers' advisories](publisher-advisories.md#let-audit-look-first) that it finds. To an audit that you start in another
way, add `--publisher-advisories` when `./.zazzles/bin/audit run --help` shows it. For a Python or
Composer project, repeat the command with `--scope prod` and the folder `.zazzles/runs/audit-before-prod`.
````

**Why:** The same. The folder of the second audit now has a name.

### A repository with npm, pnpm or Yarn beside Python or Composer

`agent/assets/remediate/references/dependencies.md`

Old:

````text
   inspect, passing the repository so a Yarn project's committed settings are read.
````

New:

````text
   inspect, passing the repository so a Yarn project's committed settings are read. If `inventory` refuses the
   repository because it also has Python or Composer projects, use `coverage` for those. It does not read the npm, pnpm and
   Yarn projects, also when it ends with exit 0. For them, use the saved plan and `audit query runtime`, and write in the work record that
   their strict check was not possible. [Prove a fix](ecosystems/supervised-trials.md#prove-a-fix) with `audit compare` in all of them.
````

**Why:** `inventory` refuses such a repository, for example capital. No card said what to do then. Review pass 3: `coverage` reads only the Python and Composer projects, so it can end with exit 0 although another project was never read.

### The place of the runtime

`agent/assets/remediate/references/dependencies.md`

Old:

````text
   life, make the runtime upgrade the first implementation layer for affected work. Use
````

New:

````text
   life, make the runtime upgrade the first implementation layer for the work that needs the new version. Use
````

`agent/assets/remediate/references/runtimes.md`

Old:

````text
layer for affected work, after the [tests work](tests.md).
````

New:

````text
layer for the work that needs the new version, after the [tests work](tests.md).
````

**Why:** "First implementation layer for affected work" contradicted the plan, in which the updates come first.

### The order of the projects

`agent/assets/remediate/references/dependencies.md`

Old:

````text
Make one draft for each unit, in their order, under
````

New:

````text
Take the projects in the order in which the query prints them, and a runtime that they share where [the rule](stack.md#what-a-draft-stands-on) puts it. Make one draft for each unit, in their order, under
````

**Why:** No card said which project comes first. Review pass 3: a runtime that projects share stands on the last of them.

### A fix that is only too new

`agent/assets/remediate/references/dependencies.md`

Old:

````text
  as work without a unit, or list the package under "Not fixed, and why". A project without an
````

New:

````text
  as work without a unit, or list the package under "Not fixed, and why". A fix that is only too new to install gets
  [its own draft](cooldown.md#when-the-only-fix-is-younger). A project without an
````

**Why:** One card allowed "Not fixed", and the card for the cooldown period asks for a draft.

### A step without a command

`agent/assets/remediate/references/dependencies.md`

Old:

````text
- **No command** (`command_reason`): `no_command_for_class` means
````

New:

````text
- **No command:** a Composer or Python step never has one. Make its `edits` with the [manager's card](ecosystems/index.md),
  and steps that need each other in one command. For npm, pnpm and Yarn the row says why in `command_reason`: `no_command_for_class` means
````

**Why:** The card sent the Agent to `command_reason`. No Composer or Python step has one.

### Where `runtime_layer` stands

`agent/assets/remediate/references/runtimes.md`

Old:

````text
  `recommendation_evidence.lifecycle` and `runtime_layer` in `inspect` or
  `coverage`. Each row
````

New:

````text
  `recommendation_evidence.lifecycle` and `runtime_layer` in `inspect`, or for
  Python and Composer projects in `coverage`. An npm, pnpm or Yarn project in a repository that `inventory` refuses has neither. There, the
  plan's unit of kind `runtime` and the rows of `audit query runtime` decide. Each row
````

**Why:** `inspect` does not work for Composer and Python, and for npm the Agent did not find it in `coverage`.

### The order of a Python run

`agent/assets/remediate/references/ecosystems/python.md`

Old:

````text
After the [tests work](../tests.md), take the steps in this order: remove what nothing uses, upgrade the Python
version, write down the full installed list, then upgrade packages. Each section below
is one of them. **With a plan,** its updates come before the Python version, because they were chosen for today's
version, and only updates that need the new version come after it. Then the full list comes last, and packages that only the list names
are upgraded on it.
````

New:

````text
After the [tests work](../tests.md), take the steps in this order: remove what nothing uses, make the plan's updates, upgrade the
Python version, make the updates that need it, and write down the full installed list. Packages that only the list names
are upgraded on it. The plan's updates come before the Python version, because they were chosen for today's version. **Without a
plan,** upgrade the Python version and write down the list first, and then upgrade packages. If the new Python version is held, write
the list down on today's version. The sections below explain the steps.
````

**Why:** The card gave the old order first and then took it back. It did not say what happens to the list when the new Python is held.

### Composer and another PHP

`agent/assets/remediate/references/ecosystems/composer.md`

Old:

````text
   Review the complete lock diff. Never bypass platform requirements.
````

New:

````text
   Review the complete lock diff. Never bypass platform requirements. Composer chooses releases for the PHP in
   `config.platform.php`, and without that setting for the PHP that it runs on. So without the setting, run it on the PHP line of the
   application, for example in a container of that line. A lockfile from another line can need a PHP that the application does not
   have. If you have no such PHP, hold the updates and say what is missing.
````

**Why:** The computer had PHP 8.6 and the application runs on 8.1. Composer would then choose releases that 8.1 cannot run.

### The guide for specifications, `.zazzles/specs/README.md`

`agent/install/specs/README.md`

Old:

````text
   For an end-of-life runtime, plan the upgrade before package changes.
````

New:

````text
   For an end-of-life runtime, plan the upgrade together with the package changes, in the order of Audit's plan.
````

**Why:** It still asked for the runtime before the packages.

### A plan that is missing, `agent/assets/remediate/references/recommendations.md`

Old:

````text
| `plan_absent` | No plan was saved. [Run Audit](dependencies.md#run-audit) and save its plan |
````

New:

````text
| `plan_absent` | The plan is not there. If the plans folder still has a `remediation-work.json` with entries, take `remediation-plan.json` from Git, or run `audit plan save` again with the audit that it came from. If you have neither, tell the owner. Without entries, [run Audit](dependencies.md#run-audit) and save its plan |
````

Old:

````text
If the plan was changed or is missing, take it from Git
````

New:

````text
If the plan was changed, take it from Git
````

**Why:** Review pass 2 deleted the plan while the work file had an entry that was begun. The query then says `plan_absent`, and that row only said to audit again. The new plan is not saved over begun work, so the Agent went round in a circle.

### The program in a worktree, `agent/assets/remediate/references/dependencies.md`

Old:

````text
for a draft, add `--target` with the checkout that has the plan.
````

New:

````text
for a draft, call the program by its full path, because Git does not copy it there, and add `--target` with the checkout that has the plan.
````

**Why:** Git ignores `.zazzles/bin`, so a new worktree does not have the programs. The reviewer found it while following the cards.
