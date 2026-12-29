# Audit remediation planner 04 — The proposed text of the Agent's cards

[Specification 04](04-agent-reads-the-record.md) · [Initiative](index.md) · 2026-12-29 · By the author of 04 (model: Opus)

**Proposed, and not approved. No file under `agent/` was changed.** The build of 04 puts these texts into the cards after the
owner approved them, word for word. A text that is not approved stops the build
([halt condition 1](04-agent-reads-the-record.md#5-agent-implementation-rules)).

**How to read it.** Each passage shows the text of today, copied from the card at `379682687`, then the proposed text, then one
line that says why. What no passage shows stays as it is. The line breaks are those of the cards. 26 passages in seven cards.
**Two passages have two proposed texts,** one for each answer to [decision J](04-agent-reads-the-record.md#decision-j-how-many-drafts-for-forced-versions).
The owner's answer picks one, and nothing else in the cards depends on it.

| Card, under `agent/assets/remediate/` | Passages |
|---|---:|
| [`SKILL.md`](#agentassetsremediateskillmd) | 1 |
| [`references/dependencies.md`](#agentassetsremediatereferencesdependenciesmd) | 12 |
| [`references/recommendations.md`](#agentassetsremediatereferencesrecommendationsmd) | 7 |
| [`references/stack.md`](#agentassetsremediatereferencesstackmd) | 3 |
| [`references/control.md`](#agentassetsremediatereferencescontrolmd) | 1 |
| [`references/ecosystems/pnpm.md`](#agentassetsremediatereferencesecosystemspnpmmd) | 1 |
| [`references/ecosystems/python.md`](#agentassetsremediatereferencesecosystemspythonmd) | 1 |

**What stays word for word, on purpose:**

- That overrides and removals "apply without an owner decision", and that only the size of a refactor is a question for the
  owner. Whether a mark asks for the owner's word is [decision 2](04-agent-reads-the-record.md#decision-2-do-two-marks-ask-for-the-owners-word).
- `strategy.md`, whole: the look at a higher major version, and that the higher one is taken when the rework is similar.
- `migration.md`, whole. It already says to prepare a migration without waiting for an approval. No card of today makes a major
  upgrade wait for a word.
- `runtimes.md` and `cooldown.md`, whole, and what `yarn.md` says about a row: every step of a Yarn project has one.
- "Never mark ready, enable auto-merge, merge or close a PR."

## `agent/assets/remediate/SKILL.md`

### SKILL.md 1: The index row

**Today:**

```text
| Applying Audit's plan rows: commands, sets, `none` rows, rows with no command, unused removal | [Apply a plan row](references/dependencies.md#apply-a-plan-row) |
```

**Proposed:**

```text
| Applying Audit's plan: its steps, planned pull requests and their order, commands, steps with no command, forced versions, unused removal | [Apply a plan row](references/dependencies.md#apply-a-plan-row) |
```

**Why:** The index names what the card has now. The link and the heading stay, because other cards, two guides and two tests use them.

## `agent/assets/remediate/references/dependencies.md`

### dependencies.md 1: Run Audit

**Today:**

```text
Open `digest.md` in the output folder first: it has the verdict, the actions in order and
what is left open. Then read `findings.json` for the advisories and `dependencies.jsonl` for
one package at a time. Keep the whole folder unchanged: it is the evidence from before
```

**Proposed:**

```text
Open `digest.md` in the output folder first: it has the verdict and what is left open. The
plan is another file, `remediation-plan.json`: [Apply a plan row](#apply-a-plan-row) says how to
read it. Then read `findings.json` for the advisories and `dependencies.jsonl` for
one package at a time. Keep the whole folder unchanged: it is the evidence from before
```

**Why:** `digest.md` is no longer the source of the order.

### dependencies.md 2: The loop, step 2: the rows

**Today:**

```text
   Apply Audit's plan rows as [Apply a plan row](#apply-a-plan-row) says, including
   `remove-unused` rows. For a change of library, or a removal that needs code
```

**Proposed:**

```text
   Take the steps, the planned pull requests and their order from Audit's plan, as
   [Apply a plan row](#apply-a-plan-row) says, including
   removals. For a change of library, or a removal that needs code
```

**Why:** The loop names the record as the plan.

### dependencies.md 3: The loop, step 2: the review units

**Today:**

```text
   separately from signed package findings. Before implementing, plan the review units
   and their parents from Audit's runtime layer, `dependent` and `independent` actions
   and `relations`, and record the unit table described in
```

**Proposed:**

```text
   separately from signed package findings. Before implementing, plan the review units
   and their parents from the plan's `units`, Audit's runtime layer
   and `relations`, and record the unit table described in
```

**Why:** The record has the planned pull requests and what each stands on.

### dependencies.md 4: Apply a plan row: where the plan is

**Today:**

```text
Audit's plan for an npm, pnpm or Yarn project is one row per declared direct
dependency, plus a runtime row and the refresh, parent and override sets. Read
the rows in `digest.md` (`Actions in order`, `Commands and notes` and
`Left open`), their records in `dependencies.jsonl`, or with
`audit query deps --decision`, `audit query dep ID`, `audit query copy ID` and
`audit query residual` on the bundle. `inspect` and `coverage` show only the
candidate plan's actions; override, `replace` and usage-based rows exist only
in these rows. Composer and Python projects have no rows; their plan is in
`remediation.json` ([recommendation evidence](recommendations.md)).
```

**Proposed:**

```text
Audit's plan is the record `remediation-plan.json`, for every package manager. Read
it in `recommendation_evidence.remediation_plan` of [`inspect` or `coverage`](recommendations.md#read-the-results-before-choosing-changes):
the tool builds the record again from the saved evidence. Take the steps, the planned
pull requests and their order from there, and from no other file. With one capture
for each scope, use the plan of the `all` scope.

| Field | What it says |
|---|---|
| `units` | The planned pull requests in their order. `parent` is the unit that a draft stands on, `steps` are its steps in order |
| `steps` | What to change. `edits` name the file, the value and the release (`target`). `commands` are Audit's. `needs` are the steps without which this one does not hold |
| `place` | The part of the plan: `common`, `option_a` or `option_b`. A step's ID is unique only within its place |
| `marks` | What the owner's page shows on a unit. A mark changes nothing in what you prepare |
| `runtimes` | The runtime change that a unit of kind `runtime` makes: `raise` the line, or `build`, which keeps the line and changes who publishes it |
| `installed_after` | What must be installed after the step, such as the versions in a lockfile |
| `open` | A value that is not known, why, and where to look |
| `no_plan` | The project has no order. [What to do then](recommendations.md#check-the-record-of-the-plan) |

A step's `source` names the record that it comes from. For npm, pnpm and Yarn that is
its row, and "the row" in these cards means it. The row has the class,
notes, alternatives and `command_reason`. Read it in `dependencies.jsonl`, or with
`audit query deps --decision`, `audit query dep ID`, `audit query copy ID` and
`audit query residual` on the bundle. Composer and Python projects have no rows:
`source` names an action in `remediation.json`.
```

**Why:** The steps, the pull requests and their order come from the record, for every package manager. The row stays the evidence for one dependency.

### dependencies.md 5: Apply a plan row: the order

**Today:**

```text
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
```

**Proposed:**

```text
Make one draft for each unit, in their order, under [one plan for the stack](#keep-one-plan-for-the-stack).
Before all of them,
[find out whether anything uses the packages](#find-out-whether-anything-uses-a-package):
removals come first.

- **What a draft stands on:** the draft of its unit's `parent`. A unit without a change gets no
  draft, and what stands on it stands on its parent. The unit `tests` never has steps: it is
  the place of the [working tests](tests.md).
- **A runtime:** `runtime_layer.state` says whether to raise it and how, as
  [runtime lifecycle](runtimes.md) says. The unit says where its draft stands. If the state asks
  for a raise and the plan has no runtime unit, the draft stands on the last of the
  [tests and removals drafts](stack.md#choose-review-units), and nothing stands on it.
- **`shape` is `fork`:** the units of `option_a` and of `option_b` are two stacks. Prepare both, as
  [mutually exclusive options](stack.md#compare-mutually-exclusive-options).
- **When a step fails its trial:** take it and the steps that need it out of the draft, and list them under
  "Not fixed, and why". When a whole draft fails, such as a runtime raise, also hold what stands on
  it. Go on with the other units.

Apply the steps of a unit in their order, and steps that need each other together. Run a
step's commands in order from the project's folder (`dir`), relative to the repository
root. Run no command of a set row (`set:<dir>:refresh`, `set:<dir>:parent`,
`set:<dir>:override`): its packages can stand in several units. Use each kind this way:
```

**Why:** The record's units are the drafts. `runtime_layer` still says whether to raise a runtime, because a project without a finding has no unit (D-6 of the specification). A step's commands run in the project's folder, because the record has no `cwd` (D-5).

### dependencies.md 6: Apply a plan row: packages without a step, and changed declarations

**Today:**

```text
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
```

**Proposed:**

```text
- **A package without a step** (row class `none`): another step clears its copies, or they stay open.
  `beside.stays_open` lists the open ones with the reason and the `way` on.
- **A `change` step** (row class `bump`, `major` or `parent-led`): run every command. With no
  command, move the step's own
  declaration to the target, edit each other declaration in `edits` so it admits what the
  step installs, then update the lock with the project's manager. For pnpm, set every
  listed declaration to the target, also when its range already admits it: otherwise
  the old copy stays. When the step's `open` has `list_cut`, or its row has
  `action.edits_more`, the list was cut: find the other
  manifests that declare the package. A step without a command never means that there
  is nothing to do. The changed
  paths and the review unit include every declaring manifest the step edits.
```

**Why:** `none` rows are no steps of the record. What a changed declaration asks stays as it is.

### dependencies.md 7: Apply a plan row: the sets, and forced versions

**Today:**

```text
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
```

**Proposed, with answer 1 to decision J** (one draft for each forced version):

```text
- **A `refresh` step** (row class `refresh-in-range`, or `parent-led` in a set): it moves only
  what is installed. Leave the declarations unchanged.
- **A forced version** (a step whose `forced` is not `no`; row class `override`): each is a
  draft of its own, on the draft of its unit's `parent`. Nothing stands on it but another
  forced version that needs it.
  A forced version writes the manager's override setting in the file
  where the installed version reads it, then refreshes the lock. Take the file
  and the key from the [manager's card](ecosystems/index.md) and follow
  [prove an override](#prove-an-override). Before you apply it, take out every
  package that an [upgrade or removal of its parent](#prove-an-override) clears. The
  rest applies without an owner
  decision, but an override can conceal an incompatible parent pin: its trial
  must exercise the callers of each dependent whose range it replaces and
  confirm clearance by recapture, as [strategy](strategy.md) says.
```

**Proposed, with answer 2 to decision J** (one draft for the forced versions of a part):

```text
- **A `refresh` step** (row class `refresh-in-range`, or `parent-led` in a set): it moves only
  what is installed. Leave the declarations unchanged.
- **A forced version** (a step whose `forced` is not `no`; row class `override`): the
  forced versions with the same `place` and the same `parent` share one draft, with one
  commit for each. Say in its title how many it holds. Take out each one that fails its
  trial, list it under "Not fixed, and why", and keep the others. Nothing stands on this
  draft.
  A forced version writes the manager's override setting in the file
  where the installed version reads it, then refreshes the lock. Take the file
  and the key from the [manager's card](ecosystems/index.md) and follow
  [prove an override](#prove-an-override). Before you apply it, take out every
  package that an [upgrade or removal of its parent](#prove-an-override) clears. The
  rest applies without an owner
  decision, but an override can conceal an incompatible parent pin: its trial
  must exercise the callers of each dependent whose range it replaces and
  confirm clearance by recapture, as [strategy](strategy.md) says.
```

**Why:** A set is no step of the record. Its packages can stand in different units: in juice-shop's `frontend` the refresh of `ws` belongs to the major upgrade of `ethers`, and the set's command would move it with the others. What the card says on proving a forced version, and that it applies "without an owner decision", stays word for word. **How many drafts the forced versions become is decision J.**

### dependencies.md 8: Apply a plan row: removals

**Today:**

```text
- **`remove-unused`**: the usage scan found no reference, which is a hint.
  [Find out whether anything uses it](#find-out-whether-anything-uses-a-package),
  then run the remove command. If the record has the note `install_script_unknown`,
  first read `scripts` in the package's published `package.json`: a `preinstall`,
  `install` or `postinstall` script can do work that the project needs. If you find a use, or the removal breaks the
  install or tests, apply the record's `fallback` action instead (`digest.md`:
  "If a reference is found").
```

**Proposed:**

```text
- **A `remove` step** (row class `remove-unused`): the usage scan found no reference, which is a hint.
  [Find out whether anything uses it](#find-out-whether-anything-uses-a-package),
  then run the remove command. If the row has the note `install_script_unknown`,
  first read `scripts` in the package's published `package.json`: a `preinstall`,
  `install` or `postinstall` script can do work that the project needs. If you find a use, or the removal breaks the
  install or tests, apply the row's `fallback` action instead.
```

**Why:** The same rule for the same rows, with the word of the record.

### dependencies.md 9: Apply a plan row: no release clears it

**Today:**

```text
- **`replace`**: no release clears the copies.
  [Choose the replacement](substitution.md#choose-the-replacement).
```

**Proposed:**

```text
- **The `way` on is `replace`**: no release clears the copies.
  [Choose the replacement](substitution.md#choose-the-replacement).
```

**Why:** The record has no step for it. It names the way on.

### dependencies.md 10: Apply a plan row: a pointer in the last paragraph

**Today:**

```text
each; an override's trial exercises the dependents' callers and recaptures, as
the Sets bullet says. Only the size of a refactor is a question for the owner,
```

**Proposed:**

```text
each; an override's trial exercises the dependents' callers and recaptures, as
the bullet on forced versions says. Only the size of a refactor is a question for the owner,
```

**Why:** The bullet has another name. **The rule itself does not change:** "Unless stricter project instructions apply, override rows and sets and the removal … apply without an owner decision."

### dependencies.md 11: Keep one plan for the stack: which plan

**Today:**

```text
Keep one plan for the whole stack: the rows of the baseline capture, with the
major versions chosen in the
[upgrade strategy](strategy.md#choose-the-major-version-before-you-build-the-stack).
Use each layer's own capture to check what it cleared and to find what is new.
```

**Proposed:**

```text
Keep one plan for the whole stack: the one of the baseline capture, with the
major versions chosen in the
[upgrade strategy](strategy.md#choose-the-major-version-before-you-build-the-stack).
Where you choose another version than the step's `target`, the step keeps its unit, and its
draft names both versions and the reason.
Use each layer's own capture to check what it cleared and to find what is new.
```

**Why:** The plan is the record. The look at a newer line stays with the Agent, and the owner can see where a draft differs from the page.

### dependencies.md 12: Keep one plan for the stack: after a runtime layer

**Today:**

```text
- **After a runtime layer:** take the `dependent` rows from the capture on the
  new runtime, as step 2 of the [loop](#unattended-dependency-loop) says.
```

**Proposed:**

```text
- **After a runtime layer:** take the `dependent` steps from the plan of the capture on the
  new runtime, as step 2 of the [loop](#unattended-dependency-loop) says.
```

**Why:** "Rows" would send the reader back to `digest.md`.

## `agent/assets/remediate/references/recommendations.md`

### recommendations.md 1: What to keep

**Today:**

```text
- Keep `findings.json`, `remediation.json`, `digest.md` and `raw/` in private
```

**Proposed:**

```text
- Keep `findings.json`, `remediation.json`, `remediation-plan.json`, `digest.md` and `raw/` in private
```

**Why:** The record belongs to the evidence.

### recommendations.md 2: Read the plan

**Today:**

```text
Read the actual plan in `digest.md` and bound `remediation.json` for the
projects not held. Trace the controller, ordered actions, target releases and
```

**Proposed:**

```text
Read the actual plan of each project not held in
`recommendation_evidence.remediation_plan`, and the details of a step in its row or in
the bound `remediation.json`. Trace the controller, ordered actions, target releases and
```

**Why:** One source for the plan. `digest.md` stays in this card as evidence to keep.

### recommendations.md 3: Apply the steps

**Today:**

```text
locks and installs. Apply the digest rows as
```

**Proposed:**

```text
locks and installs. Apply the plan's steps as
```

**Why:** The same.

### recommendations.md 4: A project with single pins

**Today:**

```text
A project with no controller to recommend from, such as flat Python requirements, has an
empty `recommendations` list and no plan. Its row then carries `groups` from the companion:
```

**Proposed:**

```text
A project with no controller to recommend from, such as flat Python requirements, has an
empty `recommendations` list, and its plan has no order (`pins_without_order`). Its row then carries `groups` from the companion:
```

**Why:** The record names the reason.

### recommendations.md 5: Composer and Python

**Today:**

```text
Composer and Python projects have no dependency records or digest decision set, so
`remediation.json` is the plan source. A package with an `unknown` assessment, such as
```

**Proposed:**

```text
Composer and Python projects have no dependency records or digest decision set. Their plan is
in `remediation_plan` too. A package with an `unknown` assessment, such as
```

**Why:** The record has a plan for these projects too.

### recommendations.md 6: Plan layers

**Today:**

```text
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
```

**Proposed:**

```text
- Keep each recommendation's `eligibility` and `runtime_option`, and the
  `conflicts` and `excluded` of `candidates[].plan` in `remediation.json`, as Audit wrote them.
  Read each action's `basis`, `prerequisite` and `prerequisite_reason` there.
- A step's `layer` follows from its unit. The unit of kind `runtime` is the runtime layer. A
  step is `dependent` when its unit stands on that one, directly or through others: it holds
  until the runtime layer is verified and
  is never eligible now. Every other step is `independent`: the lowest of these units stands on
  the base revision, or on the last of the [tests and removals drafts](stack.md#choose-review-units)
  when there is one. `plan_prerequisite_invalid` marks saved evidence that intake could not
  read: then every step is `dependent`.
- A step whose `runtime.state` is `not_verified` stays in its unit. Its `open` says why nobody
  knows whether today's runtime is enough. Measure the runtime, then try the step on it. If
  the step needs the newer runtime, stand its draft on the raise and record the difference.
```

**Why:** `layer` is no longer a field of the output. The words `dependent` and `independent` stand in four other cards and keep their meaning.

### recommendations.md 7: New section, before "Check the evaluated runtime"

**Today:**

```text
### Check the evaluated runtime
```

**Proposed:**

```text
### Check the record of the plan

`plan_record` compares the saved `remediation-plan.json` with the record that the tool built.
Always plan from the one that the tool returns.

| In the output, in `reasons` or in the error | Next step |
|---|---|
| `saved` is `proven` or `absent` | Go on |
| `saved` is `not_proven`, with a `notice` | Go on. Write the notice in the work record: the owner's page can show another plan than yours |
| `plan_record_mismatch` or `plan_record_invalid` | The bundle is refused. Make a private copy of the folder, run `audit report --out COPY`, and read the copy. If that fails too, capture again |
| `plan_record_missing` | The bundle is refused. Capture again. If it stays, record a capability hold with the message |
| `no_ordered_plan:REASON` | Hold the upgrades of this project and name it with `no_plan.look` under "Not fixed, and why". Build no order from other files. Go on with the other projects |
| `no_plan` without that reason | `nothing_affected` and `no_step_found`: nothing to upgrade. `pins_without_order`: use the `groups`, as above. Any other: follow `recovery` |

### Check the evaluated runtime
```

**Why:** The Agent needs one answer for each state of the record.

## `agent/assets/remediate/references/stack.md`

### stack.md 1: The unit table

**Today:**

```text
what is done, also the commit of step 0, so that another session can go on. Repeat each unit's row in its draft PR body. Estimate from Audit's runtime layer, `dependent` and
`independent` actions, `relations` and the caller inventory. Aim for under
50 counted files per unit where the prerequisites allow.
```

**Proposed, with answer 1 to decision J** (one draft for each forced version):

```text
what is done, also the commit of step 0, so that another session can go on. For upgrades, begin the
table with [the plan's units](dependencies.md#apply-a-plan-row): one row for each, with its ID, its
parent and the IDs of its steps, and the audit folder that the plan comes from. Repeat each unit's row in its draft PR body. You may split a unit that is
too large: each part names the unit. Join units only when two projects raise the same runtime in one
file. Estimate from the steps, Audit's runtime layer, `relations` and the caller inventory. Aim for under
50 counted files per unit where the prerequisites allow.
```

**Proposed, with answer 2 to decision J** (one draft for the forced versions of a part):

```text
what is done, also the commit of step 0, so that another session can go on. For upgrades, begin the
table with [the plan's units](dependencies.md#apply-a-plan-row): one row for each, with its ID, its
parent and the IDs of its steps, and the audit folder that the plan comes from. Repeat each unit's row in its draft PR body. You may split a unit that is
too large: each part names the unit. Join units only when two projects raise the same runtime in one
file, or for forced versions as
[the plan card](dependencies.md#apply-a-plan-row) says. Estimate from the steps, Audit's runtime layer, `relations` and the caller inventory. Aim for under
50 counted files per unit where the prerequisites allow.
```

**Why:** The planned pull requests come from the record, and the owner finds each on the page by its ID and its steps. A later run can match them.

### stack.md 2: An end-of-life release

**Today:**

```text
- For an [end-of-life release](runtimes.md), upgrade the runtime before the
  packages. Use the Audit target by default and the fallback only for a
  recorded reason.
```

**Proposed:**

```text
- For an [end-of-life release](runtimes.md), upgrade the runtime before the
  packages that depend on it. Its draft stands where the plan puts the runtime unit. Use the Audit target by default and the fallback only for a
  recorded reason.
```

**Why:** In the plan the raise stands directly below what needs it, and upgrades that do not need it can stand below the raise.

### stack.md 3: Two options of the plan

**Today:**

```text
When two solutions have meaningful tradeoffs, create sibling branches from
the same parent commit. Test and audit each independently.
```

**Proposed:**

```text
When two solutions have meaningful tradeoffs, create sibling branches from
the same parent commit. When the plan's `shape` is `fork`, its Option A and Option B are two such
solutions, and the last common unit is the parent. Test and audit each independently.
```

**Why:** The two options of the record are prepared by the rule that the card has today.

## `agent/assets/remediate/references/control.md`

### control.md 1: inspect and coverage

**Today:**

```text
| `inspect [--require-recommendations] REQUEST [REPO]` | Validate both scopes and report keys, coverage, strategy and associations. Pass `REPO` so a Yarn project's committed settings are read; without it every Yarn project is held. |
| `coverage [--require-recommendations] REPO SHA BUNDLE` | Read one Python or Composer scope. Use the [recommendation check](recommendations.md) at planning and verification checkpoints. |
```

**Proposed:**

```text
| `inspect [--require-recommendations] REQUEST [REPO]` | Validate both scopes and report keys, coverage, strategy, associations and each project's [plan](dependencies.md#apply-a-plan-row). Pass `REPO` so a Yarn project's committed settings are read; without it every Yarn project is held. |
| `coverage [--require-recommendations] REPO SHA BUNDLE` | Read one Python or Composer scope, with each project's plan. Use the [recommendation check](recommendations.md) at planning and verification checkpoints. |
```

**Why:** The table says what the commands return.

## `agent/assets/remediate/references/ecosystems/pnpm.md`

### pnpm.md 1: The refresh command

**Today:**

```text
2. **Refresh.** From the project root, with only the set's packages, run
```

**Proposed:**

```text
2. **Refresh.** From the project root, with only the packages of the draft's `refresh` steps, run
```

**Why:** The refreshes of one set can stand in different units.

## `agent/assets/remediate/references/ecosystems/python.md`

### python.md 1: The order of a Python run

**Today:**

```text
version, write down the full installed list, then upgrade packages. Each section below
is one of them.
```

**Proposed:**

```text
version, write down the full installed list, then upgrade packages. When the
[plan](../dependencies.md#apply-a-plan-row) has an order for the project, a step that it puts below
the Python upgrade stays below it. Each section below
is one of them.
```

**Why:** The record puts an upgrade that today's Python can take below the raise. Without this sentence the card would put every upgrade above it.
