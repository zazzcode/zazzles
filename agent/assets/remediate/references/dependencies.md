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
   For a change of library or outright removal, use the
   [replacement strategy](substitution.md).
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

## Apply and verify Yarn work

Do this only for a Yarn project that inspect admitted (see
[Yarn projects](recommendations.md#yarn-projects)); a held one gets no plan.

1. In the trial checkout, run `yarn --version` in the project directory. Its
   major must equal the line in the project's `Commands: Yarn <n>` sentence of
   `digest.md`. If it does not, run nothing: record the mismatch and hold the
   row.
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
   the project's release-age policy, as for an npm refresh row. Then `verify`
   and, when every association is cleared, `finish`. Audit saves one detector
   pass for a Yarn project, with scope `all`; intake and the comparison accept
   it for both scopes.

## Investigate a pnpm inventory hold

Check the pinned manager, committed workspace patterns and importer keys
against every project manifest. A leading YAML document marker is valid.
If inventory reports multiple lock documents, preserve the complete lock.
A manager can write a separate bootstrap document before the application
graph. Inspect both for diagnosis. Never strip one to get a passing digest.
Keep automatic comparison and signed verification on hold until the format
is supported. Report any completed detector passes and independent installed
checks separately.
