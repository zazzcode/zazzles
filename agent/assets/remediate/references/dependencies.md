# Unattended dependency loop

1. Read the repository rules and grant. Identify the exact Git base, expected projects,
   lockfiles, workspaces, deployment environments and available independent reviewers.
   Check [runtime lifecycle](runtimes.md) against that revision even with zero package findings.
   Capture Audit at that clean revision in isolation with [recommendation evidence](recommendations.md)
   where supported and authorized. Retain the original runtime evidence and the dependency
   baselines for all and production scopes. Require both native detector passes for package
   coverage. For npm, pnpm and Yarn, use the [control interface](control.md) to run inventory and
   inspect, passing the repository so a Yarn project's committed settings are read.
   Read the recommendation evidence at baseline intake, even with zero package findings.
   Record any gaps for the affected project and scope.
   A missing project, unsupported source or failed detector is an open coverage gap.
2. For confirmed end of life, make the runtime upgrade the first implementation layer
   for affected work. Use the Audit target by default and the fallback only for a recorded reason. Follow `runtime_layer.state`: put the `runtime` layer first for
   `required` or `floor_only`, and measure the release first for `unverified`. Stack
   only `dependent` actions on that layer and hold them until it is verified. Plan
   `independent` actions on the base revision. After a runtime change, verify the upgrade
   and capture and read recommendation evidence before selecting the `dependent` actions.
   Then select and resolve the dependent package changes on the new runtime; independent
   actions proceed on the base. Use the [strategy](strategy.md) and
   [branch management](stack.md) guides for subsequent package choices and dependent layers.
   Apply Audit's plan rows as [Apply a plan row](#apply-a-plan-row) says, including
   `remove-unused` rows. For a change of library, or a removal that needs code
   changes, use the [replacement strategy](substitution.md).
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
5. Run `outcome REPO BEFORE.json AFTER.json` on both inventory requests. Check
   changed lock versions, distinct affected instances, all original associations,
   new findings and source holds. A control or a missing advisory cannot prove
   replacement. Compare both scopes to the original baseline and to the immediate parent
   for stacked layers. Reconcile a stacked layer with
   `audit compare --before BASE --after HEAD --parent PARENT --format evidence` and one
   original advisory with `--advisory ID`, or one library with `--library NAME`.
   A zero registry result remains an observation. Verify the runtime pins and lifecycle
   evidence at the final candidate revision. Capture and read its
   recommendation evidence and record any remaining recommendation gaps.
6. Repeat on each exact published head and the exact integrated commit. Report the
   original total, verified IDs, regressions, residuals, unknowns, unresolved runtime
   work, recommendation gaps and pending decisions.
   Package-only clearance or a partial result cannot establish closure. Follow
   [recovery](recovery.md) for interrupted or blocked work.

A Composer lock needs platform, plugin and advisory matcher proof. A Python environment
needs exact resolved groups and immutable origins. Keep these projects held for
separate [ecosystem qualification](ecosystems.md). A lockfile result alone cannot certify an image or runtime.

## Signed steps and a real capture

The signed steps (`init`, `act` and `check`, so `verify` and `finish`) cannot
bind a real capture today. They need a frozen advisory feed and detector
receipts, which Audit does not produce for a live capture. On a real
application, use the unsigned path: `inventory`, `inspect`, trial commits,
recapture of each trial, `discover`, `objective`, `pin`, `relations`,
`outcome`, `trials`, `stack` and `audit compare`. Report the result as unsigned
and name the open signed steps.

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

Apply rows in their order. Apply the runtime row (class `runtime-prerequisite`,
the plan's `runtime-upgrade` action) first, as [runtime lifecycle](runtimes.md)
says, and the rows in a row's `action.requires` before it. Apply the members of
a joint row (`action.with`, flag `joint:#n`) together. A row's `Alone` is what
it clears applied by itself; its `Clears` counts the copies it clears after the
rows above it, such as a copy an upgrade above turns into the version the row
moves (`remaining[].reason: becomes_locked_copy`, with `becomes`, in
`remediation.json`; `audit query copy` shows that copy cleared `by` the row).
That difference does not make a row above the parent of this row's unit; only
`action.requires` and `relations` do. A unit applied by itself clears `Alone`;
confirm `Clears` on the integrated result. Run a row's commands in order from
its `cwd`, relative to the repository root. When
`action.commands_more` is above zero, take the full command from `digest.md`
or from the member `package` records; for a pnpm override set, take the whole
line from `digest.md` only, because each member's line replaces the map with
its own key. A row that another row or a set clears
shows `in #n` in `digest.md`, and the row or set ID in `clears.via`. Use each
class this way:

- **`none` with `in #n`**: no action. Row n clears its copies. A `none` row
  without it leaves its copies open; read its `## Left open` line.
- **Owner rows** (`bump`, `major`, `parent-led`): run every command. With no
  command and an `Also edit` list (`action.edits`), move the row's own
  declaration to the target, edit each listed declaration so it admits what the
  row installs, then update the lock with the project's manager. The changed
  paths and the review unit include every declaring manifest the row edits.
- **Sets**: the override, refresh and parent sets (`set:<dir>:override`,
  `set:<dir>:refresh`, `set:<dir>:parent`; the parent set has class
  `parent-led`). Rows of class `override` or `refresh-in-range` name their set
  in `clears.via`. Apply the set row once and leave those rows' declarations
  unchanged. The override set writes the manager's override field (`overrides`
  or `resolutions`) where the manager reads it, then refreshes the lock. Run
  printed commands as they are. When the set row has no command and you write
  the field yourself, move each member's versions in `package.from` to
  `package.to`, or each `package.moves[]` pair when the targets differ (the
  digest's `Override set` lines show the same), with the narrowest key that
  moves only those copies. A key by name alone moves every copy of the name,
  including copies no advisory affects, which can cross a major line for a
  dependent that never needed it; use it only when the set moves every
  installed copy of the name to the same target. A `<name>@<from>` key (npm,
  pnpm) moves every copy whose dependent's requested range admits `<from>`,
  not only the copy installed at `<from>`; `audit query copy` prints each
  dependent's `range` when the lock records it. A parent-scoped key moves the
  name only under that dependent: pnpm's `parent>name` reaches that parent's
  own dependency (one parent per key); npm's nested form reaches the name
  anywhere beneath the parent. Give the parent its version when more than one
  version of it is installed. Audit's harness ran neither form, so the lock
  check decides. After the
  refresh, check in the lock that only the moved versions changed. If another
  version moved, narrow the key and repeat, or hold the row. The set
  applies without an owner decision, but an override can conceal an
  incompatible parent pin: its trial must exercise the callers of each
  dependent whose range it replaces and confirm clearance by recapture, as
  [strategy](strategy.md) says. Where the field lives and how to write it is
  manager-specific ([pnpm](#apply-and-verify-pnpm-work)). The refresh set is
  project-wide and runs from the project root. Member `package` records repeat
  the set's commands per package; do not run them again. A member with a
  `command_reason` is not in the set's commands, and `digest.md` marks that set
  `Partial`. Handle it by the **No command** rule below, or hold it, before the
  set row counts as done.
- **`remove-unused`**: the usage scan found no reference, which is a hint.
  Confirm that no code, script, configuration or CI file references the package,
  then run the remove command. If you find a reference, or the removal breaks the
  install or tests, apply the record's `fallback` action instead (`digest.md`:
  "If a reference is found").
- **`replace`**: no release clears the copies. Use the
  [replacement strategy](substitution.md).
- **No command** (`command_reason`): `no_command_for_class` means the class
  has no command of its own (`none`, `replace`, the runtime row, a row a set
  clears); follow that class's bullet. For `template_not_implemented`,
  `template_unverified`, `opaque_declaration` or
  `command_conflicts_earlier_row`, read the reason and either apply the row's class and target by a targeted trial or hold the row.
  Never borrow another row's command, or a command for another manager or line.

Unless stricter project instructions apply, override rows and sets and the
removal of a dependency that nothing in code, scripts, configuration or CI
references apply without an owner decision. A trial and review still check
each; an override's trial exercises the dependents' callers and recaptures, as
the Sets bullet says. Escalate only the size of a refactor (`major` rows and
`code_change.hint: likely` follow [migration](migration.md)). Ecosystem
specifics stay in the ecosystem notes, such as the Yarn steps below.

## Apply and verify Yarn work

Do this only for a Yarn project that inspect admitted (see
[Yarn projects](recommendations.md#yarn-projects)); a held one gets no plan.

1. In the trial checkout, run `yarn --version` in the project directory. Its
   major must equal the line in the project's `Commands: Yarn <n>` sentence of
   `digest.md`. Enable Corepack first so the `packageManager` pin selects that
   line; without it every Yarn row is held. If the major still differs, run
   nothing: record the mismatch and hold the row.
2. Run the row's commands exactly as printed, from the row's `cwd`, with
   `YARN_ENABLE_SCRIPTS=0` and `YARN_ENABLE_IMMUTABLE_INSTALLS=false` in the
   environment and stdin closed. Add `--non-interactive` to any Yarn 1 command
   you run yourself. The printed commands already keep scripts off.
3. A Yarn 1 refresh row has no command. Delete from `yarn.lock` each entry
   block whose key descriptors all name the package: every descriptor's name,
   the text before its last `@`, equals it. Never delete a block with any
   alias descriptor. Then run `yarn install --ignore-scripts --non-interactive`.
   This is the procedure Audit's harness confirmed (`refresh-entry-delete`).
4. Commit only `package.json` and `yarn.lock` files. Leave any other changed
   file, such as `.yarn/install-state.gz`, out of the trial commit. A plan that
   changes `.yarnrc.yml`, `.yarnrc`, `.pnp.cjs`, `.pnp.loader.mjs` or anything
   under `.yarn/`, or the `yarn.lock` of a held project, needs a reviewed
   design; `propose` refuses it otherwise.
5. Verify as for npm: capture Audit on the trial commit, run `outcome` on both
   inventory requests, reconcile with `audit compare` and check that only the
   row's package moved. Check the landed version against the row's target and
   the project's release-age policy, as for an npm refresh row. Audit saves one
   detector pass for a Yarn project, with scope `all`; intake and the comparison
   accept it for both scopes.
6. With a frozen feed, `verify` and, when every association is cleared,
   `finish`. A real capture has no frozen feed: stop at the
   [unsigned path](#signed-steps-and-a-real-capture).

## Apply and verify pnpm work

1. Run the project's pinned pnpm (Corepack and the `packageManager` field). A
   row whose `command_reason` is `template_unverified` has no confirmed
   command for its case: the major is not confirmed, or a guard withheld the
   command (a refresh of a name a manifest declares; for the override set, a
   copy of the name outside the set, differing targets, or an existing
   override Audit could not carry over). Apply its class and target by a
   targeted trial under the rules of the Sets bullet, then check
   that the changed files are the ones its class allows (the lock alone for a
   refresh; the declaring manifests and the lock for an owner row; the file
   that holds the overrides and the lock for the override set).
2. Overrides: after `pnpm install --lockfile-only`, the lock's top-level
   `overrides:` block must list every key you wrote; if it does not, pnpm did
   not read the field where you wrote it. pnpm 11.25.0 reads `overrides`
   only from the top level of `pnpm-workspace.yaml` and ignores
   `pnpm.overrides` in `package.json`.
   `pnpm config set --location=project --json overrides '<map>'` writes the
   field there and keeps the file's comments, but replaces the whole map:
   include the overrides the lock's `overrides:` block already lists (both
   measured on pnpm 11.25.0 and 12.23.0). If a listed key already forces a
   member's package (the same name, alone, with a range or after `>`) to
   another version, change nothing: hold the row and report the existing
   key. The same key with the same value stays as it is.
3. A refresh with `pnpm update -r <names>` changes only the lock when no
   manifest declares any of the names; pnpm rewrites the range of a declared
   one. If a manifest changed, discard the trial: refresh only the names no
   manifest declares, and hold a declared one for its own row.
4. Keep the repository's own pnpm settings, such as `allowBuilds`, `saveExact`
   and the release age, unchanged. Verify as for npm: recapture, `outcome` on
   both inventory requests, and `audit compare`.

## Investigate a pnpm inventory hold

Check the pinned manager, committed workspace patterns and importer keys
against every project manifest. A leading YAML document marker is valid.
If inventory reports multiple lock documents, preserve the complete lock.
A manager can write a separate bootstrap document before the application
graph. Inspect both for diagnosis. Never strip one to get a passing digest.
Keep automatic comparison and signed verification on hold until the format
is supported. Report any completed detector passes and independent installed
checks separately.
